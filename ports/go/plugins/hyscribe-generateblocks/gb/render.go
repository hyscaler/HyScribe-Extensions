// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"path"
	"strconv"
	"strings"
)

// Ctx is what a block reads of where it renders: the post get_the_ID()
// answers, the post its content comes from, and the query context.
type Ctx struct {
	PostID    int64
	Source    int64
	Query     *QueryData // generateblocks/queryData
	QueryType string     // generateblocks/queryType, set inside a loop
	LoopIndex int64
}

// QueryData is the generateblocks/queryData context a Query block gives.
type QueryData struct {
	ID             string
	NoResults      bool
	Found          *Found
	Args           V
	Type           string
	Inherit        bool
	PaginationType string
}

// v2Defaults are the attribute defaults of each v2 block.json.
var v2Defaults = map[string]func() V{
	"element": func() V {
		return Map("uniqueId", "", "tagName", "", "styles", NewArray(), "css", "", "globalClasses", NewArray(),
			"htmlAttributes", NewArray(), "align", "")
	},
	"loop-item": func() V { return base() },
	"looper":    func() V { return base() },
	"media": func() V {
		v := base()
		v.Set("mediaId", I(0))
		v.Set("linkHtmlAttributes", NewArray())
		return v
	},
	"query-no-results": NewArray,
	"query-page-numbers": func() V {
		v := base()
		v.Set("midSize", I(3))
		return v
	},
	"query": func() V {
		v := base()
		for _, kv := range []struct {
			k string
			v V
		}{{"queryType", S("WP_Query")}, {"paginationType", S("standard")}, {"query", NewArray()},
			{"inheritQuery", B(false)}, {"showTemplateSelector", B(false)}} {
			v.Set(kv.k, kv.v)
		}
		return v
	},
	"shape": func() V {
		return Map("uniqueId", "", "styles", NewArray(), "css", "", "globalClasses", NewArray(), "htmlAttributes", NewArray())
	},
	"text": func() V {
		v := base()
		v.Set("iconLocation", S("before"))
		v.Set("iconOnly", B(false))
		return v
	},
}

func base() V {
	return Map("uniqueId", "", "tagName", "", "styles", NewArray(), "css", "", "globalClasses", NewArray(), "htmlAttributes", NewArray())
}

// attributes is WP_Block's attributes: the parsed ones over the block
// type's defaults; the legacy blocks have none.
func attributes(short string, attrs V) V {
	if attrs.K != Arr {
		attrs = NewArray()
	}
	d, ok := v2Defaults[short]
	if !ok {
		return attrs.Copy()
	}
	out := attrs.Copy()
	defaults := d()
	for i, k := range defaults.A.Keys {
		if !out.Exists(k) {
			out.Set(k, defaults.A.Vals[i])
		}
	}
	return out
}

// RenderBlock is what WordPress does with one of the plugin's blocks once
// its inner blocks are rendered: its render callback, then the plugin's
// render_block filters of priority 10.
func (e *Env) RenderBlock(content string, b *Block, ctx *Ctx) string {
	if !strings.HasPrefix(b.Name, "generateblocks/") {
		return content
	}
	content = e.callback(content, b, ctx)
	return e.ReplaceTags(content, b, ctx)
}

// Renders is whether RenderBlock or LateFilter may change a block of that
// name: every other block's content is left as it is.
func Renders(name string) bool { return strings.HasPrefix(name, "generateblocks") }

// LateFilter is the plugin's render_block filters of priority 20.
func (e *Env) LateFilter(content string, b *Block) string {
	if b.Name == "generateblocks/media" {
		content = e.mediaDimensions(content, b.Attrs)
	}
	html := b.Attrs.Get("htmlAttributes")
	link := b.Attrs.Get("linkHtmlAttributes")
	if Empty(html) && Empty(link) || !strings.HasPrefix(b.Name, "generateblocks") || isV1Name(b.Name) {
		return content
	}
	return e.withEscapedAttributes(content, html, link)
}

// mediaDimensions is late_filter_rendered_blocks()'s
// wp_img_tag_add_width_and_height_attr(): the size whose file the src
// names. The srcset and loading attributes are not added.
func (e *Env) mediaDimensions(content string, attrs V) string {
	id := attrs.Get("mediaId").Int()
	p := NewTagProc(content, e.escURL)
	if !p.NextTag("img", "") {
		return content
	}
	if id == 0 {
		id = p.Attr("data-media-id").Int()
	}
	if id <= 0 || !attrs.Get("tagName").Is("img") || strings.Contains(content, " width=") || strings.Contains(content, " height=") {
		return content
	}
	src := p.Attr("src").String()
	if src == "" || !Truthy(e.Host.Apply("wp_img_tag_add_width_and_height_attr", B(true), S(content), S(e.Host.Current().String()), I(id))) {
		return content
	}
	for _, size := range []string{"full", "thumbnail", "medium", "medium_large", "large"} {
		got := e.imageSrc(I(id), S(size))
		if len(got) < 3 || path.Base(got[0]) != path.Base(strings.SplitN(src, "?", 2)[0]) {
			continue
		}
		if got[1] == "0" || got[2] == "0" || got[1] == "" || got[2] == "" {
			return content
		}
		return strings.Replace(content, "<img", `<img width="`+got[1]+`" height="`+got[2]+`"`, 1)
	}
	return content
}

