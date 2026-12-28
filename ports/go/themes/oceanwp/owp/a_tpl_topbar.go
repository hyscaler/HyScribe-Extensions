// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// partials/topbar/*.php.

func aTopbarTemplates() {
	template("partials/topbar/content.php", aTopbarContent)
	template("partials/topbar/layout.php", aTopbarLayout)
	template("partials/topbar/nav.php", aTopbarNav)
	template("partials/topbar/social.php", aTopbarSocial)
}

func aTopbarContent() {
	tmpl := mod("ocean_top_bar_template", nil)
	getContent := oceanwpTopbarTemplateContent()
	content := oceanwpTmTranslation("ocean_top_bar_content", mod("ocean_top_bar_content", nil))
	// The Customizer preview is left out.
	if Empty(tmpl) && Empty(content) && !is("has_nav_menu", S("topbar_menu")) {
		return
	}
	w("\n\t<div id=\"top-bar-content\" class=\"")
	w(EscHTML(oceanwpTopbarContentClasses()))
	w("\">\n\n\t\t")
	if is("has_nav_menu", S("topbar_menu")) {
		templatePart("partials/topbar/nav", "")
	}
	w("\n\t\t")
	if !Empty(tmpl) {
		w("\n\t\t\t<div id=\"topbar-template\">\n\n\t\t\t\t")
		// Elementor, Beaver Builder and SiteOrigin are left out.
		aTemplateOutput(tmpl, getContent, "oceanwp_topbar_template_content", true)
		w("\n\t\t\t</div>\n\n\t\t\t")
	} else {
		w("\n\t\t\t")
		if !Empty(content) {
			w("\n\t\t\t\t<span class=\"topbar-content\">\n\n\t\t\t\t\t")
			w(aDoShortcode(S(oceanwpKsesRichText(content.String()))).String())
			w("\n\t\t\t\t</span>\n\n\t\t\t\t")
		}
	}
	w("\n\t</div><!-- #top-bar-content -->\n\n")
}

func aTopbarLayout() {
	classes := List("clr")
	if !aTrue(mod("ocean_top_bar_full_width", false)) {
		classes.Push(S("container"))
	}
	if !Truthy(mod("ocean_top_bar_content", nil)) {
		classes.Push(S("has-no-content"))
	}
	w("\n")
	do("ocean_before_top_bar")
	w("\n<div id=\"top-bar-wrap\" class=\"")
	w(EscHTML(oceanwpTopbarClasses()))
	w("\">\n\n\t<div id=\"top-bar\" class=\"")
	w(EscHTML(aImplode(" ", classes)))
	w("\">\n\n\t\t")
	do("ocean_before_top_bar_inner")
	w("\n\t\t<div id=\"top-bar-inner\" class=\"clr\">\n\n\t\t\t")
	templatePart("partials/topbar/content", "")
	if aTrue(mod("ocean_top_bar_social", true)) {
		templatePart("partials/topbar/social", "")
	}
	w("\n\t\t</div><!-- #top-bar-inner -->\n\n\t\t")
	do("ocean_after_top_bar_inner")
	w("\n\t</div><!-- #top-bar -->\n\n</div><!-- #top-bar-wrap -->\n\n")
	do("ocean_after_top_bar")
}

func aTopbarNav() {
	w("\n<div id=\"top-bar-nav\" class=\"navigation clr\">\n\n\t")
	location := applyFilters("ocean_topbar_menu_location", S("topbar_menu"))
	if is("has_nav_menu", location) {
		aNavMenu(Map("theme_location", location, "fallback_cb", false, "container", false, "menu_class", "top-bar-menu dropdown-menu sf-menu"))
	}
	w("\n</div>\n")
}

func aTopbarSocial() {
	options := oceanwpSocialOptions()
	if Empty(options) {
		return
	}
	classes := ""
	switch style := mod("ocean_top_bar_style", "one"); {
	case style.Is("one"):
		classes = "top-bar-right"
	case style.Is("two"):
		classes = "top-bar-left"
	case style.Is("three"):
		classes = "top-bar-centered"
	}
	getID := mod("ocean_top_bar_social_alt_template", nil)
	content := oceanwpTopBarSocialAltContent()
	if Truthy(getID) {
		w("\n\t<div id=\"top-bar-social-alt\" class=\"clr ")
		w(EscHTML(classes))
		w("\">\n\t\t")
		// Elementor, Beaver Builder and SiteOrigin are left out.
		aTemplateOutput(getID, content, "oceanwp_top_bar_social_alt_content", true)
		w("\t</div><!-- #top-bar-social-alt -->\n\n\t")
		return
	}
	profiles := mod("ocean_top_bar_social_profiles", nil)
	if !Truthy(profiles) {
		return
	}
	target := mod("ocean_top_bar_social_target", "blank")
	if !Truthy(target) {
		target = S("blank")
	}
	external := mod("ocean_display_top_bar_social_external_icon", false)
	rel := ""
	if target.Is("blank") {
		rel = `rel="noopener noreferrer"`
	}
	mark := ""
	if Truthy(external) && target.Is("blank") {
		mark = "<svg class=\"top-bar-social-menu-external-mark oceanwp-social-external-mark\" aria-hidden=\"true\" focusable=\"false\" viewBox=\"0 0 16 16\" width=\"1em\" height=\"1em\">\n\t\t<path d=\"M5 3h8v8h-2V6.41l-6.29 6.3-1.42-1.42L9.59 5H5V3z\" fill=\"currentColor\"></path>\n\t</svg>"
	}
	w("\n<div id=\"top-bar-social\" class=\"clr ")
	w(EscHTML(classes))
	w("\">\n\n\t<ul class=\"clr\" aria-label=\"")
	w(escHTML__("Social links"))
	w("\">\n\n\t\t")
	aSocialLinks(options, profiles, target.Is("blank"), target.String(), rel, mark)
	w("\n\t</ul>\n\n</div><!-- #top-bar-social -->\n")
}
