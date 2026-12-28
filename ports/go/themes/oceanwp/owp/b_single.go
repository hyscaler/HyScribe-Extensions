// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// partials/single/, partials/page/ and partials/search/.

// bSameTrue is `true === apply_filters( $hook, true )`.
func bSameTrue(hook string) bool { return Same(applyFilters(hook, B(true)), B(true)) }

// bHeading is a single post header's heading tag through its filter.
func bHeading(hook string) string { return applyFilters(hook, S("h1")).String() }

// bHeaderTitle is the_title() of the single post headers.
func bHeaderTitle(heading string) {
	bTheTitle("<"+escAttr(heading)+" class=\"single-post-title\""+oceanwpGetSchemaMarkup("headline")+">", "</"+escAttr(heading)+">")
}

// bShowModDate is the single meta lists' rule: the modified date shows
// unless the filter asks to hide it when it is the published one.
func bShowModDate(hook string) bool {
	state := applyFilters(hook, B(false))
	return Same(state, B(false)) || (Same(state, B(true)) && !Loose(get("get_the_date"), get("get_the_modified_date")))
}

// bKsesNonEmpty prints wp_kses_post( $html ) when html is not empty.
func bKsesNonEmpty(html string) {
	if html != "" && html != "0" {
		w(bKsesPost(html))
	}
}

