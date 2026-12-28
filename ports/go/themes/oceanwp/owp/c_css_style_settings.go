// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/customizer/css-output/style-settings.php, translated by reference/transpile.py and checked by hand.

func cStyleSettingsGenerateCSS(output V) V {
	var backgroundImage, backgroundImageAttachment, backgroundImagePosition, backgroundImageRepeat, backgroundImageSize, boxedWidth, bsPageContentWidth, bsPageContentWidthUnit, bsPageSidebarsWidth, bsPageSidebarsWidthUnit, bsSearchContentWidth, bsSearchContentWidthUnit, bsSearchSidebarsWidth, bsSearchSidebarsWidthUnit, contentBottomPadding, contentPaddingCss, contentTopPadding, css, inputBorderType, inputBottomBorderWidth, inputBottomPadding, inputBottomRadius, inputLeftBorderWidth, inputLeftPadding, inputLeftRadius, inputRightBorderWidth, inputRightPadding, inputRightRadius, inputTopBorderWidth, inputTopPadding, inputTopRadius, leftContainerWidth, mainContainerWidth, mainContainerWidthUnit, mobileContentBottomPadding, mobileContentPaddingCss, mobileContentTopPadding, mobileInputBottomBw, mobileInputBottomPadding, mobileInputBottomRadius, mobileInputLeftBw, mobileInputLeftPadding, mobileInputLeftRadius, mobileInputRightBw, mobileInputRightPadding, mobileInputRightRadius, mobileInputTopBw, mobileInputTopPadding, mobileInputTopRadius, mobilePaginationBottomRadius, mobilePaginationLeftRadius, mobilePaginationRightRadius, mobilePaginationTopRadius, mobilePhBottomPadding, mobilePhTopPadding, mobileScrollTopBottomRadius, mobileScrollTopLeftRadius, mobileScrollTopRightRadius, mobileScrollTopTopRadius, mobileTbBottomPadding, mobileTbBottomRadius, mobileTbLeftPadding, mobileTbLeftRadius, mobileTbRightPadding, mobileTbRightRadius, mobileTbTopPadding, mobileTbTopRadius, oceanScrollTopPosition, pageHeaderBottomPadding, pageHeaderTopPadding, pageLayout, paginationActiveBg, paginationActiveColor, paginationBg, paginationBorderColor, paginationBorderHoverColor, paginationBorderWidth, paginationBorderWidthMobile, paginationBorderWidthTablet, paginationBorderWidthUnit, paginationBottomRadius, paginationColor, paginationFontSize, paginationFontSizeMobile, paginationFontSizeTablet, paginationFontSizeUnit, paginationHoverBg, paginationHoverColor, paginationLeftRadius, paginationRightRadius, paginationTopRadius, scrollTopBg, scrollTopBgHover, scrollTopBottomPosition, scrollTopBottomRadius, scrollTopColor, scrollTopColorHover, scrollTopIconSize, scrollTopIconSizeUnit, scrollTopLeftRadius, scrollTopRightRadius, scrollTopSidePosition, scrollTopSidePositionUnit, scrollTopSize, scrollTopSizeMobile, scrollTopSizeTablet, scrollTopSizeUnit, scrollTopTopRadius, searchLayout, separateContentPadding, separateContentPaddingUnit, separateWidgetsPadding, separateWidgetsPaddingUnit, sidebarWidth, tabletContentBottomPadding, tabletContentPaddingCss, tabletContentTopPadding, tabletInputBottomBw, tabletInputBottomPadding, tabletInputBottomRadius, tabletInputLeftBw, tabletInputLeftPadding, tabletInputLeftRadius, tabletInputRightBw, tabletInputRightPadding, tabletInputRightRadius, tabletInputTopBw, tabletInputTopPadding, tabletInputTopRadius, tabletPaginationBottomRadius, tabletPaginationLeftRadius, tabletPaginationRightRadius, tabletPaginationTopRadius, tabletPhBottomPadding, tabletPhTopPadding, tabletScrollTopBottomRadius, tabletScrollTopLeftRadius, tabletScrollTopRightRadius, tabletScrollTopTopRadius, tabletTbBottomPadding, tabletTbBottomRadius, tabletTbLeftPadding, tabletTbLeftRadius, tabletTbRightPadding, tabletTbRightRadius, tabletTbTopPadding, tabletTbTopRadius, themeButtonBorderType, themeButtonBorderWidth, themeButtonBorderWidthMobile, themeButtonBorderWidthTablet, themeButtonBorderWidthUnit, themeButtonBottomPadding, themeButtonBottomRadius, themeButtonLeftPadding, themeButtonLeftRadius, themeButtonRightPadding, themeButtonRightRadius, themeButtonTopPadding, themeButtonTopRadius, titleBreadcrumbPosition V
	_ = bsSearchSidebarsWidthUnit
	mainContainerWidth = mod("ocean_main_container_width", I(1200))
	mainContainerWidthUnit = mod("ocean_main_container_width_unit", S("px"))
	leftContainerWidth = mod("ocean_left_container_width", I(72))
	sidebarWidth = mod("ocean_sidebar_width", I(28))
	separateContentPadding = mod("ocean_separate_content_padding", I(30))
	separateContentPaddingUnit = mod("ocean_separate_content_padding_unit", S("px"))
	separateWidgetsPadding = mod("ocean_separate_widgets_padding", I(30))
	separateWidgetsPaddingUnit = mod("ocean_separate_widgets_padding_unit", S("px"))
	boxedWidth = mod("ocean_boxed_width", I(1280))
	backgroundImage = mod("ocean_background_image", false)
	backgroundImagePosition = mod("ocean_background_image_position", false)
	backgroundImageAttachment = mod("ocean_background_image_attachment", false)
	backgroundImageRepeat = mod("ocean_background_image_repeat", false)
	backgroundImageSize = mod("ocean_background_image_size", false)
	themeButtonTopPadding = mod("ocean_theme_button_top_padding", I(14))
	themeButtonRightPadding = mod("ocean_theme_button_right_padding", I(20))
	themeButtonBottomPadding = mod("ocean_theme_button_bottom_padding", I(14))
	themeButtonLeftPadding = mod("ocean_theme_button_left_padding", I(20))
	tabletTbTopPadding = mod("ocean_theme_button_tablet_top_padding", false)
	tabletTbRightPadding = mod("ocean_theme_button_tablet_right_padding", false)
	tabletTbBottomPadding = mod("ocean_theme_button_tablet_bottom_padding", false)
	tabletTbLeftPadding = mod("ocean_theme_button_tablet_left_padding", false)
	mobileTbTopPadding = mod("ocean_theme_button_mobile_top_padding", false)
	mobileTbRightPadding = mod("ocean_theme_button_mobile_right_padding", false)
	mobileTbBottomPadding = mod("ocean_theme_button_mobile_bottom_padding", false)
	mobileTbLeftPadding = mod("ocean_theme_button_mobile_left_padding", false)
	themeButtonTopRadius = mod("ocean_theme_button_top_radius", I(0))
	themeButtonRightRadius = mod("ocean_theme_button_right_radius", I(0))
	themeButtonBottomRadius = mod("ocean_theme_button_bottom_radius", I(0))
	themeButtonLeftRadius = mod("ocean_theme_button_left_radius", I(0))
	tabletTbTopRadius = mod("ocean_theme_button_tablet_top_radius", false)
	tabletTbRightRadius = mod("ocean_theme_button_tablet_right_radius", false)
	tabletTbBottomRadius = mod("ocean_theme_button_tablet_bottom_radius", false)
	tabletTbLeftRadius = mod("ocean_theme_button_tablet_left_radius", false)
	mobileTbTopRadius = mod("ocean_theme_button_mobile_top_radius", false)
	mobileTbRightRadius = mod("ocean_theme_button_mobile_right_radius", false)
	mobileTbBottomRadius = mod("ocean_theme_button_mobile_bottom_radius", false)
	mobileTbLeftRadius = mod("ocean_theme_button_mobile_left_radius", false)
	themeButtonBorderType = mod("ocean_theme_button_border_type", S("solid"))
	themeButtonBorderWidth = mod("ocean_theme_button_border_width", I(1))
	themeButtonBorderWidthTablet = mod("ocean_theme_button_border_width_tablet", false)
	themeButtonBorderWidthMobile = mod("ocean_theme_button_border_width_mobile", false)
	themeButtonBorderWidthUnit = mod("ocean_theme_button_border_width_unit", S("px"))
	inputTopPadding = mod("ocean_input_top_padding", I(6))
	inputRightPadding = mod("ocean_input_right_padding", I(12))
	inputBottomPadding = mod("ocean_input_bottom_padding", I(6))
	inputLeftPadding = mod("ocean_input_left_padding", I(12))
	tabletInputTopPadding = mod("ocean_input_tablet_top_padding", false)
	tabletInputRightPadding = mod("ocean_input_tablet_right_padding", false)
	tabletInputBottomPadding = mod("ocean_input_tablet_bottom_padding", false)
	tabletInputLeftPadding = mod("ocean_input_tablet_left_padding", false)
	mobileInputTopPadding = mod("ocean_input_mobile_top_padding", false)
	mobileInputRightPadding = mod("ocean_input_mobile_right_padding", false)
	mobileInputBottomPadding = mod("ocean_input_mobile_bottom_padding", false)
	mobileInputLeftPadding = mod("ocean_input_mobile_left_padding", false)
	inputTopRadius = mod("ocean_input_border_top_radius", I(3))
	inputRightRadius = mod("ocean_input_border_right_radius", I(3))
	inputBottomRadius = mod("ocean_input_border_bottom_radius", I(3))
	inputLeftRadius = mod("ocean_input_border_left_radius", I(3))
	tabletInputTopRadius = mod("ocean_input_border_tablet_top_radius", false)
	tabletInputRightRadius = mod("ocean_input_border_tablet_right_radius", false)
	tabletInputBottomRadius = mod("ocean_input_border_tablet_bottom_radius", false)
	tabletInputLeftRadius = mod("ocean_input_border_tablet_left_radius", false)
	mobileInputTopRadius = mod("ocean_input_border_mobile_top_radius", false)
	mobileInputRightRadius = mod("ocean_input_border_mobile_right_radius", false)
	mobileInputBottomRadius = mod("ocean_input_border_mobile_bottom_radius", false)
	mobileInputLeftRadius = mod("ocean_input_border_mobile_left_radius", false)
	inputBorderType = mod("ocean_site_forms_border_type", S("solid"))
	inputTopBorderWidth = mod("ocean_input_top_border_width", I(1))
	inputRightBorderWidth = mod("ocean_input_right_border_width", I(1))
	inputBottomBorderWidth = mod("ocean_input_bottom_border_width", I(1))
	inputLeftBorderWidth = mod("ocean_input_left_border_width", I(1))
	tabletInputTopBw = mod("ocean_input_tablet_top_border_width", false)
	tabletInputRightBw = mod("ocean_input_tablet_right_border_width", false)
	tabletInputBottomBw = mod("ocean_input_tablet_bottom_border_width", false)
	tabletInputLeftBw = mod("ocean_input_tablet_left_border_width", false)
	mobileInputTopBw = mod("ocean_input_mobile_top_border_width", false)
	mobileInputRightBw = mod("ocean_input_mobile_right_border_width", false)
	mobileInputBottomBw = mod("ocean_input_mobile_bottom_border_width", false)
	mobileInputLeftBw = mod("ocean_input_mobile_left_border_width", false)
	contentTopPadding = mod("ocean_page_content_top_padding", false)
	contentBottomPadding = mod("ocean_page_content_bottom_padding", false)
	tabletContentTopPadding = mod("ocean_page_content_tablet_top_padding", false)
	tabletContentBottomPadding = mod("ocean_page_content_tablet_bottom_padding", false)
	mobileContentTopPadding = mod("ocean_page_content_mobile_top_padding", false)
	mobileContentBottomPadding = mod("ocean_page_content_mobile_bottom_padding", false)
	titleBreadcrumbPosition = mod("ocean_page_header_bg_title_breadcrumb_position", S("center"))
	paginationFontSize = mod("ocean_pagination_font_size", I(18))
	paginationFontSizeTablet = mod("ocean_pagination_font_size_tablet", false)
	paginationFontSizeMobile = mod("ocean_pagination_font_size_mobile", false)
	paginationFontSizeUnit = mod("ocean_pagination_font_size_unit", S("px"))
	paginationBorderWidth = mod("ocean_pagination_border_width", I(1))
	paginationBorderWidthTablet = mod("ocean_pagination_border_width_tablet", false)
	paginationBorderWidthMobile = mod("ocean_pagination_border_width_mobile", false)
	paginationBorderWidthUnit = mod("ocean_pagination_border_width_unit", S("px"))
	paginationTopRadius = mod("ocean_pagination_top_radius", I(1))
	paginationRightRadius = mod("ocean_pagination_right_radius", I(1))
	paginationBottomRadius = mod("ocean_pagination_bottom_radius", I(1))
	paginationLeftRadius = mod("ocean_pagination_left_radius", I(1))
	tabletPaginationTopRadius = mod("ocean_pagination_tablet_top_radius", false)
	tabletPaginationRightRadius = mod("ocean_pagination_tablet_right_radius", false)
	tabletPaginationBottomRadius = mod("ocean_pagination_tablet_bottom_radius", false)
	tabletPaginationLeftRadius = mod("ocean_pagination_tablet_left_radius", false)
	mobilePaginationTopRadius = mod("ocean_pagination_mobile_top_radius", false)
	mobilePaginationRightRadius = mod("ocean_pagination_mobile_right_radius", false)
	mobilePaginationBottomRadius = mod("ocean_pagination_mobile_bottom_radius", false)
	mobilePaginationLeftRadius = mod("ocean_pagination_mobile_left_radius", false)
	paginationBg = mod("ocean_pagination_bg", false)
	paginationHoverBg = mod("ocean_pagination_hover_bg", S("#f8f8f8"))
	paginationColor = mod("ocean_pagination_color", S("#555555"))
	paginationHoverColor = mod("ocean_pagination_hover_color", S("#333333"))
	paginationBorderColor = mod("ocean_pagination_border_color", S("#e9e9e9"))
	paginationBorderHoverColor = mod("ocean_pagination_border_hover_color", S("#e9e9e9"))
	paginationActiveBg = mod("ocean_pagination_bg_active", S(""))
	paginationActiveColor = mod("ocean_pagination_color_active", S(""))
	scrollTopBottomPosition = mod("ocean_scroll_top_bottom_position", I(20))
	scrollTopSize = mod("ocean_scroll_top_size", I(40))
	scrollTopSizeTablet = mod("ocean_scroll_top_size_tablet", false)
	scrollTopSizeMobile = mod("ocean_scroll_top_size_mobile", false)
	scrollTopSizeUnit = mod("ocean_scroll_top_size_unit", S("px"))
	scrollTopIconSize = mod("ocean_scroll_top_icon_size", I(18))
	scrollTopIconSizeUnit = mod("ocean_scroll_top_icon_size_unit", S("px"))
	oceanScrollTopPosition = mod("ocean_scroll_top_position", S("right"))
	scrollTopSidePosition = mod("ocean_scroll_top_side_position", I(20))
	scrollTopSidePositionUnit = mod("ocean_scroll_top_side_position_unit", S("px"))
	scrollTopTopRadius = mod("ocean_scroll_top_border_top_radius", I(2))
	scrollTopRightRadius = mod("ocean_scroll_top_border_right_radius", I(2))
	scrollTopBottomRadius = mod("ocean_scroll_top_border_bottom_radius", I(2))
	scrollTopLeftRadius = mod("ocean_scroll_top_border_left_radius", I(2))
	tabletScrollTopTopRadius = mod("ocean_scroll_top_border_tablet_top_radius", false)
	tabletScrollTopRightRadius = mod("ocean_scroll_top_border_tablet_right_radius", false)
	tabletScrollTopBottomRadius = mod("ocean_scroll_top_border_tablet_bottom_radius", false)
	tabletScrollTopLeftRadius = mod("ocean_scroll_top_border_tablet_left_radius", false)
	mobileScrollTopTopRadius = mod("ocean_scroll_top_border_mobile_top_radius", false)
	mobileScrollTopRightRadius = mod("ocean_scroll_top_border_mobile_right_radius", false)
	mobileScrollTopBottomRadius = mod("ocean_scroll_top_border_mobile_bottom_radius", false)
	mobileScrollTopLeftRadius = mod("ocean_scroll_top_border_mobile_left_radius", false)
	scrollTopBg = mod("ocean_scroll_top_bg", S("rgba(0,0,0,0.4)"))
	scrollTopBgHover = mod("ocean_scroll_top_bg_hover", S("rgba(0,0,0,0.8)"))
	scrollTopColor = mod("ocean_scroll_top_color", S("#ffffff"))
	scrollTopColorHover = mod("ocean_scroll_top_color_hover", S("#ffffff"))
	pageLayout = mod("ocean_page_single_layout", S("right-sidebar"))
	bsPageContentWidth = mod("ocean_page_single_both_sidebars_content_width", false)
	bsPageContentWidthUnit = mod("ocean_page_single_both_sidebars_content_width_unit", S("%"))
	bsPageSidebarsWidth = mod("ocean_page_single_both_sidebars_sidebars_width", false)
	bsPageSidebarsWidthUnit = mod("ocean_page_single_both_sidebars_sidebars_width_unit", S("%"))
	searchLayout = mod("ocean_search_layout", S("right-sidebar"))
	bsSearchContentWidth = mod("ocean_search_both_sidebars_content_width", false)
	bsSearchContentWidthUnit = mod("ocean_search_both_sidebars_content_width_unit", S("%"))
	bsSearchSidebarsWidth = mod("ocean_search_both_sidebars_sidebars_width", false)
	bsSearchSidebarsWidthUnit = mod(cat(S("ocean_search_both_sidebars_sidebars_width_unit"), S("%")).String(), false)
	pageHeaderTopPadding = mod("ocean_page_header_top_padding", I(34))
	pageHeaderBottomPadding = mod("ocean_page_header_bottom_padding", I(34))
	tabletPhTopPadding = mod("ocean_page_header_tablet_top_padding", false)
	tabletPhBottomPadding = mod("ocean_page_header_tablet_bottom_padding", false)
	mobilePhTopPadding = mod("ocean_page_header_mobile_top_padding", false)
	mobilePhBottomPadding = mod("ocean_page_header_mobile_bottom_padding", false)
	css = S("")
	contentPaddingCss = S("")
	tabletContentPaddingCss = S("")
	mobileContentPaddingCss = S("")
	// Texts.
	if !Empty(mainContainerWidth) && !Loose(I(1200), mainContainerWidth) {
		css = cat(css, cat(S(".container{width:"), mainContainerWidth, mainContainerWidthUnit, S(";}")))
	}
	// Content top padding.
	if !Empty(leftContainerWidth) && !Loose(I(72), leftContainerWidth) {
		css = cat(css, cat(S("@media only screen and (min-width: 960px){ .content-area, .content-left-sidebar .content-area{width:"), leftContainerWidth, S("%;} }")))
	}
	// Content top padding.
	if !Empty(sidebarWidth) && !Loose(I(28), sidebarWidth) {
		css = cat(css, cat(S("@media only screen and (min-width: 960px){ .widget-area, .content-left-sidebar .widget-area{width:"), sidebarWidth, S("%;} }")))
	}
	if !Empty(separateContentPadding) && !Loose(I(30), separateContentPadding) {
		css = cat(css, cat(S(".separate-layout .content-area, .separate-layout.content-left-sidebar .content-area, .content-both-sidebars.scs-style .content-area, .separate-layout.content-both-sidebars.ssc-style .content-area, body.separate-blog.separate-layout #blog-entries > *, body.separate-blog.separate-layout .oceanwp-pagination, body.separate-blog.separate-layout .blog-entry.grid-entry .blog-entry-inner{padding:"), separateContentPadding, separateContentPaddingUnit, S(";}.separate-layout.content-full-width .content-area{padding:"), separateContentPadding, separateContentPaddingUnit, S(" !important;}")))
	}
	// Separate widgets padding.
	if !Empty(separateWidgetsPadding) && !Loose(I(30), separateWidgetsPadding) {
		css = cat(css, cat(S(".separate-layout .widget-area .sidebar-box{padding:"), separateWidgetsPadding, separateWidgetsPaddingUnit, S(";}")))
	}
	// Boxed width.
	if !Empty(boxedWidth) && !Loose(I(1280), boxedWidth) {
		css = cat(css, cat(S(".boxed-layout #wrap, .boxed-layout .parallax-footer, .boxed-layout .owp-floating-bar{width:"), boxedWidth, S("px;}")))
	}
	// Get site background image.
	if !Empty(backgroundImage) {
		css = cat(css, cat(S("body{background-image:url("), backgroundImage, S(");}")))
	}
	// Get site background position.
	if !Empty(backgroundImagePosition) && !Loose(S("initial"), backgroundImagePosition) {
		css = cat(css, cat(S("body{background-position:"), backgroundImagePosition, S(";}")))
	}
	// Get site background attachment.
	if !Empty(backgroundImageAttachment) && !Loose(S("initial"), backgroundImageAttachment) {
		css = cat(css, cat(S("body{background-attachment:"), backgroundImageAttachment, S(";}")))
	}
	// Get site background repeat.
	if !Empty(backgroundImageRepeat) && !Loose(S("initial"), backgroundImageRepeat) {
		css = cat(css, cat(S("body{background-repeat:"), backgroundImageRepeat, S(";}")))
	}
	// Get site background size.
	if !Empty(backgroundImageSize) && !Loose(S("initial"), backgroundImageSize) {
		css = cat(css, cat(S("body{background-size:"), backgroundImageSize, S(";}")))
	}
	// Theme buttons padding.
	if ((themeButtonTopPadding.K != Null && !Loose(S("14"), themeButtonTopPadding) && !Loose(S(""), themeButtonTopPadding) || themeButtonRightPadding.K != Null && !Loose(S("20"), themeButtonRightPadding) && !Loose(S(""), themeButtonRightPadding)) || themeButtonBottomPadding.K != Null && !Loose(S("14"), themeButtonBottomPadding) && !Loose(S(""), themeButtonBottomPadding)) || themeButtonLeftPadding.K != Null && !Loose(S("20"), themeButtonLeftPadding) && !Loose(S(""), themeButtonLeftPadding) {
		css = cat(css, cat(S(".theme-button,input[type=\"submit\"],button[type=\"submit\"],button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button{padding:"), S(oceanwpSpacingCSS(themeButtonTopPadding, themeButtonRightPadding, themeButtonBottomPadding, themeButtonLeftPadding)), S("}")))
	}
	// Tablet theme buttons padding.
	if ((tabletTbTopPadding.K != Null && !Loose(S(""), tabletTbTopPadding) || tabletTbRightPadding.K != Null && !Loose(S(""), tabletTbRightPadding)) || tabletTbBottomPadding.K != Null && !Loose(S(""), tabletTbBottomPadding)) || tabletTbLeftPadding.K != Null && !Loose(S(""), tabletTbLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 768px){.theme-button,input[type=\"submit\"],button[type=\"submit\"],button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button{padding:"), S(oceanwpSpacingCSS(tabletTbTopPadding, tabletTbRightPadding, tabletTbBottomPadding, tabletTbLeftPadding)), S("}}")))
	}
	// Mobile theme buttons padding.
	if ((mobileTbTopPadding.K != Null && !Loose(S(""), mobileTbTopPadding) || mobileTbRightPadding.K != Null && !Loose(S(""), mobileTbRightPadding)) || mobileTbBottomPadding.K != Null && !Loose(S(""), mobileTbBottomPadding)) || mobileTbLeftPadding.K != Null && !Loose(S(""), mobileTbLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 480px){.theme-button,input[type=\"submit\"],button[type=\"submit\"],button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button{padding:"), S(oceanwpSpacingCSS(mobileTbTopPadding, mobileTbRightPadding, mobileTbBottomPadding, mobileTbLeftPadding)), S("}}")))
	}
	// Theme buttons radius.
	if ((themeButtonTopRadius.K != Null && !Loose(I(0), themeButtonTopRadius) && !Loose(S(""), themeButtonTopRadius) || themeButtonRightRadius.K != Null && !Loose(I(0), themeButtonRightRadius) && !Loose(S(""), themeButtonRightRadius)) || themeButtonBottomRadius.K != Null && !Loose(I(0), themeButtonBottomRadius) && !Loose(S(""), themeButtonBottomRadius)) || themeButtonLeftRadius.K != Null && !Loose(I(0), themeButtonLeftRadius) && !Loose(S(""), themeButtonLeftRadius) {
		css = cat(css, cat(S(".theme-button,input[type=\"submit\"],button[type=\"submit\"],button,.button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button{border-radius:"), S(oceanwpSpacingCSS(themeButtonTopRadius, themeButtonRightRadius, themeButtonBottomRadius, themeButtonLeftRadius)), S("}")))
	}
	// Tablet theme buttons radius.
	if ((tabletTbTopRadius.K != Null && !Loose(S(""), tabletTbTopRadius) || tabletTbRightRadius.K != Null && !Loose(S(""), tabletTbRightRadius)) || tabletTbBottomRadius.K != Null && !Loose(S(""), tabletTbBottomRadius)) || tabletTbLeftRadius.K != Null && !Loose(S(""), tabletTbLeftRadius) {
		css = cat(css, cat(S("@media (max-width: 768px){.theme-button,input[type=\"submit\"],button[type=\"submit\"],button,.button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button{border-radius:"), S(oceanwpSpacingCSS(tabletTbTopRadius, tabletTbRightRadius, tabletTbBottomRadius, tabletTbLeftRadius)), S("}}")))
	}
	// Mobile theme buttons radius.
	if ((mobileTbTopRadius.K != Null && !Loose(S(""), mobileTbTopRadius) || mobileTbRightRadius.K != Null && !Loose(S(""), mobileTbRightRadius)) || mobileTbBottomRadius.K != Null && !Loose(S(""), mobileTbBottomRadius)) || mobileTbLeftRadius.K != Null && !Loose(S(""), mobileTbLeftRadius) {
		css = cat(css, cat(S("@media (max-width: 480px){.theme-button,input[type=\"submit\"],button[type=\"submit\"],button,.button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button{border-radius:"), S(oceanwpSpacingCSS(mobileTbTopRadius, mobileTbRightRadius, mobileTbBottomRadius, mobileTbLeftRadius)), S("}}")))
	}
	// Theme buttons border type.
	if Truthy(themeButtonBorderType) {
		css = cat(css, cat(S(".theme-button,input[type=\"submit\"],button[type=\"submit\"],button,.button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button{border-style:"), themeButtonBorderType, S(";}")))
	}
	// Theme buttons border width.
	if Truthy(themeButtonBorderWidth) {
		css = cat(css, cat(S(".theme-button,input[type=\"submit\"],button[type=\"submit\"],button,.button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button{border-width:"), themeButtonBorderWidth, themeButtonBorderWidthUnit, S(";}")))
	}
	if Truthy(themeButtonBorderWidthTablet) {
		css = cat(css, cat(S("@media (max-width: 768px){.theme-button,input[type=\"submit\"],button[type=\"submit\"],button,.button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button{border-width:"), themeButtonBorderWidthTablet, themeButtonBorderWidthUnit, S(";}}")))
	}
	if Truthy(themeButtonBorderWidthMobile) {
		css = cat(css, cat(S("@media (max-width: 768px){.theme-button,input[type=\"submit\"],button[type=\"submit\"],button,.button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button{border-width:"), themeButtonBorderWidthMobile, themeButtonBorderWidthUnit, S(";}}")))
	}
	// Input padding.
	if ((inputTopPadding.K != Null && !Loose(I(6), inputTopPadding) && !Loose(S(""), inputTopPadding) || inputRightPadding.K != Null && !Loose(I(12), inputRightPadding) && !Loose(S(""), inputRightPadding)) || inputBottomPadding.K != Null && !Loose(I(6), inputBottomPadding) && !Loose(S(""), inputBottomPadding)) || inputLeftPadding.K != Null && !Loose(I(12), inputLeftPadding) && !Loose(S(""), inputLeftPadding) {
		css = cat(css, cat(S("form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea{padding:"), S(oceanwpSpacingCSS(inputTopPadding, inputRightPadding, inputBottomPadding, inputLeftPadding)), S("}")))
		css = cat(css, cat(S("body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{padding:"), S(oceanwpSpacingCSS(inputTopPadding, inputRightPadding, inputBottomPadding, inputLeftPadding)), S("; height: auto;}")))
	}
	// Tablet input padding.
	if ((tabletInputTopPadding.K != Null && !Loose(S(""), tabletInputTopPadding) || tabletInputRightPadding.K != Null && !Loose(S(""), tabletInputRightPadding)) || tabletInputBottomPadding.K != Null && !Loose(S(""), tabletInputBottomPadding)) || tabletInputLeftPadding.K != Null && !Loose(S(""), tabletInputLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 768px){form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea{padding:"), S(oceanwpSpacingCSS(tabletInputTopPadding, tabletInputRightPadding, tabletInputBottomPadding, tabletInputLeftPadding)), S("}}")))
		css = cat(css, cat(S("@media (max-width: 768px){body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{padding:"), S(oceanwpSpacingCSS(tabletInputTopPadding, tabletInputRightPadding, tabletInputBottomPadding, tabletInputLeftPadding)), S("}}")))
	}
	// Mobile input padding.
	if ((mobileInputTopPadding.K != Null && !Loose(S(""), mobileInputTopPadding) || mobileInputRightPadding.K != Null && !Loose(S(""), mobileInputRightPadding)) || mobileInputBottomPadding.K != Null && !Loose(S(""), mobileInputBottomPadding)) || mobileInputLeftPadding.K != Null && !Loose(S(""), mobileInputLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 480px){form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea{padding:"), S(oceanwpSpacingCSS(mobileInputTopPadding, mobileInputRightPadding, mobileInputBottomPadding, mobileInputLeftPadding)), S("}}")))
		css = cat(css, cat(S("@media (max-width: 480px){body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{padding:"), S(oceanwpSpacingCSS(mobileInputTopPadding, mobileInputRightPadding, mobileInputBottomPadding, mobileInputLeftPadding)), S("}}")))
	}
	// Input border width border width.
	if ((inputTopBorderWidth.K != Null && !Loose(I(1), inputTopBorderWidth) && !Loose(S(""), inputTopBorderWidth) || inputRightBorderWidth.K != Null && !Loose(I(1), inputRightBorderWidth) && !Loose(S(""), inputRightBorderWidth)) || inputBottomBorderWidth.K != Null && !Loose(I(1), inputBottomBorderWidth) && !Loose(S(""), inputBottomBorderWidth)) || inputLeftBorderWidth.K != Null && !Loose(I(1), inputLeftBorderWidth) && !Loose(S(""), inputLeftBorderWidth) {
		css = cat(css, cat(S("form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea{border-width:"), S(oceanwpSpacingCSS(inputTopBorderWidth, inputRightBorderWidth, inputBottomBorderWidth, inputLeftBorderWidth)), S("}")))
		css = cat(css, cat(S("body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{border-width:"), S(oceanwpSpacingCSS(inputTopBorderWidth, inputRightBorderWidth, inputBottomBorderWidth, inputLeftBorderWidth)), S("}")))
	}
	// Tablet input border width border width.
	if ((tabletInputTopBw.K != Null && !Loose(S(""), tabletInputTopBw) || tabletInputRightBw.K != Null && !Loose(S(""), tabletInputRightBw)) || tabletInputBottomBw.K != Null && !Loose(S(""), tabletInputBottomBw)) || tabletInputLeftBw.K != Null && !Loose(S(""), tabletInputLeftBw) {
		css = cat(css, cat(S("@media (max-width: 768px){form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea{border-width:"), S(oceanwpSpacingCSS(tabletInputTopBw, tabletInputRightBw, tabletInputBottomBw, tabletInputLeftBw)), S("}}")))
		css = cat(css, cat(S("@media (max-width: 768px){body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{border-width:"), S(oceanwpSpacingCSS(tabletInputTopBw, tabletInputRightBw, tabletInputBottomBw, tabletInputLeftBw)), S("}}")))
	}
	// Mobile input border width border width.
	if ((mobileInputTopBw.K != Null && !Loose(S(""), mobileInputTopBw) || mobileInputRightBw.K != Null && !Loose(S(""), mobileInputRightBw)) || mobileInputBottomBw.K != Null && !Loose(S(""), mobileInputBottomBw)) || mobileInputLeftBw.K != Null && !Loose(S(""), mobileInputLeftBw) {
		css = cat(css, cat(S("@media (max-width: 480px){form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea{border-width:"), S(oceanwpSpacingCSS(mobileInputTopBw, mobileInputRightBw, mobileInputBottomBw, mobileInputLeftBw)), S("}}")))
		css = cat(css, cat(S("@media (max-width: 480px){body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{border-width:"), S(oceanwpSpacingCSS(mobileInputTopBw, mobileInputRightBw, mobileInputBottomBw, mobileInputLeftBw)), S("}}")))
	}
	// Site forms border type.
	if Truthy(inputBorderType) {
		css = cat(css, cat(S("form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea, .woocommerce .woocommerce-checkout .select2-container--default .select2-selection--single{border-style:"), inputBorderType, S(";}")))
		css = cat(css, cat(S("body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{border-style:"), inputBorderType, S(";}")))
	}
	// Input border width border radius.
	if ((inputTopRadius.K != Null && !Loose(I(1), inputTopRadius) && !Loose(S(""), inputTopRadius) || inputRightRadius.K != Null && !Loose(I(1), inputRightRadius) && !Loose(S(""), inputRightRadius)) || inputBottomRadius.K != Null && !Loose(I(1), inputBottomRadius) && !Loose(S(""), inputBottomRadius)) || inputLeftRadius.K != Null && !Loose(I(1), inputLeftRadius) && !Loose(S(""), inputLeftRadius) {
		css = cat(css, cat(S("form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea{border-radius:"), S(oceanwpSpacingCSS(inputTopRadius, inputRightRadius, inputBottomRadius, inputLeftRadius)), S("}")))
		css = cat(css, cat(S("body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{border-radius:"), S(oceanwpSpacingCSS(inputTopRadius, inputRightRadius, inputBottomRadius, inputLeftRadius)), S("}")))
	}
	// Tablet input border width border radius.
	if ((tabletInputTopRadius.K != Null && !Loose(S(""), tabletInputTopRadius) || tabletInputRightRadius.K != Null && !Loose(S(""), tabletInputRightRadius)) || tabletInputBottomRadius.K != Null && !Loose(S(""), tabletInputBottomRadius)) || tabletInputLeftRadius.K != Null && !Loose(S(""), tabletInputLeftRadius) {
		css = cat(css, cat(S("@media (max-width: 768px){form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea{border-radius:"), S(oceanwpSpacingCSS(tabletInputTopRadius, tabletInputRightRadius, tabletInputBottomRadius, tabletInputLeftRadius)), S("}}")))
		css = cat(css, cat(S("@media (max-width: 768px){body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{border-radius:"), S(oceanwpSpacingCSS(tabletInputTopRadius, tabletInputRightRadius, tabletInputBottomRadius, tabletInputLeftRadius)), S("}}")))
	}
	// Mobile input border width border radius.
	if ((mobileInputTopRadius.K != Null && !Loose(S(""), mobileInputTopRadius) || mobileInputRightRadius.K != Null && !Loose(S(""), mobileInputRightRadius)) || mobileInputBottomRadius.K != Null && !Loose(S(""), mobileInputBottomRadius)) || mobileInputLeftRadius.K != Null && !Loose(S(""), mobileInputLeftRadius) {
		css = cat(css, cat(S("@media (max-width: 480px){form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea{border-radius:"), S(oceanwpSpacingCSS(mobileInputTopRadius, mobileInputRightRadius, mobileInputBottomRadius, mobileInputLeftRadius)), S("}}")))
		css = cat(css, cat(S("@media (max-width: 480px){body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{border-radius:"), S(oceanwpSpacingCSS(mobileInputTopRadius, mobileInputRightRadius, mobileInputBottomRadius, mobileInputLeftRadius)), S("}}")))
	}
	// Content top padding.
	if contentTopPadding.K != Null && !Loose(S(""), contentTopPadding) {
		contentPaddingCss = cat(contentPaddingCss, cat(S("padding-top:"), contentTopPadding, S("px;")))
	}
	// Content bottom padding.
	if contentBottomPadding.K != Null && !Loose(S(""), contentBottomPadding) {
		contentPaddingCss = cat(contentPaddingCss, cat(S("padding-bottom:"), contentBottomPadding, S("px;")))
	}
	// Content padding css.
	if contentTopPadding.K != Null && !Loose(S(""), contentTopPadding) || contentBottomPadding.K != Null && !Loose(S(""), contentBottomPadding) {
		css = cat(css, cat(S("#main #content-wrap, .separate-layout #main #content-wrap{"), contentPaddingCss, S("}")))
	}
	// Tablet content top padding.
	if tabletContentTopPadding.K != Null && !Loose(S(""), tabletContentTopPadding) {
		tabletContentPaddingCss = cat(tabletContentPaddingCss, cat(S("padding-top:"), tabletContentTopPadding, S("px;")))
	}
	// Tablet content bottom padding.
	if tabletContentBottomPadding.K != Null && !Loose(S(""), tabletContentBottomPadding) {
		tabletContentPaddingCss = cat(tabletContentPaddingCss, cat(S("padding-bottom:"), tabletContentBottomPadding, S("px;")))
	}
	// Tablet content padding css.
	if tabletContentTopPadding.K != Null && !Loose(S(""), tabletContentTopPadding) || tabletContentBottomPadding.K != Null && !Loose(S(""), tabletContentBottomPadding) {
		css = cat(css, cat(S("@media (max-width: 768px){#main #content-wrap, .separate-layout #main #content-wrap{"), tabletContentPaddingCss, S("}}")))
	}
	// Mobile content top padding.
	if mobileContentTopPadding.K != Null && !Loose(S(""), mobileContentTopPadding) {
		mobileContentPaddingCss = cat(mobileContentPaddingCss, cat(S("padding-top:"), mobileContentTopPadding, S("px;")))
	}
	// Mobile content bottom padding.
	if mobileContentBottomPadding.K != Null && !Loose(S(""), mobileContentBottomPadding) {
		mobileContentPaddingCss = cat(mobileContentPaddingCss, cat(S("padding-bottom:"), mobileContentBottomPadding, S("px;")))
	}
	// Mobile content padding css.
	if mobileContentTopPadding.K != Null && !Loose(S(""), mobileContentTopPadding) || mobileContentBottomPadding.K != Null && !Loose(S(""), mobileContentBottomPadding) {
		css = cat(css, cat(S("@media (max-width: 480px){#main #content-wrap, .separate-layout #main #content-wrap{"), mobileContentPaddingCss, S("}}")))
	}
	// Title/breadcrumb position.
	if !Empty(titleBreadcrumbPosition) && !Loose(S("center"), titleBreadcrumbPosition) {
		css = cat(css, cat(S(".background-image-page-header .page-header-inner, .background-image-page-header .site-breadcrumbs{text-align: "), titleBreadcrumbPosition, S("}")))
	}
	// Pagination font size.
	if !Empty(paginationFontSize) && !Loose(I(18), paginationFontSize) {
		css = cat(css, cat(S(".page-numbers a, .page-numbers span:not(.elementor-screen-only), .page-links span{font-size:"), paginationFontSize, paginationFontSizeUnit, S(";}")))
	}
	if !Empty(paginationFontSize) && !Loose(I(18), paginationFontSize) {
		css = cat(css, cat(S("@media (max-width: 768px){.page-numbers a, .page-numbers span:not(.elementor-screen-only), .page-links span{font-size:"), paginationFontSizeTablet, paginationFontSizeUnit, S(";}}")))
	}
	if !Empty(paginationFontSize) && !Loose(I(18), paginationFontSize) {
		css = cat(css, cat(S("@media (max-width: 480px){.page-numbers a, .page-numbers span:not(.elementor-screen-only), .page-links span{font-size:"), paginationFontSizeMobile, paginationFontSizeUnit, S(";}}")))
	}
	// Pagination border width.
	if !Empty(paginationBorderWidth) && !Loose(I(1), paginationBorderWidth) {
		css = cat(css, cat(S(".page-numbers a, .page-numbers span:not(.elementor-screen-only), .page-links span{border-width:"), paginationBorderWidth, paginationBorderWidthUnit, S(";}")))
	}
	if !Empty(paginationBorderWidth) && !Loose(I(1), paginationBorderWidth) {
		css = cat(css, cat(S("@media (max-width: 768px){.page-numbers a, .page-numbers span:not(.elementor-screen-only), .page-links span{border-width:"), paginationBorderWidthTablet, paginationBorderWidthUnit, S(";}}")))
	}
	if !Empty(paginationBorderWidth) && !Loose(I(1), paginationBorderWidth) {
		css = cat(css, cat(S("@media (max-width: 480px){.page-numbers a, .page-numbers span:not(.elementor-screen-only), .page-links span{border-width:"), paginationBorderWidthMobile, paginationBorderWidthUnit, S(";}}")))
	}
	// Input border width border radius.
	if ((paginationTopRadius.K != Null && !Loose(I(1), paginationTopRadius) && !Loose(S(""), paginationTopRadius) || paginationRightRadius.K != Null && !Loose(I(1), paginationRightRadius) && !Loose(S(""), paginationRightRadius)) || paginationBottomRadius.K != Null && !Loose(I(1), paginationBottomRadius) && !Loose(S(""), paginationBottomRadius)) || paginationLeftRadius.K != Null && !Loose(I(1), paginationLeftRadius) && !Loose(S(""), paginationLeftRadius) {
		css = cat(css, cat(S(".page-numbers a, .page-numbers span:not(.elementor-screen-only), .page-links span{border-radius:"), S(oceanwpSpacingCSS(paginationTopRadius, paginationRightRadius, paginationBottomRadius, paginationLeftRadius)), S("}")))
	}
	// Tablet input border width border radius.
	if ((tabletPaginationTopRadius.K != Null && !Loose(S(""), tabletPaginationTopRadius) || tabletPaginationRightRadius.K != Null && !Loose(S(""), tabletPaginationRightRadius)) || tabletPaginationBottomRadius.K != Null && !Loose(S(""), tabletPaginationBottomRadius)) || tabletPaginationLeftRadius.K != Null && !Loose(S(""), tabletPaginationLeftRadius) {
		css = cat(css, cat(S("@media (max-width: 768px){.page-numbers a, .page-numbers span:not(.elementor-screen-only), .page-links span{border-radius:"), S(oceanwpSpacingCSS(tabletPaginationTopRadius, tabletPaginationRightRadius, tabletPaginationBottomRadius, tabletPaginationLeftRadius)), S("}}")))
	}
	// Mobile input border width border radius.
	if ((mobilePaginationTopRadius.K != Null && !Loose(S(""), mobilePaginationTopRadius) || mobilePaginationRightRadius.K != Null && !Loose(S(""), mobilePaginationRightRadius)) || mobilePaginationBottomRadius.K != Null && !Loose(S(""), mobilePaginationBottomRadius)) || mobilePaginationLeftRadius.K != Null && !Loose(S(""), mobilePaginationLeftRadius) {
		css = cat(css, cat(S("@media (max-width: 480px){.page-numbers a, .page-numbers span:not(.elementor-screen-only), .page-links span{border-radius:"), S(oceanwpSpacingCSS(mobilePaginationTopRadius, mobilePaginationRightRadius, mobilePaginationBottomRadius, mobilePaginationLeftRadius)), S("}}")))
	}
	// Pagination background color.
	if !Empty(paginationBg) {
		css = cat(css, cat(S(".page-numbers a, .page-numbers span:not(.elementor-screen-only), .page-links span{background-color:"), paginationBg, S(";}")))
	}
	if !Empty(paginationActiveBg) {
		css = cat(css, cat(S(".page-numbers .page-numbers.current{background-color:"), paginationActiveBg, S(";}")))
	}
	// Pagination background color hover.
	if !Empty(paginationHoverBg) && !Loose(S("#f8f8f8"), paginationHoverBg) {
		css = cat(css, cat(S(".page-numbers a:hover, .page-links a:hover span, .page-numbers.current, .page-numbers.current:hover{background-color:"), paginationHoverBg, S(";}")))
	}
	// Pagination color.
	if !Empty(paginationColor) && !Loose(S("#555555"), paginationColor) {
		css = cat(css, cat(S(".page-numbers a, .page-numbers span:not(.elementor-screen-only), .page-links span{color:"), paginationColor, S(";}")))
		css = cat(css, cat(S(".page-numbers a .owp-icon use{stroke:"), paginationColor, S(";}")))
	}
	// Pagination color hover.
	if !Empty(paginationHoverColor) && !Loose(S("#333333"), paginationHoverColor) {
		css = cat(css, cat(S(".page-numbers a:hover, .page-links a:hover span, .page-numbers.current, .page-numbers.current:hover{color:"), paginationHoverColor, S(";}")))
		css = cat(css, cat(S(".page-numbers a:hover .owp-icon use{stroke:"), paginationHoverColor, S(";}")))
	}
	if !Empty(paginationActiveColor) {
		css = cat(css, cat(S(".page-numbers .page-numbers.current{color:"), paginationActiveColor, S(";}")))
	}
	// Pagination border color.
	if !Empty(paginationBorderColor) && !Loose(S("#e9e9e9"), paginationBorderColor) {
		css = cat(css, cat(S(".page-numbers a, .page-numbers span:not(.elementor-screen-only), .page-links span{border-color:"), paginationBorderColor, S(";}")))
	}
	// Pagination border color hover.
	if !Empty(paginationBorderHoverColor) && !Loose(S("#e9e9e9"), paginationBorderHoverColor) {
		css = cat(css, cat(S(".page-numbers a:hover, .page-links a:hover span, .page-numbers.current, .page-numbers.current:hover{border-color:"), paginationBorderHoverColor, S(";}")))
	}
	// Scroll top button bottom position.
	if !Empty(scrollTopBottomPosition) && !Loose(I(20), scrollTopBottomPosition) {
		css = cat(css, cat(S("#scroll-top{bottom:"), scrollTopBottomPosition, S("px;}")))
	}
	if !Empty(oceanScrollTopPosition) && Same(S("right"), oceanScrollTopPosition) {
		if !Empty(scrollTopSidePosition) && !Loose(I(20), scrollTopSidePosition) {
			css = cat(css, cat(S("#scroll-top.scroll-top-right{right:"), scrollTopSidePosition, scrollTopSidePositionUnit, S(";}")))
		}
	}
	if !Empty(oceanScrollTopPosition) && Same(S("left"), oceanScrollTopPosition) {
		if !Empty(scrollTopSidePosition) && !Loose(I(20), scrollTopSidePosition) {
			css = cat(css, cat(S("#scroll-top.scroll-top-left{left:"), scrollTopSidePosition, scrollTopSidePositionUnit, S(";}")))
		}
	}
	// Scroll top button size.
	if !Empty(scrollTopSize) && !Loose(I(40), scrollTopSize) {
		css = cat(css, cat(S("#scroll-top{width:"), scrollTopSize, scrollTopSizeUnit, S(";height:"), scrollTopSize, scrollTopSizeUnit, S(";line-height:"), scrollTopSize, scrollTopSizeUnit, S(";}")))
	}
	if !Empty(scrollTopSizeTablet) {
		css = cat(css, cat(S("@media (max-width: 768px){#scroll-top{width:"), scrollTopSizeTablet, scrollTopSizeUnit, S(";height:"), scrollTopSizeTablet, scrollTopSizeUnit, S(";line-height:"), scrollTopSizeTablet, scrollTopSizeUnit, S(";}}")))
	}
	if !Empty(scrollTopSizeMobile) {
		css = cat(css, cat(S("@media (max-width: 480px){#scroll-top{width:"), scrollTopSizeMobile, scrollTopSizeUnit, S(";height:"), scrollTopSizeMobile, scrollTopSizeUnit, S(";line-height:"), scrollTopSizeMobile, scrollTopSizeUnit, S(";}}")))
	}
	// Scroll top button icon size.
	if !Empty(scrollTopIconSize) && !Loose(I(18), scrollTopIconSize) {
		css = cat(css, cat(S("#scroll-top{font-size:"), scrollTopIconSize, scrollTopIconSizeUnit, S(";}")))
		css = cat(css, cat(S("#scroll-top .owp-icon{width:"), scrollTopIconSize, scrollTopIconSizeUnit, S("; height:"), scrollTopIconSize, scrollTopIconSizeUnit, S(";}")))
	}
	// Scroll top button border radius.
	if ((scrollTopTopRadius.K != Null && !Loose(I(2), scrollTopTopRadius) && !Loose(S(""), scrollTopTopRadius) || scrollTopRightRadius.K != Null && !Loose(I(2), scrollTopRightRadius) && !Loose(S(""), scrollTopRightRadius)) || scrollTopBottomRadius.K != Null && !Loose(I(2), scrollTopBottomRadius) && !Loose(S(""), scrollTopBottomRadius)) || scrollTopLeftRadius.K != Null && !Loose(I(2), scrollTopLeftRadius) && !Loose(S(""), scrollTopLeftRadius) {
		css = cat(css, cat(S("#scroll-top{border-radius:"), S(oceanwpSpacingCSS(scrollTopTopRadius, scrollTopRightRadius, scrollTopBottomRadius, scrollTopLeftRadius)), S("}")))
	}
	// Tablet input border width border radius.
	if ((tabletScrollTopTopRadius.K != Null && !Loose(S(""), tabletScrollTopTopRadius) || tabletScrollTopRightRadius.K != Null && !Loose(S(""), tabletScrollTopRightRadius)) || tabletScrollTopBottomRadius.K != Null && !Loose(S(""), tabletScrollTopBottomRadius)) || tabletScrollTopLeftRadius.K != Null && !Loose(S(""), tabletScrollTopLeftRadius) {
		css = cat(css, cat(S("@media (max-width: 768px){#scroll-top{border-radius:"), S(oceanwpSpacingCSS(tabletScrollTopTopRadius, tabletScrollTopRightRadius, tabletScrollTopBottomRadius, tabletScrollTopLeftRadius)), S("}}")))
	}
	// Mobile input border width border radius.
	if ((mobileScrollTopTopRadius.K != Null && !Loose(S(""), mobileScrollTopTopRadius) || mobileScrollTopRightRadius.K != Null && !Loose(S(""), mobileScrollTopRightRadius)) || mobileScrollTopBottomRadius.K != Null && !Loose(S(""), mobileScrollTopBottomRadius)) || mobileScrollTopLeftRadius.K != Null && !Loose(S(""), mobileScrollTopLeftRadius) {
		css = cat(css, cat(S("@media (max-width: 480px){#scroll-top{border-radius:"), S(oceanwpSpacingCSS(mobileScrollTopTopRadius, mobileScrollTopRightRadius, mobileScrollTopBottomRadius, mobileScrollTopLeftRadius)), S("}}")))
	}
	// Scroll top button background color.
	if !Empty(scrollTopBg) && !Loose(S("rgba(0,0,0,0.4)"), scrollTopBg) {
		css = cat(css, cat(S("#scroll-top{background-color:"), scrollTopBg, S(";}")))
	}
	// Scroll top button background hover color.
	if !Empty(scrollTopBgHover) && !Loose(S("rgba(0,0,0,0.8)"), scrollTopBgHover) {
		css = cat(css, cat(S("#scroll-top:hover{background-color:"), scrollTopBgHover, S(";}")))
	}
	// Scroll top button background color.
	if !Empty(scrollTopColor) && !Loose(S("#ffffff"), scrollTopColor) {
		css = cat(css, cat(S("#scroll-top{color:"), scrollTopColor, S(";}")))
		css = cat(css, cat(S("#scroll-top .owp-icon use{stroke:"), scrollTopColor, S(";}")))
	}
	// Scroll top button background hover color.
	if !Empty(scrollTopColorHover) && !Loose(S("#ffffff"), scrollTopColorHover) {
		css = cat(css, cat(S("#scroll-top:hover{color:"), scrollTopColorHover, S(";}")))
		css = cat(css, cat(S("#scroll-top:hover .owp-icon use{stroke:"), scrollTopColor, S(";}")))
	}
	// If page Both Sidebars layout.
	if Loose(S("both-sidebars"), pageLayout) {
		// Both Sidebars layout page content width.
		if !Empty(bsPageContentWidth) {
			css = cat(css, cat(S("@media only screen and (min-width: 960px){\n\t\t\t\t\t\tbody.page.content-both-sidebars .content-area {width: "), bsPageContentWidth, bsPageContentWidthUnit, S(";}\n\t\t\t\t\t\tbody.page.content-both-sidebars.scs-style .widget-area.sidebar-secondary,\n\t\t\t\t\t\tbody.page.content-both-sidebars.ssc-style .widget-area {left: -"), bsPageContentWidth, bsPageContentWidthUnit, S(";}\n\t\t\t\t\t}")))
		}
		// Both Sidebars layout page sidebars width.
		if !Empty(bsPageSidebarsWidth) {
			css = cat(css, cat(S("@media only screen and (min-width: 960px){\n\t\t\t\t\t\tbody.page.content-both-sidebars .widget-area{width:"), bsPageSidebarsWidth, bsPageSidebarsWidthUnit, S(";}\n\t\t\t\t\t\tbody.page.content-both-sidebars.scs-style .content-area{left:"), bsPageSidebarsWidth, bsPageSidebarsWidthUnit, S(";}\n\t\t\t\t\t\tbody.page.content-both-sidebars.ssc-style .content-area{left:"), cMul(bsPageSidebarsWidth, I(2)), bsPageSidebarsWidthUnit, S(";}\n\t\t\t\t\t}")))
		}
	}
	// If search Both Sidebars layout.
	if Loose(S("both-sidebars"), searchLayout) {
		// Both Sidebars layout search content width.
		if !Empty(bsSearchContentWidth) {
			css = cat(css, cat(S("@media only screen and (min-width: 960px){\n\t\t\t\t\t\tbody.search-results.content-both-sidebars .content-area {width: "), bsSearchContentWidth, bsSearchContentWidthUnit, S(";}\n\t\t\t\t\t\tbody.search-results.content-both-sidebars.scs-style .widget-area.sidebar-secondary,\n\t\t\t\t\t\tbody.search-results.content-both-sidebars.ssc-style .widget-area {left: -"), bsSearchContentWidth, bsSearchContentWidthUnit, S(";}\n\t\t\t\t\t}")))
		}
		// Both Sidebars layout search sidebars width.
		if !Empty(bsSearchSidebarsWidth) {
			css = cat(css, cat(S("@media only screen and (min-width: 960px){\n\t\t\t\t\t\tbody.search-results.content-both-sidebars .widget-area{width:"), bsSearchSidebarsWidth, bsSearchContentWidthUnit, S(";}\n\t\t\t\t\t\tbody.search-results.content-both-sidebars.scs-style .content-area{left:"), bsSearchSidebarsWidth, bsSearchContentWidthUnit, S(";}\n\t\t\t\t\t\tbody.search-results.content-both-sidebars.ssc-style .content-area{left:"), cMul(bsSearchSidebarsWidth, I(2)), bsSearchContentWidthUnit, S(";}\n\t\t\t\t\t}")))
		}
	}
	// Page header padding.
	if pageHeaderTopPadding.K != Null && !Loose(I(34), pageHeaderTopPadding) && !Loose(S(""), pageHeaderTopPadding) || pageHeaderBottomPadding.K != Null && !Loose(I(34), pageHeaderBottomPadding) && !Loose(S(""), pageHeaderBottomPadding) {
		css = cat(css, cat(S(".page-header, .has-transparent-header .page-header{padding:"), S(oceanwpSpacingCSS(pageHeaderTopPadding, S(""), pageHeaderBottomPadding, S(""))), S("}")))
	}
	// Tablet page header padding.
	if tabletPhTopPadding.K != Null && !Loose(S(""), tabletPhTopPadding) || tabletPhBottomPadding.K != Null && !Loose(S(""), tabletPhBottomPadding) {
		css = cat(css, cat(S("@media (max-width: 768px){.page-header, .has-transparent-header .page-header{padding:"), S(oceanwpSpacingCSS(tabletPhTopPadding, S(""), tabletPhBottomPadding, S(""))), S("}}")))
	}
	// Mobile page header padding.
	if mobilePhTopPadding.K != Null && !Loose(S(""), mobilePhTopPadding) || mobilePhBottomPadding.K != Null && !Loose(S(""), mobilePhBottomPadding) {
		css = cat(css, cat(S("@media (max-width: 480px){.page-header, .has-transparent-header .page-header{padding:"), S(oceanwpSpacingCSS(mobilePhTopPadding, S(""), mobilePhBottomPadding, S(""))), S("}}")))
	}
	// Return CSS.
	if !Empty(css) {
		output = cat(output, cat(S("/* OceanWP Style Settings CSS */"), css))
	}
	// Return output css.
	return output
}
