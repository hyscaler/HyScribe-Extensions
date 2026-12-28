// SPDX-License-Identifier: AGPL-3.0-or-later

package hes

import "strings"

// The theme's callbacks in the order Hestia_Core adds them (Hestia_Public's
// first, then each feature's), so that two of the same hook and priority
// run as in PHP.
func init() {
	filter("frontpage_template", 10, 1, func(a []V) V {
		if is("is_home") {
			return S("")
		}
		return a[0]
	})
	action("after_setup_theme", 99, 0, func([]V) { setupTheme() })
	action("widgets_init", 10, 0, func([]V) { initWidgets() })
	action("wp_enqueue_scripts", 10, 0, func([]V) { enqueueScripts() })

	// Hestia_Tweaks.
	filter("body_class", 10, 1, func(a []V) V {
		if is("is_singular") {
			a[0].Push(S("blog-post"))
		}
		return a[0]
	})
	filter("excerpt_length", 999, 1, func([]V) V { return excerptLength() })
	filter("excerpt_more", 10, 1, func(a []V) V { return excerptMore(a[0]) })
	filter("comment_form_fields", 10, 1, func(a []V) V { return commentFieldsOrder(a[0]) })
	filter("comment_form_default_fields", 10, 1, func(a []V) V { return commentFormFields(a[0]) })

	// Hestia_Compatibility_Style, of which only the social menus apply with no plugin.
	action("wp_enqueue_scripts", 10, 0, func([]V) {
		if css := socialMenusCSS(); css != "" {
			inlineStyle(minimizeCSS(css))
		}
	})

	action("hestia_do_top_bar", 10, 0, func([]V) { topBar() })
	action("wp_enqueue_scripts", 10, 0, func([]V) { inlineStyle(minimizeCSS(topBarCSS())) })
	action("hestia_do_404", 10, 0, func([]V) { render404() })

	action("hestia_do_header", 10, 0, func([]V) { navigation() })
	filter("wp_nav_menu_args", 10, 1, func(a []V) V { return primaryMenuArgs(a[0]) })
	action("wp_enqueue_scripts", 10, 0, func([]V) { maybeEnqueueMegaMenu() })

	action("hestia_do_footer", 10, 0, func([]V) { footerContent() })
	filter("wp_nav_menu_args", 10, 1, func(a []V) V { return footerMenuArgs(a[0]) })
	action("hestia_do_bottom_footer_content", 10, 0, func([]V) { bottomFooter() })
	action("wp_enqueue_scripts", 10, 0, func([]V) { inlineStyle(minimizeCSS(footerCSS())) })

	// Hestia_Colors.
	action("wp_enqueue_scripts", 10, 0, func([]V) {
		inlineOn(applyFilters("hestia_custom_color_handle", S("hestia_style")).String(), minimizeCSS(colorsCSS()))
	})
	filter("theme_mod_background_color", 10, 1, func(a []V) V {
		if a[0].K != Str {
			return a[0]
		}
		return S(strings.ReplaceAll(a[0].S, "#", ""))
	})

	// Hestia_Buttons.
	action("wp_enqueue_scripts", 10, 0, func([]V) {
		inlineOn(applyFilters("hestia_custom_button_padding_handle", S("hestia_style")).String(), minimizeCSS(buttonsPaddingCSS()))
		inlineOn(applyFilters("hestia_custom_button_radius_handle", S("hestia_style")).String(), minimizeCSS(buttonsRadiusCSS()))
	})

	// The front page sections, at their default priorities.
	section("about", 15, func(bool) { aboutSection() })
	section("shop", 20, func(bool) {})
	section("blog", 60, blogSection)
	section("contact", 65, contactSection)
	section("subscribe", 55, subscribeSection)

	// Hestia_Inline_Style_Manager and Hestia_Public_Typography.
	action("wp_enqueue_scripts", 10, 0, func([]V) { googleFonts() })
	action("wp_enqueue_scripts", 10, 0, func([]V) {
		inlineStyle(minimizeCSS(fontsCSS()))
		inlineStyle(minimizeCSS(typographyCSS()))
	})

	// Hestia_Featured_Posts.
	action("hestia_before_index_posts_loop", 10, 0, func([]V) { renderFeaturedPosts() })
	filter("hestia_filter_skipped_posts_in_main_loop", 0, 1, func(a []V) V {
		if skipped := site.values["featured"]; skipped.K == Arr {
			return Merge(a[0], skipped)
		}
		return a[0]
	})

	filter("hestia_filter_components_toggle", 10, 2, func(a []V) V { return toggleComponents(a[0], a[1]) })

	// Hestia_Additional_Views.
	action("hestia_after_single_post_article", 10, 0, func([]V) { postAfterArticle() })
	action("hestia_blog_social_icons", 10, 0, func([]V) { socialIcons() })
	action("wp_footer", 10, 0, func([]V) { scrollToTop() })
	action("hestia_blog_related_posts", 10, 0, func([]V) { relatedPosts() })
	action("hestia_before_header_hook", 10, 0, func([]V) { hiddenSidebars() })
	action("wp_enqueue_scripts", 10, 0, func([]V) { inlineStyle(minimizeCSS(iconInlineStyle())) })

	// Hestia_Sidebar_Layout_Manager.
	filter("hestia_filter_single_post_content_classes", 10, 1, func(a []V) V { return postContentClasses(a[0]) })
	filter("hestia_filter_page_content_classes", 10, 1, func(a []V) V { return pageContentClasses(a[0]) })
	action("hestia_page_sidebar", 10, 0, func([]V) { sidebar() })
	filter("hestia_filter_index_search_content_classes", 10, 1, func(a []V) V { return indexContentClasses(a[0]) })
	filter("hestia_filter_archive_content_classes", 10, 1, func(a []V) V { return indexContentClasses(a[0]) })
	filter("hestia_filter_blog_sidebar_classes", 10, 1, func(a []V) V { return blogSidebarClasses(a[0]) })
	filter("hestia_sidebar_layout", 10, 1, func(a []V) V { return sidebarLayoutFilter(a[0]) })

	// Hestia_Header_Layout_Manager.
	filter("get_the_archive_title", 10, 1, func(a []V) V { return archiveTitle(a[0]) })
	filter("hestia_header_layout", 10, 1, func(a []V) V { return headerLayoutFilter(a[0]) })
	header := func(hook string) func([]V) { return unlessRemoved(hook, postPageHeader) }
	before := func(hook string) func([]V) { return unlessRemoved(hook, postPageBeforeContent) }
	generic := func(hook string) func([]V) {
		return unlessRemoved(hook, func() { displayHeader("default", "generic") })
	}
	action("hestia_before_single_post_wrapper", 10, 0, header("hestia_before_single_post_wrapper"))
	action("hestia_before_single_post_content", 10, 0, before("hestia_before_single_post_content"))
	action("hestia_before_single_page_wrapper", 10, 0, header("hestia_before_single_page_wrapper"))
	action("hestia_before_page_content", 10, 0, before("hestia_before_page_content"))
	action("hestia_before_index_wrapper", 10, 0, header("hestia_before_index_wrapper"))
	action("hestia_before_index_posts_loop", 0, 0, func([]V) {
		if featuredPostsEnabled().K != Null {
			postPageBeforeContent()
		}
	})
	action("hestia_before_index_content", 0, 0, func([]V) {
		if featuredPostsEnabled().K == Null {
			postPageBeforeContent()
		}
	})
	action("hestia_before_search_wrapper", 10, 0, header("hestia_before_search_wrapper"))
	action("hestia_before_search_content", 10, 0, before("hestia_before_search_content"))
	action("hestia_before_attachment_wrapper", 10, 0, generic("hestia_before_attachment_wrapper"))
	action("hestia_before_archive_content", 10, 0, generic("hestia_before_archive_content"))
	filter("body_class", 10, 1, func(a []V) V {
		a[0].Push(S("header-layout-" + headerLayout()))
		return a[0]
	})
	for _, hook := range []string{"hestia_before_single_post_wrapper", "hestia_before_single_page_wrapper", "hestia_before_index_wrapper",
		"hestia_before_search_wrapper", "hestia_before_attachment_wrapper", "hestia_before_archive_content", "hestia_before_woocommerce_wrapper"} {
		action(hook, 1, 0, func([]V) { doPageHeader(hook) })
	}
	// post_page_header() adds __return_empty_string to it for the classic blog layout.
	filter("hestia_boxed_layout", 10, 1, func(a []V) V {
		if flag("classic_blog") {
			return S("")
		}
		return a[0]
	})

	action("hestia_blog_post_template_part", 2, 1, func(a []V) { blogPost(a[0].String()) })

	// Hestia_Slider_Section and Hestia_Slider_Controls.
	filter("hestia_custom_header_settings", 10, 1, func(a []V) V {
		a[0].Set("video", B(true))
		return a[0]
	})
	filter("header_video_settings", 10, 1, func(a []V) V {
		a[0].Set("width", I(5120))
		a[0].Set("height", I(2880))
		return a[0]
	})
	filter("hestia_parallax_layer1_default", 10, 1, func([]V) V { return S(templateURI() + "/assets/img/parallax_1.jpg") })
	filter("hestia_parallax_layer2_default", 10, 1, func([]V) V { return S(templateURI() + "/assets/img/parallax_2.png") })

	// Hestia_Big_Title_Section, after Hestia_First_Front_Page_Section::init().
	action("hestia_header", 10, 0, func([]V) { bigTitleSection() })
	action("hestia_first_front_page_section_content", 10, 0, func([]V) { bigTitleContent() })

	// Added by setup_theme().
	action("wp_footer", 10, 0, func([]V) { enqueueFontAwesome() })
	filter("widget_custom_html_content", 10, 1, func(a []V) V {
		maybeTriggerFA(a[0])
		return a[0]
	})

	// The stylesheets the host cannot queue (URLs of another site).
	action("wp_head", 8, 0, func([]V) { externalStyles() })
	// The walker's style for the sidebar, added while the menu renders.
	action("hestia_after_header_hook", 10, 0, func([]V) { sidebarAccessibilityStyle() })
}

