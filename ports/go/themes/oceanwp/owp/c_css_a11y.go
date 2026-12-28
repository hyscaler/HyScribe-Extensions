// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/customizer/css-output/a11y.php, translated by reference/transpile.py and checked by hand.

func cA11yAddInlineCSS() {
	var css V
	if oceanwpIsAccessibilityFeatureEnabled("ocean_accessibility_mode", none) {
		return
	}
	if !Truthy(mod("ocean_accessibility_keyboard_focus_outline", false)) {
		return
	}
	css = cA11yGenerateCSS()
	if Empty(css) {
		return
	}
	site.fail("wp_add_inline_style", site.h.AddInline(false, "oceanwp-style", css.String(), false))
}

func cA11yGenerateCSS() V {
	var buttonOutlineColor, buttonSelectors, css, focusableSelectors, socialSelectors V
	focusableSelectors = S("body :where(a[href],area[href],button:not([disabled]),input:not([type=\"hidden\"]):not([disabled]),select:not([disabled]),textarea:not([disabled]),summary,iframe,[tabindex]:not([tabindex=\"-1\"]),[role=\"button\"],[role=\"link\"],[role=\"menuitem\"],[role=\"tab\"],[contenteditable=\"true\"])")
	buttonSelectors = S("body :where(input[type=\"button\"]:not([disabled]),input[type=\"reset\"]:not([disabled]),input[type=\"submit\"]:not([disabled]),button[type=\"submit\"]:not([disabled]),.theme-button,.button,div.wpforms-container-full .wpforms-form input[type=\"submit\"],div.wpforms-container-full .wpforms-form button[type=\"submit\"],div.wpforms-container-full .wpforms-form .wpforms-page-button,.wp-block-button__link,.wp-element-button)")
	socialSelectors = S(".oceanwp-social-menu .colored ul li a:focus-visible,.oceanwp-social-menu .dark ul li a:focus-visible")
	buttonOutlineColor = cA11yGetButtonOutlineColor()
	css = S("/* OceanWP keyboard focus outline */")
	css = cat(css, cat(focusableSelectors, S(":focus{outline:2px solid currentColor;outline-offset:2px;}")))
	css = cat(css, cat(focusableSelectors, S(":focus:not(:focus-visible){outline:none;}")))
	css = cat(css, cat(focusableSelectors, S(":focus-visible{outline:2px solid currentColor;outline-offset:2px;}")))
	css = cat(css, cat(buttonSelectors, S(":focus-visible{outline-color:"), buttonOutlineColor, S(";}")))
	// The outline is white on the colored and dark header social icons, so make it two-tone there.
	css = cat(css, cat(socialSelectors, S("{outline-color:#333;box-shadow:0 0 0 2px #fff;}")))
	css = cat(css, cat(S("@media (forced-colors: active){"), focusableSelectors, S(":focus-visible,"), socialSelectors, S("{outline-color:Highlight;}}")))
	return css
}

func cA11yGetButtonOutlineColor() V {
	var color, defaultV V
	defaultV = cIf(true, oceanwpGetThemeModDefault("ocean_primary_color", S("#13aff0")), S("#13aff0"))
	color = mod("ocean_primary_color", defaultV)
	color = cSanitizeHexColor(color)
	return cIf(Truthy(color), color, S("#13aff0"))
}
