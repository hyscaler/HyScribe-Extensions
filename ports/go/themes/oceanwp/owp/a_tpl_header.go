// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import "strings"

// header.php and partials/header/*.php but the header styles.

// aTemplates adds the header area's template files; registerHeader calls it.
func aTemplates() {
	template("header.php", aHeaderPHP)
	template("partials/header/layout.php", aHeaderLayout)
	template("partials/header/logo.php", aHeaderLogoPHP)
	template("partials/header/nav.php", aHeaderNav)
	template("partials/header/search-dropdown.php", aSearchDropdown)
	template("partials/header/search-overlay.php", aSearchOverlay)
	template("partials/header/search-replace.php", aSearchReplace)
	template("partials/header/social.php", aHeaderSocialPHP)
	aStyleTemplates()
	aMobileTemplates()
	aTopbarTemplates()
}

func aHeaderPHP() {
	w("<!DOCTYPE html>\n<html class=\"")
	w(EscHTML(oceanwpHtmlClasses()))
	w("\" ")
	echo("language_attributes")
	w(">\n<head>\n\t<meta charset=\"")
	echo("bloginfo", S("charset"))
	w("\">\n\t<link rel=\"profile\" href=\"https://gmpg.org/xfn/11\">\n\n\t")
	echo("wp_head")
	w("</head>\n\n<body ")
	echo("body_class")
	w(" ")
	oceanwpSchemaMarkup("html")
	w(">\n\n\t")
	echo("wp_body_open")
	w("\n\t")
	do("ocean_before_outer_wrap")
	w("\n\t<div id=\"outer-wrap\" class=\"site clr\">\n\n\t\t<a class=\"skip-link screen-reader-text\" href=\"#main\">")
	w(EscHTML(oceanwpThemeStrings("owp-string-header-skip-link")))
	w("</a>\n\n\t\t")
	do("ocean_before_wrap")
	w("\n\t\t<div id=\"wrap\" class=\"clr\">\n\n\t\t\t")
	do("ocean_top_bar")
	w("\n\t\t\t")
	do("ocean_header")
	w("\n\t\t\t")
	do("ocean_before_main")
	w("\n\t\t\t<main id=\"main\" class=\"site-main clr\"")
	oceanwpSchemaMarkup("main")
	w(" role=\"main\">\n\n\t\t\t\t")
	do("ocean_page_header")
}

// aTransparentHeader is the transparent wrap's condition of layout.php.
func aTransparentHeader(style string) bool {
	return style == "transparent" ||
		(style == "full_screen" && aTrue(mod("ocean_full_screen_header_transparent", false))) ||
		(style == "center" && aTrue(mod("ocean_center_header_transparent", false))) ||
		(style == "medium" && aTrue(mod("ocean_medium_header_transparent", false)))
}

