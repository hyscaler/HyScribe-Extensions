// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import "strings"

// astraPageLayout is astra_page_layout(): the sidebar layout for the current page.
// It follows the cascade: post meta > single/archive post type > global.
func astraPageLayout() string {
	layout := ""
	if is("is_singular") {
		// Post meta override.
		layout = astraGetOptionMeta("site-sidebar-layout").String()
		if layout == "" || layout == "default" {
			postType := get("get_post_type").String()
			if postType != "" {
				layout = astraGetOption("single-" + postType + "-sidebar-layout").String()
			}
			if layout == "" || layout == "default" {
				layout = astraGetOption("site-sidebar-layout", S("right-sidebar")).String()
			}
		}
	} else if is("is_search") {
		layout = astraGetOption("archive-post-sidebar-layout").String()
		searchLayout := astraGetOption("ast-search-sidebar-layout", S("default")).String()
		if searchLayout != "default" {
			layout = searchLayout
		}
		if layout == "" || layout == "default" {
			layout = astraGetOption("site-sidebar-layout", S("right-sidebar")).String()
		}
	} else {
		// Archive.
		postType := get("get_post_type").String()
		if postType != "" {
			layout = astraGetOption("archive-" + postType + "-sidebar-layout").String()
		}
		if layout == "" || layout == "default" {
			layout = astraGetOption("site-sidebar-layout", S("right-sidebar")).String()
		}
	}
	return applyFilters("astra_page_layout", S(layout)).String()
}

// astraPrimaryClass prints the primary content wrapper class attribute.
func astraPrimaryClass() {
	classes := applyFilters("astra_primary_class", S("content-area primary")).String()
	w("class=\"" + escAttr(classes) + "\"")
}

// astraAttr is astra_attr(): generates HTML attributes for a context.
// PHP merges defaults (class = sanitize_html_class(context)), runs the
// astra_attr_{context} filter, then builds key="value" pairs skipping
// empty values and printing bare attributes for true.
//
// The contextual filters (astra_attr_{context} and astra_attr_{context}_output)
// are run over the theme's own callbacks only: the theme registers none on
// these filters, and passing the attrs map through the host's full hook chain
// risks an out of bounds memory access when the serialized JSON exceeds the
// WASM instance's linear memory. Sites and child themes that filter these
// hooks are not supported by this port.
func astraAttr(context string, attrs V) string {
	if !attrs.IsArray() {
		attrs = NewArray()
	}
	// Default class is the context if not set.
	if !attrs.Isset("class") {
		attrs = attrs.Copy()
		attrs.Set("class", S(context))
	}
	var b strings.Builder
	for _, k := range keysOf(attrs) {
		v := attrs.Get(k)
		s := v.String()
		if s == "" && v.K != Bool {
			continue
		}
		if v.K == Bool && Truthy(v) {
			b.WriteString(EscHTML(k))
			b.WriteByte(' ')
		} else if s != "" {
			b.WriteString(EscHTML(k))
			b.WriteString("=\"")
			b.WriteString(escAttr(s))
			b.WriteString("\" ")
		}
	}
	return strings.TrimRight(b.String(), " ")
}

// astraDefaultStrings is astra_default_strings( $key, false ).
func astraDefaultStrings(key string) string {
	switch key {
	case "string-header-skip-link":
		return __("Skip to content")
	case "string-404-sub-title":
		return __("It looks like the link pointing here was faulty. Maybe try searching?")
	case "string-search-nothing-found":
		return __("Nothing Found")
	case "string-search-nothing-found-message":
		return __("Sorry, but nothing matched your search terms. Please try again with some different keywords.")
	case "string-full-width-search-message":
		return __("Start typing and press enter to search")
	case "string-full-width-search-placeholder", "string-header-cover-search-placeholder", "string-search-input-placeholder":
		return __("Search...")
	case "string-comment-reply-link":
		return __("Reply")
	case "string-comment-edit-link":
		return __("Edit")
	case "string-comment-awaiting-moderation":
		return __("Your comment is awaiting moderation.")
	case "string-comment-title-reply":
		return __("Leave a Comment")
	case "string-comment-cancel-reply-link":
		return __("Cancel Reply")
	case "string-comment-label-submit":
		return __("Post Comment")
	case "string-comment-label-message":
		return __("Type here..")
	case "string-comment-label-name":
		return __("Name")
	case "string-comment-label-email":
		return __("Email")
	case "string-comment-label-website":
		return __("Website")
	case "string-comment-closed":
		return __("Comments are closed.")
	case "string-comment-navigation-title":
		return __("Comment navigation")
	case "string-comment-navigation-next":
		return __("Newer Comments")
	case "string-comment-navigation-previous":
		return __("Older Comments")
	case "string-blog-page-links-before", "string-single-page-links-before":
		return __("Pages:")
	case "string-blog-meta-author-by":
		return __("By ")
	case "string-blog-meta-leave-a-comment":
		return __("Leave a Comment")
	case "string-blog-meta-one-comment":
		return __("1 Comment")
	case "string-blog-meta-multiple-comment":
		return __("% Comments")
	case "string-blog-navigation-next":
		return __("Next") + ` <span class="ast-right-arrow" aria-hidden="true">&rarr;</span>`
	case "string-blog-navigation-previous":
		return `<span class="ast-left-arrow" aria-hidden="true">&larr;</span> ` + __("Previous")
	case "string-content-nothing-found-message":
		return __("It seems we can&rsquo;t find what you&rsquo;re looking for. Perhaps searching can help.")
	}
	return ""
}

