// SPDX-License-Identifier: AGPL-3.0-or-later

package asc

import "strings"

// The theme's template files, as PHP prints them.
func init() {
	template("header.php", header)
	template("footer.php", footer)
	template("index.php", index)
	template("archive.php", archive)
	template("search.php", search)
	template("single.php", single)
	template("page.php", func() { page("page.php") })
	template("page-full-width.php", func() { page("page-full-width.php") })
	template("page-left-sidebar.php", func() { page("page-left-sidebar.php") })
	template("404.php", notFound)
	template("no-results.php", noResults)
	template("sidebar.php", sidebar)
	template("sidebar-footer.php", sidebarFooter)
	template("searchform.php", searchForm)
	template("comments.php", comments)
	template("image.php", image)
	template("template-parts/content.php", content)
	template("template-parts/content-single.php", contentSingle)
	template("template-parts/content-page.php", contentPage)
	template("template-parts/header-banner.php", banner)
	template("template-parts/header-searchform.php", headerSearchForm)
	template("template-parts/header/header-contactinfo.php", contactInfo)
	template("template-parts/header/header-logo.php", logo)
	template("template-parts/header/header-menu.php", menu)
	template("template-parts/header/header-socialmedia.php", socialMedia)
}

// TemplateNames are the page templates' Template Name headers, by file.
var TemplateNames = map[string]string{
	"page-full-width.php":   "Full Width Page",
	"page-left-sidebar.php": "Left Sidebar Page",
}

// the loop: fn for each post of the main query.
func loop(fn func()) {
	for site.h.HavePosts() {
		site.h.ThePost()
		fn()
	}
}

// commentsTemplate is comments_template(): the file the host names, rendered.
func commentsTemplate() { include(get("comments_template").String()) }

// maybeComments loads the comment template when comments are open or there are some.
func maybeComments() {
	if is("comments_open") || !Loose(S("0"), get("get_comments_number")) {
		commentsTemplate()
	}
}

func header() {
	w("<!DOCTYPE html>\n")
	do("ascent_html_before")
	w("\n<html ")
	echo("language_attributes")
	w(">\n<head>\n    ")
	do("ascent_head_top")
	w("\n    <meta charset=\"")
	echo("bloginfo", S("charset"))
	w("\">\n    <meta name=\"viewport\" content=\"width=device-width\">\n    <link rel=\"profile\" href=\"http://gmpg.org/xfn/11\">\n    <link rel=\"pingback\" href=\"")
	echo("bloginfo", S("pingback_url"))
	w("\">\n\n    ")
	font := opt("asc_body_font_family", B(false))
	w("\n    ")
	do("ascent_head_bottom")
	w("\n    ")
	echo("wp_head")
	w("\n    ")
	if Truthy(font) {
		w("      ")
		name, _, _ := strings.Cut(font.String(), "|||")
		w("      <style>\n        body, h1, h2, h3, h4, h5, h6, p, * {\n            font-family: '", EscHTML(name), "', sans-serif, arial;\n        }\n      </style>\n      ")
	}
	w("</head>\n\n<body ")
	echo("body_class")
	w(">\n\n  ")
	echo("wp_body_open")
	w("\n  <a class=\"skip-link screen-reader-text\" href=\"#content\">", escHTML__("Skip to content"), "</a>\n\n  ")
	do("ascent_body_top")
	w("\n    ")
	do("ascent_header_before")
	w("\n    <header id=\"masthead\" class=\"site-header\" role=\"banner\">\n\n        ")
	do("ascent_header_top")
	w("\n        <div class=\"header-top\">\n            <div class=\"container\">\n                <div class=\"row\">\n\n                    <div class=\"col-md-6\">\n                        ")
	templatePart("template-parts/header/header", "contactinfo")
	w("                    </div>\n\n                    <div class=\"col-md-6\">\n                        ")
	templatePart("template-parts/header/header", "socialmedia")
	w("                    </div>\n\n                </div>\n            </div>\n        </div>\n\n        <div id=\"header-main\" class=\"header-bottom\">\n            <div class=\"header-bottom-inner\">\n                <div class=\"container\">\n                    <div class=\"row\">\n                        <div class=\"col-md-3\">\n\n                            ")
	templatePart("template-parts/header/header", "logo")
	w("\n                        </div><!--.col-md-3-->\n\n                        <div class=\"col-md-9\">\n                            <div class=\"header-search pull-right\">\n                                <button type=\"button\" id=\"header-search-button\" aria-expanded=\"false\" aria-controls=\"header-search-form-wrap\" aria-label=\"",
		escAttr(__("Search")), "\"><i class=\"fas fa-search\" aria-hidden=\"true\"></i></button>\n                            </div>\n                            <div class=\"site-navigation pull-right\">\n\n                                ")
	templatePart("template-parts/header/header", "menu")
	w("\n                            </div><!-- .site-navigation -->\n                        </div><!--.col-md-9-->\n                    </div><!--.row-->\n                </div><!-- .container -->\n            </div><!--.header-bottom-inner-->\n        </div><!--.header-bottom-->\n\n        ")
	templatePart("template-parts/header", "searchform")
	w("\n      ")
	do("ascent_header_bottom")
	w("\n    </header><!-- #masthead -->\n\n    ")
	do("ascent_header_after")
	w("\n")
	templatePart("template-parts/header", "banner")
	w("\n\n")
	do("ascent_content_before")
	w("\n<div class=\"main-content\">\n    <div class=\"container\">\n        <div id=\"content\" class=\"main-content-inner\" tabindex=\"-1\">\n\n            ")
	do("ascent_content_top")
}

