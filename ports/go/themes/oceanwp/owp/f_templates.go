// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// 404.php, searchform.php, the sidebars and partials/none.php.

// oceanwpSearchForm is get_search_form( $args ) over the theme's
// searchform.php: what it prints, through the get_search_form filter.
// The caller prints it when $args['echo'] is true.
func oceanwpSearchForm(args V) string {
	do("pre_get_search_form", args)
	defaults := Map("echo", true, "aria_label", "")
	args = ParseArgs(args, defaults)
	args = Merge(defaults, applyFilters("search_form_args", args))
	saved := site.args
	site.args = args
	form := capture(func() { include("searchform.php") })
	site.args = saved
	result := applyFilters("get_search_form", S(form), args)
	if result.K == Null {
		return form
	}
	return result.String()
}

// oceanGetSiteNameAnchors is ocean_get_site_name_anchors().
func oceanGetSiteNameAnchors(content string) string {
	result := "#"
	if content != "" && content != "0" {
		result = escURL(get("home_url", S("/#")).String()) + content
	}
	return applyFilters("ocean_site_name_anchors", S(result)).String()
}

// fOtherTemplates adds 404.php, searchform.php, the sidebars and partials/none.php.
func fOtherTemplates() {
	template("404.php", func() {
		getID := mod("ocean_error_page_template", false)
		content := oceanwpErrorPageTemplateContent()
		blank := modIs("ocean_error_page_blank", "off", "on")
		if blank {
			w("\n\t<!DOCTYPE html>\n\t<html class=\"")
			w(escAttr(oceanwpHtmlClasses()))
			w("\" ")
			echo("language_attributes")
			w(">\n\t\t<head>\n\t\t\t<meta charset=\"")
			echo("bloginfo", S("charset"))
			w("\">\n\t\t\t<link rel=\"profile\" href=\"https://gmpg.org/xfn/11\">\n\n\t\t\t")
			echo("wp_head")
			w("\t\t</head>\n\n\t\t<!-- Begin Body -->\n\t\t<body ")
			echo("body_class")
			oceanwpSchemaMarkup("html")
			w(">\n\n\t\t\t")
			echo("wp_body_open")
			w("\n\t\t\t")
			do("ocean_before_outer_wrap")
			w("\n\t\t\t<div id=\"outer-wrap\" class=\"site clr\">\n\n\t\t\t\t<a class=\"skip-link screen-reader-text\" href=\"#main\">")
			w(EscHTML(oceanwpThemeStrings("owp-string-header-skip-link")))
			w("</a>\n\n\t\t\t\t")
			do("ocean_before_wrap")
			w("\n\t\t\t\t<div id=\"wrap\" class=\"clr\">\n\n\t\t\t\t\t")
			do("ocean_before_main")
			w("\n\t\t\t\t\t<main id=\"main\" class=\"site-main clr\"")
			oceanwpSchemaMarkup("main")
			w(" role=\"main\">\n\n\t")
		} else {
			getHeader()
		}
		w("\n\t\t\t\t\t\t")
		do("ocean_before_content_wrap")
		w("\n\t\t\t\t\t\t<div id=\"content-wrap\" class=\"container clr\">\n\n\t\t\t\t\t\t\t")
		do("ocean_before_primary")
		w("\n\t\t\t\t\t\t\t<div id=\"primary\" class=\"content-area clr\">\n\n\t\t\t\t\t\t\t\t")
		do("ocean_before_content")
		w("\n\t\t\t\t\t\t\t\t<div id=\"content\" class=\"clr site-content\">\n\n\t\t\t\t\t\t\t\t\t")
		do("ocean_before_content_inner")
		w("\n\t\t\t\t\t\t\t\t\t<article class=\"entry clr\">\n\n\t\t\t\t\t\t\t\t\t\t")
		if !Empty(getID) {
			// Elementor, Beaver Builder and SiteOrigin are not active.
			w(fTemplateOutput(getID, content, "ocean_error_page_template_content"))
		} else {
			w("\n\t\t\t\t\t\t\t\t\t\t\t\t<div class=\"error404-content clr\">\n\t\t\t\t\t\t\t\t\t\t\t\t\t")
			if logo := mod("ocean_404_logo", false); !Empty(logo) {
				w("\n\t\t\t\t\t\t\t\t\t\t\t\t\t\t<img src=\"")
				w(escURL(logo.String()))
				w("\" alt=\"")
				w(escHTML__("404 Logo"))
				w("\" title=\"")
				w(escHTML__("404 Logo"))
				w("\" />\n\t\t\t\t\t\t\t\t\t\t\t\t\t")
			}
			w("\n\t\t\t\t\t\t\t\t\t\t\t\t\t<h2 class=\"error-title\">")
			w(escHTML__("This page could not be found!"))
			w("</h2>\n\t\t\t\t\t\t\t\t\t\t\t\t\t<p class=\"error-text\">")
			w(escHTML__("We are sorry. But the page you are looking for is not available."))
			w("<br />")
			w(escHTML__("Perhaps you can try a new search."))
			w("</p>\n\t\t\t\t\t\t\t\t\t\t\t\t\t")
			w(oceanwpSearchForm(NewArray()))
			w("\t\t\t\t\t\t\t\t\t\t\t\t\t<a class=\"error-btn button\" href=\"")
			w(escURL(get("home_url", S("/")).String()))
			w("\">")
			w(escHTML__("Back To Homepage"))
			w("</a>\n\n\t\t\t\t\t\t\t\t\t\t\t\t</div><!-- .error404-content -->\n\n\t\t\t\t\t\t\t\t\t\t\t\t")
		}
		w("\n\t\t\t\t\t\t\t\t\t</article><!-- .entry -->\n\n\t\t\t\t\t\t\t\t\t")
		do("ocean_after_content_inner")
		w("\n\t\t\t\t\t\t\t\t</div><!-- #content -->\n\n\t\t\t\t\t\t\t\t")
		do("ocean_after_content")
		w("\n\t\t\t\t\t\t\t</div><!-- #primary -->\n\n\t\t\t\t\t\t\t")
		do("ocean_after_primary")
		w("\n\t\t\t\t\t\t</div><!-- #content-wrap -->\n\n\t\t\t\t\t\t")
		do("ocean_after_content_wrap")
		w("\n")
		if modIs("ocean_error_page_blank", "off", "on") {
			w("\n\t\t\t\t\t</main><!-- #main-content -->\n\n\t\t\t\t\t")
			do("ocean_after_main")
			w("\n\t\t\t\t</div><!-- #wrap -->\n\n\t\t\t\t")
			do("ocean_after_wrap")
			w("\n\t\t\t</div><!-- .outer-wrap -->\n\n\t\t\t")
			do("ocean_after_outer_wrap")
			w("\n\t\t\t")
			echo("wp_footer")
			w("\n\t\t</body>\n\t</html>\n\n\t")
		} else {
			getFooter()
		}
	})

	template("searchform.php", func() {
		postType := mod("ocean_menu_search_source", "any")
		id := oceanwpUniqueId("ocean-search-form-")
		displayLabel := oceanwpIsAccessibilityFeatureEnabled("ocean_display_header_search_form_label", none)
		customLabel := oceanwpGetHeaderSearchFormLabel()
		formAria := oceanwpThemeStrings("owp-string-search-form-label")
		inputAria := oceanwpThemeStrings("owp-string-search-field")
		placeholder := oceanwpThemeStrings("owp-string-search-text")
		closeNotice := oceanwpThemeStrings("owp-string-esc-close-notice")
		labelText := formAria
		if !Empty(customLabel) {
			labelText = customLabel.String()
		}
		formAttr, inputAttr := "", ""
		if !displayLabel {
			formAttr = `aria-label="` + escAttr(labelText) + `"`
			inputAttr = `aria-label="` + escAttr(inputAria) + `"`
		}
		desc := id + "-desc"
		w("\n<form ")
		w(formAttr)
		w(" role=\"search\" method=\"get\" class=\"searchform\" action=\"")
		w(escURL(get("home_url", S("/")).String()))
		w("\">\n\n\t")
		if displayLabel {
			w("        <label for=\"")
			w(escAttr(id))
			w("\" class=\"header-search-visible-label\">\n            ")
			w(EscHTML(labelText))
			w("        </label>\n    ")
		}
		w("\n\t<input type=\"search\" id=\"")
		w(escAttr(id))
		w("\" class=\"field\" autocomplete=\"off\" placeholder=\"")
		w(escAttr(placeholder))
		w("\" name=\"s\" ")
		w(inputAttr)
		w(" aria-describedby=\"")
		w(escAttr(desc))
		w("\">\n\n\t")
		if !postType.Is("any") {
			w("        <input type=\"hidden\" name=\"post_type\" value=\"")
			w(escAttr(postType.String()))
			w("\">\n    ")
		}
		w("    ")
		do("wpml_add_language_form_field")
		w("\n\t<span id=\"")
		w(escAttr(desc))
		w("\" class=\"screen-reader-text\">\n        ")
		w(EscHTML(closeNotice))
		w("    </span>\n\n</form>\n")
	})

	template("sidebar-left.php", func() {
		w("\n")
		do("ocean_before_sidebar")
		w("\n<aside id=\"left-sidebar\" class=\"sidebar-container widget-area sidebar-secondary\"")
		oceanwpSchemaMarkup("sidebar")
		w(" role=\"complementary\" aria-label=\"")
		w(escHTML__("Secondary Sidebar"))
		w("\">\n\n\t")
		do("ocean_before_sidebar_inner")
		w("\n\t<div id=\"left-sidebar-inner\" class=\"clr\">\n\n\t\t")
		if sidebar := oceanwpGetSecondSidebar("sidebar-2"); sidebar != "" && sidebar != "0" {
			w(tag("dynamic_sidebar", S(sidebar)))
		}
		w("\n\t</div><!-- #sidebar-inner -->\n\n\t")
		do("ocean_after_sidebar_inner")
		w("\n</aside><!-- #sidebar -->\n\n")
		do("ocean_after_sidebar")
	})

	template("sidebar.php", func() {
		if layout := oceanwpPostLayout(); layout == "full-screen" || layout == "full-width" {
			return
		}
		w("\n")
		do("ocean_before_sidebar")
		w("\n<aside id=\"right-sidebar\" class=\"sidebar-container widget-area sidebar-primary\"")
		oceanwpSchemaMarkup("sidebar")
		w(" role=\"complementary\" aria-label=\"")
		w(escHTML__("Primary Sidebar"))
		w("\">\n\n\t")
		do("ocean_before_sidebar_inner")
		w("\n\t<div id=\"right-sidebar-inner\" class=\"clr\">\n\n\t\t")
		if sidebar := oceanwpGetSidebar("sidebar"); sidebar != "" && sidebar != "0" {
			w(tag("dynamic_sidebar", S(sidebar)))
		}
		w("\n\t</div><!-- #sidebar-inner -->\n\n\t")
		do("ocean_after_sidebar_inner")
		w("\n</aside><!-- #right-sidebar -->\n\n")
		do("ocean_after_sidebar")
	})

	template("partials/none.php", func() {
		w("\n<div class=\"page-content\">\n\n\t")
		switch {
		case is("is_home") && site.h.Can("publish_posts"):
			w("\n\t\t<p>\n\t\t\t")
			w(sprintf(escHTML__("Ready to publish your first post? %1$sGet started here%2$s."),
				`<a href="`+escURL(get("admin_url", S("post-new.php")).String())+`" target="_blank">`, "</a>"))
		case is("is_search"):
			w("\n\t\t<p>\n\t\t\t")
			w(escHTML__("Sorry, but nothing matched your search terms. Please try again with different keywords."))
		case is("is_category"):
			w("\n\t\t<p>\n\t\t\t")
			w(escHTML__("There aren't any posts currently published in this category."))
		case is("is_tax"):
			w("\n\t\t<p>\n\t\t\t")
			w(escHTML__("There aren't any posts currently published under this taxonomy."))
		case is("is_tag"):
			w("\n\t\t<p>\n\t\t\t")
			w(escHTML__("There aren't any posts currently published under this tag."))
		default:
			w("\n\t\t<p>\n\t\t\t")
			w(escHTML__("It seems we can&rsquo;t find what you&rsquo;re looking for."))
		}
		w("\t\t</p>\n\n\t")
		w("\n</div><!-- .page-content -->\n")
	})
}
