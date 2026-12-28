// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/customizer/css-output/header.php, translated by reference/transpile.py and checked by hand.

func cHeaderGenerateCSS(output V) V {
	var css, dropdownCategoryDateColor, dropdownCategoryLinksColor, dropdownCategoryLinksHoverColor, dropdownCategoryTitleBg, dropdownCategoryTitleColor, dropdownMenuBackground, dropdownMenuBorders, dropdownMenuLinkBgActive, dropdownMenuLinkColor, dropdownMenuLinkColorActive, dropdownMenuLinkColorHover, dropdownMenuLinkHoverBg, dropdownMenuTopBorder, dropdownMobileMenuMaxHeight, dropdownWidth, dropdownWidthUnit, fullScreenHeaderBg, fullScreenHeaderLinksBgColor, fullScreenHeaderLinksColor, fullScreenHeaderLinksHoverBgColor, fullScreenHeaderLinksHoverColor, fullScreenHeaderMenuBarCloseColor, fullScreenHeaderMenuBarColor, fullScreenHeaderMenuHamburgerIconGap, fullScreenHeaderMenuHamburgerIconGapUnit, fullScreenHeaderMenuHamburgerIconHeight, fullScreenHeaderMenuHamburgerIconHeightUnit, fullScreenHeaderMenuHamburgerIconWidth, fullScreenHeaderMenuHamburgerIconWidthUnit, fullScreenHeaderSearchBorderColor, fullScreenHeaderSearchColor, fullScreenHeaderSearchDashedBg, fullScreenHeaderSearchFocusBorderColor, fullScreenHeaderSearchHoverBorderColor, fullScreenMobileMenuBg, fullScreenMobileMenuLinksBg, fullScreenMobileMenuLinksHoverBg, fullScreenMobileMenuSearchBorderColorHover, headerBackground, headerBorderBottom, headerBottomPadding, headerHeight, headerHeightUnit, headerImageOverlayColor, headerLeftPadding, headerRightPadding, headerStyle, headerTopPadding, linksEffectBlueColor, linksEffectDarkColor, logoColor, logoHoverColor, logoMaxHeight, logoMaxHeightMobile, logoMaxHeightTablet, logoMaxHeightUnit, logoMaxWidth, logoMaxWidthMobile, logoMaxWidthTablet, logoMaxWidthUnit, mediaWidth, mediumHeaderMenuBg, mediumHeaderMenuHeight, mediumHeaderMenuHeightUnit, mediumHeaderMenuItemsLeftPadding, mediumHeaderMenuItemsMobileLeftPadding, mediumHeaderMenuItemsMobileRightPadding, mediumHeaderMenuItemsRightPadding, mediumHeaderMenuItemsTabletLeftPadding, mediumHeaderMenuItemsTabletRightPadding, mediumHeaderSearchBg, mediumHeaderSearchButtonColor, mediumHeaderSearchButtonHoverColor, mediumHeaderSearchColor, mediumHeaderSearchPlaceholderColor, mediumHeaderTopHeaderBg, mediumHeaderTopHeaderBottomPadding, mediumHeaderTopHeaderLeftPadding, mediumHeaderTopHeaderMobileBottomPadding, mediumHeaderTopHeaderMobileLeftPadding, mediumHeaderTopHeaderMobileRightPadding, mediumHeaderTopHeaderMobileTopPadding, mediumHeaderTopHeaderRightPadding, mediumHeaderTopHeaderTabletBottomPadding, mediumHeaderTopHeaderTabletLeftPadding, mediumHeaderTopHeaderTabletRightPadding, mediumHeaderTopHeaderTabletTopPadding, mediumHeaderTopHeaderTopPadding, menuItemsPadding, menuItemsPaddingUnit, menuLinkActiveBackground, menuLinkBackground, menuLinkColor, menuLinkColorActive, menuLinkColorHover, menuLinkHoverBackground, menuSocialBorderRadius, menuSocialBottomPadding, menuSocialFontSize, menuSocialFontSizeUnit, menuSocialHoverLinksBg, menuSocialHoverLinksColor, menuSocialLeftMargin, menuSocialLeftPadding, menuSocialLinksBg, menuSocialLinksColor, menuSocialMobileBottomPadding, menuSocialMobileFontSize, menuSocialMobileLeftMargin, menuSocialMobileLeftPadding, menuSocialMobileRightMargin, menuSocialMobileRightPadding, menuSocialMobileTopPadding, menuSocialRightMargin, menuSocialRightPadding, menuSocialTabletBottomPadding, menuSocialTabletFontSize, menuSocialTabletLeftMargin, menuSocialTabletLeftPadding, menuSocialTabletRightMargin, menuSocialTabletRightPadding, menuSocialTabletTopPadding, menuSocialTopPadding, mobileHeaderBottomPadding, mobileHeaderHeight, mobileHeaderLeftPadding, mobileHeaderRightPadding, mobileHeaderTopPadding, mobileMenuBreakpoint, mobileMenuCustomBreakpoint, mobileMenuLinks, mobileMenuLinksHover, mobileMenuOpenHamburgerColor, mobileMenuSidrBackground, mobileMenuSidrBorders, mobileMenuSidrCloseButtonBg, mobileMenuSidrDropdownsBg, mobileMenuSidrSearchBg, mobileMenuSidrSearchBorderColor, mobileMenuSidrSearchBorderColorFocus, mobileMenuSidrSearchButtonColor, mobileMenuSidrSearchButtonHoverColor, mobileMenuSidrSearchColor, mobileStyle, mobileVerticalHeaderInnerBottomPadding, mobileVerticalHeaderInnerLeftPadding, mobileVerticalHeaderInnerRightPadding, mobileVerticalHeaderInnerTopPadding, responsiveLogoHeight, searchDropdownInputBg, searchDropdownInputBorder, searchDropdownInputBorderFocus, searchDropdownInputColor, searchOverlayBg, searchOverlayCloseButtonColor, searchOverlayInputBorder, searchOverlayInputBorderFocus, searchOverlayInputBorderHover, searchOverlayInputColor, searchOverlayInputDashedBg, searchOverlayPlaceholderColor, tabletHeaderBottomPadding, tabletHeaderLeftPadding, tabletHeaderRightPadding, tabletHeaderTopPadding, tabletVerticalHeaderInnerBottomPadding, tabletVerticalHeaderInnerLeftPadding, tabletVerticalHeaderInnerRightPadding, tabletVerticalHeaderInnerTopPadding, topHeaderMenuBackground, topHeaderSearchButtonBorderColor, topHeaderSearchButtonColor, topHeaderSearchButtonHoverColor, transparentHeaderBg, verticalHeaderCollapseWidth, verticalHeaderHamburgerColor, verticalHeaderInnerBottomPadding, verticalHeaderInnerLeftPadding, verticalHeaderInnerRightPadding, verticalHeaderInnerTopPadding, verticalHeaderMenuItemsBorderColor, verticalHeaderMenuItemsPadding, verticalHeaderSearchBg, verticalHeaderSearchBorderColor, verticalHeaderSearchBorderRadius, verticalHeaderSearchBorderRadiusUnit, verticalHeaderSearchBorderWidth, verticalHeaderSearchBorderWidthUnit, verticalHeaderSearchBtnColor, verticalHeaderSearchBtnHoverColor, verticalHeaderSearchColor, verticalHeaderSearchFocusBorderColor, verticalHeaderSearchHoverBorderColor, verticalHeaderSubMenuBg, verticalHeaderSubMenuLinksBg, verticalHeaderSubMenuLinksHoverBg, verticalHeaderSubMenuLinksHoverColor, verticalHeaderSubMenuSubMenuLinksColor, verticalHeaderWidth, vhWidthMinus V
	_ = fullScreenHeaderMenuHamburgerIconHeightUnit
	_ = fullScreenHeaderMenuHamburgerIconWidthUnit
	_ = menuItemsPaddingUnit
	headerStyle = S(oceanwpHeaderStyle())
	mobileStyle = S(oceanwpMobileMenuStyle())
	// Global vars
	headerHeight = mod("ocean_header_height", I(74))
	headerHeightUnit = mod("ocean_header_height_unit", S("px"))
	headerTopPadding = mod("ocean_header_top_padding", I(0))
	headerRightPadding = mod("ocean_header_right_padding", I(0))
	headerBottomPadding = mod("ocean_header_bottom_padding", I(0))
	headerLeftPadding = mod("ocean_header_left_padding", I(0))
	tabletHeaderTopPadding = mod("ocean_header_tablet_top_padding", false)
	tabletHeaderRightPadding = mod("ocean_header_tablet_right_padding", false)
	tabletHeaderBottomPadding = mod("ocean_header_tablet_bottom_padding", false)
	tabletHeaderLeftPadding = mod("ocean_header_tablet_left_padding", false)
	mobileHeaderTopPadding = mod("ocean_header_mobile_top_padding", false)
	mobileHeaderRightPadding = mod("ocean_header_mobile_right_padding", false)
	mobileHeaderBottomPadding = mod("ocean_header_mobile_bottom_padding", false)
	mobileHeaderLeftPadding = mod("ocean_header_mobile_left_padding", false)
	fullScreenHeaderMenuHamburgerIconWidth = mod("ocean_full_screen_header_hamburger_icon_width", I(23))
	fullScreenHeaderMenuHamburgerIconWidthUnit = mod("ocean_full_screen_header_hamburger_icon_width_unit", S("px"))
	fullScreenHeaderMenuHamburgerIconHeight = mod("ocean_full_screen_header_hamburger_icon_height", I(2))
	fullScreenHeaderMenuHamburgerIconHeightUnit = mod("ocean_full_screen_header_hamburger_icon_height_unit", S("px"))
	fullScreenHeaderMenuHamburgerIconGap = mod("ocean_full_screen_header_hamburger_icon_gap", I(8))
	fullScreenHeaderMenuHamburgerIconGapUnit = mod("ocean_full_screen_header_hamburger_icon_gap_unit", S("px"))
	mediumHeaderTopHeaderTopPadding = mod("ocean_medium_header_top_header_top_padding", I(30))
	mediumHeaderTopHeaderRightPadding = mod("ocean_medium_header_top_header_right_padding", false)
	mediumHeaderTopHeaderBottomPadding = mod("ocean_medium_header_top_header_bottom_padding", I(30))
	mediumHeaderTopHeaderLeftPadding = mod("ocean_medium_header_top_header_left_padding", false)
	mediumHeaderTopHeaderTabletTopPadding = mod("ocean_medium_header_top_header_tablet_top_padding", false)
	mediumHeaderTopHeaderTabletRightPadding = mod("ocean_medium_header_top_header_tablet_right_padding", false)
	mediumHeaderTopHeaderTabletBottomPadding = mod("ocean_medium_header_top_header_tablet_bottom_padding", false)
	mediumHeaderTopHeaderTabletLeftPadding = mod("ocean_medium_header_top_header_tablet_left_padding", false)
	mediumHeaderTopHeaderMobileTopPadding = mod("ocean_medium_header_top_header_mobile_top_padding", false)
	mediumHeaderTopHeaderMobileRightPadding = mod("ocean_medium_header_top_header_mobile_right_padding", false)
	mediumHeaderTopHeaderMobileBottomPadding = mod("ocean_medium_header_top_header_mobile_bottom_padding", false)
	mediumHeaderTopHeaderMobileLeftPadding = mod("ocean_medium_header_top_header_mobile_left_padding", false)
	mediumHeaderMenuHeight = mod("ocean_medium_header_menu_height", I(60))
	mediumHeaderMenuHeightUnit = mod("ocean_medium_header_menu_height_unit", S("px"))
	mediumHeaderMenuItemsRightPadding = mod("ocean_medium_header_menu_items_right_padding", I(22))
	mediumHeaderMenuItemsLeftPadding = mod("ocean_medium_header_menu_items_left_padding", I(22))
	mediumHeaderMenuItemsTabletRightPadding = mod("ocean_medium_header_menu_items_tablet_right_padding", false)
	mediumHeaderMenuItemsTabletLeftPadding = mod("ocean_medium_header_menu_items_tablet_left_padding", false)
	mediumHeaderMenuItemsMobileRightPadding = mod("ocean_medium_header_menu_items_mobile_right_padding", false)
	mediumHeaderMenuItemsMobileLeftPadding = mod("ocean_medium_header_menu_items_mobile_left_padding", false)
	verticalHeaderCollapseWidth = mod("ocean_vertical_header_collapse_width", I(1280))
	verticalHeaderWidth = mod("ocean_vertical_header_width", I(300))
	verticalHeaderInnerTopPadding = mod("ocean_vertical_header_inner_top_padding", I(30))
	verticalHeaderInnerRightPadding = mod("ocean_vertical_header_inner_right_padding", I(30))
	verticalHeaderInnerBottomPadding = mod("ocean_vertical_header_inner_bottom_padding", I(30))
	verticalHeaderInnerLeftPadding = mod("ocean_vertical_header_inner_left_padding", I(30))
	tabletVerticalHeaderInnerTopPadding = mod("ocean_vertical_header_inner_tablet_top_padding", false)
	tabletVerticalHeaderInnerRightPadding = mod("ocean_vertical_header_inner_tablet_right_padding", false)
	tabletVerticalHeaderInnerBottomPadding = mod("ocean_vertical_header_inner_tablet_bottom_padding", false)
	tabletVerticalHeaderInnerLeftPadding = mod("ocean_vertical_header_inner_tablet_left_padding", false)
	mobileVerticalHeaderInnerTopPadding = mod("ocean_vertical_header_inner_mobile_top_padding", false)
	mobileVerticalHeaderInnerRightPadding = mod("ocean_vertical_header_inner_mobile_right_padding", false)
	mobileVerticalHeaderInnerBottomPadding = mod("ocean_vertical_header_inner_mobile_bottom_padding", false)
	mobileVerticalHeaderInnerLeftPadding = mod("ocean_vertical_header_inner_mobile_left_padding", false)
	verticalHeaderMenuItemsPadding = mod("ocean_vertical_header_menu_items_padding", I(17))
	verticalHeaderSearchBorderWidth = mod("ocean_vertical_header_search_border_width", false)
	verticalHeaderSearchBorderWidthUnit = mod("ocean_vertical_header_search_border_width_unit", S("px"))
	verticalHeaderSearchBorderRadius = mod("ocean_vertical_header_search_border_radius", false)
	verticalHeaderSearchBorderRadiusUnit = mod("ocean_vertical_header_search_border_radius_unit", S("px"))
	headerBackground = mod("ocean_header_background", S("#ffffff"))
	headerBorderBottom = mod("ocean_header_border_bottom", S("#f1f1f1"))
	transparentHeaderBg = mod("ocean_transparent_header_bg", false)
	topHeaderMenuBackground = mod("ocean_top_header_menu_background", S("#ffffff"))
	topHeaderSearchButtonBorderColor = mod("ocean_top_header_search_button_border_color", S("#f1f1f1"))
	topHeaderSearchButtonColor = mod("ocean_top_header_search_button_color", S("#333333"))
	topHeaderSearchButtonHoverColor = mod("ocean_top_header_search_button_hover_color", S("#13aff0"))
	mediumHeaderTopHeaderBg = mod("ocean_medium_header_top_header_bg", S("#ffffff"))
	mediumHeaderMenuBg = mod("ocean_medium_header_menu_bg", S("#f9f9f9"))
	mediumHeaderSearchBg = mod("ocean_medium_header_search_bg", S("#f5f5f5"))
	mediumHeaderSearchColor = mod("ocean_medium_header_search_color", S("#333333"))
	mediumHeaderSearchPlaceholderColor = mod("ocean_medium_header_search_placeholder_color", S("#333333"))
	mediumHeaderSearchButtonColor = mod("ocean_medium_header_search_button_color", S("#333333"))
	mediumHeaderSearchButtonHoverColor = mod("ocean_medium_header_search_button_hover_color", S("#13aff0"))
	fullScreenHeaderMenuBarColor = mod("ocean_full_screen_header_menu_bar_color", S("#333333"))
	fullScreenHeaderMenuBarCloseColor = mod("ocean_full_screen_header_menu_bar_close_color", S("#ffffff"))
	fullScreenHeaderBg = mod("ocean_full_screen_header_bg", S("rgba(0,0,0,0.9)"))
	fullScreenHeaderLinksBgColor = mod("ocean_full_screen_header_links_bg_color", false)
	fullScreenHeaderLinksHoverBgColor = mod("ocean_full_screen_header_links_hover_bg_color", false)
	fullScreenHeaderLinksColor = mod("ocean_full_screen_header_links_color", S("#ffffff"))
	fullScreenHeaderLinksHoverColor = mod("ocean_full_screen_header_links_hover_color", S("#929292"))
	fullScreenHeaderSearchColor = mod("ocean_full_screen_header_search_color", S("#ffffff"))
	fullScreenHeaderSearchDashedBg = mod("ocean_full_screen_header_search_dashed_bg", S("#ffffff"))
	fullScreenHeaderSearchBorderColor = mod("ocean_full_screen_header_search_border_color", S("#666666"))
	fullScreenHeaderSearchHoverBorderColor = mod("ocean_full_screen_header_search_hover_border_color", S("#ffffff"))
	fullScreenHeaderSearchFocusBorderColor = mod("ocean_full_screen_header_search_focus_border_color", S("#ffffff"))
	verticalHeaderMenuItemsBorderColor = mod("ocean_vertical_header_menu_items_border_color", S("rgba(0,0,0,0.05)"))
	verticalHeaderSubMenuBg = mod("ocean_vertical_header_sub_menu_bg", S("rgba(0,0,0,0.03)"))
	verticalHeaderSubMenuSubMenuLinksColor = mod("ocean_vertical_header_sub_menu_links_color", S("#333333"))
	verticalHeaderSubMenuLinksHoverColor = mod("ocean_vertical_header_sub_menu_links_hover_color", S("#555555"))
	verticalHeaderSubMenuLinksBg = mod("ocean_vertical_header_sub_menu_links_bg", false)
	verticalHeaderSubMenuLinksHoverBg = mod("ocean_vertical_header_sub_menu_links_hover_bg", S("#f8f8f8"))
	verticalHeaderSearchBorderWidth = mod("ocean_vertical_header_search_border_width", false)
	verticalHeaderSearchBorderRadius = mod("ocean_vertical_header_search_border_radius", false)
	verticalHeaderSearchBg = mod("ocean_vertical_header_search_bg", S("rgba(0,0,0,0.03)"))
	verticalHeaderSearchColor = mod("ocean_vertical_header_search_color", S("#333333"))
	verticalHeaderSearchBtnColor = mod("ocean_vertical_header_search_btn_color", S("#777777"))
	verticalHeaderSearchBorderColor = mod("ocean_vertical_header_search_border_color", S("rgba(0,0,0,0.04)"))
	verticalHeaderSearchHoverBorderColor = mod("ocean_vertical_header_search_hover_border_color", false)
	verticalHeaderSearchFocusBorderColor = mod("ocean_vertical_header_search_focus_border_color", false)
	verticalHeaderSearchBtnHoverColor = mod("ocean_vertical_header_search_btn_hover_color", S("#333333"))
	verticalHeaderHamburgerColor = mod("ocean_vertical_header_hamburger_color", S("#000000"))
	headerImageOverlayColor = mod("ocean_header_image_overlay_color", S("rgba(0,0,0,0.5)"))
	logoMaxWidth = mod("ocean_logo_max_width", false)
	logoMaxWidthTablet = mod("ocean_logo_max_width_tablet", false)
	logoMaxWidthMobile = mod("ocean_logo_max_width_mobile", false)
	logoMaxWidthUnit = mod("ocean_logo_max_width_unit", S("px"))
	logoMaxHeight = mod("ocean_logo_max_height", false)
	logoMaxHeightTablet = mod("ocean_logo_max_height_tablet", false)
	logoMaxHeightMobile = mod("ocean_logo_max_height_mobile", false)
	logoMaxHeightUnit = mod("ocean_logo_max_height_unit", S("px"))
	logoColor = mod("ocean_logo_color", S("#333333"))
	logoHoverColor = mod("ocean_logo_hover_color", S("#13aff0"))
	linksEffectBlueColor = mod("ocean_menu_links_effect_blue_color", S("#13aff0"))
	linksEffectDarkColor = mod("ocean_menu_links_effect_dark_color", S("rgba(0,0,0,0.1)"))
	menuItemsPadding = mod("ocean_menu_items_padding", I(15))
	menuItemsPaddingUnit = mod("ocean_menu_items_padding_unit", S("px"))
	menuLinkColor = mod("ocean_menu_link_color", S("#555555"))
	menuLinkColorHover = mod("ocean_menu_link_color_hover", S("#13aff0"))
	menuLinkColorActive = mod("ocean_menu_link_color_active", S("#555555"))
	menuLinkBackground = mod("ocean_menu_link_background", false)
	menuLinkHoverBackground = mod("ocean_menu_link_hover_background", false)
	menuLinkActiveBackground = mod("ocean_menu_link_active_background", false)
	dropdownWidth = mod("ocean_dropdown_width", I(180))
	dropdownWidthUnit = mod("ocean_dropdown_width_unit", S("px"))
	dropdownCategoryTitleBg = mod("ocean_dropdown_category_title_bg", S("#f8f8f8"))
	dropdownCategoryTitleColor = mod("ocean_dropdown_category_title_color", S("#222222"))
	dropdownCategoryLinksColor = mod("ocean_dropdown_category_links_color", S("#555555"))
	dropdownCategoryLinksHoverColor = mod("ocean_dropdown_category_links_hover_color", S("#333333"))
	dropdownCategoryDateColor = mod("ocean_dropdown_category_date_color", S("#bbbbbb"))
	dropdownMenuBackground = mod("ocean_dropdown_menu_background", S("#ffffff"))
	dropdownMenuTopBorder = mod("ocean_dropdown_menu_top_border", S("#13aff0"))
	dropdownMenuBorders = mod("ocean_dropdown_menu_borders", S("#f1f1f1"))
	dropdownMenuLinkColor = mod("ocean_dropdown_menu_link_color", S("#333333"))
	dropdownMenuLinkColorHover = mod("ocean_dropdown_menu_link_color_hover", S("#555555"))
	dropdownMenuLinkHoverBg = mod("ocean_dropdown_menu_link_hover_bg", S("#f8f8f8"))
	dropdownMenuLinkColorActive = mod("ocean_dropdown_menu_link_color_active", false)
	dropdownMenuLinkBgActive = mod("ocean_dropdown_menu_link_bg_active", false)
	searchDropdownInputBg = mod("ocean_search_dropdown_input_background", false)
	searchDropdownInputColor = mod("ocean_search_dropdown_input_color", S("#333333"))
	searchDropdownInputBorder = mod("ocean_search_dropdown_input_border", S("#dddddd"))
	searchDropdownInputBorderFocus = mod("ocean_search_dropdown_input_border_focus", S("#bbbbbb"))
	searchOverlayBg = mod("ocean_search_overlay_bg", S("rgba(0,0,0,0.9)"))
	searchOverlayInputColor = mod("ocean_search_overlay_input_color", S("#ffffff"))
	searchOverlayPlaceholderColor = mod("ocean_search_overlay_placeholder_color", S("#ffffff"))
	searchOverlayInputDashedBg = mod("ocean_search_overlay_input_dashed_bg", S("#ffffff"))
	searchOverlayInputBorder = mod("ocean_search_overlay_input_border_color", S("#444444"))
	searchOverlayInputBorderHover = mod("ocean_search_overlay_input_hover_border_color", S("#777777"))
	searchOverlayInputBorderFocus = mod("ocean_search_overlay_input_focus_border_color", S("#ffffff"))
	searchOverlayCloseButtonColor = mod("ocean_search_overlay_close_button_color", S("#ffffff"))
	menuSocialFontSize = mod("ocean_menu_social_font_size", false)
	menuSocialTabletFontSize = mod("ocean_menu_social_tablet_font_size", false)
	menuSocialMobileFontSize = mod("ocean_menu_social_mobile_font_size", false)
	menuSocialFontSizeUnit = mod("ocean_menu_social_font_size_unit", S("px"))
	menuSocialBorderRadius = mod("ocean_menu_social_border_radius", false)
	menuSocialRightMargin = mod("ocean_menu_social_right_margin", false)
	menuSocialLeftMargin = mod("ocean_menu_social_left_margin", false)
	menuSocialTabletRightMargin = mod("ocean_menu_social_tablet_right_margin", false)
	menuSocialTabletLeftMargin = mod("ocean_menu_social_tablet_left_margin", false)
	menuSocialMobileRightMargin = mod("ocean_menu_social_mobile_right_margin", false)
	menuSocialMobileLeftMargin = mod("ocean_menu_social_mobile_left_margin", false)
	menuSocialTopPadding = mod("ocean_menu_social_top_padding", false)
	menuSocialRightPadding = mod("ocean_menu_social_right_padding", false)
	menuSocialBottomPadding = mod("ocean_menu_social_bottom_padding", false)
	menuSocialLeftPadding = mod("ocean_menu_social_left_padding", false)
	menuSocialTabletTopPadding = mod("ocean_menu_social_tablet_top_padding", false)
	menuSocialTabletRightPadding = mod("ocean_menu_social_tablet_right_padding", false)
	menuSocialTabletBottomPadding = mod("ocean_menu_social_tablet_bottom_padding", false)
	menuSocialTabletLeftPadding = mod("ocean_menu_social_tablet_left_padding", false)
	menuSocialMobileTopPadding = mod("ocean_menu_social_mobile_top_padding", false)
	menuSocialMobileRightPadding = mod("ocean_menu_social_mobile_right_padding", false)
	menuSocialMobileBottomPadding = mod("ocean_menu_social_mobile_bottom_padding", false)
	menuSocialMobileLeftPadding = mod("ocean_menu_social_mobile_left_padding", false)
	menuSocialLinksBg = mod("ocean_menu_social_links_bg", false)
	menuSocialHoverLinksBg = mod("ocean_menu_social_hover_links_bg", false)
	menuSocialLinksColor = mod("ocean_menu_social_links_color", false)
	menuSocialHoverLinksColor = mod("ocean_menu_social_hover_links_color", false)
	mobileMenuBreakpoint = mod("ocean_mobile_menu_breakpoints", S("959"))
	mobileMenuCustomBreakpoint = mod("ocean_mobile_menu_custom_breakpoint", false)
	mobileHeaderHeight = mod("ocean_mobile_header_height", false)
	responsiveLogoHeight = mod("ocean_responsive_logo_height", false)
	dropdownMobileMenuMaxHeight = mod("ocean_dropdown_mobile_menu_max_height", I(400))
	mobileMenuOpenHamburgerColor = mod("ocean_mobile_menu_open_hamburger_color", S("#000000"))
	mobileMenuSidrCloseButtonBg = mod("ocean_mobile_menu_sidr_close_button_background", S("#f8f8f8"))
	mobileMenuSidrBackground = mod("ocean_mobile_menu_sidr_background", S("#ffffff"))
	fullScreenMobileMenuBg = mod("ocean_full_screen_mobile_menu_bg", S("rgba(0,0,0,0.9)"))
	fullScreenMobileMenuLinksBg = mod("ocean_full_screen_mobile_menu_links_bg", false)
	fullScreenMobileMenuLinksHoverBg = mod("ocean_full_screen_mobile_menu_links_hover_bg", false)
	mobileMenuSidrBorders = mod("ocean_mobile_menu_sidr_borders", S("rgba(0,0,0,0.035)"))
	mobileMenuLinks = mod("ocean_mobile_menu_links", S("#555555"))
	mobileMenuLinksHover = mod("ocean_mobile_menu_links_hover", S("#13aff0"))
	mobileMenuSidrDropdownsBg = mod("ocean_mobile_menu_sidr_dropdowns_background", S("rgba(0,0,0,0.02)"))
	mobileMenuSidrSearchBg = mod("ocean_mobile_menu_sidr_search_bg", false)
	mobileMenuSidrSearchColor = mod("ocean_mobile_menu_sidr_search_color", S("#333333"))
	mobileMenuSidrSearchBorderColor = mod("ocean_mobile_menu_sidr_search_border_color", S("#dddddd"))
	mobileMenuSidrSearchBorderColorFocus = mod("ocean_mobile_menu_sidr_search_border_color_focus", S("#bbbbbb"))
	fullScreenMobileMenuSearchBorderColorHover = mod("ocean_full_screen_mobile_menu_search_border_color_hover", S("#ffffff"))
	mobileMenuSidrSearchButtonColor = mod("ocean_mobile_menu_sidr_search_button_color", S("#555555"))
	mobileMenuSidrSearchButtonHoverColor = mod("ocean_mobile_menu_sidr_search_button_hover_color", S("#222222"))
	// Filters to altering settings via the metabox.
	logoMaxWidth = applyFilters("ocean_logo_max_width", logoMaxWidth)
	logoMaxWidthTablet = applyFilters("ocean_logo_max_width_tablet", logoMaxWidthTablet)
	logoMaxWidthMobile = applyFilters("ocean_logo_max_width_mobile", logoMaxWidthMobile)
	logoMaxHeight = applyFilters("ocean_logo_max_height", logoMaxHeight)
	logoMaxHeightTablet = applyFilters("ocean_logo_max_height_tablet", logoMaxHeightTablet)
	logoMaxHeightMobile = applyFilters("ocean_logo_max_height_mobile", logoMaxHeightMobile)
	menuLinkColor = applyFilters("ocean_menu_link_color", menuLinkColor)
	menuLinkColorHover = applyFilters("ocean_menu_link_color_hover", menuLinkColorHover)
	menuLinkColorActive = applyFilters("ocean_menu_link_color_active", menuLinkColorActive)
	menuLinkBackground = applyFilters("ocean_menu_link_background", menuLinkBackground)
	menuLinkHoverBackground = applyFilters("ocean_menu_link_hover_background", menuLinkHoverBackground)
	menuLinkActiveBackground = applyFilters("ocean_menu_link_active_background", menuLinkActiveBackground)
	menuSocialLinksBg = applyFilters("ocean_menu_social_links_bg", menuSocialLinksBg)
	menuSocialHoverLinksBg = applyFilters("ocean_menu_social_hover_links_bg", menuSocialHoverLinksBg)
	menuSocialLinksColor = applyFilters("ocean_menu_social_links_color", menuSocialLinksColor)
	menuSocialHoverLinksColor = applyFilters("ocean_menu_social_hover_links_color", menuSocialHoverLinksColor)
	css = S("")
	// Add mobile header height
	if !Loose(S("top"), headerStyle) && !Loose(S("medium"), headerStyle) && !Empty(mobileHeaderHeight) {
		if !Loose(S("custom"), headerStyle) {
			css = cat(css, cat(S("@media only screen and (max-width: 959px) {body.default-breakpoint #site-logo #site-logo-inner{height:"), mobileHeaderHeight, S("px;}}")))
		}
		css = cat(css, cat(S("@media only screen and (max-width: 959px) {body.default-breakpoint .oceanwp-mobile-menu-icon a,body.default-breakpoint .oceanwp-mobile-menu-icon>button,.mobile-menu-close{line-height:"), mobileHeaderHeight, S("px;}}")))
	}
	// Header height.
	if !Same(S("top"), headerStyle) && !Same(S("medium"), headerStyle) && !Empty(headerHeight) && !Same(I(74), headerHeight) {
		if !Same(S("custom"), headerStyle) {
			css = cat(css, cat(S("#site-logo #site-logo-inner,.oceanwp-social-menu .social-menu-inner,#site-header.full_screen-header .menu-bar-inner,.after-header-content .after-header-content-inner{height:"), headerHeight, headerHeightUnit, S(";}")))
		}
		css = cat(css, cat(S("#site-navigation-wrap .dropdown-menu > li > a,#site-navigation-wrap .dropdown-menu > li > button.site-search-toggle,#site-navigation-wrap .dropdown-menu > li > span.opl-logout-link, .oceanwp-mobile-menu-icon a,.oceanwp-mobile-menu-icon>button,.mobile-menu-close,.after-header-content-inner > a{line-height:"), headerHeight, headerHeightUnit, S(";}")))
	}
	if Same(B(false), B(Same(S("medium"), headerStyle) || Same(S("vertical"), headerStyle))) {
		// Header padding
		if ((headerTopPadding.K != Null && !Loose(I(0), headerTopPadding) && !Loose(S(""), headerTopPadding) || headerRightPadding.K != Null && !Loose(I(0), headerRightPadding) && !Loose(S(""), headerRightPadding)) || headerBottomPadding.K != Null && !Loose(I(0), headerBottomPadding) && !Loose(S(""), headerBottomPadding)) || headerLeftPadding.K != Null && !Loose(I(0), headerLeftPadding) && !Loose(S(""), headerLeftPadding) {
			css = cat(css, cat(S("#site-header-inner{padding:"), S(oceanwpSpacingCSS(headerTopPadding, headerRightPadding, headerBottomPadding, headerLeftPadding)), S("}")))
		}
		// Tablet header padding
		if ((tabletHeaderTopPadding.K != Null && !Loose(S(""), tabletHeaderTopPadding) || tabletHeaderRightPadding.K != Null && !Loose(S(""), tabletHeaderRightPadding)) || tabletHeaderBottomPadding.K != Null && !Loose(S(""), tabletHeaderBottomPadding)) || tabletHeaderLeftPadding.K != Null && !Loose(S(""), tabletHeaderLeftPadding) {
			css = cat(css, cat(S("@media (max-width: 768px){#site-header-inner{padding:"), S(oceanwpSpacingCSS(tabletHeaderTopPadding, tabletHeaderRightPadding, tabletHeaderBottomPadding, tabletHeaderLeftPadding)), S("}}")))
		}
		// Mobile header padding
		if ((mobileHeaderTopPadding.K != Null && !Loose(S(""), mobileHeaderTopPadding) || mobileHeaderRightPadding.K != Null && !Loose(S(""), mobileHeaderRightPadding)) || mobileHeaderBottomPadding.K != Null && !Loose(S(""), mobileHeaderBottomPadding)) || mobileHeaderLeftPadding.K != Null && !Loose(S(""), mobileHeaderLeftPadding) {
			css = cat(css, cat(S("@media (max-width: 480px){#site-header-inner{padding:"), S(oceanwpSpacingCSS(mobileHeaderTopPadding, mobileHeaderRightPadding, mobileHeaderBottomPadding, mobileHeaderLeftPadding)), S("}}")))
		}
	}
	// Full Screen header style
	if Loose(S("full_screen"), headerStyle) {
		if !Empty(fullScreenHeaderMenuHamburgerIconWidth) && !Loose(S("23"), fullScreenHeaderMenuHamburgerIconWidth) {
			css = cat(css, cat(S("#site-header.full_screen-header .menu-bar .ham,#site-header.full_screen-header .menu-bar .ham:before,#site-header.full_screen-header .menu-bar .ham:after{width:"), fullScreenHeaderMenuHamburgerIconWidth, S("px;}")))
		}
		if !Empty(fullScreenHeaderMenuHamburgerIconHeight) && !Loose(S("2"), fullScreenHeaderMenuHamburgerIconHeight) {
			css = cat(css, cat(S("#site-header.full_screen-header .menu-bar .ham,#site-header.full_screen-header .menu-bar .ham:before,#site-header.full_screen-header .menu-bar .ham:after{height:"), fullScreenHeaderMenuHamburgerIconHeight, S("px;}")))
		}
		if !Empty(fullScreenHeaderMenuHamburgerIconGap) && !Loose(S("8"), fullScreenHeaderMenuHamburgerIconGap) {
			css = cat(css, cat(S("#site-header.full_screen-header .menu-bar .ham:before{top: -"), fullScreenHeaderMenuHamburgerIconGap, fullScreenHeaderMenuHamburgerIconGapUnit, S(";}")))
			css = cat(css, cat(S("#site-header.full_screen-header .menu-bar .ham:after{top: "), fullScreenHeaderMenuHamburgerIconGap, fullScreenHeaderMenuHamburgerIconGapUnit, S(";}")))
			css = cat(css, cat(S("#site-header.full_screen-header .menu-bar.exit .ham:before{transform: translateY("), fullScreenHeaderMenuHamburgerIconGap, fullScreenHeaderMenuHamburgerIconGapUnit, S(") rotateZ(-45deg);}")))
			css = cat(css, cat(S("#site-header.full_screen-header .menu-bar.exit .ham:after{transform: translateY(-"), fullScreenHeaderMenuHamburgerIconGap, fullScreenHeaderMenuHamburgerIconGapUnit, S(") rotateZ(45deg);}")))
		}
		// Menu bar color
		if !Empty(fullScreenHeaderMenuBarColor) && !Loose(S("#333333"), fullScreenHeaderMenuBarColor) {
			css = cat(css, cat(S("#site-header.full_screen-header .menu-bar .ham,#site-header.full_screen-header .menu-bar .ham:before,#site-header.full_screen-header .menu-bar .ham:after{background-color:"), fullScreenHeaderMenuBarColor, S(";}")))
		}
		// Menu bar close color
		if !Empty(fullScreenHeaderMenuBarCloseColor) && !Loose(S("#ffffff"), fullScreenHeaderMenuBarCloseColor) {
			css = cat(css, cat(S("#site-header.full_screen-header .menu-bar.exit .ham:before,#site-header.full_screen-header .menu-bar.exit .ham:after{background-color:"), fullScreenHeaderMenuBarCloseColor, S(";}")))
		}
		// Background color
		if !Empty(fullScreenHeaderBg) && !Loose(S("rgba(0,0,0,0.9)"), fullScreenHeaderBg) {
			css = cat(css, cat(S("#site-header.full_screen-header #full-screen-menu{background-color:"), fullScreenHeaderBg, S(";}")))
		}
		// Links background color
		if !Empty(fullScreenHeaderLinksBgColor) {
			css = cat(css, cat(S("#site-header.full_screen-header .fs-dropdown-menu li a{background-color:"), fullScreenHeaderLinksBgColor, S(";}")))
		}
		// Links hover background color
		if !Empty(fullScreenHeaderLinksHoverBgColor) {
			css = cat(css, cat(S("#site-header.full_screen-header .fs-dropdown-menu li a:hover{background-color:"), fullScreenHeaderLinksHoverBgColor, S(";}")))
		}
		// Links color
		if !Empty(fullScreenHeaderLinksColor) && !Loose(S("#ffffff"), fullScreenHeaderLinksColor) {
			css = cat(css, cat(S("#site-header.full_screen-header .fs-dropdown-menu li a{color:"), fullScreenHeaderLinksColor, S(";}")))
		}
		// Links hover color
		if !Empty(fullScreenHeaderLinksHoverColor) && !Loose(S("#929292"), fullScreenHeaderLinksHoverColor) {
			css = cat(css, cat(S("#site-header.full_screen-header .fs-dropdown-menu li a:hover{color:"), fullScreenHeaderLinksHoverColor, S(";}")))
		}
		// Search color
		if !Empty(fullScreenHeaderSearchColor) && !Loose(S("#ffffff"), fullScreenHeaderSearchColor) {
			css = cat(css, cat(S("#site-header.full_screen-header .fs-dropdown-menu>li.search-toggle-li input,#site-header.full_screen-header .fs-dropdown-menu>li.search-toggle-li .search-text{color:"), fullScreenHeaderSearchColor, S(";}")))
		}
		// Search dashed background color
		if !Empty(fullScreenHeaderSearchDashedBg) && !Loose(S("#ffffff"), fullScreenHeaderSearchDashedBg) {
			css = cat(css, cat(S("#site-header.full_screen-header .fs-dropdown-menu>li.search-toggle-li .search-text i{background-color:"), fullScreenHeaderSearchDashedBg, S(";}")))
		}
		// Search border color
		if !Empty(fullScreenHeaderSearchBorderColor) && !Loose(S("#666666"), fullScreenHeaderSearchBorderColor) {
			css = cat(css, cat(S("#site-header.full_screen-header .fs-dropdown-menu>li.search-toggle-li input{border-color:"), fullScreenHeaderSearchBorderColor, S(";}")))
		}
		// Search hover border color
		if !Empty(fullScreenHeaderSearchHoverBorderColor) && !Loose(S("#ffffff"), fullScreenHeaderSearchHoverBorderColor) {
			css = cat(css, cat(S("#site-header.full_screen-header .fs-dropdown-menu>li.search-toggle-li input:hover{border-color:"), fullScreenHeaderSearchHoverBorderColor, S(";}")))
		}
		// Search focus border color
		if !Empty(fullScreenHeaderSearchFocusBorderColor) && !Loose(S("#ffffff"), fullScreenHeaderSearchFocusBorderColor) {
			css = cat(css, cat(S("#site-header.full_screen-header .fs-dropdown-menu>li.search-toggle-li input:focus{border-color:"), fullScreenHeaderSearchFocusBorderColor, S(";}")))
		}
	}
	// Medium header style
	if Loose(S("medium"), headerStyle) {
		// Top header padding
		if ((mediumHeaderTopHeaderTopPadding.K != Null && !Loose(I(30), mediumHeaderTopHeaderTopPadding) && !Loose(S(""), mediumHeaderTopHeaderTopPadding) || mediumHeaderTopHeaderBottomPadding.K != Null && !Loose(I(30), mediumHeaderTopHeaderBottomPadding) && !Loose(S(""), mediumHeaderTopHeaderBottomPadding)) || mediumHeaderTopHeaderRightPadding.K != Null && !Loose(S(""), mediumHeaderTopHeaderRightPadding)) || mediumHeaderTopHeaderLeftPadding.K != Null && !Loose(S(""), mediumHeaderTopHeaderLeftPadding) {
			css = cat(css, cat(S("#site-header.medium-header .top-header-wrap{padding:"), S(oceanwpSpacingCSS(mediumHeaderTopHeaderTopPadding, mediumHeaderTopHeaderRightPadding, mediumHeaderTopHeaderBottomPadding, mediumHeaderTopHeaderLeftPadding)), S("}")))
		}
		if ((mediumHeaderTopHeaderTabletTopPadding.K != Null && !Loose(S(""), mediumHeaderTopHeaderTabletTopPadding) || mediumHeaderTopHeaderTabletBottomPadding.K != Null && !Loose(S(""), mediumHeaderTopHeaderTabletBottomPadding)) || mediumHeaderTopHeaderTabletRightPadding.K != Null && !Loose(S(""), mediumHeaderTopHeaderTabletRightPadding)) || mediumHeaderTopHeaderTabletLeftPadding.K != Null && !Loose(S(""), mediumHeaderTopHeaderTabletLeftPadding) {
			css = cat(css, cat(S("@media (max-width: 768px){#site-header.medium-header .top-header-wrap{padding:"), S(oceanwpSpacingCSS(mediumHeaderTopHeaderTabletTopPadding, mediumHeaderTopHeaderTabletRightPadding, mediumHeaderTopHeaderTabletBottomPadding, mediumHeaderTopHeaderTabletLeftPadding)), S("}}")))
		}
		if ((mediumHeaderTopHeaderMobileTopPadding.K != Null && !Loose(S(""), mediumHeaderTopHeaderMobileTopPadding) || mediumHeaderTopHeaderMobileBottomPadding.K != Null && !Loose(S(""), mediumHeaderTopHeaderMobileBottomPadding)) || mediumHeaderTopHeaderMobileRightPadding.K != Null && !Loose(S(""), mediumHeaderTopHeaderMobileRightPadding)) || mediumHeaderTopHeaderMobileLeftPadding.K != Null && !Loose(S(""), mediumHeaderTopHeaderMobileLeftPadding) {
			css = cat(css, cat(S("@media (max-width: 480px){#site-header.medium-header .top-header-wrap{padding:"), S(oceanwpSpacingCSS(mediumHeaderTopHeaderMobileTopPadding, mediumHeaderTopHeaderMobileRightPadding, mediumHeaderTopHeaderMobileBottomPadding, mediumHeaderTopHeaderMobileLeftPadding)), S("}}")))
		}
		// Add height menu for medium header style
		if !Empty(mediumHeaderMenuHeight) && !Loose(I(60), mediumHeaderMenuHeight) {
			css = cat(css, cat(S("#site-header.medium-header #site-navigation-wrap .dropdown-menu > li > a,#site-header.medium-header #site-navigation-wrap .dropdown-menu > li > button.site-search-toggle,#site-header.medium-header .oceanwp-mobile-menu-icon a,#site-header.medium-header .oceanwp-mobile-menu-icon>button{line-height:"), mediumHeaderMenuHeight, mediumHeaderMenuHeightUnit, S(";}")))
		}
		// Header padding
		if mediumHeaderMenuItemsRightPadding.K != Null && !Loose(I(22), mediumHeaderMenuItemsRightPadding) && !Loose(S(""), mediumHeaderMenuItemsRightPadding) || mediumHeaderMenuItemsLeftPadding.K != Null && !Loose(I(22), mediumHeaderMenuItemsLeftPadding) && !Loose(S(""), mediumHeaderMenuItemsLeftPadding) {
			css = cat(css, cat(S("#site-header.medium-header #site-navigation-wrap .dropdown-menu > li > a,#site-header.medium-header #site-navigation-wrap .dropdown-menu > li > button.site-search-toggle{padding:"), S(oceanwpSpacingCSS(S(""), mediumHeaderMenuItemsRightPadding, S(""), mediumHeaderMenuItemsLeftPadding)), S("}")))
		}
		// Tablet header padding
		if mediumHeaderMenuItemsTabletRightPadding.K != Null && !Loose(S(""), mediumHeaderMenuItemsTabletRightPadding) || mediumHeaderMenuItemsTabletLeftPadding.K != Null && !Loose(S(""), mediumHeaderMenuItemsTabletLeftPadding) {
			css = cat(css, cat(S("@media (max-width: 768px){#site-header.medium-header #site-navigation-wrap .dropdown-menu > li > a,#site-header.medium-header #site-navigation-wrap .dropdown-menu > li > button.site-search-toggle,#site-header.medium-header .oceanwp-mobile-menu-icon a,#site-header.medium-header .oceanwp-mobile-menu-icon>button{padding:"), S(oceanwpSpacingCSS(S(""), mediumHeaderMenuItemsTabletRightPadding, S(""), mediumHeaderMenuItemsTabletLeftPadding)), S("}}")))
		}
		// Mobile header padding
		if mediumHeaderMenuItemsMobileRightPadding.K != Null && !Loose(S(""), mediumHeaderMenuItemsMobileRightPadding) || mediumHeaderMenuItemsMobileLeftPadding.K != Null && !Loose(S(""), mediumHeaderMenuItemsMobileLeftPadding) {
			css = cat(css, cat(S("@media (max-width: 480px){#site-header.medium-header #site-navigation-wrap .dropdown-menu > li > a,#site-header.medium-header #site-navigation-wrap .dropdown-menu > li > button.site-search-toggle,#site-header.medium-header .oceanwp-mobile-menu-icon a,#site-header.medium-header .oceanwp-mobile-menu-icon>button{padding:"), S(oceanwpSpacingCSS(S(""), mediumHeaderMenuItemsMobileRightPadding, S(""), mediumHeaderMenuItemsMobileLeftPadding)), S("}}")))
		}
		// Add top header background for medium header style
		if !Empty(mediumHeaderTopHeaderBg) && !Loose(S("#ffffff"), mediumHeaderTopHeaderBg) {
			css = cat(css, cat(S("#site-header.medium-header .top-header-wrap,.is-sticky #site-header.medium-header.is-transparent .top-header-wrap,#searchform-header-replace{background-color:"), mediumHeaderTopHeaderBg, S(";}")))
		}
		// Add menu background for medium header style
		if !Empty(mediumHeaderMenuBg) && !Loose(S("#f9f9f9"), mediumHeaderMenuBg) {
			css = cat(css, cat(S("#site-header.medium-header #site-navigation-wrap,#site-header.medium-header .oceanwp-mobile-menu-icon,.is-sticky #site-header.medium-header.is-transparent #site-navigation-wrap,.is-sticky #site-header.medium-header.is-transparent .oceanwp-mobile-menu-icon,#site-header.medium-header.is-transparent .is-sticky #site-navigation-wrap,#site-header.medium-header.is-transparent .is-sticky .oceanwp-mobile-menu-icon{background-color:"), mediumHeaderMenuBg, S(";}")))
		}
		// Add search background for medium header style
		if !Empty(mediumHeaderSearchBg) && !Loose(S("#f5f5f5"), mediumHeaderSearchBg) {
			css = cat(css, cat(S("#site-header.medium-header #medium-searchform .search-bg{background-color:"), mediumHeaderSearchBg, S(";}")))
		}
		// Add search color for medium header style
		if !Empty(mediumHeaderSearchColor) && !Loose(S("#333333"), mediumHeaderSearchColor) {
			css = cat(css, cat(S("#site-header.medium-header #medium-searchform input{color:"), mediumHeaderSearchColor, S(";}")))
		}
		// Add search label color for medium header style
		if !Empty(mediumHeaderSearchPlaceholderColor) && !Loose(S("#333333"), mediumHeaderSearchPlaceholderColor) {
			css = cat(css, cat(S("#site-header.medium-header #medium-searchform label{color:"), mediumHeaderSearchPlaceholderColor, S(";}")))
		}
		// Add search button color for medium header style
		if !Empty(mediumHeaderSearchButtonColor) && !Loose(S("#333333"), mediumHeaderSearchButtonColor) {
			css = cat(css, cat(S("#site-header.medium-header #medium-searchform button{color:"), mediumHeaderSearchButtonColor, S(";}")))
		}
		// Add search button hover color for medium header style
		if !Empty(mediumHeaderSearchButtonHoverColor) && !Loose(S("#13aff0"), mediumHeaderSearchButtonHoverColor) {
			css = cat(css, cat(S("#site-header.medium-header #medium-searchform button:hover{color:"), mediumHeaderSearchButtonHoverColor, S(";}")))
		}
	}
	if Loose(S("vertical"), headerStyle) {
		// Collapse width
		if !Empty(verticalHeaderCollapseWidth) && !Loose(I(1280), verticalHeaderCollapseWidth) {
			css = cat(css, cat(S("@media only screen and (max-width: "), verticalHeaderCollapseWidth, S("px) {\n\t\t\t\t\tbody.vertical-header-style.left-header #site-header.vertical-header {left: -266px;}\n\t\t\t\t\tbody.vertical-header-style.left-header #outer-wrap {margin-left: 34px;}\n\t\t\t\t\tbody.vertical-header-style.right-header #site-header.vertical-header {right: -266px;}\n\t\t\t\t\tbody.vertical-header-style.right-header #outer-wrap {margin-right: 34px;}\n\t\t\t\t\tbody.vertical-header-style.vh-opened.left-header #site-header.vertical-header {left: 0;}\n\t\t\t\t\tbody.vertical-header-style.vh-opened.right-header #site-header.vertical-header {right: 0;}\n\t\t\t\t\tbody.vertical-header-style.vh-opened #site-header.vertical-header #site-navigation-wrap {padding-right: 0;}\n\t\t\t\t\t#site-header.vertical-header .vertical-toggle { display: block; }\n\t\t\t\t\t#site-header.vertical-header #site-navigation-wrap { padding-right: 34px; }\n\t\t\t\t}")))
		}
		// Width
		if !Empty(verticalHeaderWidth) && !Loose(I(300), verticalHeaderWidth) {
			css = cat(css, cat(S("#site-header.vertical-header{width:"), verticalHeaderWidth, S("px;}")))
			// Wrap margin if left header
			if !Empty(verticalHeaderWidth) && !Loose(S("300"), verticalHeaderWidth) && Loose(S("left-header"), mod("ocean_vertical_header_position", S("left-header"))) {
				css = cat(css, cat(S("body.vertical-header-style.left-header #outer-wrap {margin-left:"), verticalHeaderWidth, S("px;}")))
			}
			// Wrap margin if right header
			if !Empty(verticalHeaderWidth) && !Loose(S("300"), verticalHeaderWidth) && Loose(S("right-header"), mod("ocean_vertical_header_position", S("left-header"))) {
				css = cat(css, cat(S("body.vertical-header-style.right-header #outer-wrap {margin-right:"), verticalHeaderWidth, S("px;}")))
			}
			// If closed header
			css = cat(css, cat(S("\n\t\t\t\t\tbody.vertical-header-style.vh-closed.left-header #site-header.vertical-header {left: -"), verticalHeaderWidth, S("px;}\n\t\t\t\t\tbody.vertical-header-style.vh-closed.left-header #outer-wrap {margin-left: 34px;}\n\t\t\t\t\tbody.vertical-header-style.vh-closed.right-header #site-header.vertical-header {right: -"), verticalHeaderWidth, S("px;}\n\t\t\t\t\tbody.vertical-header-style.vh-closed.right-header #outer-wrap {margin-right: 34px;}")))
			// For small screens
			vhWidthMinus = cSub(verticalHeaderWidth, I(34))
			mediaWidth = I(1280)
			if !Empty(verticalHeaderCollapseWidth) {
				mediaWidth = verticalHeaderCollapseWidth
			}
			css = cat(css, cat(S("@media only screen and (max-width: "), mediaWidth, S("px) {\n\t\t\t\t\tbody.vertical-header-style.left-header #site-header.vertical-header {left: -"), vhWidthMinus, S("px;}\n\t\t\t\t\tbody.vertical-header-style.left-header #outer-wrap {margin-left: 34px;}\n\t\t\t\t\tbody.vertical-header-style.right-header #site-header.vertical-header {right: -"), vhWidthMinus, S("px;}\n\t\t\t\t\tbody.vertical-header-style.right-header #outer-wrap {margin-right: 34px;}\n\t\t\t\t}")))
		}
		// Vertical header top/bottom padding
		if verticalHeaderInnerTopPadding.K != Null && !Loose(I(30), verticalHeaderInnerTopPadding) && !Loose(S(""), verticalHeaderInnerTopPadding) || verticalHeaderInnerBottomPadding.K != Null && !Loose(I(30), verticalHeaderInnerBottomPadding) && !Loose(S(""), verticalHeaderInnerBottomPadding) {
			css = cat(css, cat(S("#site-header.vertical-header #site-header-inner{padding:"), S(oceanwpSpacingCSS(verticalHeaderInnerTopPadding, S(""), verticalHeaderInnerBottomPadding, S(""))), S("}")))
		}
		// Vertical header left/right padding
		if verticalHeaderInnerRightPadding.K != Null && !Loose(I(30), verticalHeaderInnerRightPadding) && !Loose(S(""), verticalHeaderInnerRightPadding) || verticalHeaderInnerLeftPadding.K != Null && !Loose(I(30), verticalHeaderInnerLeftPadding) && !Loose(S(""), verticalHeaderInnerLeftPadding) {
			css = cat(css, cat(S("#site-header.vertical-header #site-header-inner>*:not(#site-navigation-wrap), #site-header.vertical-header #site-navigation-wrap .dropdown-menu > li > a, #site-header.vertical-header #site-navigation-wrap .dropdown-menu > li > button.menu-link.dropdown-toggle{padding:"), S(oceanwpSpacingCSS(S(""), verticalHeaderInnerRightPadding, S(""), verticalHeaderInnerLeftPadding)), S("}")))
		}
		// Tablet vertical header padding
		if ((tabletVerticalHeaderInnerTopPadding.K != Null && !Loose(S(""), tabletVerticalHeaderInnerTopPadding) || tabletVerticalHeaderInnerRightPadding.K != Null && !Loose(S(""), tabletVerticalHeaderInnerRightPadding)) || tabletVerticalHeaderInnerBottomPadding.K != Null && !Loose(S(""), tabletVerticalHeaderInnerBottomPadding)) || tabletVerticalHeaderInnerLeftPadding.K != Null && !Loose(S(""), tabletVerticalHeaderInnerLeftPadding) {
			css = cat(css, cat(S("@media (max-width: 768px){#site-header-inner{padding:"), S(oceanwpSpacingCSS(tabletVerticalHeaderInnerTopPadding, tabletVerticalHeaderInnerRightPadding, tabletVerticalHeaderInnerBottomPadding, tabletVerticalHeaderInnerLeftPadding)), S("}}")))
		}
		// Mobile vertical header padding
		if ((mobileVerticalHeaderInnerTopPadding.K != Null && !Loose(S(""), mobileVerticalHeaderInnerTopPadding) || mobileVerticalHeaderInnerRightPadding.K != Null && !Loose(S(""), mobileVerticalHeaderInnerRightPadding)) || mobileVerticalHeaderInnerBottomPadding.K != Null && !Loose(S(""), mobileVerticalHeaderInnerBottomPadding)) || mobileVerticalHeaderInnerLeftPadding.K != Null && !Loose(S(""), mobileVerticalHeaderInnerLeftPadding) {
			css = cat(css, cat(S("@media (max-width: 480px){#site-header-inner{padding:"), S(oceanwpSpacingCSS(mobileVerticalHeaderInnerTopPadding, mobileVerticalHeaderInnerRightPadding, mobileVerticalHeaderInnerBottomPadding, mobileVerticalHeaderInnerLeftPadding)), S("}}")))
		}
		// Menu items padding
		if !Empty(verticalHeaderMenuItemsPadding) && !Loose(I(17), verticalHeaderMenuItemsPadding) {
			css = cat(css, cat(S("#site-header.vertical-header #site-navigation-wrap .dropdown-menu > li > a, #site-header.vertical-header #site-navigation-wrap .dropdown-menu > li > button.menu-link.dropdown-toggle, #site-header.vertical-header #site-navigation-wrap .dropdown-menu > li > button.site-search-toggle{padding-top:"), verticalHeaderMenuItemsPadding, S("px; padding-bottom:"), verticalHeaderMenuItemsPadding, S("px;}")))
		}
		// Search top border width
		if !Empty(verticalHeaderSearchBorderWidth) {
			css = cat(css, cat(S("#site-header.vertical-header #vertical-searchform form input{border-width:"), verticalHeaderSearchBorderWidth, verticalHeaderSearchBorderWidthUnit, S(";}")))
		}
		// Search border radius
		if !Empty(verticalHeaderSearchBorderRadius) {
			css = cat(css, cat(S("#site-header.vertical-header #vertical-searchform form input, #site-header.vertical-header #vertical-searchform form .search-bg{border-radius:"), verticalHeaderSearchBorderRadius, verticalHeaderSearchBorderRadiusUnit, S(";}")))
		}
		// Menu items border color
		if !Empty(verticalHeaderMenuItemsBorderColor) && !Loose(S("rgba(0,0,0,0.05)"), verticalHeaderMenuItemsBorderColor) {
			css = cat(css, cat(S("#site-header.vertical-header #site-navigation-wrap .dropdown-menu li, #site-header.vertical-header #site-navigation-wrap .dropdown-menu .sub-menu{border-color:"), verticalHeaderMenuItemsBorderColor, S(";}")))
		}
		// Sub menu background color
		if !Empty(verticalHeaderSubMenuBg) && !Loose(S("rgba(0,0,0,0.03)"), verticalHeaderSubMenuBg) {
			css = cat(css, cat(S("#site-header.vertical-header #site-navigation-wrap .dropdown-menu .sub-menu{background-color:"), verticalHeaderSubMenuBg, S(";}")))
		}
		// Sub menu links color
		if !Empty(verticalHeaderSubMenuSubMenuLinksColor) && !Loose(S("#333333"), verticalHeaderSubMenuSubMenuLinksColor) {
			css = cat(css, cat(S("#site-header.vertical-header .dropdown-menu ul li a.menu-link, #site-header.vertical-header .dropdown-menu ul li > button.menu-link.dropdown-toggle{color:"), verticalHeaderSubMenuSubMenuLinksColor, S(";}")))
		}
		// Sub menu links hover color
		if !Empty(verticalHeaderSubMenuLinksHoverColor) && !Loose(S("#555555"), verticalHeaderSubMenuLinksHoverColor) {
			css = cat(css, cat(S("#site-header.vertical-header .dropdown-menu ul li a.menu-link:hover, #site-header.vertical-header .dropdown-menu ul li > button.menu-link.dropdown-toggle:hover, #site-header.vertical-header .dropdown-menu ul li > button.menu-link.dropdown-toggle:focus-visible{color:"), verticalHeaderSubMenuLinksHoverColor, S(";}")))
		}
		// Sub menu links background color
		if !Empty(verticalHeaderSubMenuLinksBg) {
			css = cat(css, cat(S("#site-header.vertical-header .dropdown-menu ul li a.menu-link, #site-header.vertical-header .dropdown-menu ul li > button.menu-link.dropdown-toggle{background-color:"), verticalHeaderSubMenuLinksBg, S(";}")))
		}
		// Sub menu links hover background color
		if !Empty(verticalHeaderSubMenuLinksHoverBg) && !Loose(S("#f8f8f8"), verticalHeaderSubMenuLinksHoverBg) {
			css = cat(css, cat(S("#site-header.vertical-header .dropdown-menu ul li a.menu-link:hover, #site-header.vertical-header .dropdown-menu ul li > button.menu-link.dropdown-toggle:hover, #site-header.vertical-header .dropdown-menu ul li > button.menu-link.dropdown-toggle:focus-visible{background-color:"), verticalHeaderSubMenuLinksHoverBg, S(";}")))
		}
		// Search top border width
		if !Empty(verticalHeaderSearchBorderWidth) {
			css = cat(css, cat(S("#site-header.vertical-header #vertical-searchform form input{border-width:"), verticalHeaderSearchBorderWidth, S(";}")))
		}
		// Search border radius
		if !Empty(verticalHeaderSearchBorderRadius) {
			css = cat(css, cat(S("#site-header.vertical-header #vertical-searchform form input, #site-header.vertical-header #vertical-searchform form .search-bg{border-radius:"), verticalHeaderSearchBorderRadius, S(";}")))
		}
		// Search Background Color
		if !Empty(verticalHeaderSearchBg) && !Loose(S("rgba(0,0,0,0.03)"), verticalHeaderSearchBg) {
			css = cat(css, cat(S("#site-header.vertical-header #vertical-searchform form .search-bg{background-color:"), verticalHeaderSearchBg, S(";}")))
		}
		// Search Color
		if !Empty(verticalHeaderSearchColor) && !Loose(S("#333333"), verticalHeaderSearchColor) {
			css = cat(css, cat(S("#site-header.vertical-header #vertical-searchform form input, #site-header.vertical-header #vertical-searchform form label{color:"), verticalHeaderSearchColor, S(";}")))
		}
		// Search border Color
		if !Empty(verticalHeaderSearchBorderColor) && !Loose(S("rgba(0,0,0,0.04)"), verticalHeaderSearchBorderColor) {
			css = cat(css, cat(S("#site-header.vertical-header #vertical-searchform form input{border-color:"), verticalHeaderSearchBorderColor, S(";}")))
		}
		// Search hover border Color
		if !Empty(verticalHeaderSearchHoverBorderColor) {
			css = cat(css, cat(S("#site-header.vertical-header #vertical-searchform form input:hover{border-color:"), verticalHeaderSearchHoverBorderColor, S(";}")))
		}
		// Search focus border Color
		if !Empty(verticalHeaderSearchFocusBorderColor) {
			css = cat(css, cat(S("#site-header.vertical-header #vertical-searchform form input:focus{border-color:"), verticalHeaderSearchFocusBorderColor, S(";}")))
		}
		// Search Button Color
		if !Empty(verticalHeaderSearchBtnColor) && !Loose(S("#777777"), verticalHeaderSearchBtnColor) {
			css = cat(css, cat(S("#site-header.vertical-header #vertical-searchform form button{color:"), verticalHeaderSearchBtnColor, S(";}")))
		}
		// Search Button Hover Color
		if !Empty(verticalHeaderSearchBtnHoverColor) && !Loose(S("#333333"), verticalHeaderSearchBtnHoverColor) {
			css = cat(css, cat(S("#site-header.vertical-header #vertical-searchform form button:hover{color:"), verticalHeaderSearchBtnHoverColor, S(";}")))
		}
		// Custom hamburger button color
		if !Empty(verticalHeaderHamburgerColor) && !Loose(S("#000000"), verticalHeaderHamburgerColor) {
			css = cat(css, cat(S(".vertical-toggle .hamburger-inner, .vertical-toggle .hamburger-inner::before, .vertical-toggle .hamburger-inner::after{background-color:"), verticalHeaderHamburgerColor, S(";}")))
		}
	}
	// Top menu header style
	if Loose(S("top"), headerStyle) {
		// Menu background color
		if !Empty(topHeaderMenuBackground) && !Loose(S("#ffffff"), topHeaderMenuBackground) {
			css = cat(css, cat(S("#site-header.top-header .header-top,#site-header.top-header #searchform-header-replace{background-color:"), topHeaderMenuBackground, S(";}")))
		}
		// Search button border color
		if !Empty(topHeaderSearchButtonBorderColor) && !Loose(S("#f1f1f1"), topHeaderSearchButtonBorderColor) {
			css = cat(css, cat(S("#site-header.top-header #search-toggle{border-color:"), topHeaderSearchButtonBorderColor, S(";}")))
		}
		// Search button color
		if !Empty(topHeaderSearchButtonColor) && !Loose(S("#333333"), topHeaderSearchButtonColor) {
			css = cat(css, cat(S("#site-header.top-header #search-toggle a,#site-header.top-header #search-toggle button.site-search-toggle{color:"), topHeaderSearchButtonColor, S(";}")))
		}
		// Search button hover color
		if !Empty(topHeaderSearchButtonHoverColor) && !Loose(S("#13aff0"), topHeaderSearchButtonHoverColor) {
			css = cat(css, cat(S("#site-header.top-header #search-toggle a:hover,#site-header.top-header #search-toggle button.site-search-toggle:hover{color:"), topHeaderSearchButtonHoverColor, S(";}")))
		}
	}
	// Header background color
	if !Loose(S("medium"), headerStyle) && !Empty(headerBackground) && !Loose(S("#ffffff"), headerBackground) {
		css = cat(css, cat(S("#site-header,.has-transparent-header .is-sticky #site-header,.has-vh-transparent .is-sticky #site-header.vertical-header,#searchform-header-replace{background-color:"), headerBackground, S(";}")))
	}
	// Header media overlay color
	if !Empty(headerImageOverlayColor) && !Loose(S("rgba(0,0,0,0.3)"), headerImageOverlayColor) {
		css = cat(css, cat(S("#site-header.has-header-media .overlay-header-media{background-color:"), headerImageOverlayColor, S(";}")))
	}
	// Header border color
	if !Empty(headerBorderBottom) && !Loose(S("#f1f1f1"), headerBorderBottom) {
		css = cat(css, cat(S("#site-header{border-color:"), headerBorderBottom, S(";}")))
	}
	// Transparent header background color
	if Loose(S("transparent"), headerStyle) && !Empty(transparentHeaderBg) {
		css = cat(css, cat(S("#site-header.transparent-header{background-color:"), transparentHeaderBg, S(";}")))
	}
	// Header logo max width
	if !Empty(logoMaxWidth) {
		css = cat(css, cat(S("#site-logo #site-logo-inner a img, #site-header.center-header #site-navigation-wrap .middle-site-logo a img{max-width:"), logoMaxWidth, logoMaxWidthUnit, S(";}")))
	}
	// Header logo max width tablet
	if !Empty(logoMaxWidthTablet) {
		css = cat(css, cat(S("@media (max-width: 768px){#site-logo #site-logo-inner a img, #site-header.center-header #site-navigation-wrap .middle-site-logo a img{max-width:"), logoMaxWidthTablet, logoMaxWidthUnit, S(";}}")))
	}
	// Header logo max width mobile
	if !Empty(logoMaxWidthMobile) {
		css = cat(css, cat(S("@media (max-width: 480px){#site-logo #site-logo-inner a img, #site-header.center-header #site-navigation-wrap .middle-site-logo a img{max-width:"), logoMaxWidthMobile, logoMaxWidthUnit, S(";}}")))
	}
	// Header logo max height
	if !Empty(logoMaxHeight) {
		css = cat(css, cat(S("#site-header #site-logo #site-logo-inner a img, #site-header.center-header #site-navigation-wrap .middle-site-logo a img{max-height:"), logoMaxHeight, logoMaxHeightUnit, S(";}")))
	}
	// Header logo max height tablet
	if !Empty(logoMaxHeightTablet) {
		css = cat(css, cat(S("@media (max-width: 768px){#site-header #site-logo #site-logo-inner a img, #site-header.center-header #site-navigation-wrap .middle-site-logo a img{max-height:"), logoMaxHeightTablet, logoMaxHeightUnit, S(";}}")))
	}
	// Header logo max height mobile
	if !Empty(logoMaxHeightMobile) {
		css = cat(css, cat(S("@media (max-width: 480px){#site-header #site-logo #site-logo-inner a img, #site-header.center-header #site-navigation-wrap .middle-site-logo a img{max-height:"), logoMaxHeightMobile, logoMaxHeightUnit, S(";}}")))
	}
	// Header logo color
	if !Empty(logoColor) && !Loose(S("#333333"), logoColor) {
		css = cat(css, cat(S("#site-logo a.site-logo-text{color:"), logoColor, S(";}")))
	}
	// Header logo hover color
	if !Empty(logoHoverColor) && !Loose(S("#13aff0"), logoHoverColor) {
		css = cat(css, cat(S("#site-logo a.site-logo-text:hover{color:"), logoHoverColor, S(";}")))
	}
	// Links effect blue color
	if !Empty(linksEffectBlueColor) && !Loose(S("#13aff0"), linksEffectBlueColor) {
		css = cat(css, cat(S(".effect-one #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:after, .effect-three #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:after, .effect-five #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:before, .effect-five #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:after, .effect-nine #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:before, .effect-nine #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:after{background-color: "), linksEffectBlueColor, S(";}")))
		css = cat(css, cat(S(".effect-four #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:before, .effect-four #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:after, .effect-seven #site-navigation-wrap .dropdown-menu > li > a.menu-link:hover > span:after, .effect-seven #site-navigation-wrap .dropdown-menu > li.sfHover > a.menu-link > span:after{color: "), linksEffectBlueColor, S(";}")))
		css = cat(css, cat(S(".effect-seven #site-navigation-wrap .dropdown-menu > li > a.menu-link:hover > span:after, .effect-seven #site-navigation-wrap .dropdown-menu > li.sfHover > a.menu-link > span:after{text-shadow: 10px 0 "), linksEffectBlueColor, S(", -10px 0 "), linksEffectBlueColor, S(";}")))
	}
	// Links effect dark color
	if !Empty(linksEffectDarkColor) && !Loose(S("rgba(0,0,0,0.1)"), linksEffectDarkColor) {
		css = cat(css, cat(S(".effect-two #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:after, .effect-eight #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:before, .effect-eight #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:after{background-color: "), linksEffectDarkColor, S(";}")))
		css = cat(css, cat(S(".effect-six #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:before, .effect-six #site-navigation-wrap .dropdown-menu > li > a.menu-link > span:after{border-color: "), linksEffectDarkColor, S(";}")))
		css = cat(css, cat(S(".effect-ten #site-navigation-wrap .dropdown-menu > li > a.menu-link:hover > span, .effect-ten #site-navigation-wrap .dropdown-menu > li.sfHover > a.menu-link > span{-webkit-box-shadow: 0 0 10px 4px "), linksEffectDarkColor, S("; -moz-box-shadow: 0 0 10px 4px "), linksEffectDarkColor, S("; box-shadow: 0 0 10px 4px "), linksEffectDarkColor, S(";}")))
	}
	// Menu items padding
	if !Empty(menuItemsPadding) && !Loose(S("15"), menuItemsPadding) {
		css = cat(css, cat(S("#site-navigation-wrap .dropdown-menu > li > a,#site-navigation-wrap .dropdown-menu > li > button.dropdown-toggle,#site-navigation-wrap .dropdown-menu > li > button.site-search-toggle{padding: 0 "), menuItemsPadding, S("px;}")))
	}
	// Menu link color
	if !Empty(menuLinkColor) && !Loose(S("#555555"), menuLinkColor) {
		css = cat(css, cat(S("#site-navigation-wrap .dropdown-menu > li > a,#site-header #site-navigation-wrap .dropdown-menu > li > button.dropdown-toggle,#site-header #site-navigation-wrap .dropdown-menu > li > button.site-search-toggle,.oceanwp-mobile-menu-icon a,.oceanwp-mobile-menu-icon>button,#searchform-header-replace-close{color:"), menuLinkColor, S(";}")))
		css = cat(css, cat(S("#site-navigation-wrap .dropdown-menu > li > a .owp-icon use,#site-header #site-navigation-wrap .dropdown-menu > li > button.dropdown-toggle .owp-icon use,#site-header #site-navigation-wrap .dropdown-menu > li > button.site-search-toggle .owp-icon use,.oceanwp-mobile-menu-icon a .owp-icon use,.oceanwp-mobile-menu-icon>button .owp-icon use,#searchform-header-replace-close .owp-icon use{stroke:"), menuLinkColor, S(";}")))
	}
	// Menu link color hover
	if !Empty(menuLinkColorHover) && !Loose(S("#13aff0"), menuLinkColorHover) {
		css = cat(css, cat(S("#site-navigation-wrap .dropdown-menu > li > a:hover,#site-header #site-navigation-wrap .dropdown-menu > li > button.dropdown-toggle:hover,#site-header #site-navigation-wrap .dropdown-menu > li > button.site-search-toggle:hover,.oceanwp-mobile-menu-icon a:hover,.oceanwp-mobile-menu-icon>button:hover,#searchform-header-replace-close:hover{color:"), menuLinkColorHover, S(";}")))
		css = cat(css, cat(S("#site-navigation-wrap .dropdown-menu > li > a:hover .owp-icon use,#site-header #site-navigation-wrap .dropdown-menu > li > button.dropdown-toggle:hover .owp-icon use,#site-navigation-wrap .dropdown-menu > li > button.site-search-toggle:hover .owp-icon use,.oceanwp-mobile-menu-icon>button:hover .owp-icon use,.oceanwp-mobile-menu-icon a:hover .owp-icon use,#searchform-header-replace-close:hover .owp-icon use{stroke:"), menuLinkColorHover, S(";}")))
	}
	// Menu link active color
	if !Empty(menuLinkColorActive) && !Loose(S("#555555"), menuLinkColorActive) {
		css = cat(css, cat(S("#site-navigation-wrap .dropdown-menu > .current-menu-item > a,#site-navigation-wrap .dropdown-menu > .current-menu-item > button.dropdown-toggle,#site-navigation-wrap .dropdown-menu > .current-menu-ancestor > a,#site-navigation-wrap .dropdown-menu > .current-menu-item > a:hover,#site-navigation-wrap .dropdown-menu > .current-menu-ancestor > a:hover{color:"), menuLinkColorActive, S(";}")))
	}
	// Menu link background color
	if !Empty(menuLinkBackground) {
		css = cat(css, cat(S("#site-navigation-wrap .dropdown-menu > li > a,#site-navigation-wrap .dropdown-menu > li > button.dropdown-toggle,#site-header #site-navigation-wrap .dropdown-menu > li > button.site-search-toggle{background-color:"), menuLinkBackground, S(";}")))
	}
	// Menu link hover background color
	if !Empty(menuLinkHoverBackground) {
		css = cat(css, cat(S("#site-navigation-wrap .dropdown-menu > li > a:hover,#site-navigation-wrap .dropdown-menu > li > button.dropdown-toggle:hover,#site-header #site-navigation-wrap .dropdown-menu > li > button.site-search-toggle:hover,#site-navigation-wrap .dropdown-menu > li.sfHover > a{background-color:"), menuLinkHoverBackground, S(";}")))
	}
	// Menu link active background color
	if !Empty(menuLinkActiveBackground) {
		css = cat(css, cat(S("#site-navigation-wrap .dropdown-menu > .current-menu-item > a,#site-navigation-wrap .dropdown-menu > .current-menu-item > button.dropdown-toggle,#site-navigation-wrap .dropdown-menu > .current-menu-ancestor > a,#site-navigation-wrap .dropdown-menu > .current-menu-item > a:hover,#site-navigation-wrap .dropdown-menu > .current-menu-ancestor > a:hover{background-color:"), menuLinkActiveBackground, S(";}")))
	}
	// Dropdown menu width
	if !Empty(dropdownWidth) && !Loose(I(180), dropdownWidth) {
		css = cat(css, cat(S(".dropdown-menu .sub-menu{min-width:"), dropdownWidth, dropdownWidthUnit, S(";}")))
	}
	// Dropdown menu background color
	if !Empty(dropdownMenuBackground) && !Loose(S("#ffffff"), dropdownMenuBackground) {
		css = cat(css, cat(S(".dropdown-menu .sub-menu,#searchform-dropdown,.current-shop-items-dropdown{background-color:"), dropdownMenuBackground, S(";}")))
	}
	// Dropdown menu top border color
	if !Empty(dropdownMenuTopBorder) && !Loose(S("#13aff0"), dropdownMenuTopBorder) {
		css = cat(css, cat(S(".dropdown-menu .sub-menu,#searchform-dropdown,.current-shop-items-dropdown{border-color:"), dropdownMenuTopBorder, S(";}")))
	}
	// Dropdown menu borders color
	if !Empty(dropdownMenuBorders) && !Loose(S("#f1f1f1"), dropdownMenuBorders) {
		css = cat(css, cat(S(".dropdown-menu ul li.menu-item,.navigation > ul > li > ul.megamenu.sub-menu > li,.navigation .megamenu li ul.sub-menu{border-color:"), dropdownMenuBorders, S(";}")))
	}
	// Dropdown menu link color
	if !Empty(dropdownMenuLinkColor) && !Loose(S("#333333"), dropdownMenuLinkColor) {
		css = cat(css, cat(S(".dropdown-menu ul li a.menu-link{color:"), dropdownMenuLinkColor, S(";}")))
		css = cat(css, cat(S(".dropdown-menu ul li a.menu-link .owp-icon use{stroke:"), dropdownMenuLinkColor, S(";}")))
	}
	// Dropdown menu link hover color
	if !Empty(dropdownMenuLinkColorHover) && !Loose(S("#555555"), dropdownMenuLinkColorHover) {
		css = cat(css, cat(S(".dropdown-menu ul li a.menu-link:hover{color:"), dropdownMenuLinkColorHover, S(";}")))
		css = cat(css, cat(S(".dropdown-menu ul li a.menu-link:hover .owp-icon use{stroke:"), dropdownMenuLinkColorHover, S(";}")))
	}
	// Dropdown menu link hover background color
	if !Empty(dropdownMenuLinkHoverBg) && !Loose(S("#f8f8f8"), dropdownMenuLinkHoverBg) {
		css = cat(css, cat(S(".dropdown-menu ul li a.menu-link:hover{background-color:"), dropdownMenuLinkHoverBg, S(";}")))
	}
	// Dropdown menu link active color
	if !Empty(dropdownMenuLinkColorActive) {
		css = cat(css, cat(S(".dropdown-menu ul > .current-menu-item > a.menu-link{color:"), dropdownMenuLinkColorActive, S(";}")))
	}
	// Dropdown menu link active background color
	if !Empty(dropdownMenuLinkBgActive) {
		css = cat(css, cat(S(".dropdown-menu ul > .current-menu-item > a.menu-link{background-color:"), dropdownMenuLinkBgActive, S(";}")))
	}
	// Dropdown menu link active background color
	if !Empty(dropdownCategoryTitleBg) && !Loose(S("#f8f8f8"), dropdownCategoryTitleBg) {
		css = cat(css, cat(S(".navigation li.mega-cat .mega-cat-title{background-color:"), dropdownCategoryTitleBg, S(";}")))
	}
	// Dropdown menu link active background color
	if !Empty(dropdownCategoryTitleColor) && !Loose(S("#222222"), dropdownCategoryTitleColor) {
		css = cat(css, cat(S(".navigation li.mega-cat .mega-cat-title{color:"), dropdownCategoryTitleColor, S(";}")))
	}
	// Dropdown menu link active background color
	if !Empty(dropdownCategoryLinksColor) && !Loose(S("#555555"), dropdownCategoryLinksColor) {
		css = cat(css, cat(S(".navigation li.mega-cat ul li .mega-post-title a{color:"), dropdownCategoryLinksColor, S(";}")))
	}
	// Dropdown menu link active background color
	if !Empty(dropdownCategoryLinksHoverColor) && !Loose(S("#333333"), dropdownCategoryLinksHoverColor) {
		css = cat(css, cat(S(".navigation li.mega-cat ul li .mega-post-title a:hover{color:"), dropdownCategoryLinksHoverColor, S(";}")))
	}
	// Dropdown menu link active background color
	if !Empty(dropdownCategoryDateColor) && !Loose(S("#bbbbbb"), dropdownCategoryDateColor) {
		css = cat(css, cat(S(".navigation li.mega-cat ul li .mega-post-date{color:"), dropdownCategoryDateColor, S(";}")))
		css = cat(css, cat(S(".navigation li.mega-cat ul li .mega-post-date .owp-icon use{stroke:"), dropdownCategoryDateColor, S(";}")))
	}
	// Search dropdown input background
	if !Empty(searchDropdownInputBg) {
		css = cat(css, cat(S("#searchform-dropdown input{background-color:"), searchDropdownInputBg, S(";}")))
	}
	// Search dropdown input color
	if !Empty(searchDropdownInputColor) && !Loose(S("#333333"), searchDropdownInputColor) {
		css = cat(css, cat(S("#searchform-dropdown input{color:"), searchDropdownInputColor, S(";}")))
	}
	// Search dropdown input border color
	if !Empty(searchDropdownInputBorder) && !Loose(S("#dddddd"), searchDropdownInputBorder) {
		css = cat(css, cat(S("#searchform-dropdown input{border-color:"), searchDropdownInputBorder, S(";}")))
	}
	// Search dropdown input border color focus
	if !Empty(searchDropdownInputBorderFocus) && !Loose(S("#bbbbbb"), searchDropdownInputBorderFocus) {
		css = cat(css, cat(S("#searchform-dropdown input:focus{border-color:"), searchDropdownInputBorderFocus, S(";}")))
	}
	// Search overlay background color
	if !Empty(searchOverlayBg) && !Loose(S("rgba(0,0,0,0.9)"), searchOverlayBg) {
		css = cat(css, cat(S("#searchform-overlay{background-color:"), searchOverlayBg, S(";}")))
	}
	// Search overlay input color
	if !Empty(searchOverlayInputColor) && !Loose(S("#ffffff"), searchOverlayInputColor) {
		css = cat(css, cat(S("#searchform-overlay form input, #searchform-overlay form .search-text{color:"), searchOverlayInputColor, S(";}")))
	}
	// Search overlay input placeholder color
	if !Empty(searchOverlayPlaceholderColor) && !Loose(S("#ffffff"), searchOverlayPlaceholderColor) {
		css = cat(css, cat(S("#searchform-overlay form label{color:"), searchOverlayPlaceholderColor, S(";}")))
	}
	// Search overlay input dashed background
	if !Empty(searchOverlayInputDashedBg) && !Loose(S("#ffffff"), searchOverlayInputDashedBg) {
		css = cat(css, cat(S("#searchform-overlay form label i{background-color:"), searchOverlayInputDashedBg, S(";}")))
	}
	// Search overlay input border color
	if !Empty(searchOverlayInputBorder) && !Loose(S("#444444"), searchOverlayInputBorder) {
		css = cat(css, cat(S("#searchform-overlay form input{border-color:"), searchOverlayInputBorder, S(";}")))
	}
	// Search overlay input border color hover
	if !Empty(searchOverlayInputBorderHover) && !Loose(S("#777777"), searchOverlayInputBorderHover) {
		css = cat(css, cat(S("#searchform-overlay form input:hover{border-color:"), searchOverlayInputBorderHover, S(";}")))
	}
	// Search overlay input border color focus
	if !Empty(searchOverlayInputBorderFocus) && !Loose(S("#ffffff"), searchOverlayInputBorderFocus) {
		css = cat(css, cat(S("#searchform-overlay form input:focus{border-color:"), searchOverlayInputBorderFocus, S(";}")))
	}
	// Search overlay close button color
	if !Empty(searchOverlayCloseButtonColor) && !Loose(S("#ffffff"), searchOverlayCloseButtonColor) {
		css = cat(css, cat(S("#searchform-overlay .search-overlay-close span::before, #searchform-overlay .search-overlay-close span::after{background-color:"), searchOverlayCloseButtonColor, S(";}")))
	}
	// Add social menu font size
	if !Empty(menuSocialFontSize) {
		css = cat(css, cat(S(".oceanwp-social-menu ul li a,.oceanwp-social-menu .colored ul li a,.oceanwp-social-menu .minimal ul li a,.oceanwp-social-menu .dark ul li a{font-size:"), menuSocialFontSize, menuSocialFontSizeUnit, S(";}")))
		css = cat(css, cat(S(".oceanwp-social-menu ul li a .owp-icon,.oceanwp-social-menu .colored ul li a .owp-icon,.oceanwp-social-menu .minimal ul li a .owp-icon,.oceanwp-social-menu .dark ul li a .owp-icon{width:"), menuSocialFontSize, menuSocialFontSizeUnit, S("; height:"), menuSocialFontSize, menuSocialFontSizeUnit, S(";}")))
	}
	// Add social menu tablet font size
	if !Empty(menuSocialTabletFontSize) {
		css = cat(css, cat(S("@media (max-width: 768px){.oceanwp-social-menu ul li a,.oceanwp-social-menu .colored ul li a,.oceanwp-social-menu .minimal ul li a,.oceanwp-social-menu .dark ul li a,.sidr-class-social-menu-inner ul li a{font-size:"), menuSocialTabletFontSize, menuSocialFontSizeUnit, S(";}}")))
		css = cat(css, cat(S("@media (max-width: 768px){.oceanwp-social-menu ul li a .owp-icon,.oceanwp-social-menu .colored ul li a .owp-icon,.oceanwp-social-menu .minimal ul li a .owp-icon,.oceanwp-social-menu .dark ul li a .owp-icon{width:"), menuSocialTabletFontSize, menuSocialFontSizeUnit, S("; height:"), menuSocialTabletFontSize, menuSocialFontSizeUnit, S(";}}")))
	}
	// Add social menu mobile font size
	if !Empty(menuSocialMobileFontSize) {
		css = cat(css, cat(S("@media (max-width: 480px){.oceanwp-social-menu ul li a,.oceanwp-social-menu .colored ul li a,.oceanwp-social-menu .minimal ul li a,.oceanwp-social-menu .dark ul li a,.sidr-class-social-menu-inner ul li a{font-size:"), menuSocialMobileFontSize, menuSocialFontSizeUnit, S(";}}")))
		css = cat(css, cat(S("@media (max-width: 480px){.oceanwp-social-menu ul li a .owp-icon,.oceanwp-social-menu .colored ul li a .owp-icon,.oceanwp-social-menu .minimal ul li a .owp-icon,.oceanwp-social-menu .dark ul li a .owp-icon{width:"), menuSocialMobileFontSize, menuSocialFontSizeUnit, S("; height:"), menuSocialMobileFontSize, menuSocialFontSizeUnit, S(";}}")))
	}
	// Social menu links border radius
	if !Empty(menuSocialBorderRadius) {
		css = cat(css, cat(S(".oceanwp-social-menu ul li a{border-radius:"), menuSocialBorderRadius, S("px;}")))
	}
	// Social menu padding
	if ((menuSocialTopPadding.K != Null && !Loose(S(""), menuSocialTopPadding) || menuSocialRightPadding.K != Null && !Loose(S(""), menuSocialRightPadding)) || menuSocialBottomPadding.K != Null && !Loose(S(""), menuSocialBottomPadding)) || menuSocialLeftPadding.K != Null && !Loose(S(""), menuSocialLeftPadding) {
		css = cat(css, cat(S(".oceanwp-social-menu ul li a{padding:"), S(oceanwpSpacingCSS(menuSocialTopPadding, menuSocialRightPadding, menuSocialBottomPadding, menuSocialLeftPadding)), S("}")))
	}
	// Tablet social menu padding
	if ((menuSocialTabletTopPadding.K != Null && !Loose(S(""), menuSocialTabletTopPadding) || menuSocialTabletRightPadding.K != Null && !Loose(S(""), menuSocialTabletRightPadding)) || menuSocialTabletBottomPadding.K != Null && !Loose(S(""), menuSocialTabletBottomPadding)) || menuSocialTabletLeftPadding.K != Null && !Loose(S(""), menuSocialTabletLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 768px){.oceanwp-social-menu ul li a{padding:"), S(oceanwpSpacingCSS(menuSocialTabletTopPadding, menuSocialTabletRightPadding, menuSocialTabletBottomPadding, menuSocialTabletLeftPadding)), S("}}")))
	}
	// Mobile social menu padding
	if ((menuSocialMobileTopPadding.K != Null && !Loose(S(""), menuSocialMobileTopPadding) || menuSocialMobileRightPadding.K != Null && !Loose(S(""), menuSocialMobileRightPadding)) || menuSocialMobileBottomPadding.K != Null && !Loose(S(""), menuSocialMobileBottomPadding)) || menuSocialMobileLeftPadding.K != Null && !Loose(S(""), menuSocialMobileLeftPadding) {
		css = cat(css, cat(S("@media (max-width: 480px){.oceanwp-social-menu ul li a{padding:"), S(oceanwpSpacingCSS(menuSocialMobileTopPadding, menuSocialMobileRightPadding, menuSocialMobileBottomPadding, menuSocialMobileLeftPadding)), S("}}")))
	}
	// Social menu padding
	if menuSocialRightMargin.K != Null && !Loose(S(""), menuSocialRightMargin) || menuSocialLeftMargin.K != Null && !Loose(S(""), menuSocialLeftMargin) {
		css = cat(css, cat(S(".oceanwp-social-menu ul li a{margin:"), S(oceanwpSpacingCSS(S(""), menuSocialRightMargin, S(""), menuSocialLeftMargin)), S("}")))
	}
	// Tablet social menu padding
	if menuSocialTabletRightMargin.K != Null && !Loose(S(""), menuSocialTabletRightMargin) || menuSocialTabletLeftMargin.K != Null && !Loose(S(""), menuSocialTabletLeftMargin) {
		css = cat(css, cat(S("@media (max-width: 768px){.oceanwp-social-menu ul li a{margin:"), S(oceanwpSpacingCSS(S(""), menuSocialTabletRightMargin, S(""), menuSocialTabletLeftMargin)), S("}}")))
	}
	// Mobile social menu padding
	if menuSocialMobileRightMargin.K != Null && !Loose(S(""), menuSocialMobileRightMargin) || menuSocialMobileLeftMargin.K != Null && !Loose(S(""), menuSocialMobileLeftMargin) {
		css = cat(css, cat(S("@media (max-width: 480px){.oceanwp-social-menu ul li a{margin:"), S(oceanwpSpacingCSS(S(""), menuSocialMobileRightMargin, S(""), menuSocialMobileLeftMargin)), S("}}")))
	}
	// Social menu links background color
	if !Empty(menuSocialLinksBg) {
		css = cat(css, cat(S(".oceanwp-social-menu.simple-social ul li a{background-color:"), menuSocialLinksBg, S(";}")))
	}
	// Social menu links background color
	if !Empty(menuSocialHoverLinksBg) {
		css = cat(css, cat(S(".oceanwp-social-menu.simple-social ul li a:hover{background-color:"), menuSocialHoverLinksBg, S(";}")))
	}
	// Social menu links color
	if !Empty(menuSocialLinksColor) {
		css = cat(css, cat(S(".oceanwp-social-menu.simple-social ul li a{color:"), menuSocialLinksColor, S(";}")))
		css = cat(css, cat(S(".oceanwp-social-menu.simple-social ul li a .owp-icon use{stroke:"), menuSocialLinksColor, S(";}")))
	}
	// social menu links hover color
	if !Empty(menuSocialHoverLinksColor) {
		css = cat(css, cat(S(".oceanwp-social-menu.simple-social ul li a:hover{color:"), menuSocialHoverLinksColor, S("!important;}")))
		css = cat(css, cat(S(".oceanwp-social-menu.simple-social ul li a:hover .owp-icon use{stroke:"), menuSocialHoverLinksColor, S("!important;}")))
	}
	// Mobile menu breakpoint
	if !Empty(mobileMenuBreakpoint) && !Loose(S("959"), mobileMenuBreakpoint) {
		if Loose(S("custom"), mobileMenuBreakpoint) && !Empty(mobileMenuCustomBreakpoint) && !Loose(S("959"), mobileMenuCustomBreakpoint) {
			mobileMenuBreakpoint = mobileMenuCustomBreakpoint
		}
		css = cat(css, cat(S("@media (max-width: "), mobileMenuBreakpoint, S("px) {\n\t\t\t\t#top-bar-nav, #site-navigation-wrap, .oceanwp-social-menu, .after-header-content {display: none;}\n\t\t\t\t.center-logo #site-logo { float: none; position: absolute; left: 50%; padding: 0; -webkit-transform: translateX(-50%); transform: translateX(-50%); }\n\t\t\t\t#site-header.center-header #site-logo, .oceanwp-mobile-menu-icon, #oceanwp-cart-sidebar-wrap {display: block;}\n\t\t\t\tbody.vertical-header-style #outer-wrap {margin: 0 !important;}\n\t\t\t\t#site-header.vertical-header { position: relative; width: 100%; left: 0 !important; right: 0 !important; }\n\t\t\t\t#site-header.vertical-header .has-template > #site-logo { display: block; }\n\t\t\t\t#site-header.vertical-header #site-header-inner { display: -webkit-box; display: -webkit-flex; display: -ms-flexbox; display: flex; -webkit-align-items: center;\n\t\t\t\talign-items: center; padding: 0; max-width: 90%; }\n\t\t\t\t#site-header.vertical-header #site-header-inner > *:not(.oceanwp-mobile-menu-icon) { display: none; }\n\t\t\t\t#site-header.vertical-header #site-header-inner > * { padding: 0 !important; }\n\t\t\t\t#site-header.vertical-header #site-header-inner #site-logo { display: block; margin: 0; width: 50%; text-align: left; }\n\t\t\t\tbody.rtl #site-header.vertical-header #site-header-inner #site-logo { text-align: right; }\n\t\t\t\t#site-header.vertical-header #site-header-inner .oceanwp-mobile-menu-icon { width: 50%; text-align: right; }\n\t\t\t\tbody.rtl #site-header.vertical-header #site-header-inner .oceanwp-mobile-menu-icon { text-align: left; }\n\t\t\t\t#site-header.vertical-header .vertical-toggle, body.vertical-header-style.vh-closed #site-header.vertical-header .vertical-toggle { display: none; }\n\t\t\t\t#site-logo.has-responsive-logo .custom-logo-link { display: none; }\n\t\t\t\t#site-logo.has-responsive-logo .responsive-logo-link { display: block; }\n\t\t\t\t.is-sticky #site-logo.has-sticky-logo .responsive-logo-link { display: none; }\n\t\t\t\t.is-sticky #site-logo.has-responsive-logo .sticky-logo-link { display: block; }\n\t\t\t\t#top-bar.has-no-content #top-bar-social.top-bar-left, #top-bar.has-no-content #top-bar-social.top-bar-right {position: inherit; left: auto; right: auto; float: none; height: auto; line-height: 1.5em; margin-top: 0; text-align: center;}\n\t\t\t\t#top-bar.has-no-content #top-bar-social li {float: none; display: inline-block;}\n\t\t\t\t.owp-cart-overlay, #side-panel-wrap a.side-panel-btn { display: none !important; }\n\t\t\t\t#site-logo.has-responsive-logo a.site-logo-text { display: none; }\n\t\t\t}")))
		// Add mobile header height
		if !Loose(S("top"), headerStyle) && !Loose(S("medium"), headerStyle) && !Empty(mobileHeaderHeight) {
			if !Loose(S("custom"), headerStyle) {
				css = cat(css, cat(S("@media (max-width: "), mobileMenuBreakpoint, S("px) {#site-logo #site-logo-inner{height:"), mobileHeaderHeight, S("px;}}")))
			}
			css = cat(css, cat(S("@media (max-width: "), mobileMenuBreakpoint, S("px) {.oceanwp-mobile-menu-icon a,.oceanwp-mobile-menu-icon>button{line-height:"), mobileHeaderHeight, S("px;}}")))
		}
	}
	// Responsive logo max height
	if !Empty(responsiveLogoHeight) {
		css = cat(css, cat(S("#site-logo.has-responsive-logo .responsive-logo-link img{max-height:"), responsiveLogoHeight, S("px;}")))
	}
	// Drop down mobile menu max height
	if Loose(S("dropdown"), mobileStyle) && !Empty(dropdownMobileMenuMaxHeight) && !Loose(S("400"), dropdownMobileMenuMaxHeight) {
		css = cat(css, cat(S("#mobile-dropdown{max-height:"), dropdownMobileMenuMaxHeight, S("px;}")))
	}
	// Custom hamburger mobile menu button color
	if !Loose(S("default"), mod("ocean_mobile_menu_open_hamburger", S("default"))) && !Empty(mobileMenuOpenHamburgerColor) {
		css = cat(css, cat(S(".mobile-menu .hamburger-inner, .mobile-menu .hamburger-inner::before, .mobile-menu .hamburger-inner::after{background-color:"), mobileMenuOpenHamburgerColor, S(";}")))
	}
	// Mobile menu sidr close button background
	if !Empty(mobileMenuSidrCloseButtonBg) && !Loose(S("#f8f8f8"), mobileMenuSidrCloseButtonBg) {
		css = cat(css, cat(S("a.sidr-class-toggle-sidr-close, button.sidr-class-toggle-sidr-close{background-color:"), mobileMenuSidrCloseButtonBg, S(";}")))
	}
	// Mobile menu background
	if !Empty(mobileMenuSidrBackground) && !Loose(S("#ffffff"), mobileMenuSidrBackground) {
		css = cat(css, cat(S("#sidr, #mobile-dropdown{background-color:"), mobileMenuSidrBackground, S(";}")))
	}
	// Mobile menu borders color
	if !Empty(mobileMenuSidrBorders) && !Loose(S("rgba(0,0,0,0.035)"), mobileMenuSidrBorders) {
		css = cat(css, cat(S("#sidr li, #sidr ul, #mobile-dropdown ul li, #mobile-dropdown ul li ul{border-color:"), mobileMenuSidrBorders, S(";}")))
	}
	// Mobile menu links color
	if !Empty(mobileMenuLinks) && !Loose(S("#555555"), mobileMenuLinks) {
		css = cat(css, cat(S("body .sidr a, body .sidr-class-dropdown-toggle, #mobile-dropdown ul li a, #mobile-dropdown ul li > button.menu-link.dropdown-toggle, #mobile-dropdown ul li a .dropdown-toggle, .menu-item-has-children>.oceanwp-sub-menu-toggle:not(.oceanwp-sub-menu-toggle-vertical-header), #mobile-fullscreen ul li a, #mobile-fullscreen ul li > button.menu-link.dropdown-toggle, #mobile-fullscreen .oceanwp-social-menu.simple-social ul li a{color:"), mobileMenuLinks, S(";}")))
		css = cat(css, cat(S("#mobile-fullscreen a.close .close-icon-inner, #mobile-fullscreen a.close .close-icon-inner::after, #mobile-fullscreen button.close .close-icon-inner, #mobile-fullscreen button.close .close-icon-inner::after{background-color:"), mobileMenuLinks, S(";}")))
	}
	// Mobile menu links hover color
	if !Empty(mobileMenuLinksHover) && !Loose(S("#13aff0"), mobileMenuLinksHover) {
		css = cat(css, cat(S("body .sidr a:hover, body .sidr-class-dropdown-toggle:hover, .menu-item-has-children>.oceanwp-sub-menu-toggle:not(.oceanwp-sub-menu-toggle-vertical-header):hover, body .sidr-class-dropdown-toggle .fa, body .sidr-class-menu-item-has-children.active > a, body .sidr-class-menu-item-has-children.active > a > .sidr-class-dropdown-toggle, #mobile-dropdown ul li a:hover, #mobile-dropdown ul li > button.menu-link.dropdown-toggle:hover, #mobile-dropdown ul li > button.menu-link.dropdown-toggle:focus-visible, #mobile-dropdown ul li a .dropdown-toggle:hover, #mobile-dropdown .menu-item-has-children.active > a, #mobile-dropdown .menu-item-has-children.active > button.menu-link.dropdown-toggle, #mobile-dropdown .menu-item-has-children.active > a > .dropdown-toggle, #mobile-dropdown .menu-item-has-children.open-sub > button.menu-link.dropdown-toggle, #mobile-fullscreen ul li a:hover, #mobile-fullscreen ul li > button.menu-link.dropdown-toggle:hover, #mobile-fullscreen ul li > button.menu-link.dropdown-toggle:focus-visible, #mobile-fullscreen .menu-item-has-children.active > button.menu-link.dropdown-toggle, #mobile-fullscreen .menu-item-has-children.open-sub > button.menu-link.dropdown-toggle, #mobile-fullscreen .oceanwp-social-menu.simple-social ul li a:hover{color:"), mobileMenuLinksHover, S(";}")))
		css = cat(css, cat(S("#mobile-fullscreen a.close:hover .close-icon-inner, #mobile-fullscreen a.close:hover .close-icon-inner::after, #mobile-fullscreen button.close:hover .close-icon-inner, #mobile-fullscreen button.close:hover .close-icon-inner::after{background-color:"), mobileMenuLinksHover, S(";}")))
	}
	// Mobile menu dropdowns background color
	if !Empty(mobileMenuSidrDropdownsBg) && !Loose(S("rgba(0,0,0,0.02)"), mobileMenuSidrDropdownsBg) {
		css = cat(css, cat(S(".sidr-class-dropdown-menu ul, #mobile-dropdown ul li ul, #mobile-fullscreen ul ul.sub-menu{background-color:"), mobileMenuSidrDropdownsBg, S(";}")))
	}
	// Mobile menu search background color
	if !Empty(mobileMenuSidrSearchBg) {
		css = cat(css, cat(S("body .sidr-class-mobile-searchform input, #mobile-dropdown #mobile-menu-search form input{background-color:"), mobileMenuSidrSearchBg, S(";}")))
	}
	// Mobile menu search background color
	if !Empty(mobileMenuSidrSearchColor) && !Loose(S("#333333"), mobileMenuSidrSearchColor) {
		css = cat(css, cat(S("body .sidr-class-mobile-searchform input,body .sidr-class-mobile-searchform input:focus, #mobile-dropdown #mobile-menu-search form input, #mobile-fullscreen #mobile-search input, #mobile-fullscreen #mobile-search .search-text{color:"), mobileMenuSidrSearchColor, S(";}")))
	}
	// Mobile menu search border color
	if !Empty(mobileMenuSidrSearchBorderColor) && !Loose(S("#dddddd"), mobileMenuSidrSearchBorderColor) {
		css = cat(css, cat(S("body .sidr-class-mobile-searchform input, #mobile-dropdown #mobile-menu-search form input, #mobile-fullscreen #mobile-search input{border-color:"), mobileMenuSidrSearchBorderColor, S(";}")))
	}
	// Mobile menu search focus border color
	if !Empty(mobileMenuSidrSearchBorderColorFocus) && !Loose(S("#bbbbbb"), mobileMenuSidrSearchBorderColorFocus) {
		css = cat(css, cat(S("body .sidr-class-mobile-searchform input:focus, #mobile-dropdown #mobile-menu-search form input:focus, #mobile-fullscreen #mobile-search input:focus{border-color:"), mobileMenuSidrSearchBorderColorFocus, S(";}")))
	}
	// Full screen mobile menu search hover border color
	if Loose(S("fullscreen"), mobileStyle) && !Empty(fullScreenMobileMenuSearchBorderColorHover) && !Loose(S("#ffffff"), fullScreenMobileMenuSearchBorderColorHover) {
		css = cat(css, cat(S("#mobile-fullscreen #mobile-search input:hover{border-color:"), fullScreenMobileMenuSearchBorderColorHover, S(";}")))
	}
	// Mobile menu search border color
	if !Empty(mobileMenuSidrSearchButtonColor) && !Loose(S("#555555"), mobileMenuSidrSearchButtonColor) {
		css = cat(css, cat(S(".sidr-class-mobile-searchform button, #mobile-dropdown #mobile-menu-search form button{color:"), mobileMenuSidrSearchButtonColor, S(";}")))
		css = cat(css, cat(S(".sidr-class-mobile-searchform button .owp-icon use, #mobile-dropdown #mobile-menu-search form button .owp-icon use{stroke:"), mobileMenuSidrSearchButtonColor, S(";}")))
	}
	// Mobile menu search border color
	if !Empty(mobileMenuSidrSearchButtonHoverColor) && !Loose(S("#222222"), mobileMenuSidrSearchButtonHoverColor) {
		css = cat(css, cat(S(".sidr-class-mobile-searchform button:hover, #mobile-dropdown #mobile-menu-search form button:hover{color:"), mobileMenuSidrSearchButtonHoverColor, S(";}")))
		css = cat(css, cat(S(".sidr-class-mobile-searchform button:hover .owp-icon use, #mobile-dropdown #mobile-menu-search form button:hover .owp-icon use{stroke:"), mobileMenuSidrSearchButtonHoverColor, S(";}")))
	}
	// Full screen mobile menu background
	if Loose(S("fullscreen"), mobileStyle) && !Empty(fullScreenMobileMenuBg) && !Loose(S("rgba(0,0,0,0.9)"), fullScreenMobileMenuBg) {
		css = cat(css, cat(S("#mobile-fullscreen{background-color:"), fullScreenMobileMenuBg, S(";}")))
	}
	// Mobile menu links background color
	if Loose(S("fullscreen"), mobileStyle) && !Empty(fullScreenMobileMenuLinksBg) {
		css = cat(css, cat(S("#mobile-fullscreen ul > li > a, #mobile-fullscreen ul > li > button.menu-link.dropdown-toggle{background-color:"), fullScreenMobileMenuLinksBg, S(";}")))
	}
	// Mobile menu links hover background color
	if Loose(S("fullscreen"), mobileStyle) && !Empty(fullScreenMobileMenuLinksHoverBg) {
		css = cat(css, cat(S("#mobile-fullscreen ul > li > a:hover, #mobile-fullscreen ul > li > button.menu-link.dropdown-toggle:hover, #mobile-fullscreen ul > li > button.menu-link.dropdown-toggle:focus-visible{background-color:"), fullScreenMobileMenuLinksHoverBg, S(";}")))
	}
	// Return CSS.
	if !Empty(css) {
		output = cat(output, cat(S("/* Header */"), css))
	}
	// Return output css.
	return output
}

