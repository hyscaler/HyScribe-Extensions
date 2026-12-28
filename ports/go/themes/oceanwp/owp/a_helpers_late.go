// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/helpers.php from line 4205: translations, social options, template
// contents, schema markup, attributes, the mobile search and the header
// accessibility helpers (lines 5731 to 6075).

// aRegisterLate adds the hooks of inc/helpers.php after line 4205 that the
// header owns, in its order; registerHeader calls it.
func aRegisterLate() {
	// helpers.php:5270 adds mobile_menu_search_icon on wp, which adds these
	// two (helpers.php:5266 and 5267) when the mobile search is on.
	action("ocean_after_mobile_icon", 10, 1, func([]V) {
		if aMobileSearchHooked() {
			oceanwpMobileSearchIcon()
		}
	})
	action("ocean_mobile_menu_icon_after", 10, 1, func([]V) {
		if aMobileSearchHooked() {
			oceanwpMobileSearchFormHtml()
		}
	})
	// helpers.php:6046
	filter("header_video_settings", 10, 1, func(a []V) V { return oceanwpHeaderVideoControls(a[0]) })
}

// oceanwpTmTranslation is oceanwp_tm_translation(): the value as it is,
// Polylang being left out.
func oceanwpTmTranslation(id string, val V) V { return val }

// aSocialNames are oceanwp_social_options()'s networks: key, label and icon.
var aSocialNames = [...][3]string{
	{"twitter", "X", "twitter"},
	{"facebook", "Facebook", "facebook"},
	{"facebook_group", "Facebook Group", "facebook"},
	{"slack", "Slack", "slack"},
	{"threads", "Threads", "threads"},
	{"pinterest", "Pinterest", "pinterest"},
	{"dribbble", "Dribbble", "dribbble"},
	{"vk", "VK", "vk"},
	{"instagram", "Instagram", "instagram"},
	{"linkedin", "LinkedIn", "linkedin"},
	{"tumblr", "Tumblr", "tumblr"},
	{"github", "Github", "github"},
	{"flickr", "Flickr", "flickr"},
	{"skype", "Skype", "skype"},
	{"youtube", "Youtube", "youtube"},
	{"vimeo", "Vimeo", "vimeo"},
	{"bluesky", "BlueSky", "bluesky"},
	{"vine", "Vine", "vine"},
	{"xing", "Xing", "xing"},
	{"yelp", "Yelp", "yelp"},
	{"rss", "RSS", "rss"},
	{"email", "Email", "envelope"},
	{"tiktok", "TikTok", "tiktok"},
	{"medium", "Medium", "medium"},
	{"telegram", "Telegram", "telegram"},
	{"twitch", "Twitch", "twitch"},
	{"line", "Line", "line"},
	{"qq", "QQ", "qq"},
	{"discord", "Discord", "discord"},
	{"mastodon", "Mastodon", "mastodon"},
}

// oceanwpSocialOptions is oceanwp_social_options().
func oceanwpSocialOptions() V {
	options := NewArray()
	for _, s := range aSocialNames {
		options.Set(s[0], Map("label", escHTML__(s[1]), "icon_class", oceanwpIcon(s[2], "", "", "", true, false)))
	}
	return applyFilters("ocean_social_options", options)
}

// oceanwpSidrMenuSource is oceanwp_sidr_menu_source(): null when the mobile
// menu style is not sidebar.
func oceanwpSidrMenuSource() V {
	if oceanwpMobileMenuStyle() != "sidebar" {
		return none
	}
	items := NewArray()
	if Truthy(mod("ocean_mobile_menu_close_btn", true)) {
		items.Set("sidrclose", S("#sidr-close"))
	}
	if is("has_nav_menu", S("mobile_menu")) {
		items.Set("mobile-nav", S("#mobile-nav"))
	} else if oceanwpMobileMenuStyle() == "sidebar" {
		items.Set("mobile-nav", S("#mobile-nav"))
		if is("has_nav_menu", S("topbar_menu")) {
			items.Set("top-nav", S("#top-bar-nav"))
		}
	} else {
		items.Set("nav", S("#site-navigation"))
		if is("has_nav_menu", S("topbar_menu")) {
			items.Set("top-nav", S("#top-bar-nav"))
		}
	}
	if !Loose(S("full_screen"), S(oceanwpHeaderStyle())) {
		if Truthy(mod("ocean_menu_social", false)) && Truthy(mod("ocean_menu_social_profiles", nil)) {
			items.Set("social", S("#site-header .oceanwp-social-menu"))
		}
	}
	if Truthy(mod("ocean_mobile_menu_search", true)) {
		items.Set("search", S("#mobile-menu-search"))
	}
	return S(aImplode(", ", applyFilters("ocean_mobile_menu_source", items)))
}

