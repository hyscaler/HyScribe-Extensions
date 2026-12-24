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

	// Post navigation CSS.
	b.WriteString(navigationCSS())

	// Comments CSS.
	b.WriteString(commentsCSS())

	// Single post improvements CSS.
	b.WriteString(singlePostCSS())

	// Core layout CSS that style.min.css needs.
	b.WriteString(coreLayoutCSS())

	// Apply the dynamic CSS filter.
	out := applyFilters("astra_dynamic_theme_css", S(b.String())).String()
	return out
}

// coreLayoutCSS generates essential layout CSS that the Astra style.min.css
// depends on for the theme to look right.
func coreLayoutCSS() string {
	var b strings.Builder

	// Site layout.
	b.WriteString(`html{font-size:93.75%;}`)
	b.WriteString(`body{font-size:1rem;line-height:1.65;font-weight:400;overflow-wrap:break-word;}`)
	b.WriteString(`.site-content .ast-container{display:flex;flex-direction:column;}`)
	b.WriteString(`@media(min-width:922px){.site-content .ast-container{flex-direction:row;}}`)

	// Primary and sidebar widths.
	sidebarLayout := astraPageLayout()
	if sidebarLayout == "no-sidebar" {
		b.WriteString(`#primary{width:100%;}`)
	} else {
		b.WriteString(`#primary{width:70%;}#secondary{width:25%;margin-left:auto;}`)
		if sidebarLayout == "left-sidebar" {
			b.WriteString(`#secondary{order:-1;margin-left:0;margin-right:auto;}`)
		}
	}

	// Header.
	b.WriteString(`.site-header{border-bottom:1px solid #eaeaea;padding:0;}`)
	b.WriteString(`.main-header-bar{padding:1em 0;}`)
	b.WriteString(`.main-header-container{display:flex;align-items:center;justify-content:space-between;}`)
	b.WriteString(`.site-branding{flex-shrink:0;}`)
	b.WriteString(`.site-title{font-size:1.5rem;font-weight:700;margin:0;line-height:1.2;}`)
	b.WriteString(`.site-title a{color:inherit;text-decoration:none;}`)
	b.WriteString(`.site-title a:hover{text-decoration:none;}`)
	b.WriteString(`.site-description{font-size:0.875rem;color:#757575;margin:0;}`)
	b.WriteString(`.main-navigation{flex-grow:1;text-align:right;}`)
	b.WriteString(`.main-navigation .main-nav{display:inline-block;}`)
	b.WriteString(`.main-navigation ul{list-style:none;margin:0;padding:0;}`)
	b.WriteString(`.main-navigation li{display:inline-block;position:relative;}`)
	b.WriteString(`.main-navigation a{display:block;padding:0 1em;line-height:3em;color:inherit;text-decoration:none;}`)
	b.WriteString(`.main-navigation a:hover{color:var(--ast-global-color-0);}`)
	b.WriteString(`.menu-toggle{background:none;border:1px solid #ddd;padding:0.5em 1em;cursor:pointer;display:none;font-size:0.875rem;}`)
	b.WriteString(`@media(max-width:921px){.menu-toggle{display:inline-block;}.main-navigation .main-nav{display:none;}}`)

	// Skip link.
	b.WriteString(`.skip-link{position:absolute;left:-9999px;top:auto;overflow:hidden;}`)
	b.WriteString(`.skip-link:focus{position:static;display:inline-block;padding:0.5em 1em;z-index:100000;}`)

	// Content area.
	b.WriteString(`.site-content{padding:2em 0;}`)

	// Blog entries.
	b.WriteString(`.blog-layout-1{margin-bottom:3em;padding-bottom:3em;border-bottom:1px solid #eaeaea;}`)
	b.WriteString(`.blog-layout-1:last-child{border-bottom:none;}`)
	b.WriteString(`.entry-title{font-size:1.5rem;margin:0 0 0.5em;line-height:1.3;}`)
	b.WriteString(`.entry-title a{color:inherit;text-decoration:none;}`)
	b.WriteString(`.entry-title a:hover{color:var(--ast-global-color-0);}`)
	b.WriteString(`.entry-meta{font-size:0.875rem;color:#757575;margin-bottom:1em;}`)
	b.WriteString(`.ast-meta-separator{margin:0 0.5em;}`)
	b.WriteString(`.entry-content{margin-bottom:1em;}`)
	b.WriteString(`.post-thumb{margin-bottom:1.5em;}`)
	b.WriteString(`.post-thumb img{width:100%;height:auto;display:block;}`)

	// Single post.
	b.WriteString(`.single-layout-1{max-width:100%;}`)
	b.WriteString(`.single-layout-1 .entry-header{margin-bottom:1.5em;}`)
	b.WriteString(`.single-layout-1 .entry-title{font-size:2rem;}`)

	// Footer.
	b.WriteString(`.site-footer{margin-top:2em;border-top:1px solid #eaeaea;}`)
	b.WriteString(`.ast-small-footer{padding:1.5em 0;text-align:center;font-size:0.875rem;color:#757575;}`)
	b.WriteString(`.ast-small-footer a{color:inherit;}`)
	b.WriteString(`.footer-adv{padding:2em 0;border-bottom:1px solid #eaeaea;}`)
	b.WriteString(`.footer-adv .ast-row{display:flex;flex-wrap:wrap;}`)
	b.WriteString(`.footer-adv-widget{flex:1 1 25%;padding:0 1em;min-width:200px;}`)

	// Sidebar.
	b.WriteString(`.sidebar-main .widget{margin-bottom:2em;}`)
	b.WriteString(`.widget-title{font-size:1.1rem;margin-bottom:1em;font-weight:600;}`)

	// Comments.
	b.WriteString(`.comments-area{margin-top:2em;}`)

	// 404.
	b.WriteString(`.error-404{text-align:center;padding:3em 0;}`)
	b.WriteString(`.error-404 .page-title{font-size:2rem;}`)
	b.WriteString(`.ast-404-layout-1{text-align:center;padding:3em 0;}`)

	// Read more.
	b.WriteString(`.ast-read-more-container{margin-top:1em;}`)
	b.WriteString(`.ast-read-more-container a{color:var(--ast-global-color-0);text-decoration:none;font-weight:600;}`)

	return b.String()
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

// navigationCSS generates post navigation CSS.
func navigationCSS() string {
	linkHColor := resolveColor(astraGetOption("link-h-color"))

	var b strings.Builder
	b.WriteString(`.single .post-navigation a p{margin-top:0.5em;margin-bottom:0;text-transform:initial;line-height:1.65em;font-weight:normal;}`)
	b.WriteString(`.single .post-navigation a .ast-post-nav{font-weight:600;display:block;text-transform:uppercase;font-size:0.85em;letter-spacing:0.05em;}`)
	b.WriteString(`.single .post-navigation a svg{top:.125em;width:1em;height:1em;position:relative;fill:currentColor;}`)
	if linkHColor != "" {
		b.WriteString(`.page-links .page-link:hover,.single .post-navigation a:hover{color:` + linkHColor + `;}`)
	}
	b.WriteString(`@media(min-width:320px){.single .post-navigation .nav-previous a{text-align:left;padding-right:20px;}.single .post-navigation .nav-next a{text-align:right;padding-left:20px;}.comment-navigation .nav-previous:after,.post-navigation .nav-previous:after{position:absolute;content:"";top:25%;right:0;width:1px;height:50%;background:var(--ast-single-post-border,var(--ast-border-color));}}`)
	b.WriteString(`@media(max-width:` + mobileBreakpoint + `){.single .post-navigation .nav-links{display:inline-flex;width:100%;}.single .post-navigation a p{display:none;}.single .post-navigation .nav-previous{margin-bottom:0;}}`)
	b.WriteString(`@media(min-width:421px){.single .post-navigation a{max-width:80%;width:100%;}.post-navigation a{font-weight:500;font-size:16px;}}`)

	return b.String()
}

// commentsCSS generates comments section CSS.
func commentsCSS() string {
	var b strings.Builder

	b.WriteString(`.comments-count-wrapper{padding:1em 0 0;}`)
	b.WriteString(`.comments-count-wrapper .comments-title{font-weight:normal;word-wrap:break-word;}`)
	b.WriteString(`.ast-comment-list{margin:0;word-wrap:break-word;padding-bottom:0;list-style:none;}`)
	b.WriteString(`.site-content article .comments-area{border-top:1px solid var(--ast-single-post-border,var(--ast-border-color));}`)
	b.WriteString(`.ast-comment-list li{list-style:none;}`)
	b.WriteString(`.ast-comment-list li.depth-1 .ast-comment,.ast-comment-list li.depth-2 .ast-comment{border-bottom:1px solid #eeeeee;}`)
	b.WriteString(`.ast-comment-list .comment-respond{padding:1em 0;}`)
	b.WriteString(`.ast-comment-list .comment-respond .comment-reply-title{margin-top:0;padding-top:0;}`)
	b.WriteString(`.ast-comment-list .ast-comment-edit-reply-wrap{display:flex;justify-content:flex-end;}`)
	b.WriteString(`.ast-comment-list .ast-edit-link{flex:1;}`)
	b.WriteString(`.ast-comment{padding:2em 0;}`)
	b.WriteString(`.ast-comment-avatar-wrap img{border-radius:50%;}`)
	b.WriteString(`.ast-comment-content{clear:both;}`)
	b.WriteString(`.ast-comment-cite-wrap{text-align:left;}`)
	b.WriteString(`.ast-comment-cite-wrap cite{font-style:normal;}`)
	b.WriteString(`.comment-reply-title{padding-top:1em;font-weight:normal;line-height:1.65;}`)
	b.WriteString(`.ast-comment-meta{margin-bottom:0.5em;}`)
	b.WriteString(`.comments-area{border-top:1px solid #eeeeee;margin-top:2em;}`)
	b.WriteString(`.comments-area .comment-form-comment{width:100%;}`)
	b.WriteString(`.comments-area .ast-comment-formwrap input[type="text"],.comments-area .ast-comment-formwrap input[type="email"],.comments-area .ast-comment-formwrap input[type="url"],.comments-area .ast-comment-formwrap textarea{border-radius:0;}`)

	return b.String()
}

// singlePostCSS generates single post improvements CSS.
func singlePostCSS() string {
	if !is("is_single") {
		return ""
	}

	var b strings.Builder
	b.WriteString(`:root{--ast-single-post-border:#e1e8ed;}`)
	b.WriteString(`.entry-content > *{margin-bottom:1.5em;}`)
	b.WriteString(`.entry-content :where(h1,h2,h3,h4,h5,h6){margin-top:1.5em;margin-bottom:calc(0.3em + 10px);}`)
	b.WriteString(`code,kbd,samp{background:var(--ast-code-block-background);padding:3px 6px;}`)
	b.WriteString(`.ast-row.comment-textarea fieldset.comment-form-comment{border:none;padding:unset;margin-bottom:1.5em;}`)
	b.WriteString(`.entry-content .wp-block-image,.entry-content .wp-block-embed{margin-top:2em;margin-bottom:3em;}`)
	b.WriteString(`:root{--ast-single-post-nav-padding:4em 0 0;}`)
	b.WriteString(`.ast-single-post .ast-post-format-content{max-width:100%;}`)
	b.WriteString(`.post-navigation + .comments-area{border-top:none;padding-top:5em;}`)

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
