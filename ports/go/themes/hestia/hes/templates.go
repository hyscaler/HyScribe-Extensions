// SPDX-License-Identifier: AGPL-3.0-or-later

package hes

import "strings"

// commentsTemplate is comments_template(): the host names the theme's file.
func commentsTemplate() {
	if file := get("comments_template"); file.K == Str {
		include(file.S)
	}
}

func maybeComments() {
	if is("comments_open") || Truthy(get("get_comments_number")) {
		commentsTemplate()
	}
}

// joined is join( ' ', $classes ) of a list the host answered.
func joined(v V) string {
	parts := make([]string, 0, v.Len())
	for _, c := range v.Values() {
		parts = append(parts, c.String())
	}
	return strings.Join(parts, " ")
}

func init() {
	template("header.php", func() {
		wrapper := "wrapper "
		if is("is_single") {
			wrapper += joined(get("get_post_class"))
		}
		layout := applyFilters("hestia_header_layout", mod("hestia_header_layout", "default")).String()
		disabled := themeMod("disable_frontpage_sections", B(false))
		if !(is("is_front_page") && !is("is_page_template") && !is("is_home") && !Truthy(disabled)) {
			wrapper += " " + layout + " "
		}
		headerClass := ""
		if !Truthy(themeMod("hestia_top_bar_hide", B(true))) {
			headerClass += "header-with-topbar"
		}
		w("<!DOCTYPE html>\n<html ")
		echo("language_attributes")
		w(">\n\n<head>\n\t<meta charset='")
		echo("bloginfo", S("charset"))
		w("'>\n\t<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n\t<link rel=\"profile\" href=\"http://gmpg.org/xfn/11\">\n\t")
		if is("is_singular") && is("pings_open", get("get_queried_object_id")) {
			w("\t\t<link rel=\"pingback\" href=\"")
			echo("bloginfo", S("pingback_url"))
			w("\">\n\t")
		}
		w("\t")
		echo("wp_head")
		w("</head>\n\n<body ")
		echo("body_class")
		w(">\n\t")
		echo("wp_body_open")
		w("\t<div class=\"", escAttr(wrapper), "\">\n\t\t<header class=\"header ", escAttr(headerClass), "\">\n\t\t\t")
		do("hestia_before_header_hook")
		do("hestia_do_top_bar")
		do("hestia_do_header")
		do("hestia_after_header_hook")
		w("\t\t</header>\n")
	})

	template("footer.php", func() {
		w("\t\t")
		do("hestia_do_footer")
		w("\t</div>\n")
		echo("wp_footer")
		w("</body>\n</html>\n")
	})

	template("index.php", func() {
		header()
		layout := blogSidebarLayout()
		wrapClass := applyFilters("hestia_filter_index_search_content_classes", S("col-md-8 blog-posts-wrap")).String()
		alternative := mod("hestia_alternative_blog_layout", "blog_normal_layout")
		wrapPosts := "flex-row"
		if shouldEnqueueMasonry() {
			wrapPosts += " post-grid-display"
		}
		do("hestia_before_index_wrapper")
		w("\n<div class=\"", hestiaLayout(), "\">\n\t<div class=\"hestia-blogs\" data-layout=\"", escAttr(layout), "\">\n\t\t<div class=\"container\">\n\t\t\t")
		do("hestia_before_index_posts_loop")
		skip := NewArray()
		if paged := get("get_query_var", S("paged")); !Truthy(paged) || Same(paged, I(1)) {
			skip = applyFilters("hestia_filter_skipped_posts_in_main_loop", NewArray())
		}
		w("\t\t\t<div class=\"row\">\n\t\t\t\t")
		if layout == "sidebar-left" {
			sidebar()
		}
		w("\t\t\t\t<div class=\"", escAttr(wrapClass), "\">\n\t\t\t\t\t")
		do("hestia_before_index_content")
		counter := 0
		if site.h.HavePosts() {
			w(`<div class="`, escAttr(wrapPosts), `">`)
			for site.h.HavePosts() {
				site.h.ThePost()
				pid := get("get_the_ID")
				counter++
				if skipped(skip, pid) {
					counter++
					continue
				}
				switch {
				case alternative.Is("blog_alternative_layout2"):
					templatePart("template-parts/content", "alternative-2")
				case alternative.Is("blog_alternative_layout") && counter%2 == 0:
					templatePart("template-parts/content", "alternative")
				default:
					templatePart("template-parts/content", "")
				}
			}
			w("</div>")
			if mod("hestia_pagination_type", "number").Is("number") {
				do("hestia_before_pagination")
				echo("the_posts_pagination")
				do("hestia_after_pagination")
			}
		} else {
			templatePart("template-parts/content", "none")
		}
		w("\t\t\t\t</div>\n\t\t\t\t")
		if layout == "sidebar-right" {
			sidebar()
		}
		w("\t\t\t</div>\n\t\t</div>\n\t</div>\n</div>\n\t")
		do("hestia_after_archive_content")
		w("\n\t")
		footer()
	})

	template("front-page.php", func() {
		if (!is("is_page_template") || Truthy(optionValue("fresh_site"))) && !Truthy(themeMod("disable_frontpage_sections", B(false))) {
			header()
			do("hestia_header")
			w("\t<div class=\"", escAttr(hestiaLayout()), "\">\n\t\t")
			do("hestia_sections", B(false))
			w("\t</div>\n\t")
			footer()
			return
		}
		include(get("get_page_template").String())
	})

	template("single.php", func() {
		header()
		do("hestia_before_single_post_wrapper")
		w("\n<div class=\"", hestiaLayout(), "\">\n\t<div class=\"blog-post blog-post-wrapper\">\n\t\t<div class=\"container\">\n\t\t\t")
		loopOr("template-parts/content", "single")
		w("\t\t</div>\n\t</div>\n</div>\n\n")
		if !is("is_singular", S("elementor_library")) {
			do("hestia_blog_related_posts")
		}
		footer()
	})

	page := func(open string, part string, tail string, echoClass bool) func() {
		return func() {
			header()
			do("hestia_before_single_page_wrapper")
			w(open, hestiaLayout(), "\">\n\t")
			w("\t<div class=\"blog-post ")
			if echoClass {
				// The class is only added with WooCommerce, which the port leaves out.
				w(escAttr(""))
			}
			w("\">\n\t\t<div class=\"container\">\n\t\t\t")
			loopOr(part, "page")
			w(tail)
			footer()
		}
	}
	template("page.php", page("<div class=\"", "template-parts/content", "\t\t</div>\n\t</div>\n</div>\n\t", false))
	template("page-templates/template-page-sidebar.php", page("\n<div class=\"", "template-parts/content", "\t\t</div>\n\t</div>\n</div>\n\t", false))
	template("page-templates/template-fullwidth.php", page("\n<div class=\"", "template-parts/content-fullwidth", "\t\t</div>\n\t</div>\n</div>\n\n\t", true))

	template("page-templates/template-pagebuilder-blank.php", func() {
		w("\n")
		noContentHeader()
		do("hestia_page_builder_blank_before_content")
		loop("template-parts/content", "pagebuilder")
		do("hestia_page_builder_blank_after_content")
		noContentFooter()
	})

	template("page-templates/template-pagebuilder-full-width.php", func() {
		header()
		w("\n")
		do("hestia_page_builder_full_before_content")
		w("\n<div class=\"", hestiaLayout(), "\">\n\t")
		loop("template-parts/content", "pagebuilder")
		w("</div>\n\n")
		do("hestia_page_builder_full_after_content")
		w("\n")
		footer()
	})

	template("archive.php", func() {
		header()
		layout := blogSidebarLayout()
		classes := applyFilters("hestia_filter_archive_content_classes", S("col-md-8 archive-post-wrap")).String()
		do("hestia_before_archive_content")
		w("\n<div class=\"", hestiaLayout(), "\">\n\t<div class=\"hestia-blogs\" data-layout=\"", escAttr(layout), "\">\n\t\t<div class=\"container\">\n\t\t\t<div class=\"row\">\n\t\t\t\t")
		if layout == "sidebar-left" {
			sidebar()
		}
		w("\t\t\t\t<div class=\"", escAttr(classes), "\">\n\t\t\t\t\t")
		if site.h.HavePosts() {
			loop("template-parts/content", "")
			do("hestia_before_pagination")
			echo("the_posts_pagination")
			do("hestia_after_pagination")
		} else {
			templatePart("template-parts/content", "none")
		}
		w("\t\t\t\t</div>\n\t\t\t\t")
		if layout == "sidebar-right" {
			sidebar()
		}
		w("\t\t\t</div>\n\t\t</div>\n\t</div>\n</div>\n\t")
		footer()
	})

	template("search.php", func() {
		layout := blogSidebarLayout()
		wrapClass := applyFilters("hestia_filter_index_search_content_classes", S("col-md-8 blog-posts-wrap")).String()
		header()
		do("hestia_before_search_wrapper")
		w("\n<div class=\"", hestiaLayout(), "\">\n\t<div class=\"hestia-blogs\" data-layout=\"", escAttr(layout), "\">\n\t\t<div class=\"container\">\n\t\t\t<div class=\"row\">\n\t\t\t\t")
		do("hestia_before_search_content")
		if layout == "sidebar-left" {
			sidebar()
		}
		w("\t\t\t\t<div class=\"", escAttr(wrapClass), "\">\n\t\t\t\t\t")
		if site.h.HavePosts() {
			loop("template-parts/content", "")
			echo("the_posts_pagination")
		} else {
			templatePart("template-parts/content", "none")
		}
		w("\t\t\t\t</div>\n\t\t\t\t")
		if layout == "sidebar-right" {
			sidebar()
		}
		w("\t\t\t</div>\n\t\t</div>\n\t</div>\n</div>\n\t")
		footer()
	})

	template("attachment.php", func() {
		header()
		do("hestia_before_attachment_wrapper")
		w("<div class=\"", hestiaLayout(), "\">\n\t<div class=\"blog-post blog-post-wrapper\">\n\t\t<div class=\"container\">\n\n\t\t\t")
		if site.h.HavePosts() {
			for site.h.HavePosts() {
				site.h.ThePost()
				attachment()
			}
			w("\n\t\t\t")
		}
		w("\n\t\t</div>\n\t</div>\n</div>\n")
		footer()
	})

	template("sidebar.php", func() {
		class := applyFilters("hestia_filter_blog_sidebar_classes", S("col-md-3 blog-sidebar-wrapper")).String()
		if is("is_active_sidebar", S("sidebar-1")) {
			w("\t<div class=\"", escAttr(class), "\">\n\t\t<aside id=\"secondary\" class=\"blog-sidebar\" role=\"complementary\">\n\t\t\t")
			do("hestia_before_sidebar_content")
			w("\t\t\t")
			echo("dynamic_sidebar", S("sidebar-1"))
			w("\t\t\t")
			do("hestia_after_sidebar_content")
			w("\t\t</aside><!-- .sidebar .widget-area -->\n\t</div>\n\t")
		}
	})

	template("404.php", func() {
		header()
		do("hestia_do_404")
		footer()
	})

	template("comments.php", comments)

	content := func(layout string) func() {
		return func() {
			do("hestia_index_page_before_content")
			do("hestia_blog_post_template_part", S(layout))
		}
	}
	template("template-parts/content.php", content("default"))
	template("template-parts/content-alternative.php", content("alt-1"))
	template("template-parts/content-alternative-2.php", content("alt-2"))

	template("template-parts/content-frontpage.php", func() {
		maybeTriggerFA(get("get_the_content"))
		echo("the_content")
	})

	template("template-parts/content-fullwidth.php", func() {
		w("\n\t<article id=\"post-", itoa(theID()), "\" class=\"section section-text\">\n\t\t<div class=\"row\">\n\t\t\t<div class=\"col-md-12\">\n\t\t\t\t")
		do("hestia_before_page_content")
		echo("the_content")
		maybeComments()
		w("\t\t\t</div>\n\t\t</div>\n\t</article>\n")
		if is("is_paged") {
			w("\t<div class=\"section section-blog-info\">\n\t\t<div class=\"row\">\n\t\t\t<div class=\"col-md-12\">\n\t\t\t\t<div class=\"row\">\n\t\t\t\t\t<div class=\"col-md-12\">\n\t\t\t\t\t\t")
			linkPages(pagedLinks)
			w("\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t</div>\n\t</div>\n\t")
		}
	})

	template("template-parts/content-none.php", func() {
		w("\n<article id=\"post-0\" class=\"section section-text\">\n\t<div class=\"row\">\n\t\t<div class=\"col-md-8 col-md-offset-2\">\n\t\t\t")
		if is("is_home") && site.h.Can("publish_posts") {
			w("\t\t\t\t<p>\n\t\t\t\t\t")
			w(sprintf(EscHTML(__("Ready to publish your first post? %s.")), sprintf(`<a href="%1$s">%2$s</a>`, escURLValue(ctx("admin_url", S("post-new.php")).String()), EscHTML(__("Get started here")))))
			w("\t\t\t\t</p>\n\t\t\t\t")
		} else if is("is_search") {
			do("hestia_before_search_content")
			w("\t\t\t\t<p>", EscHTML(__("Sorry, but nothing matched your search terms. Please try again with some different keywords.")), "</p>\n\t\t\t\t")
			echo("get_search_form")
			w("\t\t\t")
		}
		w("\t\t</div>\n\t</div>\n</article>\n")
	})

	template("template-parts/content-page.php", func() {
		w("\n")
		layout := pageSidebarLayout()
		wrapClass := applyFilters("hestia_filter_page_content_classes", S("col-md-8 page-content-wrap ")).String()
		w("\n\t<article id=\"post-", itoa(theID()), "\" class=\"section section-text\">\n\t\t<div class=\"row\">\n\t\t\t")
		if layout == "sidebar-left" {
			do("hestia_page_sidebar")
		}
		w("\t\t\t<div class=\"", escAttr(wrapClass), "\">\n\t\t\t\t")
		do("hestia_before_page_content")
		echo("the_content")
		linkPages(pagedLinks)
		w(applyFilters("hestia_filter_blog_social_icons", S("")).String())
		maybeComments()
		w("\t\t\t</div>\n\t\t\t")
		if layout == "sidebar-right" {
			do("hestia_page_sidebar")
		}
		w("\t\t</div>\n\t</article>\n")
		if is("is_paged") {
			singlePagination()
		}
	})

	template("template-parts/content-pagebuilder.php", func() {
		w("<article id=\"post-", itoa(theID()), "\" class=\"section pagebuilder-section\">\n\t")
		echo("the_content")
		w("</article>\n")
	})

	template("template-parts/content-single.php", func() {
		layout := blogSidebarLayout()
		wrapClass := applyFilters("hestia_filter_single_post_content_classes", S("col-md-8 single-post-container")).String()
		w("<article id=\"post-", itoa(theID()), "\" class=\"section section-text\">\n\t<div class=\"row\">\n\t\t")
		library := is("is_singular", S("elementor_library"))
		if layout == "sidebar-left" && !library {
			sidebar()
		}
		w("\t\t<div class=\"", escAttr(wrapClass), "\" data-layout=\"", escAttr(layout), "\">\n\n\t\t\t")
		do("hestia_before_single_post_wrap")
		w(`<div class="single-post-wrap entry-content">`)
		do("hestia_before_single_post_article")
		do("hestia_before_single_post_content")
		echo("the_content")
		linkPages(pagedLinks)
		w("</div>")
		do("hestia_after_single_post_article")
		w("</div>")
		if layout == "sidebar-right" && !library {
			sidebar()
		}
		w("\t\t</div>\n</article>\n\n")
	})
}

