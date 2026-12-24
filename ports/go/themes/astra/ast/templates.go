// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

// The template files of the theme, registered in init. Each prints what
// PHP's require of the file prints, through w().

func init() {
	// header.php.
	template("header.php", tplHeader)
	// footer.php.
	template("footer.php", tplFooter)
	// index.php.
	template("index.php", tplIndex)
	// single.php.
	template("single.php", tplSingle)
	// page.php.
	template("page.php", tplPage)
	// archive.php.
	template("archive.php", tplArchive)
	// search.php.
	template("search.php", tplSearch)
	// 404.php.
	template("404.php", tpl404)
	// sidebar.php.
	template("sidebar.php", tplSidebar)
	// comments.php.
	template("comments.php", tplComments)
	// searchform.php.
	template("searchform.php", tplSearchform)
	// Template parts.
	template("template-parts/content.php", tplContent)
	template("template-parts/content-blog.php", tplContentBlog)
	template("template-parts/content-single.php", tplContentSingle)
	template("template-parts/content-page.php", tplContentPage)
	template("template-parts/content-404.php", tplContent404)
	template("template-parts/content-none.php", tplContentNone)
	template("template-parts/scroll-to-top.php", tplScrollToTop)
	// Header.
	template("template-parts/header/header-main-layout.php", tplHeaderMainLayout)
	// Footer.
	template("template-parts/footer/footer-sml-layout.php", tplFooterSmlLayout)
	template("template-parts/footer/advanced-footer/layout-4.php", tplAdvancedFooterLayout4)
	// Single layouts.
	template("template-parts/single/single-layout.php", tplSingleLayout)
	template("template-parts/single/content-header.php", tplSingleContentHeader)
	// Blog layouts.
	template("template-parts/blog/blog-layout.php", tplBlogLayout)
	// 404 layout.
	template("template-parts/404/404-layout.php", tpl404Layout)
}

// tplHeader is header.php: byte-for-byte as PHP prints it.
func tplHeader() {
	w("<!DOCTYPE html>\n")
	do("astra_html_before")
	w("<html ")
	echo("language_attributes")
	w(">\n<head>\n")
	do("astra_head_top")
	w(`<meta charset="`)
	echo("bloginfo", S("charset"))
	w("\">\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	if Truthy(applyFilters("astra_header_profile_gmpg_link", B(true))) {
		w("\t<link rel=\"profile\" href=\"https://gmpg.org/xfn/11\"> \n\t")
	}
	echo("wp_head")
	do("astra_head_bottom")
	w("\n</head>\n\n<body ")
	astraSchemaBody()
	w(" ")
	echo("body_class")
	w(">\n")
	do("astra_body_top")
	echo("wp_body_open")
	w("\n\n<a\n\tclass=\"skip-link screen-reader-text\"\n\thref=\"#content\">\n\t\t")
	w(EscHTML(astraDefaultStrings("string-header-skip-link")))
	w("\n</a>\n\n<div\n")
	w(ksesPost(astraAttr("site", Map("id", "page", "class", "hfeed site"))))
	w("\n>\n\t")
	do("astra_header_before")
	w("\n\n\t")
	do("astra_header")
	w("\n\n\t")
	do("astra_header_after")
	w("\n\n\t")
	do("astra_content_before")
	w("\n\t<div id=\"content\" class=\"site-content\">\n\t\t<div class=\"ast-container\">\n\t\t")
	do("astra_content_top")
}

// tplFooter is footer.php: byte-for-byte as PHP prints it.
func tplFooter() {
	w("\n")
	do("astra_content_bottom")
	w("\n\t</div> <!-- ast-container -->\n\t</div><!-- #content -->\n")
	do("astra_content_after")
	w("\n\n\t")
	do("astra_footer_before")
	w("\n\n\t")
	do("astra_footer")
	w("\n\n\t")
	do("astra_footer_after")
	w("\n\t</div><!-- #page -->\n")
	do("astra_body_bottom")
	w("\n\t")
	echo("wp_footer")
	w("\n\t</body>\n</html>\n")
}