// oceanwpHeaderTemplateContent is oceanwp_header_template_content():
// false unless the header style is custom.
func oceanwpHeaderTemplateContent() V {
	if !Loose(S("custom"), S(oceanwpHeaderStyle())) {
		return B(false)
	}
	return applyFilters("ocean_header_template_content", aPostContent(oceanwpCustomHeaderTemplate()))
}

// oceanwpSocialMenuContent is oceanwp_social_menu_content().
func oceanwpSocialMenuContent() V {
	return applyFilters("oceanwp_social_menu_content", aPostContent(mod("ocean_menu_social_template", nil)))
}

// oceanwpTopbarTemplateContent is oceanwp_topbar_template_content().
func oceanwpTopbarTemplateContent() V {
	return applyFilters("oceanwp_topbar_template_content", aPostContent(mod("ocean_top_bar_template", nil)))
}

// oceanwpTopBarSocialAltContent is oceanwp_top_bar_social_alt_content().
func oceanwpTopBarSocialAltContent() V {
	content := mod("ocean_top_bar_social_alt", nil)
	if t := mod("ocean_top_bar_social_alt_template", nil); !Empty(t) {
		content = t
	}
	return applyFilters("oceanwp_top_bar_social_alt_content", aPostContent(content))
}

// aSchema are oceanwp_get_schema_markup()'s locations but html and main.
var aSchema = map[string]string{
	"header":          `itemscope="itemscope" itemtype="https://schema.org/WPHeader"`,
	"logo":            `itemscope itemtype="https://schema.org/Brand"`,
	"site_navigation": `itemscope="itemscope" itemtype="https://schema.org/SiteNavigationElement"`,
	"sidebar":         `itemscope="itemscope" itemtype="https://schema.org/WPSideBar"`,
	"footer":          `itemscope="itemscope" itemtype="https://schema.org/WPFooter"`,
	"headline":        `itemprop="headline"`,
	"blog_posting":    `itemscope="itemscope" itemtype="https://schema.org/BlogPosting"`,
	"entry_content":   `itemprop="text"`,
	"publish_date":    `itemprop="datePublished"`,
	"modified_date":   `itemprop="dateModified"`,
	"author_name":     `itemprop="name"`,
	"author_link":     `itemprop="author" itemscope="itemscope" itemtype="https://schema.org/Person"`,
	"item":            `itemprop="item"`,
	"url":             `itemprop="url"`,
	"position":        `itemprop="position"`,
	"image":           `itemprop="image"`,
}

// oceanwpGetSchemaMarkup is oceanwp_get_schema_markup( $location ): "" when
// the markup is off, as PHP answers null.
func oceanwpGetSchemaMarkup(location string) string {
	if !Truthy(mod("ocean_schema_markup", true)) {
		return ""
	}
	if location == "html" {
		schema := `itemscope="itemscope" itemtype="https://schema.org/WebPage"`
		switch {
		case is("is_home") || is("is_front_page"):
		case is("is_category") || is("is_tag"):
			schema = `itemscope="itemscope" itemtype="https://schema.org/Blog"`
		case is("is_singular", S("post")):
			schema = `itemscope="itemscope" itemtype="https://schema.org/Article"`
		default:
			// is_page() and the rest answer WebPage.
			is("is_page")
		}
		return applyFilters("oceanwp_schema_location_html", S(schema)).String()
	}
	return " " + applyFilters("ocean_schema_markup", S(aSchema[location])).String()
}