// loop is The Loop over a template part.
func loop(slug, name string) {
	for site.h.HavePosts() {
		site.h.ThePost()
		templatePart(slug, name)
	}
}

// loopOr is The Loop over a part, or content-none when there are no posts.
func loopOr(slug, name string) {
	if site.h.HavePosts() {
		loop(slug, name)
		return
	}
	templatePart("template-parts/content", "none")
}

func skipped(skip, pid V) bool {
	for _, id := range skip.Values() {
		if Same(id, pid) {
			return true
		}
	}
	return false
}

// attachment is attachment.php's loop body.
func attachment() {
	id := get("get_the_ID")
	w("\n\t\t\t\t\t<div class=\"entry-attachment section section-text\">\n\t\t\t\t\t\t")
	titleAttr := titleAttribute(get("get_the_ID"))
	if is("wp_attachment_is_image", id) {
		img := get("wp_get_attachment_image_src", id, S("full")).Values()
		for len(img) < 3 {
			img = append(img, S(""))
		}
		srcset := get("wp_get_attachment_image_srcset", id, S("full")).String()
		w("\t\t\t\t\t\t\t<a href=\"", escURLValue(get("wp_get_attachment_url", id).String()), "\"\n\t\t\t\t\t\t\t\t\ttitle=\"", titleAttr,
			"\" rel=\"attachment\">\n\t\t\t\t\t\t\t\t<img src=\"", escURLValue(img[0].String()), "\"\n\t\t\t\t\t\t\t\t\t\twidth=\"", escAttr(img[1].String()),
			"\"\n\t\t\t\t\t\t\t\t\t\theight=\"", escAttr(img[2].String()), "\" class=\"attachment-medium\"\n\t\t\t\t\t\t\t\t\t\talt=\"\"\n\t\t\t\t\t\t\t\t\t")
		if srcset != "" {
			w(`srcset="`, escAttr(srcset), `"`)
		}
		w("\t\t\t\t\t\t\t\t/>\n\t\t\t\t\t\t\t</a>\n\t\t\t\t\t\t")
	} else {
		guid := ctx("get_post_field", S("guid"), id, S("raw")).String()
		w("\t\t\t\t\t\t\t<a href=\"", escURLValue(get("wp_get_attachment_url", id).String()), "\"\n\t\t\t\t\t\t\t\t\ttitle=\"", titleAttr,
			"\" rel=\"attachment\">\n\t\t\t\t\t\t\t\t", basename(guid), "\t\t\t\t\t\t\t</a>\n\t\t\t\t\t\t\t")
	}
	w(`<p class="sizes">`)
	if is("wp_attachment_is_image", id) {
		w(`<div class="image-meta">`, `<i class="fas fa-camera"></i> `, sprintf(EscHTML(__("Size: %s")), imageSizes(id)), `</div>`)
	}
	w(`</p>`)
	maybeComments()
	w("\t\t\t\t\t</div>\n\n\t\t\t\t")
}

