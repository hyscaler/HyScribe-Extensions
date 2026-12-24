// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import "strings"

// The theme's callbacks of helpers.php, widgets.php, template-parts.php,
// icon-functions.php and inc/core/, in the order functions.php loads them,
// so that two of the same hook and priority run as in PHP.
func init() {
	// helpers.php.
	filter("comment_form_submit_button", 10, 2, func(a []V) V {
		return S(`<span class="bloghash-submit-form-button">` + a[0].String() + "</span>")
	})
	filter("excerpt_length", 10, 1, func([]V) V { return I(opt("excerpt_length").Int()) })
	filter("excerpt_more", 10, 1, func([]V) V { return opt("excerpt_more") })
	filter("body_class", 10, 1, func(a []V) V { return bodyClasses(a[0]) })
	filter("the_content_more_link", 10, 1, func([]V) V { return S(modifyReadMoreLink()) })
	filter("bloghash_dynamic_strings", 10, 1, func(a []V) V { return S(dynamicStrings(a[0].String())) })
	filter("wp_headers", 10, 1, func(a []V) V {
		headers := a[0]
		if headers.K != Arr {
			headers = NewArray()
		}
		headers.Set("X-UA-Compatible", S("IE=edge"))
		return headers
	})
	filter("wp_list_categories", 10, 1, func(a []V) V {
		return S(strings.NewReplacer("(", "<span> ", ")", " </span>").Replace(a[0].String()))
	})
	filter("get_archives_link", 10, 1, func(a []V) V {
		return S(strings.NewReplacer("(", "<span>", ")", "</span>").Replace(a[0].String()))
	})
	filter("walker_nav_menu_start_el", 10, 4, func(a []V) V { return headerMenuDesc(a[0], arg(a, 1)) })

	// widgets.php.
	action("widgets_init", 10, 0, func([]V) { widgetsInit() })

	// template-parts.php.
	action("wp_head", 1, 0, func([]V) { w(`<meta name="viewport" content="width=device-width, initial-scale=1">`) })
	action("wp_head", 10, 0, func([]V) {
		if is("is_singular") && is("pings_open") {
			w(sprintf(`<link rel="pingback" href="%s">`+"\n", escURLValue(get("get_bloginfo", S("pingback_url")).String())))
		}
	})
	action("wp_head", 10, 0, func([]V) {
		if color := opt("accent_color"); Truthy(color) {
			w(sprintf(`<meta name="theme-color" content="%s">`, escAttr(color.String())))
		}
	})
	action("bloghash_header", 10, 0, func([]V) {
		if isTopBarDisplayed() {
			templatePart("template-parts/topbar/topbar", "")
		}
	})
	action("bloghash_topbar_widgets", 10, 1, func(a []V) { topbarWidgetsOutput(arg(a, 0).String()) })
	action("bloghash_header", 20, 0, func([]V) {
		if isHeaderDisplayed() {
			templatePart("template-parts/header/base", "")
		}
	})
	action("bloghash_header_widget_location", 1, 1, func(a []V) {
		headerWidgetOutput(asArray(arg(a, 0)), asArray(opt("header_widgets")))
	})
	action("bloghash_header_navigation_widget_location", 1, 1, func(a []V) {
		headerWidgetOutput(asArray(arg(a, 0)), asArray(opt("header_navigation_widgets")))
	})
	action("bloghash_header_content", 10, 0, func([]V) {
		layout := optS("header_layout")
		w("\t<div id=\"bloghash-header-inner\">\n\t\t")
		templatePart("template-parts/header/header", layout)
		w("\t</div><!-- END #bloghash-header-inner -->\n\t")
	})
	action("bloghash_footer", 20, 0, func([]V) {
		if isFooterDisplayed() {
			templatePart("template-parts/footer/base", "")
		}
	})
	action("bloghash_footer", 30, 0, func([]V) {
		if isCopyrightBarDisplayed() {
			templatePart("template-parts/footer/copyright/copyright", "")
		}
	})
	action("bloghash_copyright_widgets", 10, 1, func(a []V) { copyrightWidgetsOutput(arg(a, 0).String()) })
	action("bloghash_sidebar", 10, 0, func([]V) {
		if isSidebarDisplayed() {
			sidebar()
		}
	})
	action("bloghash_after_page_wrapper", 10, 0, func([]V) {
		if optB("scroll_top") {
			templatePart("template-parts/misc/back-to-top", "")
		}
	})
	action("bloghash_after_page_wrapper", 10, 0, func([]V) {
		if optB("enable_cursor_dot") {
			templatePart("template-parts/misc/cursor-dot", "")
		}
	})
	action("bloghash_page_header", 10, 0, func([]V) { pageHeaderTemplate() })
	action("bloghash_after_masthead", 29, 0, func([]V) { blogTicker() })
	action("bloghash_after_masthead", 30, 0, func([]V) { blogHero() })
	action("bloghash_after_masthead", 31, 0, func([]V) { blogFeaturedLinks() })
	action("bloghash_after_container", 32, 0, func([]V) { blogPyml() })
	action("bloghash_main_end", 33, 0, func([]V) { bodyAnimation() })
	action("bloghash_blog_heading", 10, 0, func([]V) {
		if heading := opt("blog_heading"); Truthy(heading) {
			w(`<div id="bloghash-blog-heading">`, kses(heading.String(), getAllowedHTMLTags("post")), "</div>")
		}
	})
	for _, hook := range []string{"bloghash_content", "bloghash_content_archive", "bloghash_content_search"} {
		action(hook, 10, 0, func([]V) { content() })
	}
	action("bloghash_content_singular", 10, 0, func([]V) { contentSingular() })
	action("bloghash_content_404", 10, 0, func([]V) { templatePart("template-parts/content/content", "404") })
	action("bloghash_content_page", 10, 0, func([]V) { templatePart("template-parts/content/content", "page") })
	action("bloghash_content_single", 10, 0, func([]V) { templatePart("template-parts/content/content", "single") })
	action("bloghash_after_singular", 10, 0, func([]V) {
		if get("get_post_type").Is("post") {
			templatePart("template-parts/related-posts/related", "posts")
		}
	})
	action("bloghash_after_singular", 10, 0, func([]V) { commentsTemplate() })
	action("bloghash_before_content", 10, 0, func([]V) {
		if is("is_author") {
			templatePart("template-parts/entry/entry", "about-author")
		}
	})
	action("bloghash_entry_after_author_description", 10, 0, func([]V) {
		if !is("is_author") {
			templatePart("template-parts/entry/entry", "author-posts-button")
		}
	})
	action("bloghash_before_comments", 10, 0, func([]V) {
		if commentsToggleDisplayed() {
			templatePart("template-parts/entry/entry-show-comments", "")
		}
	})
	action("bloghash_before_page_wrapper", 10, 0, func([]V) {
		if isPreloaderDisplayed() {
			templatePart("template-parts/preloader/base", "")
		}
	})
	for _, hook := range []string{"bloghash_before_single_content", "bloghash_after_single_content", "bloghash_before_masthead", "bloghash_after_masthead",
		"bloghash_before_colophon", "bloghash_after_colophon", "bloghash_header_4_ad", "bloghash_before_content_area"} {
		action(hook, 10, 1, func(a []V) { advertisementPart(arg(a, 0)) })
	}

	// icon-functions.php.
	filter("nav_menu_item_args", 10, 3, func(a []V) V { return navMenuItemArgs(a[0], arg(a, 1)) })
	filter("walker_nav_menu_start_el", 10, 4, func(a []V) V { return navMenuSocialIcons(a[0], arg(a, 3)) })

	// Bloghash_Enqueue_Scripts, then Bloghash_Theme_Setup.
	action("wp_enqueue_scripts", 10, 0, func([]V) { enqueues() })
	action("wp_print_footer_scripts", 10, 0, func([]V) { w(skipLinkFocusFix) })
	action("after_setup_theme", 10, 0, func([]V) { setup() })
	action("wp", 10, 0, func([]V) {
		width := applyFilters("bloghash_content_width", I(opt("container_width").Int()-100)).Int()
		site.fail("content_width", site.h.SetContentWidth(uint32(max(width, 0))))
	})
	// The Google fonts' link, which the host cannot queue (a URL of another site).
	action("wp_head", 8, 0, func([]V) { printGoogleFonts() })
}