func section(name string, priority int32, render func(bool)) {
	action("hestia_sections", priority, 0, func([]V) { do("hestia_do_"+name+"_section", B(false)) })
	action("hestia_do_"+name+"_section", 10, 1, func(a []V) { render(len(a) > 0 && Same(a[0], B(true))) })
}

// inlineOn is wp_add_inline_style() on a handle.
func inlineOn(handle, css string) {
	site.fail("wp_add_inline_style", site.h.AddInline(false, handle, css, false))
}

func setupTheme() {
	site.fail("content_width", site.h.SetContentWidth(750))
	header := applyFilters("hestia_custom_header_settings", Map("width", I(2000), "flex-height", true, "height", I(1150), "flex-width", true, "header-text", false))
	support := func(feature string, args ...V) { site.fail("add_theme_support", site.h.AddSupport(feature, args...)) }
	support("title-tag")
	support("post-thumbnails")
	support("automatic-feed-links")
	support("custom-logo", Map("flex-width", true, "flex-height", true, "height", I(100)))
	support("html5", List("search-form"))
	support("custom-header", header)
	support("customize-selective-refresh-widgets")
	support("custom-background", Map("default-color", applyFilters("hestia_default_background_color", S("E5E5E5"))))
	for _, f := range []string{"align-wide", "border", "custom-spacing", "custom-units", "link-color", "appearance-tools", "header-footer-elementor", "style", "script"} {
		support(f)
	}
	support("editor-color-palette", applyFilters("hestia_editor_color_palette", listOf(
		Map("name", "White", "slug", "white", "color", "#ffffff"),
		Map("name", "Black", "slug", "black", "color", "#000000"),
		Map("name", EscHTML(__("Accent Color")), "slug", "accent", "color", themeMod("accent_color", S("#e91e63"))),
		Map("name", EscHTML(__("Body")), "slug", "background_color", "color", S("#"+themeMod("background_color", S("E5E5E5")).String())),
		Map("name", EscHTML(__("Header Background")), "slug", "header-gradient", "color",
			themeMod("hestia_header_gradient_color", applyFilters("hestia_header_gradient_default", S("#a81d84")))),
	)))
	site.fail("register_nav_menus", site.h.RegisterNavMenus([][2]string{
		{"primary", EscHTML(__("Primary Menu"))},
		{"footer", EscHTML(__("Footer Menu"))},
		{"top-bar-menu", EscHTML(__("Very Top Bar")) + " " + EscHTML(__("Menu"))},
	}))
	site.fail("add_image_size", site.h.AddImageSize("hestia-blog", 360, 240, B(true)))
	// The Google Fonts stylesheet of the editor is another site's: only the theme's own counts.
	site.fail("add_editor_style", site.h.AddEditorStyle("editor-style.css"))
}

