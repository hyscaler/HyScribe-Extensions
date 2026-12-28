// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"regexp"
	"strings"
)

// Footer is sticky_toggle_content(), on wp_footer: the sticky toggle's
// markup, its line breaks and indentation as the plugin's template has them.
func (pl *Plugin) Footer() string {
	h, o := pl.Host, pl.Opts
	if !pl.StickyEligible() {
		return ""
	}
	post := pl.Get(h.TheID(), "", false)
	if post == nil {
		return ""
	}
	toc := post.StickyTOC()
	if toc == "" {
		return ""
	}
	open := "Index"
	if v := o.Get("sticky-toggle-open-button-text", false); Truthy(v) {
		open = Str(v)
	}
	toggle, zIndex := "hide", ""
	if Truthy(o.Get("sticky-toggle-open", false)) {
		toggle, zIndex = "show", "z-index:-1;"
	}
	if Truthy(o.Get("sticky-design", false)) {
		toggle = "show"
	}
	arrow := "&#8594;"
	if o.Is("sticky-toggle-position", "left", "right") {
		arrow = "&#8592;"
	}
	theme := "ez-toc-sticky-" + o.Str("sticky_theme", "grey")
	style := ""
	if zIndex != "" {
		style = "style='" + EscAttr(zIndex) + "'"
	}
	return "\t\t\t\t\t<div class=\"ez-toc-sticky \" role=\"navigation\" aria-label=\"Table of Contents\">\r\n" +
		"\t\t\t\t\t\t<div class=\"ez-toc-sticky-fixed " + EscAttr(toggle) + " " + EscAttr(theme) + "\">\r\n" +
		"\t\t\t\t\t\t\t<div class='ez-toc-sidebar'>" + toc + "</div>\r\n\t\t\t\t\t\t</div>\r\n" +
		"\t\t\t\t\t\t<a class='ez-toc-open-icon' href='#' role=\"button\" onclick='ezTOC_showBar(event)' aria-label=\"Open table of contents\" " + style + ">\r\n" +
		"\t\t\t\t\t\t\t<span class=\"arrow\" aria-hidden=\"true\">" + EscHTML(arrow) + "</span>\r\n" +
		"\t\t\t\t\t\t\t<span class=\"text\" aria-hidden=\"true\">" + EscHTML(open) + "</span>\r\n" +
		"\t\t\t\t\t\t</a>\r\n\t\t\t\t\t</div>\r\n\t\t\t\t\t"
}

var (
	rgbColor = regexp.MustCompile(`^rgba?\([\t\n\x0B\f\r ]*(\d{1,3})[\t\n\x0B\f\r ]*,[\t\n\x0B\f\r ]*(\d{1,3})[\t\n\x0B\f\r ]*,[\t\n\x0B\f\r ]*(\d{1,3})(?:[\t\n\x0B\f\r ]*,[\t\n\x0B\f\r ]*(?:0|1|0?\.\d+)[\t\n\x0B\f\r ]*)?\)\n?$`)
	hslColor = regexp.MustCompile(`^hsla?\([\t\n\x0B\f\r ]*(\d{1,3})[\t\n\x0B\f\r ]*,[\t\n\x0B\f\r ]*(\d{1,3})%[\t\n\x0B\f\r ]*,[\t\n\x0B\f\r ]*(\d{1,3})%(?:[\t\n\x0B\f\r ]*,[\t\n\x0B\f\r ]*(?:0|1|0?\.\d+)[\t\n\x0B\f\r ]*)?\)\n?$`)
	varColor = regexp.MustCompile(`^var\(--[A-Za-z0-9_-]+\)\n?$`)
	hexColor = regexp.MustCompile(`^#(?:[A-Fa-f0-9]{3}){1,2}\n?$`)
	weight   = regexp.MustCompile(`^(?:100|200|300|400|500|600|700|800|900)\n?$`)
)

// SanitizeCSSColor is ezTOC::sanitize_css_color(): a keyword, a hex color,
// a custom property or an rgb() or hsl() color in range, else "".
func SanitizeCSSColor(v any) string {
	s, ok := v.(string)
	if !ok {
		return ""
	}
	s = Trim(s)
	switch strings.ToLower(s) {
	case "", "transparent", "currentcolor", "inherit", "initial", "unset", "revert", "revert-layer":
		return s
	}
	if hexColor.MatchString(s) || varColor.MatchString(s) {
		return s
	}
	if m := rgbColor.FindStringSubmatch(s); m != nil && Int(m[1]) <= 255 && Int(m[2]) <= 255 && Int(m[3]) <= 255 {
		return s
	}
	if m := hslColor.FindStringSubmatch(s); m != nil && Int(m[1]) <= 360 && Int(m[2]) <= 100 && Int(m[3]) <= 100 {
		return s
	}
	return ""
}

var cssUnits = strs("%", "px", "pt", "em", "rem", "vw", "vh")

// SanitizeCSSUnit is ezTOC::sanitize_css_unit() of a font size's unit.
func SanitizeCSSUnit(v any, def string) string {
	s, ok := v.(string)
	if !ok {
		return def
	}
	s = Trim(s)
	if InArray(s, cssUnits, true) {
		return s
	}
	return def
}

// SanitizeFontWeight is ezTOC::sanitize_css_font_weight().
func SanitizeFontWeight(v any, def string) string {
	s, ok := v.(string)
	if !ok {
		return def
	}
	s = Trim(s)
	switch strings.ToLower(s) {
	case "":
		return def
	case "normal", "bold", "bolder", "lighter", "inherit", "initial", "unset", "revert":
		return s
	}
	if weight.MatchString(s) {
		return s
	}
	return def
}