func isV1Name(name string) bool {
	switch name {
	case "generateblocks/button-container", "generateblocks/button", "generateblocks/container", "generateblocks/grid",
		"generateblocks/headline", "generateblocks/image", "generateblocks/query-loop":
		return true
	}
	return false
}

// withEscapedAttributes is generateblocks_with_escaped_attributes().
func (e *Env) withEscapedAttributes(content string, block, link V) string {
	max := 1
	if !Empty(link) && !Empty(block) {
		max = 2
	}
	p := NewTagProc(content, e.escURL)
	updated := false
	done := 0
	for done < max && p.NextTag("", "") {
		if p.Tag() == "STYLE" {
			continue
		}
		for _, name := range p.AttrNames() {
			value := e.escapedAttribute(name, p.Attr(name))
			if name == "download" {
				from := block
				if max == 2 && done == 0 {
					from = link
				}
				d := B(true)
				if from.Isset(name) {
					d = from.Get(name)
				}
				value = e.escapedAttribute(name, d)
			}
			p.SetAttr(name, value)
			updated = true
		}
		done++
	}
	if updated {
		return p.Updated()
	}
	return content
}

func (e *Env) didHead() bool { return e.Host.DidAction("wp_head") > 0 }

func (e *Env) callback(content string, b *Block, ctx *Ctx) string {
	short := strings.TrimPrefix(b.Name, "generateblocks/")
	attrs := attributes(short, b.Attrs)
	switch short {
	case "text", "element", "media", "shape":
		return e.MaybeAddBlockCSS(content, short, attrs, e.didHead())
	case "loop-item":
		if ctx.QueryType == "WP_Query" {
			p := NewTagProc(content, e.escURL)
			if tag := attrs.Get("tagName").String(); tag != "" && p.NextTag(tag, "") {
				p.SetAttr("class", S(p.Attr("class").String()+" "+strings.Join(e.postClass(ctx.PostID, ""), " ")))
				content = p.Updated()
			}
		}
		return e.MaybeAddBlockCSS(content, short, attrs, e.didHead())
	case "looper":
		return e.looper(content, b, attrs, ctx)
	case "query":
		return e.query(b, attrs, ctx)
	case "query-no-results":
		if ctx.Query == nil || !ctx.Query.NoResults {
			return ""
		}
		return content
	case "query-page-numbers":
		return e.pageNumbers(content, attrs, ctx)
	case "container", "grid", "button-container":
		if !Truthy(attrs.Get("isDynamic")) {
			return e.MaybeAddBlockCSS(content, short, attrs, e.didHead())
		}
		return e.dynamicLegacy(short, content, b, attrs)
	case "headline", "button", "image":
		return e.MaybeAddBlockCSS(content, short, attrs, e.didHead())
	}
	return content
}

// processedAttributes is generateblocks_get_processed_html_attributes().
func (e *Env) processedAttributes(html string) V {
	out := NewArray()
	p := NewTagProc(html, e.escURL)
	if p.NextTag("", "") {
		for _, name := range p.AttrNames() {
			out.Set(name, e.escapedAttribute(name, p.Attr(name)))
		}
	}
	return out
}

// backupAttributes is generateblocks_get_backup_html_attributes().
func backupAttributes(slug string, attrs V) V {
	var classes []string
	if Truthy(attrs.Get("className")) {
		classes = append(classes, attrs.Get("className").String())
	}
	if Truthy(attrs.Get("globalClasses")) {
		for _, c := range attrs.Get("globalClasses").Values() {
			classes = append(classes, c.String())
		}
	}
	if Truthy(attrs.Get("styles")) {
		classes = append(classes, slug+"-"+attrs.Get("uniqueId").String())
	}
	return Map("id", attrs.Get("anchor"), "class", strings.Join(classes, " "))
}

