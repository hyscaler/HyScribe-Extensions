// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"crypto/md5"
	"encoding/hex"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// tagDef is a registered dynamic tag: its type, what it supports and its callback.
type tagDef struct {
	name, kind string
	supports   []string
	call       func(e *Env, o V, ctx *Ctx) string
}

var tagDefs = []tagDef{
	{"post_title", "post", []string{"link", "source"}, (*Env).tagTitle},
	{"post_excerpt", "post", []string{"source"}, (*Env).tagExcerpt},
	{"post_permalink", "post", []string{"source"}, (*Env).tagPermalink},
	{"post_date", "post", []string{"date", "link", "source"}, (*Env).tagDate},
	{"featured_image", "post", []string{"source", "image-size"}, (*Env).tagFeaturedImage},
	{"post_meta", "post", []string{"meta", "source", "link"}, (*Env).tagPostMeta},
	{"author_meta", "author", []string{"meta", "source", "link"}, (*Env).tagAuthorMeta},
	{"comments_count", "post", []string{"link", "comments", "source"}, (*Env).tagCommentsCount},
	{"comments_url", "post", []string{"comments", "source"}, (*Env).tagCommentsURL},
	{"author_archives_url", "author", []string{"source"}, (*Env).tagAuthorArchive},
	{"author_avatar_url", "author", []string{"source"}, (*Env).tagAvatar},
	{"term_list", "post", []string{"link", "source", "taxonomy"}, (*Env).tagTermList},
	{"previous_posts_page_url", "post", []string{"source", "instant-pagination"}, (*Env).tagPrevious},
	{"next_posts_page_url", "post", []string{"source", "instant-pagination"}, (*Env).tagNext},
	{"media", "media", []string{}, (*Env).tagMedia},
}

var tagPattern = func() *regexp.Regexp {
	names := make([]string, len(tagDefs))
	for i, t := range tagDefs {
		names[i] = regexp.QuoteMeta(t.name)
	}
	return regexp.MustCompile(`\{\{(` + strings.Join(names, "|") + `)(\s+[^}]+)?\}\}`)
}()

func findTag(name string) *tagDef {
	for i := range tagDefs {
		if tagDefs[i].name == name {
			return &tagDefs[i]
		}
	}
	return nil
}

var tagBlocks = []string{"generateblocks/element", "generateblocks/loop-item", "generateblocks/looper", "generateblocks/media",
	"generateblocks/query", "generateblocks/query-page-numbers", "generateblocks/shape", "generateblocks/text"}

// ParseTagOptions is parse_options(): the pairs after a tag's name.
func ParseTagOptions(s, name string) V {
	out := Map("tag_name", name)
	for _, pair := range splitUnescaped(s) {
		pair = strings.NewReplacer(`\:`, ":", `\|`, "|").Replace(pair)
		if k, v, ok := strings.Cut(pair, ":"); ok {
			out.Set(k, S(v))
		} else {
			out.Set(pair, B(true))
		}
	}
	return out
}