// astraHeaderMarkup is astra_header_markup(): the <header> wrapper around
// the masthead, as PHP's markup-extras.php prints it.
func astraHeaderMarkup() {
	headerClasses := astraGetHeaderClasses()
	w("\n\t\t<header\n\t\t")
	w(ksesPost(astraAttr("header", Map("id", "masthead", "class", headerClasses))))
	w("\n\t\t>\n\t\t\t")
	do("astra_masthead_top")
	w("\n\n\t\t\t")
	do("astra_masthead")
	w("\n\n\t\t\t")
	do("astra_masthead_bottom")
	w("\n\t\t</header><!-- #masthead -->\n\t\t")
}

// astraGetHeaderClasses returns the header classes as PHP computes them.
func astraGetHeaderClasses() string {
	classes := []string{"site-header"}
	menuAlign := astraGetOption("header-main-menu-align", S("inline")).String()
	disablePrimary := Truthy(astraGetOption("disable-primary-nav"))
	if disablePrimary {
		classes = append(classes, "ast-primary-menu-disabled")
		if astraGetOption("header-main-rt-section", S("none")).String() == "none" {
			classes = append(classes, "ast-no-menu-items")
		}
	} else {
		classes = append(classes, "ast-primary-menu-enabled")
	}
	target := astraGetOption("mobile-header-toggle-target", S("icon")).String()
	classes = append(classes, "ast-menu-toggle-"+target)
	classes = append(classes, "ast-mobile-header-"+menuAlign)
	result := ""
	for i, c := range classes {
		if i > 0 {
			result += " "
		}
		result += c
	}
	return result
}

// astraFooterMarkup is astra_footer_markup(): the <footer> wrapper around
// the footer content, as PHP's markup-extras.php prints it.
func astraFooterMarkup() {
	w("\n\n\t\t<footer\n\t\t")
	w(ksesPost(astraAttr("footer", Map("id", "colophon", "class", "site-footer"))))
	w("\n\t\t>\n\n\t\t\t")
	do("astra_footer_content_top")
	w("\n\n\t\t\t")
	do("astra_footer_content")
	w("\n\n\t\t\t")
	do("astra_footer_content_bottom")
	w("\n\n\t\t</footer><!-- #colophon -->\n\t\t")
}

// astraSiteBrandingMarkup is astra_site_branding_markup(): the site title
// and logo, as PHP's markup-extras.php prints it at priority 8.
func astraSiteBrandingMarkup() {
	w("\n\t\t<div class=\"site-branding\">\n\t\t\t<div\n\t\t\t")
	w(ksesPost(astraAttr("site-identity", Map("class", "ast-site-identity"))))
	w("\n\t\t\t>\n\t\t\t\t")
	astraLogo()
	w("\n\t\t\t</div>\n\t\t</div>\n\n\t\t<!-- .site-branding -->\n\t\t")
}