func footer() {
	scrollTop := on("asc_enable_scroll_to_top")
	copyright := opt("asc_copyright", B(false))
	w("            ")
	do("ascent_content_bottom")
	w(" \n\n        </div><!-- close .*-inner (main-content) -->\n    </div><!-- close .container -->\n</div><!-- close .main-content -->\n\n")
	do("ascent_content_after")
	w("\n\n    ")
	do("ascent_footer_before")
	w("\n    <footer id=\"colophon\" class=\"site-footer\" role=\"contentinfo\">\n\n        ")
	do("ascent_footer_top")
	w("\n        <div class=\"container animated fadeInLeft\">\n            <div class=\"row\">\n                <div class=\"site-footer-inner col-sm-12 clearfix\">\n                ")
	getSidebar("footer")
	w("                </div>\n            </div>\n        </div><!-- close .container -->\n\n        <div id=\"footer-info\">\n            <div class=\"container\">\n                <div class=\"site-info\">\n\n                    ")
	do("ascent_credits")
	w("\n                    ")
	if Truthy(copyright) {
		w("\n                        ", ksesPost(copyright.String()), "\n                    ")
	} else {
		w("\n                        <a href=\"", homeURL(), "\">")
		w(sprintf(escHTML__("&copy; %1$s %2$s. All rights reserved"), EscHTML(get("date_i18n", S("Y")).String()), EscHTML(get("get_bloginfo", S("name")).String())))
		w("</a>\n                        <span class=\"sep\"> | </span>\n                        ", escHTML__("Ascent by"), " <a href=\"https://hyscaler.com/\" rel=\"nofollow\">HyScaler</a>\n\n                    ")
	}
	w("                    \n                </div><!-- close .site-info -->\n            </div>\n        </div>\n\n        ")
	do("ascent_footer_bottom")
	w("\n    </footer><!-- close #colophon -->\n\n    ")
	do("ascent_footer_after")
	w("\n    ")
	if scrollTop {
		w("        <a href=\"#top\" id=\"scroll-top\" aria-label=\"", escAttr(__("Back to top")), "\"></a>\n    ")
	}
	w("\n    ")
	do("ascent_body_bottom")
	w("\n")
	echo("wp_footer")
	w("\n</body>\n</html>\n")
}

func index() {
	getHeader()
	w("\n<div class=\"row\">\n    <div class=\"col-sm-12 col-md-9\">\t\n\t")
	if site.h.HavePosts() {
		w("    \t")
		do("ascent_content_while_before")
		w("\n\t\t")
		loop(func() {
			w("\n\t\t\t")
			do("ascent_entry_before")
			w("\n\t\t\t")
			templatePart("template-parts/content", get("get_post_format").String())
			w("\t\t\t\n\t\t\t")
			do("ascent_entry_after")
			w("\n\t\t")
		})
		w("\n\t\t")
		contentNav("nav-below")
		w("\n    \t")
		do("ascent_content_while_after")
		w("\n\n\t")
	} else {
		w("\n\t\t")
		do("ascent_entry_before")
		w("\n\t\t")
		templatePart("no-results", "index")
		w("\n\t\t")
		do("ascent_entry_after")
		w("\n\t")
	}
	w("    </div>\n    \n    <div class=\"col-sm-12 col-md-3\">\n        ")
	getSidebar("")
	w("    </div>\n</div>\n")
	getFooter()
}