// tplIndex is index.php: the main template.
func tplIndex() {
	getHeader()
	if astraPageLayout() == "left-sidebar" {
		w("\n\n\t")
		getSidebar("")
		w("\n\n")
	}
	w("\t<div id=\"primary\" ")
	astraPrimaryClass()
	w(">\n\t\t")
	do("astra_primary_content_top")
	w("\n\n\t\t")
	do("astra_content_loop")
	w("\n\n\t\t")
	do("astra_pagination")
	w("\n\n\t\t")
	do("astra_primary_content_bottom")
	w("\n\t</div><!-- #primary -->\n")
	if astraPageLayout() == "right-sidebar" {
		w("\n")
		getSidebar("")
		w("\n\n")
	}
	getFooter()
}

// tplSingle is single.php.
func tplSingle() {
	getHeader()
	w("\n\n")
	if astraPageLayout() == "left-sidebar" {
		w("\n\t")
		getSidebar("")
		w("\n\n")
	}
	w("\n\t<div id=\"primary\" ")
	astraPrimaryClass()
	w(">\n\n\t\t")
	do("astra_primary_content_top")
	w("\n\n\t\t")
	do("astra_content_loop")
	w("\n\n\t\t")
	do("astra_primary_content_bottom")
	w("\n\n\t</div><!-- #primary -->\n\n")
	if astraPageLayout() == "right-sidebar" {
		w("\n\t")
		getSidebar("")
		w("\n\n")
	}
	w("\n")
	getFooter()
}

// tplPage is page.php.
func tplPage() {
	getHeader()
	w("\n\n")
	if astraPageLayout() == "left-sidebar" {
		w("\n\t")
		getSidebar("")
		w("\n\n")
	}
	w("\n\t<div id=\"primary\" ")
	astraPrimaryClass()
	w(">\n\n\t\t")
	do("astra_primary_content_top")
	w("\n\n\t\t")
	do("astra_content_page_loop")
	w("\n\n\t\t")
	do("astra_primary_content_bottom")
	w("\n\n\t</div><!-- #primary -->\n\n")
	if astraPageLayout() == "right-sidebar" {
		w("\n\t")
		getSidebar("")
		w("\n\n")
	}
	w("\n")
	getFooter()
}

// tplArchive is archive.php.
func tplArchive() {
	getHeader()
	w("\n\n")
	if astraPageLayout() == "left-sidebar" {
		w("\n\t")
		getSidebar("")
		w("\n\n")
	}
	w("\n\t<div id=\"primary\" ")
	astraPrimaryClass()
	w(">\n\n\t\t")
	do("astra_primary_content_top")
	w("\n\n\t\t")
	do("astra_archive_header")
	w("\n\n\t\t")
	do("astra_content_loop")
	w("\n\n\t\t")
	do("astra_pagination")
	w("\n\n\t\t")
	do("astra_primary_content_bottom")
	w("\n\n\t</div><!-- #primary -->\n\n")
	if astraPageLayout() == "right-sidebar" {
		w("\n\t")
		getSidebar("")
		w("\n\n")
	}
	w("\n")
	getFooter()
}

// tplSearch is search.php.
func tplSearch() {
	getHeader()
	w("\n\n")
	if astraPageLayout() == "left-sidebar" {
		w("\n\t")
		getSidebar("")
		w("\n\n")
	}
	w("\n\t<div id=\"primary\" ")
	astraPrimaryClass()
	w(">\n\n\t\t")
	do("astra_primary_content_top")
	w("\n\n\t\t")
	do("astra_content_loop")
	w("\n\n\t\t")
	do("astra_pagination")
	w("\n\n\t\t")
	do("astra_primary_content_bottom")
	w("\n\n\t</div><!-- #primary -->\n\n")
	if astraPageLayout() == "right-sidebar" {
		w("\n\t")
		getSidebar("")
		w("\n\n")
	}
	w("\n")
	getFooter()
}

// tpl404 is 404.php.
func tpl404() {
	getHeader()
	w("\n\n")
	if astraPageLayout() == "left-sidebar" {
		w("\n\t")
		getSidebar("")
		w("\n\n")
	}
	w("\n\t<div id=\"primary\" ")
	astraPrimaryClass()
	w(">\n\n\t\t")
	do("astra_primary_content_top")
	w("\n\n\t\t")
	do("astra_404_content_template")
	w("\t\t\n\n\t\t")
	do("astra_primary_content_bottom")
	w("\n\n\t</div><!-- #primary -->\n\n")
	if astraPageLayout() == "right-sidebar" {
		w("\n\t")
		getSidebar("")
		w("\n\n")
	}
	w("\n")
	getFooter()
}