// arg is $args[ $i ], null past the end.
func arg(a []V, i int) V {
	if i < len(a) {
		return a[i]
	}
	return none
}

// asArray is PHP's (array) cast.
func asArray(v V) V {
	switch v.K {
	case Arr:
		return v
	case Null:
		return NewArray()
	}
	a := NewArray()
	a.Push(v)
	return a
}

// commentsTemplate is comments_template(): the host names the theme's file.
func commentsTemplate() {
	if file := get("comments_template"); file.K == Str {
		include(file.S)
	}
}

// topbarWidgetsOutput is bloghash_topbar_widgets_output( $location ).
func topbarWidgetsOutput(location string) {
	do("bloghash_top_bar_widgets_before_" + location)
	for _, widget := range opt("top_bar_widgets").Values() {
		if !widget.Isset("values") || !Same(S(location), widget.At("values", "location")) {
			continue
		}
		widgetOutput("topbar", widget, topBarWidgets, "bloghash_topbar_widget_classes", `<div class="%s">`, "</div><!-- END .bloghash-topbar-widget -->")
	}
	do("bloghash_top_bar_widgets_after_" + location)
}

// copyrightWidgetsOutput is bloghash_copyright_widgets_output( $location ).
func copyrightWidgetsOutput(location string) {
	do("bloghash_copyright_widgets_before_" + location)
	for _, widget := range opt("copyright_widgets").Values() {
		if !widget.Isset("values") {
			continue
		}
		if l := widget.At("values", "location"); l.K != Null && !Same(S(location), l) {
			continue
		}
		widgetOutput("copyright", widget, copyrightWidgets, "bloghash_copyright_widget_classes", `<div class="%s">`, "</div><!-- END .bloghash-copyright-widget -->")
	}
	do("bloghash_copyright_widgets_after_" + location)
}