// basename is PHP's basename() of a URL.
func basename(s string) string {
	s = strings.TrimRight(s, "/")
	if i := strings.LastIndex(s, "/"); i >= 0 {
		return s[i+1:]
	}
	return s
}

// imageSizes is hestia_get_image_sizes().
func imageSizes(id V) string {
	if !is("wp_attachment_is_image", id) {
		return ""
	}
	sizes := get("get_intermediate_image_sizes").Values()
	sizes = append(sizes, S("full"))
	var links []string
	for _, size := range sizes {
		img := get("wp_get_attachment_image_src", id, size).Values()
		if len(img) < 3 {
			continue
		}
		if (len(img) > 3 && Same(img[3], B(true))) || size.Is("full") {
			links = append(links, `<a target="_blank" class="image-size-link" href="`+escURLValue(img[0].String())+`">`+img[1].String()+` &times; `+img[2].String()+`</a>`)
		}
	}
	return strings.Join(links, ` <span class="sep">|</span> `)
}

// comments is comments.php.
func comments() {
	if is("post_password_required") {
		return
	}
	w("\n<div id=\"comments\" class=\"section section-comments\">\n\t<div class=\"row\">\n\t\t<div class=\"col-md-12\">\n\t\t\t<div class=\"media-area\">\n\t\t\t\t<h3 class=\"hestia-title text-center\">\n\t\t\t\t\t")
	n := get("get_comments_number")
	// get_comments_number() answers a numeric string: PHP's 1 === "1" is false.
	if !Same(n, I(0)) && !Same(n, I(1)) {
		w(sprintf(site.h.Plural("%1$s Comment", "%1$s Comments", n.Int(), "comments title"), get("number_format_i18n", n).String()))
	}
	w("\t\t\t\t</h3>\n\t\t\t\t")
	echo("wp_list_comments", S("type=comment&callback=hestia_comments_list"))
	echo("wp_list_comments", S("type=pings&callback=hestia_comments_list"))
	if pages := get("paginate_comments_links", Map("echo", false, "type", "array")); pages.K == Arr {
		w(`<div class="text-center"><ul class="nav pagination pagination-primary">`)
		for _, p := range pages.Values() {
			w("<li>", p.String(), "</li>")
		}
		w(`</ul></div>`)
	}
	w("\t\t\t</div>\n\t\t\t<div class=\"media-body\">\n\t\t\t\t")
	w(strings.ReplaceAll(tag("comment_form", commentsArgs()), "<form", `<form autocomplete="off" `))
	w("\t\t\t\t")
	if !is("comments_open") && Truthy(n) {
		w("\t\t\t\t\t")
		if is("is_single") {
			w("\t\t\t\t\t\t<h4 class=\"no-comments hestia-title text-center\">", EscHTML(__("Comments are closed.")), "</h4>\n\t\t\t\t\t")
		}
		w("\t\t\t\t")
	}
	w("\t\t\t</div>\n\t\t</div>\n\t</div>\n</div>\n")
}

