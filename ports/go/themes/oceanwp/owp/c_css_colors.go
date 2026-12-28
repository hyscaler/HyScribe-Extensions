// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/customizer/css-output/colors.php, translated by reference/transpile.py and checked by hand.

func cColorsGenerateCSS(output V) V {
	var backgroundColor, backgrounds, borders, boxedInnerBg, boxedOutsideBg, breadcrumbsLinkColor, breadcrumbsLinkColorHover, breadcrumbsSeperatorColor, breadcrumbsTextColor, css, hoverPrimary, hoverPrimaryColor, hoverPrimaryColorDefault, inputBackground, inputBorderColor, inputBorderColorFocus, inputLabelColor, inputPlaceholderColor, inputTextColor, key, linksColor, linksColorDefault, linksColorHover, linksColorHoverDefault, mainBorder, mainBorderColor, metaBreadcrumbsLinkColor, metaBreadcrumbsLinkColorHover, metaBreadcrumbsSeperatorColor, metaBreadcrumbsTextColor, pageHeaderTextColor, pageHeaderTitleColor, pageSubheading, pageSubheadingColor, pageTitleTypography, primaryColor, primaryColorDefault, separateOutsideBg, svgIcons, texts, themeButtonBg, themeButtonBgDefault, themeButtonBorderColor, themeButtonColor, themeButtonHoverBg, themeButtonHoverBgDefault, themeButtonHoverBorder, themeButtonHoverColor, typographyBody, typographyBodyColor, typographyH1, typographyH1Color, typographyH2, typographyH2Color, typographyH3, typographyH3Color, typographyH4, typographyH4Color, typographyH5, typographyH5Color, typographyH6, typographyH6Color, typographyHeadings, typographyHeadingsColor, val V
	primaryColorDefault = oceanwpGetThemeModDefault("ocean_primary_color", S("#13aff0"))
	primaryColor = mod("ocean_primary_color", primaryColorDefault)
	hoverPrimaryColorDefault = oceanwpGetThemeModDefault("ocean_hover_primary_color", S("#0b7cac"))
	hoverPrimaryColor = mod("ocean_hover_primary_color", hoverPrimaryColorDefault)
	mainBorderColor = mod("ocean_main_border_color", S("#e9e9e9"))
	backgroundColor = mod("ocean_background_color", S("#ffffff"))
	linksColorDefault = oceanwpGetThemeModDefault("ocean_links_color", S("#333333"))
	linksColor = mod("ocean_links_color", linksColorDefault)
	linksColorHoverDefault = oceanwpGetThemeModDefault("ocean_links_color_hover", S("#13aff0"))
	linksColorHover = mod("ocean_links_color_hover", linksColorHoverDefault)
	boxedOutsideBg = mod("ocean_boxed_outside_bg", S("#e9e9e9"))
	separateOutsideBg = mod("ocean_separate_outside_bg", S("#f1f1f1"))
	boxedInnerBg = mod("ocean_boxed_inner_bg", S("#ffffff"))
	themeButtonBgDefault = oceanwpGetThemeModDefault("ocean_theme_button_bg", S("#13aff0"))
	themeButtonBg = mod("ocean_theme_button_bg", themeButtonBgDefault)
	themeButtonHoverBgDefault = oceanwpGetThemeModDefault("ocean_theme_button_hover_bg", S("#0b7cac"))
	themeButtonHoverBg = mod("ocean_theme_button_hover_bg", themeButtonHoverBgDefault)
	themeButtonColor = mod("ocean_theme_button_color", S("#ffffff"))
	themeButtonHoverColor = mod("ocean_theme_button_hover_color", S("#ffffff"))
	themeButtonBorderColor = mod("ocean_theme_button_color", S("#ffffff"))
	themeButtonHoverBorder = mod("ocean_theme_button_hover_color", S("#ffffff"))
	inputBackground = mod("ocean_input_background", false)
	inputTextColor = mod("ocean_input_color", S("#333333"))
	inputPlaceholderColor = mod("ocean_input_placeholder", false)
	inputLabelColor = mod("ocean_label_color", S("#929292"))
	inputBorderColor = mod("ocean_input_border_color", S("#dddddd"))
	inputBorderColorFocus = mod("ocean_input_border_color_focus", S("#bbbbbb"))
	pageTitleTypography = mod("page_title_typography", false)
	pageHeaderTitleColor = cIf(pageTitleTypography.Isset("color"), pageTitleTypography.Get("color"), S(""))
	pageHeaderTextColor = mod("ocean_page_header_title_color", false)
	pageSubheading = mod("page_subheading_typography", false)
	pageSubheadingColor = cIf(pageSubheading.Isset("color"), pageSubheading.Get("color"), S(""))
	breadcrumbsTextColor = mod("ocean_breadcrumbs_text_color", S("#c6c6c6"))
	breadcrumbsSeperatorColor = mod("ocean_breadcrumbs_seperator_color", S("#c6c6c6"))
	breadcrumbsLinkColor = mod("ocean_breadcrumbs_link_color", S("#333333"))
	breadcrumbsLinkColorHover = mod("ocean_breadcrumbs_link_color_hover", S("#13aff0"))
	// Meta.
	metaBreadcrumbsTextColor = cSanitizeHexColor(cPostMeta(S("ocean_breadcrumbs_color")))
	metaBreadcrumbsSeperatorColor = cSanitizeHexColor(cPostMeta(S("ocean_breadcrumbs_separator_color")))
	metaBreadcrumbsLinkColor = cSanitizeHexColor(cPostMeta(S("ocean_breadcrumbs_links_color")))
	metaBreadcrumbsLinkColorHover = cSanitizeHexColor(cPostMeta(S("ocean_breadcrumbs_links_hover_color")))
	typographyBody = mod("body_typography", false)
	typographyBodyColor = cIf(typographyBody.Isset("color"), typographyBody.Get("color"), S(""))
	typographyHeadings = mod("headings_typography", false)
	typographyHeadingsColor = cIf(typographyHeadings.Isset("color"), typographyHeadings.Get("color"), S(""))
	typographyH1 = mod("heading_h1_typography", false)
	typographyH1Color = cIf(typographyH1.Isset("color"), typographyH1.Get("color"), S(""))
	typographyH2 = mod("heading_h2_typography", false)
	typographyH2Color = cIf(typographyH2.Isset("color"), typographyH2.Get("color"), S(""))
	typographyH3 = mod("heading_h3_typography", false)
	typographyH3Color = cIf(typographyH3.Isset("color"), typographyH3.Get("color"), S(""))
	typographyH4 = mod("heading_h4_typography", false)
	typographyH4Color = cIf(typographyH4.Isset("color"), typographyH4.Get("color"), S(""))
	typographyH5 = mod("heading_h5_typography", false)
	typographyH5Color = cIf(typographyH5.Isset("color"), typographyH5.Get("color"), S(""))
	typographyH6 = mod("heading_h6_typography", false)
	typographyH6Color = cIf(typographyH6.Isset("color"), typographyH6.Get("color"), S(""))
	css = S("")
	texts = oceanPrimaryColorSelector(S("texts"))
	svgIcons = oceanPrimaryColorSelector(S("svg_icons"))
	backgrounds = oceanPrimaryColorSelector(S("backgrounds"))
	borders = oceanPrimaryColorSelector(S("borders"))
	// Get hover primary color arrays.
	hoverPrimary = oceanPrimaryColorHoverSelector(S("hover"))
	// Get hover primary color arrays.
	mainBorder = oceanMainBorderSelector()
	// Texts.
	if !Empty(texts) && !Loose(primaryColorDefault, primaryColor) {
		css = cat(css, cat(S(cImplode(S(",").String(), texts)), S("{color:"), primaryColor, S(";}")))
		css = cat(css, cat(S(cImplode(S(",").String(), svgIcons)), S("{stroke:"), primaryColor, S(";}")))
	}
	// Backgrounds.
	if !Empty(backgrounds) && !Loose(primaryColorDefault, primaryColor) {
		css = cat(css, cat(S(cImplode(S(",").String(), backgrounds)), S("{background-color:"), primaryColor, S(";}")))
	}
	if !Empty(borders) && !Loose(primaryColorDefault, primaryColor) {
		for i, item := range borders.Values() {
			key = S(borders.A.Keys[i])
			val = item
			if val.IsArray() {
				css = cat(css, cat(key, S("{")))
				// foreach ( $val as $key => $val ) walks the array $val held when it began.
				for _, side := range val.Values() {
					css = cat(css, cat(S("border-"), side, S("-color:"), primaryColor, S(";")))
				}
				css = cat(css, S("}"))
			} else {
				css = cat(css, cat(val, S("{border-color:"), primaryColor, S(";}")))
			}
		}
	}
	// Hover primary color.
	if !Empty(hoverPrimary) && !Loose(hoverPrimaryColorDefault, hoverPrimaryColor) {
		css = cat(css, cat(S(cImplode(S(",").String(), hoverPrimary)), S("{background-color:"), hoverPrimaryColor, S(";}")))
	}
	// Main border color.
	if !Empty(mainBorder) && !Loose(S("#e9e9e9"), mainBorderColor) {
		css = cat(css, cat(S(cImplode(S(",").String(), mainBorder)), S("{border-color:"), mainBorderColor, S(";}")))
	}
	// Get site background color.
	if !Empty(backgroundColor) && !Loose(S("#ffffff"), backgroundColor) {
		css = cat(css, cat(S("body, .separate-layout, .has-parallax-footer:not(.separate-layout) #main{background-color:"), backgroundColor, S(";}")))
	}
	// Links color.
	if !Empty(linksColor) && !Loose(linksColorDefault, linksColor) {
		css = cat(css, cat(S("a{color:"), linksColor, S(";}")))
		css = cat(css, cat(S("a .owp-icon use {stroke:"), linksColor, S(";}")))
	}
	// Links color hover.
	if !Empty(linksColorHover) && !Loose(linksColorHoverDefault, linksColorHover) {
		css = cat(css, cat(S("a:hover{color:"), linksColorHover, S(";}")))
		css = cat(css, cat(S("a:hover .owp-icon use {stroke:"), linksColorHover, S(";}")))
	}
	// Boxed outside background.
	if !Empty(boxedOutsideBg) && !Loose(S("#e9e9e9"), boxedOutsideBg) {
		css = cat(css, cat(S(".boxed-layout{background-color:"), boxedOutsideBg, S(";}")))
	}
	// Separate outside background.
	if !Empty(separateOutsideBg) && !Loose(S("#f1f1f1"), separateOutsideBg) {
		css = cat(css, cat(S(".separate-layout, .has-parallax-footer.separate-layout #main{background-color:"), separateOutsideBg, S(";}")))
	}
	// Boxed inner background.
	if !Empty(boxedInnerBg) && !Loose(S("#ffffff"), boxedInnerBg) {
		css = cat(css, cat(S(".boxed-layout #wrap, .separate-layout .content-area, .separate-layout .widget-area .sidebar-box, body.separate-blog.separate-layout #blog-entries > *, body.separate-blog.separate-layout .oceanwp-pagination, body.separate-blog.separate-layout .blog-entry.grid-entry .blog-entry-inner, .has-parallax-footer:not(.separate-layout) #main{background-color:"), boxedInnerBg, S(";}")))
	}
	// Theme buttons background color.
	if !Empty(themeButtonBg) && !Loose(themeButtonBgDefault, themeButtonBg) {
		css = cat(css, cat(S("body .theme-button,body input[type=\"submit\"],body button[type=\"submit\"],body button,body .button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button,.woocommerce-cart .wp-element-button,.woocommerce-checkout .wp-element-button,.wp-block-button__link{background-color:"), themeButtonBg, S(";}")))
	}
	// Theme buttons background color.
	if !Empty(themeButtonHoverBg) && !Loose(themeButtonHoverBgDefault, themeButtonHoverBg) {
		css = cat(css, cat(S("body .theme-button:hover,body input[type=\"submit\"]:hover,body button[type=\"submit\"]:hover,body button:hover,body .button:hover, body div.wpforms-container-full .wpforms-form input[type=submit]:hover, body div.wpforms-container-full .wpforms-form input[type=submit]:active, body div.wpforms-container-full .wpforms-form button[type=submit]:hover, body div.wpforms-container-full .wpforms-form button[type=submit]:active, body div.wpforms-container-full .wpforms-form .wpforms-page-button:hover, body div.wpforms-container-full .wpforms-form .wpforms-page-button:active,.woocommerce-cart .wp-element-button:hover,.woocommerce-checkout .wp-element-button:hover,.wp-block-button__link:hover{background-color:"), themeButtonHoverBg, S(";}")))
	}
	// Theme buttons text color.
	if !Empty(themeButtonColor) && !Loose(S("#ffffff"), themeButtonColor) {
		css = cat(css, cat(S("body .theme-button,body input[type=\"submit\"],body button[type=\"submit\"],body button,body .button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button,.woocommerce-cart .wp-element-button,.woocommerce-checkout .wp-element-button,.wp-block-button__link{color:"), themeButtonColor, S(";}")))
	}
	// Theme buttons text hover color.
	if !Empty(themeButtonHoverColor) && !Loose(S("#ffffff"), themeButtonHoverColor) {
		css = cat(css, cat(S("body .theme-button:hover,body input[type=\"submit\"]:hover,body button[type=\"submit\"]:hover,body button:hover,body .button:hover, body div.wpforms-container-full .wpforms-form input[type=submit]:hover, body div.wpforms-container-full .wpforms-form input[type=submit]:active, body div.wpforms-container-full .wpforms-form button[type=submit]:hover, body div.wpforms-container-full .wpforms-form button[type=submit]:active, body div.wpforms-container-full .wpforms-form .wpforms-page-button:hover, body div.wpforms-container-full .wpforms-form .wpforms-page-button:active,.woocommerce-cart .wp-element-button:hover,.woocommerce-checkout .wp-element-button:hover,.wp-block-button__link:hover{color:"), themeButtonBorderColor, S(";}")))
	}
	// Theme buttons border color.
	if !Empty(themeButtonBorderColor) && !Loose(S(""), themeButtonBorderColor) {
		css = cat(css, cat(S("body .theme-button,body input[type=\"submit\"],body button[type=\"submit\"],body button,body .button, body div.wpforms-container-full .wpforms-form input[type=submit], body div.wpforms-container-full .wpforms-form button[type=submit], body div.wpforms-container-full .wpforms-form .wpforms-page-button,.woocommerce-cart .wp-element-button,.woocommerce-checkout .wp-element-button,.wp-block-button__link{border-color:"), themeButtonColor, S(";}")))
	}
	// Theme buttons border hover color.
	if !Empty(themeButtonHoverBorder) && !Loose(S(""), themeButtonHoverBorder) {
		css = cat(css, cat(S("body .theme-button:hover,body input[type=\"submit\"]:hover,body button[type=\"submit\"]:hover,body button:hover,body .button:hover, body div.wpforms-container-full .wpforms-form input[type=submit]:hover, body div.wpforms-container-full .wpforms-form input[type=submit]:active, body div.wpforms-container-full .wpforms-form button[type=submit]:hover, body div.wpforms-container-full .wpforms-form button[type=submit]:active, body div.wpforms-container-full .wpforms-form .wpforms-page-button:hover, body div.wpforms-container-full .wpforms-form .wpforms-page-button:active,.woocommerce-cart .wp-element-button:hover,.woocommerce-checkout .wp-element-button:hover,.wp-block-button__link:hover{border-color:"), themeButtonHoverBorder, S(";}")))
	}
	// Input border color.
	if !Empty(inputBorderColor) && !Loose(S("#dddddd"), inputBorderColor) {
		css = cat(css, cat(S("form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea,.select2-container .select2-choice, .woocommerce .woocommerce-checkout .select2-container--default .select2-selection--single{border-color:"), inputBorderColor, S(";}")))
		css = cat(css, cat(S("body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{border-color:"), inputBorderColor, S(";}")))
	}
	// Input border color focus.
	if !Empty(inputBorderColorFocus) && !Loose(S("#bbbbbb"), inputBorderColorFocus) {
		css = cat(css, cat(S("form input[type=\"text\"]:focus,form input[type=\"password\"]:focus,form input[type=\"email\"]:focus,form input[type=\"tel\"]:focus,form input[type=\"url\"]:focus,form input[type=\"search\"]:focus,form textarea:focus,.select2-drop-active,.select2-dropdown-open.select2-drop-above .select2-choice,.select2-dropdown-open.select2-drop-above .select2-choices,.select2-drop.select2-drop-above.select2-drop-active,.select2-container-active .select2-choice,.select2-container-active .select2-choices{border-color:"), inputBorderColorFocus, S(";}")))
		css = cat(css, cat(S("body div.wpforms-container-full .wpforms-form input:focus, body div.wpforms-container-full .wpforms-form textarea:focus, body div.wpforms-container-full .wpforms-form select:focus{border-color:"), inputBorderColorFocus, S(";}")))
	}
	// Input border background.
	if !Empty(inputBackground) {
		css = cat(css, cat(S("form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea, .woocommerce .woocommerce-checkout .select2-container--default .select2-selection--single{background-color:"), inputBackground, S(";}")))
		css = cat(css, cat(S("body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{background-color:"), inputBackground, S(";}")))
	}
	// Input text color.
	if !Empty(inputTextColor) && !Loose(S("#333333"), inputTextColor) {
		css = cat(css, cat(S("form input[type=\"text\"], form input[type=\"password\"], form input[type=\"email\"], form input[type=\"url\"], form input[type=\"date\"], form input[type=\"month\"], form input[type=\"time\"], form input[type=\"datetime\"], form input[type=\"datetime-local\"], form input[type=\"week\"], form input[type=\"number\"], form input[type=\"search\"], form input[type=\"tel\"], form input[type=\"color\"], form select, form textarea{color:"), inputTextColor, S(";}")))
		css = cat(css, cat(S("body div.wpforms-container-full .wpforms-form input[type=date], body div.wpforms-container-full .wpforms-form input[type=datetime], body div.wpforms-container-full .wpforms-form input[type=datetime-local], body div.wpforms-container-full .wpforms-form input[type=email], body div.wpforms-container-full .wpforms-form input[type=month], body div.wpforms-container-full .wpforms-form input[type=number], body div.wpforms-container-full .wpforms-form input[type=password], body div.wpforms-container-full .wpforms-form input[type=range], body div.wpforms-container-full .wpforms-form input[type=search], body div.wpforms-container-full .wpforms-form input[type=tel], body div.wpforms-container-full .wpforms-form input[type=text], body div.wpforms-container-full .wpforms-form input[type=time], body div.wpforms-container-full .wpforms-form input[type=url], body div.wpforms-container-full .wpforms-form input[type=week], body div.wpforms-container-full .wpforms-form select, body div.wpforms-container-full .wpforms-form textarea{color:"), inputTextColor, S(";}")))
	}
	// Input label color.
	if !Empty(inputLabelColor) && !Loose(S("#929292"), inputLabelColor) {
		css = cat(css, cat(S("label, body div.wpforms-container-full .wpforms-form .wpforms-field-label{color:"), inputLabelColor, S(";}")))
	}
	// Input placeholder color.
	if !Empty(inputPlaceholderColor) && !Loose(S(""), inputPlaceholderColor) {
		css = cat(css, cat(S("form input[type=\"text\"]::placeholder, form input[type=\"password\"]::placeholder, form input[type=\"email\"]::placeholder, form input[type=\"url\"]::placeholder, form input[type=\"date\"]::placeholder, form input[type=\"month\"]::placeholder, form input[type=\"time\"]::placeholder, form input[type=\"datetime\"]::placeholder, form input[type=\"datetime-local\"]::placeholder, form input[type=\"week\"]::placeholder, form input[type=\"number\"]::placeholder, form input[type=\"search\"]::placeholder, form input[type=\"tel\"]::placeholder, form input[type=\"color\"]::placeholder, form select::placeholder, form textarea::placeholder{color:"), inputPlaceholderColor, S(";}")))
		css = cat(css, cat(S("body div.wpforms-container-full .wpforms-form input[type=date]::placeholder, body div.wpforms-container-full .wpforms-form input[type=datetime]::placeholder, body div.wpforms-container-full .wpforms-form input[type=datetime-local]::placeholder, body div.wpforms-container-full .wpforms-form input[type=email]::placeholder, body div.wpforms-container-full .wpforms-form input[type=month]::placeholder, body div.wpforms-container-full .wpforms-form input[type=number]::placeholder, body div.wpforms-container-full .wpforms-form input[type=password]::placeholder, body div.wpforms-container-full .wpforms-form input[type=range]::placeholder, body div.wpforms-container-full .wpforms-form input[type=search]::placeholder, body div.wpforms-container-full .wpforms-form input[type=tel]::placeholder, body div.wpforms-container-full .wpforms-form input[type=text]::placeholder, body div.wpforms-container-full .wpforms-form input[type=time]::placeholder, body div.wpforms-container-full .wpforms-form input[type=url]::placeholder, body div.wpforms-container-full .wpforms-form input[type=week]::placeholder, body div.wpforms-container-full .wpforms-form select::placeholder, body div.wpforms-container-full .wpforms-form textarea::placeholder{color:"), inputPlaceholderColor, S(";}")))
	}
	// Page header color.
	if !Empty(pageHeaderTitleColor) && !Loose(S("#f5f5f5"), pageHeaderTitleColor) {
		css = cat(css, cat(S(".page-header{color:"), pageHeaderTitleColor, S(";}")))
	}
	// Page header color.
	if !Empty(pageHeaderTextColor) {
		css = cat(css, cat(S(".page-header .page-header-title, .page-header.background-image-page-header .page-header-title {color:"), pageHeaderTextColor, S(";}")))
	}
	// Page header subtitle color.
	if !Empty(pageSubheadingColor) && !Loose(S(""), pageSubheadingColor) {
		css = cat(css, cat(S(".page-header .page-subheading {color:"), pageSubheadingColor, S(";}")))
	}
	// Breadcrumbs text color.
	if !Empty(breadcrumbsTextColor) && !Loose(S("#c6c6c6"), breadcrumbsTextColor) {
		css = cat(css, cat(S(".site-breadcrumbs, .background-image-page-header .site-breadcrumbs{color:"), breadcrumbsTextColor, S(";}")))
	}
	// Breadcrumbs seperator color.
	if !Empty(breadcrumbsSeperatorColor) && !Loose(S("#c6c6c6"), breadcrumbsSeperatorColor) {
		css = cat(css, cat(S(".site-breadcrumbs ul li .breadcrumb-sep, .site-breadcrumbs ol li .breadcrumb-sep{color:"), breadcrumbsSeperatorColor, S(";}")))
	}
	// Breadcrumbs link color.
	if !Empty(breadcrumbsLinkColor) && !Loose(S("#333333"), breadcrumbsLinkColor) {
		css = cat(css, cat(S(".site-breadcrumbs a, .background-image-page-header .site-breadcrumbs a{color:"), breadcrumbsLinkColor, S(";}")))
		css = cat(css, cat(S(".site-breadcrumbs a .owp-icon use, .background-image-page-header .site-breadcrumbs a .owp-icon use{stroke:"), breadcrumbsLinkColor, S(";}")))
	}
	// Breadcrumbs link hover color.
	if !Empty(breadcrumbsLinkColorHover) && !Loose(S("#13aff0"), breadcrumbsLinkColorHover) {
		css = cat(css, cat(S(".site-breadcrumbs a:hover, .background-image-page-header .site-breadcrumbs a:hover{color:"), breadcrumbsLinkColorHover, S(";}")))
		css = cat(css, cat(S(".site-breadcrumbs a:hover .owp-icon use, .background-image-page-header .site-breadcrumbs a:hover .owp-icon use{stroke:"), breadcrumbsLinkColorHover, S(";}")))
	}
	// Meta breadcrumbs text color.
	if !Empty(metaBreadcrumbsTextColor) {
		css = cat(css, cat(S(".site-breadcrumbs, .background-image-page-header .site-breadcrumbs{color:"), metaBreadcrumbsTextColor, S(";}")))
	}
	// Meta breadcrumbs seperator color.
	if !Empty(metaBreadcrumbsSeperatorColor) {
		css = cat(css, cat(S(".site-breadcrumbs ul li .breadcrumb-sep, .site-breadcrumbs ol li .breadcrumb-sep{color:"), metaBreadcrumbsSeperatorColor, S(";}")))
	}
	// Meta breadcrumbs link color.
	if !Empty(metaBreadcrumbsLinkColor) {
		css = cat(css, cat(S(".site-breadcrumbs a, .background-image-page-header .site-breadcrumbs a{color:"), metaBreadcrumbsLinkColor, S(";}")))
		css = cat(css, cat(S(".site-breadcrumbs a .owp-icon use, .background-image-page-header .site-breadcrumbs a .owp-icon use{stroke:"), metaBreadcrumbsLinkColor, S(";}")))
	}
	// Meta breadcrumbs link hover color.
	if !Empty(metaBreadcrumbsLinkColorHover) {
		css = cat(css, cat(S(".site-breadcrumbs a:hover, .background-image-page-header .site-breadcrumbs a:hover{color:"), metaBreadcrumbsLinkColorHover, S(";}")))
		css = cat(css, cat(S(".site-breadcrumbs a:hover .owp-icon use, .background-image-page-header .site-breadcrumbs a:hover .owp-icon use{stroke:"), metaBreadcrumbsLinkColorHover, S(";}")))
	}
	if !Empty(typographyBodyColor) && !Loose(S("#929292"), typographyBodyColor) {
		css = cat(css, cat(S("body {color:"), typographyBodyColor, S(";}")))
	}
	if !Empty(typographyHeadingsColor) && !Loose(S(""), typographyHeadingsColor) {
		css = cat(css, cat(S("h1,h2,h3,h4,h5,h6,.theme-heading,.widget-title,.oceanwp-widget-recent-posts-title,.comment-reply-title,.entry-title,.sidebar-box .widget-title {color:"), typographyHeadingsColor, S(";}")))
	}
	if !Empty(typographyH1Color) && !Loose(S(""), typographyH1Color) {
		css = cat(css, cat(S("h1 {color:"), typographyH1Color, S(";}")))
	}
	if !Empty(typographyH2Color) && !Loose(S(""), typographyH2Color) {
		css = cat(css, cat(S("h2 {color:"), typographyH2Color, S(";}")))
	}
	if !Empty(typographyH3Color) && !Loose(S(""), typographyH3Color) {
		css = cat(css, cat(S("h3 {color:"), typographyH3Color, S(";}")))
	}
	if !Empty(typographyH4Color) && !Loose(S(""), typographyH4Color) {
		css = cat(css, cat(S("h4 {color:"), typographyH4Color, S(";}")))
	}
	if !Empty(typographyH5Color) && !Loose(S(""), typographyH5Color) {
		css = cat(css, cat(S("h5 {color:"), typographyH5Color, S(";}")))
	}
	if !Empty(typographyH6Color) && !Loose(S(""), typographyH6Color) {
		css = cat(css, cat(S("h6 {color:"), typographyH6Color, S(";}")))
	}
	// Return CSS.
	if !Empty(css) {
		output = cat(output, cat(S("/* Colors */"), css))
	}
	// Return output css.
	return output
}