// oceanwpSchemaMarkup is oceanwp_schema_markup( $location ).
func oceanwpSchemaMarkup(location string) { w(oceanwpGetSchemaMarkup(location)) }

// aMobileSearchStyle is the mobile search style, "disabled" when empty.
func aMobileSearchStyle() string {
	style := oceanwpMobileMenuSearchStyle()
	if style == "" || style == "0" {
		style = "disabled"
	}
	return style
}

// aMobileSearchHooked is whether mobile_menu_search_icon() adds the mobile
// search's two callbacks on wp.
func aMobileSearchHooked() bool {
	return once("a_mobile_search", func() V {
		return B(aMobileSearchStyle() != "disabled" && oceanwpHeaderStyle() != "vertical")
	}).I != 0
}

// oceanwpMobileSearchIcon is oceanwp_mobile_search_icon().
func oceanwpMobileSearchIcon() {
	searchStyle := aMobileSearchStyle()
	if searchStyle == "disabled" || oceanwpHeaderStyle() == "vertical" {
		return
	}
	class := ""
	switch {
	case Loose(S("drop_down"), S(searchStyle)):
		class = "dropdown"
	case Loose(S("overlay"), S(searchStyle)):
		class = "overlay"
	}
	anchor := EscHTML(oceanwpThemeStrings("owp-string-mobile-search-anchor"))
	a11y := oceanwpIsAccessibilityFeatureEnabled("ocean_accessibility_header_search_tags", none)
	ariaLabel := oceanwpThemeStrings("owp-string-mobile-search")
	target := "icon-searchform-" + class
	ariaAttrs := sprintf(`aria-label="%s" aria-expanded="false" aria-controls="%s"`, EscHTML(ariaLabel), EscHTML(target))
	tag, attrs := "a", ""
	if a11y {
		tag = "button"
		attrs = `type="button" class="search-icon-` + EscHTML(class) + `" ` + ariaAttrs
	} else {
		attrs = sprintf(`href="%s" class="search-icon-%s" %s`, escURL(oceanGetSiteNameAnchors(anchor)), EscHTML(class), ariaAttrs)
	}
	w("\r\n\t<", tag, " ", attrs, ">\r\n\t\t")
	w(oceanwpIcon("search", "", "", "", true, false))
	w("\t</", tag, ">\r\n\r\n\t")
}