// commentsArgs is hestia_comments_template().
func commentsArgs() V {
	after := "</h3>"
	if Truthy(optionValue("show_avatars")) {
		image := `<img src="` + templateURI() + `/assets/img/placeholder.jpg" alt="` + EscHTML(__("Avatar placeholder")) + `" height="64" width="64"/>`
		if is("is_user_logged_in") {
			image = get("get_avatar", get("get_current_user_id"), I(64)).String()
		}
		after += `<span class="pull-left author"><div class="avatar">` + image + `</div></span>`
	}
	login := escURLValue(get("wp_login_url", applyFilters("the_permalink", S(escURLValue(get("get_permalink").String())))).String())
	return Map(
		"class_form", "form media-body",
		"class_submit", "btn btn-primary pull-right",
		"title_reply_before", `<h3 class="hestia-title text-center">`,
		"title_reply_after", after,
		"must_log_in", `<p class="must-log-in">`+sprintf(kses(__(`You must be <a href="%s">logged in</a> to post a comment.`), Map("a", Map("href", NewArray()))), login)+`</p>`,
		"comment_field", `<div class="form-group label-floating is-empty"> <label class="control-label">`+EscHTML(__("What's on your mind?"))+`</label><textarea id="comment" name="comment" class="form-control" rows="6" aria-required="true"></textarea><span class="hestia-input"></span> </div>`,
	)
}