func archive() {
	getHeader()
	w("\n<div class=\"row\">\n    <div class=\"col-sm-12 col-md-9\">\n\t\t\t<div class=\"content-padder\">\n\n\t\t    ")
	if site.h.HavePosts() {
		w("\n\t\t        <header class=\"page-header\">\n\t\t            ")
		echo("the_archive_title", S(`<h1 class="page-title" itemprop="headline">`), S("</h1>"))
		echo("the_archive_description", S(`<div class="taxonomy-description">`), S("</div>"))
		w("\t\t\t\t</header><!-- .page-header -->\n\n\t\t\t\t")
		do("ascent_content_while_before")
		w("\n\t\t\t\t")
		loop(func() {
			w("\n\t\t\t\t\t")
			do("ascent_entry_before")
			w("\n\t\t\t\t    ")
			templatePart("template-parts/content", get("get_post_format").String())
			w("\n\t\t\t\t    ")
			do("ascent_entry_after")
			w("\n\t\t\t\t")
		})
		w("\n\t\t\t\t")
		do("ascent_content_while_after")
		w("\n\t\t\t\t")
		contentNav("nav-below")
		w("\n\t\t    ")
	} else {
		w("\n\t\t    \t")
		do("ascent_entry_before")
		w("\n\t\t\t\t")
		templatePart("no-results", "archive")
		w("\n\t\t\t\t")
		do("ascent_entry_after")
		w("\n\t\t    ")
	}
	w("\n\t\t</div><!-- .content-padder -->\n\n    </div>\n\n    <div class=\"col-sm-12 col-md-3\">\n        ")
	getSidebar("")
	w("    </div>\n</div>\n")
	getFooter()
}

func search() {
	getHeader()
	w("\n<div class=\"row\">\n    <div class=\"col-sm-12 col-md-8\">\t\n\t\n\t")
	if site.h.HavePosts() {
		w("\n\t\t<header class=\"page-header\">\n\t\t\t<h1 class=\"entry-title\" itemprop=\"headline\">\n\t\t\t\t")
		w(sprintf(escHTML__("Search Results for: %s"), "<span>"+get("get_search_query").String()+"</span>"))
		w("\t\t\t</h1>\n\t\t</header><!-- .page-header -->\n\n\t\t")
		do("ascent_content_while_before")
		w("\n\t\t")
		loop(func() {
			w("\n\t\t\t")
			do("ascent_entry_before")
			w("\n\t\t\t")
			templatePart("template-parts/content", "search")
			w("\n\t\t\t")
			do("ascent_entry_after")
			w("\n\t\t")
		})
		w("\n\t\t")
		do("ascent_content_while_after")
		w("\n\n\t\t")
		contentNav("nav-below")
		w("\n\t")
	} else {
		w("\n\t\t")
		do("ascent_entry_before")
		w("\n\t\t")
		templatePart("no-results", "search")
		w("\n\t\t")
		do("ascent_entry_after")
		w("\n\t")
	}
	w("\n    </div>\n    \n    <div class=\"col-sm-12 col-md-4\">\n        ")
	getSidebar("")
	w("    </div>\n</div>\n")
	getFooter()
}

func single() {
	getHeader()
	w("\n<div class=\"row\">\n    <div class=\"col-sm-12 col-md-9\">\n\n    \t")
	do("ascent_content_while_before")
	w("\n\t\t")
	loop(func() {
		w("\n\t\t\t\n\t\t\t")
		do("ascent_entry_before")
		w("\n\t\t\t")
		templatePart("template-parts/content", "single")
		w("\n\t\t\t")
		do("ascent_entry_after")
		w("\n\n\t\t\t")
		contentNav("nav-below")
		w("\n\t\t\t")
		maybeComments()
		w("\n\t\t\t")
		do("ascent_content_while_after")
		w("\n\n\t\t")
	})
	w("\n    </div>\n    \n    <div class=\"col-sm-12 col-md-3\">\n        ")
	getSidebar("")
	w("    </div>\n</div>\n")
	getFooter()
}

