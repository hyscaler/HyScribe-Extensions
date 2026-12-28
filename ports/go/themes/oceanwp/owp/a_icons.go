// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/oceanwp-theme-icons.php and inc/oceanwp-svg.php.

// registerHeaderIcons adds the hooks of inc/oceanwp-svg.php. Its
// ocean_comp_svg_disable_option() on init, which turns a boolean
// ocean_disable_svg_icons into a string with set_theme_mod(), is left out:
// it writes, and the callers below read a boolean the same way.
func registerHeaderIcons() {
	// oceanwp-svg.php: add_action( 'wp_footer', 'ocean_get_svg_icon' ).
	action("wp_footer", 10, 1, func([]V) { oceanGetSvgIcon() })
}

// oceanwpThemeIcons is oceanwp_theme_icons(), built once per request.
func oceanwpThemeIcons() V {
	return once("a_theme_icons", func() V {
		icons := NewArray()
		for _, i := range aIconTable {
			icons.Set(i[0], Map("sili", i[1], "fai", i[2], "svg", i[3]))
		}
		return applyFilters("oceanwp_theme_icons", icons)
	})
}

// oceanwpThemeIconClass is oceanwp_theme_icon_class().
func oceanwpThemeIconClass() string {
	c := mod("ocean_theme_default_icons", "sili")
	if !c.Is("sili") && !c.Is("fai") && !c.Is("svg") {
		return __("Please select an icon type.")
	}
	return applyFilters("oceanwp_theme_icon_class", c).String()
}

// oceanwpThemeBlogMetaSeparator is oceanwp_theme_blog_meta_separator().
func oceanwpThemeBlogMetaSeparator() string {
	style := mod("ocean_blog_meta_separator", "default")
	if !Truthy(style) {
		style = S("default")
	}
	return applyFilters("oceanwp_theme_blog_meta_separator", style).String()
}

// oceanwpThemeSinglePostSeparator is oceanwp_theme_single_post_separator().
func oceanwpThemeSinglePostSeparator() string {
	style := mod("ocean_blog_single_meta_separator", "default")
	if !Truthy(style) {
		style = S("default")
	}
	return applyFilters("oceanwp_theme_single_post_separator", style).String()
}

// getOceanIcon is get_ocean_icon( $args ): the icon font's markup, null
// for no icon.
func getOceanIcon(args V) V {
	if Empty(args) {
		return S(__("Please define default parameters in the form of an array."))
	}
	if !args.Exists("icon") {
		return none
	}
	icons := oceanwpThemeIcons()
	class := oceanwpThemeIconClass()
	args = ParseArgs(args, Map("icon", "", "class", "", "aria_hidden", true))
	icon := args.Get("icon")
	if Empty(icon) || icon.Is("none") {
		return none
	}
	ariaHidden := ""
	if aTrue(args.Get("aria_hidden")) {
		ariaHidden = ` aria-hidden="true"`
	}
	extra := ""
	if !Empty(args.Get("class")) {
		extra = args.Get("class").String()
	}
	entry := icons.Get(icon.String())
	if entry.K == Null {
		return none
	}
	return S(`<i class="` + extra + ` ` + entry.Get(class).String() + `"` + ariaHidden + ` role="img"></i>`)
}

// oceanwpPrintIcon is oceanwp_print_icon( $args, false ).
func oceanwpPrintIcon(args V) string {
	if Empty(args) {
		return __("Please define default parameters in the form of an array.")
	}
	icon := ""
	iconType := mod("ocean_theme_default_icons", "sili")
	if !Empty(iconType) {
		switch {
		case iconType.Is("sili") || iconType.Is("fai"):
			icon = getOceanIcon(args).String()
		case iconType.Is("svg"):
			icon = oceanSvgPrintIcon(args)
		default:
			return __("Please define an icon type.")
		}
	}
	return applyFilters("oceanwp_print_icon_"+icon, S(icon)).String()
}