// oceanwpMobileSearchFormHtml is oceanwp_mobile_search_form_html().
func oceanwpMobileSearchFormHtml() {
	searchStyle := aMobileSearchStyle()
	postType := mod("ocean_menu_search_source", "any")
	id := oceanwpUniqueId("ocean-mobile-search-")
	if searchStyle == "disabled" || oceanwpHeaderStyle() == "vertical" {
		return
	}
	class := ""
	switch {
	case Loose(S("drop_down"), S(searchStyle)):
		class = "dropdown"
	case Loose(S("header_replace"), S(searchStyle)), Loose(S("overlay"), S(searchStyle)):
		class = "overlay"
	}
	anchor := EscHTML(oceanwpThemeStrings("owp-string-mh-search-close-anchor"))
	a11y := oceanwpIsAccessibilityFeatureEnabled("ocean_accessibility_header_search_tags", none)
	displayLabel := oceanwpIsAccessibilityFeatureEnabled("ocean_display_header_search_form_label", none)
	customLabel := mod("ocean_custom_header_search_form_label", __("Search this website"))
	formAria := oceanwpThemeStrings("owp-string-search-form-label")
	inputAria := oceanwpThemeStrings("owp-string-search-field")
	closeNotice := oceanwpThemeStrings("owp-string-esc-close-notice")
	closeLabel := oceanwpThemeStrings("owp-string-close-search-form")
	placeholder := oceanwpThemeStrings("owp-string-search-text")
	ovPlaceholder := oceanwpThemeStrings("owp-string-search-overlay-search-text")
	label := formAria
	if !Empty(customLabel) {
		label = customLabel.String()
	}
	formAttr, inputAttr := "", ""
	if !displayLabel {
		formAttr = sprintf(`aria-label="%s"`, EscHTML(label))
		inputAttr = sprintf(`aria-label="%s"`, EscHTML(inputAria))
	}
	desc := id + "-desc"
	closeTag, closeAttrs := "a", ""
	if a11y {
		closeTag, closeAttrs = "button", `type="button" class="button-close search-overlay-close"`
	} else {
		closeAttrs = sprintf(`href="%s" class="search-overlay-close"`, escURL(oceanGetSiteNameAnchors(anchor)))
	}
	content := ""
	if searchStyle == "drop_down" {
		content = capture(func() {
			w("\t\t<form ", formAttr, " role=\"search\" method=\"get\" class=\"mobile-searchform\" action=\"", aHomeURL(), "\">\r\n\t\t\t\r\n\t\t\t")
			if displayLabel {
				w("\t\t\t\t<label for=\"", EscHTML(id), "\" class=\"mobile-dropdown-search-visible-label\">\r\n\t\t\t\t\t")
				w(EscHTML(label))
				w("\t\t\t\t</label>\r\n\t\t\t")
			} else {
				w("\t\t\t\t<span class=\"screen-reader-text\">", EscHTML(label), "</span>\r\n\t\t\t")
			}
			w("\r\n\t\t\t<input type=\"text\" class=\"field\" id=\"", EscHTML(id), "\" name=\"s\" placeholder=\"", EscHTML(placeholder), "\" ", inputAttr, " aria-describedby=\"", EscHTML(desc), "\">\r\n\t\t\t\r\n\t\t\t")
			if !postType.Is("any") {
				w("\t\t\t\t<input type=\"hidden\" name=\"post_type\" value=\"", EscHTML(postType.String()), "\">\r\n\t\t\t")
			}
			w("\r\n\t\t\t<span id=\"", EscHTML(desc), "\" class=\"screen-reader-text\">\r\n\t\t\t\t")
			w(EscHTML(closeNotice))
			w("\t\t\t</span>\r\n\t\t</form>\r\n\t\t")
		})
	} else if searchStyle == "overlay" {
		labelClass := "search-text"
		if displayLabel {
			labelClass += " mobile-overlay-search-visible-label"
		}
		closeButton := func() {
			w("\t\t\t\t\t<", closeTag, " ", closeAttrs, " aria-label=\"", EscHTML(closeLabel), "\">\r\n\t\t\t\t\t\t<span></span>\r\n\t\t\t\t\t</", closeTag, ">\r\n\t\t\t\t")
		}
		content = capture(func() {
			w("\t\t<div class=\"container clr\">\r\n\t\t\t<form id=\"mhso-search\" ", formAttr, " role=\"search\" method=\"get\" class=\"mobile-searchform\" action=\"", aHomeURL(), "\">\r\n\t\t\t\t\r\n\t\t\t\t")
			if !displayLabel {
				closeButton()
			}
			w("\r\n\t\t\t\t")
			if !displayLabel {
				w("\t\t\t\t\t<span class=\"screen-reader-text\">\r\n\t\t\t\t\t\t")
				w(EscHTML(label))
				w("\t\t\t\t\t</span>\r\n\t\t\t\t")
			}
			w("\r\n\t\t\t\t")
			labelTag := "span"
			if displayLabel {
				labelTag = "label"
			}
			w("\r\n\t\t\t\t<", EscHTML(labelTag))
			w("\t\t\t\t\tclass=\"", EscHTML(labelClass), "\"\r\n\t\t\t\t\t")
			if displayLabel {
				w(" for=\"" + EscHTML(id) + "\"")
			}
			w(">\r\n\t\t\t\t\t")
			w(EscHTML(ovPlaceholder))
			w("\t\t\t\t\t<span aria-hidden=\"true\" focusable=\"false\"><i></i><i></i><i></i></span>\r\n\t\t\t\t</", EscHTML(labelTag))
			w(">\r\n\r\n\t\t\t\t<input class=\"mobile-search-overlay-input\" id=\"", EscHTML(id), "\" type=\"search\" name=\"s\" autocomplete=\"off\" value=\"\" ", inputAttr, " aria-describedby=\"", EscHTML(desc), "\">\r\n\t\t\t\t\r\n\t\t\t\t")
			if !postType.Is("any") {
				w("\t\t\t\t\t<input type=\"hidden\" name=\"post_type\" value=\"", EscHTML(postType.String()), "\">\r\n\t\t\t\t")
			}
			w("\r\n\t\t\t\t")
			if displayLabel {
				closeButton()
			}
			w("\r\n\t\t\t\t<span id=\"", EscHTML(desc), "\" class=\"screen-reader-text\">\r\n\t\t\t\t\t")
			w(EscHTML(closeNotice))
			w("\t\t\t\t</span>\r\n\t\t\t</form>\r\n\t\t</div>\r\n\t\t")
		})
	}
	w("\r\n\t<div id=\"icon-searchform-", EscHTML(class), "\" class=\"search-style-", EscHTML(class), "\">\r\n\t\t")
	w(content)
	w("\t</div>\r\n\r\n\t")
}