// astraLogo is astra_logo(): prints the site title (or custom logo when set).
func astraLogo() {
	// Custom logo.
	if is("has_custom_logo") {
		echo("the_custom_logo")
	}
	// Site title.
	display := astraGetOption("display-site-title-responsive")
	showTitle := true
	if display.K != Null {
		d := display.Get("desktop")
		if d.K != Null {
			showTitle = Truthy(d)
		}
	}
	if showTitle {
		if is("is_front_page") || is("is_home") {
			w("<h1 class=\"site-title\" itemprop=\"name\">\n\t\t\t\t\t<a href=\"")
			w(escURL(get("home_url", S("/")).String()))
			w("\" rel=\"home\" itemprop=\"url\">\n\t\t\t\t\t\t")
			echo("bloginfo", S("name"))
			w("\n\t\t\t\t\t</a>\n\t\t\t\t\t</h1>")
		} else {
			w("<p class=\"site-title\" itemprop=\"name\">\n\t\t\t\t\t<a href=\"")
			w(escURL(get("home_url", S("/")).String()))
			w("\" rel=\"home\" itemprop=\"url\">\n\t\t\t\t\t\t")
			echo("bloginfo", S("name"))
			w("\n\t\t\t\t\t</a>\n\t\t\t\t\t</p>")
		}
	}
	// Tagline.
	displayTag := astraGetOption("display-site-tagline-responsive")
	showTag := false
	if displayTag.K != Null {
		d := displayTag.Get("desktop")
		if d.K != Null {
			showTag = Truthy(d)
		}
	}
	if showTag {
		w("\n\t\t\t\t\t<p class=\"site-description\" itemprop=\"description\">\n\t\t\t\t\t\t")
		echo("bloginfo", S("description"))
		w("\n\t\t\t\t\t</p>")
	}
}

// astraToggleButtonsMarkup is astra_toggle_buttons_markup(): the mobile
// menu toggle, as PHP's markup-extras.php prints it at priority 9.
func astraToggleButtonsMarkup() {
	disablePrimary := Truthy(astraGetOption("disable-primary-nav"))
	customSection := astraGetOption("header-main-rt-section", S("none")).String()

	showButtons := true
	if disablePrimary && customSection == "none" {
		showButtons = false
	}
	if !showButtons {
		return
	}

	w("<div class=\"ast-mobile-menu-buttons\">\n\n\t\t\t")
	do("astra_masthead_toggle_buttons_before")
	w("\n\n\t\t\t")
	do("astra_masthead_toggle_buttons")
	w("\n\n\t\t\t")
	do("astra_masthead_toggle_buttons_after")
	w("\n\n\t\t</div>\n\t\t\t")
}

// astraPrimaryNavigationMarkup is astra_primary_navigation_markup(): the
// primary menu, as PHP's markup-extras.php prints it at priority 10.
func astraPrimaryNavigationMarkup() {
	disablePrimary := Truthy(astraGetOption("disable-primary-nav"))
	if disablePrimary {
		return
	}

	w("<div ")
	w(astraAttr("ast-main-header-bar-alignment", NewArray()))
	w(">\n")

	if is("has_nav_menu", S("primary")) {
		echo("wp_nav_menu", Map(
			"theme_location", "primary",
			"menu_id", "primary-menu",
			"menu_class", "main-header-menu ast-menu-shadow ast-nav-menu ast-flex ast-justify-content-flex-end submenu-with-border",
			"container", "div",
			"container_class", "main-header-bar-navigation",
			"items_wrap", `<nav `+astraAttr("site-navigation", Map("id", "primary-site-navigation", "class", "site-navigation ast-flex-grow-1 navigation-accessibility"))+`><div class="main-navigation"><ul id="%1$s" class="%2$s">%3$s</ul></div></nav>`,
		))
	} else {
		w("<div class=\"main-header-bar-navigation ast-flex-1\">\n\t\t\t\t\t<nav ")
		w(astraAttr("site-navigation", Map("id", "primary-site-navigation", "class", "site-navigation ast-flex-grow-1 navigation-accessibility")))
		w(">\n\t\t\t\t\t\t")
		echo("wp_page_menu", Map("menu_class", "main-navigation"))
		w("\n\t\t\t\t\t</nav>\n\t\t\t\t</div>")
	}
	w("\n</div>")
}

// mastheadToggleButtonsPrimary is astra_masthead_toggle_buttons_primary():
// the mobile menu toggle button.
func mastheadToggleButtonsPrimary() {
	label := astraGetOption("header-main-menu-label", S("")).String()
	w(`<div class="ast-button-wrap">`)
	w("\n\t")
	w(`<button type="button" class="menu-toggle main-header-menu-toggle" `)
	w(`aria-expanded="false" aria-label="`)
	w(escAttr(__("Main Menu")))
	w(`">`)
	w("\n\t\t")
	// Icon spans.
	w(`<span class="screen-reader-text">`)
	w(EscHTML(__("Main Menu")))
	w(`</span>`)
	w("\n\t\t")
	w(`<span class="menu-toggle-icon">`)
	w(`</span>`)
	if label != "" {
		w("\n\t\t")
		w(`<span class="mobile-menu-wrap">`)
		w("\n\t\t\t")
		w(`<span class="mobile-menu">`)
		w(EscHTML(label))
		w(`</span>`)
		w("\n\t\t")
		w(`</span>`)
	}
	w("\n\t")
	w(`</button>`)
	w("\n")
	w(`</div>`)
}

