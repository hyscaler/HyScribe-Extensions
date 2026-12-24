// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"regexp"
	"strings"
)

// TOCOptions are getTOC()'s `$options`: a nil field is a key not set.
type TOCOptions struct {
	HeaderLabel    *string
	NoLabel        bool
	NoToggle       bool
	HideByDefault  *bool
	NoCounter      bool
	ViewMore       any
	Class          string
	Wrapping       *string
	Columns        *int64
	WordCountLimit any
	BoxTitle       string
}

const nl = "\n"

// versionClass is the version as the containers' classes carry it.
var versionClass = strings.ReplaceAll(Version, ".", "_")

// TOC is getTOC( $options ), then the filter that shows the no heading
// text in place of an empty one.
func (p *Processor) TOC(o TOCOptions) string {
	return p.noHeadingText(p.toc(o))
}

func (p *Processor) noHeadingText(html string) string {
	if html != "" {
		return html
	}
	if p.opts.Is("no_heading_text", false, 1) && Truthy(p.opts.Get("no_heading_text_value", false)) {
		return `<div class="eztoc_no_heading_found">` + EscHTML(p.opts.Str("no_heading_text_value", false)) + `</div>`
	}
	return html
}

func (p *Processor) toc(o TOCOptions) string {
	if !p.hasItems {
		return ""
	}
	id := p.host.TheID()
	limit := int64(0)
	switch {
	case o.WordCountLimit != nil && Greater(o.WordCountLimit, 0):
		limit = Int(o.WordCountLimit)
	case Greater(p.host.Meta(id, "_ez-toc-word_count_limit"), 0):
		limit = Int(p.host.Meta(id, "_ez-toc-word_count_limit"))
	case Greater(p.opts.Get("word_count_limit", num(0)), 0):
		limit = Int(p.opts.Get("word_count_limit", num(0)))
	}
	if limit > 0 {
		content := ""
		if post, ok := p.host.Post(id); ok {
			content = post.Content
		}
		if WordCount(content) < limit {
			return ""
		}
	}
	class := []string{"ez-toc-v" + versionClass}
	wrapText := ""
	if p.opts.Has("toc_wrapping") {
		wrapText = "-text"
	}
	align := p.host.Meta(id, "_ez-toc-alignment")
	if !Truthy(align) || LooseEqual(align, "none") {
		align = p.opts.Get("wrapping", false)
	}
	if o.Wrapping != nil {
		align = *o.Wrapping
	}
	switch Str(align) {
	case "left":
		class = append(class, "ez-toc-wrap-left"+wrapText)
	case "right":
		class = append(class, "ez-toc-wrap-right"+wrapText)
	case "center":
		class = append(class, "ez-toc-wrap-center")
	}
	if o.Class != "" {
		class = append(class, strings.Split(o.Class, " ")...)
	}
	counter := !o.NoCounter
	if Truthy(p.host.Meta(id, "_ez-toc-hide_counter")) {
		counter = false
	}
	if counter {
		if p.opts.Has("show_hierarchy") {
			class = append(class, "counter-hierarchy")
		} else {
			class = append(class, "counter-flat")
		}
		switch {
		case p.opts.Is("heading-text-direction", "ltr", "ltr"):
			class = append(class, "ez-toc-counter")
		case p.opts.Is("heading-text-direction", "ltr", "rtl"):
			class = append(class, "ez-toc-counter-rtl")
		}
	}
	switch Str(p.opts.Get("theme", false)) {
	case "light-blue", "white", "black", "transparent", "grey", "custom":
		class = append(class, "ez-toc-"+Str(p.opts.Get("theme", false)))
	}
	class = append(class, "ez-toc-container-direction")
	if custom := p.opts.Str("css_container_class", ""); custom != "" {
		class = append(class, strings.Split(custom, " ")...)
	}
	var b strings.Builder
	b.WriteString(`<div id="ez-toc-container" class="` + strings.Join(cleanClasses(class), " ") + `">` + nl)
	if p.opts.Is("toc_loading", false, "js") {
		b.WriteString(p.jsHeading(o))
	} else {
		b.WriteString(p.cssHeading(o))
	}
	b.WriteString("<nav>" + p.List("ez-toc", &o) + "</nav>")
	b.WriteString("</div>" + nl)
	return b.String()
}