// tplSidebar is sidebar.php.
func tplSidebar() {
	sidebar := applyFilters("astra_get_sidebar", S("sidebar-1")).String()
	w("<div ")
	w(ksesPost(astraAttr("sidebar", Map("id", "secondary", "class", "widget-area secondary"))))
	w(">")
	w("\n\n\t<div class=\"sidebar-main\" >")
	w("\n\t\t")
	do("astra_sidebars_before")
	w("\n\n\t\t")
	if is("is_active_sidebar", S(sidebar)) {
		w(tag("dynamic_sidebar", S(sidebar)))
	}
	w("\n\n\t\t")
	do("astra_sidebars_after")
	w("\n\n\t</div><!-- .sidebar-main -->\n</div><!-- #secondary -->\n")
}

// tplComments is comments.php.
func tplComments() {
	if !Truthy(astraGetOption("enable-comments-area", B(true))) {
		return
	}
	if is("post_password_required") {
		return
	}
	do("astra_comments_before")
	w("\n<div id=\"comments\" class=\"comments-area\">\n\t")
	if is("have_comments") {
		commentTag := applyFilters("astra_comment_title_tag", S("h3")).String()
		w("\n\t<" + commentTag + " class=\"comments-title\">\n\t\t")
		echo("comments_number")
		w("\n\t</" + commentTag + ">\n\t")
		echo("the_comments_navigation")
		w("\n\t")
		echo("wp_list_comments")
		w("\n\t")
		echo("the_comments_navigation")
		w("\n\t")
	}
	if !is("comments_open") && get("get_comments_number").Int() > 0 && is("post_type_supports", get("get_post_type"), S("comments")) {
		w("\n\t<p class=\"no-comments\">")
		w(EscHTML(__("Comments are closed.")))
		w("</p>\n\t")
	}
	echo("comment_form")
	w("\n</div><!-- #comments -->\n")
	do("astra_comments_after")
}

// tplSearchform is searchform.php.
func tplSearchform() {
	w("<form role=\"search\" method=\"get\" class=\"search-form\" action=\"")
	w(escURL(get("home_url", S("/")).String()))
	w("\">\n\t<label>\n\t\t<span class=\"screen-reader-text\">")
	w(x("Search for:", "label"))
	w("</span>\n\t\t<input type=\"search\" class=\"search-field\" placeholder=\"")
	w(escAttr(x("Search &hellip;", "placeholder")))
	w("\" value=\"")
	w(escAttr(get("get_search_query", B(false)).String()))
	w("\" name=\"s\" />\n\t</label>\n\t<input type=\"submit\" class=\"search-submit\" value=\"")
	w(escAttr(x("Search", "submit button")))
	w("\" />\n</form>\n")
}

// tplContent is template-parts/content.php: the default content template.
func tplContent() {
	do("astra_entry_before")
	w("\n<article ")
	echo("post_class")
	w(">\n\t")
	do("astra_entry_top")
	w("\n\t<header class=\"entry-header\">\n\t\t")
	echo("the_title", S(`<h2 class="entry-title"><a href="`), S(""), S(`" rel="bookmark">`), S("</a></h2>"))
	w("\n\t</header><!-- .entry-header -->\n\t<div class=\"entry-content\">\n\t\t")
	echo("the_content")
	w("\n\t</div><!-- .entry-content -->\n\t")
	do("astra_entry_bottom")
	w("\n</article><!-- #post-## -->\n")
	do("astra_entry_after")
}

// tplContentBlog is template-parts/content-blog.php.
func tplContentBlog() {
	do("astra_entry_before")
	w("\n<article\n")
	w(ksesPost(astraAttr("article-blog", Map("id", "post-"+get("get_the_ID").String(), "class", ""))))
	w("\n>\n\t")
	do("astra_entry_top")
	w("\n\t")
	do("astra_entry_content_blog")
	w("\n\t")
	do("astra_entry_bottom")
	w("\n</article><!-- #post-## -->\n")
	do("astra_entry_after")
}

// tplContentSingle is template-parts/content-single.php.
func tplContentSingle() {
	do("astra_entry_before")
	w("\n<article\n")
	w(ksesPost(astraAttr("article-single", Map("id", "post-"+get("get_the_ID").String(), "class", ""))))
	w("\n>\n\t")
	do("astra_entry_top")
	w("\n\t")
	do("astra_entry_content_single")
	w("\n\t")
	do("astra_entry_bottom")
	w("\n</article><!-- #post-## -->\n")
	do("astra_entry_after")
}