// mastheadPrimaryTemplate is astra_masthead_primary_template():
// the main header bar with the ast-container.
func mastheadPrimaryTemplate() {
	w("\n<div class=\"main-header-bar-wrap\">\n\t<div ")
	w(ksesPost(astraAttr("main-header-bar", NewArray())))
	w(">\n\t\t")
	do("astra_main_header_bar_top")
	w("\n\t\t<div class=\"ast-container\">\n\n\t\t\t<div class=\"ast-flex main-header-container\">\n\t\t\t\t")
	do("astra_masthead_content")
	w("\n\t\t\t</div><!-- Main Header Container -->\n\t\t</div><!-- ast-row -->\n\t\t")
	do("astra_main_header_bar_bottom")
	w("\n\t</div> <!-- Main Header Bar -->\n</div> <!-- Main Header Bar Wrap -->\n")
}

// mastheadCustomPageMenuItems is astra_masthead_custom_page_menu_items():
// adds custom items to the page menu.
func mastheadCustomPageMenuItems(args, _ V) V {
	return args
}

// mastheadCustomNavMenuItems is astra_masthead_custom_nav_menu_items():
// adds custom items to the nav menu.
func mastheadCustomNavMenuItems(items string, args V) string {
	return items
}

// footerSmallFooterTemplate is astra_footer_small_footer_template():
// the small footer bar with copyright.
func footerSmallFooterTemplate() {
	layout := astraGetOption("footer-sml-layout", S("footer-sml-layout-1")).String()
	if layout == "" || layout == "disabled" {
		return
	}
	section1 := astraGetSmallFooter("footer-sml-section-1")
	section2 := astraGetSmallFooter("footer-sml-section-2")
	if section1 == "" && section2 == "" {
		siteName := get("get_bloginfo", S("name")).String()
		year := get("date_i18n", S("Y")).String()
		section1 = "Copyright &copy; " + EscHTML(year) + " " + EscHTML(siteName)
	}
	w("\n<div class=\"ast-small-footer ")
	w(escAttr(layout))
	w("\">\n\t<div class=\"ast-footer-overlay\">\n\t\t<div class=\"ast-container\">\n\t\t\t<div class=\"ast-small-footer-wrap\" >\n")
	if section1 != "" {
		w("\t\t\t\t<div class=\"ast-small-footer-section ast-small-footer-section-1\" >\n\t\t\t\t\t")
		w(section1)
		w("\n\t\t\t\t</div>\n")
	}
	if section2 != "" {
		w("\t\t\t\t<div class=\"ast-small-footer-section ast-small-footer-section-2\" >\n\t\t\t\t\t")
		w(section2)
		w("\n\t\t\t\t</div>\n")
	}
	w("\t\t\t</div><!-- .ast-row .ast-small-footer-wrap -->\n\t\t</div><!-- .ast-container -->\n\t</div><!-- .ast-footer-overlay -->\n</div><!-- .ast-small-footer-->\n")
}

// advancedFooterMarkup is astra_advanced_footer_markup():
// the advanced footer with four widget areas.
func advancedFooterMarkup() {
	hasAny := is("is_active_sidebar", S("advanced-footer-widget-1")) ||
		is("is_active_sidebar", S("advanced-footer-widget-2")) ||
		is("is_active_sidebar", S("advanced-footer-widget-3")) ||
		is("is_active_sidebar", S("advanced-footer-widget-4"))
	if !hasAny {
		return
	}
	w("\n<div class=\"footer-adv footer-adv-layout-4\">\n\t<div class=\"footer-adv-overlay\">\n\t\t<div class=\"ast-container\">\n\t\t\t<div class=\"ast-row\">\n")
	for i := 1; i <= 4; i++ {
		num := itoa(int64(i))
		sidebarID := "advanced-footer-widget-" + num
		w("\t\t\t\t<div ")
		w(ksesPost(astraAttr("ast-layout-4-grid", Map("class", "ast-layout-4-grid footer-adv-widget footer-adv-widget-"+num))))
		w(">\n\t\t\t\t\t")
		if is("is_active_sidebar", S(sidebarID)) {
			w(tag("dynamic_sidebar", S(sidebarID)))
		}
		w("\n\t\t\t\t</div>\n")
	}
	w("\t\t\t</div><!-- .ast-row -->\n\t\t</div><!-- .ast-container -->\n\t</div><!-- .footer-adv-overlay-->\n</div><!-- .footer-adv-layout-4 -->\n")
}