// Attr is generateblocks_attr().
func (e *Env) Attr(context string, attrs, settings V) string {
	attrs = ParseArgs(attrs, Map("class", sanitizeHTMLClass(context)))
	attrs = e.Host.Apply("generateblocks_attr_"+context, attrs, settings, S(context))
	var b strings.Builder
	for i, k := range attrs.A.Keys {
		v := attrs.A.Vals[i]
		if !Truthy(v) && !v.Is("0") {
			continue
		}
		if v.K == Bool {
			b.WriteString(EscHTML(k) + " ")
			continue
		}
		value := EscHTML(v.String())
		if isURLAttribute(k) {
			value = e.escURL(e.doShortcode(v.String()))
		}
		b.WriteString(EscHTML(k) + `="` + value + `" `)
	}
	out := e.Host.Apply("generateblocks_attr_"+context+"_output", S(b.String()), attrs, settings, S(context)).String()
	return trimPHP(out)
}

// sanitizeHTMLClass is sanitize_html_class() without a fallback.
func sanitizeHTMLClass(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-' {
			b.WriteByte(c)
		} else if c == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]) {
			i += 2
		}
	}
	return b.String()
}

func isHex(c byte) bool { return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }

// dynamicLegacy is the render callback of a legacy Container, Grid or
// Buttons block saved as dynamic.
func (e *Env) dynamicLegacy(short, content string, b *Block, attrs V) string {
	defaults := e.Defaults()
	switch short {
	case "grid":
		s := ParseArgs(attrs, defaults.Get("gridContainer"))
		classes := []string{"gb-grid-wrapper", "gb-grid-wrapper-" + s.Get("uniqueId").String()}
		if Truthy(s.Get("className")) {
			classes = append(classes, s.Get("className").String())
		}
		out := e.MaybeAddBlockCSS("", short, attrs, e.didHead())
		wrapper := Map("id", s.Get("anchor"), "class", strings.Join(classes, " "))
		if Truthy(s.Get("isQueryLoop")) {
			wrapper.Set("class", S(wrapper.Get("class").String()+" gb-query-loop-wrapper"))
		}
		return out + "<div " + e.Attr("grid-wrapper", wrapper, s) + ">" + content + "</div>"
	case "button-container":
		count := e.Host.Apply("generateblocks_button_count", I(int64(len(b.Inner))), attrs)
		if count.Int() == 0 && count.K == Int {
			return ""
		}
		s := ParseArgs(attrs, defaults.Get("buttonContainer"))
		classes := []string{"gb-button-wrapper", "gb-button-wrapper-" + s.Get("uniqueId").String()}
		if Truthy(s.Get("className")) {
			classes = append(classes, s.Get("className").String())
		}
		out := e.MaybeAddBlockCSS("", short, attrs, e.didHead())
		wrapper := Map("id", s.Get("anchor"), "class", strings.Join(classes, " "))
		if Truthy(s.Get("isPagination")) {
			wrapper.Set("class", S(wrapper.Get("class").String()+" gb-query-loop-pagination"))
		}
		return out + "<div " + e.Attr("button-container", wrapper, s) + ">" + content + "</div>"
	}
	return e.dynamicContainer(content, attrs)
}

var containerTags = []string{"div", "article", "section", "header", "footer", "aside", "a"}

func (e *Env) dynamicContainer(content string, attrs V) string {
	s := ParseArgs(attrs, e.Defaults().Get("container"))
	version := int64(1)
	if Truthy(s.Get("blockVersion")) {
		version = s.Get("blockVersion").Int()
	}
	inner := version < 3 || Truthy(s.Get("useInnerContainer"))
	id := s.Get("uniqueId").String()
	out := e.MaybeAddBlockCSS("", "container", attrs, e.didHead())
	if Truthy(s.Get("isGrid")) {
		item := Map("class", "gb-grid-column gb-grid-column-"+id)
		if Truthy(s.Get("isQueryLoopItem")) {
			item.Set("class", S(item.Get("class").String()+" "+strings.Join(e.postClass(e.currentPost(), "gb-query-loop-item"), " ")))
		}
		out += "<div " + e.Attr("grid-item", item, s) + ">"
	}
	classes := []string{"gb-container", "gb-container-" + id}
	if Truthy(s.Get("className")) {
		classes = append(classes, s.Get("className").String())
	}
	if !Truthy(s.Get("isGrid")) && Truthy(s.Get("align")) {
		classes = append(classes, "align"+s.Get("align").String())
	}
	tag := e.Host.Apply("generateblocks_container_tagname", s.Get("tagName"), attrs).String()
	allowed := e.Host.Apply("generateblocks_container_allowed_tagnames", List(containerTags...), attrs)
	if !inArrayLoose(S(tag), allowed) {
		tag = "div"
	}
	out = e.Host.Apply("generateblocks_before_container_open", S(out), attrs).String()
	wrapper := Map("id", s.Get("anchor"), "class", strings.Join(classes, " "))
	if Truthy(s.Get("isPagination")) {
		wrapper.Set("class", S(wrapper.Get("class").String()+" gb-query-loop-pagination"))
	}
	if hasBgImage(s) && Truthy(s.Get("bgImageInline")) {
		if url := e.bgImageURL(s); Truthy(url) {
			name := "background-image"
			if !s.At("bgOptions", "selector").Is("element") {
				name = "--" + name
			}
			wrapper.Set("style", S(name+": url("+e.escURL(url.String())+");"))
		}
	}
	out += "<" + tag + " " + e.Attr("container", wrapper, s) + ">"
	out = e.Host.Apply("generateblocks_after_container_open", S(out), attrs).String()
	if inner {
		out += `<div class="gb-inside-container">`
	}
	out = e.Host.Apply("generateblocks_inside_container", S(out), attrs).String()
	tail := shapeDividers("", s)
	if inner {
		tail = "</div>" + tail
	}
	end, grid := "</"+tag+">", ""
	if Truthy(s.Get("isGrid")) {
		grid = "</div>"
	}
	// The content, which holds the whole part of the page inside the
	// Container, is copied once where no callback reads the markup between.
	if !e.Host.Hooked("generateblocks_before_container_close") && !e.Host.Hooked("generateblocks_after_container_close") {
		return out + content + tail + end + grid
	}
	out = e.Host.Apply("generateblocks_before_container_close", S(out+content+tail), attrs).String()
	return e.Host.Apply("generateblocks_after_container_close", S(out+end), attrs).String() + grid
}

