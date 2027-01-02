// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import "strconv"

// The theme's callbacks, in the order functions.php and the files it
// requires add them: class-astra-after-setup-theme.php hooks first,
// then template-parts.php, class-astra-loop.php, blog/blog.php and
// the other inc/ files.
func init() {
	// class-astra-after-setup-theme.php.
	action("after_setup_theme", 2, 0, func([]V) { themeSetup() })
	action("widgets_init", 10, 0, func([]V) { widgetsInit() })

	// class-astra-enqueue-scripts.php.
	action("wp_enqueue_scripts", 1, 0, func([]V) { enqueueScripts() })

	// markup-extras.php: astra_header_markup and astra_footer_markup.
	action("astra_header", 10, 0, func([]V) { astraHeaderMarkup() })
	action("astra_footer", 10, 0, func([]V) { astraFooterMarkup() })

	// template-parts.php hooks.
	action("astra_masthead_toggle_buttons", 10, 0, func([]V) { mastheadToggleButtonsPrimary() })
	action("astra_masthead", 10, 0, func([]V) { mastheadPrimaryTemplate() })
	filter("wp_page_menu_args", 10, 2, func(a []V) V { return mastheadCustomPageMenuItems(arg(a, 0), arg(a, 1)) })
	filter("wp_nav_menu_items", 10, 2, func(a []V) V { return S(mastheadCustomNavMenuItems(arg(a, 0).String(), arg(a, 1))) })
	// markup-extras.php: masthead content callbacks.
	action("astra_masthead_content", 8, 0, func([]V) { astraSiteBrandingMarkup() })
	action("astra_masthead_content", 9, 0, func([]V) { astraToggleButtonsMarkup() })
	action("astra_masthead_content", 10, 0, func([]V) { astraPrimaryNavigationMarkup() })

	action("astra_footer_content", 5, 0, func([]V) { footerSmallFooterTemplate() })
	action("astra_entry_content_single", 10, 0, func([]V) { entryContentSingleTemplate() })
	action("astra_entry_content_single_page", 10, 0, func([]V) { entryContentSinglePageTemplate() })
	action("astra_entry_content_blog", 10, 0, func([]V) { entryContentBlogTemplate() })
	action("astra_entry_content_404_page", 10, 0, func([]V) { entryContent404PageTemplate() })
	action("astra_footer_content", 1, 0, func([]V) { advancedFooterMarkup() })
	action("astra_masthead_content", 10, 0, func([]V) { headerCustomItemOutsideMenu() })

	// class-astra-loop.php hooks.
	action("astra_content_loop", 10, 0, func([]V) { loopMarkup() })
	action("astra_content_page_loop", 10, 0, func([]V) { loopMarkupPage() })
	action("astra_template_parts_content", 10, 0, func([]V) { templatePartsPost() })
	action("astra_template_parts_content", 10, 0, func([]V) { templatePartsSearch() })
	action("astra_template_parts_content", 10, 0, func([]V) { templatePartsDefault() })
	action("astra_template_parts_content", 15, 0, func([]V) { templatePartsComments() })
	action("astra_template_parts_content_none", 10, 0, func([]V) { templatePartsNone() })
	action("astra_template_parts_content_none", 10, 0, func([]V) { templateParts404() })
	action("astra_404_content_template", 10, 0, func([]V) { templateParts404() })
	action("astra_page_template_parts_content", 10, 0, func([]V) { templatePartsPage() })
	action("astra_page_template_parts_content", 15, 0, func([]V) { templatePartsComments() })
	action("astra_template_parts_content_top", 10, 0, func([]V) { templatePartsContentTop() })
	action("astra_template_parts_content_bottom", 10, 0, func([]V) { templatePartsContentBottom() })
	action("astra_template_parts_content_top", 25, 0, func([]V) { templatePartWrapOpen() })
	action("astra_template_parts_content_bottom", 5, 0, func([]V) { templatePartWrapClose() })

	// blog/blog.php hooks.
	filter("body_class", 10, 1, func(a []V) V { return blogBodyClasses(arg(a, 0)) })
	filter("body_class", 10, 1, func(a []V) V { return blogGridBodyClasses(arg(a, 0)) })
	filter("post_class", 10, 1, func(a []V) V { return postClassBlogGrid(arg(a, 0)) })
	filter("post_class", 10, 1, func(a []V) V { return postClassBlogGridLayout(arg(a, 0)) })
	action("astra_blog_post_featured_format", 10, 0, func([]V) { blogPostGetFeaturedItem() })
	filter("excerpt_length", 1, 1, func(a []V) V { return I(customExcerptLength(arg(a, 0).Int())) })

	// markup-extras.php hooks.
	action("wp_head", 10, 0, func([]V) { pingbackHeader() })
	filter("body_class", 10, 1, func(a []V) V { return astraBodyClasses(arg(a, 0)) })

	// extras.php hooks.
	filter("astra_page_layout", 10, 1, func(a []V) V { return S(astra404PageLayout(arg(a, 0).String())) })

	// Breadcrumbs: printed inside the content area, after the header.
	action("astra_content_top", 10, 0, func([]V) { astraBreadcrumb() })

	// Archive header with title and description.
	action("astra_archive_header", 10, 0, func([]V) { astraArchiveHeader() })

	// Pagination on archive and search pages.
	action("astra_pagination", 10, 0, func([]V) { astraPaginationMarkup() })

	// Dynamic CSS is attached as inline style on astra-theme-css handle
	// in enqueueScripts(), not printed separately on wp_head.
}

