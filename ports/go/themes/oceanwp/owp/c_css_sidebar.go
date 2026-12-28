// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import "strings"

// inc/customizer/css-output/sidebar.php, translated by reference/transpile.py and checked by hand.

func cSidebarGenerateCSS(output V) V {
	var css, mobileSidebarBottomPadding, mobileSidebarLeftPadding, mobileSidebarRightPadding, mobileSidebarTopPadding, mobileWidgetsBottomPadding, mobileWidgetsLeftPadding, mobileWidgetsRightPadding, mobileWidgetsTopPadding, sidebarBg, sidebarBottomPadding, sidebarLeftPadding, sidebarRightPadding, sidebarTopPadding, sidebarWidgetTitleTypography, tabletSidebarBottomPadding, tabletSidebarLeftPadding, tabletSidebarRightPadding, tabletSidebarTopPadding, tabletWidgetsBottomPadding, tabletWidgetsLeftPadding, tabletWidgetsRightPadding, tabletWidgetsTopPadding, widgetsBg, widgetsBottomPadding, widgetsLeftPadding, widgetsMarginBottom, widgetsRightPadding, widgetsTitlesBorderColor, widgetsTitlesMarginBottom, widgetsTopPadding, widgetsTypography V
	sidebarBg = mod("ocean_sidebar_bg", false)
	sidebarTopPadding = mod("ocean_sidebar_top_padding", I(0))
	sidebarRightPadding = mod("ocean_sidebar_right_padding", I(0))
	sidebarBottomPadding = mod("ocean_sidebar_bottom_padding", I(0))
	sidebarLeftPadding = mod("ocean_sidebar_left_padding", I(30))
	tabletSidebarTopPadding = mod("ocean_sidebar_tablet_top_padding", false)
	tabletSidebarRightPadding = mod("ocean_sidebar_tablet_right_padding", false)
	tabletSidebarBottomPadding = mod("ocean_sidebar_tablet_bottom_padding", false)
	tabletSidebarLeftPadding = mod("ocean_sidebar_tablet_left_padding", false)
	mobileSidebarTopPadding = mod("ocean_sidebar_mobile_top_padding", false)
	mobileSidebarRightPadding = mod("ocean_sidebar_mobile_right_padding", false)
	mobileSidebarBottomPadding = mod("ocean_sidebar_mobile_bottom_padding", false)
	mobileSidebarLeftPadding = mod("ocean_sidebar_mobile_left_padding", false)
	widgetsBg = mod("ocean_widgets_bg", false)
	widgetsTopPadding = mod("ocean_widgets_top_padding", I(0))
	widgetsRightPadding = mod("ocean_widgets_right_padding", I(0))
	widgetsBottomPadding = mod("ocean_widgets_bottom_padding", I(0))
	widgetsLeftPadding = mod("ocean_widgets_left_padding", I(0))
	tabletWidgetsTopPadding = mod("ocean_widgets_tablet_top_padding", false)
	tabletWidgetsRightPadding = mod("ocean_widgets_tablet_right_padding", false)
	tabletWidgetsBottomPadding = mod("ocean_widgets_tablet_bottom_padding", false)
	tabletWidgetsLeftPadding = mod("ocean_widgets_tablet_left_padding", false)
	mobileWidgetsTopPadding = mod("ocean_widgets_mobile_top_padding", false)
	mobileWidgetsRightPadding = mod("ocean_widgets_mobile_right_padding", false)
	mobileWidgetsBottomPadding = mod("ocean_widgets_mobile_bottom_padding", false)
	mobileWidgetsLeftPadding = mod("ocean_widgets_mobile_left_padding", false)
	widgetsMarginBottom = mod("ocean_widgets_margin_bottom", false)
	widgetsTitlesBorderColor = mod("ocean_widgets_titles_border_color", S("#13aff0"))
	widgetsTitlesMarginBottom = mod("ocean_widgets_titles_margin_bottom", I(20))
	sidebarWidgetTitleTypography = mod("sidebar_widget_title_typography", false)
	sidebarWidgetTitleTypography = cIf(sidebarWidgetTitleTypography.Isset("color"), sidebarWidgetTitleTypography.Get("color"), S("#333333"))
	widgetsTypography = mod("widgets_typography", false)
	widgetsTypography = cIf(widgetsTypography.Isset("color"), widgetsTypography.Get("color"), S(""))
	// Define css var
	css = S("")
	// Sidebar background
	if !Empty(sidebarBg) {
		css = cat(css, cat(S(".widget-area{background-color:"), sidebarBg, S(";}")))
	}
	// Sidebar padding
	if ((sidebarTopPadding.K != Null && !Loose(I(0), sidebarTopPadding) && !Loose(S(""), sidebarTopPadding) || sidebarRightPadding.K != Null && !Loose(I(0), sidebarRightPadding) && !Loose(S(""), sidebarRightPadding)) || sidebarBottomPadding.K != Null && !Loose(I(0), sidebarBottomPadding) && !Loose(S(""), sidebarBottomPadding)) || sidebarLeftPadding.K != Null && !Loose(I(30), sidebarLeftPadding) && !Loose(S(""), sidebarLeftPadding) {
		css = cat(css, cat(S(".widget-area{padding:"), S(oceanwpSpacingCSS(sidebarTopPadding, sidebarRightPadding, sidebarBottomPadding, sidebarLeftPadding)), S("!important}")))
	}
	// Tablet sidebar padding
	if ((tabletSidebarTopPadding.K != Null && !Loose(S(""), tabletSidebarTopPadding) || tabletSidebarRightPadding.K != Null && !Loose(S(""), tabletSidebarRightPadding)) || tabletSidebarBottomPadding.K != Null && !Loose(S(""), tabletSidebarBottomPadding)) || tabletSidebarLeftPadding.K != Null && !Loose(S(""), tabletSidebarLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 768px){.widget-area{padding:"), S(oceanwpSpacingCSS(tabletSidebarTopPadding, tabletSidebarRightPadding, tabletSidebarBottomPadding, tabletSidebarLeftPadding)), S("!important}}")))
	}
	// Mobile sidebar padding
	if ((mobileSidebarTopPadding.K != Null && !Loose(S(""), mobileSidebarTopPadding) || mobileSidebarRightPadding.K != Null && !Loose(S(""), mobileSidebarRightPadding)) || mobileSidebarBottomPadding.K != Null && !Loose(S(""), mobileSidebarBottomPadding)) || mobileSidebarLeftPadding.K != Null && !Loose(S(""), mobileSidebarLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 480px){.widget-area{padding:"), S(oceanwpSpacingCSS(mobileSidebarTopPadding, mobileSidebarRightPadding, mobileSidebarBottomPadding, mobileSidebarLeftPadding)), S("!important}}")))
	}
	// Widgets background
	if !Empty(widgetsBg) {
		css = cat(css, cat(S(".widget-area .sidebar-box{background-color:"), widgetsBg, S(";}")))
	}
	// Widgets padding: PHP reads $widgets_padding, which it never sets, so it prints nothing.
	// Widget padding
	if ((widgetsTopPadding.K != Null && !Loose(I(0), widgetsTopPadding) && !Loose(S(""), widgetsTopPadding) || widgetsRightPadding.K != Null && !Loose(I(0), widgetsRightPadding) && !Loose(S(""), widgetsRightPadding)) || widgetsBottomPadding.K != Null && !Loose(I(0), widgetsBottomPadding) && !Loose(S(""), widgetsBottomPadding)) || widgetsLeftPadding.K != Null && !Loose(I(0), widgetsLeftPadding) && !Loose(S(""), widgetsLeftPadding) {
		css = cat(css, cat(S(".widget-area .sidebar-box{padding:"), S(oceanwpSpacingCSS(widgetsTopPadding, widgetsRightPadding, widgetsBottomPadding, widgetsLeftPadding)), S("}")))
	}
	// Tablet widget padding
	if ((tabletWidgetsTopPadding.K != Null && !Loose(S(""), tabletWidgetsTopPadding) || tabletWidgetsRightPadding.K != Null && !Loose(S(""), tabletWidgetsRightPadding)) || tabletWidgetsBottomPadding.K != Null && !Loose(S(""), tabletWidgetsBottomPadding)) || tabletWidgetsLeftPadding.K != Null && !Loose(S(""), tabletWidgetsLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 768px){.widget-area .sidebar-box{padding:"), S(oceanwpSpacingCSS(tabletWidgetsTopPadding, tabletWidgetsRightPadding, tabletWidgetsBottomPadding, tabletWidgetsLeftPadding)), S("}}")))
	}
	// Mobile widget padding
	if ((mobileWidgetsTopPadding.K != Null && !Loose(S(""), mobileWidgetsTopPadding) || mobileWidgetsRightPadding.K != Null && !Loose(S(""), mobileWidgetsRightPadding)) || mobileWidgetsBottomPadding.K != Null && !Loose(S(""), mobileWidgetsBottomPadding)) || mobileWidgetsLeftPadding.K != Null && !Loose(S(""), mobileWidgetsLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 480px){.widget-area .sidebar-box{padding:"), S(oceanwpSpacingCSS(mobileWidgetsTopPadding, mobileWidgetsRightPadding, mobileWidgetsBottomPadding, mobileWidgetsLeftPadding)), S("}}")))
	}
	// Widgets margin bottom
	if !Same(widgetsMarginBottom, S("")) && !Same(widgetsMarginBottom, none) {
		css = cat(css, cat(S(".widget-area .sidebar-box, .separate-layout .sidebar-box{margin-bottom:"), widgetsMarginBottom, S("px;}")))
	}
	if !Empty(sidebarWidgetTitleTypography) && !Loose(S("#333333"), sidebarWidgetTitleTypography) {
		css = cat(css, cat(S(".sidebar-box .widget-title{color:"), sidebarWidgetTitleTypography, S(";}")))
	}
	// Widgets titles border color
	if !Empty(widgetsTitlesBorderColor) && !Loose(S("#13aff0"), widgetsTitlesBorderColor) {
		css = cat(css, cat(S(".widget-title{border-color:"), widgetsTitlesBorderColor, S(";}")))
	}
	if !Empty(widgetsTypography) {
		css = cat(css, cat(S(".sidebar-box, .footer-box{color:"), widgetsTypography, S(";}")))
	}
	// Widgets titles margin bottom
	if !Empty(widgetsTitlesMarginBottom) && !Loose(I(20), widgetsTitlesMarginBottom) {
		css = cat(css, cat(S(".widget-title{margin-bottom:"), widgetsTitlesMarginBottom, S("px;}")))
	}
	css = cat(css, cSidebarWidgetLinkColorCSS())
	// Return CSS
	if !Empty(css) {
		output = cat(output, cat(S("/* Sidebar */"), css))
	}
	// Return output css
	return output
}