// headerCustomItemOutsideMenu is astra_header_custom_item_outside_menu().
func headerCustomItemOutsideMenu() {
	// The custom item in the header outside the menu.
	section := astraGetOption("header-main-rt-section", S("none")).String()
	if section == "none" || section == "" {
		return
	}
	outside := astraGetOption("header-display-outside-menu")
	if !Truthy(outside) {
		return
	}
	w(`<div class="ast-masthead-custom-menu-items">`)
	astraDynamicHeaderContent(section)
	w(`</div>`)
}

// astraDynamicHeaderContent prints the content of a header section.
func astraDynamicHeaderContent(section string) {
	switch section {
	case "search":
		w(`<div class="ast-search-icon"><form role="search" method="get" class="search-form" action="`)
		w(escURL(get("home_url", S("/")).String()))
		w(`"><label><span class="screen-reader-text">`)
		w(x("Search for:", "label"))
		w(`</span><input type="search" class="search-field" placeholder="`)
		w(escAttr(x("Search &hellip;", "placeholder")))
		w(`" value="" name="s" /></label></form></div>`)
	case "text-html":
		html := astraGetOption("header-main-rt-section-html", S("")).String()
		if html != "" {
			w(`<div class="ast-custom-html">`)
			processed, err := site.h.Context("do_shortcode", S(html))
			if err != nil {
				// Host does not serve do_shortcode: show the HTML as is.
				w(ksesPost(html))
			} else {
				w(processed.String())
			}
			w(`</div>`)
		}
	case "widget":
		w(tag("dynamic_sidebar", S("header-widget")))
	}
}

// entryContentSingleTemplate is astra_entry_content_single_template():
// the single post layout with title, meta and content.
func entryContentSingleTemplate() {
	w("<div class=\"single-layout-1\">\n\n\t")
	do("astra_single_header_before")
	w("\n\n\t<header class=\"entry-header\">\n\n\t\t")
	do("astra_single_header_top")
	w("\n\n\t\t")
	echo("the_title", S(`<h1 class="entry-title" itemprop="headline">`), S("</h1>"))
	w("\n\n\t\t")
	singleMeta := astraGetOption("blog-single-meta")
	if singleMeta.K != Null && singleMeta.IsArray() {
		metaOutput := astraGetPostMeta(singleMeta, "/")
		if metaOutput != "" {
			w(`<div class="entry-meta">`)
			w(metaOutput)
			w("</div>\n\t\t")
		}
	}
	do("astra_single_header_bottom")
	w("\n\n\t</header><!-- .entry-header -->\n\n\t")
	do("astra_single_header_after")
	w("\n\n\t<div class=\"entry-content clear\">\n\n\t\t")
	do("astra_entry_content_before")
	w("\n\n\t\t")
	echo("the_content")
	w("\n\n\t\t")
	do("astra_entry_content_after")
	w("\n\n\t</div><!-- .entry-content .clear -->\n</div>\n")
}

// entryContentSinglePageTemplate is astra_entry_content_single_page_template():
// the page content with header and content.
func entryContentSinglePageTemplate() {
	w("<header class=\"entry-header\">\n\t")
	echo("the_title", S(`<h1 class="entry-title" itemprop="headline">`), S("</h1>"))
	w("\n</header> <!-- .entry-header -->\n\n")
	w("<div class=\"entry-content clear\">\n\n\t")
	do("astra_entry_content_before")
	w("\n\n\t")
	echo("the_content")
	w("\n\n\t")
	do("astra_entry_content_after")
	w("\n\n</div><!-- .entry-content .clear -->\n")
}

// entryContentBlogTemplate is astra_entry_content_blog_template():
// the blog post layout with thumbnail, title, meta and excerpt.
func entryContentBlogTemplate() {
	blogLayout := astraGetOption("blog-layout", S("blog-layout-1")).String()
	layoutClass := blogLayoutClasses(blogLayout)
	w("<div class=\"")
	w(escAttr(applyFilters("astra_blog_layout_class", S(layoutClass)).String()))
	w("\">\n\t<div class=\"post-content ast-grid-common-col\" >\n\t\t")
	astraBlogPostThumbnailAndTitleOrder()
	w("\n\t\t<div class=\"entry-content clear\">\n\t\t\t")
	do("astra_entry_content_before")
	do("astra_entry_content_after")
	w("\n\t\t</div><!-- .entry-content .clear -->\n\t</div><!-- .post-content -->\n</div>\n")
}