func support(feature string, args ...V) {
	site.fail("add_theme_support", site.h.AddSupport(feature, args...))
}

// themeSetup is Astra_After_Setup_Theme::setup_theme(), at priority 2.
func themeSetup() {
	site.fail("content_width", site.h.SetContentWidth(1200))

	support("automatic-feed-links")
	support("title-tag")
	support("post-thumbnails")
	support("html5", List("comment-form", "comment-list", "gallery", "caption", "style", "script", "navigation-widgets"))
	support("post-formats", List("gallery", "image", "link", "quote", "video", "audio", "status", "aside"))
	support("custom-logo", Map("height", 60, "width", 180, "flex-height", true, "flex-width", true))
	support("customize-selective-refresh-widgets")
	support("responsive-embeds")
	support("wp-block-styles")
	support("align-wide")
	support("editor-styles")
	site.fail("add_editor_style", site.h.AddEditorStyle("assets/css/minified/editor-style.min.css"))

	// Menu locations.
	site.fail("register_nav_menus", site.h.RegisterNavMenus([][2]string{
		{"primary", __("Primary Menu")},
	}))
}

// widgetsInit is astra_widgets_init().
func widgetsInit() {
	add := func(name, id, beforeWidget, afterWidget, beforeTitle, afterTitle string) {
		_, err := site.h.RegisterSidebar(Map(
			"name", __(name), "id", id,
			"before_widget", beforeWidget, "after_widget", afterWidget,
			"before_title", beforeTitle, "after_title", afterTitle,
		))
		site.fail("register_sidebar", err)
	}
	add("Main Sidebar", "sidebar-1",
		`<aside id="%1$s" class="widget %2$s">`, "</aside>",
		`<h2 class="widget-title">`, "</h2>")
	add("Header", "header-widget",
		`<aside id="%1$s" class="widget %2$s">`, "</aside>",
		`<h2 class="widget-title">`, "</h2>")
	add("Footer Bar Section 1", "footer-widget-1",
		`<aside id="%1$s" class="widget %2$s">`, "</aside>",
		`<h2 class="widget-title">`, "</h2>")
	add("Footer Bar Section 2", "footer-widget-2",
		`<aside id="%1$s" class="widget %2$s">`, "</aside>",
		`<h2 class="widget-title">`, "</h2>")
	for i := 1; i <= 4; i++ {
		num := strconv.Itoa(i)
		add("Footer Widget Area "+num, "advanced-footer-widget-"+num,
			`<div id="%1$s" class="widget %2$s">`, "</div>",
			`<h2 class="widget-title">`, "</h2>")
	}
}

// enqueueScripts is Astra_Enqueue_Scripts::enqueue_scripts(), at priority 1.
func enqueueScripts() {
	cssDir := "assets/css/minified/"
	jsDir := "assets/js/minified/"

	// Main stylesheet (the non-builder path uses style.min.css).
	enqueueNew(false, "astra-theme-css", cssDir+"style.min.css", nil, Version, "all")

	// Dynamic CSS as inline styles on the main stylesheet handle.
	css := dynamicCSS()
	if css != "" {
		site.fail("wp_add_inline_style", site.h.AddInline(false, "astra-theme-css", css, false))
	}

	// Main JS.
	enqueueNew(true, "astra-theme-js", jsDir+"style.min.js", nil, Version, "true")

	// Comment reply.
	if is("is_singular") && is("comments_open") && Truthy(getOption("thread_comments", B(false))) {
		site.fail("wp_enqueue_script", site.h.Enqueue(true, "comment-reply"))
	}
}

func register(script bool, handle, src string, deps []string, version, placement string) {
	site.fail("wp_register", site.h.Register(Asset{Script: script, Handle: handle, Src: src, Deps: deps, Version: version, Placement: placement}))
}

func enqueue(script bool, handle string) { site.fail("wp_enqueue", site.h.Enqueue(script, handle)) }

func enqueueNew(script bool, handle, src string, deps []string, version, placement string) {
	register(script, handle, src, deps, version, placement)
	enqueue(script, handle)
}