// shapeDividers is generateblocks_do_shape_divider().
func shapeDividers(out string, s V) string {
	if Empty(s.Get("shapeDividers")) {
		return out
	}
	out += `<div class="gb-shapes">`
	dividers := s.Get("shapeDividers")
	if dividers.K != Arr {
		dividers = Map("0", dividers)
	}
	for i, k := range dividers.A.Keys {
		shape := dividers.A.Vals[i].Get("shape")
		if Empty(shape) {
			continue
		}
		for _, svg := range svgShapes {
			if svg.key == shape.String() {
				n, _ := strconv.ParseInt(k, 10, 64)
				out += `<div class="gb-shape gb-shape-` + strconv.FormatInt(n+1, 10) + `">` + svg.svg + "</div>"
				break
			}
		}
	}
	return out + "</div>"
}

func (e *Env) currentPost() int64 { return e.Host.Call("get_the_ID").Int() }

// postClass is get_post_class( $css_class, $id ) for the taxonomies the
// host serves.
func (e *Env) postClass(id int64, extra string) []string {
	var classes []string
	if extra != "" {
		classes = append(classes, EscHTML(extra))
	}
	p, ok := e.Host.Post(id)
	if !ok {
		return classes
	}
	classes = append(classes, "post-"+strconv.FormatInt(p.ID, 10), p.Type, "type-"+p.Type, "status-"+p.Status)
	if p.Type == "post" {
		format := "standard"
		if terms := e.Host.Call("get_the_terms", I(id), S("post_format")); terms.K == Arr && terms.Len() > 0 {
			format = sanitizeHTMLClass(strings.TrimPrefix(terms.Values()[0].Get("slug").String(), "post-format-"))
		}
		classes = append(classes, "format-"+format)
	}
	if p.Type != "attachment" && e.Host.Call("get_post_thumbnail_id", I(id)).Int() > 0 {
		classes = append(classes, "has-post-thumbnail")
	}
	if inArrayLoose(I(id), e.Host.Call("get_option", S("sticky_posts"))) && Truthy(e.Host.Call("is_home")) &&
		!Truthy(e.Host.Call("is_paged")) {
		classes = append(classes, "sticky")
	}
	classes = append(classes, "hentry")
	if p.Type == "post" {
		for _, tax := range []string{"category", "post_tag", "post_format"} {
			terms := e.Host.Call("get_the_terms", I(id), S(tax))
			if terms.K != Arr {
				continue
			}
			for _, t := range terms.Values() {
				slug := t.Get("slug").String()
				if slug == "" {
					continue
				}
				class := sanitizeHTMLClass(slug)
				if class == "" {
					class = t.Get("term_id").String()
				}
				if S(class).IsNumeric() || strings.Trim(class, "-") == "" {
					class = t.Get("term_id").String()
				}
				if tax == "post_tag" {
					classes = append(classes, "tag-"+class)
				} else {
					c := sanitizeHTMLClass(tax + "-" + class)
					if c == "" {
						c = tax + "-" + t.Get("term_id").String()
					}
					classes = append(classes, c)
				}
			}
		}
	}
	for i, c := range classes {
		classes[i] = EscHTML(c)
	}
	var out []string
	seen := map[string]bool{}
	for _, c := range classes {
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}
