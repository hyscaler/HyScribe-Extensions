// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import "strings"

// parseCSS converts a PHP-style CSS array to a CSS string, optionally
// wrapped in a media query. Each key is a selector, each value is a map
// of property to value. This matches Astra's astra_parse_css().
func parseCSS(rules V, minMedia, maxMedia string) string {
	if !rules.IsArray() {
		return ""
	}
	var b strings.Builder
	for _, selector := range keysOf(rules) {
		props := rules.Get(selector)
		if !props.IsArray() {
			continue
		}
		var pb strings.Builder
		for _, prop := range keysOf(props) {
			val := props.Get(prop).String()
			if val == "" || val == "!important" {
				continue
			}
			pb.WriteString(prop)
			pb.WriteByte(':')
			pb.WriteString(val)
			pb.WriteByte(';')
		}
		if pb.Len() == 0 {
			continue
		}
		b.WriteString(selector)
		b.WriteByte('{')
		b.WriteString(pb.String())
		b.WriteByte('}')
	}
	css := b.String()
	if css == "" {
		return ""
	}
	if minMedia == "" && maxMedia == "" {
		return css
	}
	var mq strings.Builder
	mq.WriteString("@media ")
	if minMedia != "" && maxMedia != "" {
		mq.WriteString("(min-width:" + minMedia + ") and (max-width:" + maxMedia + ")")
	} else if minMedia != "" {
		mq.WriteString("(min-width:" + minMedia + ")")
	} else {
		mq.WriteString("(max-width:" + maxMedia + ")")
	}
	mq.WriteByte('{')
	mq.WriteString(css)
	mq.WriteByte('}')
	return mq.String()
}

// tabletBreakpoint is astra_get_tablet_breakpoint(): 921px.
const tabletBreakpoint = "921px"

// mobileBreakpoint is astra_get_mobile_breakpoint(): 544px.
const mobileBreakpoint = "544px"

// globalPaletteDefaults are the default global colour palette (palette_1).
var globalPaletteDefaults = []string{
	"#046bd2", // 0: Brand primary
	"#045cb4", // 1: Alternate brand
	"#1e293b", // 2: Headings
	"#334155", // 3: Text
	"#FFFFFF", // 4: Primary background
	"#F0F5FA", // 5: Secondary background
	"#111111", // 6: Alternate background
	"#D1D5DB", // 7: Subtle background
	"#111111", // 8: Other supporting
}

// dynamicCSS builds the theme's dynamic CSS from its settings.
// This is the return_output() of class-astra-dynamic-css.php, plus the
// dynamic CSS files it includes.
func dynamicCSS() string {
	var b strings.Builder

	// Global palette CSS variables.
	b.WriteString(globalPaletteCSS())

	// Container width.
	siteWidth := astraGetOption("site-content-width", I(1200)).Int()
	b.WriteString(parseCSS(Map(".ast-container", Map("max-width", itoa(siteWidth)+"px")), "", ""))

	// Narrow container.
	narrowWidth := astraGetOption("narrow-container-max-width", I(750)).Int()
	b.WriteString(parseCSS(Map(
		".ast-narrow-container .site-content > .ast-container", Map("max-width", itoa(narrowWidth)+"px"),
	), "", ""))

	// Site layout.
	siteLayout := astraGetOption("site-layout", S("ast-full-width-layout")).String()
	if siteLayout == "ast-box-layout" {
		b.WriteString(parseCSS(Map(
			".ast-box-layout .site", Map("max-width", itoa(siteWidth+40)+"px", "margin", "0 auto"),
		), "", ""))
	}

	// Colors.
	textColor := resolveColor(astraGetOption("text-color"))
	themeColor := resolveColor(astraGetOption("theme-color"))
	linkColor := resolveColor(astraGetOption("link-color"))
	linkHColor := resolveColor(astraGetOption("link-h-color"))
	headingColor := resolveColor(astraGetOption("heading-base-color"))

	colorCSS := NewArray()
	if textColor != "" {
		colorCSS.Set("body, button, input, select, textarea", Map("color", textColor))
	}
	if linkColor != "" {
		colorCSS.Set("a", Map("color", linkColor))
	}
	if linkHColor != "" {
		colorCSS.Set("a:hover, a:focus", Map("color", linkHColor))
	}
	if themeColor != "" {
		colorCSS.Set(
			"input:focus, input[type=\"text\"]:focus, input[type=\"email\"]:focus, input[type=\"url\"]:focus, input[type=\"password\"]:focus, input[type=\"reset\"]:focus, input[type=\"search\"]:focus, textarea:focus",
			Map("border-color", themeColor),
		)
	}
	if headingColor != "" {
		colorCSS.Set("h1, .entry-content h1, h2, .entry-content h2, h3, .entry-content h3, h4, .entry-content h4, h5, .entry-content h5, h6, .entry-content h6", Map("color", headingColor))
	}
	b.WriteString(parseCSS(colorCSS, "", ""))

	// Footer divider.
	footerDivider := astraGetOption("footer-sml-divider", I(1)).Int()
	footerDividerColor := astraGetOption("footer-sml-divider-color", S("#7a7a7a")).String()
	if footerDivider > 0 {
		b.WriteString(parseCSS(Map(
			".ast-small-footer", Map("border-top-style", "solid", "border-top-width", itoa(footerDivider)+"px", "border-top-color", footerDividerColor),
		), "", ""))
	}

	// Apply the dynamic CSS filter.
	out := applyFilters("astra_dynamic_theme_css", S(b.String())).String()
	return out
}

// globalPaletteCSS generates the :root CSS variables for the global colour palette.
func globalPaletteCSS() string {
	palette := astraGetOption("global-color-palette")
	var b strings.Builder
	b.WriteString(":root{")
	for i := 0; i < 9; i++ {
		color := ""
		if palette.K != Null {
			p := palette.Get("palette")
			if p.K != Null {
				c := p.Get(itoa(int64(i)))
				if c.K == Str {
					color = c.S
				}
			}
		}
		if color == "" && i < len(globalPaletteDefaults) {
			color = globalPaletteDefaults[i]
		}
		b.WriteString("--ast-global-color-")
		b.WriteString(itoa(int64(i)))
		b.WriteByte(':')
		b.WriteString(color)
		b.WriteByte(';')
	}
	b.WriteByte('}')
	return b.String()
}

// resolveColor returns the colour value, "" when empty or unset.
func resolveColor(v V) string {
	if v.K == Null || v.K == Bool {
		return ""
	}
	s := v.String()
	if s == "" || s == "false" {
		return ""
	}
	return s
}