func cHeaderHeaderImageCSS(output V) V {
	var css, hasVideo, headerImage, headerImageAttachment, headerImagePosition, headerImageRepeat, headerImageSize V
	if oceanwpIsAccessibleHeaderVideoEnabled() {
		return output
	}
	// Global vars
	headerImage = get("get_header_image")
	hasVideo = B(true && is("has_header_video"))
	headerImagePosition = mod("ocean_header_image_position", false)
	headerImageAttachment = mod("ocean_header_image_attachment", false)
	headerImageRepeat = mod("ocean_header_image_repeat", false)
	headerImageSize = mod("ocean_header_image_size", false)
	// Define css var
	css = S("")
	// Get site background image
	if !Empty(headerImage) && !Truthy(hasVideo) {
		css = cat(css, cat(S("background-image:url("), S(escURL(headerImage.String())), S(");")))
	}
	// Get site background position
	if !Empty(headerImagePosition) && !Loose(S("initial"), headerImagePosition) {
		css = cat(css, cat(S("background-position:"), headerImagePosition, S(";")))
	}
	// Get site background attachment
	if !Empty(headerImageAttachment) && !Loose(S("initial"), headerImageAttachment) {
		css = cat(css, cat(S("background-attachment:"), headerImageAttachment, S(";")))
	}
	// Get site background repeat
	if !Empty(headerImageRepeat) && !Loose(S("initial"), headerImageRepeat) {
		css = cat(css, cat(S("background-repeat:"), headerImageRepeat, S(";")))
	}
	// Get site background size
	if !Empty(headerImageSize) && !Loose(S("initial"), headerImageSize) {
		css = cat(css, cat(S("background-size:"), headerImageSize, S(";")))
	}
	// Return CSS
	if is("has_header_image") && !Empty(css) {
		output = cat(output, cat(S("/* Header Image CSS */#site-header{"), css, S("}")))
	}
	// Return output css
	return output
}
