// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import "strings"

// The theme's top-level templates, page-templates/ and searchform.php.

// archiveLike is index.php, archive.php and search.php: they differ in the
// content action and a few tabs.
func archiveLike(content, afterArea, beforeClose string) {
	w("\n")
	header()
	w("\n")
	do("bloghash_before_container")
	w("\n<div class=\"bloghash-container\">\n\n\t")
	do("bloghash_before_content_area", S("before_post_archive"))
	w(afterArea, "\n\t<div id=\"primary\" class=\"content-area\">\n\n\t\t")
	do("bloghash_before_content")
	w("\n\t\t<main id=\"content\" class=\"site-content\" role=\"main\"")
	schemaMarkup("main")
	w(">\n\n\t\t\t")
	do(content)
	w("\n\t\t</main><!-- #content .site-content -->\n\n\t\t")
	do("bloghash_after_content")
	w("\n\t</div><!-- #primary .content-area -->\n\n\t")
	do("bloghash_sidebar")
	w("\n\t")
	do("bloghash_after_content_area")
	w(beforeClose, "\n</div><!-- END .bloghash-container -->\n\n")
	do("bloghash_after_container")
	w("\n")
	footer()
}

func init() {
	template("404.php", func() {
		w("\n")
		header()
		w("\n<div class=\"bloghash-container\">\n\n\t")
		do("bloghash_before_content_area", S("before_post_archive"))
		w("\n\t<div id=\"primary\" class=\"content-area\">\n\n\t\t")
		do("bloghash_before_content")
		w("\n\t\t<main id=\"content\" class=\"site-content\" role=\"main\"")
		schemaMarkup("main")
		w(">\n\n\t\t\t")
		do("bloghash_content_404")
		w("\n\t\t</main><!-- #content .site-content -->\n\n\t\t")
		do("bloghash_after_content")
		w("\n\t</div><!-- #primary .content-area -->\n\n\t")
		do("bloghash_after_content_area")
		w("\n</div><!-- END .bloghash-container -->\n\n")
		footer()
	})
	template("archive.php", func() { archiveLike("bloghash_content_archive", "", "") })
	template("index.php", func() { archiveLike("bloghash_content", "\t", "\t") })
	template("search.php", func() { archiveLike("bloghash_content_search", "", "") })

	template("page.php", func() {
		w("\n")
		header()
		do("bloghash_before_singular_container")
		w("\n")
		// A page with no content skips the content area, unless a plugin renders its body.
		show := get("get_the_content").String() != "" || pageHasPluginBody()
		if Truthy(applyFilters("bloghash_show_empty_page_body", B(show))) {
			do("bloghash_before_container")
			w("<div class=\"bloghash-container\">\n\n\t")
			singularBody()
			w("\n</div><!-- END .bloghash-container -->\n")
			do("bloghash_after_container")
		}
		w("\n")
		do("bloghash_after_singular_container")
		footer()
	})

	template("singular.php", func() {
		w("\n")
		header()
		noMedia := ""
		if !is("has_post_thumbnail") {
			noMedia = "no-entry-media"
		}
		do("bloghash_before_singular_container")
		w("\n")
		do("bloghash_before_container")
		w("\n<div class=\"bloghash-container\">\n\n\t")
		do("bloghash_before_content_area", S("before_post_archive"))
		w("\n\t<div id=\"primary\" class=\"content-area\">\n\n\t\t")
		do("bloghash_before_content")
		w("\n\t\t<main id=\"content\" class=\"site-content ", escAttr(noMedia), "\" role=\"main\"")
		schemaMarkup("main")
		w(">\n\n\t\t\t")
		do("bloghash_before_singular")
		do("bloghash_content_singular")
		do("bloghash_after_singular")
		w("\n\t\t</main><!-- #content .site-content -->\n\n\t\t")
		do("bloghash_after_content")
		w("\n\t</div><!-- #primary .content-area -->\n\n\t")
		do("bloghash_sidebar")
		w("\n\t")
		do("bloghash_after_content_area")
		w("\n</div><!-- END .bloghash-container -->\n\n")
		do("bloghash_after_container")
		w("\n")
		do("bloghash_after_singular_container")
		footer()
	})

	template("header.php", func() {
		w("<!DOCTYPE html>\n<html ")
		echo("language_attributes")
		schemaMarkup("html")
		w(" ")
		if optB("dark_mode") {
			w(`data-darkmode="dark"`)
		}
		w(">\n<head>\n\t<meta charset=\"")
		echo("bloginfo", S("charset"))
		w("\">\n\t<link rel=\"profile\" href=\"http://gmpg.org/xfn/11\">\n\t")
		echo("wp_head")
		w("</head>\n\n<body ")
		echo("body_class")
		w(">\n\n")
		echo("wp_body_open")
		w("\n")
		do("bloghash_before_page_wrapper")
		w("<div id=\"page\" class=\"hfeed site\">\n\t<a class=\"skip-link screen-reader-text\" href=\"#main\">", EscHTML(__("Skip to content")), "</a>\n\n\t")
		if Truthy(get("get_header_image")) {
			echo("the_custom_header_markup")
		}
		w("\n\t")
		do("bloghash_before_masthead", S("before_header"))
		w("\n\t<header id=\"masthead\" class=\"site-header\" role=\"banner\"")
		mastheadAtts()
		schemaMarkup("header")
		w(">\n\t\t")
		do("bloghash_header")
		w("\t\t")
		do("bloghash_page_header")
		w("\t</header><!-- #masthead .site-header -->\n\n\t")
		do("bloghash_after_masthead", S("after_header"))
		w("\n\t")
		do("bloghash_before_main")
		w("\t\t<div id=\"main\" class=\"site-main\">\n\n\t\t\t")
		do("bloghash_main_start")
	})

	template("footer.php", func() {
		w("\t\t")
		do("bloghash_main_end")
		w("\t\t\n\t</div><!-- #main .site-main -->\n\t")
		do("bloghash_after_main")
		w("\n\t")
		do("bloghash_before_colophon", S("before_footer"))
		w("\n\t")
		if isColophonDisplayed() {
			w("\t\t<footer id=\"colophon\" class=\"site-footer\" role=\"contentinfo\"")
			schemaMarkup("footer")
			w(">\n\n\t\t\t")
			do("bloghash_footer")
			w("\n\t\t</footer><!-- #colophon .site-footer -->\n\t")
		}
		w("\n\t")
		do("bloghash_after_colophon", S("after_footer"))
		w("\n</div><!-- END #page -->\n")
		do("bloghash_after_page_wrapper")
		w("\n")
		echo("wp_footer")
		w("\n</body>\n</html>\n")
	})

	template("sidebar.php", func() {
		if !isSidebarDisplayed() {
			return
		}
		sb := getSidebar()
		w("\n<aside id=\"secondary\" class=\"widget-area bloghash-sidebar-container\"")
		schemaMarkup("sidebar")
		w(" role=\"complementary\">\n\n\t<div class=\"bloghash-sidebar-inner\">\n\t\t")
		do("bloghash_before_sidebar")
		w("\n\t\t")
		if is("is_active_sidebar", S(sb)) {
			echo("dynamic_sidebar", S(sb))
		} else if site.h.Can("edit_theme_options") {
			w("\t\t\t<div class=\"bloghash-sidebar-widget bloghash-widget bloghash-no-widget\">\n\n\t\t\t\t<div class='h4 widget-title'>", EscHTML(getSidebarNameByID(sb)), "</div> \n\n\t\t\t\t<p class='no-widget-text'>\n\t\t\t\t\t")
			if is("is_customize_preview") {
				w("\t\t\t\t\t\t<a href='#' class=\"bloghash-set-widget\" data-sidebar-id=\"", escAttr(sb), "\">\n\t\t\t\t\t")
			} else {
				w("\t\t\t\t\t\t<a href='", escURLValue(get("admin_url", S("widgets.php")).String()), "'>\n\t\t\t\t\t")
			}
			w("\t\t\t\t\t\t", EscHTML(__("Click here to assign a widget.")), "\t\t\t\t\t</a>\n\t\t\t\t</p>\n\t\t\t</div>\n\t\t\t")
		}
		w("\n\t\t")
		do("bloghash_after_sidebar")
		w("\t</div>\n\n</aside><!--#secondary .widget-area -->\n\n")
	})

	template("comments.php", commentsFile)

	template("searchform.php", func() {
		args := site.args
		label := `aria-label="` + escAttr(__("Search for:")) + `"`
		if Truthy(args.Get("aria_label")) {
			label = `aria-label="` + escAttr(args.Get("aria_label").String()) + `"`
		}
		postType := applyFilters("bloghash_search_post_type", S("all"))
		hidden := ""
		if !postType.Is("all") {
			hidden = `<input type="hidden" name="post_type" value="` + escAttr(postType.String()) + `" />`
		}
		w("\n<form role=\"search\" ", label, " method=\"get\" class=\"bloghash-search-form search-form\" action=\"", escURLValue(get("home_url", S("/")).String()),
			"\">\n\t<div>\n\t\t<input type=\"search\" class=\"bloghash-input-search search-field\" aria-label=\"", escAttr(__("Enter search keywords")),
			"\" placeholder=\"", escAttr(__("Search")), "\" value=\"", get("get_search_query").String(), "\" name=\"s\" required/>\n\t\t", hidden, "\t\t\n\t\t")
		if args.Get("icon").K == Null {
			w("\t\t<button role=\"button\" type=\"submit\" class=\"search-submit\" aria-label=\"", escAttr(__("Search")), "\">\n\t\t\t",
				svg("search", "aria-hidden", "true"), "\t\t</button>\n\t\t")
		} else {
			animatedArrow("right", "submit", true)
			w("\t\t<button type=\"button\" class=\"bloghash-search-close\" aria-hidden=\"true\" role=\"button\">\n\t\t\t<svg aria-hidden=\"true\" xmlns=\"http://www.w3.org/2000/svg\" width=\"16\" height=\"16\" viewBox=\"0 0 16 16\"><path d=\"M6.852 7.649L.399 1.195 1.445.149l6.454 6.453L14.352.149l1.047 1.046-6.454 6.454 6.454 6.453-1.047 1.047-6.453-6.454-6.454 6.454-1.046-1.047z\" fill=\"currentColor\" fill-rule=\"evenodd\"></path></svg>\n\t\t</button>\n\t\t")
		}
		w("\t</div>\n</form>")
	})

	template("page-templates/template-bloghash-fullwidth.php", func() {
		header()
		do("bloghash_before_singular_container")
		for site.h.HavePosts() {
			site.h.ThePost()
			templatePart("template-parts/content/content", "bloghash-fullwidth")
		}
		do("bloghash_after_singular_container")
		footer()
	})
}

