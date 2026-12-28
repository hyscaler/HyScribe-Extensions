// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// partials/header/style/*.php. Elementor, Beaver Builder and SiteOrigin
// templates are left out: a template post prints as the block editor's.

func aStyleTemplates() {
	template("partials/header/style/center-header.php", aCenterHeader)
	template("partials/header/style/custom-header.php", aCustomHeader)
	template("partials/header/style/full-screen-header.php", aFullScreenHeader)
	template("partials/header/style/medium-header.php", aMediumHeader)
	template("partials/header/style/medium-header-search.php", aMediumHeaderSearch)
	template("partials/header/style/top-header.php", aTopHeader)
	template("partials/header/style/vertical-header.php", aVerticalHeader)
	template("partials/header/style/vertical-header-search.php", aVerticalHeaderSearch)
	template("partials/header/style/vertical-header-toggle.php", aVerticalHeaderToggle)
}

// aContainerClasses are "clr" and, unless the header is full width, "container".
func aContainerClasses() V {
	classes := List("clr")
	if !aTrue(mod("ocean_header_full_width", false)) {
		classes.Push(S("container"))
	}
	return classes
}

// aLeftMenu is the center header's left menu setting.
func aLeftMenu() V {
	left := mod("ocean_center_header_left_menu", nil)
	if left.Is("0") {
		left = S("")
	}
	return applyFilters("ocean_center_header_left_menu", left)
}

func aCenterHeader() {
	classes := aContainerClasses()
	position := mod("ocean_center_header_menu_position", "centered")
	if !Truthy(position) {
		position = S("centered")
	}
	classes.Push(position)
	left := aLeftMenu()
	right := applyFilters("ocean_main_menu_location", S("main_menu"))
	rightCustom := applyFilters("ocean_custom_menu", right)
	retina := oceanwpHeaderRetinaLogoSetting()
	navAria := sprintf(`aria-label="%s"`, EscHTML(escHTML__("Main website navigation")))
	w("\n")
	do("ocean_before_header_inner")
	w("\n<div id=\"site-header-inner\" class=\"")
	w(EscHTML(aImplode(" ", classes)))
	w("\">\n\n\t")
	do("ocean_header_inner_left_content")
	w("\n\t")
	templatePart("partials/header/logo", "")
	w("\n\t")
	if aTrue(mod("ocean_menu_social", false)) {
		templatePart("partials/header/social", "")
	}
	w("\n\t")
	wrapClasses := oceanwpHeaderMenuClasses("wrapper")
	innerClasses := oceanwpHeaderMenuClasses("inner")
	menuClasses := "main-menu dropdown-menu sf-menu clr"
	leftArgs := Map("menu", left, "container", false, "fallback_cb", false, "items_wrap", "%3$s",
		"link_before", `<span class="text-wrap">`, "link_after", "</span>")
	rightArgs := Map("theme_location", right, "container", false, "fallback_cb", false, "items_wrap", "%3$s",
		"link_before", `<span class="text-wrap">`, "link_after", "</span>")
	if !rightCustom.Is("") {
		rightArgs.Set("menu", rightCustom)
	}
	do("ocean_before_nav")
	w("\n\t<div id=\"site-navigation-wrap\" class=\"")
	w(EscHTML(wrapClasses))
	w("\">\n\n\t\t")
	do("ocean_before_nav_inner")
	w("\n\t\t<nav id=\"site-navigation\" class=\"")
	w(EscHTML(innerClasses))
	w("\" ")
	oceanwpSchemaMarkup("site_navigation")
	w(" ")
	w(navAria)
	w(">\n\n\t\t\t<ul class=\"left-menu ")
	w(EscHTML(menuClasses))
	w("\">\n\t\t\t\t")
	if Truthy(left) {
		aNavMenu(leftArgs)
	}
	w("\t\t\t</ul>\n\n\t\t\t")
	do("ocean_before_logo")
	w("\n\t\t\t<div class=\"middle-site-logo ")
	w(EscHTML(oceanwpHeaderLogoClasses()))
	w("\">\n\n\t\t\t\t")
	do("ocean_before_logo_inner")
	w("\n\t\t\t\t")
	if is("has_custom_logo") {
		do("ocean_before_logo_img")
		aCustomLogo(retina)
		do("ocean_after_logo_img")
	} else {
		w("\n\t\t\t\t\t<a href=\"")
		w(aHomeURL())
		w("\" rel=\"home\" class=\"site-title site-logo-text\">")
		w(EscHTML(get("get_bloginfo", S("name")).String()))
		w("</a>\n\n\t\t\t\t")
	}
	w("\n\t\t\t\t")
	do("ocean_after_logo_inner")
	w("\n\t\t\t</div>\n\n\t\t\t")
	do("ocean_after_logo")
	w("\n\t\t\t<ul class=\"right-menu ")
	w(EscHTML(menuClasses))
	w("\">\n\n\t\t\t\t")
	if is("has_nav_menu", right) {
		aNavMenu(rightArgs)
		if oceanwpMenuSearchStyle() == "drop_down" {
			templatePart("partials/header/search-dropdown", "")
		}
		// WooCommerce's cart is left out.
	}
	w("\n\t\t\t</ul>\n\n\t\t\t")
	if oceanwpMenuSearchStyle() == "header_replace" {
		templatePart("partials/header/search-replace", "")
	}
	w("\n\t\t</nav><!-- #site-navigation -->\n\n\t\t")
	do("ocean_after_nav_inner")
	w("\n\t</div><!-- #site-navigation-wrap -->\n\n\t")
	do("ocean_header_inner_right_content")
	w("\n</div><!-- #site-header-inner -->\n\n")
	templatePart("partials/mobile/mobile-dropdown", "")
	w("\n")
	do("ocean_after_header_inner")
}