// page is page.php and its two page templates.
func page(file string) {
	getHeader()
	the := func(afterBefore, afterAfter, afterComments string) {
		w("\n        ")
		do("ascent_content_while_before")
		w("\n        ")
		loop(func() {
			w("\n            ")
			do("ascent_entry_before")
			w(afterBefore)
			templatePart("template-parts/content", "page")
			w("\n            ")
			do("ascent_entry_after")
			w(afterAfter)
			maybeComments()
			w(afterComments)
		})
		w("\n        ")
		do("ascent_content_while_after")
	}
	switch file {
	case "page.php":
		w("\n<div class=\"row\">\n    <div class=\"col-sm-12 col-md-9\">\n")
		the("\n            ", "\n            ", "\n        ")
		w("    </div>\n    \n    <div class=\"col-sm-12 col-md-3\">\n        ")
		getSidebar("")
		w("    </div>\n</div>\n")
	case "page-full-width.php":
		w("\n<div class=\"row\">\n    <div class=\"col-sm-12 col-md-12\">\n")
		the("            \n            ", "\n            ", "        ")
		w("\n    </div>\n</div>\n")
	default:
		w("\n\n<div class=\"row\">\n    \n    <div class=\"col-sm-12 col-md-3\">\n        ")
		getSidebar("")
		w("    </div>\n    \n    <div class=\"col-sm-12 col-md-9\">\n")
		the("\n            ", "            ", "        ")
		w("\n    </div>\n    \n</div>\n")
	}
	getFooter()
}

func notFound() {
	getHeader()
	w("\n<div class=\"row\">\n    <div class=\"col-sm-12 col-md-12\">\n\t\t<section class=\"content-padder error-404 not-found jumbotron text-center\">\n\t    <header class=\"page-header\">\n\t\t<h1 class=\"title large-text\">")
	w(escHTML__("404"), "</h1>\n\t    </header><!-- .page-header -->\n\t    <div class=\"page-content\">\n\t\t<h2 class=\"entry-title\">")
	w(escHTML__("Oops! Something went wrong here."), "</h2>\n\t\t<p>")
	w(escHTML__("Nothing could be found at this location."), "</p>\n\t\t<p>")
	w(escHTML__("Try going back to the"), " <a href=\"", homeURL(), "\"><strong>", escHTML__("Homepage"), "</strong></a> ", escHTML__("instead?"))
	w(" </p>\n\t    </div><!-- .page-content -->\n\t</section><!-- .content-padder -->\n    </div>\n\n</div>\n")
	getFooter()
}

func noResults() {
	w("\n<section class=\"no-results not-found\">\n\t\n\t")
	do("ascent_entry_header_before")
	w("\n\t\t<header class=\"page-header\">\n\t\t\t<h1 class=\"entry-title\" itemprop=\"headline\">", escHTML__("Nothing Found"), "</h1>\n\t\t</header><!-- .page-header -->\n\n\t")
	do("ascent_entry_header_after")
	w("\n\t<div class=\"page-content\">\n\t\t")
	switch {
	case is("is_home") && site.h.Can("publish_posts"):
		w("\n\t\t\t<p>")
		w(sprintf(ksesPost(__(`Ready to publish your first post? <a href="%1$s">Get started here</a>.`)), escURL(get("admin_url", S("post-new.php")).String())))
		w("</p>\n\n\t\t")
	case is("is_search"):
		w("\n\t\t\t<p>", escHTML__("Sorry, but nothing matched your search terms. Please try again with some different keywords."), "</p>\n\t\t\t")
		getSearchForm()
		w("\n\t\t")
	default:
		w("\n\t\t\t<p>", escHTML__("It seems we can&rsquo;t find what you&rsquo;re looking for. Perhaps searching can help."), "</p>\n\t\t\t")
		getSearchForm()
		w("\n\t\t")
	}
	w("\t</div><!-- .page-content -->\n</section><!-- .no-results -->\n")
}