// oceanwpIsSemanticMobileHeaderEnabled is oceanwp_is_semantic_mobile_header_enabled().
func oceanwpIsSemanticMobileHeaderEnabled() bool {
	enabled := oceanwpIsAccessibilityFeatureEnabled("ocean_accessibility_mobile_header_tags", none)
	return Truthy(applyFilters("oceanwp_is_semantic_mobile_header_enabled", B(enabled)))
}

// oceanwpIsSemanticDesktopHeaderEnabled is oceanwp_is_semantic_desktop_header_enabled().
func oceanwpIsSemanticDesktopHeaderEnabled() bool {
	enabled := oceanwpIsAccessibilityFeatureEnabled("ocean_accessibility_main_header_tags", none)
	return Truthy(applyFilters("oceanwp_is_semantic_desktop_header_enabled", B(enabled)))
}

// oceanwpIsAccessibleHeaderVideoEnabled is oceanwp_is_accessible_header_video_enabled().
func oceanwpIsAccessibleHeaderVideoEnabled() bool {
	enabled := oceanwpIsAccessibilityFeatureEnabled("ocean_accessible_header_video_layout", B(oceanAccessibilityGetHeaderMediaDefaultValue()))
	return Truthy(applyFilters("oceanwp_is_accessible_header_video_enabled", B(enabled)))
}

// oceanwpIsHeaderStyleSupported is oceanwp_is_header_style_supported( $allowed_styles ).
func oceanwpIsHeaderStyleSupported(allowed V) bool {
	style := oceanwpHeaderStyle()
	allowed = applyFilters("oceanwp_supported_header_styles", allowed, S(style))
	if Empty(allowed) {
		return true
	}
	return InArray(style, allowed)
}

// aDropdownTarget reads a dropdown target mod: link or icon.
func aDropdownTarget(name string) V {
	t := mod(name, "link")
	if !Truthy(t) {
		t = S("link")
	}
	if !t.Is("link") && !t.Is("icon") {
		t = S("link")
	}
	return t
}

// oceanwpMobileMenuDropdownTarget is oceanwp_mobile_menu_dropdown_target().
func oceanwpMobileMenuDropdownTarget() string {
	return applyFilters("oceanwp_mobile_menu_dropdown_target", aDropdownTarget("ocean_mobile_menu_sidr_dropdown_target")).String()
}

// oceanwpMobileMenuFullscreenDropdownTarget is oceanwp_mobile_menu_fullscreen_dropdown_target().
func oceanwpMobileMenuFullscreenDropdownTarget() string {
	t := applyFilters("oceanwp_mobile_menu_fullscreen_dropdown_target", aDropdownTarget("ocean_mobile_menu_fullscreen_dropdown_target"))
	if t.Is("link") || t.Is("icon") {
		return t.S
	}
	return "link"
}

// oceanwpVerticalHeaderDropdownTarget is oceanwp_vertical_header_dropdown_target().
func oceanwpVerticalHeaderDropdownTarget() string {
	return applyFilters("oceanwp_vertical_header_dropdown_target", aDropdownTarget("ocean_vertical_header_dropdown_target")).String()
}

