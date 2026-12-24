// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import "strings"

// astraPageLayout is astra_page_layout(): the sidebar layout for the current page.
func astraPageLayout() string {
	layout := astraGetOption("site-sidebar-layout", S("right-sidebar")).String()
	// Per-page meta override.
	meta := astraGetOptionMeta("site-sidebar-layout")
	if !Empty(meta) && meta.String() != "" && meta.String() != "default" {
		layout = meta.String()
	}
	return layout
}

// astraPrimaryClass prints the primary content wrapper class attribute.
func astraPrimaryClass() {
	classes := applyFilters("astra_primary_class", S("content-area primary")).String()
	w("class=\"" + escAttr(classes) + "\"")
}

// astraSchemaBody prints the body schema markup.
func astraSchemaBody() {
	w("itemtype=\"https://schema.org/WebPage\" itemscope=\"itemscope\"")
}

// astraAttr is astra_attr(): generates HTML attributes for a context.
func astraAttr(context string, attrs V) string {
	if !attrs.IsArray() {
		attrs = NewArray()
	}
	var parts []string
	for _, k := range keysOf(attrs) {
		v := attrs.Get(k)
		if v.K == Null {
			continue
		}
		parts = append(parts, " "+EscHTML(k)+"=\""+escAttr(v.String())+"\"")
	}
	return strings.Join(parts, "")
}

// astraDefaultStrings is astra_default_strings( $key ).
func astraDefaultStrings(key string) string {
	switch key {
	case "string-header-skip-link":
		return __("Skip to content")
	case "string-single-page-title":
		return ""
	case "string-comment-navigation-next":
		return __("Newer Comments") + " &raquo;"
	case "string-comment-navigation-previous":
		return "&laquo; " + __("Older Comments")
	}
	return ""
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
// the main header markup.
func mastheadPrimaryTemplate() {
	templatePart("template-parts/header/header-main-layout", "")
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

// footerSmallFooterTemplate is astra_footer_small_footer_template().
func footerSmallFooterTemplate() {
	layout := astraGetOption("footer-sml-layout", S("footer-sml-layout-1")).String()
	if layout == "" || layout == "disabled" {
		return
	}
	templatePart("template-parts/footer/footer-sml-layout", "")
}

// advancedFooterMarkup is astra_advanced_footer_markup().
func advancedFooterMarkup() {
	// Advanced footer with widget areas.
	templatePart("template-parts/footer/advanced-footer/layout-4", "")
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
			w(ctx("do_shortcode", S(html)).String())
			w(`</div>`)
		}
	case "widget":
		w(tag("dynamic_sidebar", S("header-widget")))
	}
}

// entryContentSingleTemplate is astra_entry_content_single_template().
func entryContentSingleTemplate() {
	templatePart("template-parts/content", "single")
}

// entryContentSinglePageTemplate is astra_entry_content_single_page_template().
func entryContentSinglePageTemplate() {
	templatePart("template-parts/content", "page")
}

// entryContentBlogTemplate is astra_entry_content_blog_template().
func entryContentBlogTemplate() {
	templatePart("template-parts/content", "blog")
}

// entryContent404PageTemplate is astra_entry_content_404_page_template().
func entryContent404PageTemplate() {
	templatePart("template-parts/content", "404")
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
	// Placeholder for single/archive banners.
}

// templatePartsContentBottom is Astra_Loop::template_parts_content_bottom().
func templatePartsContentBottom() {
	// Placeholder for pagination.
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

// printDynamicCSS prints the theme's dynamic CSS on wp_head.
func printDynamicCSS() {
	css := dynamicCSS()
	if css != "" {
		w("<style id=\"astra-theme-css-inline-css\">\n")
		w(css)
		w("\n</style>\n")
	}
}

// dynamicCSS builds the theme's dynamic CSS from its settings.
func dynamicCSS() string {
	var b strings.Builder

	siteWidth := astraGetOption("site-content-width", I(1200)).Int()
	b.WriteString(".ast-container{max-width:" + itoaStr(siteWidth) + "px;}")

	return b.String()
}

// itoaStr converts an int64 to its decimal string.
func itoaStr(n int64) string { return itoa(n) }