// cSidebarWidgetLinkColorCSS is the sidebar link colours with Accessibility
// Mode off: only a colour that differs from its default.
func cSidebarWidgetLinkColorCSS() V {
	if oceanwpIsAccessibilityFeatureEnabled("ocean_accessibility_mode", none) {
		return S("")
	}
	css := ""
	for _, c := range []struct{ state, setting string }{{"", "ocean_widget_link_color"}, {":hover", "ocean_widget_link_color_hover"}} {
		def := oceanwpGetThemeModDefault(c.setting, S(""))
		color := cSidebarSanitizeColor(mod(c.setting, def))
		if color != "" && strings.ToLower(color) != strings.ToLower(def.String()) {
			css += ".sidebar-container.widget-area a:where(:not(.owp-sidebar-block-link-colors .has-link-color a))" + c.state + "{color:" + color + ";}"
		}
	}
	return S(css)
}

// cSidebarSanitizeColor keeps a CSS colour (hex, rgb(a), hsl(a),
// transparent, currentColor), else "".
func cSidebarSanitizeColor(v V) string {
	if v.K != Str {
		return ""
	}
	if s := cTrim(v.S); cIsCSSColor(s) {
		return s
	}
	return ""
}

// cIsCSSColor is the colour pattern OceanWP's sidebar and CSS variables share:
// #RGB, #RGBA, #RRGGBB, #RRGGBBAA, rgb()/rgba()/hsl()/hsla() of digits, dots,
// commas, percents and spaces, transparent or currentColor.
func cIsCSSColor(s string) bool {
	if s == "transparent" || s == "currentColor" {
		return true
	}
	if strings.HasPrefix(s, "#") {
		h := s[1:]
		if len(h) != 3 && len(h) != 4 && len(h) != 6 && len(h) != 8 {
			return false
		}
		for i := 0; i < len(h); i++ {
			if !isHex(h[i]) {
				return false
			}
		}
		return true
	}
	for _, fn := range []string{"rgba(", "rgb(", "hsla(", "hsl("} {
		if strings.HasPrefix(s, fn) && strings.HasSuffix(s, ")") && len(s) > len(fn)+1 {
			inner := s[len(fn) : len(s)-1]
			for i := 0; i < len(inner); i++ {
				c := inner[i]
				if !(c >= '0' && c <= '9' || c == '.' || c == ',' || c == '%' || cIsSpace(c)) {
					return false
				}
			}
			return true
		}
	}
	return false
}
