// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/customizer/css-output/footer-widget.php, translated by reference/transpile.py and checked by hand.

func cFooterWidgetGenerateCSS(output V) V {
	var css, footerBackground, footerBorders, footerBottomPadding, footerColor, footerLeftPadding, footerLinkColor, footerLinkColorHover, footerRightPadding, footerTopPadding, footerWidgetTitleTypography, mobileFooterBottomPadding, mobileFooterLeftPadding, mobileFooterRightPadding, mobileFooterTopPadding, tabletFooterBottomPadding, tabletFooterLeftPadding, tabletFooterRightPadding, tabletFooterTopPadding V
	// Global vars.
	footerTopPadding = mod("ocean_footer_top_padding", I(30))
	footerRightPadding = mod("ocean_footer_right_padding", I(0))
	footerBottomPadding = mod("ocean_footer_bottom_padding", I(30))
	footerLeftPadding = mod("ocean_footer_left_padding", I(0))
	tabletFooterTopPadding = mod("ocean_footer_tablet_top_padding", false)
	tabletFooterRightPadding = mod("ocean_footer_tablet_right_padding", false)
	tabletFooterBottomPadding = mod("ocean_footer_tablet_bottom_padding", false)
	tabletFooterLeftPadding = mod("ocean_footer_tablet_left_padding", false)
	mobileFooterTopPadding = mod("ocean_footer_mobile_top_padding", false)
	mobileFooterRightPadding = mod("ocean_footer_mobile_right_padding", false)
	mobileFooterBottomPadding = mod("ocean_footer_mobile_bottom_padding", false)
	mobileFooterLeftPadding = mod("ocean_footer_mobile_left_padding", false)
	footerBackground = mod("ocean_footer_background", S("#222222"))
	footerColor = mod("ocean_footer_color", S("#929292"))
	footerBorders = mod("ocean_footer_borders", S("#555555"))
	footerLinkColor = mod("ocean_footer_link_color", S("#ffffff"))
	footerLinkColorHover = mod("ocean_footer_link_color_hover", S("#13aff0"))
	footerWidgetTitleTypography = mod("footer_widget_title_typography", false)
	footerWidgetTitleTypography = cIf(footerWidgetTitleTypography.Isset("color"), footerWidgetTitleTypography.Get("color"), S("#ffffff"))
	// Define css var.
	css = S("")
	// Footer padding.
	if ((footerTopPadding.K != Null && !Loose(I(30), footerTopPadding) && !Loose(S(""), footerTopPadding) || footerRightPadding.K != Null && !Loose(I(0), footerRightPadding) && !Loose(S(""), footerRightPadding)) || footerBottomPadding.K != Null && !Loose(I(30), footerBottomPadding) && !Loose(S(""), footerBottomPadding)) || footerLeftPadding.K != Null && !Loose(I(0), footerLeftPadding) && !Loose(S(""), footerLeftPadding) {
		css = cat(css, cat(S("#footer-widgets{padding:"), S(oceanwpSpacingCSS(footerTopPadding, footerRightPadding, footerBottomPadding, footerLeftPadding)), S("}")))
	}
	// Tablet footer padding.
	if ((tabletFooterTopPadding.K != Null && !Loose(S(""), tabletFooterTopPadding) || tabletFooterRightPadding.K != Null && !Loose(S(""), tabletFooterRightPadding)) || tabletFooterBottomPadding.K != Null && !Loose(S(""), tabletFooterBottomPadding)) || tabletFooterLeftPadding.K != Null && !Loose(S(""), tabletFooterLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 768px){#footer-widgets{padding:"), S(oceanwpSpacingCSS(tabletFooterTopPadding, tabletFooterRightPadding, tabletFooterBottomPadding, tabletFooterLeftPadding)), S("}}")))
	}
	// Mobile footer padding.
	if ((mobileFooterTopPadding.K != Null && !Loose(S(""), mobileFooterTopPadding) || mobileFooterRightPadding.K != Null && !Loose(S(""), mobileFooterRightPadding)) || mobileFooterBottomPadding.K != Null && !Loose(S(""), mobileFooterBottomPadding)) || mobileFooterLeftPadding.K != Null && !Loose(S(""), mobileFooterLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 480px){#footer-widgets{padding:"), S(oceanwpSpacingCSS(mobileFooterTopPadding, mobileFooterRightPadding, mobileFooterBottomPadding, mobileFooterLeftPadding)), S("}}")))
	}
	// Footer background.
	if !Empty(footerBackground) && !Loose(S("#222222"), footerBackground) {
		css = cat(css, cat(S("#footer-widgets{background-color:"), footerBackground, S(";}")))
	}
	if !Empty(footerWidgetTitleTypography) && !Loose(S("#ffffff"), footerWidgetTitleTypography) {
		css = cat(css, cat(S("#footer-widgets .footer-box .widget-title{color:"), footerWidgetTitleTypography, S(";}")))
	}
	// Footer color.
	if !Empty(footerColor) && !Loose(S("#929292"), footerColor) {
		css = cat(css, cat(S("#footer-widgets,#footer-widgets p,#footer-widgets li a:before,#footer-widgets .contact-info-widget span.oceanwp-contact-title,#footer-widgets .recent-posts-date,#footer-widgets .recent-posts-comments,#footer-widgets .widget-recent-posts-icons li .fa{color:"), footerColor, S(";}")))
	}
	// Footer borders color.
	if !Empty(footerBorders) && !Loose(S("#555555"), footerBorders) {
		css = cat(css, cat(S("#footer-widgets li,#footer-widgets #wp-calendar caption,#footer-widgets #wp-calendar th,#footer-widgets #wp-calendar tbody,#footer-widgets .contact-info-widget i,#footer-widgets .oceanwp-newsletter-form-wrap input[type=\"email\"],#footer-widgets .posts-thumbnails-widget li,#footer-widgets .social-widget li a{border-color:"), footerBorders, S(";}")))
		css = cat(css, cat(S("#footer-widgets .contact-info-widget .owp-icon{border-color:"), footerBorders, S(";}")))
	}
	// Footer link color.
	if !Empty(footerLinkColor) && !Loose(S("#ffffff"), footerLinkColor) {
		css = cat(css, cat(S("#footer-widgets .footer-box a,#footer-widgets a{color:"), footerLinkColor, S(";}")))
	}
	// Footer link hover color.
	if !Empty(footerLinkColorHover) && !Loose(S("#13aff0"), footerLinkColorHover) {
		css = cat(css, cat(S("#footer-widgets .footer-box a:hover,#footer-widgets a:hover{color:"), footerLinkColorHover, S(";}")))
	}
	// Return CSS.
	if !Empty(css) {
		output = cat(output, cat(S("/* Footer Widgets */"), css))
	}
	// Return output css.
	return output
}
