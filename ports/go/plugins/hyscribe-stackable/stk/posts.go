// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"regexp"
	"strconv"
	"strings"
)

// PostItem is what the Posts block reads of one post.
type PostItem struct {
	ID, Author, Comments    int64
	Title, Content, Excerpt string
}

// PostsSite answers the Posts block's reads of the site.
type PostsSite interface {
	// Recent is wp_get_recent_posts( $query ).
	Recent(query *Array) []PostItem
	// Thumbnail is get_the_post_thumbnail( $id, $size ).
	Thumbnail(id int64, size string) string
	// Terms is get_taxonomy_term_list_by_id( $id, $taxonomy ).
	Terms(id int64, taxonomy string) string
	// Author is get_the_author_meta( 'display_name', $id ).
	Author(id int64) string
	// Dates are wp_date( 'c' ) and wp_date( date_format ) of the post.
	Dates(id int64) (string, string)
	Permalink(id int64) string
	EscURL(url string) string
	KsesPost(html string) string
	// Excerpt is apply_filters( 'the_excerpt', $text ).
	Excerpt(text string) string
}

var (
	postsTemplate = regexp.MustCompile(`(\&lt;|<)[!–\-\s\/]+stk-start:posts\/template[^>;]+(\&gt;|>)(.*?)(\&lt;|<)[!–\-\s\/]+stk-end:post\/template[^>;]+(\&gt;|>)`)
	imgTag        = regexp.MustCompile(`<img[^>]*>`)
	styleAttr     = regexp.MustCompile(`style="[^"]*"\s?`)
	figureTag     = regexp.MustCompile(`<figure[^>]*>(.*)</figure>`)
	termLink      = regexp.MustCompile(`<a href="([^"]*)"[^>]*>([^<]*)</a>`)
	emptyExcerpt  = regexp.MustCompile(`<div class="stk-block-posts__excerpt[^>]*>!#excerpt!#</div>`)
	altAttr       = regexp.MustCompile(`(?:^|\s)alt=("[^"]*"|'[^']*')`)
)

var metaSeparators = map[string]string{"dot": "·", "space": " ", "comma": ",", "dash": "—", "pipe": "|"}

// PostsDefaults is Stackable_Posts_Block::generate_defaults().
func PostsDefaults(attrs *Array) *Array {
	out := NewArray()
	if attrs != nil {
		out = attrs.Copy()
	}
	defaults := []struct {
		name string
		v    Value
	}{
		{"type", Str("post")}, {"numberOfItems", IntV(6)}, {"orderBy", Str("date")}, {"order", Str("desc")},
		{"taxonomyType", Str("category")}, {"taxonomy", Str("")}, {"taxonomyFilterType", Str("__in")},
		{"postOffset", IntV(0)}, {"postExclude", Str("")}, {"postInclude", Str("")}, {"imageSize", Str("full")},
		{"excerptLength", IntV(55)}, {"readmoreText", Str("Continue Reading")}, {"metaSeparator", Str("dot")},
		{"categoryHighlighted", Value{K: Bool}}, {"excludeCurrentPost", Value{K: Bool}},
	}
	for _, d := range defaults {
		v, ok := out.Get(d.name)
		if !ok || v.K == Null || v.K == String && v.S == "" {
			out.Set(d.name, d.v)
		}
	}
	return out
}

// PostsQuery is generate_post_query_from_stackable_posts_block().
func PostsQuery(c *Array) *Array {
	get := func(k string) Value { v, _ := c.Get(k); return v }
	q := NewArray()
	q.Set("post_type", get("type"))
	q.Set("post_status", Str("publish"))
	q.Set("order", get("order"))
	q.Set("orderby", get("orderBy"))
	q.Set("numberposts", get("numberOfItems"))
	q.Set("suppress_filters", Value{K: Bool})
	if get("taxonomy").Truthy() && get("taxonomyType").Truthy() {
		terms := List(strings.Split(get("taxonomy").String(), ",")...)
		filter := get("taxonomyFilterType").String()
		switch get("taxonomyType").String() {
		case "category":
			q.Set("category"+filter, ArrV(terms))
		case "post_tag":
			q.Set("tag"+filter, ArrV(terms))
		default:
			tax := NewArray()
			tax.Set("taxonomy", get("taxonomyType"))
			tax.Set("field", Str("term_id"))
			tax.Set("terms", ArrV(terms))
			op := "NOT IN"
			if filter == "__in" {
				op = "IN"
			}
			tax.Set("operator", Str(op))
			list := NewArray()
			list.Append(ArrV(tax))
			q.Set("tax_query", ArrV(list))
		}
	}
	return q
}