// pageHeaderTemplate is bloghash_page_header_template().
func pageHeaderTemplate() {
	do("bloghash_before_page_header")
	if isPageHeaderDisplayed() {
		if is("is_singular", S("post")) {
			templatePart("template-parts/header-page-title-single", "")
		} else {
			templatePart("template-parts/header-page-title", "")
		}
	}
	do("bloghash_after_page_header")
}

func enqueueScript(handle string) { site.fail("wp_enqueue_script", site.h.Enqueue(true, handle)) }

// blogTicker is bloghash_blog_ticker().
func blogTicker() {
	if !isTickerDisplayed() {
		return
	}
	do("bloghash_before_ticker")
	w("\t<div id=\"ticker\">\n\t\t")
	templatePart("template-parts/ticker/ticker", "")
	w("\t</div><!-- END #ticker -->\n\t")
	do("bloghash_after_ticker")
}

// blogHero is bloghash_blog_hero().
func blogHero() {
	if !isHeroDisplayed() {
		return
	}
	kind := optS("hero_type")
	do("bloghash_before_hero")
	enqueueScript("bloghash-slider")
	w("\t<div id=\"hero\">\n\t\t")
	templatePart("template-parts/hero/hero", kind)
	w("\t</div><!-- END #hero -->\n\t")
	do("bloghash_after_hero")
}

// blogFeaturedLinks is bloghash_blog_featured_links().
func blogFeaturedLinks() {
	if !isFeaturedLinksDisplayed() {
		return
	}
	kind := optS("featured_links_type")
	links := opt("featured_links")
	if !Truthy(links) {
		return
	}
	features := NewArray()
	for _, l := range links.Values() {
		features.Push(Map("link", l.Get("link"), "image", l.Get("image")))
	}
	do("bloghash_before_featured_links")
	w("\t<div id=\"featured_links\">\n\t\t")
	templatePart("template-parts/featured-links/featured-links", kind, Map("features", features))
	w("\t</div><!-- END #featured_links -->\n\t")
	do("bloghash_after_featured_links")
}