// cleanClasses is array_filter(), trim and sanitize_html_class() of a
// class list.
func cleanClasses(class []string) []string {
	var out []string
	for _, c := range class {
		if !Truthy(c) {
			continue
		}
		out = append(out, SanitizeHTMLClass(strings.Trim(c, " \t\n\r\x00\x0b")))
	}
	return out
}

var percentOctet = regexp.MustCompile(`%[a-fA-F0-9][a-fA-F0-9]`)

// SanitizeHTMLClass is sanitize_html_class().
func SanitizeHTMLClass(class string) string {
	class = percentOctet.ReplaceAllLiteralString(class, "")
	var b strings.Builder
	for i := 0; i < len(class); i++ {
		if c := class[i]; isDigit(c) || isAlpha(c) || c == '_' || c == '-' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func (p *Processor) boxTitle(o TOCOptions) string {
	title := o.BoxTitle
	if title == "" {
		title = p.opts.Str("box_title", "")
	}
	if !Truthy(title) {
		return ""
	}
	return `<div class="ez-toc-box-title">` + EscHTML(title) + `</div>` + nl
}

func (p *Processor) jsHeading(o TOCOptions) string {
	var b strings.Builder
	b.WriteString(p.boxTitle(o))
	b.WriteString(`<div class="ez-toc-title-container">` + nl)
	show := p.opts.Has("show_heading_text")
	if o.NoLabel {
		show = false
	}
	if show {
		b.WriteString(p.titleTag("js", o))
	}
	b.WriteString(`<span class="ez-toc-title-toggle">`)
	toggle := p.opts.Has("visibility")
	if o.NoToggle {
		toggle = false
	}
	if toggle {
		b.WriteString(`<a href="#" class="ez-toc-pull-right ez-toc-btn ez-toc-btn-xs ez-toc-btn-default ez-toc-toggle" aria-label="Toggle Table of Content"><span class="ez-toc-js-icon-con">` +
			ToggleIcon(p.opts, "") + `</span></a>`)
	}
	b.WriteString(`</span>`)
	b.WriteString(`</div>` + nl)
	return b.String()
}

func (p *Processor) cssHeading(o TOCOptions) string {
	var b strings.Builder
	b.WriteString(p.boxTitle(o))
	label := ""
	if !o.NoLabel && p.opts.Has("show_heading_text") {
		label = p.titleTag("css", o)
		if !p.opts.Has("visibility") {
			b.WriteString(`<div class="ez-toc-title-container">` + label + `</div>`)
		}
	}
	if o.NoToggle || !p.opts.Has("visibility") {
		return b.String()
	}
	id := p.host.Uniqid()
	hideStyle := ""
	if p.opts.Has("exclude_css") {
		hideStyle = "style='display:none'"
	}
	view := ""
	if LooseEqual(p.opts.Get("visibility_hide_by_default", false), true) {
		view = "checked"
	}
	if LooseEqual(true, p.host.Meta(p.post.ID, "_ez-toc-visibility_hide_by_default")) {
		view = "checked"
	}
	if o.HideByDefault != nil {
		if *o.HideByDefault {
			view = "checked"
		} else {
			view = ""
		}
	}
	icon := ToggleIcon(p.opts, "")
	input := `<input type="checkbox" ` + hideStyle + ` id="ez-toc-cssicon-toggle-item-` + id + `" ` + view
	if p.opts.Has("visibility_on_header_text") {
		b.WriteString(`<label for="ez-toc-cssicon-toggle-item-` + id + `" class="ez-toc-cssicon-toggle-label">` + label + icon + `</label>` + input + ` />`)
	} else {
		b.WriteString(label + `<label for="ez-toc-cssicon-toggle-item-` + id + `" class="ez-toc-cssicon-toggle-label">` + icon + `</label>` +
			input + ` aria-label="Toggle" />`)
	}
	return b.String()
}

// titleTag is get_toc_title_tag( $type, $options ).
func (p *Processor) titleTag(kind string, o TOCOptions) string {
	title := p.opts.Str("heading_text", false)
	title = strings.ReplaceAll(title, "%PAGE_TITLE%", p.host.Title())
	title = strings.ReplaceAll(title, "%PAGE_NAME%", p.host.Title())
	if label := p.host.Meta(p.host.TheID(), "_ez-toc-header-label"); Truthy(label) {
		title = Str(label)
	}
	if o.HeaderLabel != nil {
		title = *o.HeaderLabel
	}
	tag := p.opts.Str("heading_text_tag", false)
	if !Truthy(tag) {
		tag = "p"
	}
	classes, style := "ez-toc-title", "cursor:inherit"
	if kind == "sticky" {
		classes = "ez-toc-sticky-title"
	}
	if kind == "js" && p.opts.Has("visibility_on_header_text") {
		classes += " ez-toc-toggle"
		style = "cursor:pointer"
	}
	switch tag {
	case "div", "label", "span":
	default:
		tag = "p"
	}
	return "<" + tag + ` class="` + EscAttr(classes) + `" style="` + EscAttr(style) + `">` + EscHTML(title) + "</" + tag + ">" + nl
}

// ToggleIcon is ezTOC::get_toc_toggle_icon( $type ).
func ToggleIcon(opts Options, kind string) string {
	color := "#000000"
	if opts.Has("custom_title_colour") {
		color = opts.Str("custom_title_colour", false)
	}
	span := ""
	if opts.Is("toc_loading", false, "css") && kind != "widget-with-visibility_on_header_text" {
		span = "ez-toc-cssicon"
	}
	c := EscAttr(color)
	return `<span class="` + EscAttr(span) + `"><span class="eztoc-hide" style="display:none;">Toggle</span><span class="ez-toc-icon-toggle-span"><svg style="fill: ` + c + `;color:` + c +
		`" xmlns="http://www.w3.org/2000/svg" class="list-377408" width="20px" height="20px" viewBox="0 0 24 24" fill="none"><path d="M6 6H4v2h2V6zm14 0H8v2h12V6zM4 11h2v2H4v-2zm16 0H8v2h12v-2zM4 16h2v2H4v-2zm16 0H8v2h12v-2z" fill="currentColor"></path></svg><svg style="fill: ` +
		c + `;color:` + c + `" class="arrow-unsorted-368013" xmlns="http://www.w3.org/2000/svg" width="10px" height="10px" viewBox="0 0 24 24" version="1.2" baseProfile="tiny"><path d="M18.2 9.3l-6.2-6.3-6.2 6.3c-.2.2-.3.4-.3.7s.1.5.3.7c.2.2.4.3.7.3h11c.3 0 .5-.1.7-.3.2-.2.3-.5.3-.7s-.1-.5-.3-.7zM5.8 14.7l6.2 6.3 6.2-6.3c.2-.2.3-.5.3-.7s-.1-.5-.3-.7c-.2-.2-.4-.3-.7-.3h-11c-.3 0-.5.1-.7.3-.2.2-.3.5-.3.7s.1.5.3.7z"/></svg></span></span>`
}

// List is getTOCList( $prefix, $options ): the list, empty when the post
// has no items.
func (p *Processor) List(prefix string, o *TOCOptions) string {
	if !p.hasItems {
		return ""
	}
	var viewMore any
	if o != nil {
		viewMore = o.ViewMore
	}
	html := ""
	if headings := p.flat(); len(headings) > 0 {
		html = p.createTOC(1, headings, prefix, viewMore)
	}
	byDevice := p.opts.Get("visibility_hide_by_device", strs("mobile", "desktop"))
	if m := p.host.Meta(p.post.ID, "_ez-toc-visibility_hide_by_device"); Truthy(m) {
		byDevice = m
	}
	js := p.opts.Is("toc_loading", false, "js") && p.opts.Has("visibility")
	hidden := ""
	if p.opts.Has("visibility_hide_by_default") && js {
		hidden = "eztoc-toggle-hide-by-default"
	}
	if Truthy(p.host.Meta(p.post.ID, "_ez-toc-visibility_hide_by_default")) && js {
		hidden = "eztoc-toggle-hide-by-default"
	}
	if o != nil && o.HideByDefault != nil {
		switch {
		case *o.HideByDefault && js:
			hidden = "eztoc-toggle-hide-by-default"
		case !*o.HideByDefault:
			hidden = ""
		}
	}
	if hidden != "" {
		device := "desktop"
		if IsMobile(p.host) {
			device = "mobile"
		}
		if !InArray(device, byDevice, false) {
			hidden = ""
		}
	}
	columns := Absint(p.opts.Get("toc_columns", num(1)))
	if o != nil && o.Columns != nil {
		columns = *o.Columns
	}
	columnClass := ""
	if columns > 1 {
		columnClass = " ez-toc-columns-" + Str(columns)
	}
	return "<ul class='" + prefix + "-list " + prefix + "-list-level-1" + columnClass + " " + hidden + "' >" + html + "</ul>"
}

// title is a heading's text in the list.
func (p *Processor) title(m Heading, breaks bool) string {
	title := m.Match
	if m.HasAlternate {
		title = m.Alternate
	}
	if breaks && !p.opts.Has("prsrv_line_brk") {
		title = br2(title, " ")
	}
	title = p.truncate(title)
	return p.stripTitle(title)
}

// truncate is the plugin's own `ez_toc_title` filter.
func (p *Processor) truncate(heading string) string {
	switch {
	case p.opts.Is("truncate_headings", false, "words") && p.opts.Has("truncate_headings_words"):
		return TrimWords(heading, Int(p.opts.Get("truncate_headings_words", false)))
	case p.opts.Is("truncate_headings", false, "special") && p.opts.Has("truncate_headings_special"):
		sep := p.opts.Str("truncate_headings_special", false)
		if before, _, ok := strings.Cut(heading, sep); ok && before != "" {
			return Trim(before)
		}
	}
	return heading
}

// stripTitle is eztoc_wp_strip_all_tags(), which keeps `<br>` when line
// breaks are preserved.
func (p *Processor) stripTitle(text string) string {
	text = stripScriptStyle(text)
	if p.opts.Has("prsrv_line_brk") {
		text = StripTagsAllow(text, "br")
	} else {
		text = StripAllTags(text)
	}
	return Trim(text)
}

func (p *Processor) createTOC(page int, matches []Heading, prefix string, viewMore any) string {
	var b strings.Builder
	css := p.opts.Is("toc_loading", false, "css")
	if p.opts.Has("show_hierarchy") {
		depth := 100
		for _, m := range matches {
			if l := int(Int(m.Level)); depth > l {
				depth = l
			}
		}
		minimum := depth
		for i, m := range matches {
			level := int(Int(m.Level))
			if depth == level {
				b.WriteString("<li class='" + prefix + "-page-" + itoa(page) + " " + prefix + "-heading-level-" + itoa(depth) + "'>")
			}
			for ; depth < level; depth++ {
				b.WriteString("<ul class='" + prefix + "-list-level-" + m.Level + "' ><li class='" + prefix + "-heading-level-" + m.Level + "'>")
			}
			b.WriteString(p.anchor(m.Page, m.ID, p.title(m, true), i+1))
			if i != len(matches)-1 {
				next := int(Int(matches[i+1].Level))
				for ; depth > next; depth-- {
					b.WriteString("</li></ul>")
				}
				if depth == next {
					b.WriteString("</li>")
				}
				continue
			}
			for ; depth >= minimum; depth-- {
				b.WriteString("</li>")
				if depth != minimum {
					b.WriteString("</ul>")
				}
			}
		}
		return b.String()
	}
	if viewMore != nil && Greater(viewMore, 0) {
		for i, m := range matches {
			count := i + 1
			title := p.title(m, false)
			if lessOrEqual(int64(count), viewMore) {
				b.WriteString("<li class='" + prefix + "-page-" + itoa(page) + "'>")
				b.WriteString(p.anchor(m.Page, m.ID, title, count))
				b.WriteString("</li>")
				continue
			}
			detect, last := "", false
			if css && LooseEqual(int64(i), viewMore) {
				b.WriteString(`</ul><input type="checkbox" id="ez-toc-more-toggle-css"/><ul class="ez-toc-more-wrp" style="--start: ` + itoa(i) + `">`)
			}
			if i == len(matches)-1 {
				detect, last = "m-last", true
			}
			b.WriteString("<li class='" + prefix + "-page-" + itoa(page) + " ez-toc-more-link " + detect + "'>")
			b.WriteString(p.anchor(m.Page, m.ID, title, count))
			b.WriteString("</li>")
			if last && css {
				b.WriteString("</ul>")
			}
		}
		return b.String()
	}
	for i, m := range matches {
		b.WriteString("<li class='" + prefix + "-page-" + itoa(page) + "'>")
		b.WriteString(p.anchor(m.Page, m.ID, p.title(m, false), i+1))
		b.WriteString("</li>")
	}
	return b.String()
}

// anchor is createTOCItemAnchor().
func (p *Processor) anchor(page int, id, title string, count int) string {
	if p.opts.Has("remove_special_chars_from_title") {
		title = strings.ReplaceAll(title, ":", "")
	}
	attr := "href"
	if p.opts.Is("toc_loading", false, "js") && p.opts.Has("smooth_scroll") && p.opts.Has("avoid_anch_jump") {
		attr = `href="#" data-href`
	}
	if p.opts.Has("disable_toc_links") {
		return `<a class=" ez-toc-heading-` + itoa(count) + `" role="button" >` + title + `</a>`
	}
	rel := ""
	if p.opts.Has("nofollow_toc_links") {
		rel = ` rel="nofollow"`
	}
	return `<a class="ez-toc-link ez-toc-heading-` + itoa(count) + `" ` + attr + `="` + p.host.EscURL(p.url(id, page)) + `"` + rel + ` >` + title + `</a>`
}

// url is createTOCItemURL().
func (p *Processor) url(id string, page int) string {
	if page == p.currentPage() && p.post.ID == p.queriedID {
		if p.opts.Has("add_self_reference_link") {
			return trailingSlash(p.permalink) + "#" + id
		}
		prefix := ""
		if p.opts.Has("add_request_uri") {
			// esc_url_raw() here and esc_url() of the whole come to
			// esc_url() of the whole.
			prefix = p.host.Server("REQUEST_URI")
		}
		return prefix + "#" + id
	}
	if page == 1 {
		if p.host.Is("is_category") || p.host.Is("is_tax") || p.host.Is("is_tag") {
			return "#" + id
		}
		return trailingSlash(p.permalink) + "#" + id
	}
	return trailingSlash(p.permalink) + itoa(page) + "/#" + id
}

// trailingSlash is trailingslashit().
func trailingSlash(s string) string { return strings.TrimRight(s, `/\`) + "/" }

// StickyTOC is get_sticky_toggle_toc().
func (p *Processor) StickyTOC() string {
	if !p.hasItems {
		return ""
	}
	class := []string{"ez-toc-sticky-v" + versionClass, "counter-flat"}
	if p.opts.Is("heading-text-direction", "ltr", "ltr") {
		class = append(class, "ez-toc-sticky-toggle-counter")
	}
	if p.opts.Is("heading-text-direction", "ltr", "rtl") {
		class = append(class, "ez-toc-sticky-toggle-counter-rtl")
	}
	closeIcon := `<a class="ez-toc-close-icon" href="#" role="button" onclick="ezTOC_hideBar(event)" aria-label="Close table of contents"><span aria-hidden="true">×</span></a>` + nl
	var b strings.Builder
	b.WriteString(`<div class="ez-toc-sticky-title-container">` + nl)
	if p.opts.Has("show_heading_text") {
		b.WriteString(p.titleTag("sticky", TOCOptions{}))
	}
	b.WriteString(closeIcon)
	b.WriteString(`</div>` + nl)
	b.WriteString(`<div id="ez-toc-sticky-container" class="ez-toc-sticky-container ` + strings.Join(cleanClasses(class), " ") + `">` + nl)
	b.WriteString("<nav class='ez-toc-sticky-toggle-direction'>" + p.List("ez-toc-sticky", nil) + "</nav>")
	b.WriteString(`</div>` + nl)
	return b.String()
}