func aHeaderLayout() {
	style := oceanwpHeaderStyle()
	height := mod("ocean_header_height", 74)
	// Ocean Sticky Header is left out.
	if style == "vertical" {
		height = I(0)
	}
	class := ""
	if !aTrue(mod("ocean_header_full_width", false)) {
		class = "container"
	}
	hasVideo := is("has_header_video")
	hasImage := is("has_header_image")
	accessible := oceanwpIsAccessibleHeaderVideoEnabled()
	state := ""
	switch {
	case hasVideo && hasImage:
		state = "has-video-image"
	case hasVideo:
		state = "has-video"
	case hasImage:
		state = "has-image"
	}
	do("ocean_before_header")
	if aTransparentHeader(style) {
		w("\t<div id=\"transparent-header-wrap\" class=\"clr\">\n\t")
	}
	w("\n<header id=\"site-header\" class=\"")
	w(EscHTML(oceanwpHeaderClasses()))
	w("\" data-height=\"")
	w(EscHTML(height.String()))
	w("\"")
	oceanwpSchemaMarkup("header")
	w(" role=\"banner\">\n\n\t")
	// Elementor's header location is left out.
	w("\n\t\t")
	if hasVideo && !accessible {
		w("\t\t\t<div class=\"custom-header-media ")
		w(EscHTML(state))
		w("\">\n\n\t\t\t\t")
		echo("the_custom_header_markup")
		w("\n\t\t\t</div>\n\t\t\t")
	}
	switch style {
	case "top":
		templatePart("partials/header/style/top-header", "")
	case "full_screen":
		templatePart("partials/header/style/full-screen-header", "")
	case "center":
		templatePart("partials/header/style/center-header", "")
	case "medium":
		templatePart("partials/header/style/medium-header", "")
	case "vertical":
		templatePart("partials/header/style/vertical-header", "")
	case "custom":
		templatePart("partials/header/style/custom-header", "")
	default:
		w("\t\t\t")
		do("ocean_before_header_inner")
		w("\n\t\t\t<div id=\"site-header-inner\" class=\"clr ")
		w(EscHTML(class))
		w("\">\n\n\t\t\t\t")
		do("ocean_header_inner_left_content")
		w("\n\t\t\t\t")
		do("ocean_header_inner_middle_content")
		w("\n\t\t\t\t")
		do("ocean_header_inner_right_content")
		w("\n\t\t\t</div><!-- #site-header-inner -->\n\n\t\t\t")
		templatePart("partials/mobile/mobile-dropdown", "")
		w("\n\t\t\t")
		do("ocean_after_header_inner")
		w("\n\t\t\t")
	}
	w("\n\t\t")
	if hasImage && !accessible {
		w("\t\t\t<div class=\"overlay-header-media ")
		w(EscHTML(state))
		w("\"></div>\n\t\t\t")
	}
	w("\n</header><!-- #site-header -->\n\n")
	if aTransparentHeader(style) {
		w("\t</div>\n\t")
	}
	do("ocean_after_header")
}

// aCustomLogo prints the custom logo with the retina srcset filter on, as
// logo.php and center-header.php add and remove it around the_custom_logo().
func aCustomLogo(retina V) {
	if Truthy(retina) {
		site.values["a_retina_logo"] = B(true)
	}
	echo("the_custom_logo")
	delete(site.values, "a_retina_logo")
}

func aHeaderLogoPHP() {
	retina := oceanwpHeaderRetinaLogoSetting()
	fullScreen := mod("ocean_full_screen_header_logo", nil)
	responsive := mod("ocean_responsive_logo", nil)
	textColor := ""
	// Ocean Extra is left out.
	if is("display_header_text") {
		textColor = " style=color:#" + get("get_header_textcolor").String() + ";"
	}
	taglineTag := "h2"
	if oceanwpIsSemanticDesktopHeaderEnabled() {
		taglineTag = "p"
	}
	w("\n")
	do("ocean_before_logo")
	w("\n<div id=\"site-logo\" class=\"")
	w(EscHTML(oceanwpHeaderLogoClasses()))
	w("\"")
	oceanwpSchemaMarkup("logo")
	w(" >\n\n\t")
	do("ocean_before_logo_inner")
	w("\n\t<div id=\"site-logo-inner\" class=\"clr\">\n\n\t\t")
	if is("has_custom_logo") {
		do("ocean_before_logo_img")
		aCustomLogo(retina)
		if Truthy(fullScreen) {
			oceanwpCustomFullScreenLogo()
		}
		if Truthy(responsive) {
			oceanwpCustomResponsiveLogo()
		}
		do("ocean_after_logo_img")
	} else if is("display_header_text") {
		w("\t\t\t\t<a href=\"")
		w(aHomeURL())
		w("\" rel=\"home\" class=\"site-title site-logo-text\" ")
		w(EscHTML(textColor))
		w(">")
		w(EscHTML(get("get_bloginfo", S("name")).String()))
		w("</a>\n\t\t\t\t")
		do("ocean_after_site_title")
	}
	w("\n\t</div><!-- #site-logo-inner -->\n\n\t")
	do("ocean_after_logo_inner")
	w("\n\t")
	if is("display_header_text") {
		if oceanwpHeaderStyle() == "top" && get("get_bloginfo", S("description")).String() != "" {
			w("\t\t\t<div id=\"site-description\">\n\t\t\t\t<")
			w(taglineTag)
			w(" ")
			w(EscHTML(textColor))
			w(">\n\t\t\t\t\t")
			w(EscHTML(get("get_bloginfo", S("description")).String()))
			w("\t\t\t\t</")
			w(taglineTag)
			w(">\n\t\t\t</div>\n\t\t\t")
		}
	}
	w("\n</div><!-- #site-logo -->\n\n")
	do("ocean_after_logo")
}

