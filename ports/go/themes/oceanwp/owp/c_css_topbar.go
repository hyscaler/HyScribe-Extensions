// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/customizer/css-output/topbar.php, translated by reference/transpile.py and checked by hand.

func cTopbarGenerateCSS(output V) V {
	var background, borderColor, bottomPadding, css, leftPadding, linkColor, linkColorHover, mobileBottomPadding, mobileLeftPadding, mobileRightPadding, mobileTopPadding, rightPadding, socialFontSize, socialFontSizeMobile, socialFontSizeTablet, socialFontSizeUnit, socialHoverLinksColor, socialLeftPadding, socialLinksColor, socialMobileLeftPadding, socialMobileRightPadding, socialRightPadding, socialTabletLeftPadding, socialTabletRightPadding, tabletBottomPadding, tabletLeftPadding, tabletRightPadding, tabletTopPadding, textColor, topPadding V
	topPadding = mod("ocean_top_bar_top_padding", I(8))
	rightPadding = mod("ocean_top_bar_right_padding", I(0))
	bottomPadding = mod("ocean_top_bar_bottom_padding", I(8))
	leftPadding = mod("ocean_top_bar_left_padding", I(0))
	tabletTopPadding = mod("ocean_top_bar_tablet_top_padding", false)
	tabletRightPadding = mod("ocean_top_bar_tablet_right_padding", false)
	tabletBottomPadding = mod("ocean_top_bar_tablet_bottom_padding", false)
	tabletLeftPadding = mod("ocean_top_bar_tablet_left_padding", false)
	mobileTopPadding = mod("ocean_top_bar_mobile_top_padding", false)
	mobileRightPadding = mod("ocean_top_bar_mobile_right_padding", false)
	mobileBottomPadding = mod("ocean_top_bar_mobile_bottom_padding", false)
	mobileLeftPadding = mod("ocean_top_bar_mobile_left_padding", false)
	socialFontSize = mod("ocean_top_bar_social_font_size", false)
	socialFontSizeTablet = mod("ocean_top_bar_social_tablet_font_size", false)
	socialFontSizeMobile = mod("ocean_top_bar_social_mobile_font_size", false)
	socialFontSizeUnit = mod("ocean_top_bar_social_font_size_unit", S("px"))
	socialRightPadding = mod("ocean_top_bar_social_right_padding", I(6))
	socialLeftPadding = mod("ocean_top_bar_social_left_padding", I(6))
	socialTabletRightPadding = mod("ocean_top_bar_social_tablet_right_padding", false)
	socialTabletLeftPadding = mod("ocean_top_bar_social_tablet_left_padding", false)
	socialMobileRightPadding = mod("ocean_top_bar_social_mobile_right_padding", false)
	socialMobileLeftPadding = mod("ocean_top_bar_social_mobile_left_padding", false)
	socialLinksColor = mod("ocean_top_bar_social_links_color", S("#bbbbbb"))
	socialHoverLinksColor = mod("ocean_top_bar_social_hover_links_color", false)
	background = mod("ocean_top_bar_bg", S("#ffffff"))
	borderColor = mod("ocean_top_bar_border_color", S("#f1f1f1"))
	textColor = mod("ocean_top_bar_text_color", S("#929292"))
	linkColor = mod("ocean_top_bar_link_color", S("#555555"))
	linkColorHover = mod("ocean_top_bar_link_color_hover", S("#13aff0"))
	css = S("")
	// Top bar padding
	if ((topPadding.K != Null && !Loose(I(8), topPadding) && !Loose(S(""), topPadding) || rightPadding.K != Null && !Loose(I(0), rightPadding) && !Loose(S(""), rightPadding)) || bottomPadding.K != Null && !Loose(I(8), bottomPadding) && !Loose(S(""), bottomPadding)) || leftPadding.K != Null && !Loose(I(0), leftPadding) && !Loose(S(""), leftPadding) {
		css = cat(css, cat(S("#top-bar{padding:"), S(oceanwpSpacingCSS(topPadding, rightPadding, bottomPadding, leftPadding)), S("}")))
	}
	// Tablet top bar padding
	if ((tabletTopPadding.K != Null && !Loose(S(""), tabletTopPadding) || tabletRightPadding.K != Null && !Loose(S(""), tabletRightPadding)) || tabletBottomPadding.K != Null && !Loose(S(""), tabletBottomPadding)) || tabletLeftPadding.K != Null && !Loose(S(""), tabletLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 768px){#top-bar{padding:"), S(oceanwpSpacingCSS(tabletTopPadding, tabletRightPadding, tabletBottomPadding, tabletLeftPadding)), S("}}")))
	}
	// Mobile top bar padding
	if ((mobileTopPadding.K != Null && !Loose(S(""), mobileTopPadding) || mobileRightPadding.K != Null && !Loose(S(""), mobileRightPadding)) || mobileBottomPadding.K != Null && !Loose(S(""), mobileBottomPadding)) || mobileLeftPadding.K != Null && !Loose(S(""), mobileLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 480px){#top-bar{padding:"), S(oceanwpSpacingCSS(mobileTopPadding, mobileRightPadding, mobileBottomPadding, mobileLeftPadding)), S("}}")))
	}
	// Add top bar social font size
	if !Empty(socialFontSize) && !Loose(I(14), socialFontSize) {
		css = cat(css, cat(S("#top-bar-social li a{font-size:"), socialFontSize, socialFontSizeUnit, S(";}")))
	}
	// Add top bar social font size
	if !Empty(socialFontSizeTablet) && !Loose(S(""), socialFontSizeTablet) {
		css = cat(css, cat(S("@media (max-width: 768px){#top-bar-social li a{font-size:"), socialFontSizeTablet, socialFontSizeUnit, S(";}}")))
	}
	// Add top bar social font size
	if !Empty(socialFontSizeMobile) && !Loose(S(""), socialFontSizeMobile) {
		css = cat(css, cat(S("@media (max-width: 480px){#top-bar-social li a{font-size:"), socialFontSizeMobile, socialFontSizeUnit, S(";}}")))
	}
	// Top bar padding
	if socialRightPadding.K != Null && !Loose(I(6), socialRightPadding) && !Loose(S(""), socialRightPadding) || socialLeftPadding.K != Null && !Loose(I(6), socialLeftPadding) && !Loose(S(""), socialLeftPadding) {
		css = cat(css, cat(S("#top-bar-social li a{padding:"), S(oceanwpSpacingCSS(S(""), socialRightPadding, S(""), socialLeftPadding)), S("}")))
	}
	// Tablet top bar padding
	if socialTabletRightPadding.K != Null && !Loose(S(""), socialTabletRightPadding) || socialTabletLeftPadding.K != Null && !Loose(S(""), socialTabletLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 768px){#top-bar-social li a{padding:"), S(oceanwpSpacingCSS(S(""), socialTabletRightPadding, S(""), socialTabletLeftPadding)), S("}}")))
	}
	// Mobile top bar padding
	if socialMobileRightPadding.K != Null && !Loose(S(""), socialMobileRightPadding) || socialMobileLeftPadding.K != Null && !Loose(S(""), socialMobileLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 480px){#top-bar-social li a{padding:"), S(oceanwpSpacingCSS(S(""), socialMobileRightPadding, S(""), socialMobileLeftPadding)), S("}}")))
	}
	// Top bar social link color
	if !Empty(socialLinksColor) && !Loose(S("#bbbbbb"), socialLinksColor) {
		css = cat(css, cat(S("#top-bar-social li a{color:"), socialLinksColor, S(";}")))
		css = cat(css, cat(S("#top-bar-social li a .owp-icon use{stroke:"), socialLinksColor, S(";}")))
	}
	// Top bar social link color hover
	if !Empty(socialHoverLinksColor) {
		css = cat(css, cat(S("#top-bar-social li a:hover{color:"), socialHoverLinksColor, S("!important;}")))
		css = cat(css, cat(S("#top-bar-social li a:hover .owp-icon use{stroke:"), socialHoverLinksColor, S("!important;}")))
	}
	// Top bar background color
	if !Empty(background) && !Loose(S("#ffffff"), background) {
		css = cat(css, cat(S("#top-bar-wrap,.oceanwp-top-bar-sticky{background-color:"), background, S(";}")))
	}
	// Top bar border color
	if !Empty(borderColor) && !Loose(S("#f1f1f1"), borderColor) {
		css = cat(css, cat(S("#top-bar-wrap{border-color:"), borderColor, S(";}")))
	}
	// Top bar text color
	if !Empty(textColor) && !Loose(S("#929292"), textColor) {
		css = cat(css, cat(S("#top-bar-wrap,#top-bar-content strong{color:"), textColor, S(";}")))
	}
	// Top bar link color
	if !Empty(linkColor) && !Loose(S("#555555"), linkColor) {
		css = cat(css, cat(S("#top-bar-content a,#top-bar-social-alt a{color:"), linkColor, S(";}")))
	}
	// Top bar link color hover
	if !Empty(linkColorHover) && !Loose(S("#13aff0"), linkColorHover) {
		css = cat(css, cat(S("#top-bar-content a:hover,#top-bar-social-alt a:hover{color:"), linkColorHover, S(";}")))
	}
	// Return CSS.
	if !Empty(css) {
		output = cat(output, cat(S("/* Topbar */"), css))
	}
	// Return output css.
	return output
}