// oceanwpIsEnhancedMobileMenuContext is oceanwp_is_enhanced_mobile_menu_context().
func oceanwpIsEnhancedMobileMenuContext(context string) bool {
	return context == "mobile-dropdown" || context == "mobile-fullscreen"
}

// oceanwpGetNavWalker is oceanwp_get_nav_walker( $context ): the arguments
// PHP gives the theme's walker. The host's menu cannot run the walker, so
// these only make the calls PHP makes, their filters among them.
func oceanwpGetNavWalker(context string) V {
	if context == "" {
		context = "default"
	}
	controls, semantic, target := false, false, "link"
	switch context {
	case "mobile-dropdown":
		semantic = oceanwpIsSemanticMobileHeaderEnabled()
		controls, target = semantic, oceanwpMobileMenuDropdownTarget()
	case "mobile-fullscreen":
		semantic = oceanwpIsSemanticMobileHeaderEnabled()
		controls, target = semantic, oceanwpMobileMenuFullscreenDropdownTarget()
	case "vertical-header":
		semantic = oceanwpIsSemanticDesktopHeaderEnabled()
		controls, target = semantic, oceanwpVerticalHeaderDropdownTarget()
	case "full-screen-header":
		semantic = oceanwpIsSemanticDesktopHeaderEnabled()
		controls, target = semantic, "auto"
	}
	return Map("context", context, "submenu_controls_enabled", controls, "semantic_submenu_toggles", semantic, "submenu_dropdown_target", target)
}

// oceanwpApplyNavWalkerContext is oceanwp_apply_nav_walker_context(): the
// menu arguments, which only gain the walker in PHP.
func oceanwpApplyNavWalkerContext(args V, context string) V {
	if context == "" {
		context = "default"
	}
	if oceanwpIsEnhancedMobileMenuContext(context) && !oceanwpIsSemanticMobileHeaderEnabled() {
		return args
	}
	oceanwpGetNavWalker(context)
	return args
}

// oceanwpAccessibleVideoSvg is oceanwp_accessible_video_svg( $icon ).
func oceanwpAccessibleVideoSvg(icon string) string {
	switch icon {
	case "play":
		return "\r\n\t\t\t\t<svg width=\"18\" height=\"18\" viewBox=\"0 0 24 24\" aria-hidden=\"true\" focusable=\"false\">\r\n\t\t\t\t\t<path d=\"M8 5v14l11-7z\"></path>\r\n\t\t\t\t</svg>\r\n\t\t\t"
	case "pause":
		return "\r\n\t\t\t\t<svg width=\"18\" height=\"18\" viewBox=\"0 0 24 24\" aria-hidden=\"true\" focusable=\"false\">\r\n\t\t\t\t\t<path d=\"M6 5h4v14H6zm8 0h4v14h-4z\"></path>\r\n\t\t\t\t</svg>\r\n\t\t\t"
	}
	return ""
}

// oceanwpHeaderVideoControls is oceanwp_header_video_controls(), the
// header_video_settings filter.
func oceanwpHeaderVideoControls(settings V) V {
	if settings.K != Arr {
		if settings.K != Null {
			return settings
		}
		settings = NewArray()
	}
	settings = settings.Copy()
	l10n := settings.Get("l10n")
	if l10n.K != Arr {
		l10n = NewArray()
	}
	l10n.Set("play", S("<span class=\"screen-reader-text\">"+escHTML__("Play background video")+"</span>"+oceanwpAccessibleVideoSvg("play")))
	l10n.Set("pause", S("<span class=\"screen-reader-text\">"+escHTML__("Pause background video")+"</span>"+oceanwpAccessibleVideoSvg("pause")))
	settings.Set("l10n", l10n)
	return settings
}

// oceanwpGetHeaderSearchFormLabel is oceanwp_get_header_search_form_label().
func oceanwpGetHeaderSearchFormLabel() V {
	return mod("ocean_custom_header_search_form_label", __("Search this website"))
}
