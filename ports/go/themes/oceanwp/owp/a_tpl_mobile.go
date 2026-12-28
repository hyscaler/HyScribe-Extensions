// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import "strings"

// partials/mobile/*.php.

func aMobileTemplates() {
	template("partials/mobile/mobile-dropdown.php", aMobileDropdown)
	template("partials/mobile/mobile-fullscreen.php", aMobileFullscreen)
	template("partials/mobile/mobile-fullscreen-search.php", aMobileFullscreenSearch)
	template("partials/mobile/mobile-icon.php", aMobileIconPHP)
	template("partials/mobile/mobile-nav.php", aMobileNav)
	template("partials/mobile/mobile-search.php", aMobileSearch)
	template("partials/mobile/mobile-sidr-close.php", aMobileSidrClose)
}

// aMobileMenus are the menus of the dropdown and full screen mobile menus:
// the main menu's, the center header's left menu's and the top bar menu's
// arguments, and the left menu.
func aMobileMenus(menuClass V, context string) (V, V, V, V) {
	location := applyFilters("ocean_main_menu_location", S("main_menu"))
	menu := Map("theme_location", location)
	if menuClass.K != Null {
		menu.Set("menu_class", menuClass)
	}
	menu.Set("container", B(false))
	menu.Set("fallback_cb", B(false))
	menu.Set("custom_output", S("mobile_menu"))
	if custom := oceanwpHeaderCustomMenu(); Truthy(custom) {
		menu.Set("menu", custom)
	}
	left := aLeftMenu()
	leftArgs := Map("menu", left, "container", false, "fallback_cb", false)
	top := Map("theme_location", "topbar_menu")
	if menuClass.K != Null {
		top.Set("menu_class", menuClass)
	}
	top.Set("container", B(false))
	top.Set("fallback_cb", B(false))
	menu = oceanwpApplyNavWalkerContext(menu, context)
	leftArgs = oceanwpApplyNavWalkerContext(leftArgs, context)
	top = oceanwpApplyNavWalkerContext(top, context)
	return menu, leftArgs, top, left
}

// aMobileMenuItems prints the mobile menus: the mobile menu location's, or
// the left, main and top bar menus.
func aMobileMenuItems(menu, leftArgs, top, left V) {
	if is("has_nav_menu", S("mobile_menu")) {
		templatePart("partials/mobile/mobile-nav", "")
		return
	}
	if oceanwpHeaderStyle() == "center" && Truthy(left) {
		aNavMenu(leftArgs)
	}
	aNavMenu(menu)
	if is("has_nav_menu", S("topbar_menu")) {
		aNavMenu(top)
	}
}

// aMobileNavClasses are the mobile menus' nav classes.
func aMobileNavClasses() string {
	if aTrue(mod("ocean_menu_social", false)) {
		return "clr has-social"
	}
	return "clr"
}

func aMobileDropdown() {
	if oceanwpMobileMenuStyle() != "dropdown" || !oceanwpDisplayNavigation() {
		return
	}
	classes := aMobileNavClasses()
	attrs := applyFilters("oceanwp_attrs_mobile_dropdown", S("")).String()
	menu, leftArgs, top, left := aMobileMenus(none, "mobile-dropdown")
	w("\n<div id=\"mobile-dropdown\" class=\"clr\" ")
	w(attrs)
	w(">\n\n\t<nav class=\"")
	w(EscHTML(classes))
	w("\" aria-label=\"")
	w(escHTML__("Mobile navigation"))
	w("\"")
	oceanwpSchemaMarkup("site_navigation")
	w(">\n\n\t\t")
	aMobileMenuItems(menu, leftArgs, top, left)
	if aTrue(mod("ocean_menu_social", false)) {
		templatePart("partials/header/social", "")
	}
	if Truthy(mod("ocean_mobile_menu_search", true)) {
		templatePart("partials/mobile/mobile-search", "")
	}
	w("\n\t</nav>\n\n</div>\n")
}