// splitUnescaped is preg_split( '/(?<!\\\\)\|/', $s, -1, PREG_SPLIT_NO_EMPTY ).
func splitUnescaped(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '|' && (i == 0 || s[i-1] != '\\') {
			if i > start {
				out = append(out, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
	}
	return out
}

// ReplaceTags is GenerateBlocks_Dynamic_Tags::replace_tags() on a block's
// rendered content.
func (e *Env) ReplaceTags(content string, b *Block, ctx *Ctx) string {
	allowed := e.Host.Apply("generateblocks_dynamic_tags_allowed_blocks", List(tagBlocks...))
	if b.Name == "" || !InArray(b.Name, allowed) {
		return content
	}
	return e.replaceTags(content, b, b.PHP(), ctx)
}

// replaceTags is GenerateBlocks_Register_Dynamic_Tag::replace_tags(), with
// the block as PHP's callbacks are handed it.
func (e *Env) replaceTags(content string, b *Block, block V, ctx *Ctx) string {
	html := b.InnerHTML
	if html == "" {
		html = content
	}
	if !strings.Contains(html, "{{") {
		return content
	}
	if e.suppressed(ctx) {
		return e.emptyTags(content, html)
	}
	var matches [][]string
	if len(b.Inner) == 0 {
		matches = tagPattern.FindAllStringSubmatch(html, -1)
	} else {
		for _, s := range b.Content {
			if s != nil && strings.Contains(*s, "{{") {
				matches = append(matches, tagPattern.FindAllStringSubmatch(*s, -1)...)
			}
		}
	}
	present := newReplacements()
	kinds := map[string]string{}
	for _, m := range matches {
		def := findTag(m[1])
		full := maybePrependProtocol(html, m[0])
		options := ParseTagOptions(strings.TrimLeft(m[2], " "), m[1])
		replacement := def.call(e, options, ctx)
		og := replacement
		required := !options.Isset("required") || !options.Get("required").Is("false")
		args := Map("tag", m[1], "full_tag", full, "content", content, "block", block, "instance", none,
			"options", options, "supports", List(def.supports...))
		replaced := e.alterReplacement(S(replacement), b, full)
		replaced = e.Host.Apply("generateblocks_dynamic_tag_replacement", replaced, args)
		if required && !Truthy(replaced) {
			return ""
		}
		content = e.beforeTagReplace(content, def, options, b, ctx, full, replaced, S(og))
		content = e.Host.Apply("generateblocks_before_dynamic_tag_replace", S(content), Map("full_tag", full, "tag", m[1],
			"replacement", replaced, "og_replacement", og, "block", block, "instance", none, "options", options,
			"supports", List(def.supports...))).String()
		if !present.has(full) {
			present.add(full, replaced.String())
			kinds[full] = def.kind
		}
	}
	return e.replaceInContent(content, present)
}

func (e *Env) emptyTags(content, html string) string {
	r := newReplacements()
	for _, m := range tagPattern.FindAllStringSubmatch(html, -1) {
		r.add(m[0], "")
		r.add(maybePrependProtocol(html, m[0]), "")
	}
	return e.replaceInContent(content, r)
}

// suppressed is should_suppress_dynamic_data(): the post the content comes
// from was last saved by a user who may not author dynamic data.
func (e *Env) suppressed(ctx *Ctx) bool {
	id := ctx.Source
	if id == 0 {
		return false
	}
	return Truthy(e.Host.Call("get_post_meta", I(id), S("_generateblocks_untrusted_dynamic_content")))
}

func maybePrependProtocol(content, tag string) string {
	if strings.Contains(content, "http://"+tag) {
		tag = "http://" + tag
	}
	if strings.Contains(content, "https://"+tag) {
		tag = "https://" + tag
	}
	return tag
}

// replacements keep the order tags were found in, as PHP's array does.
type replacements struct {
	keys []string
	vals map[string]string
}

func newReplacements() *replacements { return &replacements{vals: map[string]string{}} }

func (r *replacements) has(k string) bool { _, ok := r.vals[k]; return ok }

func (r *replacements) add(k, v string) {
	if !r.has(k) {
		r.keys = append(r.keys, k)
	}
	r.vals[k] = v
}

// strtr is PHP's strtr() with an array: the longest keys first, each byte
// replaced once.
func strtr(s string, pairs map[string]string) string {
	if len(pairs) == 0 {
		return s
	}
	keys := make([]string, 0, len(pairs))
	for k := range pairs {
		if k != "" {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	var b strings.Builder
	for i := 0; i < len(s); {
		hit := false
		for _, k := range keys {
			if strings.HasPrefix(s[i:], k) {
				b.WriteString(pairs[k])
				i += len(k)
				hit = true
				break
			}
		}
		if !hit {
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String()
}

var eventHandler = regexp.MustCompile(`(?i)^on[a-z]+$`)

// replaceInContent is replace_tags_in_content(): attribute values escaped
// for their place, text replaced as is.
func (e *Env) replaceInContent(content string, r *replacements) string {
	present := map[string]string{}
	for _, k := range r.keys {
		if k != "" && strings.Contains(content, k) {
			present[k] = r.vals[k]
		}
	}
	if len(present) == 0 {
		return content
	}
	if !strings.Contains(content, "<") {
		return strtr(content, present)
	}
	p := NewTagProc(content, e.escURL)
	escaped := map[string]string{}
	updated := false
	blank := map[string]string{}
	for k := range present {
		blank[k] = ""
	}
	for p.NextTag("", "") {
		for _, name := range p.AttrNames() {
			if strings.Contains(name, "{{") || strings.Contains(name, "}}") {
				if p.RemoveAttr(name) {
					updated = true
				}
				continue
			}
			value := p.Attr(name)
			if value.K != Str {
				continue
			}
			has := false
			for k := range present {
				if strings.Contains(value.S, k) {
					has = true
					break
				}
			}
			if !has {
				continue
			}
			updated = true
			var esc string
			switch {
			case isURLAttribute(name):
				esc = e.escapedAttribute(name, S(strtr(value.S, present))).String()
			case eventHandler.MatchString(name):
				allowed := Truthy(e.Host.Apply("generateblocks_allow_dynamic_data_in_event_handlers", B(false),
					Map("attribute", name, "tags", tagsIn(value.S, present))))
				if allowed {
					js := map[string]string{}
					for k, v := range present {
						js[k] = e.Host.Call("esc_js", S(v)).String()
					}
					esc = EscHTML(strtr(value.S, js))
				} else {
					esc = EscHTML(strtr(value.S, blank))
				}
			case strings.EqualFold(name, "srcdoc"):
				esc = EscHTML(strtr(value.S, blank))
			default:
				esc = EscHTML(strtr(value.S, present))
			}
			sum := md5.Sum([]byte(name + "|" + value.S))
			ph := "#generateblocks-dynamic-tag-" + hex.EncodeToString(sum[:])
			for strings.Contains(content, ph) {
				ph += "x"
			}
			if !p.SetAttr(name, S(ph)) {
				p.RemoveAttr(name)
				continue
			}
			escaped[ph] = esc
		}
	}
	if updated {
		content = p.Updated()
	}
	content = strtr(content, present)
	if len(escaped) > 0 {
		content = strtr(content, escaped)
	}
	return content
}

func tagsIn(value string, present map[string]string) V {
	out := NewArray()
	keys := make([]string, 0, len(present))
	for k := range present {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if strings.Contains(value, k) {
			out.Push(S(k))
		}
	}
	return out
}

// isURLAttribute is generateblocks_is_url_attribute().
func isURLAttribute(name string) bool {
	switch strings.ToLower(name) {
	case "href", "src", "action", "formaction", "xlink:href":
		return true
	}
	return false
}

// escapedAttribute is generateblocks_get_escaped_html_attribute().
func (e *Env) escapedAttribute(name string, v V) V {
	if !isURLAttribute(name) {
		return v
	}
	s := v.String()
	if Truthy(v) {
		s = e.doShortcode(s)
	}
	return S(e.escURL(s))
}

func (e *Env) doShortcode(s string) string {
	if !strings.Contains(s, "[") {
		return s
	}
	if out := e.Host.Call("do_shortcode", S(s)); out.K == Str {
		return out.S
	}
	return s
}

// alterReplacement is GenerateBlocks_Dynamic_Tags::alter_replacement().
func (e *Env) alterReplacement(r V, b *Block, full string) V {
	if b.Name != "generateblocks/media" {
		return r
	}
	src := b.Attrs.At("htmlAttributes", "src")
	if Truthy(src) && src.String() == full && r.IsNumeric() {
		if url := e.Host.Call("wp_get_attachment_url", I(r.Int())); Truthy(url) {
			return url
		}
	}
	return r
}

// beforeTagReplace is GenerateBlocks_Dynamic_Tags::before_tag_replace().
func (e *Env) beforeTagReplace(content string, def *tagDef, options V, b *Block, ctx *Ctx, full string, replaced, og V) string {
	if contains(def.supports, "instant-pagination") && ctx.Query != nil && ctx.Query.PaginationType == "instant" {
		p := NewTagProc(content, e.escURL)
		if p.NextTag("a", "") {
			p.SetAttr("data-gb-router-target", S("query-"+ctx.Query.ID))
			p.SetAttr("data-gb-prefetch", B(true))
			content = p.Updated()
		}
	}
	if b.Name != "generateblocks/media" {
		return content
	}
	src := b.Attrs.At("htmlAttributes", "src")
	if !Truthy(src) || src.String() != full {
		return content
	}
	p := NewTagProc(content, e.escURL)
	if !p.NextTag("img", "") {
		return content
	}
	var id V
	if og.IsNumeric() {
		id = og
	} else if (def.name == "featured_image" || def.name == "media") && (!options.Isset("key") || options.Get("key").Is("url")) {
		o := options.Copy()
		o.Set("key", S("id"))
		id = S(def.call(e, o, ctx))
	}
	if !Truthy(id) {
		return content
	}
	p.SetAttr("data-media-id", id)
	if !Truthy(p.Attr("alt")) {
		p.SetAttr("alt", e.Host.Call("get_post_meta", I(id.Int()), S("_wp_attachment_image_alt")))
	}
	return p.Updated()
}

// tagID is GenerateBlocks_Dynamic_Tags::get_id() for a post.
func (e *Env) tagID(o V, ctx *Ctx) int64 {
	id := ctx.PostID
	if o.Isset("id") {
		id = absint(o.Get("id")).Int()
	}
	return e.Host.Apply("generateblocks_dynamic_tag_id", I(id), o, none).Int()
}

// output is GenerateBlocks_Dynamic_Tag_Callbacks::output().
func (e *Env) tagOutput(out string, o V, ctx *Ctx) string {
	raw := out
	out = e.withTrunc(out, o)
	out = e.withReplace(out, o)
	out = withTrim(out, o)
	out = withCase(out, o)
	out = e.withLink(out, o, ctx)
	return e.Host.Apply("generateblocks_dynamic_tag_output", S(out), o, S(raw)).String()
}

func (e *Env) withTrunc(out string, o V) string {
	if Empty(o.Get("trunc")) {
		return out
	}
	parts := strings.Split(o.Get("trunc").String(), ",")
	if len(parts) > 1 && parts[1] != "" && strings.HasPrefix(parts[1], "words") {
		return trimWords(out, int(S(parts[0]).Int()))
	}
	n := int(o.Get("trunc").Int())
	result := substr(out, 0, n)
	if result != out && strings.Contains(result, "<") {
		result = e.Host.Call("wp_kses_post", S(result)).String()
	}
	return result
}

// trimWords is wp_trim_words( $text, $n, ” ).
func trimWords(text string, n int) string {
	if n <= 0 {
		n = 55
	}
	words := strings.FieldsFunc(StripAllTags(text), func(r rune) bool { return r == ' ' || r == '\n' || r == '\r' || r == '\t' })
	if len(words) > n {
		words = words[:n]
	}
	return strings.Join(words, " ")
}

func (e *Env) withReplace(out string, o V) string {
	if Empty(o.Get("replace")) {
		return out
	}
	var parts []string
	for _, str := range strings.Split(o.Get("replace").String(), ",") {
		var b strings.Builder
		escaped := false
		for i := 0; i < len(str); i++ {
			c := str[i]
			switch {
			case escaped:
				b.WriteByte(c)
				escaped = false
			case c == '\\':
				escaped = true
			case c != '"' && c != '\'':
				b.WriteByte(c)
			}
		}
		parts = append(parts, b.String())
	}
	if len(parts) != 2 {
		return out
	}
	result := out
	if parts[0] != "" {
		result = strings.ReplaceAll(out, parts[0], parts[1])
	}
	if result != out && strings.Contains(result, "<") {
		result = e.Host.Call("wp_kses_post", S(result)).String()
	}
	return result
}

func withTrim(out string, o V) string {
	if Empty(o.Get("trim")) {
		return out
	}
	const cut = " \t\n\r\x00\x0b"
	switch o.Get("trim").String() {
	case "left":
		return strings.TrimLeft(out, cut)
	case "right":
		return strings.TrimRight(out, cut)
	}
	return strings.Trim(out, cut)
}

func withCase(out string, o V) string {
	if Empty(o.Get("case")) {
		return out
	}
	switch o.Get("case").String() {
	case "lower":
		return asciiLower(out)
	case "upper":
		return asciiUpper(out)
	case "title":
		return ucwords(out)
	}
	return out
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

func asciiUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}

// ucwords is PHP's ucwords() with its default delimiters.
func ucwords(s string) string {
	b := []byte(s)
	up := true
	for i, c := range b {
		if up && c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
		up = c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' || c == '\v'
	}
	return string(b)
}

func (e *Env) withLink(out string, o V, ctx *Ctx) string {
	if Empty(o.Get("link")) {
		return out
	}
	id := e.tagID(o, ctx)
	parts := strings.Split(o.Get("link").String(), ",")
	url := ""
	switch parts[0] {
	case "post":
		url = e.Host.Call("get_permalink", I(id)).String()
	case "comments":
		url = e.commentsLink(id)
	case "author_archive":
		if p, ok := e.Host.Post(id); ok {
			url = e.Host.Call("get_author_posts_url", I(p.Author)).String()
		}
	}
	if url != "" && url != "0" {
		out = `<a href="` + e.escURL(url) + `">` + out + "</a>"
	}
	return out
}

func (e *Env) tagTitle(o V, ctx *Ctx) string {
	id := e.tagID(o, ctx)
	if id == 0 {
		return e.tagOutput("", o, ctx)
	}
	return e.tagOutput(e.Host.Call("the_title_attribute", I(id)).String(), o, ctx)
}

func (e *Env) tagPermalink(o V, ctx *Ctx) string {
	id := e.tagID(o, ctx)
	if id == 0 {
		return e.tagOutput("", o, ctx)
	}
	link := e.Host.Call("get_permalink", I(id))
	if link.K != Str {
		link = S("")
	}
	return e.tagOutput(link.S, o, ctx)
}

// tagExcerpt is get_post_excerpt(): the excerpt with GenerateBlocks's read
// more text in place of the theme's unless useTheme is set.
func (e *Env) tagExcerpt(o V, ctx *Ctx) string {
	id := e.tagID(o, ctx)
	if id == 0 || e.excerpting[id] {
		return e.tagOutput("", o, ctx)
	}
	e.excerpting[id] = true
	defer delete(e.excerpting, id)
	out := e.Host.Call("get_the_excerpt", I(id)).String()
	p, _ := e.Host.Post(id)
	if p.Excerpt == "" {
		const more = " [&hellip;]"
		trimmed := strings.HasSuffix(out, more)
		out = strings.TrimSuffix(out, more)
		if o.Isset("length") {
			if words := strings.Fields(out); int64(len(words)) > o.Get("length").Int() && o.Get("length").Int() >= 0 {
				out = strings.Join(words[:o.Get("length").Int()], " ")
				trimmed = true
			}
		}
		if trimmed {
			if o.Isset("useTheme") {
				out += more
			} else {
				out += e.moreText(o, ctx)
			}
		}
	}
	return e.tagOutput(out, o, ctx)
}

// moreText is the excerpt_more filter get_post_excerpt() adds: a link to
// the global post, whichever post the excerpt is of.
func (e *Env) moreText(o V, ctx *Ctx) string {
	pre := o.Get("pre").String()
	more := o.Get("readMore").String()
	if more == "" {
		return pre
	}
	title := e.Host.Call("the_title_attribute", I(ctx.PostID)).String()
	link := e.Host.Call("wp_kses_post", S(pre)).String() + `<a class="gb-dynamic-read-more" href="` +
		e.escURL(e.Host.Call("get_permalink", I(ctx.PostID)).String()) + `" aria-label="More on ` + title + `">` +
		e.Host.Call("wp_kses_post", S(more)).String() + "</a>"
	return e.Host.Apply("generateblocks_dynamic_excerpt_more_link", S(link)).String()
}

func (e *Env) tagDate(o V, ctx *Ctx) string {
	id := e.tagID(o, ctx)
	p, ok := e.Host.Post(id)
	if id == 0 || !ok {
		return e.tagOutput("", o, ctx)
	}
	format := o.Get("dateFormat").String()
	if format == "" {
		format = e.Host.Call("get_option", S("date_format")).String()
	}
	local := func(gmt string) V { return e.Host.Call("get_date_from_gmt", S(gmt)) }
	published := e.Host.Call("mysql2date", S(format), local(p.DateGMT)).String()
	modified := e.Host.Call("mysql2date", S(format), local(p.ModifiedGMT)).String()
	out := published
	switch o.Get("type").String() {
	case "modified":
		out = modified
	case "modifiedOnly":
		if modified == published {
			out = ""
		}
	}
	return e.tagOutput(out, o, ctx)
}

func (e *Env) tagFeaturedImage(o V, ctx *Ctx) string {
	id := e.tagID(o, ctx)
	if id == 0 {
		return e.tagOutput("", o, ctx)
	}
	image := e.Host.Call("get_post_thumbnail_id", I(id)).Int()
	if image == 0 {
		return e.tagOutput("", o, ctx)
	}
	size := o.Get("size")
	if size.K == Null {
		size = S("full")
	}
	src := e.imageSrc(I(image), size)
	if src == nil {
		return e.tagOutput("", o, ctx)
	}
	return e.tagOutput(e.mediaKey(o.Get("key").String(), image, src[0]), o, ctx)
}

func (e *Env) mediaKey(key string, id int64, url string) string {
	switch key {
	case "id":
		return strconv.FormatInt(id, 10)
	case "alt":
		return e.Host.Call("get_post_meta", I(id), S("_wp_attachment_image_alt")).String()
	case "caption":
		return e.Host.Call("get_post_field", S("post_excerpt"), I(id)).String()
	case "description":
		return e.Host.Call("get_post_field", S("post_content"), I(id)).String()
	case "title":
		return e.Host.Call("the_title_attribute", I(id)).String()
	}
	return url
}

// tagPostMeta answers no value: the host grants no meta keys it does not know.
func (e *Env) tagPostMeta(o V, ctx *Ctx) string { return e.tagOutput("", o, ctx) }

// safeUserMeta is get_safe_user_meta_keys() unfiltered.
var safeUserMeta = []string{"description", "first_name", "last_name", "nickname", "display_name", "user_nicename", "user_url", "locale", "show_admin_bar_front"}

func (e *Env) tagAuthorMeta(o V, ctx *Ctx) string {
	id := e.tagID(o, ctx)
	key := o.Get("key").String()
	p, ok := e.Host.Post(id)
	if id == 0 || !ok || p.Author == 0 || key == "" || !contains(safeUserMeta, key) {
		return e.tagOutput("", o, ctx)
	}
	value := e.Host.Call("get_the_author_meta", S(key), I(p.Author)).String()
	return e.tagOutput(e.Host.Call("wp_kses_post", S(value)).String(), o, ctx)
}

func (e *Env) commentCount(id int64) int64 {
	return e.Host.Call("get_post_field", S("comment_count"), I(id)).Int()
}

func (e *Env) tagCommentsCount(o V, ctx *Ctx) string {
	id := e.tagID(o, ctx)
	if id == 0 {
		return e.tagOutput("", o, ctx)
	}
	none, single, multi := S("No comments"), S("1 comment"), S("% comments")
	if o.Isset("none") {
		none = o.Get("none")
	}
	if o.Isset("single") {
		single = o.Get("single")
	}
	if o.Isset("multiple") {
		multi = o.Get("multiple")
	}
	n := e.commentCount(id)
	open := e.Host.Call("get_post_field", S("comment_status"), I(id)).Is("open")
	out := none.String()
	if open || n > 0 {
		if none.String() == "" && n < 1 {
			return e.tagOutput("", o, ctx)
		}
		switch {
		case n > 1:
			out = strings.ReplaceAll(multi.String(), "%", numberFormat(n))
		case n == 0:
			out = none.String()
		default:
			out = single.String()
		}
	}
	return e.tagOutput(out, o, ctx)
}

// commentsLink is get_comments_link().
func (e *Env) commentsLink(id int64) string {
	hash := "#respond"
	if e.commentCount(id) > 0 {
		hash = "#comments"
	}
	link := e.Host.Call("get_permalink", I(id))
	if link.K != Str {
		return hash
	}
	return link.S + hash
}

func (e *Env) tagCommentsURL(o V, ctx *Ctx) string {
	id := e.tagID(o, ctx)
	if id == 0 {
		return e.tagOutput("", o, ctx)
	}
	return e.tagOutput(e.commentsLink(id), o, ctx)
}

func (e *Env) tagAuthorArchive(o V, ctx *Ctx) string {
	id := e.tagID(o, ctx)
	p, ok := e.Host.Post(id)
	if id == 0 || !ok || p.Author == 0 {
		return e.tagOutput("", o, ctx)
	}
	return e.tagOutput(e.Host.Call("get_author_posts_url", I(p.Author)).String(), o, ctx)
}

func (e *Env) tagAvatar(o V, ctx *Ctx) string {
	id := e.tagID(o, ctx)
	p, ok := e.Host.Post(id)
	if !ok || p.Author == 0 {
		return e.tagOutput("", o, ctx)
	}
	args := NewArray()
	for _, k := range [][2]string{{"size", "size"}, {"default", "default"}, {"forceDefault", "force_default"}, {"rating", "rating"}} {
		if Truthy(o.Get(k[0])) {
			args.Set(k[1], o.Get(k[0]))
		}
	}
	return e.tagOutput(e.Host.Call("get_avatar_url", I(p.Author), args).String(), o, ctx)
}

func (e *Env) tagTermList(o V, ctx *Ctx) string {
	id := e.tagID(o, ctx)
	if id == 0 {
		return e.tagOutput("", o, ctx)
	}
	tax := o.Get("tax").String()
	sep := ""
	if Truthy(o.Get("sep")) {
		sep = o.Get("sep").String()
	}
	terms := e.Host.Call("get_the_terms", I(id), S(tax))
	if !Truthy(terms) || terms.K != Arr {
		return e.tagOutput("", o, ctx)
	}
	link := Truthy(o.Get("link"))
	items := NewArray()
	for _, t := range terms.Values() {
		name := e.Host.Call("wp_kses_post", t.Get("name")).String()
		if !link {
			items.Push(S("<span>" + name + "</span>"))
			continue
		}
		url := e.Host.Call("get_term_link", I(t.Get("term_id").Int()), S(tax))
		if url.K != Str {
			continue
		}
		items.Push(S(`<a href="` + e.escURL(url.S) + `" rel="tag">` + name + "</a>"))
		items = e.Host.Apply("term_links-"+tax, items)
	}
	parts := []string{}
	for _, v := range items.Values() {
		parts = append(parts, v.String())
	}
	return e.tagOutput(strings.Join(parts, sep), o, ctx)
}

func (e *Env) pageKey(ctx *Ctx) (string, int64) {
	key := "query-page"
	if ctx.Query != nil && ctx.Query.ID != "" {
		key = "query-" + ctx.Query.ID + "-page"
	}
	page := int64(1)
	if v := e.Host.GetParam(key); Truthy(v) {
		page = v.Int()
	}
	return key, page
}

func (e *Env) tagPrevious(o V, ctx *Ctx) string {
	key, page := e.pageKey(ctx)
	out := ""
	if ctx.Query != nil && !ctx.Query.Inherit && page != 1 {
		out = e.escURL(e.addQueryArg(key, strconv.FormatInt(page-1, 10)))
	}
	if !e.safeRequestURL(out) {
		out = ""
	}
	return e.tagOutput(out, o, ctx)
}

func (e *Env) tagNext(o V, ctx *Ctx) string {
	key, page := e.pageKey(ctx)
	out := ""
	if ctx.Query != nil && !ctx.Query.Inherit && ctx.Query.Found != nil {
		max := ctx.Query.Found.MaxPages
		if max >= page+1 && max != 0 && max != page {
			out = e.escURL(e.addQueryArg(key, strconv.FormatInt(page+1, 10)))
		}
	}
	if !e.safeRequestURL(out) {
		out = ""
	}
	return e.tagOutput(out, o, ctx)
}

func (e *Env) tagMedia(o V, ctx *Ctx) string {
	id := e.tagID(o, ctx)
	if id == 0 {
		return e.tagOutput("", o, ctx)
	}
	key := o.Get("key").String()
	url := ""
	if key == "" || key == "url" || mediaKeyUnknown(key) {
		if u := e.Host.Call("wp_get_attachment_url", I(id)); u.K == Str {
			url = u.S
		}
	}
	return e.tagOutput(e.mediaKey(key, id, url), o, ctx)
}

func mediaKeyUnknown(key string) bool {
	switch key {
	case "id", "alt", "caption", "description", "title":
		return false
	}
	return true
}

// numberFormat is number_format_i18n() for English: thousands with commas.
func numberFormat(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}