// blogPyml is bloghash_blog_pyml().
func blogPyml() {
	if !isPymlDisplayed() {
		return
	}
	kind := optS("pyml_type")
	do("bloghash_before_pyml")
	w("\t<div id=\"pyml\">\n\t\t")
	templatePart("template-parts/pyml/pyml", kind)
	w("\t</div><!-- END #pyml -->\n\t")
	do("bloghash_after_pyml")
}

// bodyAnimation is bloghash_body_animation().
func bodyAnimation() {
	option := opt("body_animation")
	if option.Is("0") {
		return
	}
	do("bloghash_before_body_animation")
	w("\t")
	if option.Is("1") {
		w("\t<div class=\"bloghash-glassmorphism\">\n\t\t<span class=\"block one\"></span>\n\t\t<span class=\"block two\"></span>\n\t</div>\n\t\t")
	}
	do("bloghash_after_body_animation")
}

// content is bloghash_content().
func content() {
	masonry := ""
	if optB("blog_masonry") {
		masonry = "masonries"
	}
	column := I(12)
	if !Loose(opt("blog_layout"), S("blog-horizontal")) {
		column = opt("blog_layout_column")
	}
	if !site.h.HavePosts() {
		templatePart("template-parts/content/content", "none")
		return
	}
	if is("is_home") {
		do("bloghash_blog_heading")
	}
	w(`<div class="bloghash-flex-row g-4 `, escAttr(masonry), `">`)
	ads := adsInArchive()
	col := itoa(absint(column))
	open := `<div class="col-md-` + col + ` col-sm-` + col + ` col-xs-12">`
	count := 0
	for n := int64(0); site.h.HavePosts(); n++ {
		site.h.ThePost()
		if ads.K == Arr && ads.Get("ads_to_render").K != Null && inArrayLoose(I(n), ads.Get("random_numbers")) {
			w(open)
			render := ads.Get("ads_to_render")
			if render.K == Arr {
				render = render.Get(itoa(int64(count)))
			}
			randomPostArchiveAdvertisementPart(render)
			w("</div>")
			count++
		}
		w(open)
		templatePart("template-parts/content/content", getArticleFeedLayout())
		w("</div>")
	}
	w("</div>")
	pagination()
}

// contentSingular is bloghash_content_singular().
func contentSingular() {
	if !site.h.HavePosts() {
		templatePart("template-parts/content/content", "none")
		return
	}
	for site.h.HavePosts() {
		site.h.ThePost()
		if is("is_singular", S("post")) {
			do("bloghash_content_single")
		} else {
			do("bloghash_content_page")
		}
	}
}

// mainNavigationTemplate is bloghash_main_navigation_template().
func mainNavigationTemplate() { templatePart("template-parts/header/navigation", "") }

// headerLogoTemplate is bloghash_header_logo_template().
func headerLogoTemplate() { templatePart("template-parts/header/logo", "") }

// advertisementPart is bloghash_advertisement_part( $arg ).
func advertisementPart(area V) {
	if area.K == Null || area.Is("") {
		return
	}
	for _, widget := range opt("ad_widgets").Values() {
		if places := widget.At("values", "display_area"); places.K == Null || !inArrayLoose(area, places) {
			continue
		}
		if _, ok := adWidgets[widget.Get("type").String()]; !ok {
			continue
		}
		classes := List("bloghash-promo-widget__"+promoWidgetTypeClass(widget.Get("type").String()), "bloghash-promo-widget")
		if v := widget.At("values", "visibility"); Truthy(v) {
			classes.Push(S("bloghash-" + escAttr(v.String())))
		}
		classes = applyFilters("bloghash_ad_widget_classes", classes, widget)
		w(`<div class="`, escAttr(trim(implode(" ", classes))), `">`)
		adWidgetAdvertisements(widget.Get("values"))
		w("</div>")
	}
}

// navMenuItemArgs is bloghash_nav_menu_item_args( $args, $item ).
func navMenuItemArgs(args, item V) V {
	if !optB("main_nav_sub_indicators") {
		return args
	}
	indicator := svg("chevron-down")
	after := args.Get("link_after").String()
	if InArray("menu-item-has-children", item.Get("classes")) {
		if !strings.Contains(after, indicator) {
			args.Set("link_after", S(after+indicator))
			args.Set("after", S(`<button type="button" class="bloghash-mobile-toggen">`+indicator+"</button>"))
		}
	} else {
		args.Set("link_after", S(strings.ReplaceAll(after, indicator, "")))
		args.Set("after", S(""))
	}
	return args
}