// tplContentPage is template-parts/content-page.php.
func tplContentPage() {
	do("astra_entry_before")
	w("\n<article\n")
	w(ksesPost(astraAttr("article-page", Map("id", "post-"+get("get_the_ID").String(), "class", ""))))
	w("\n>\n\t")
	do("astra_entry_top")
	w("\n\t")
	do("astra_entry_content_single_page")
	w("\n\t")
	do("astra_entry_bottom")
	w("\n</article><!-- #post-## -->\n")
	do("astra_entry_after")
}

// tplContent404 is template-parts/content-404.php.
func tplContent404() {
	w("\n<section class=\"error-404 not-found\">\n\t<header class=\"page-header\">\n\t\t<h1 class=\"page-title\">")
	w(EscHTML(__("Oops! That page can&rsquo;t be found.")))
	w("</h1>\n\t</header><!-- .page-header -->\n\n\t<div class=\"page-content\">\n\t\t<p>")
	w(EscHTML(__("It looks like nothing was found at this location. Maybe try one of the links below or a search?")))
	w("</p>\n\t\t")
	echo("get_search_form")
	w("\n\t</div><!-- .page-content -->\n</section><!-- .error-404 -->\n")
}

// tplContentNone is template-parts/content-none.php.
func tplContentNone() {
	w("\n<section class=\"no-results not-found\">\n\t<header class=\"page-header\">\n\t\t")
	if is("is_home") && site.h.Can("publish_posts") {
		w("<h1 class=\"page-title\">")
		w(EscHTML(__("Nothing Found")))
		w("</h1>\n\t</header>\n\t<div class=\"page-content\">\n\t\t<p>")
		w(__("Ready to publish your first post?"))
		w(" <a href=\"")
		w(escURL(get("admin_url", S("post-new.php")).String()))
		w("\">")
		w(__("Get started here"))
		w("</a>.</p>\n\t")
	} else if is("is_search") {
		w("<h1 class=\"page-title\">")
		w(EscHTML(__("Nothing Found")))
		w("</h1>\n\t</header>\n\t<div class=\"page-content\">\n\t\t<p>")
		w(EscHTML(__("Sorry, but nothing matched your search terms. Please try again with some different keywords.")))
		w("</p>\n\t\t")
		echo("get_search_form")
		w("\n\t")
	} else {
		w("<h1 class=\"page-title\">")
		w(EscHTML(__("Nothing Found")))
		w("</h1>\n\t</header>\n\t<div class=\"page-content\">\n\t\t<p>")
		w(EscHTML(__("It seems we can&rsquo;t find what you&rsquo;re looking for. Perhaps searching can help.")))
		w("</p>\n\t\t")
		echo("get_search_form")
		w("\n\t")
	}
	w("</div><!-- .page-content -->\n</section><!-- .no-results -->\n")
}

// tplScrollToTop is template-parts/scroll-to-top.php.
func tplScrollToTop() {
	if !Truthy(astraGetOption("scroll-to-top-enable")) {
		return
	}
	alignment := astraGetOption("scroll-to-top-icon-position", S("right")).String()
	devices := astraGetOption("scroll-to-top-on-devices", S("both")).String()
	w(`<div id="ast-scroll-top" tabindex="0" class="ast-scroll-top-icon ast-scroll-to-top-`)
	w(escAttr(alignment))
	w(`" data-on-devices="`)
	w(escAttr(devices))
	w("\">\n\t")
	w(`<span class="screen-reader-text">`)
	w(EscHTML(__("Scroll to Top")))
	w("</span>\n</div>")
}