// oceanwpIcon is oceanwp_icon( $icon, false, $class, $title, $desc,
// $aria_hidden, $fallback ); callers print what it answers.
func oceanwpIcon(icon, class, title, desc string, ariaHidden, fallback bool) string {
	icon = sanitizeHTMLClass(icon)
	class = sanitizeHTMLClass(class)
	if title != "" {
		title = ctx("sanitize_text_field", S(title)).String()
	}
	if desc != "" {
		desc = ctx("sanitize_text_field", S(desc)).String()
	}
	out := oceanwpPrintIcon(Map("icon", icon, "class", class, "title", title, "desc", desc, "area_hidden", ariaHidden, "fallback", fallback))
	return applyFilters("oceanwp_icon_"+out, S(out)).String()
}

// aSvgOff is whether ocean_disable_svg_icons or the icon type turn the SVG icons off.
func aSvgOff() bool {
	v := mod("ocean_disable_svg_icons", "enabled")
	return aTrue(v) || v.Is("disabled") || oceanwpThemeIconClass() != "svg"
}

// oceanGetSvgIcon is ocean_get_svg_icon(), on wp_footer: the SVG sprite.
// The ocean_get_svg_icon filter, which names the file to include, is
// not run: the port holds only the theme's own file.
func oceanGetSvgIcon() {
	if aSvgOff() {
		return
	}
	w(aSvgSprite)
}

// oceanSvgIcon is ocean_svg_icon( $args, false ): null when off.
func oceanSvgIcon(args V) V {
	if aSvgOff() {
		return none
	}
	if Empty(args) {
		return S(__("Please define default parameters in the form of an array."))
	}
	icons := oceanwpThemeIcons()
	class := oceanwpThemeIconClass()
	args = ParseArgs(args, Map("icon", "", "class", "", "title", "", "desc", "", "aria_hidden", true, "fallback", false))
	icon := args.Get("icon")
	if Empty(icon) || icon.Is("none") {
		return none
	}
	ariaHidden := ""
	if aTrue(args.Get("aria_hidden")) {
		ariaHidden = ` aria-hidden="true"`
	}
	labelled := ""
	if Truthy(args.Get("title")) && Truthy(args.Get("desc")) {
		labelled = ` aria-labelledby="title desc"`
	}
	has := ""
	if entry := icons.Get(icon.String()); entry.K != Null {
		has = entry.Get(class).String()
	}
	extra := ""
	if !Empty(args.Get("class")) {
		extra = args.Get("class").String()
	}
	svg := `<svg class="owp-icon owp-icon--` + has + ` ` + extra + `"` + ariaHidden + labelled + ` role="img">`
	if Truthy(args.Get("title")) {
		svg += "<title>" + EscHTML(args.Get("title").String()) + "</title>"
	}
	if Truthy(args.Get("desc")) {
		svg += "<desc>" + EscHTML(args.Get("desc").String()) + "</desc>"
	}
	svg += `<use xlink:href="#owp-icon-` + has + `"></use>`
	svg += "</svg>"
	if Truthy(args.Get("fallback")) {
		svg += `<span class="svg-fallback icon--` + has + `"></span>`
	}
	return S(svg)
}

// oceanSvgIconAllowedHtml is ocean_svg_icon_allowed_html().
func oceanSvgIconAllowedHtml() V {
	empty := NewArray
	return applyFilters("ocean_svg_icon_allowed_html", Map(
		"svg", Map("class", empty(), "aria-hidden", empty(), "role", empty()),
		"use", Map("xlink:href", empty()),
	))
}

// oceanSvgPrintIcon is ocean_svg_print_icon( $args, false ).
func oceanSvgPrintIcon(args V) string {
	if Empty(args) {
		return __("Please define default parameters in the form of an array.")
	}
	icon := ctx("wp_kses", oceanSvgIcon(args), oceanSvgIconAllowedHtml()).String()
	return applyFilters("ocean_svg_print_icon_"+icon, S(icon)).String()
}