// navMenuSocialIcons is bloghash_nav_menu_social_icons( $item_output, ..., $args ).
func navMenuSocialIcons(output, args V) V {
	if !strings.Contains(args.Get("menu_class").String(), "bloghash-socials-menu") {
		return output
	}
	out := output.String()
	icons := socialIcons()
	for i, part := range keysOf(icons) {
		value := icons.A.Vals[i].String()
		if strings.Contains(out, part) {
			out = strings.ReplaceAll(out, args.Get("link_after").String(), `</span><span class="`+escAttr(value)+`" title="`+escAttr(ucfirst(value))+`">`+
				svg(value, "aria-hidden", "true")+svg(value, "class", "bottom-icon", "aria-hidden", "true"))
		}
	}
	return S(out)
}

func ucfirst(s string) string {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return s
	}
	return string(s[0]-32) + s[1:]
}

// widgetsInit is bloghash_widgets_init().
func widgetsInit() {
	area := func(name, id, desc, extra string) {
		class := "bloghash-footer-widget"
		if id == "sidebar-1" {
			class = "bloghash-sidebar-widget"
		}
		_, err := site.h.RegisterSidebar(Map(
			"name", EscHTML(__(name)),
			"id", id,
			"description", EscHTML(__(desc)),
			"before_widget", `<div id="%1$s" class="`+class+` bloghash-widget bloghash-entry widget %2$s`+extra+`">`,
			"after_widget", "</div>",
			"before_title", `<div class="h4 widget-title">`,
			"after_title", "</div>",
		))
		site.fail("register_sidebar", err)
	}
	area("Default Sidebar", "sidebar-1", "Widgets in this area are displayed in the left or right sidebar area based on your Default Sidebar Position settings.", "")
	area("Footer 1", "bloghash-footer-1", "Widgets in this area are displayed in the first footer column.", "")
	area("Footer 2", "bloghash-footer-2", "Widgets in this area are displayed in the second footer column.", "")
	area("Footer 3", "bloghash-footer-3", "Widgets in this area are displayed in the third footer column.", "")
	area("Footer 4", "bloghash-footer-4", "Widgets in this area are displayed in the fourth footer column.", " clr")
}

// setup is Bloghash_Theme_Setup::setup().
func setup() {
	support := func(feature string, args ...V) { site.fail("add_theme_support", site.h.AddSupport(feature, args...)) }
	support("automatic-feed-links")
	support("post-thumbnails")
	support("post-formats", List("gallery", "image", "link", "quote", "video", "audio", "status", "aside"))
	support("title-tag")
	support("align-wide")
	support("responsive-embeds")
	support("wp-block-styles")
	support("custom-spacing")
	support("customize-selective-refresh-widgets")
	site.fail("register_nav_menus", site.h.RegisterNavMenus([][2]string{{"bloghash-primary", EscHTML(__("Primary Navigation"))}}))
	support("custom-logo", applyFilters("bloghash_custom_logo_args", Map("width", 200, "height", 40, "flex-height", true, "flex-width", true)))
	support("custom-background", applyFilters("bloghash_custom_background_args", Map("default-color", "#F9F9FF", "default-size", "fit")))
	support("html5", List("search-form", "gallery", "caption", "script", "style"))
	support("custom-header", applyFilters("bloghash_custom_header_args", Map("default-image", "", "width", 1920, "height", 250, "flex-height", true, "header-text", false)))
	support("starter-content", Map("widgets", Map(
		"bloghash-footer-1", List("search"),
		"bloghash-footer-2", List("categories"),
		"bloghash-footer-3", List("archives"),
		"bloghash-footer-4", List("meta"),
	)))
	site.fail("add_editor_style", site.h.AddEditorStyle("assets/css/editor-style.min.css"))
	do("bloghash_after_setup_theme")
}