func initWidgets() {
	areas := [][2]string{
		{"sidebar-1", EscHTML(__("Sidebar"))},
		{"subscribe-widgets", EscHTML(__("Subscribe"))},
		{"sidebar-woocommerce", EscHTML(__("WooCommerce Sidebar"))},
		{"sidebar-top-bar", EscHTML(__("Very Top Bar"))},
		{"header-sidebar", EscHTML(__("Navigation"))},
		{"sidebar-big-title", applyFilters("hestia_big_title_fs_label", S(EscHTML(__("Big Title Section")))).String()},
	}
	footer := applyFilters("hestia_footer_widget_areas_array", Map(
		"footer-one-widgets", EscHTML(__("Footer One")),
		"footer-two-widgets", EscHTML(__("Footer Two")),
		"footer-three-widgets", EscHTML(__("Footer Three")),
		"footer-four-widgets", EscHTML(__("Footer Four"))))
	keys := keysOf(footer)
	if n := mod("hestia_nr_footer_widgets", "3"); Truthy(n) && footer.K == Arr {
		keys = keys[:max(0, min(int(n.Int()), len(keys)))]
	}
	for _, k := range keys {
		areas = append(areas, [2]string{k, footer.Get(k).String()})
	}
	for _, a := range areas {
		args := Map("name", a[1], "id", a[0], "before_widget", `<div id="%1$s" class="widget %2$s">`, "after_widget", "</div>", "before_title", "<h5>", "after_title", "</h5>")
		if a[0] == "subscribe-widgets" {
			args.Set("before_widget", S(""))
			args.Set("after_widget", S(""))
		}
		_, err := site.h.RegisterSidebar(args)
		site.fail("register_sidebar", err)
	}
}