func aMobileFullscreen() {
	if oceanwpMobileMenuStyle() != "fullscreen" || !oceanwpDisplayNavigation() {
		return
	}
	classes := aMobileNavClasses()
	attrs := applyFilters("oceanwp_attrs_mobile_fullscreen", S("")).String()
	closeExtra := applyFilters("oceanwp_attrs_mobile_fullscreen_close", S("")).String()
	menu, leftArgs, top, left := aMobileMenus(S("fs-dropdown-menu"), "mobile-fullscreen")
	a11y := oceanwpIsSemanticMobileHeaderEnabled()
	anchor := EscHTML(oceanwpThemeStrings("owp-string-mobile-fullscreen-anchor"))
	closeLabel := oceanwpThemeStrings("owp-string-close-mobile-menu")
	if closeLabel == "" || closeLabel == "0" {
		closeLabel = escHTML__("Close mobile menu")
	}
	closeTag, closeAttrs := "a", ""
	if a11y {
		closeTag = "button"
		closeAttrs = sprintf(`type="button" class="close" aria-label="%s" aria-controls="mobile-fullscreen" %s`, EscHTML(closeLabel), closeExtra)
	} else {
		closeAttrs = sprintf(`href="%s" class="close" aria-label="%s" aria-controls="mobile-fullscreen" %s`, escURL(oceanGetSiteNameAnchors(anchor)), EscHTML(closeLabel), closeExtra)
	}
	w("\n<div id=\"mobile-fullscreen\" class=\"clr\" ")
	w(attrs)
	w(">\n\n\t<div id=\"mobile-fullscreen-inner\" class=\"clr\">\n\n\t\t<")
	w(closeTag)
	w(" ")
	w(closeAttrs)
	w(">\n\t\t\t<div class=\"close-icon-wrap\" aria-hidden=\"true\">\n\t\t\t\t<div class=\"close-icon-inner\"></div>\n\t\t\t</div>\n\t\t</")
	w(closeTag)
	w(">\n\n\t\t<nav class=\"")
	w(EscHTML(classes))
	w("\" aria-label=\"")
	w(escHTML__("Mobile navigation"))
	w("\"")
	oceanwpSchemaMarkup("site_navigation")
	w(">\n\n\t\t\t")
	aMobileMenuItems(menu, leftArgs, top, left)
	if Truthy(mod("ocean_mobile_menu_search", true)) {
		templatePart("partials/mobile/mobile-fullscreen-search", "")
	}
	if aTrue(mod("ocean_menu_social", false)) {
		templatePart("partials/header/social", "")
	}
	w("\n\t\t</nav>\n\n\t</div>\n\n</div>\n")
}

func aMobileFullscreenSearch() {
	if oceanwpMobileMenuStyle() != "fullscreen" {
		return
	}
	postType := mod("ocean_menu_search_source", "any")
	id := oceanwpUniqueId("ocean-mobile-fs-search-")
	l := aSearchLabelsFor(oceanwpThemeStrings("owp-string-search-field"))
	w("\n<div id=\"mobile-search\" class=\"clr\">\n\t<form id=\"mfs-search\" ")
	w(l.formAttr)
	w(" method=\"get\" action=\"")
	w(aHomeURL())
	w("\" class=\"header-searchform\" role=\"search\">\n\t\t\n\t\t")
	if l.display {
		w("\t\t\t<label for=\"")
		w(EscHTML(id))
		w("\" class=\"mobile-fs-search-visible-label\">\n\t\t\t\t")
		w(EscHTML(l.label))
		w("\t\t\t</label>\n\t\t")
	} else {
		w("\t\t\t<span class=\"screen-reader-text\">\n\t\t\t\t")
		w(EscHTML(l.label))
		w("\t\t\t</span>\n\t\t")
	}
	w("\n\t\t<span class=\"search-text\">")
	w(EscHTML(oceanwpThemeStrings("owp-string-mobile-fs-search-text")))
	w("<span aria-hidden=\"true\" focusable=\"false\"><i></i><i></i><i></i></span></span>\n\t\t\n\t\t<input \n\t\t\tid=\"")
	w(EscHTML(id))
	w("\" \n\t\t\ttype=\"search\" \n\t\t\tname=\"s\" \n\t\t\tvalue=\"\" \n\t\t\tautocomplete=\"off\" \n\t\t\t")
	w(l.inputAttr)
	w(" \n\t\t/>\n\n\t\t")
	if !postType.Is("any") {
		w("\t\t\t<input type=\"hidden\" name=\"post_type\" value=\"")
		w(EscHTML(postType.String()))
		w("\">\n\t\t")
	}
	w("\t\t")
	do("wpml_add_language_form_field")
	w("\n\t</form>\n</div>\n")
}

