// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/customizer/css-output/footer-copyright.php, translated by reference/transpile.py and checked by hand.

func cFooterCopyrightGenerateCSS(output V) V {
	var bottomBackground, bottomBottomPadding, bottomColor, bottomLeftPadding, bottomLinkColor, bottomLinkColorHover, bottomRightPadding, bottomTopPadding, css, mobileBottomPadding, mobileLeftPadding, mobileRightPadding, mobileTopPadding, tabletBottomPadding, tabletLeftPadding, tabletRightPadding, tabletTopPadding V
	// Global vars.
	bottomTopPadding = mod("ocean_bottom_footer_top_padding", I(15))
	bottomRightPadding = mod("ocean_bottom_footer_right_padding", I(0))
	bottomBottomPadding = mod("ocean_bottom_footer_bottom_padding", I(15))
	bottomLeftPadding = mod("ocean_bottom_footer_left_padding", I(0))
	tabletTopPadding = mod("ocean_bottom_footer_tablet_top_padding", false)
	tabletRightPadding = mod("ocean_bottom_footer_tablet_right_padding", false)
	tabletBottomPadding = mod("ocean_bottom_footer_tablet_bottom_padding", false)
	tabletLeftPadding = mod("ocean_bottom_footer_tablet_left_padding", false)
	mobileTopPadding = mod("ocean_bottom_footer_mobile_top_padding", false)
	mobileRightPadding = mod("ocean_bottom_footer_mobile_right_padding", false)
	mobileBottomPadding = mod("ocean_bottom_footer_mobile_bottom_padding", false)
	mobileLeftPadding = mod("ocean_bottom_footer_mobile_left_padding", false)
	bottomBackground = mod("ocean_bottom_footer_background", S("#1b1b1b"))
	bottomColor = mod("ocean_bottom_footer_color", S("#ffffff"))
	bottomLinkColor = mod("ocean_bottom_footer_link_color", S("#ffffff"))
	bottomLinkColorHover = mod("ocean_bottom_footer_link_color_hover", S("#13aff0"))
	// Define css var.
	css = S("")
	// Footer bottom padding.
	if ((bottomTopPadding.K != Null && !Loose(I(15), bottomTopPadding) && !Loose(S(""), bottomTopPadding) || bottomRightPadding.K != Null && !Loose(I(0), bottomRightPadding) && !Loose(S(""), bottomRightPadding)) || bottomBottomPadding.K != Null && !Loose(I(15), bottomBottomPadding) && !Loose(S(""), bottomBottomPadding)) || bottomLeftPadding.K != Null && !Loose(I(0), bottomLeftPadding) && !Loose(S(""), bottomLeftPadding) {
		css = cat(css, cat(S("#footer-bottom{padding:"), S(oceanwpSpacingCSS(bottomTopPadding, bottomRightPadding, bottomBottomPadding, bottomLeftPadding)), S("}")))
	}
	// Tablet footer bottom padding.
	if ((tabletTopPadding.K != Null && !Loose(S(""), tabletTopPadding) || tabletRightPadding.K != Null && !Loose(S(""), tabletRightPadding)) || tabletBottomPadding.K != Null && !Loose(S(""), tabletBottomPadding)) || tabletLeftPadding.K != Null && !Loose(S(""), tabletLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 768px){#footer-bottom{padding:"), S(oceanwpSpacingCSS(tabletTopPadding, tabletRightPadding, tabletBottomPadding, tabletLeftPadding)), S("}}")))
	}
	// Mobile footer bottom padding.
	if ((mobileTopPadding.K != Null && !Loose(S(""), mobileTopPadding) || mobileRightPadding.K != Null && !Loose(S(""), mobileRightPadding)) || mobileBottomPadding.K != Null && !Loose(S(""), mobileBottomPadding)) || mobileLeftPadding.K != Null && !Loose(S(""), mobileLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 480px){#footer-bottom{padding:"), S(oceanwpSpacingCSS(mobileTopPadding, mobileRightPadding, mobileBottomPadding, mobileLeftPadding)), S("}}")))
	}
	// Footer bottom background.
	if !Empty(bottomBackground) && !Loose(S("#1b1b1b"), bottomBackground) {
		css = cat(css, cat(S("#footer-bottom{background-color:"), bottomBackground, S(";}")))
	}
	// Footer bottom color.
	if !Empty(bottomColor) && !Loose(S("#ffffff"), bottomColor) {
		css = cat(css, cat(S("#footer-bottom,#footer-bottom p{color:"), bottomColor, S(";}")))
	}
	// Footer bottom links color.
	if !Empty(bottomLinkColor) && !Loose(S("#ffffff"), bottomLinkColor) {
		css = cat(css, cat(S("#footer-bottom a,#footer-bottom #footer-bottom-menu a{color:"), bottomLinkColor, S(";}")))
	}
	// Footer bottom links hover color.
	if !Empty(bottomLinkColorHover) && !Loose(S("#13aff0"), bottomLinkColorHover) {
		css = cat(css, cat(S("#footer-bottom a:hover,#footer-bottom #footer-bottom-menu a:hover{color:"), bottomLinkColorHover, S(";}")))
	}
	// Return CSS.
	if !Empty(css) {
		output = cat(output, cat(S("/* Footer Copyright */"), css))
	}
	// Return output css.
	return output
}