// entryContent404PageTemplate is astra_entry_content_404_page_template():
// the 404 page content with subtitle and search.
func entryContent404PageTemplate() {
	w("<div ")
	w(ksesPost(astraAttr("404_page", Map("class", "ast-404-layout-1"))))
	w(" >\n\n\t")
	echo("the_title", S(`<header class="page-header"><h1 class="page-title">`), S("</h1></header><!-- .page-header -->"))
	w("\n\n\t<div class=\"page-content\">\n\n\t\t<h3 class=\"page-sub-title\">\n\t\t\t")
	w(EscHTML(astraDefaultStrings("string-404-sub-title")))
	w("\n\t\t</h3>\n\n\t\t<div class=\"ast-404-search\">\n\t\t\t")
	echo("get_search_form")
	w("\n\t\t</div>\n\n\t</div><!-- .page-content -->\n</div>\n")
}

// loopMarkup is Astra_Loop::loop_markup(): the main blog loop.
func loopMarkup() {
	do("astra_template_parts_content_top")
	if site.h.HavePosts() {
		do("astra_content_while_before")
		for site.h.HavePosts() {
			site.h.ThePost()
			do("astra_template_parts_content")
		}
		do("astra_content_while_after")
	} else {
		do("astra_template_parts_content_none")
	}
	do("astra_template_parts_content_bottom")
}

// loopMarkupPage is Astra_Loop::loop_markup_page(): the page loop.
func loopMarkupPage() {
	do("astra_template_parts_content_top")
	if site.h.HavePosts() {
		do("astra_content_while_before")
		for site.h.HavePosts() {
			site.h.ThePost()
			do("astra_page_template_parts_content")
		}
		do("astra_content_while_after")
	} else {
		do("astra_template_parts_content_none")
	}
	do("astra_template_parts_content_bottom")
}

// templatePartsPost is Astra_Loop::template_parts_post().
func templatePartsPost() {
	if is("is_single") {
		templatePart("template-parts/content", "single")
	}
}

// templatePartsSearch is Astra_Loop::template_parts_search().
func templatePartsSearch() {
	if is("is_search") {
		templatePart("template-parts/content", "blog")
	}
}

// templatePartsDefault is Astra_Loop::template_parts_default().
func templatePartsDefault() {
	if !is("is_single") && !is("is_search") {
		templatePart("template-parts/content", "blog")
	}
}

// templatePartsComments is Astra_Loop::template_parts_comments().
func templatePartsComments() {
	if is("is_single") || is("is_page") {
		if is("comments_open") || get("get_comments_number").Int() > 0 {
			echo("comments_template")
		}
	}
}

// templatePartsNone is Astra_Loop::template_parts_none().
func templatePartsNone() {
	if !is("is_404") {
		templatePart("template-parts/content", "none")
	}
}

// templateParts404 is Astra_Loop::template_parts_404().
func templateParts404() {
	if is("is_404") {
		templatePart("template-parts/content", "404")
	}
}

// templatePartsPage is Astra_Loop::template_parts_page().
func templatePartsPage() {
	templatePart("template-parts/content", "page")
}

// templatePartsContentTop is Astra_Loop::template_parts_content_top().
func templatePartsContentTop() {
	// Placeholder: archive header and breadcrumbs are wired as hooks.
}

// templatePartsContentBottom is Astra_Loop::template_parts_content_bottom().
func templatePartsContentBottom() {
	// Placeholder: pagination is wired as a hook on astra_pagination.
}

// astraArchiveHeader prints the archive header with title and description.
func astraArchiveHeader() {
	if is("is_singular") || is("is_404") {
		return
	}
	title := tag("the_archive_title")
	desc := tag("the_archive_description")
	if title == "" && desc == "" {
		return
	}
	w("<header class=\"page-header ast-archive-description\">\n")
	if title != "" {
		w("\t<h1 class=\"page-title ast-archive-title\">" + title + "</h1>\n")
	}
	if desc != "" {
		w("\t<div class=\"ast-archive-description-text taxonomy-description\">" + desc + "</div>\n")
	}
	w("</header>\n")
}