func aMobileIconPHP() {
	if !oceanwpDisplayNavigation() {
		return
	}
	location := applyFilters("ocean_main_menu_location", S("main_menu"))
	msGlobal := applyFilters("ocean_ms_global_menu", B(false))
	toggleAttrs := applyFilters("oceanwp_menu_toggle_data_attrs", S("")).String()
	if !is("has_nav_menu", location) && !Truthy(msGlobal) {
		return
	}
	icon := applyFilters("ocean_mobile_menu_navbar_open_icon", mod("ocean_mobile_menu_open_icon", "fa fa-bars"))
	btn := mod("ocean_mobile_menu_open_hamburger", "default")
	text := oceanwpTmTranslation("ocean_mobile_menu_text", mod("ocean_mobile_menu_text", nil))
	if !Truthy(text) {
		text = S(escHTML__("Menu"))
	}
	closeText := oceanwpTmTranslation("ocean_mobile_menu_close_text", mod("ocean_mobile_menu_close_text", nil))
	if !Truthy(closeText) {
		closeText = S(escHTML__("Close"))
	}
	anchor := EscHTML(oceanwpThemeStrings("owp-string-mobile-icon-anchor"))
	a11y := oceanwpIsSemanticMobileHeaderEnabled()
	controls := "sidr"
	switch oceanwpMobileMenuStyle() {
	case "dropdown":
		controls = "mobile-dropdown"
	case "fullscreen":
		controls = "mobile-fullscreen"
	}
	state := `aria-controls="` + EscHTML(controls) + `"`
	if !strings.Contains(toggleAttrs, "aria-expanded") {
		state += ` aria-expanded="false"`
	}
	aria := escHTML__("Mobile Menu")
	tag := "a"
	attrs := sprintf(`href="%1$s" class="mobile-menu" %2$s %3$s aria-label="%4$s"`, escURL(oceanGetSiteNameAnchors(anchor)), toggleAttrs, state, aria)
	if a11y {
		tag = "button"
		attrs = sprintf(`type="button" class="mobile-menu" %1$s %2$s aria-label="%3$s"`, toggleAttrs, state, aria)
	}
	// WooCommerce's cart icon is left out.
	classes := "oceanwp-mobile-menu-icon clr mobile-right"
	if modIs("ocean_mobile_elements_positioning", "one", "three") {
		classes = "oceanwp-mobile-menu-icon clr mobile-left"
	}
	big := oceanwpHeaderStyle() == "big"
	w("\n\t")
	do("ocean_mobile_menu_icon_before")
	w("\n\t<div class=\"")
	w(EscHTML(classes))
	w("\">\n\n\t\t")
	do("ocean_before_mobile_icon")
	w("\n\t\t")
	if big {
		w("\t\t\t<div class=\"container clr\">\n\t\t\t")
	}
	w("\n\t\t")
	do("ocean_before_mobile_icon_inner")
	w("\n\t\t<")
	w(tag)
	w(" ")
	w(attrs)
	w(">\n\t\t\t")
	if !btn.Is("default") {
		w("\t\t\t\t<div class=\"hamburger hamburger--")
		w(EscHTML(btn.String()))
		w("\" aria-hidden=\"true\">\n\t\t\t\t\t<div class=\"hamburger-box\">\n\t\t\t\t\t\t<div class=\"hamburger-inner\"></div>\n\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t\t")
	} else {
		w("\t\t\t\t<i class=\"")
		w(EscHTML(icon.String()))
		w("\" aria-hidden=\"true\"></i>\n\t\t\t\t")
	}
	if Truthy(mod("ocean_mobile_menu_display_opening_text", true)) {
		w("\t\t\t\t<span class=\"oceanwp-text\">")
		w(aDoShortcode(text).String())
		w("</span>\n\t\t\t\t<span class=\"oceanwp-close-text\">")
		w(aDoShortcode(closeText).String())
		w("</span>\n\t\t\t\t")
	}
	w("\t\t</")
	w(tag)
	w(">\n\n\t\t")
	do("ocean_after_mobile_icon_inner")
	w("\n\t\t")
	if big {
		w("\t\t\t</div>\n\t\t\t")
	}
	w("\n\t\t")
	do("ocean_after_mobile_icon")
	w("\n\t</div><!-- #oceanwp-mobile-menu-navbar -->\n\n\t")
	do("ocean_mobile_menu_icon_after")
	w("\n")
}

func aMobileNav() {
	location := applyFilters("ocean_mobile_menu_location", S("mobile_menu"))
	style := oceanwpMobileMenuStyle()
	if style == "sidebar" && !is("has_nav_menu", location) && is("has_nav_menu", S("main_menu")) {
		location = applyFilters("ocean_main_menu_location", S("main_menu"))
	}
	args := Map("theme_location", location, "container", false, "fallback_cb", false, "custom_output", "mobile_menu")
	if style == "sidebar" {
		args.Set("menu_class", S("mobile-menu dropdown-menu"))
	}
	if style == "dropdown" {
		args = oceanwpApplyNavWalkerContext(args, "mobile-dropdown")
	} else if style == "fullscreen" {
		args = oceanwpApplyNavWalkerContext(args, "mobile-fullscreen")
	}
	if is("has_nav_menu", location) {
		w("\n\t<div id=\"mobile-nav\" class=\"navigation clr\">\n\n\t\t")
		aNavMenu(args)
		w("\n\t</div>\n\n")
	}
}