func aCustomHeader() {
	getID := oceanwpCustomHeaderTemplate()
	content := oceanwpHeaderTemplateContent()
	classes := List("clr")
	if aTrue(mod("ocean_add_custom_header_container", true)) {
		classes.Push(S("container"))
	}
	w("\n")
	do("ocean_before_header_inner")
	w("\n<div id=\"site-header-inner\" class=\"")
	w(EscHTML(aImplode(" ", classes)))
	w("\">\n\n\t")
	aTemplateOutput(getID, content, "ocean_header_template_content", true)
	w("\n</div>\n\n")
	templatePart("partials/mobile/mobile-dropdown", "")
	w("\n")
	do("ocean_after_header_inner")
}

func aFullScreenHeader() {
	classes := aContainerClasses()
	anchor := EscHTML(oceanwpThemeStrings("owp-string-fullscreen-header-anchor"))
	a11y := oceanwpIsSemanticDesktopHeaderEnabled()
	menuLabel := escHTML__("Main Menu")
	ariaAttrs := `aria-expanded="false" aria-controls="full-screen-menu"`
	tag := "a"
	attrs := sprintf(`href="%s" class="menu-bar" %s`, escURL(oceanGetSiteNameAnchors(anchor)), ariaAttrs)
	if a11y {
		tag = "button"
		attrs = `type="button" class="menu-bar" ` + ariaAttrs
	}
	w("\n")
	do("ocean_before_header_inner")
	w("\n<div id=\"site-header-inner\" class=\"")
	w(EscHTML(aImplode(" ", classes)))
	w("\">\n\n\t")
	do("ocean_header_inner_left_content")
	w("\n\t")
	templatePart("partials/header/logo", "")
	w("\n\t<div id=\"site-navigation-wrap\" class=\"clr\">\n\n\t\t<div class=\"menu-bar-wrap clr\">\n\t\t\t<div class=\"menu-bar-inner clr\">\n\t\t\t\t\n\t\t\t\t<")
	w(tag)
	w(" ")
	w(attrs)
	w(">\n\t\t\t\t\t<span class=\"ham\" aria-hidden=\"true\" focusable=\"false\"></span>\n\t\t\t\t\t<span class=\"screen-reader-text\">")
	w(EscHTML(menuLabel))
	w("</span>\n\t\t\t\t</")
	w(tag)
	w(">\n\n\t\t\t</div>\n\t\t</div>\n\n\t\t<div id=\"full-screen-menu\" class=\"clr\">\n\t\t\t<div id=\"full-screen-menu-inner\" class=\"clr\">\n\t\t\t\t")
	templatePart("partials/header/nav", "")
	w("\n\t\t\t\t<span class=\"screen-reader-text\">\n\t\t\t\t\t")
	w(escHTML__("Press Escape to close the Main Menu panel"))
	w("\t\t\t\t</span>\n\n\t\t\t</div>\n\t\t</div>\n\n\t</div><!-- #site-header-wrap -->\n\n\t")
	do("ocean_header_inner_right_content")
	w("\n</div><!-- #site-header-inner -->\n\n")
	templatePart("partials/mobile/mobile-dropdown", "")
	w("\n")
	do("ocean_after_header_inner")
}