// astraPaginationMarkup prints the pagination on archive and search pages.
func astraPaginationMarkup() {
	if is("is_singular") {
		return
	}
	paginationType := astraGetOption("blog-pagination", S("number")).String()
	switch paginationType {
	case "number":
		echo("the_posts_pagination", Map(
			"prev_text", astraDefaultStrings("string-blog-navigation-previous"),
			"next_text", astraDefaultStrings("string-blog-navigation-next"),
		))
	case "infinite":
		// Infinite scroll requires JS; print number pagination as fallback.
		echo("the_posts_pagination", Map(
			"prev_text", astraDefaultStrings("string-blog-navigation-previous"),
			"next_text", astraDefaultStrings("string-blog-navigation-next"),
		))
	default:
		echo("the_posts_pagination", Map(
			"prev_text", astraDefaultStrings("string-blog-navigation-previous"),
			"next_text", astraDefaultStrings("string-blog-navigation-next"),
		))
	}
}

// templatePartWrapOpen is Astra_Loop::astra_templat_part_wrap_open().
func templatePartWrapOpen() {
	w(`<div id="ast-content-wrap" class="ast-content-wrap">`)
}

// templatePartWrapClose is Astra_Loop::astra_templat_part_wrap_close().
func templatePartWrapClose() {
	w(`</div><!-- .ast-content-wrap -->`)
}

// blogBodyClasses is astra_blog_body_classes().
func blogBodyClasses(classes V) V {
	classes = classes.Copy()
	if is("is_multi_author") {
		classes.Push(S("group-blog"))
	}
	return classes
}

// postClassBlogGrid is astra_post_class_blog_grid().
func postClassBlogGrid(classes V) V {
	classes = classes.Copy()
	classes.Push(S("ast-article-post"))
	return classes
}

// blogPostGetFeaturedItem is astra_blog_post_get_featured_item().
func blogPostGetFeaturedItem() {
	if is("has_post_thumbnail") {
		w(`<div class="post-thumb-img-content post-thumb">`)
		w("\n\t")
		w(`<a href="`)
		echo("the_permalink")
		w(`">`)
		w("\n\t\t")
		echo("the_post_thumbnail")
		w("\n\t")
		w(`</a>`)
		w("\n")
		w(`</div>`)
	}
}

// customExcerptLength is astra_custom_excerpt_length().
func customExcerptLength(length int64) int64 {
	custom := astraGetOption("blog-excerpt-count")
	if custom.K != Null && custom.Int() > 0 {
		return custom.Int()
	}
	return length
}

// pingbackHeader is astra_pingback_header().
func pingbackHeader() {
	if is("is_singular") && is("pings_open") {
		w(`<link rel="pingback" href="`)
		w(escURL(get("get_bloginfo", S("pingback_url")).String()))
		w("\">\n")
	}
}

// astraBodyClasses is astra_body_classes(): adds the theme's own body classes.
func astraBodyClasses(classes V) V {
	classes = classes.Copy()

	// Desktop vs mobile breakpoint.
	classes.Push(S("ast-desktop"))

	// Transparent header: only when the meta says so.
	transparentMeta := astraGetOptionMeta("theme-transparent-header-meta").String()
	if transparentMeta == "enabled" {
		classes.Push(S("ast-theme-transparent-header"))
	}

	// Content layout classes.
	contentLayout := astraGetContentLayout()
	switch contentLayout {
	case "content-boxed-container":
		classes.Push(S("ast-separate-container"))
	case "boxed-container":
		classes.Push(S("ast-separate-container"))
		classes.Push(S("ast-two-container"))
	case "page-builder":
		classes.Push(S("ast-page-builder-template"))
	case "plain-container":
		classes.Push(S("ast-plain-container"))
	case "narrow-container":
		classes.Push(S("ast-narrow-container"))
	default:
		classes.Push(S("ast-separate-container"))
	}

	// Sidebar position class.
	sidebarLayout := astraPageLayout()
	classes.Push(S("ast-" + sidebarLayout))

	// Version class.
	classes.Push(S("astra-" + Version))

	// Header custom item class (legacy, non-builder).
	menuItem := astraGetOption("header-main-rt-section", S("none")).String()
	outsideMenu := astraGetOption("header-display-outside-menu")
	if menuItem != "none" && Truthy(outsideMenu) {
		classes.Push(S("ast-header-custom-item-outside"))
	} else {
		classes.Push(S("ast-header-custom-item-inside"))
	}

	// Header width class.
	headerWidth := astraGetOption("header-main-layout-width", S("content")).String()
	if headerWidth == "full" {
		classes.Push(S("ast-full-width-primary-header"))
	}

	// Mobile header class.
	classes.Push(S("ast-mobile-inherit-site-logo"))

	return classes
}