// PostsRender is the Posts block's render_callback: the saved template
// between its markers repeated for each recent post.
func PostsRender(attrs *Array, content string, site PostsSite, filter func(*Array) *Array) string {
	m := postsTemplate.FindStringSubmatch(content)
	if m == nil {
		return content
	}
	attributes := PostsDefaults(attrs)
	query := filter(PostsQuery(attributes))
	posts := site.Recent(query)
	n, _ := query.Get("numberposts")
	if limit := Intval(n); int64(len(posts)) > limit {
		if limit < 0 {
			limit = max(0, int64(len(posts))+limit)
		}
		posts = posts[:limit]
	}
	var items strings.Builder
	for _, post := range posts {
		items.WriteString(PostItemHTML(post, attributes, m[3], site))
	}
	return strings.ReplaceAll(content, m[0], items.String())
}

// ensureAlt is stackable_posts_ensure_featured_image_alt().
func ensureAlt(img, title string) string {
	m := altAttr.FindStringSubmatch(img)
	if m != nil && len(m[1]) > 2 {
		return img
	}
	alt := ""
	if title != "" {
		alt = EscAttr(title)
	}
	if m != nil {
		if alt == "" {
			return img
		}
		whole := altAttr.FindString(img)
		return strings.ReplaceAll(img, whole, ` alt="`+alt+`"`)
	}
	at := strings.Index(img, "<img")
	if at < 0 {
		return img
	}
	return img[:at+4] + ` alt="` + alt + `"` + img[at+4:]
}

// PostItemHTML is generate_render_item_from_stackable_posts_block().
func PostItemHTML(post PostItem, attrs *Array, template string, site PostsSite) string {
	get := func(k string) Value { v, _ := attrs.Get(k); return v }
	out := template
	if strings.Contains(out, "<img") || strings.Contains(out, "<figure") {
		featured := ""
		if thumb := site.Thumbnail(post.ID, get("imageSize").String()); thumb != "" {
			if img := imgTag.FindString(thumb); img != "" {
				clean := ensureAlt(styleAttr.ReplaceAllString(img, ""), post.Title)
				featured = strings.ReplaceAll(thumb, img, clean)
			}
		}
		if featured == "" {
			out = figureTag.ReplaceAllString(out, "")
		} else {
			out = imgTag.ReplaceAllLiteralString(out, featured)
		}
	}
	if strings.Contains(out, "!#title!#") {
		title := post.Title
		if title == "" {
			title = "(Untitled)"
		}
		out = strings.ReplaceAll(out, "!#title!#", EscHTML(title))
	}
	if strings.Contains(out, "!#category!#") {
		taxonomy := "category"
		if v, ok := attrs.Get("taxonomyTypeToDisplay"); ok && v.K != Null {
			taxonomy = v.String()
		}
		category := site.Terms(post.ID, taxonomy)
		if get("categoryHighlighted").Truthy() {
			for _, l := range termLink.FindAllStringSubmatch(category, -1) {
				category = strings.ReplaceAll(category, `<a href="`+l[1]+`"`, `<a class="stk-button" href="`+site.EscURL(l[1])+`"`)
				category = strings.ReplaceAll(category, ">"+l[2]+"<", `><span class="stk-button__inner-text">`+EscHTML(l[2])+"</span><")
			}
		}
		out = strings.ReplaceAll(out, "!#category!#", category)
	}
	if strings.Contains(out, "!#metaSeparator!#") {
		out = strings.ReplaceAll(out, "!#metaSeparator!#", EscHTML(metaSeparators[get("metaSeparator").String()]))
	}
	if strings.Contains(out, "!#authorName!#") {
		out = strings.ReplaceAll(out, "!#authorName!#", EscHTML(site.Author(post.Author)))
	}
	if strings.Contains(out, "!#dateTime!#") || strings.Contains(out, "!#date!#") {
		c, date := site.Dates(post.ID)
		out = strings.ReplaceAll(out, "!#dateTime!#", EscAttr(c))
		out = strings.ReplaceAll(out, "!#date!#", EscHTML(date))
	}
	if strings.Contains(out, "!#commentsNum!#") {
		word := " comments"
		if post.Comments == 1 {
			word = " comment"
		}
		out = strings.ReplaceAll(out, "!#commentsNum!#", EscHTML(strconv.FormatInt(post.Comments, 10)+word))
	}
	if strings.Contains(out, "!#excerpt!#") {
		excerpt := postExcerpt(post, Intval(get("excerptLength")), site)
		if excerpt != "" {
			out = strings.ReplaceAll(out, "!#excerpt!#", site.KsesPost(excerpt))
		} else {
			out = emptyExcerpt.ReplaceAllString(out, "")
		}
	}
	if strings.Contains(out, "!#postLink!#") {
		out = strings.ReplaceAll(out, "!#postLink!#", site.EscURL(site.Permalink(post.ID)))
	}
	if strings.Contains(out, "!#readmoreText!#") {
		out = strings.ReplaceAll(out, "!#readmoreText!#", site.KsesPost(get("readmoreText").String()))
	}
	return out
}