func enqueue(a Asset) {
	if site.fail("wp_register", site.h.Register(a)) {
		return
	}
	site.fail("wp_enqueue", site.h.Enqueue(a.Script, a.Handle))
}

// enqueues is Bloghash_Enqueue_Scripts::bloghash_enqueues().
func enqueues() {
	enqueue(Asset{Handle: "swiper", Src: "assets/css/swiper-bundle.min.css", Version: Version, Placement: "all"})
	enqueue(Asset{Script: true, Handle: "swiper", Src: "assets/js/vendors/swiper-bundle.min.js", Version: Version, Placement: "1"})
	enqueue(Asset{Handle: "FontAwesome", Src: "assets/css/all.min.css", Version: "5.15.4", Placement: "all"})
	enqueue(Asset{Handle: "bloghash-styles", Src: "assets/css/style.min.css", Version: Version, Placement: "all"})
	site.fail("wp_register_script", site.h.Register(Asset{Script: true, Handle: "bloghash-slider", Src: "assets/js/bloghash-slider.min.js", Deps: []string{"imagesloaded"}, Version: Version, Placement: "1"}))
	// bloghash-marquee, vanilla-marquee, is not in the package: its files state no licence.
	if Truthy(getOption("bloghash_blog_masonry")) {
		enqueueScript("masonry")
	}
	if is("is_singular") && is("comments_open") && Truthy(optionValue("thread_comments")) {
		enqueueScript("comment-reply")
	}
	enqueue(Asset{Script: true, Handle: "bloghash", Src: "assets/js/bloghash.min.js", Deps: []string{"jquery", "imagesloaded"}, Version: Version, Placement: "1"})
	count := get("get_comments_number").Int()
	show := EscHTML(__("Leave a Comment"))
	if count > 0 {
		show = EscHTML(sprintf(site.h.Plural("Show %s Comment", "Show %s Comments", count, ""), itoa(count)))
	}
	localized := Map(
		"ajaxurl", escURLValue(get("admin_url", S("admin-ajax.php")).String()),
		"nonce", get("wp_create_nonce", S("bloghash-nonce")),
		"live-search-nonce", get("wp_create_nonce", S("bloghash-live-search-nonce")),
		"post-like-nonce", get("wp_create_nonce", S("bloghash-post-like-nonce")),
		"close", EscHTML(__("Close")),
		"no_results", EscHTML(__("No results found")),
		"more_results", EscHTML(__("More results")),
		"responsive-breakpoint", I(opt("main_nav_mobile_breakpoint").Int()),
		"dark_mode", optB("dark_mode"),
		"sticky-header", Map("enabled", opt("sticky_header"), "hide_on", opt("sticky_header_hide_on")),
		"strings", Map("comments_toggle_show", show, "comments_toggle_hide", EscHTML(__("Hide Comments"))),
	)
	site.fail("wp_localize_script", site.h.Localize("bloghash", "bloghash_vars", applyFilters("bloghash_localized", localized)))
	enqueueGoogleFonts()
	do("bloghash_enqueue_scripts")
}

// skipLinkFocusFix is what Bloghash_Enqueue_Scripts::bloghash_skip_link_focus_fix() prints.
const skipLinkFocusFix = "\t\t<script>\n\t\t\t! function() {\n\t\t\t\tvar e = -1 < navigator.userAgent.toLowerCase().indexOf(\"webkit\"),\n\t\t\t\t\tt = -1 < navigator.userAgent.toLowerCase().indexOf(\"opera\"),\n\t\t\t\t\tn = -1 < navigator.userAgent.toLowerCase().indexOf(\"msie\");\n\t\t\t\t(e || t || n) && document.getElementById && window.addEventListener && window.addEventListener(\"hashchange\", function() {\n\t\t\t\t\tvar e, t = location.hash.substring(1);\n\t\t\t\t\t/^[A-z0-9_-]+$/.test(t) && (e = document.getElementById(t)) && (/^(?:a|select|input|button|textarea)$/i.test(e.tagName) || (e.tabIndex = -1), e.focus())\n\t\t\t\t}, !1)\n\t\t\t}();\n\t\t</script>\n\t\t"
