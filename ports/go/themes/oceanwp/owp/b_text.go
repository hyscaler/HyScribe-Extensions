// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import (
	"strconv"
	"strings"
)

// The core text helpers the content area needs, as WordPress 7 runs them
// on an English site, and the loop and post helpers of its templates.

// bIsSpace is C's isspace() in the C locale.
func bIsSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

// bStripTags is PHP's strip_tags() with no allowed tags.
func bStripTags(s string) string {
	var b strings.Builder
	state, depth := 0, 0
	var inQ byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch state {
		case 0:
			switch c {
			case '<':
				if i+1 < len(s) && bIsSpace(s[i+1]) {
					b.WriteByte(c)
					continue
				}
				state, depth, inQ = 1, 0, 0
			case '>':
				if depth > 0 {
					depth--
					continue
				}
				b.WriteByte(c)
			default:
				b.WriteByte(c)
			}
		case 1:
			switch c {
			case '<':
				if inQ == 0 {
					depth++
				}
			case '>':
				if depth > 0 {
					depth--
				} else if inQ == 0 {
					state = 0
				}
			case '"', '\'':
				if inQ == 0 {
					inQ = c
				} else if inQ == c {
					inQ = 0
				}
			case '!':
				if s[i-1] == '<' {
					state = 3
				}
			case '?':
				if s[i-1] == '<' {
					state = 2
				}
			}
		case 2:
			if c == '>' && s[i-1] == '?' {
				state = 0
			}
		case 3:
			switch c {
			case '>':
				if depth > 0 {
					depth--
				} else {
					state = 0
				}
			case '-':
				if i >= 2 && s[i-1] == '-' && s[i-2] == '!' {
					state = 4
				}
			}
		case 4:
			if c == '>' && i >= 2 && s[i-1] == '-' && s[i-2] == '-' {
				state = 0
			}
		}
	}
	return b.String()
}

// bStripScripts is preg_replace( '@<(script|style)[^>]*?>.*?</\1>@si' ) to nothing.
func bStripScripts(s string) string {
	lower := strings.ToLower(s)
	var b strings.Builder
	at := 0
	for {
		i := -1
		name := ""
		for _, n := range []string{"script", "style"} {
			if j := strings.Index(lower[at:], "<"+n); j >= 0 && (i < 0 || at+j < i) {
				i, name = at+j, n
			}
		}
		if i < 0 {
			break
		}
		gt := strings.IndexByte(s[i:], '>')
		if gt < 0 {
			break
		}
		end := strings.Index(lower[i+gt+1:], "</"+name+">")
		if end < 0 {
			// No closing tag: this opening matches nothing; look further.
			b.WriteString(s[at : i+1])
			at = i + 1
			continue
		}
		b.WriteString(s[at:i])
		at = i + gt + 1 + end + len(name) + 3
	}
	b.WriteString(s[at:])
	return b.String()
}

// bStripAllTags is wp_strip_all_tags( $text ).
func bStripAllTags(s string) string {
	return strings.Trim(bStripTags(bStripScripts(s)), " \t\n\r\x00\x0B")
}

// bSplitWords is preg_split( "/[$sep]+/", $text, $limit, PREG_SPLIT_NO_EMPTY );
// a limit below 1 is no limit, and a limit of 1 keeps the text whole.
func bSplitWords(s string, limit int, sep func(byte) bool) []string {
	if limit == 1 && s != "" {
		return []string{s}
	}
	var out []string
	i := 0
	for i < len(s) {
		for i < len(s) && sep(s[i]) {
			i++
		}
		if i == len(s) {
			break
		}
		if limit > 0 && len(out) == limit-1 {
			out = append(out, s[i:])
			break
		}
		j := i
		for j < len(s) && !sep(s[j]) {
			j++
		}
		out = append(out, s[i:j])
		i = j
	}
	return out
}

func bWordSep(c byte) bool { return c == '\n' || c == '\r' || c == '\t' || c == ' ' }

// bTrimWords is wp_trim_words( $text, $num_words, $more ) on a site counting words.
func bTrimWords(text string, num int64, more V) V {
	if more.K == Null {
		more = S("&hellip;")
	}
	original := text
	stripped := bStripAllTags(text)
	words := bSplitWords(stripped, int(num)+1, bWordSep)
	out := ""
	if int64(len(words)) > num {
		words = words[:len(words)-1]
		out = strings.Join(words, " ") + more.String()
	} else {
		out = strings.Join(words, " ")
	}
	return applyFilters("wp_trim_words", S(out), I(num), more, S(original))
}