// aNavDone is OCEANWP_NAV_SHORTCODE_DONE: defined once a nav template
// holds the theme's nav shortcode.
func aNavDone() bool { return Truthy(site.values["a_nav_done"]) }

func aHeaderNav() {
	if !oceanwpDisplayNavigation() {
		return
	}
	style := oceanwpHeaderStyle()
	tmpl := oceanwpCustomNavTemplate()
	content := oceanwpNavTemplateContent()
	wrapClasses := oceanwpHeaderMenuClasses("wrapper")
	innerClasses := oceanwpHeaderMenuClasses("inner")
	navAttrs := applyFilters("oceanwp_attrs_main_nav", S("")).String()
	navAria := sprintf(`aria-label="%s"`, EscHTML(escHTML__("Main website navigation")))
	if !Empty(tmpl) && !aNavDone() {
		do("ocean_before_nav")
		if c := content.String(); strings.Contains(c, "oceanwp_nav") || strings.Contains(c, "ocean_wp") {
			site.values["a_nav_done"] = B(true)
		}
		if style != "full_screen" {
			w("\t\t<div id=\"site-navigation-wrap\" class=\"")
			w(EscHTML(wrapClasses))
			w("\">\n\t")
		}
		w("\n\t\t")
		do("ocean_before_nav_inner")
		w("\n\t\t")
		// Elementor, Beaver Builder and SiteOrigin are left out.
		aTemplateOutput(tmpl, content, "oceanwp_nav_template_content", true)
		w("\n\t\t")
		do("ocean_after_nav_inner")
		w("\n\t")
		if style != "full_screen" {
			w("\t\t</div><!-- #site-navigation-wrap -->\n\t\t")
		}
		w("\n\t")
		do("ocean_after_nav")
		w("\n\t")
		return
	}
	location := applyFilters("ocean_main_menu_location", S("main_menu"))
	msGlobal := applyFilters("ocean_ms_global_menu", B(false))
	if !is("has_nav_menu", location) && !Truthy(msGlobal) {
		return
	}
	menuClasses := List("main-menu")
	if style == "full_screen" {
		menuClasses.Push(S("fs-dropdown-menu"))
	} else {
		menuClasses.Push(S("dropdown-menu"))
	}
	if style != "full_screen" && style != "vertical" {
		menuClasses.Push(S("sf-menu"))
	}
	walkerContext := "default"
	if style == "vertical" {
		walkerContext = "vertical-header"
	} else if style == "full_screen" {
		walkerContext = "full-screen-header"
	}
	args := Map("theme_location", location, "menu_class", aImplode(" ", menuClasses), "container", false, "fallback_cb", false,
		"link_before", `<span class="text-wrap">`, "link_after", "</span>")
	oceanwpGetNavWalker(walkerContext)
	if menu := oceanwpHeaderCustomMenu(); Truthy(menu) {
		args.Set("menu", menu)
	}
	do("ocean_before_nav")
	if style != "full_screen" {
		w("\t\t\t<div id=\"site-navigation-wrap\" class=\"")
		w(EscHTML(wrapClasses))
		w("\">\n\t\t\t")
	}
	w("\n\t\t\t")
	do("ocean_before_nav_inner")
	w("\n\t\t\t")
	if style == "medium" {
		w("\t\t\t\t<div class=\"container clr\">\n\t\t\t\t")
	}
	w("\n\t\t\t<nav id=\"site-navigation\" class=\"")
	w(EscHTML(innerClasses))
	w("\" ")
	oceanwpSchemaMarkup("site_navigation")
	w(" ")
	w(navAria)
	w(" ")
	w(navAttrs)
	w(">\n\n\t\t\t\t")
	// Multisite's global menu is left out: the site's own menu prints.
	aNavMenu(args)
	if style != "top" && style != "full_screen" && style != "vertical" {
		switch oceanwpMenuSearchStyle() {
		case "drop_down":
			templatePart("partials/header/search-dropdown", "")
		case "header_replace":
			templatePart("partials/header/search-replace", "")
		}
	}
	if style == "full_screen" && aTrue(mod("ocean_menu_social", false)) {
		templatePart("partials/header/social", "")
	}
	w("\n\t\t\t</nav><!-- #site-navigation -->\n\n\t\t\t")
	if style == "medium" {
		w("\t\t\t\t</div>\n\t\t\t\t")
	}
	w("\n\t\t\t")
	do("ocean_after_nav_inner")
	w("\n\t\t")
	if style != "full_screen" {
		w("\t\t\t</div><!-- #site-navigation-wrap -->\n\n\t\t\t")
	}
	w("\n\t\t")
	do("ocean_after_nav")
	w("\n\t")
}