// register is wp_enqueue_script() or wp_enqueue_style() of one of the theme's files.
func register(script bool, handle, src string, deps []string, placement string) {
	enqueue(Asset{Script: script, Handle: handle, Src: src, Deps: deps, Version: Version, Placement: placement})
}

func enqueue(a Asset) {
	if site.fail("wp_register", site.h.Register(a)) {
		return
	}
	site.fail("wp_enqueue", site.h.Enqueue(a.Script, a.Handle))
}

func styleData(handle string, pairs ...string) {
	for i := 0; i+1 < len(pairs); i += 2 {
		site.fail("wp_style_add_data", site.h.AddData(false, handle, pairs[i], pairs[i+1]))
	}
}

// isBlog is Hestia_Public::is_blog().
func isBlog() bool { return is("is_home") && get("get_post_type").Is("post") }

// shouldEnqueueMasonry is Hestia_Public::should_enqueue_masonry().
func shouldEnqueueMasonry() bool {
	if !isBlog() || !mod("hestia_alternative_blog_layout", "blog_normal_layout").Is("blog_alternative_layout2") || Same(gridLayout(), I(1)) {
		return false
	}
	return Truthy(themeMod("hestia_enable_masonry", B(false)))
}

// enqueueScripts is Hestia_Public::enqueue_scripts().
func enqueueScripts() {
	enqueue(Asset{Handle: "bootstrap", Src: "assets/bootstrap/css/bootstrap.min.css", Version: VendorVersion, Placement: "all"})
	styleData("bootstrap", "rtl", "replace", "suffix", ".min")
	register(false, "hestia-font-sizes", "assets/css/font-sizes.min.css", nil, "all")
	enqueue(Asset{Handle: "hestia_style", Src: "style.min.css", Version: applyFilters("hestia_version_filter", S(Version)).String(), Placement: "all"})
	styleData("hestia_style", "rtl", "replace", "suffix", ".min")
	if !Truthy(themeMod("hestia_headings_font", none)) || !Truthy(themeMod("hestia_body_font", none)) {
		setFlag("roboto")
	}
	if is("is_singular") {
		site.fail("wp_enqueue_script", site.h.Enqueue(true, "comment-reply"))
	}
	enqueue(Asset{Script: true, Handle: "jquery-bootstrap", Src: "assets/bootstrap/js/bootstrap.min.js", Deps: []string{"jquery"}, Version: VendorVersion, Placement: "1"})
	deps := []string{"jquery-ui-core", "jquery"}
	masonry := shouldEnqueueMasonry()
	if masonry {
		deps = append(deps, "masonry")
	}
	if !site.fail("wp_register_script", site.h.Register(Asset{Script: true, Handle: "hestia_scripts", Src: "assets/js/script.min.js", Deps: deps, Version: Version, Placement: "1"})) {
		site.fail("wp_localize_script", site.h.Localize("hestia_scripts", "requestpost", Map(
			"ajaxurl", ctx("admin_url", S("admin-ajax.php")),
			"disable_autoslide", themeMod("hestia_slider_disable_autoplay", none),
			"masonry", masonry,
			"scroll_offset", I(themeMod("hestia_scroll_to_top_offset", I(0)).Int()))))
		site.fail("wp_enqueue_script", site.h.Enqueue(true, "hestia_scripts"))
	}
	if shouldDisplayParallax() {
		enqueue(Asset{Script: true, Handle: "hestia-parallax", Src: "assets/js/parallax.min.js", Deps: []string{"jquery"}, Version: VendorVersion})
	}
}