// singularBody is the content area of page.php inside its container.
func singularBody() {
	do("bloghash_before_content_area", S("before_post_archive"))
	w("\n\t<div id=\"primary\" class=\"content-area\">\n\n\t\t")
	do("bloghash_before_content")
	w("\n\t\t<main id=\"content\" class=\"site-content\" role=\"main\"")
	schemaMarkup("main")
	w(">\n\n\t\t\t")
	do("bloghash_before_singular")
	do("bloghash_content_singular")
	do("bloghash_after_singular")
	w("\n\t\t</main><!-- #content .site-content -->\n\n\t\t")
	do("bloghash_after_content")
	w("\n\t</div><!-- #primary .content-area -->\n\n\t")
	do("bloghash_sidebar")
	w("\n\t")
	do("bloghash_after_content_area")
}

// searchForm is get_search_form( $args ) over the theme's searchform.php:
// what it prints, through the get_search_form filter.
func searchForm(args V) string {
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

// commentsFile is comments.php. The host prints wp_list_comments() in
// core's markup: it cannot call bloghash_comment, the callback named here.
func commentsFile() {
	if !commentsDisplayed() {
		return
	}
	do("bloghash_before_comments")
	w("<section id=\"comments\" class=\"comments-area\">\n\n\t<div class=\"comments-title-wrapper center-text\">\n\t\t<h3 class=\"comments-title\">\n\t\t\t")
	count := get("get_comments_number")
	title := EscHTML(__("Comments"))
	if count.Int() != 0 {
		title = sprintf(site.h.Plural("%s Comment", "%s Comments", count.Int(), ""), get("number_format_i18n", count).String())
	}
	title = applyFilters("bloghash_comments_count", S(title)).String()
	w(kses(title, getAllowedHTMLTags("post")))
	w("\t\t</h3><!-- END .comments-title -->\n\n\t\t")
	if !is("have_comments") {
		text := applyFilters("bloghash_no_comments_text", S(EscHTML(__("No comments yet. Why don&rsquo;t you start the discussion?")))).String()
		w("\t\t\t<p class=\"no-comments\">", EscHTML(text), "</p>\n\t\t")
	}
	w("\t</div>\n\n\t<ol class=\"comment-list\">\n\t\t")
	echo("wp_list_comments", Map(
		"callback", "bloghash_comment",
		"avatar_size", applyFilters("bloghash_comment_avatar_size", I(50)),
		"reply_text", __("Reply"),
	))
	w("\t</ol>\n\n\t")
	if !is("comments_open") && Truthy(get("get_comments_number")) && is("post_type_supports", get("get_post_type"), S("comments")) {
		w("\t\t<p class=\"comments-closed center-text\">", EscHTML(__("Comments are closed")), "</p>\n\t")
	}
	w("\n\t")
	echo("the_comments_pagination", Map(
		"prev_text", `<span class="screen-reader-text">`+__("Previous")+`</span>`,
		"next_text", `<span class="screen-reader-text">`+__("Next")+`</span>`,
	))
	w("\n\t")
	permalink := get("get_permalink")
	identity := ""
	if is("is_user_logged_in") {
		identity = get("wp_get_current_user").Get("display_name").String()
	}
	echo("comment_form", Map(
		"must_log_in", `<p class="must-log-in">`+sprintf(EscHTML(__("You must be %1$slogged in%2$s to post a comment.")), `<a href="`+get("wp_login_url", applyFilters("the_permalink", permalink)).String()+`">`, "</a>")+"</p>",
		"logged_in_as", `<p class="logged-in-as">`+EscHTML(__("Logged in as"))+` <a href="`+escURLValue(get("admin_url", S("profile.php")).String())+`">`+identity+`</a> <a href="`+get("wp_logout_url", permalink).String()+`" title="`+EscHTML(__("Log out of this account"))+`">`+EscHTML(__("Log out?"))+"</a></p>",
		"class_submit", "bloghash-btn primary-button",
		"comment_field", `<p class="comment-textarea"><textarea name="comment" id="comment" cols="44" rows="8" class="textarea-comment" placeholder="`+EscHTML(__("Write a comment&hellip;"))+`" required="required"></textarea></p>`,
		"id_submit", "comment-submit",
	))
	w("\n</section><!-- #comments -->\n")
	do("bloghash_after_comments")
}

// tagEscape is tag_escape().
func tagEscape(tag string) string {
	var b strings.Builder
	for i := 0; i < len(tag); i++ {
		c := tag[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == ':' {
			b.WriteByte(c)
		}
	}
	return applyFilters("tag_escape", S(strings.ToLower(b.String())), S(tag)).String()
}