func aSearchDropdown() {
	attrs := applyFilters("oceanwp_attrs_search_bar", S("")).String()
	w("\n<div id=\"searchform-dropdown\" class=\"header-searchform-wrap clr\" ")
	w(attrs)
	w(">\n\t")
	w(oceanwpSearchForm(NewArray()))
	w("</div><!-- #searchform-dropdown -->\n")
}

// aSearchLabels are the label texts and attributes of the header search forms.
type aSearchLabels struct {
	label, formAttr, inputAttr string
	display                    bool
}

func aSearchLabelsFor(inputAria string) aSearchLabels {
	display := oceanwpIsAccessibilityFeatureEnabled("ocean_display_header_search_form_label", none)
	custom := oceanwpGetHeaderSearchFormLabel()
	l := aSearchLabels{label: oceanwpThemeStrings("owp-string-search-form-label"), display: display}
	if !Empty(custom) {
		l.label = custom.String()
	}
	if !display {
		l.formAttr = sprintf(`aria-label="%s"`, EscHTML(l.label))
		l.inputAttr = sprintf(`aria-label="%s"`, EscHTML(inputAria))
	}
	return l
}

func aSearchOverlay() {
	postType := mod("ocean_menu_search_source", "any")
	attrs := applyFilters("oceanwp_attrs_overlay_search_bar", S("")).String()
	anchor := oceanwpThemeStrings("owp-string-hs-overlay-close-anchor")
	id := oceanwpUniqueId("ocean-search-overlay-")
	a11y := oceanwpIsAccessibilityFeatureEnabled("ocean_accessibility_header_search_tags", none)
	l := aSearchLabelsFor(oceanwpThemeStrings("owp-string-search-field"))
	closeNotice := oceanwpThemeStrings("owp-string-esc-close-notice")
	closeLabel := oceanwpThemeStrings("owp-string-close-search-form")
	placeholder := oceanwpThemeStrings("owp-string-search-overlay-search-text")
	desc := id + "-desc"
	closeTag, closeAttrs := "a", ""
	if a11y {
		closeTag, closeAttrs = "button", `type="button" class="button-close search-overlay-close"`
	} else {
		closeAttrs = sprintf(`href="%s" class="search-overlay-close"`, escURL(oceanGetSiteNameAnchors(anchor)))
	}
	closeButton := func() {
		w("            <", closeTag, " ", closeAttrs, " aria-label=\"", EscHTML(closeLabel), "\">\n                <span></span>\n            </", closeTag, ">\n        ")
	}
	w("\n<div id=\"searchform-overlay\" class=\"header-searchform-wrap clr\" ")
	w(attrs)
	w(">\n    <div class=\"container clr\">\n        <form ")
	w(l.formAttr)
	w(" role=\"search\" method=\"get\" class=\"header-searchform\" action=\"")
	w(aHomeURL())
	w("\">\n\n        ")
	if !l.display {
		closeButton()
	}
	w("\n        ")
	if l.display {
		w("            <label for=\"")
		w(EscHTML(id))
		w("\" class=\"header-overlay header-search-visible-label\">\n                ")
		w(EscHTML(l.label))
		w("            </label>\n        ")
	} else {
		w("            <span class=\"screen-reader-text\">\n                ")
		w(EscHTML(l.label))
		w("            </span>\n        ")
	}
	w("\n        <input type=\"search\" id=\"")
	w(EscHTML(id))
	w("\" class=\"searchform-overlay-input\" name=\"s\" autocomplete=\"off\" value=\"\" ")
	w(l.inputAttr)
	w(" aria-describedby=\"")
	w(EscHTML(desc))
	w("\" />\n\n        <span class=\"search-text\">\n            ")
	w(EscHTML(placeholder))
	w("            <span aria-hidden=\"true\" focusable=\"false\"><i></i><i></i><i></i></span>\n        </span>\n\n        ")
	if !postType.Is("any") {
		w("            <input type=\"hidden\" name=\"post_type\" value=\"")
		w(EscHTML(postType.String()))
		w("\">\n        ")
	}
	w("        ")
	do("wpml_add_language_form_field")
	w("\n        ")
	if l.display {
		closeButton()
	}
	w("\n        <span id=\"")
	w(EscHTML(desc))
	w("\" class=\"screen-reader-text\">\n            ")
	w(EscHTML(closeNotice))
	w("        </span>\n\n        </form>\n    </div>\n</div><!-- #searchform-overlay -->\n")
}