// robotoURL is Hestia_Public::get_fonts_url().
func robotoURL() string {
	var families []string
	if x("on", "Roboto font: on or off") != "off" {
		families = append(families, "Roboto:300,400,500,700")
	}
	if x("on", "Roboto Slab font: on or off") != "off" {
		families = append(families, "Roboto Slab:400,700")
	}
	if families == nil {
		return ""
	}
	return addQueryArg([][2]string{{"family", rawurlencode(strings.Join(families, "|"))}, {"subset", rawurlencode("latin,latin-ext")}}, "https://fonts.googleapis.com/css")
}

// googleFonts is Hestia_Inline_Style_Manager::register_google_font(): the fonts it would queue.
func googleFonts() {
	list := NewArray()
	for _, f := range []V{headingsFont(), bodyFont()} {
		if !Truthy(f) {
			continue
		}
		if handle, u := googleFontURL(f.String()); handle != "" {
			list.Set(handle, S(u))
		}
	}
	site.values["google fonts"] = list
}

// externalStyles prints the link tags WordPress prints for the queued
// stylesheets of another site: hestia_fonts and Hestia's Google fonts.
func externalStyles() {
	if flag("roboto") {
		if u := robotoURL(); u != "" {
			styleLink("hestia_fonts", u, Version)
		}
	}
	list := site.values["google fonts"]
	if list.K != Arr {
		return
	}
	version := get("get_bloginfo", S("version")).String()
	for i, handle := range keysOf(list) {
		styleLink(handle, list.A.Vals[i].String(), version)
	}
}

func styleLink(handle, u, version string) {
	if version != "" {
		sep := "?"
		if strings.Contains(u, "?") {
			sep = "&"
		}
		u += sep + "ver=" + version
	}
	w("<link rel='stylesheet' id='", escAttr(handle), "-css' href='", escURLValue(u), "' media='all' />\n")
}

// shouldLoadShim is Hestia_Public::should_load_shim() without its writes.
func shouldLoadShim() bool {
	if v := optionValue("hestia_load_shim"); Truthy(v) {
		return v.Is("yes")
	}
	install := optionValue("hestia_install")
	now := site.h.Time()
	if now == 0 || !Truthy(install) {
		return false
	}
	return now-install.Int() > 60
}

// enqueueFontAwesome is Hestia_Public::enqueue_font_awesome().
func enqueueFontAwesome() {
	if !flag("load_fa") {
		return
	}
	enqueue(Asset{Handle: "font-awesome-5-all", Src: "assets/font-awesome/css/all.min.css", Version: VendorVersion, Placement: "all"})
	if shouldLoadShim() {
		enqueue(Asset{Handle: "font-awesome-4-shim", Src: "assets/font-awesome/css/v4-shims.min.css", Version: VendorVersion, Placement: "all"})
	}
}