func aMediumHeader() {
	elements := oceanwpMediumHeaderElements()
	classes := List("bottom-header-wrap", "clr")
	if aTrue(mod("ocean_medium_header_stick_menu", false)) {
		classes.Push(S("fixed-scroll"))
	}
	w("\n")
	do("ocean_before_header_inner")
	w("\n<div id=\"site-header-inner\" class=\"clr\">\n\n\t")
	if !Empty(elements) {
		w("\n\t\t<div class=\"top-header-wrap clr\">\n\t\t\t<div class=\"container clr\">\n\t\t\t\t<div class=\"top-header-inner clr\">\n\n\t\t\t\t\t")
		for count, element := range elements.Values() {
			e := List("top-col", "clr", "col-"+itoa(int64(count+1)))
			if element.Is("logo") {
				e.Push(S("logo-col"))
			}
			w("\n\t\t\t\t\t\t<div class=\"")
			w(EscHTML(aImplode(" ", e)))
			w("\">\n\n\t\t\t\t\t\t\t")
			switch {
			case element.Is("searchfrom"):
				templatePart("partials/header/style/medium-header-search", "")
			case element.Is("logo"):
				templatePart("partials/header/logo", "")
			case element.Is("social"):
				if aTrue(mod("ocean_menu_social", false)) {
					templatePart("partials/header/social", "")
				}
			}
			w("\n\t\t\t\t\t\t</div>\n\n\t\t\t\t\t\t")
		}
		w("\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t</div>\n\n\t\t")
	}
	w("\n\t<div class=\"")
	w(EscHTML(aImplode(" ", classes)))
	w("\">\n\n\t\t")
	templatePart("partials/header/nav", "")
	w("\n\t\t")
	templatePart("partials/mobile/mobile-icon", "")
	w("\n\t\t")
	templatePart("partials/mobile/mobile-dropdown", "")
	w("\n\t</div>\n\n</div><!-- #site-header-inner -->\n\n")
	do("ocean_after_header_inner")
}

// aHeaderSearchLabel is the label text of the medium and vertical header searches.
func aHeaderSearchLabel() (string, bool) {
	display := oceanwpIsAccessibilityFeatureEnabled("ocean_display_header_search_form_label", none)
	custom := oceanwpGetHeaderSearchFormLabel()
	label := oceanwpThemeStrings("owp-string-mobile-search")
	if !Empty(custom) {
		label = custom.String()
	}
	return label, display
}

func aMediumHeaderSearch() {
	postType := mod("ocean_menu_search_source", "any")
	label, display := aHeaderSearchLabel()
	formAria := oceanwpThemeStrings("owp-string-website-search-form")
	inputAria := oceanwpThemeStrings("owp-string-search-field")
	placeholder := oceanwpThemeStrings("owp-string-medium-header-search-text")
	labelClass := "screen-reader-text"
	inputAttr := ""
	if display {
		labelClass = "medium-header-search-visible-label"
	} else {
		inputAttr = sprintf(`aria-label="%s"`, EscHTML(inputAria))
	}
	w("\n<div id=\"medium-searchform\" class=\"header-searchform-wrap clr\">\n\t<form id=\"medh-search\" method=\"get\" action=\"")
	w(aHomeURL())
	w("\" class=\"header-searchform\" role=\"search\" aria-label=\"")
	w(EscHTML(formAria))
	w("\">\n\t\t\n\t\t<label for=\"medh-input\" class=\"")
	w(EscHTML(labelClass))
	w("\">\n\t\t\t")
	w(EscHTML(label))
	w("\t\t</label>\n\n\t\t<input id=\"medh-input\" type=\"search\" name=\"s\" autocomplete=\"off\" value=\"\" placeholder=\"")
	w(EscHTML(placeholder))
	w("\" ")
	w(inputAttr)
	w("/>\n\n\t\t<button type=\"submit\" class=\"search-submit\">")
	w(oceanwpIcon("search", "", "", "", true, false))
	w("\t\t\t<span class=\"screen-reader-text\">\n\t\t\t\t")
	w(EscHTML(oceanwpThemeStrings("owp-string-mobile-submit-search")))
	w("\t\t\t</span>\n\t\t</button>\n\t\t\n\t\t<div class=\"search-bg\"></div>\n\n\t\t")
	if !postType.Is("any") {
		w("\t\t\t<input type=\"hidden\" name=\"post_type\" value=\"")
		w(EscHTML(postType.String()))
		w("\">\n\t\t")
	}
	w("\t\t")
	do("wpml_add_language_form_field")
	w("\n\t</form>\n</div><!-- #medium-searchform -->\n")
}