func aMobileSearch() {
	postType := mod("ocean_menu_search_source", "any")
	id := oceanwpUniqueId("ocean-mobile-search-")
	display := oceanwpIsAccessibilityFeatureEnabled("ocean_display_header_search_form_label", none)
	custom := oceanwpGetHeaderSearchFormLabel()
	label := oceanwpThemeStrings("owp-string-search-form-label")
	placeholder := oceanwpThemeStrings("owp-string-mobile-search-text")
	submit := oceanwpThemeStrings("owp-string-mobile-submit-search")
	input := oceanwpThemeStrings("owp-string-search-field")
	if !Empty(custom) {
		label = custom.String()
	}
	formAttr := sprintf(`aria-label="%s"`, EscHTML(label))
	inputAttr := sprintf(`aria-label="%s"`, EscHTML(input))
	labelClass := "screen-reader-text"
	if display {
		labelClass = "oceanwp-mobile-menu-search-visible-label"
	}
	w("\n<div id=\"mobile-menu-search\" class=\"clr\">\n\t<form ")
	w(formAttr)
	w(" method=\"get\" action=\"")
	w(aHomeURL())
	w("\" class=\"mobile-searchform\" role=\"search\">\n\t\t\n\t\t<span class=\"")
	w(EscHTML(labelClass))
	w("\">\n\t\t\t")
	w(EscHTML(label))
	w("\t\t</span>\n\n\t\t<input type=\"search\" id=\"")
	w(EscHTML(id))
	w("\" class=\"field\" name=\"s\" autocomplete=\"off\" value=\"\" placeholder=\"")
	w(EscHTML(placeholder))
	w("\" ")
	w(inputAttr)
	w(" />\n\t\t\n\t\t<button aria-label=\"")
	w(EscHTML(submit))
	w("\" type=\"submit\" class=\"searchform-submit\">\n\t\t\t")
	w(oceanwpIcon("search", "", "", "", true, false))
	w("\t\t</button>\n\n\t\t")
	if !postType.Is("any") {
		w("\t\t\t<input type=\"hidden\" name=\"post_type\" value=\"")
		w(EscHTML(postType.String()))
		w("\">\n\t\t")
	}
	w("\t\t")
	do("wpml_add_language_form_field")
	w("\n\t</form>\n</div>\n")
}

func aMobileSidrClose() {
	iconType := oceanwpThemeIconClass()
	icons := oceanwpThemeIcons()
	icon := S("")
	if v := icons.Get("close_x").Get(iconType); v.K != Null {
		icon = v
	}
	iconClass := mod("ocean_mobile_menu_close_btn_icon", icon)
	html := ""
	if iconType == "svg" {
		html = oceanwpIcon("close_x", "", "", "", true, false)
	} else {
		html = `<i class="icon ` + EscHTML(iconClass.String()) + `" aria-hidden="true"></i>`
	}
	applyFilters("ocean_mobile_menu_close_btn_icon", icon)
	text := oceanwpTmTranslation("ocean_mobile_menu_close_btn_text", mod("ocean_mobile_menu_close_btn_text", nil))
	if !Truthy(text) {
		text = S(escHTML__("Close Menu"))
	}
	anchor := EscHTML(oceanwpThemeStrings("owp-string-sidr-close-anchor"))
	a11y := oceanwpIsSemanticMobileHeaderEnabled()
	closeLabel := oceanwpThemeStrings("owp-string-close-mobile-menu")
	if closeLabel == "" || closeLabel == "0" {
		closeLabel = escHTML__("Close mobile menu")
	}
	tag, attrs := "a", ""
	if a11y {
		tag = "button"
		attrs = sprintf(`type="button" class="toggle-sidr-close" aria-label="%s" aria-controls="sidr"`, EscHTML(closeLabel))
	} else {
		attrs = sprintf(`href="%s" class="toggle-sidr-close" aria-label="%s" aria-controls="sidr"`, escURL(oceanGetSiteNameAnchors(anchor)), EscHTML(closeLabel))
	}
	w("\n<div id=\"sidr-close\">\n\t<")
	w(tag)
	w(" ")
	w(attrs)
	w(">\n\t\t")
	w(ctx("wp_kses_post", S(html)).String())
	w("\t\t<span class=\"close-text\">")
	w(aDoShortcode(text).String())
	w("</span>\n\t</")
	w(tag)
	w(">\n</div>\n")
}