func bSingleTemplates() {
	template("partials/single/author-bio.php", func() {
		if !bPostType().Is("post") {
			return
		}
		author := get("get_the_author")
		description := get("get_the_author_meta", S("description"))
		url := escURL(get("get_author_posts_url", get("get_the_author_meta", S("ID"))).String())
		heading := applyFilters("ocean_single_author_bio_title_tag", S("h3")).String()
		if !Truthy(description) {
			return
		}
		w("\n")
		do("ocean_before_single_post_author_bio")
		w("\n<section id=\"author-bio\" class=\"clr\" aria-label=\"")
		w(escAttr(x("Author biography", "Aria label for the post author biography section")))
		w("\">\n\n\t<div id=\"author-bio-inner\">\n\n\t\t<div class=\"author-bio-avatar\">\n\n\t\t\t<a href=\"")
		w(escURL(url))
		w("\" title=\"")
		w(escAttr(oceanwpThemeStrings("owp-string-author-page")))
		w("\" rel=\"author\" >\n\t\t\t\t")
		w(get("get_avatar", get("get_the_author_meta", S("user_email")), applyFilters("ocean_author_bio_avatar_size", I(100)), S(""),
			S(escAttr(oceanwpThemeStrings("owp-string-author-img")))).String())
		w("\t\t\t</a>\n\n\t\t</div><!-- .author-bio-avatar -->\n\n\t\t<div class=\"author-bio-content clr\">\n\n\t\t\t<")
		w(escAttr(heading))
		w(" class=\"author-bio-title\">\n\t\t\t\t<a href=\"")
		w(escURL(url))
		w("\" title=\"")
		w(escAttr(oceanwpThemeStrings("owp-string-author-page")))
		w("\">\n\t\t\t\t\t")
		w(EscHTML(bStripAllTags(author.String())))
		w("\t\t\t\t</a>\n\t\t\t</")
		w(escAttr(heading))
		w("><!-- .author-bio-title -->\n\n\t\t\t")
		w("\n\t\t\t\t<div class=\"author-bio-description clr\">\n\t\t\t\t\t")
		w(bKsesPost(description.String()))
		w("\t\t\t\t</div><!-- author-bio-description -->\n\n\t\t\t")
		w("\n\t\t</div>\n\n\t</div><!-- #author-bio-inner -->\n\n</section><!-- #author-bio -->\n\n")
		do("ocean_after_single_post_author_bio")
	})

	template("partials/single/content.php", func() {
		w("\n")
		do("ocean_before_single_post_content")
		w("\n<div class=\"entry-content clr\"")
		oceanwpSchemaMarkup("entry_content")
		w(">\n\t")
		echo("the_content")
		echo("wp_link_pages", Map(
			"before", "<div class=\"page-links\">"+__("Pages:"),
			"after", "</div>",
			"link_before", "<span class=\"page-number\">",
			"link_after", "</span>",
		))
		w("\n</div><!-- .entry -->\n\n")
		do("ocean_after_single_post_content")
	})

	template("partials/single/header.php", func() {
		if bFormat().Is("quote") {
			return
		}
		heading := applyFilters("ocean_single_post_heading", bOr(mod("ocean_single_post_heading_tag", "h2"), "h2")).String()
		w("\n")
		do("ocean_before_single_post_title")
		w("\n<header class=\"entry-header clr\">\n\t<")
		w(escAttr(heading))
		w(" class=\"single-post-title entry-title\"")
		if oceanSinglePostHeaderStyle().Is("default") {
			oceanwpSchemaMarkup("headline")
		}
		w(">")
		bTheTitle("", "")
		w("</")
		w(escAttr(heading))
		w("><!-- .single-post-title -->\n</header><!-- .entry-header -->\n\n")
		do("ocean_after_single_post_title")
	})

	template("partials/single/headers/header-2.php", func() {
		if !bAllowedPostType() {
			return
		}
		meta := bSameTrue("display_single_ocean_header_2_meta")
		crumbs := bSameTrue("display_single_ocean_header_2_breadcrumbs")
		heading := bHeading("single_ocean_header_2_h_tag")
		w("\n<div class=\"ocean-single-post-header single-post-header-wrap single-header-ocean-2 sh-container\">\n\t<div class=\"head-row row-center\">\n\t\t<div class=\"col-xs-12 col-l-8 col-ml-9\">\n\n\t\t\t")
		do("ocean_before_page_header")
		w("\n\t\t\t<header class=\"blog-post-title\">\n\n\t\t\t\t")
		bHeaderTitle(heading)
		w("\n\t\t\t\t")
		if meta {
			w("\n\t\t\t\t\t<div class=\"blog-post-meta\">\n\t\t\t\t\t\t")
			do("ocean_single_post_header_meta")
			w("\t\t\t\t\t</div><!-- .blog-post-meta -->\n\n\t\t\t\t")
		}
		w("\n\t\t\t\t")
		if crumbs {
			// oceanwp_breadcrumb_trail() is always defined.
			w("\t\t\t\t\t")
			w("\t\t\t\t\t\t<div class=\"blog-post-breadcrumbs\">\n\t\t\t\t\t\t\t")
			do("ocean_breadcrumbs_main")
			w("\t\t\t\t\t\t</div>\n\t\t\t\t\t")
			w("\t\t\t\t")
		}
		w("\n\t\t\t</header><!-- .blog-post-title -->\n\n\t\t\t")
		do("ocean_after_page_header")
		w("\n\t\t</div>\n\t</div>\n</div>\n\n")
		w(oceanwpPaintPostThumbnail("full", Map("name", "ocean-sh-2")))
	})

	template("partials/single/headers/header-3.php", func() {
		if !bAllowedPostType() {
			return
		}
		heading := bHeading("single_ocean_header_3_h_tag")
		meta := bSameTrue("display_single_ocean_header_3_meta")
		bio := bSameTrue("display_single_ocean_header_3_author_bio")
		avatar := oceanGetPostAuthorAvatar(Map("prefix", "", "before", "<span class=\"post-author-avatar\">", "after", "</span>"))
		name := oceanGetPostAuthor(Map("prefix", "", "before", "<span class=\"post-author-name\">", "after", "</span>"))
		bioText := oceanGetPostAuthorBio(Map("before", "<div class=\"post-author-description\">", "after", "</div>"))
		w("\n<div class=\"ocean-single-post-header single-post-header-wrap single-header-ocean-3\">\n\t<div class=\"header-overlay-thumbnail\" ")
		oceanPaintPostBackground("full", none)
		w("></div>\n\n\t")
		if is("has_post_thumbnail") {
			w("\t\t<span class=\"header-color-overlay\"></span>\n\t")
		}
		w("\n\t<div class=\"sh-container head-row row-center\">\n\t\t<div class=\"col-xs-12 col-l-8 col-ml-9\">\n\n\t\t\t")
		do("ocean_before_page_header")
		w("\n\t\t\t<header class=\"blog-post-title\">\n\n\t\t\t\t<div class=\"blog-post-author\">\n\n\t\t\t\t\t")
		bKsesNonEmpty(avatar)
		w("\n\t\t\t\t\t<div class=\"blog-post-author-content\">\n\n\t\t\t\t\t\t")
		bKsesNonEmpty(name)
		if bio {
			bKsesNonEmpty(bioText)
		}
		w("\n\t\t\t\t\t</div>\n\n\t\t\t\t</div><!-- .blog-post-author -->\n\n\t\t\t\t")
		bHeaderTitle(heading)
		w("\n\t\t\t</header><!-- .blog-post-title -->\n\n\t\t\t")
		do("ocean_after_page_header")
		w("\n\t\t\t")
		if meta {
			w("\n\t\t\t\t<div class=\"single-post-header-bottom\">\n\t\t\t\t\t")
			do("ocean_single_post_header_meta")
			w("\t\t\t\t</div>\n\n\t\t\t")
		}
		w("\n\t\t</div>\n\t</div>\n</div>\n")
	})

	template("partials/single/headers/header-4.php", func() {
		if !bAllowedPostType() {
			return
		}
		heading := bHeading("single_ocean_header_4_h_tag")
		meta := bSameTrue("display_single_ocean_header_4_meta")
		avatar := oceanGetPostAuthorAvatar(Map("before", "<div class=\"post-author-avatar\">", "after", "</div>"))
		name := oceanGetPostAuthor(Map("prefix", "", "before", "<span class=\"post-author-name\">", "after", "</span>"))
		w("\n<div class=\"ocean-single-post-header single-post-header-wrap single-header-ocean-4\">\n\t<div class=\"sh-container head-row row-center\">\n\t\t<div class=\"col-xs-12 col-l-8\">\n\n\t\t\t")
		do("ocean_before_page_header")
		w("\n\t\t\t<header class=\"blog-post-title\">\n\n\t\t\t\t<div class=\"blog-post-author\">\n\n\t\t\t\t\t")
		bKsesNonEmpty(avatar)
		w("\n\t\t\t\t\t<div class=\"blog-post-author-content\">\n\t\t\t\t\t\t")
		bKsesNonEmpty(name)
		w("\t\t\t\t\t</div>\n\n\t\t\t\t</div><!-- .blog-post-author -->\n\n\t\t\t\t")
		bHeaderTitle(heading)
		w("\n\t\t\t\t")
		if meta {
			w("\n\t\t\t\t\t")
			do("ocean_single_post_header_meta")
			w("\n\t\t\t\t")
		}
		w("\n\t\t\t</header><!-- .blog-post-title -->\n\n\t\t\t")
		do("ocean_after_page_header")
		w("\n\t\t</div>\n\t</div>\n</div>\n")
	})

	template("partials/single/headers/header-5.php", func() {
		if !bAllowedPostType() {
			return
		}
		heading := bHeading("single_ocean_header_5_h_tag")
		meta := bSameTrue("display_single_ocean_header_5_meta")
		avatar := oceanGetPostAuthorAvatar(Map("prefix", "", "before", "<span class=\"post-author-name\">", "after", "</span>"))
		name := oceanGetPostAuthor(Map("before", "<div class=\"post-author-avatar\">", "after", "</div>"))
		w("\n<div class=\"ocean-single-post-header single-post-header-wrap single-header-ocean-5\">\n\t<div class=\"sh-container head-row row-center\">\n\t\t<div class=\"col-xs-12 col-l-8\">\n\n\t\t\t")
		do("ocean_before_page_header")
		w("\n\t\t\t<header class=\"blog-post-title\">\n\n\t\t\t\t")
		bHeaderTitle(heading)
		w("\n\t\t\t\t")
		if meta {
			w("\n\t\t\t\t\t")
			do("ocean_single_post_header_meta")
			w("\n\t\t\t\t")
		}
		w("\n\t\t\t\t<div class=\"blog-post-author\">\n\n\t\t\t\t\t<div class=\"blog-post-author-content\">\n\t\t\t\t\t\t")
		bKsesNonEmpty(avatar)
		w("\t\t\t\t\t</div>\n\n\t\t\t\t\t")
		bKsesNonEmpty(name)
		w("\n\t\t\t\t</div><!-- .blog-post-author -->\n\n\t\t\t</header><!-- .blog-post-title -->\n\n\t\t\t")
		do("ocean_after_page_header")
		w("\n\t\t</div>\n\t</div>\n</div>\n")
	})

	// bHeader67 is header-6.php and header-7.php: n names the style, the
	// thumbnail goes on top for 6 and at the bottom for 7.
	bHeader67 := func(n string) func() {
		return func() {
			if !bAllowedPostType() {
				return
			}
			heading := bHeading("single_ocean_header_" + n + "_h_tag")
			meta := bSameTrue("display_single_ocean_header_" + n + "_meta")
			class := ""
			if is("has_post_thumbnail") {
				class = "header-has-post-thumbnail"
			}
			avatar := oceanGetPostAuthorAvatar(Map("before", "<div class=\"post-author-avatar\">", "after", "</div>", "size", 80))
			name := oceanGetPostAuthor(Map("prefix", EscHTML(oceanwpThemeStrings("owp-string-written-by")), "before", "<div class=\"post-author-name\">", "after", "</div>"))
			bio := oceanGetPostAuthorBio(Map("before", "<div class=\"post-author-description\">", "after", "</div>"))
			w("\n<div class=\"ocean-single-post-header single-header-ocean-" + n + " ")
			w(escAttr(class))
			w("\">\n\t")
			if n == "6" {
				w(oceanwpPaintPostThumbnail("full", Map("name", "ocean-sh-6")))
				w("\t")
			}
			w("<div class=\"sh-container head-row\">\n\t\t<div class=\"col-xs-12\">\n\n\t\t\t")
			do("ocean_before_page_header")
			w("\n\t\t\t<header class=\"blog-post-title\">\n\n\t\t\t\t")
			bHeaderTitle(heading)
			w("\n\t\t\t\t<div class=\"blog-post-author\">\n\n\t\t\t\t\t")
			bKsesNonEmpty(avatar)
			w("\n\t\t\t\t\t<div class=\"blog-post-author-content\">\n\t\t\t\t\t\t")
			bKsesNonEmpty(name)
			bKsesNonEmpty(bio)
			w("\t\t\t\t\t</div>\n\n\t\t\t\t</div><!-- .blog-post-author -->\n\n\t\t\t\t")
			if meta {
				w("\n\t\t\t\t\t")
				do("ocean_single_post_header_meta")
				w("\n\t\t\t\t")
			}
			w("\n\t\t\t</header><!-- .blog-post-title -->\n\n\t\t\t")
			do("ocean_after_page_header")
			if n == "6" {
				w("\n\t\t</div>\n\t</div>\n</div>\n")
				return
			}
			w("\n\t\t</div>\n\t</div>\n\n\t")
			w(oceanwpPaintPostThumbnail("full", Map("name", "ocean-sh-7")))
			w("\n</div>\n")
		}
	}
	template("partials/single/headers/header-6.php", bHeader67("6"))
	template("partials/single/headers/header-7.php", bHeader67("7"))

	template("partials/single/layout.php", func() {
		w("\n<article id=\"post-")
		w(get("get_the_ID").String())
		w("\">\n\n\t")
		format := bFormat()
		for _, element := range oceanwpBlogSingleElementsPositioning().Values() {
			switch {
			case element.Is("featured_image"):
				if !is("post_password_required") {
					templatePart("partials/single/media/blog-single", bOr(format, "thumbnail").String())
				}
			case element.Is("title"):
				templatePart("partials/single/header", "")
			case element.Is("meta"):
				templatePart("partials/single/meta", "")
			case element.Is("content"):
				templatePart("partials/single/content", "")
			case element.Is("tags"):
				templatePart("partials/single/tags", "")
			case element.Is("next_prev"):
				templatePart("partials/single/next-prev", "")
			case element.Is("author_box"):
				templatePart("partials/single/author-bio", "")
			case element.Is("related_posts"):
				templatePart("partials/single/related-posts", "")
			case element.Is("single_comments"):
				bCommentsTemplate()
			}
			// The social share needs Ocean Extra.
		}
		w("\n</article>\n")
	})

	// The audio, gallery, quote and video formats need Ocean Extra.
	for _, f := range []string{"partials/single/media/blog-single-audio.php", "partials/single/media/blog-single-gallery.php",
		"partials/single/media/blog-single-quote.php", "partials/single/media/blog-single-video.php"} {
		template(f, func() {})
	}

	template("partials/single/media/blog-single-link.php", func() {
		if !is("has_post_thumbnail") {
			return
		}
		iconClass := ""
		if oceanwpThemeIconClass() == "svg" {
			iconClass = "link-post-svg-icon"
		}
		args := bImgArgs(get("get_the_title").String())
		caption := get("get_the_post_thumbnail_caption")
		w("\n<div class=\"thumbnail\">\n\n\t")
		bThePostThumbnail("full", args)
		bCaption(caption)
		id := bID()
		w("\n\t<div class=\"link-entry ")
		w(escAttr(iconClass))
		w(" clr\">\n\n\t\t<a aria-label=\"")
		w(escAttr(oceanwpThemeStrings("owp-string-link-post-format")))
		w("\" href=\"")
		w(escURL(bMeta(id, "ocean_link_format").String()))
		w("\" target=\"_")
		w(escAttr(bMeta(id, "ocean_link_format_target").String()))
		w("\">")
		w(bIcon("link"))
		w("\n\t\t\t")
		if bMeta(id, "ocean_link_format_target").Is("blank") {
			w("\t\t\t\t<span class=\"screen-reader-text\">")
			w(EscHTML(oceanwpThemeStrings("owp-string-new-tab-alert")))
			w("</span>\n\t\t\t")
		}
		w("\n\t\t</a>\n\n\t</div>\n\n</div>\n")
	})

	template("partials/single/media/blog-single.php", func() {
		if !is("has_post_thumbnail") {
			return
		}
		// LifterLMS is left out.
		alt := bAltText("ocean_enable_sp_fimage_alt", "owp-string-current-read", get("get_the_title").String())
		args := bImgArgs(escAttr(alt))
		caption := get("get_the_post_thumbnail_caption")
		w("\n<div class=\"thumbnail\">\n\n\t")
		bThePostThumbnail("full", args)
		bCaption(caption)
		w("\n</div><!-- .thumbnail -->\n")
	})

	template("partials/single/meta.php", func() {
		sections := oceanwpBlogSingleMeta()
		if Empty(sections) || !bAllowedPostType() {
			return
		}
		if bFormat().Is("quote") {
			return
		}
		sep := oceanwpThemeSinglePostSeparator()
		modDate := bShowModDate("ocean_single_modified_date_state")
		do("ocean_before_single_post_meta")
		w("\n<ul class=\"meta ospm-")
		w(sep)
		w(" clr\">\n\n\t")
		for _, s := range sections.Values() {
			w("\n\t\t")
			bMetaItem(s.Is("author"), "meta-author", "Post author:", "user", func() { echo("the_author_posts_link") })
			bMetaItem(s.Is("date"), "meta-date", "Post published:", "date", func() { w(oceanGetPostDate(Map("prefix", ""))) })
			bMetaItem(s.Is("mod-date") && modDate, "meta-mod-date", "Post last modified:", "m_date", func() { w(oceanGetPostModifiedDate(Map("prefix", ""))) })
			bMetaItem(s.Is("categories") && is("has_category"), "meta-cat", "Post category:", "category", func() {
				echo("the_category", S(" <span class=\"owp-sep\">/</span> "), I(bID()))
			})
			bMetaItem(s.Is("reading-time") && !is("post_password_required"), "meta-rt", "Reading time:", "r_time", oceanReadingTime)
			if s.Is("comments") && is("comments_open") && !is("post_password_required") {
				w("\t\t\t<li class=\"meta-comments\"><span class=\"screen-reader-text\">")
				w(escHTML__("Post comments:"))
				w("</span>")
				w(bIcon("comment"))
				bCommentsLink()
				w("</li>\n\t\t")
			}
			w("\n\t")
		}
		w("\n</ul>\n\n")
		do("ocean_after_single_post_meta")
	})

	template("partials/single/metas/meta-2.php", func() { bHeaderMeta(2) })
	template("partials/single/metas/meta-3.php", func() { bHeaderMeta(3) })
	template("partials/single/metas/meta-4.php", func() { bHeaderMeta(4) })

	template("partials/single/next-prev.php", func() {
		if !bAllowedPostType() {
			return
		}
		tax := bOr(mod("ocean_single_post_next_prev_taxonomy", "post_tag"), "post_tag")
		prevArrow, nextArrow := "long_arrow_alt_left", "long_arrow_alt_right"
		if is("is_rtl") {
			prevArrow, nextArrow = "long_arrow_alt_right", "long_arrow_alt_left"
		}
		prev := "<span class=\"title\">" + bIcon(prevArrow) + " " + EscHTML(oceanwpThemeStrings("owp-string-single-prev-post")) + "</span><span class=\"post-title\">%title</span>"
		next := "<span class=\"title\">" + bIcon(nextArrow) + " " + EscHTML(oceanwpThemeStrings("owp-string-single-next-post")) + "</span><span class=\"post-title\">%title</span>"
		screen := EscHTML(oceanwpThemeStrings("owp-string-single-screen-reader-rm"))
		var args V
		if tax.Is("pub-date") {
			args = Map("prev_text", prev, "next_text", next, "in_same_term", false, "screen_reader_text", screen)
		} else {
			args = Map("prev_text", prev, "next_text", next, "in_same_term", true, "taxonomy", tax, "screen_reader_text", screen)
		}
		args = applyFilters("ocean_single_post_next_prev_args", args)
		w("\n")
		do("ocean_before_single_post_next_prev")
		w("\n")
		echo("the_post_navigation", args)
		w("\n")
		do("ocean_after_single_post_next_prev")
	})

	template("partials/single/related-posts.php", bRelatedPosts)

	template("partials/single/tags.php", func() {
		if !is("has_tag") {
			return
		}
		w("\n<div class=\"post-tags clr\">\n\t")
		echo("the_tags", S("<span class=\"owp-tag-texts\">"+escHTML__("Tags")+"</span>: "), S("<span class=\"owp-sep\">,</span> "), S(""))
		w("</div>\n")
	})

	template("partials/page/article.php", func() {
		w("\n<div class=\"entry clr\"")
		oceanwpSchemaMarkup("entry_content")
		w(">\n\n\t")
		do("ocean_before_page_entry")
		w("\n\t")
		echo("the_content")
		echo("wp_link_pages", Map("before", "<div class=\"page-links\">"+__("Pages:"), "after", "</div>"))
		w("\n\t")
		do("ocean_after_page_entry")
		w("\n</div>\n")
	})

	template("partials/page/layout.php", func() {
		w("\n<article class=\"single-page-article clr\">\n\n\t")
		templatePart("partials/page/article", "")
		bCommentsTemplate()
		w("\n</article>\n")
	})

	template("partials/search/content.php", func() {
		length := applyFilters("ocean_search_results_excerpt_length", S("30"))
		w("\n<div class=\"search-entry-summary clr\"")
		oceanwpSchemaMarkup("entry_content")
		w(">\n\t<p>\n\t\t")
		if is("has_excerpt") || is("post_password_required") {
			echo("the_excerpt")
		} else {
			content := get("get_post_field", S("post_content"), I(bID()), S("raw")).String()
			w(bKsesPost(bTrimWords(bStripShortcodes(content), length.Int(), none).String()))
		}
		w("\t</p>\n</div><!-- .search-entry-summary -->\n")
	})

	template("partials/search/header.php", func() {
		w("\n<header class=\"search-entry-header clr\">\n\t<h2 class=\"search-entry-title entry-title\">\n\t\t<a href=\"")
		echo("the_permalink")
		w("\" title=\"")
		echo("the_title_attribute")
		w("\" rel=\"bookmark\">")
		bTheTitle("", "")
		w("</a>\n\t</h2>\n</header>\n")
	})

	template("partials/search/layout.php", func() {
		w("\n<article id=\"post-")
		w(get("get_the_ID").String())
		w("\" ")
		echo("post_class")
		w(">\n\n\t<div class=\"search-entry-inner clr\">\n\n\t\t")
		templatePart("partials/search/thumbnail", "")
		w("\n\t\t<div class=\"search-entry-content clr\">\n\n\t\t\t")
		templatePart("partials/search/header", "")
		templatePart("partials/search/content", "")
		templatePart("partials/search/readmore", "")
		w("\n\t\t</div><!-- .search-entry-content -->\n\n\t</div><!-- .search-entry-inner -->\n\n</article><!-- #post-## -->\n")
	})

	template("partials/search/readmore.php", func() {
		w("\n<div class=\"search-entry-readmore clr\">\n\t<a href=\"")
		echo("the_permalink")
		w("\">")
		w(EscHTML(oceanwpThemeStrings("owp-string-search-continue-reading")))
		w("</a>\n\t<span class=\"screen-reader-text\">")
		bTheTitle("", "")
		w("</span>\n</div><!-- .search-entry-readmore -->\n")
	})

	template("partials/search/thumbnail.php", func() {
		if !is("has_post_thumbnail") {
			return
		}
		args := bImgArgs(get("get_the_title").String())
		w("\n<div class=\"thumbnail\">\n\n\t<a href=\"")
		echo("the_permalink")
		w("\" class=\"thumbnail-link\">\n\n\t\t")
		bThePostThumbnail("thumbnail", args)
		w("\n\t</a>\n\n</div><!-- .thumbnail -->\n")
	})
}

