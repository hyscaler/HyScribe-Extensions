// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// The dynamic CSS: OCEANWP_Theme_Class::custom_css() and the ocean_head_css
// generators of inc/customizer/css-output/ and inc/helpers.php.

// registerCSS adds the CSS hooks in PHP's order: inc/helpers.php's filters
// (loaded before after_setup_theme), OCEANWP_Theme_Class's CSS hooks
// (functions.php constructor), then the css-output classes, which
// customizer.php creates on after_setup_theme at 4 in css.php's order.
func registerCSS() {
	// inc/helpers.php:2512 and 2654
	filter("ocean_head_css", 10, 1, func(a []V) V { return oceanwpPageHeaderOverlayCSS(cArg(a)) })
	filter("ocean_head_css", 20, 1, func(a []V) V { return oceanwpPageHeaderCSS(cArg(a)) })

	// functions.php:88, 100, 103; custom_style_css at 85 enqueues only the
	// file of the "file" mode, which HyScribe never writes.
	action("init", 10, 1, func([]V) { oceanwpThemeClassRemoveCustomizerCustomCSS() })
	action("wp_head", 999, 1, func([]V) { oceanwpThemeClassCustomCSS() })
	filter("wp_get_custom_css", 10, 1, func(a []V) V { return oceanwpMinifyCSS(cArg(a)) })

	// css-output/css-variables.php:29
	filter("ocean_head_css", 10, 1, func(a []V) V { return cCSSVariablesGenerateCSS(cArg(a)) })
	// css-output/typography.php:30 and 32 (its editor hooks act in the admin only)
	filter("ocean_head_css", 99, 1, func(a []V) V { return cTypographyGenerateCSS(cArg(a)) })
	action("wp_enqueue_scripts", 10, 1, func([]V) { cTypographyLoadFonts() })
	action("wp_head", 8, 0, func([]V) { cGoogleFontLinks() })
	// css-output/colors.php:21
	filter("ocean_head_css", 10, 1, func(a []V) V { return cColorsGenerateCSS(cArg(a)) })
	// css-output/style-settings.php:30
	filter("ocean_head_css", 10, 1, func(a []V) V { return cStyleSettingsGenerateCSS(cArg(a)) })
	// css-output/header.php:30 and 31
	filter("ocean_head_css", 10, 1, func(a []V) V { return cHeaderGenerateCSS(cArg(a)) })
	filter("ocean_head_css", 10, 1, func(a []V) V { return cHeaderHeaderImageCSS(cArg(a)) })
	// css-output/topbar.php:21
	filter("ocean_head_css", 10, 1, func(a []V) V { return cTopbarGenerateCSS(cArg(a)) })
	// css-output/blog.php:21
	filter("ocean_head_css", 10, 1, func(a []V) V { return cBlogGenerateCSS(cArg(a)) })
	// css-output/sidebar.php:21
	filter("ocean_head_css", 10, 1, func(a []V) V { return cSidebarGenerateCSS(cArg(a)) })
	// css-output/footer-widget.php:21
	filter("ocean_head_css", 10, 1, func(a []V) V { return cFooterWidgetGenerateCSS(cArg(a)) })
	// css-output/footer-copyright.php:21
	filter("ocean_head_css", 10, 1, func(a []V) V { return cFooterCopyrightGenerateCSS(cArg(a)) })
	// css-output/a11y.php:21
	action("wp_enqueue_scripts", 999, 1, func([]V) { cA11yAddInlineCSS() })
}

// cArg is a callback's first argument, null when it has none.
func cArg(a []V) V {
	if len(a) > 0 {
		return a[0]
	}
	return none
}

// oceanwpThemeClassCustomCSS prints the CSS of ocean_head_css in the head.
// The "file" styling mode prints the same: HyScribe writes no CSS file to
// uploads, and PHP prints in the head when that file does not exist.
func oceanwpThemeClassCustomCSS() {
	output := applyFilters("ocean_head_css", none)
	if Empty(output) {
		return
	}
	css := ctx("wp_strip_all_tags", S(oceanwpMinifyCSS(output).String())).String()
	w("<!-- OceanWP CSS -->\n<style type=\"text/css\">\n" + css + "\n</style>")
}

// oceanwpThemeClassRemoveCustomizerCustomCSS takes core's Additional CSS
// out of the head in the "file" mode, where the file would carry it.
// HyScribe writes no file, so like PHP without one it is not printed at all.
func oceanwpThemeClassRemoveCustomizerCustomCSS() {
	if !modIs("ocean_customzer_styling", "head", "file") {
		return
	}
	site.fail("remove_action", site.h.RemoveCore("wp_head", "wp_custom_css_cb", 11))
	site.fail("remove_action", site.h.RemoveCore("wp_head", "wp_custom_css_cb", 101))
}