func aSearchReplace() {
	attrs := applyFilters("oceanwp_attrs_search_bar", S("")).String()
	postType := mod("ocean_menu_search_source", "any")
	id := oceanwpUniqueId("ocean-search-header-replace-")
	a11y := oceanwpIsAccessibilityFeatureEnabled("ocean_accessibility_header_search_tags", none)
	l := aSearchLabelsFor(oceanwpThemeStrings("owp-string-mobile-submit-search"))
	closeNotice := oceanwpThemeStrings("owp-string-esc-close-notice")
	closeLabel := oceanwpThemeStrings("owp-string-close-search-form")
	placeholder := oceanwpThemeStrings("owp-string-header-replace-search-text")
	desc := id + "-desc"
	closeTag, closeAttrs := "span", ""
	if a11y {
		closeTag, closeAttrs = "button", `type="button" class="button-close searchform-header-replace-close"`
	}
	w("\n<div id=\"searchform-header-replace\" class=\"header-searchform-wrap clr\" ")
	w(attrs)
	w(">\n    <form ")
	w(l.formAttr)
	w(" role=\"search\" method=\"get\" action=\"")
	w(aHomeURL())
	w("\" class=\"header-searchform\">\n\n        ")
	if l.display {
		w("            <label for=\"")
		w(EscHTML(id))
		w("\" class=\"header-replace header-search-visible-label\">\n                ")
		w(EscHTML(l.label))
		w("            </label>\n        ")
	} else {
		w("            <span class=\"screen-reader-text\">\n                ")
		w(EscHTML(l.label))
		w("            </span>\n        ")
	}
	w("\n        <input type=\"search\" id=\"")
	w(EscHTML(id))
	w("\" name=\"s\" autocomplete=\"off\" value=\"\" placeholder=\"")
	w(EscHTML(placeholder))
	w("\" ")
	w(l.inputAttr)
	w(" aria-describedby=\"")
	w(EscHTML(desc))
	w("\" />\n\n        ")
	if !postType.Is("any") {
		w("            <input type=\"hidden\" name=\"post_type\" value=\"")
		w(EscHTML(postType.String()))
		w("\">\n        ")
	}
	w("        ")
	do("wpml_add_language_form_field")
	w("\n        <span id=\"")
	w(EscHTML(desc))
	w("\" class=\"screen-reader-text\">\n            ")
	w(EscHTML(closeNotice))
	w("        </span>\n\n    </form>\n\n    <")
	w(closeTag)
	w(" id=\"searchform-header-replace-close\" ")
	w(closeAttrs)
	w(" aria-label=\"")
	w(EscHTML(closeLabel))
	w("\">\n        ")
	w(oceanwpIcon("close", "", "", "", true, false))
	w("    </")
	w(closeTag)
	w(">\n\n</div><!-- #searchform-header-replace -->\n")
}