func aTopHeader() {
	position := mod("ocean_top_header_menu_position", "before")
	classes := aContainerClasses()
	search := oceanwpMenuSearchStyle()
	logo := func() {
		w("\t<div class=\"header-bottom clr\">\n\t\t<div class=\"container\">\n\t\t\t")
		templatePart("partials/header/logo", "")
		w("\t\t</div>\n\t</div>\n\t")
	}
	w("\n")
	if position.Is("after") {
		logo()
	}
	w("\n<div class=\"")
	w(EscHTML(oceanwpTopHeaderClasses()))
	w("\">\n\n\t")
	do("ocean_before_header_inner")
	w("\n\t<div id=\"site-header-inner\" class=\"")
	w(EscHTML(aImplode(" ", classes)))
	w("\">\n\n\t\t")
	if search == "header_replace" {
		templatePart("partials/header/search-replace", "")
	}
	w("\n\t\t<div class=\"left clr\">\n\n\t\t\t<div class=\"inner\">\n\n\t\t\t\t")
	templatePart("partials/header/nav", "")
	w("\n\t\t\t\t")
	templatePart("partials/mobile/mobile-icon", "")
	w("\n\t\t\t</div>\n\n\t\t</div>\n\n\t\t<div class=\"right clr\">\n\n\t\t\t<div class=\"inner\">\n\n\t\t\t\t")
	if aTrue(mod("ocean_menu_social", false)) {
		templatePart("partials/header/social", "")
	}
	oceanwpTopHeaderSearch()
	switch search {
	case "drop_down":
		templatePart("partials/header/search-dropdown", "")
	case "overlay":
		templatePart("partials/header/search-overlay", "")
	}
	w("\n\t\t\t</div>\n\n\t\t</div>\n\n\t</div><!-- #site-header-inner -->\n\n\t")
	templatePart("partials/mobile/mobile-dropdown", "")
	w("\n\t")
	do("ocean_after_header_inner")
	w("\n</div><!-- .header-top -->\n\n")
	if position.Is("before") {
		logo()
	}
}

// aPostOf is a template post's content, "" when the post is gone.
func aPostOf(id V) V {
	if Empty(id) {
		return S("")
	}
	if p := get("get_post", id); Truthy(p) {
		return p.Get("post_content")
	}
	return S("")
}

func aVerticalHeader() {
	tmpl := mod("ocean_vertical_header_template", nil)
	content := aPostOf(tmpl)
	bottom := mod("ocean_vertical_header_bottom_template", nil)
	bottomContent := aPostOf(bottom)
	classes := List("clr")
	if !Empty(tmpl) {
		classes.Push(S("has-template"))
	}
	if !aTrue(mod("ocean_header_full_width", false)) {
		classes.Push(S("container"))
	}
	w("\n")
	do("ocean_before_header_inner")
	w("\n<div id=\"site-header-inner\" class=\"")
	w(EscHTML(aImplode(" ", classes)))
	w("\">\n\n\t")
	templatePart("partials/header/logo", "")
	w("\n\t")
	if !Empty(tmpl) {
		aTemplateOutput(tmpl, content, "oceanwp_vertical_header_content", false)
	} else {
		w("\n\t\t")
		templatePart("partials/header/nav", "")
		w("\n\t\t")
		if aTrue(mod("ocean_vertical_header_search_form", true)) {
			templatePart("partials/header/style/vertical-header-search", "")
		}
		w("\n\t\t")
		if aTrue(mod("ocean_menu_social", false)) {
			templatePart("partials/header/social", "")
		}
		w("\n\t\t")
		if !Empty(bottom) {
			aTemplateOutput(bottom, bottomContent, "oceanwp_vertical_header_bottom_content", false)
		}
		w("\n\t\t")
	}
	w("\n\t")
	templatePart("partials/mobile/mobile-icon", "")
	w("\n\t")
	templatePart("partials/header/style/vertical-header-toggle", "")
	w("\n</div>\n\n")
	templatePart("partials/mobile/mobile-dropdown", "")
	w("\n")
	do("ocean_after_header_inner")
}

