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
		// Use get_comments_number (served) instead of comments_number (not served).
		commentsNum := get("get_comments_number").Int()
		var commentsTitle string
		switch {
		case commentsNum == 0:
			commentsTitle = __("No Comments")
		case commentsNum == 1:
			commentsTitle = __("1 Comment")
		default:
			commentsTitle = itoa(commentsNum) + " " + __("Comments")
		}
		w("\n\t<" + commentTag + " class=\"comments-title\">\n\t\t")
		w(EscHTML(commentsTitle))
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

// astraGetSmallFooter returns the content of a small footer section.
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

// astraBlogPostThumbnailAndTitleOrder renders the blog post elements
// in the order configured by blog-post-structure.
func astraBlogPostThumbnailAndTitleOrder() {
	structure := astraGetOption("blog-post-structure")
	if structure.K == Null || !structure.IsArray() {
		do("astra_blog_post_featured_format")
		astraGetBlogPostTitleMeta()
		return
	}
	for _, item := range structure.Values() {
		switch item.String() {
		case "image":
			astraGetBlogPostThumbnail()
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

func astraGetBlogPostThumbnail() {
	if !is("has_post_thumbnail") {
		return
	}
	w(`<div class="ast-blog-featured-section post-thumb ast-blog-single-element">`)
	w(`<a href="`)
	echo("the_permalink")
	w(`">`)
	echo("the_post_thumbnail")
	w(`</a></div>`)
}

func astraGetBlogPostTitle() {
	permalink := tag("the_permalink")
	w(`<h2 class="entry-title"><a href="`)
	w(escURL(permalink))
	w(`" rel="bookmark">`)
	echo("the_title")
	w("</a></h2>\n")
}

func astraGetBlogPostTitleMeta() {
	w("\n<header class=\"entry-header ast-blog-single-element ast-blog-meta-container\">\n\t")
	astraGetBlogPostTitle()
	astraBlogGetPostMeta()
	w("\n</header><!-- .entry-header -->\n")
}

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

func astraTheExcerpt() {
	content := astraGetOption("blog-post-content", S("excerpt")).String()
	if content == "full-content" {
		echo("the_content")
	} else {
		echo("the_excerpt")
	}
}

func astraPostLink() {
	w(`<p class="ast-read-more-container"><a class="ast-button" href="`)
	echo("the_permalink")
	w(`">`)
	w(EscHTML(__("Read More")))
	w(` &raquo;</a></p>`)
}