// astraGetContentLayout is astra_get_content_layout(): returns the content
// layout for the current page.
func astraGetContentLayout() string {
	layout := ""
	if is("is_singular") {
		postType := get("get_post_type").String()
		if postType == "post" {
			layout = "narrow-container"
		}
		if layout == "" || layout == "default" {
			layout = "plain-container"
		}
	} else {
		layout = "plain-container"
	}
	return applyFilters("astra_get_content_layout", S(layout)).String()
}

// astra404PageLayout is astra_404_page_layout(): forces no-sidebar on 404.
func astra404PageLayout(layout string) string {
	if is("is_404") {
		layout = "no-sidebar"
	}
	return applyFilters("astra_404_page_layout", S(layout)).String()
}

// astraSchemaBody prints the body schema markup, matching PHP's output.
func astraSchemaBody() {
	if !Truthy(applyFilters("astra_schema_enabled", B(true))) {
		return
	}
	itemtype := "WebPage"
	isBlog := is("is_home") || is("is_archive") || is("is_attachment") || is("is_tax") || is("is_single")
	if isBlog {
		itemtype = "Blog"
	}
	if is("is_search") {
		itemtype = "SearchResultsPage"
	}
	itemtype = applyFilters("astra_schema_body_itemtype", S(itemtype)).String()
	out := applyFilters("astra_schema_body", S("itemtype='https://schema.org/"+escAttr(itemtype)+"' itemscope='itemscope'")).String()
	w(out)
}

// astraGetPostMeta renders post meta items with separators.
func astraGetPostMeta(postMeta V, separator string) string {
	var parts []string
	for _, meta := range postMeta.Values() {
		switch meta.String() {
		case "author":
			// Build the author link from get_the_author and get_author_posts_url,
			// which the host serves, instead of the_author_posts_link which it does not.
			authorName := get("get_the_author").String()
			authorURL := get("get_author_posts_url").String()
			var authorLink string
			if authorURL != "" && authorName != "" {
				authorLink = `<a href="` + escURL(authorURL) + `" title="` + escAttr(authorName) + `" rel="author">` + EscHTML(authorName) + `</a>`
			} else {
				authorLink = EscHTML(authorName)
			}
			parts = append(parts, `<span class="posted-by"><span class="ast-author-text">`+EscHTML(astraDefaultStrings("string-blog-meta-author-by"))+`</span>`+authorLink+`</span>`)
		case "date":
			// Use get_the_date which the host serves, instead of the_date.
			dateStr := get("get_the_date").String()
			parts = append(parts, `<span class="posted-on">`+dateStr+`</span>`)
		case "category":
			cats := tag("get_the_category_list", S(", "))
			if cats != "" {
				parts = append(parts, `<span class="cat-links">`+cats+`</span>`)
			}
		case "tag":
			tags := tag("get_the_tag_list", S(""), S(", "))
			if tags != "" {
				parts = append(parts, `<span class="tags-links">`+tags+`</span>`)
			}
		case "comments":
			// Use get_comments_number which the host serves, then build the link.
			commentsNum := get("get_comments_number").Int()
			permalink := get("get_permalink").String()
			var commentsText string
			switch {
			case commentsNum == 0:
				commentsText = astraDefaultStrings("string-blog-meta-leave-a-comment")
			case commentsNum == 1:
				commentsText = astraDefaultStrings("string-blog-meta-one-comment")
			default:
				text := astraDefaultStrings("string-blog-meta-multiple-comment")
				commentsText = strings.ReplaceAll(text, "%", itoa(commentsNum))
			}
			parts = append(parts, `<span class="comments-link"><a href="`+escURL(permalink)+`#respond">`+EscHTML(commentsText)+`</a></span>`)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	sep := ` <span class="ast-meta-separator">` + EscHTML(separator) + `</span> `
	result := ""
	for i, p := range parts {
		if i > 0 {
			result += sep
		}
		result += p
	}
	return result
}

// printDynamicCSS prints the theme's dynamic CSS on wp_head.
func printDynamicCSS() {
	css := dynamicCSS()
	if css != "" {
		w("<style id=\"astra-theme-css-inline-css\">\n")
		w(css)
		w("\n</style>\n")
	}
}