// postExcerpt is get_excerpt_by_post_id().
func postExcerpt(post PostItem, max int64, site PostsSite) string {
	excerpt := post.Excerpt
	if excerpt != "" && excerpt != "0" {
		excerpt = site.Excerpt(excerpt)
	}
	if excerpt == "" || excerpt == "0" {
		if post.Content != "" && post.Content != "0" {
			excerpt = site.Excerpt(TrimWords(post.Content, max, "&hellip;"))
		}
	}
	if excerpt == "" || excerpt == "0" {
		return ""
	}
	if words := strings.Split(excerpt, " "); int64(len(words)) > max {
		excerpt = TrimWords(excerpt, max, "")
		if !strings.HasSuffix(excerpt, "…") && !strings.HasSuffix(excerpt, "...") {
			excerpt += "..."
		}
	}
	return excerpt
}

// TrimWords is wp_trim_words() for an English site: the text without tags,
// cut to max words with more after.
func TrimWords(text string, max int64, more string) string {
	text = StripAllTags(text, false)
	words := splitWords(text, max+1)
	if int64(len(words)) > max {
		return strings.Join(words[:max], " ") + more
	}
	return strings.Join(words, " ")
}

// splitWords is preg_split( '/[\n\r\t ]+/', $text, $limit, PREG_SPLIT_NO_EMPTY ).
func splitWords(s string, limit int64) []string {
	var out []string
	i := 0
	for i < len(s) {
		for i < len(s) && strings.IndexByte("\n\r\t ", s[i]) >= 0 {
			i++
		}
		if i >= len(s) {
			break
		}
		if limit > 0 && int64(len(out)) == limit-1 {
			out = append(out, s[i:])
			break
		}
		j := i
		for j < len(s) && strings.IndexByte("\n\r\t ", s[j]) < 0 {
			j++
		}
		out = append(out, s[i:j])
		i = j
	}
	return out
}

// TheExcerpt is apply_filters( 'the_excerpt', $text ) with core's callbacks
// as they treat plain text: wptexturize()'s quotes, dashes and ellipses,
// then wpautop()'s paragraphs and line breaks.
func TheExcerpt(text string) string {
	if phpTrim(text) == "" {
		return ""
	}
	text = strings.ReplaceAll(texturize(text), "\r\n", "\n") + "\n"
	var out strings.Builder
	for _, para := range paragraphs.Split(text, -1) {
		if para = strings.Trim(para, "\n"); para != "" {
			out.WriteString("<p>" + lineBreaks.ReplaceAllString(para, "<br />\n") + "</p>\n")
		}
	}
	return out.String()
}

var (
	paragraphs = regexp.MustCompile(`\n\s*\n`)
	lineBreaks = regexp.MustCompile(`\s*\n`)
	yearQuote  = regexp.MustCompile(`'(\d\d(?:'|&#8217;)?s)`)
)

func isAlnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// opens is whether a quote after c opens: at the start, after a space or
// one of ([{"-.
func opens(c byte) bool { return c == 0 || isSpace(c) || strings.IndexByte(`([{"-`, c) >= 0 }

// closes is whether a quote before c closes: at the end, before a space or
// one of .,:;!?)}-].
func closes(c byte) bool { return c == 0 || isSpace(c) || strings.IndexByte(".,:;!?)}-]", c) >= 0 }

// texturize is the part of wptexturize() plain words meet.
func texturize(s string) string {
	s = strings.ReplaceAll(s, "...", "&#8230;")
	s = strings.ReplaceAll(s, " -- ", " &#8212; ")
	s = strings.ReplaceAll(s, "---", "&#8212;")
	s = strings.ReplaceAll(s, " - ", " &#8211; ")
	s = strings.ReplaceAll(s, "--", "&#8211;")
	s = yearQuote.ReplaceAllString(s, "&#8217;$1")
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		var prev, next byte
		if i > 0 {
			prev = s[i-1]
		}
		if i+1 < len(s) {
			next = s[i+1]
		}
		switch {
		case s[i] == '\'' && opens(prev):
			b.WriteString("&#8216;")
		case s[i] == '\'' && isAlnum(prev) && (isAlnum(next) || closes(next)):
			b.WriteString("&#8217;")
		case s[i] == '"' && opens(prev):
			b.WriteString("&#8220;")
		case s[i] == '"':
			b.WriteString("&#8221;")
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}