// tplHeaderMainLayout is template-parts/header/header-main-layout.php.
func tplHeaderMainLayout() {
	w("\n<div class=\"main-header-bar-wrap\">\n\t<div class=\"main-header-bar\">\n\t\t")
	do("astra_main_header_bar_top")
	w("\n\t\t<div class=\"ast-container\">\n\n\t\t\t<div class=\"ast-flex main-header-container\">\n")
	// Site branding.
	w("\t\t\t\t<div class=\"site-branding\">\n")
	w("\t\t\t\t\t<div class=\"ast-site-identity\">\n")
	// Site title.
	display := astraGetOption("display-site-title-responsive")
	showTitle := true
	if display.K != Null {
		showTitle = Truthy(display.Get("desktop"))
	}
	if showTitle {
		w("\t\t\t\t\t\t<span class=\"site-title\">\n")
		w("\t\t\t\t\t\t\t<a href=\"")
		w(escURL(get("home_url", S("/")).String()))
		w("\" rel=\"home\">")
		echo("bloginfo", S("name"))
		w("</a>\n")
		w("\t\t\t\t\t\t</span>\n")
	}
	// Tagline.
	displayTag := astraGetOption("display-site-tagline-responsive")
	showTag := false
	if displayTag.K != Null {
		showTag = Truthy(displayTag.Get("desktop"))
	}
	if showTag {
		w("\t\t\t\t\t\t<p class=\"site-description\">")
		echo("bloginfo", S("description"))
		w("</p>\n")
	}
	w("\t\t\t\t\t</div><!-- .ast-site-identity -->\n")
	w("\t\t\t\t</div><!-- .site-branding -->\n")
	// Navigation.
	w("\t\t\t\t<nav class=\"main-navigation\">\n")
	do("astra_masthead_toggle_buttons_before")
	do("astra_masthead_toggle_buttons")
	do("astra_masthead_toggle_buttons_after")
	w("\t\t\t\t\t")
	echo("wp_nav_menu", Map("theme_location", "primary", "menu_id", "primary-menu", "container", "div", "container_class", "main-nav"))
	w("\n\t\t\t\t</nav><!-- .main-navigation -->\n")
	do("astra_masthead_content")
	w("\n\t\t\t</div><!-- Main Header Container -->\n\t\t</div><!-- ast-container -->\n\t\t")
	do("astra_main_header_bar_bottom")
	w("\n\t</div> <!-- Main Header Bar -->\n</div> <!-- Main Header Bar Wrap -->\n")
}