// aSocialLinks prints the social profiles' list items of the header and top bar social menus.
func aSocialLinks(options, profiles V, blank bool, target, rel, external string) {
	for i, key := range keysOf(options) {
		val := options.A.Vals[i]
		url := profiles.Get(key)
		if !profiles.Isset(key) {
			url = S("")
		}
		label := ""
		if !Empty(val.Get("label")) {
			label = EscHTML(val.Get("label").String())
		}
		aria := `aria-label="` + label + `"`
		if blank {
			aria = `aria-label="` + label + ` ` + escHTML__("(opens in a new tab)") + `"`
		}
		if !Truthy(url) {
			continue
		}
		escaped := escURL(url.String())
		w(`<li class="oceanwp-` + EscHTML(key) + `">`)
		switch key {
		case "skype":
			w(`<a href="skype:` + EscHTML(url.String()) + `?call" aria-label="` + escHTML__("Skype (opens in your application)") + `" target="_self">`)
		case "email":
			w(`<a href="mailto:` + ctx("antispambot", S(EscHTML(url.String()))).String() + `" aria-label="` + escHTML__("Send email (opens in your application)") + `" target="_self">`)
		default:
			w(`<a href="` + escaped + `" ` + aria + ` target="_` + EscHTML(target) + `" ` + rel + `>`)
		}
		w(val.Get("icon_class").String())
		if external != "" && key != "skype" && key != "email" {
			w(external)
		}
		w("</a>")
		w("</li>")
	}
}

func aHeaderSocialPHP() {
	options := oceanwpSocialOptions()
	if Empty(options) {
		return
	}
	getID := mod("ocean_menu_social_template", nil)
	content := oceanwpSocialMenuContent()
	style := mod("ocean_menu_social_style", "simple")
	if !Truthy(style) {
		style = S("simple")
	}
	classes := List("oceanwp-social-menu", "clr")
	inner := List("social-menu-inner", "clr")
	if !Loose(S("simple"), style) {
		classes.Push(S("social-with-style"))
		inner.Push(style)
	} else {
		classes.Push(S("simple-social"))
	}
	profiles := mod("ocean_menu_social_profiles", nil)
	if !Truthy(profiles) && Empty(content) {
		return
	}
	target := mod("ocean_menu_social_target", "blank")
	external := mod("ocean_display_social_external_icon", false)
	rel := ""
	if target.Is("blank") {
		rel = `rel="noopener noreferrer"`
	}
	mark := ""
	if Truthy(external) && target.Is("blank") {
		mark = "<svg class=\"header-social-menu-external-mark\" aria-hidden=\"true\" focusable=\"false\" viewBox=\"0 0 16 16\" width=\"1em\" height=\"1em\">\n\t\t<path d=\"M5 3h8v8h-2V6.41l-6.29 6.3-1.42-1.42L9.59 5H5V3z\" fill=\"currentColor\"></path>\n\t</svg>"
	}
	w("\n<div class=\"")
	w(EscHTML(aImplode(" ", classes)))
	w("\">\n\n\t<div class=\"")
	w(EscHTML(aImplode(" ", inner)))
	w("\">\n\n\t\t")
	if !Empty(getID) {
		// Elementor, Beaver Builder and SiteOrigin are left out.
		aTemplateOutput(getID, content, "oceanwp_social_menu_content", true)
	} else {
		w("\n\t\t\t<ul aria-label=\"")
		w(escHTML__("Social links"))
		w("\">\n\n\t\t\t\t")
		aSocialLinks(options, profiles, Loose(S("blank"), target), target.String(), rel, mark)
		w("\n\t\t\t</ul>\n\n\t\t")
	}
	w("\n\t</div>\n\n</div>\n")
}
