// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// marker is what [toc] leaves where the table of contents goes.
const marker = "<!--TOC-->"

// IsEligible is is_eligible(): whether this request gets a table of
// contents, hasShortcode when the content already holds [toc]'s marker.
func (p *Plugin) IsEligible(hasShortcode bool) bool {
	h, o := p.Host, p.Opts
	post, ok := p.globalPost()
	custom := hasShortcode || ok && HasShortcode(post.Content, "toc")
	if !o.On("rest_toc_output") && p.isREST() {
		return false
	}
	if h.Is("is_feed") {
		return false
	}
	if custom {
		return o.On("include_homepage") || !h.Is("is_front_page")
	}
	auto := ok && InArray(post.Type, o.Get("auto_insert_post_types")) && !p.hidden &&
		!h.Is("is_search") && !h.Is("is_archive") && !h.Is("is_home") && !h.Is("is_front_page")
	if !auto && !(o.On("include_homepage") && h.Is("is_front_page")) {
		return false
	}
	restrict := o.Str("restrict_path")
	if !o.On("restrict_path") {
		return true
	}
	uri := SanitizeTextField(h.Server("REQUEST_URI"))
	if home, err := url.Parse(h.HomeURL()); err == nil {
		if path := strings.TrimRight(home.EscapedPath(), "/"); path != "" && strings.HasPrefix(uri, path+"/") {
			uri = uri[len(path):]
		}
	}
	return strings.HasPrefix(uri, restrict)
}

// TheContent is the_content at 100.
func (p *Plugin) TheContent(content string) string {
	o := p.Opts
	custom := strings.Contains(content, marker)
	if !p.IsEligible(custom) {
		return strings.ReplaceAll(content, marker, "")
	}
	find, replace, items := p.ExtractHeadings(content)
	if items == "" {
		return content
	}
	post, ok := p.globalPost()
	if o.On("show_toc_in_widget_only") && ok && InArray(post.Type, o.Get("show_toc_in_widget_only_post_types")) {
		return findReplace(find, replace, content)
	}
	html := p.box(items)
	if custom {
		return findReplace(append(find, marker), append(replace, html), content)
	}
	if len(find) == 0 {
		return content
	}
	switch {
	case o.is("position", PositionTop):
		return html + findReplace(find, replace, content)
	case o.is("position", PositionBottom):
		return findReplace(find, replace, content) + html
	case o.is("position", PositionAfterFirstHeading):
		replace[0] += html
		return findReplace(find, replace, content)
	case o.is("position", PositionBeforeFirstParagraph), o.is("position", PositionAfterFirstParagraph):
		return byFirstParagraph(findReplace(find, replace, content), html, o.isInt("position", PositionAfterFirstParagraph))
	}
	replace[0] = html + replace[0]
	return findReplace(find, replace, content)
}

// box is the table of contents container around the list's items.
func (p *Plugin) box(items string) string {
	o := p.Opts
	classes := ""
	switch {
	case o.is("wrapping", WrappingLeft):
		classes += " toc_wrap_left"
	case o.is("wrapping", WrappingRight):
		classes += " toc_wrap_right"
	}
	switch {
	case o.is("theme", ThemeLightBlue):
		classes += " toc_light_blue"
	case o.is("theme", ThemeWhite):
		classes += " toc_white"
	case o.is("theme", ThemeBlack):
		classes += " toc_black"
	case o.is("theme", ThemeTransparent):
		classes += " toc_transparent"
	}
	if o.On("bullet_spacing") {
		classes += " have_bullets"
	} else {
		classes += " no_bullets"
	}
	if o.On("ordered_list") {
		classes += " toc_numbered"
	}
	if align := o.Get("heading_alignment"); align == "center" || align == "right" {
		classes += " toc_title_" + o.Str("heading_alignment")
	}
	if o.On("css_container_class") {
		classes += " " + o.Str("css_container_class")
	}
	classes = Trim(classes)
	if classes == "" || classes == "0" {
		classes = " "
	}
	html := `<div id="toc_container" role="navigation" aria-label="Table of Contents" data-nosnippet class="` + EscAttr(classes) + `">`
	if o.On("show_heading_text") {
		html += `<p class="toc_title">` + p.Host.KsesPost(p.pageTitle(o.Str("heading_text"))) + `</p>`
	}
	return html + `<ul class="toc_list">` + items + "</ul></div>\n"
}

// findReplace is mb_find_replace(): the first occurrence of each find
// replaced, in turn. A find that is not there puts its replacement in front
// and drops as many characters as the find has, as PHP's false offset does.
func findReplace(find, replace []string, s string) string {
	if s == "" || s == "0" {
		return s
	}
	for i := range find {
		at := strings.Index(s, find[i])
		if at < 0 {
			rest := s
			for n := utf8.RuneCountInString(find[i]); n > 0 && rest != ""; n-- {
				_, size := utf8.DecodeRuneInString(rest)
				rest = rest[size:]
			}
			s = replace[i] + rest
			continue
		}
		s = s[:at] + replace[i] + s[at+len(find[i]):]
	}
	return s
}

var (
	paragraphOpen  = regexp.MustCompile(`(?i)<p(\s[^>]*)?>`)
	paragraphClose = regexp.MustCompile(`(?i)</p>`)
)

// byFirstParagraph is insert_relative_to_first_paragraph().
func byFirstParagraph(content, html string, after bool) string {
	open := paragraphOpen.FindStringIndex(content)
	switch {
	case open == nil && after:
		return content + html
	case open == nil:
		return html + content
	case !after:
		return content[:open[0]] + html + content[open[0]:]
	}
	closing := paragraphClose.FindStringIndex(content[open[0]:])
	if closing == nil {
		return content + html
	}
	at := open[0] + closing[1]
	return content[:at] + html + content[at:]
}