func aVerticalHeaderSearch() {
	postType := mod("ocean_menu_search_source", "any")
	label, display := aHeaderSearchLabel()
	formAria := oceanwpThemeStrings("owp-string-website-search-form")
	inputAria := oceanwpThemeStrings("owp-string-search-field")
	placeholder := oceanwpThemeStrings("owp-string-vertical-header-search-text")
	labelClass := "screen-reader-text"
	inputAttr, placeholderAttr := "", ""
	if display {
		labelClass = "vertical-header-search-visible-label"
	} else {
		inputAttr = sprintf(`aria-label="%s"`, EscHTML(inputAria))
		placeholderAttr = sprintf(`placeholder="%s"`, EscHTML(placeholder))
	}
	w("\n<div id=\"vertical-searchform\" class=\"header-searchform-wrap clr\">\n\t<form id=\"verh-search\" method=\"get\" action=\"")
	w(aHomeURL())
	w("\" class=\"header-searchform\" role=\"search\" aria-label=\"")
	w(EscHTML(formAria))
	w("\">\n\t\t\n\t\t<label for=\"verh-input\" class=\"")
	w(EscHTML(labelClass))
	w("\">\n\t\t\t")
	w(EscHTML(label))
	w("\t\t</label>\n\n\t\t<input id=\"verh-input\" type=\"search\" name=\"s\" autocomplete=\"off\" value=\"\" ")
	w(placeholderAttr)
	w(" ")
	w(inputAttr)
	w("/>\n\n\t\t<button type=\"submit\" class=\"search-submit\" aria-label=\"")
	w(EscHTML(oceanwpThemeStrings("owp-string-mobile-submit-search")))
	w("\">\n\t\t\t")
	w(oceanwpIcon("search", "", "", "", true, false))
	w("\t\t</button>\n\n\t\t<div class=\"search-bg\"></div>\n\n\t\t")
	if !postType.Is("any") {
		w("\t\t\t<input type=\"hidden\" name=\"post_type\" value=\"")
		w(EscHTML(postType.String()))
		w("\">\n\t\t")
	}
	w("\t\t")
	do("wpml_add_language_form_field")
	w("\n\t</form>\n</div><!-- #vertical-searchform -->\n")
}

func aVerticalHeaderToggle() {
	attrs := applyFilters("oceanwp_attrs_vertical_header_style", S("")).String()
	anchor := EscHTML(oceanwpThemeStrings("owp-string-vertical-header-anchor"))
	a11y := oceanwpIsSemanticDesktopHeaderEnabled()
	toggle := oceanwpThemeStrings("owp-string-vertical-header-toggle")
	ariaAttrs := `aria-expanded="false" aria-controls="site-header"`
	tag := "a"
	tagAttrs := sprintf(`href="%s" class="vertical-toggle" %s`, escURL(oceanGetSiteNameAnchors(anchor)), ariaAttrs)
	if a11y {
		tag = "button"
		tagAttrs = `type="button" class="vertical-toggle" ` + ariaAttrs
	}
	w("\n<")
	w(tag)
	w(" ")
	w(tagAttrs)
	w(">\n\t<span class=\"screen-reader-text\">")
	w(EscHTML(toggle))
	w("</span>\n\t<div class=\"hamburger hamburger--spin\" aria-hidden=\"true\" focusable=\"false\" ")
	w(attrs)
	w(">\n\t\t<div class=\"hamburger-box\">\n\t\t\t<div class=\"hamburger-inner\"></div>\n\t\t</div>\n\t</div>\n</")
	w(tag)
	w(">\n")
}
