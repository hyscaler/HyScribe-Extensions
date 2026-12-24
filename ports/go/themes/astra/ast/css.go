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

	// Typography.
	b.WriteString(typographyCSS())

	// Header breakpoint: full-width header when configured.
	headerWidth := astraGetOption("header-main-layout-width", S("content")).String()
	if headerWidth == "full" {
		b.WriteString(parseCSS(Map(
			"#masthead .ast-container, .ast-header-breadcrumb .ast-container", Map(
				"max-width", "100%", "padding-left", "35px", "padding-right", "35px",
			),
		), "", ""))
		b.WriteString(parseCSS(Map(
			"#masthead .ast-container, .ast-header-breadcrumb .ast-container", Map(
				"padding-left", "20px", "padding-right", "20px",
			),
		), "", tabletBreakpoint))
	}

	// Pagination CSS.
	b.WriteString(paginationCSS())

	// Container layout CSS.
	b.WriteString(containerLayoutCSS())

	// Apply the dynamic CSS filter.
	out := applyFilters("astra_dynamic_theme_css", S(b.String())).String()
	return out
}

// paginationCSS generates pagination styling.
func paginationCSS() string {
	textColor := resolveColor(astraGetOption("text-color"))
	linkHColor := resolveColor(astraGetOption("link-h-color"))

	var b strings.Builder

	pagCSS := NewArray()
	pagCSS.Set(".ast-pagination .next.page-numbers", Map("display", "inherit", "float", "none"))
	if textColor != "" {
		pagCSS.Set(".ast-pagination a, .nav-links a", Map("color", textColor))
	}
	if linkHColor != "" {
		pagCSS.Set(".ast-pagination a:hover, .ast-pagination a:focus, .ast-pagination > span:hover:not(.dots), .ast-pagination > span.current", Map("color", linkHColor))
	}
	b.WriteString(parseCSS(pagCSS, "", ""))

	// Static pagination CSS.
	b.WriteString(`.ast-pagination{display:inline-block;width:100%;padding-top:2em;text-align:center;}`)
	b.WriteString(`.ast-pagination .page-numbers{display:inline-block;width:2.33333em;height:2.33333em;font-size:16px;line-height:calc(2.33333em - 3px);font-weight:500;}`)
	b.WriteString(`.ast-pagination .nav-links{display:inline-block;width:100%;}`)
	b.WriteString(`.ast-pagination .prev.page-numbers,.ast-pagination .next.page-numbers{padding:0 1.5em;height:2.33333em;line-height:calc(2.33333em - 3px);}`)

	return b.String()
}

// containerLayoutCSS generates container layout static CSS.
func containerLayoutCSS() string {
	var b strings.Builder
	b.WriteString(`.ast-single-post-featured-section + article{margin-top:2em;}`)
	b.WriteString(`.site-content .ast-single-post-featured-section img{width:100%;overflow:hidden;object-fit:cover;}`)
	return b.String()
}

// typographyCSS generates the typography CSS from body and heading font settings.
func typographyCSS() string {
	var b strings.Builder

	// Body font family.
	bodyFont := astraGetOption("body-font-family", S("inherit")).String()
	if bodyFont == "inherit" {
		bodyFont = "-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, Oxygen-Sans, Ubuntu, Cantarell, Helvetica Neue, sans-serif"
	}
	bodyCSS := Map("font-family", "'"+bodyFont+"'")

	// Body font extras (line-height, text-transform, letter-spacing).
	bodyExtras := astraGetOption("body-font-extras")
	if bodyExtras.K != Null {
		if lh := bodyExtras.Get("line-height"); lh.K != Null && lh.String() != "" {
			unit := bodyExtras.Get("line-height-unit").String()
			if unit == "" {
				unit = "em"
			}
			bodyCSS.Set("line-height", S(lh.String()+unit))
		}
		if tt := bodyExtras.Get("text-transform"); tt.K != Null && tt.String() != "" {
			bodyCSS.Set("text-transform", S(tt.String()))
		}
		if ls := bodyExtras.Get("letter-spacing"); ls.K != Null && ls.String() != "" {
			unit := bodyExtras.Get("letter-spacing-unit").String()
			if unit == "" {
				unit = "px"
			}
			bodyCSS.Set("letter-spacing", S(ls.String()+unit))
		}
	}
	b.WriteString(parseCSS(Map("body, button, input, select, textarea, .ast-button, .ast-custom-button", bodyCSS), "", ""))

	// Heading font family.
	headFont := astraGetOption("headings-font-family", S("inherit")).String()
	headWeight := astraGetOption("headings-font-weight", S("inherit")).String()
	if headFont != "inherit" || headWeight != "inherit" {
		headCSS := NewArray()
		if headFont != "inherit" {
			headCSS.Set("font-family", S("'"+headFont+"'"))
		}
		if headWeight != "inherit" {
			headCSS.Set("font-weight", S(headWeight))
		}
		b.WriteString(parseCSS(Map("h1, .entry-content h1, h2, .entry-content h2, h3, .entry-content h3, h4, .entry-content h4, h5, .entry-content h5, h6, .entry-content h6, .site-title, .site-description", headCSS), "", ""))
	}

	// Paragraph margin.
	paraMargin := astraGetOption("para-margin-bottom")
	if paraMargin.K != Null && paraMargin.String() != "" {
		b.WriteString(parseCSS(Map("p, .entry-content p", Map("margin-bottom", paraMargin.String()+"em")), "", ""))
	}

	return b.String()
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