// bHeaderMeta is partials/single/metas/meta-2.php, meta-3.php and meta-4.php.
func bHeaderMeta(style int) {
	var sections V
	if style == 4 {
		sections = oceanwpBlogSingleMeta()
	} else {
		sections = oceanBlogSingleHeaderMeta()
	}
	if Empty(sections) || !bAllowedPostType() || bFormat().Is("quote") {
		return
	}
	hook, before, after := "ocean_single_header_modified_date_state", "ocean_before_single_post_header_meta", "ocean_after_single_post_header_meta"
	if style == 4 {
		hook, before, after = "ocean_single_2_modified_date_state", "ocean_before_single_post_meta", "ocean_after_single_post_meta"
	}
	modDate := bShowModDate(hook)
	do(before)
	switch style {
	case 4:
		w("\n<ul class=\"meta-item meta ")
		w(oceanwpThemeSinglePostSeparator())
		w(" clr\">\n\n\t")
	default:
		w("\n<ul class=\"meta-item meta-style-" + itoa(int64(style)) + " ")
		w(oceanBlogSingleHeaderMetaSeparatorClass().String())
		w("\">\n\n\t")
	}
	// item prints one meta item; aria is meta-3's label string and icon its icon.
	item := func(on bool, open, class, aria, icon string, content func()) {
		if on {
			w(open + "<li class=\"" + class + "\"")
			if style == 3 {
				w(" aria-label=\"")
				w(oceanwpThemeStrings(aria))
				w("\">")
				w(bIcon(icon))
			} else {
				w(">")
			}
			content()
			w("</li>\n\t\t")
		}
		w("\n\t\t")
	}
	prefix := func(args ...any) V {
		if style == 3 {
			return Map(append([]any{"prefix", ""}, args...)...)
		}
		return NewArray()
	}
	for _, s := range sections.Values() {
		w("\n\t\t")
		item(s.Is("author"), "\t\t\t", "meta-author", "owp-string-written-by", "user", func() {
			w(oceanGetPostAuthor(prefix("aria_prefix", "")))
		})
		item(s.Is("date"), "\t\t\t", "meta-date", "owp-string-wai-published-on", "date", func() { w(oceanGetPostDate(prefix())) })
		modOpen := "\t\t\t\t"
		if style == 3 {
			modOpen = "\t\t\t"
		}
		item(s.Is("mod-date") && modDate, modOpen, "meta-mod-date", "owp-string-wai-updated-on", "m_date", func() { w(oceanGetPostModifiedDate(prefix())) })
		item(s.Is("categories") && is("has_category"), "\t\t\t", "meta-cat", "owp-string-posted-in", "category", func() { w(oceanGetPostCategories(prefix())) })
		tagClass, tags := "meta-tag", s.Is("tags")
		if style == 4 {
			tagClass = "meta-cat"
		} else if tags {
			tags = oceanGetPostTags(S("")) != ""
		}
		item(tags, "\t\t\t", tagClass, "owp-string-tagged-as", "hashtag", func() { w(oceanGetPostTags(prefix())) })
		item(s.Is("reading-time") && !is("post_password_required"), "\t\t\t", "meta-rt", "owp-string-wai-reading-time", "r_time", func() { w(oceanGetPostReadingTime()) })
		if s.Is("comments") && is("comments_open") && !is("post_password_required") {
			w("\t\t\t<li class=\"meta-comments\"")
			if style == 3 {
				w(" aria-label=\"")
				w(oceanwpThemeStrings("owp-string-wai-comments"))
				w("\">")
				w(bIcon("comment"))
			} else {
				w(">")
			}
			bCommentsLink()
			w("</li>\n\t\t")
		}
		w("\n\t")
	}
	w("\n</ul>\n\n")
	do(after)
}