// tplFooterSmlLayout is template-parts/footer/footer-sml-layout.php.
func tplFooterSmlLayout() {
	section1 := astraGetSmallFooter("footer-sml-section-1")
	section2 := astraGetSmallFooter("footer-sml-section-2")
	// Default copyright when both sections are empty.
	if section1 == "" && section2 == "" {
		siteName := get("get_bloginfo", S("name")).String()
		section1 = "Copyright &copy; 2024 " + EscHTML(siteName)
	}
	w("\n<div class=\"ast-small-footer footer-sml-layout-1\">\n\t<div class=\"ast-footer-overlay\">\n\t\t<div class=\"ast-container\">\n\t\t\t<div class=\"ast-small-footer-wrap\" >\n")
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

// astraGetSmallFooter is astra_get_small_footer(): returns the content
// of a small footer section.
func astraGetSmallFooter(section string) string {
	content := astraGetOption(section, S("")).String()
	if content == "" {
		return ""
	}
	switch content {
	case "custom":
		html := astraGetOption(section+"-credit", S("")).String()
		if html == "" {
			return ""
		}
		return `<div class="ast-small-footer-section-` + section + `-credit">` + ksesPost(html) + `</div>`
	case "widget":
		return tag("dynamic_sidebar", S(section))
	case "menu":
		return tag("wp_nav_menu", Map("theme_location", "footer_menu", "menu_id", "footer-menu", "container", "", "depth", 1))
	}
	return ksesPost(content)
}

// tplAdvancedFooterLayout4 is template-parts/advanced-footer/layout-4.php.
func tplAdvancedFooterLayout4() {
	// Skip if no widgets are active and user is not logged in.
	hasAny := is("is_active_sidebar", S("advanced-footer-widget-1")) ||
		is("is_active_sidebar", S("advanced-footer-widget-2")) ||
		is("is_active_sidebar", S("advanced-footer-widget-3")) ||
		is("is_active_sidebar", S("advanced-footer-widget-4"))
	if !hasAny && !site.h.Can("read") {
		return
	}
	w("\n<div class=\"footer-adv footer-adv-layout-4\">\n\t<div class=\"footer-adv-overlay\">\n\t\t<div class=\"ast-container\">\n\t\t\t<div class=\"ast-row\">\n")
	for i := 1; i <= 4; i++ {
		num := itoa(int64(i))
		w("\t\t\t\t<div class=\"")
		w(ksesPost(astraAttr("ast-layout-4-grid", NewArray())))
		w(" footer-adv-widget footer-adv-widget-" + num + "\">\n\t\t\t\t\t")
		astraGetFooterWidget("advanced-footer-widget-" + num)
		w("\n\t\t\t\t</div>\n")
	}
	w("\t\t\t</div><!-- .ast-row -->\n\t\t</div><!-- .ast-container -->\n\t</div><!-- .footer-adv-overlay-->\n</div><!-- .ast-theme-footer .footer-adv-layout-4 -->\n")
}

// astraGetFooterWidget is astra_get_footer_widget(): prints a sidebar.
func astraGetFooterWidget(sidebarID string) {
	if is("is_active_sidebar", S(sidebarID)) {
		w(tag("dynamic_sidebar", S(sidebarID)))
	}
}

// tplBlogLayout is template-parts/blog/blog-layout.php.
func tplBlogLayout() {
	w("<div ")
	astraBlogLayoutClass("blog-layout-1")
	w(">\n\t<div class=\"post-content ast-grid-common-col\" >\n\t\t")
	astraBlogPostThumbnailAndTitleOrder()
	w("\n\t\t<div class=\"entry-content clear\">\n\t\t\t")
	do("astra_entry_content_before")
	do("astra_entry_content_after")
	w("\n\t\t</div><!-- .entry-content .clear -->\n\t</div><!-- .post-content -->\n</div> <!-- .blog-layout-1 -->\n")
}

// astraBlogLayoutClass is astra_blog_layout_class( $layout ).
func astraBlogLayoutClass(layout string) {
	classes := applyFilters("astra_blog_layout_class", S(layout)).String()
	w("class=\"" + escAttr(classes) + "\"")
}

// astraBlogPostThumbnailAndTitleOrder is astra_blog_post_thumbnail_and_title_order().
func astraBlogPostThumbnailAndTitleOrder() {
	structure := astraGetOption("blog-post-structure")
	if structure.K == Null || !structure.IsArray() {
		// Default structure: image, title-meta (title is included in title-meta).
		do("astra_blog_post_featured_format")
		astraGetBlogPostTitleMeta()
		return
	}
	for _, item := range structure.Values() {
		switch item.String() {
		case "image":
			astraGetBlogPostThumbnail("archive")
		case "title":
			astraGetBlogPostTitle()
		case "title-meta":
			astraGetBlogPostTitleMeta()
		case "excerpt":
			astraTheExcerpt()
		case "read-more":
			astraPostLink()
		}
	}
}

// astraGetBlogPostThumbnail is astra_get_blog_post_thumbnail().
func astraGetBlogPostThumbnail(typ string) {
	if typ == "archive" {
		astraGetPostThumbnail(`<div class="ast-blog-featured-section post-thumb ast-blog-single-element">`, `</div>`)
	} else {
		astraGetPostThumbnail("", "")
	}
}

// astraGetPostThumbnail is astra_get_post_thumbnail().
func astraGetPostThumbnail(before, after string) {
	if !is("has_post_thumbnail") {
		return
	}
	w(before)
	w(`<a href="`)
	echo("the_permalink")
	w(`">`)
	echo("the_post_thumbnail")
	w(`</a>`)
	w(after)
}

// astraGetBlogPostTitle is astra_get_blog_post_title().
func astraGetBlogPostTitle() {
	permalink := tag("the_permalink")
	w(`<h2 class="entry-title"><a href="`)
	w(escURL(permalink))
	w(`" rel="bookmark">`)
	echo("the_title")
	w("</a></h2>\n")
}

// astraGetBlogPostTitleMeta is astra_get_blog_post_title_meta().
func astraGetBlogPostTitleMeta() {
	w("\n<header class=\"entry-header ast-blog-single-element ast-blog-meta-container\">\n\t")
	// Title.
	astraGetBlogPostTitle()
	// Meta.
	astraBlogGetPostMeta()
	w("\n</header><!-- .entry-header -->\n")
}

// astraBlogGetPostMeta is astra_blog_get_post_meta().
func astraBlogGetPostMeta() {
	postMetas := astraGetOption("blog-meta")
	if postMetas.K == Null || !postMetas.IsArray() {
		return
	}
	output := astraGetPostMeta(postMetas, "/")
	if output != "" {
		w(`<div class="entry-meta">`)
		w(output)
		w(`</div>`)
	}
}

// astraGetPostMeta is astra_get_post_meta( $post_meta, $separator ).
func astraGetPostMeta(postMeta V, separator string) string {
	var parts []string
	for _, meta := range postMeta.Values() {
		switch meta.String() {
		case "author":
			parts = append(parts, `<span class="posted-by"><span class="ast-author-text">`+EscHTML(astraDefaultStrings("string-blog-meta-author-by"))+`</span>`+tag("the_author_posts_link")+`</span>`)
		case "date":
			parts = append(parts, `<span class="posted-on">`+tag("the_date")+`</span>`)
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
			parts = append(parts, `<span class="comments-link">`+tag("comments_popup_link", S(astraDefaultStrings("string-blog-meta-leave-a-comment")), S(astraDefaultStrings("string-blog-meta-one-comment")), S(astraDefaultStrings("string-blog-meta-multiple-comment")))+`</span>`)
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

// astraTheExcerpt is astra_the_excerpt().
func astraTheExcerpt() {
	content := astraGetOption("blog-post-content", S("excerpt")).String()
	if content == "full-content" {
		echo("the_content")
	} else {
		echo("the_excerpt")
	}
}

// astraPostLink is astra_post_link().
func astraPostLink() {
	w(`<p class="ast-read-more-container">`)
	w(`<a class="ast-button" href="`)
	echo("the_permalink")
	w(`">`)
	w(EscHTML(__("Read More")))
	w(` &raquo;</a></p>`)
}

// tplSingleLayout is template-parts/single/single-layout.php.
func tplSingleLayout() {
	w("<div class=\"single-layout-1\">\n\n\t")
	do("astra_single_header_before")
	w("\n\n\t")
	// Entry header with title.
	w("<header class=\"entry-header\">\n\n\t\t")
	do("astra_single_header_top")
	w("\n\n\t\t")
	// Title.
	echo("the_title", S(`<h1 class="entry-title" itemprop="headline">`), S("</h1>"))
	w("\n\n\t\t")
	// Post meta for single.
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
	w("\n\n\t")
	// Entry content.
	w("<div class=\"entry-content clear\">\n\n\t\t")
	do("astra_entry_content_before")
	w("\n\n\t\t")
	echo("the_content")
	w("\n\n\t\t")
	do("astra_entry_content_after")
	w("\n\n\t\t")
	echo("wp_link_pages", Map("before", `<div class="page-links">`+EscHTML(astraDefaultStrings("string-single-page-links-before")), "after", "</div>", "link_before", `<span class="page-link">`, "link_after", "</span>"))
	w("\n\t</div><!-- .entry-content .clear -->\n</div>\n")
}

// tplSingleContentHeader is template-parts/single/content-header.php (for pages).
func tplSingleContentHeader() {
	// Entry header.
	w("<header class=\"entry-header\">\n\t")
	echo("the_title", S(`<h1 class="entry-title" itemprop="headline">`), S("</h1>"))
	w("\n</header> <!-- .entry-header -->\n\n")
	// Entry content.
	w("<div class=\"entry-content clear\">\n\n\t")
	do("astra_entry_content_before")
	w("\n\n\t")
	echo("the_content")
	w("\n\n\t")
	do("astra_entry_content_after")
	w("\n\n\t")
	echo("wp_link_pages", Map("before", `<div class="page-links">`+EscHTML(astraDefaultStrings("string-single-page-links-before")), "after", "</div>", "link_before", `<span class="page-link">`, "link_after", "</span>"))
	w("\n</div><!-- .entry-content .clear -->\n")
}

// tpl404Layout is template-parts/404/404-layout.php.
func tpl404Layout() {
	w("<div ")
	w(ksesPost(astraAttr("404_page", Map("class", "ast-404-layout-1"))))
	w(" >\n\n\t")
	w(`<header class="page-header"><h1 class="page-title">`)
	echo("the_title")
	w("</h1></header><!-- .page-header -->\n\n\t")
	w("<div class=\"page-content\">\n\n\t\t<h3 class=\"page-sub-title\">\n\t\t\t")
	w(EscHTML(astraDefaultStrings("string-404-sub-title")))
	w("\n\t\t</h3>\n\n\t\t<div class=\"ast-404-search\">\n\t\t\t")
	echo("get_search_form")
	w("\n\t\t</div>\n\n\t</div><!-- .page-content -->\n</div>\n")
}