// bStripShortcodes is strip_shortcodes(): the text as it is unless it names
// a registered shortcode, which the host strips.
func bStripShortcodes(s string) string {
	if !strings.Contains(s, "[") {
		return s
	}
	tags := once("shortcode_tags", func() V { return get("shortcode_tags") })
	if tags.Len() == 0 {
		return s
	}
	tags = applyFilters("strip_shortcodes_tagnames", tags, S(s))
	names := map[string]bool{}
	for i := 0; i < len(s); i++ {
		if s[i] != '[' {
			continue
		}
		j := i + 1
		for j < len(s) && !strings.ContainsRune("<>&/[]=", rune(s[j])) && s[j] > 0x20 {
			j++
		}
		if j > i+1 {
			names[s[i+1:j]] = true
		}
	}
	for _, t := range tags.Values() {
		if names[t.String()] {
			return ctx("strip_shortcodes", S(s)).String()
		}
	}
	return s
}

// bNumberFormatI18n is number_format_i18n( $number ) of an integer on an English site.
func bNumberFormatI18n(n int64) string {
	digits := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(digits, "-")
	digits = strings.TrimPrefix(digits, "-")
	var b strings.Builder
	for i := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(digits[i])
	}
	out := b.String()
	if neg {
		out = "-" + out
	}
	return applyFilters("number_format_i18n", S(out), I(n), I(0)).String()
}

// bKsesPost is wp_kses_post().
func bKsesPost(s string) string { return ctx("wp_kses_post", S(s)).String() }

// bTrim is PHP's trim().
func bTrim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0B") }

// bSections is what the theme makes of a list setting: a JSON list as the
// Customizer saves it, or a comma list as older versions did.
func bSections(sections V) V {
	if sections.K == Str {
		decoded, ok := DecodeJSON(sections.S)
		if !ok {
			decoded = none
		}
		if !(decoded.K == Null && sections.S != "") {
			sections = decoded
		}
	}
	if Truthy(sections) && !sections.IsArray() {
		out := NewArray()
		for _, p := range strings.Split(sections.String(), ",") {
			out.Push(S(bTrim(p)))
		}
		sections = out
	}
	return sections
}

// bImplode is implode( ' ', $array ).
func bImplode(sep string, a V) string {
	parts := make([]string, 0, a.Len())
	for _, v := range a.Values() {
		parts = append(parts, v.String())
	}
	return strings.Join(parts, sep)
}

// bLoop is the main query's loop: the_post() before each round.
func bLoop(fn func()) {
	for site.h.HavePosts() {
		site.h.ThePost()
		fn()
	}
}

// bID is get_the_ID().
func bID() int64 { return get("get_the_ID").Int() }

// bAuthor is $post->post_author, as an integer.
func bAuthor() int64 { return get("get_post_field", S("post_author"), I(bID()), S("raw")).Int() }

// bPostType is get_post_type().
func bPostType() V { return get("get_post_type") }

// bFormat is get_post_format().
func bFormat() V { return get("get_post_format") }

// bAllowedPostType is in_array( get_post_type(), apply_filters(
// 'oceanwp_single_post_header_allowed_post_types', array( 'post' ) ), true ).
func bAllowedPostType() bool {
	t := bPostType()
	allowed := applyFilters("oceanwp_single_post_header_allowed_post_types", List("post"))
	for _, a := range allowed.Values() {
		if Same(a, t) {
			return true
		}
	}
	return false
}

// bTheTitle is the_title( $before, $after ).
func bTheTitle(before, after string) {
	title := get("get_the_title").String()
	if title == "" {
		return
	}
	w(before + title + after)
}

// bCommentsTemplate is comments_template(): the file the host names, rendered.
func bCommentsTemplate() { include(get("comments_template").String()) }

// bThumbnailAlt is get_post_meta( get_post_thumbnail_id( get_the_ID() ), '_wp_attachment_image_alt', true ).
func bThumbnailAlt() V {
	id := get("get_post_thumbnail_id", I(bID())).Int()
	v, err := site.h.Meta(id, "_wp_attachment_image_alt")
	if site.fail("get_post_meta", err) {
		return S("")
	}
	return v
}

// bMeta is get_post_meta( $id, $key, true ).
func bMeta(id int64, key string) V {
	v, err := site.h.Meta(id, key)
	if site.fail("get_post_meta", err) {
		return S("")
	}
	return v
}

// bThePostThumbnail is the_post_thumbnail( $size, $attr ).
func bThePostThumbnail(size string, attr V) {
	w(get("get_the_post_thumbnail", none, S(size), attr).String())
}

// bMaxNumPages is $wp_query->max_num_pages of the main query.
func bMaxNumPages() int64 { return get("max_num_pages").Int() }