// bRelatedPosts is partials/single/related-posts.php. The related query
// runs through get_posts() and each post is read by its ID, as the host
// has no secondary loop.
func bRelatedPosts() {
	if !bAllowedPostType() {
		return
	}
	id := bID()
	columns := applyFilters("ocean_related_blog_posts_columns", I(absint(mod("ocean_blog_related_columns", "3"))))
	tax := bOr(mod("ocean_blog_related_taxonomy", "category"), "category")
	ids := NewArray()
	for _, t := range get("wp_get_post_terms", I(id), tax).Values() {
		ids.Push(t.Get("term_id"))
	}
	args := Map(
		"posts_per_page", applyFilters("ocean_related_blog_posts_count", I(absint(mod("ocean_blog_related_count", "3")))),
		"orderby", "rand",
		"post__not_in", bList(I(id)),
		"no_found_rows", true,
		"tax_query", Map(
			"relation", "AND",
			"0", Map("taxonomy", "post_format", "field", "slug", "terms", List("post-format-quote", "post-format-link"), "operator", "NOT IN"),
		),
	)
	if tax.Is("category") {
		args.Set("category__in", ids)
	}
	if tax.Is("post_tag") {
		args.Set("tag__in", ids)
	}
	seo := mod("ocean_enable_srp_fimage_alt", false)
	if !Truthy(seo) {
		seo = B(false)
	}
	heading := applyFilters("ocean_single_related_post_title_tag", S("h3")).String()
	showDate := applyFilters("ocean_related_posts_date", B(true))
	args = applyFilters("ocean_blog_post_related_query_args", args)
	do("ocean_before_single_post_related_posts")
	query := Merge(args, Map("fields", "ids", "suppress_filters", false))
	posts := get("get_posts", query)
	if posts.Len() > 0 {
		classes := "clr"
		if oceanwpPostLayout() == "full-screen" {
			classes += " container"
		}
		w("\n\t<section id=\"related-posts\" class=\"")
		w(escAttr(classes))
		w("\" aria-label=\"")
		w(escAttr(x("Related posts", "Aria label for the related posts section")))
		w("\">\n\n\t\t<")
		w(escAttr(heading))
		w(" class=\"theme-heading related-posts-title\">\n\t\t\t<span class=\"text\">")
		w(EscHTML(oceanwpThemeStrings("owp-string-single-related-posts")))
		w("</span>\n\t\t</")
		w(escAttr(heading))
		w(">\n\n\t\t<div class=\"oceanwp-row clr\">\n\n\t\t\t")
		count := int64(0)
		w("\n\t\t\t")
		for _, p := range posts.Values() {
			pid := I(p.Int())
			w("\n\t\t\t\t")
			count++
			embeds := Truthy(applyFilters("ocean_related_blog_posts_embeds", B(false)))
			format := get("get_post_format", pid)
			classList := List("related-post", "clr", "col")
			classList.Push(S(oceanwpGridClass(columns.String())))
			classList.Push(S("col-" + itoa(count)))
			w("\n\t\t\t\t<article ")
			echo("post_class", classList, pid)
			w(">\n\n\t\t\t\t\t")
			permalink := func() string { return escURL(applyFilters("the_permalink", get("get_permalink", pid), pid).String()) }
			switch {
			// oceanwp_get_post_video_html() (or audio) of the related post is
			// null, which the theme compares with, when it has no media.
			case embeds && format.Is("video") && Empty(oceanwpGetPostMedia(pid)):
				w("\n\t\t\t\t\t\t<div class=\"related-post-video\">\n\t\t\t\t\t\t\t")
				w("\t\t\t\t\t\t</div><!-- .related-post-video -->\n\n\t\t\t\t\t\t")
			case embeds && format.Is("audio") && Empty(oceanwpGetPostMedia(pid)):
				w("\n\t\t\t\t\t\t<div class=\"related-post-video\">\n\t\t\t\t\t\t\t")
				w("\t\t\t\t\t\t</div><!-- .related-post-audio -->\n\n\t\t\t\t\t\t")
			case is("has_post_thumbnail", pid):
				w("\n\t\t\t\t\t\t<figure class=\"related-post-media clr\">\n\n\t\t\t\t\t\t\t<a href=\"")
				w(permalink())
				w("\" class=\"related-thumb\">\n\n\t\t\t\t\t\t\t\t")
				bImageFilters("ocean_related_blog_posts_img", "ocean_blog_related_img")
				size := "medium"
				if l := oceanwpPostLayout(); l == "full-width" || l == "full-screen" {
					size = "medium_large"
				}
				thumbAlt := bMeta(get("get_post_thumbnail_id", pid).Int(), "_wp_attachment_image_alt")
				var alt string
				if Same(seo, B(false)) || (Same(seo, B(true)) && !Truthy(thumbAlt)) {
					alt = escAttr(oceanwpThemeStrings("owp-string-read-more-article")) + " " + escAttr(get("get_the_title", pid).String())
				} else {
					alt = escAttr(thumbAlt.String())
				}
				w(get("get_the_post_thumbnail", pid, S(size), bImgArgs(escAttr(alt))).String())
				w("\t\t\t\t\t\t\t</a>\n\n\t\t\t\t\t\t</figure>\n\n\t\t\t\t\t")
			}
			w("\n\t\t\t\t\t<h3 class=\"related-post-title\">\n\t\t\t\t\t\t<a href=\"")
			w(permalink())
			w("\" rel=\"bookmark\">")
			w(get("get_the_title", pid).String())
			w("</a>\n\t\t\t\t\t</h3><!-- .related-post-title -->\n\n\t\t\t\t\t")
			if Same(showDate, B(true)) {
				w("\t\t\t\t\t\t<time class=\"published\" datetime=\"")
				w(EscHTML(get("get_the_date", S("c"), pid).String()))
				w("\">")
				w(bIcon("date"))
				w(EscHTML(get("get_the_date", S(""), pid).String()))
				w("</time>\n\t\t\t\t\t")
			}
			w("\n\t\t\t\t</article><!-- .related-post -->\n\n\t\t\t\t")
			if Same(columns, I(count)) {
				count = 0
			}
			w("\n\t\t\t")
		}
		w("\n\t\t</div><!-- .oceanwp-row -->\n\n\t</section><!-- .related-posts -->\n\n")
	}
	w("\n")
	w("\n")
	do("ocean_after_single_post_related_posts")
}

// bList is a PHP list of values.
func bList(items ...V) V {
	a := NewArray()
	for _, v := range items {
		a.Push(v)
	}
	return a
}