// getSearchForm is get_search_form() over the theme's searchform.php,
// through the get_search_form filter.
func getSearchForm() {
	args := Map("echo", true, "aria_label", "")
	do("pre_get_search_form", args)
	args = Merge(args, applyFilters("search_form_args", args))
	form := capture(func() { include("searchform.php") })
	if result := applyFilters("get_search_form", S(form), args); result.K != Null {
		form = result.String()
	}
	w(form)
}

func searchForm() {
	w("<form role=\"search\" method=\"get\" class=\"search-form\" action=\"", homeURL(), "\">\n\t<label>\n\t\t<input type=\"search\" class=\"search-field\" placeholder=\"")
	w(escAttr(x("Search &hellip;", "placeholder")), "\" value=\"", escAttr(get("get_search_query").String()), "\" name=\"s\" title=\"")
	w(escAttr(x("Search for:", "label")), "\">\n\t</label>\n\t<input type=\"submit\" class=\"search-submit\" value=\"", escAttr(x("Search", "submit button")), "\">\n</form>\n")
}

// dynamicSidebar is dynamic_sidebar( $index ): false when it printed no widget.
func dynamicSidebar(id string) bool {
	if !is("is_active_sidebar", S(id)) {
		return false
	}
	echo("dynamic_sidebar", S(id))
	return true
}

// archivesMeta is the Archives and Meta boxes of a sidebar with no widgets.
func archivesMeta(indent, inner, item string) {
	w(indent, "<aside id=\"archives\" class=\"widget widget_archive\">\n", inner, "<h3 class=\"widget-title\">", escHTML__("Archives"), "</h3>\n", inner, "<ul>\n", item)
	echo("wp_get_archives", Map("type", "monthly"))
	w(inner, "</ul>\n", indent, "</aside>\n\n", indent, "<aside id=\"meta\" class=\"widget widget_meta\">\n", inner, "<h3 class=\"widget-title\">", escHTML__("Meta"), "</h3>\n", inner, "<ul>\n", item)
	echo("wp_register")
	w(item, "<li>")
	echo("wp_loginout")
	w("</li>\n", item)
	do("wp_meta")
}

func sidebar() {
	w("\n")
	do("ascent_sidebars_before")
	w("\n<div class=\"sidebar\">\n\n        <div class=\"sidebar-padder\">\n\n    \t")
	do("ascent_sidebar_top")
	w("\n    \t")
	if !dynamicSidebar("sidebar-1") {
		w("\n    \t    <aside id=\"search\" class=\"widget widget_search\">\n    \t\t   ")
		getSearchForm()
		w("    \t    </aside>\n\n    \t    <aside id=\"archives\" class=\"widget widget_archive\">\n      \t\t    <h3 class=\"widget-title\">", escHTML__("Archives"), "</h3>\n          \t\t<ul>\n          \t\t    ")
		echo("wp_get_archives", Map("type", "monthly"))
		w("          \t\t</ul>\n    \t    </aside>\n\n    \t    <aside id=\"meta\" class=\"widget widget_meta\">\n        \t\t<h3 class=\"widget-title\">", escHTML__("Meta"), "</h3>\n        \t\t<ul>\n        \t\t    ")
		echo("wp_register")
		w("        \t\t    <li>")
		echo("wp_loginout")
		w("</li>\n        \t\t    ")
		do("wp_meta")
		w("        \t\t</ul>\n            </aside>\n\n    \t")
	}
	w("\n        ")
	do("ascent_sidebar_bottom")
	w("\n    </div><!-- close .sidebar-padder -->\n</div><!-- close .sidebar -->\n\n")
	do("ascent_sidebars_after")
}

func sidebarFooter() {
	w("\n<div class=\"sidebar-padder\">\n\n  ")
	do("before_sidebar")
	w("  ")
	if !dynamicSidebar("sidebar-footer") {
		w("\n    <aside id=\"pages\" class=\"widget widget_pages\">\n        ")
		echo("wp_list_pages")
		w("    </aside>\n\n    <aside id=\"search\" class=\"widget widget_search\">\n        ")
		getSearchForm()
		w("    </aside>\n\n")
		archivesMeta("    ", "        ", "            ")
		w("        </ul>\n    </aside>\n\n  ")
	}
	w("\n</div><!-- close .sidebar-padder -->\n")
}
