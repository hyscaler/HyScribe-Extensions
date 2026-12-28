// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import "strings"

// template-parts/content, template-parts/entry and template-parts/entry/format,
// and the page header parts. Each runs at the main loop's post or at the
// post of a loop of the theme's own (inPost).

// theID is the_ID().
func theID() {
	if id := inPost(); id != 0 {
		w(itoa(id))
		return
	}
	w(get("get_the_ID").String())
}

// postClass is post_class( $class ).
func postClass(class V) {
	if id := inPost(); id != 0 {
		var names []string
		for _, c := range get("get_post_class", class, I(id)).Values() {
			names = append(names, c.String())
		}
		w(`class="`, escAttr(strings.Join(names, " ")), `"`)
		return
	}
	if class.K == Null {
		echo("post_class")
		return
	}
	echo("post_class", class)
}

// thePermalink is the_permalink().
func thePermalink() {
	if id := inPost(); id != 0 {
		w(escURLValue(applyFilters("the_permalink", get("get_permalink", I(id)), I(id)).String()))
		return
	}
	echo("the_permalink")
}

// articleOpen is the <article> tag of content.php and its siblings.
func articleOpen(class V) {
	w("\n<article id=\"post-")
	theID()
	w("\" ")
	postClass(class)
	schemaMarkup("article")
}

func articleClose() {
	w("\n</article><!-- #post-")
	theID()
	w(" -->\n\n")
	do("bloghash_after_article")
}

func entryPart(name string) { templatePart("template-parts/entry/entry", name) }

func init() {
	template("template-parts/content/content-404.php", func() {
		w("\n<section class=\"error-404 not-found\">\n\n\t")
		do("bloghash_before_404_content")
		allowed := getAllowedHTMLTags("post")
		w("\n\t<header class=\"page-header\">\n\t\t<h1 class=\"page-title\">", kses(__("404"), allowed),
			"</h1>\n\t\t<p class=\"h2\">", kses(__("Oops! Page not found."), allowed),
			"</p>\n\t</header><!-- .page-header -->\n\n\t<div class=\"page-content bloghash-entry\">\n\t\t<p>",
			kses(__("We couldn&rsquo;t find the page you are looking for. Perhaps you can try searching:"), allowed), "</p>\n\n\t\t")
		w(searchForm(NewArray()))
		w("\n\t\t<a href=\"", escURLValue(get("home_url", S("/")).String()), "\" class=\"bloghash-btn btn-left-icon btn-reveal\" role=\"button\">\n\t\t\t<span>",
			EscHTML(__("Return to Home")), "</span>\n\t\t\t", svg("arrow-left", "aria-hidden", "true"), "\t\t</a>\n\t</div><!-- .page-content -->\n\n\t")
		do("bloghash_after_404_content")
		w("\n</section><!-- .error-404 -->\n")
	})

	template("template-parts/content/content-blog-horizontal.php", func() {
		noMedia := ""
		if !isP("has_post_thumbnail") {
			noMedia = "no-entry-media"
		}
		w("\n")
		do("bloghash_before_article")
		articleOpen(List("bloghash-article", escAttr(noMedia)))
		w(">\n\n\t")
		format := getP("get_post_format")
		if format.Is("quote") {
			templatePart("template-parts/entry/format/media", format.String())
		} else {
			align := applyFilters("bloghash_horizontal_blog_image_position", opt("blog_image_position"))
			classes := "bloghash-blog-entry-wrapper bloghash-thumb-" + align.String()
			w("\n\t\t<div class=\"", escAttr(classes), "\">\n\t\t\t")
			templatePart("template-parts/entry/entry-thumbnail", "")
			w("\n\t\t\t<div class=\"bloghash-entry-content-wrapper\">\n\n\t\t\t\t")
			if optB("blog_horizontal_post_categories") {
				templatePart("template-parts/entry/entry-category", "")
			}
			templatePart("template-parts/entry/entry-header", "")
			templatePart("template-parts/entry/entry-summary", "")
			if optB("blog_horizontal_read_more") {
				templatePart("template-parts/entry/entry-summary-footer", "")
			}
			templatePart("template-parts/entry/entry-meta", "")
			w("\t\t\t</div>\n\t\t</div>\n\n\t")
		}
		articleClose()
	})

	template("template-parts/content/content-bloghash-fullwidth.php", func() {
		w("<article id=\"post-")
		theID()
		w("\" ")
		postClass(none)
		schemaMarkup("article")
		w(">\n\t<div class=\"entry-content bloghash-entry bloghash-fullwidth-entry\">\n\t\t")
		do("bloghash_before_page_content")
		echo("the_content")
		do("bloghash_after_page_content")
		w("\t</div><!-- END .entry-content -->\n</article><!-- #post-")
		theID()
		w(" -->\n")
	})

	template("template-parts/content/content-none.php", func() {
		w("\n<section class=\"no-results not-found\">\n\n\t<div class=\"page-content bloghash-entry\">\n\n\t\t")
		allowed := getAllowedHTMLTags("post")
		say := func(text string) { w(sprintf("<p>" + kses(__(text), allowed) + "</p>")) }
		switch {
		case is("is_home") && site.h.Can("publish_posts"):
			link := Map("a", Map("href", NewArray()))
			w(sprintf("<p>"+kses(__(`Ready to publish your first post? <a href="%1$s">Get started here</a>.`), link)+"</p>",
				escURLValue(get("admin_url", S("post-new.php")).String())))
		case is("is_search"):
			say("Sorry, no results were found. Please try again with different keywords.")
			w(searchForm(NewArray()))
		case is("is_category"):
			say("There aren&rsquo;t any posts currently published in this category.")
		case is("is_tax"):
			say("There aren&rsquo;t any posts currently published under this taxonomy.")
		case is("is_tag"):
			say("There aren&rsquo;t any posts currently published under this tag.")
		default:
			say("It seems we can&rsquo;t find what you&rsquo;re looking for. Perhaps searching can help.")
			w(searchForm(NewArray()))
		}
		w("\n\t</div><!-- .page-content -->\n</section><!-- .no-results -->\n")
	})

	template("template-parts/content/content-page.php", func() {
		articleOpen(none)
		w(">\n\n")
		if showPostThumbnail(none) {
			templatePart("template-parts/entry/format/media", "page")
		}
		w("\n<div class=\"entry-content bloghash-entry\">\n\t")
		do("bloghash_before_page_content")
		echo("the_content")
		do("bloghash_after_page_content")
		w("</div><!-- END .entry-content -->\n\n")
		linkPages()
		w("\n</article><!-- #post-")
		theID()
		w(" -->\n")
	})

	template("template-parts/content/content-single.php", func() {
		w("\n")
		do("bloghash_before_article")
		articleOpen(S("bloghash-article"))
		w(">\n\n\t")
		if getP("get_post_format").Is("quote") {
			templatePart("template-parts/entry/format/media", "quote")
		}
		for _, el := range getSinglePostElements().Values() {
			if el.Is("content") {
				do("bloghash_before_single_content", S("before_post_content"))
				entryPart(el.String())
				do("bloghash_after_single_content", S("after_post_content"))
			} else {
				entryPart(el.String())
			}
		}
		articleClose()
	})

	template("template-parts/content/content.php", func() {
		w("\n")
		do("bloghash_before_article")
		articleOpen(S("bloghash-article"))
		w(">\n\n\t")
		format := getP("get_post_format")
		if format.Is("quote") {
			templatePart("template-parts/entry/format/media", format.String())
		} else {
			for _, el := range getBlogEntryElements().Values() {
				entryPart(el.String())
			}
		}
		articleClose()
	})

	entryTemplates()
	formatTemplates()
	pageHeaderTemplates()
}

func entryTemplates() {
	template("template-parts/entry/entry-about-author.php", func() {
		if isP("post_password_required") {
			return
		}
		w("\n")
		do("bloghash_entry_before_author")
		w("<section class=\"author-box\"")
		schemaMarkup("author")
		w(">\n\n\t<div class=\"author-box-avatar\">\n\t\t", get("get_avatar", get("get_the_author_meta", S("email")), I(75)).String(),
			"\t</div>\n\n\t<div class=\"author-box-meta\">\n\t\t<div class=\"h4 author-box-title\">\n\t\t\t")
		if is("is_single") {
			w("\t\t\t\t<a href=\"", escURLValue(get("get_author_posts_url", get("get_the_author_meta", S("ID"))).String()), "\" class=\"url fn n\" rel=\"author\"")
			schemaMarkup("url")
			w(">\n\t\t\t\t", EscHTML(get("get_the_author").String()), "\t\n\t\t\t\t</a>\n\t\t\t\t")
		} else {
			w(EscHTML(__("About")), "\t\t\t\t", EscHTML(get("get_the_author").String()), "\t\t\t")
		}
		w("\t\t</div>\n\n\t\t")
		do("bloghash_entry_after_author_name")
		w("\n\t\t")
		description := get("get_the_author_meta", S("description"))
		author := get("get_the_author_meta", S("ID"))
		current := B(false)
		if is("is_user_logged_in") {
			current = get("get_current_user_id")
		}
		w("\n\t\t<div class=\"author-box-content\"")
		schemaMarkup("description")
		w(">\n\t\t\t")
		if description.Is("") {
			if Truthy(current) && author.Int() == current.Int() {
				w(sprintf(ksesPost(__("You haven&rsquo;t entered your Biographical Information yet. %1$sEdit your Profile%2$s now.")),
					`<a href="`+escURLValue(get("get_edit_user_link", current).String())+`">`, "</a>"))
			}
		} else {
			w(ksesPost(description.String()))
		}
		w("\t\t</div>\n\n\t\t")
		do("bloghash_entry_after_author_description")
		w("\t</div><!-- END .author-box-meta -->\n\n</section>\n")
		do("bloghash_entry_after_author")
	})

	template("template-parts/entry/entry-author-posts-button.php", func() {
		w("\n<div class=\"more-posts-button\">\n\t<a href=\"", escURLValue(get("get_author_posts_url", get("get_the_author_meta", S("ID")), get("get_the_author_meta", S("user_nicename"))).String()),
			"\" class=\"bloghash-btn btn-text-1\" role=\"button\"><span>", kses(__("View All Posts"), getAllowedHTMLTags("button")), "</span></i></a>\n</div>\n")
	})

	template("template-parts/entry/entry-category.php", func() {
		w("\n<div class=\"post-category\">\n\n\t")
		do("bloghash_before_post_category")
		if is("is_singular") {
			entryMetaCategory(" ", false, -1)
		} else if layout := getArticleFeedLayout(); layout == "blog-horizontal" || layout == "blog-layout-2" {
			entryMetaCategory(" ", false, 3)
		} else {
			entryMetaCategory(", ", false, 3)
		}
		do("bloghash_after_post_category")
		w("\n</div>\n")
	})

	template("template-parts/entry/entry-content-footer.php", func() {
		elements := opt("single_post_elements")
		tags := Truthy(elements.Get("tags")) && isP("has_tag")
		date := Truthy(elements.Get("last-updated")) && !Same(getP("get_the_time", S("U")), getP("get_the_modified_time", S("U")))
		tags = Truthy(applyFilters("bloghash_display_entry_footer_tags", B(tags)))
		date = Truthy(applyFilters("bloghash_display_entry_footer_date", B(date)))
		if !tags && !date {
			return
		}
		w("\n")
		do("bloghash_before_entry_footer")
		w("\n<div class=\"entry-footer\">\n\n\t")
		if tags {
			entryMetaTag(`<div class="post-tags"><span class="cat-links">`, "", `</span></div>`, 0, false)
		}
		if date {
			before := `<span class="last-updated bloghash-iflex-center">`
			if Same(opt("single_entry_meta_icons"), B(true)) {
				before += svg("edit-3")
			}
			entryMetaDate(Map("show_published", false, "show_modified", true, "before", before, "after", "</span>"))
		}
		w("\n</div>\n\n")
		do("bloghash_after_entry_footer")
	})

	template("template-parts/entry/entry-content.php", func() {
		w("\n")
		do("bloghash_before_entry_content")
		w("<div class=\"entry-content bloghash-entry\"")
		schemaMarkup("text")
		w(">\n\t")
		echo("the_content")
		w("</div>\n\n")
		linkPages()
		w("\n")
		do("bloghash_after_entry_content")
	})

	template("template-parts/entry/entry-header.php", func() {
		w("\n")
		do("bloghash_before_entry_header")
		w("<header class=\"entry-header\">\n\n\t")
		id := postID()
		single := is("is_single", id)
		tag := "h4"
		if single && !pageHeaderHasTitle() {
			tag = "h1"
		}
		tag = applyFilters("bloghash_entry_header_tag", S(tag)).String()
		format := "%2$s%1$s"
		if getP("get_post_format").Is("link") {
			format = `<a href="%3$s" title="%3$s" rel="bookmark">%2$s%1$s</a>`
		} else if !single {
			format = `<a href="%3$s" title="%4$s" rel="bookmark">%2$s%1$s</a>`
		}
		icon := svg(applyFilters("bloghash_post_title_icon", S("")).String())
		w("\n\t<", tagEscape(tag), " class=\"entry-title\"")
		schemaMarkup("headline")
		w(">\n\t\t", sprintf(ksesPost(format), ksesPost(getP("get_the_title").String()), ksesPost(icon),
			escURLValue(entryGetPermalink()), titleAttribute(id)))
		w("\t</", tagEscape(tag), ">\n\n</header>\n")
		do("bloghash_after_entry_header")
	})

	template("template-parts/entry/entry-meta.php", func() {
		types := applyFilters("bloghash_entry_meta_post_type", List("post"))
		if types.K != Arr {
			types = List(types.String())
		}
		if !InArray(getP("get_post_type").String(), types) {
			return
		}
		do("bloghash_before_entry_meta")
		elements := getEntryMetaElements()
		if cb := site.args.Get("bloghash_meta_callback"); cb.Is("bloghash_get_hero_entry_meta_elements") {
			elements = getHeroEntryMetaElements()
		}
		if Truthy(elements) {
			w(`<div class="entry-meta"><div class="entry-meta-elements">`)
			do("bloghash_before_entry_meta_elements")
			for _, item := range elements.Values() {
				switch item.String() {
				case "author":
					entryMetaAuthor(NewArray())
				case "date":
					entryMetaDate(NewArray())
				case "comments":
					entryMetaComments()
				case "category":
					entryMetaCategory(", ", true, -1)
				case "tag":
					entryMetaTag(`<span class="cat-links"><span>`, ", ", `</span></span>`, 0, true)
				}
			}
			edit := metaIcon("edit", svg("edit-3", "aria-hidden", "true"), S(""))
			editPostLink(sprintf(kses(edit+__(`Edit <span class="screen-reader-text">%s</span>`), getAllowedHTMLTags("post")), getP("get_the_title").String()),
				`<span class="edit-link">`, `</span>`)
			do("bloghash_after_entry_meta_elements")
			w(`</div></div>`)
		}
		do("bloghash_after_entry_meta")
	})

	template("template-parts/entry/entry-prev-next-post.php", func() {
		if isP("post_password_required") {
			return
		}
		next := get("get_next_post")
		prev := get("get_previous_post")
		if Empty(next) && Empty(prev) {
			return
		}
		w("\n")
		do("bloghash_entry_before_prev_next_posts")
		w("<section class=\"post-nav\" role=\"navigation\">\n\t<h2 class=\"screen-reader-text\">", EscHTML(__("Post navigation")), "</h2>\n\n\t")
		button := getAllowedHTMLTags("button")
		thumb75 := NewArray()
		thumb75.Push(I(75))
		thumb75.Push(I(75))
		echo("previous_post_link",
			S(`<div class="nav-previous"><h6 class="nav-title">`+kses(__("Previous Post"), button)+`</h6>%link</div>`),
			S(sprintf(`<div class="nav-content">%1$s <span>%2$s</span></div>`, getPostThumbnail(prev.Get("ID"), thumb75, false), "%title")))
		echo("next_post_link",
			S(`<div class="nav-next"><h6 class="nav-title">`+kses(__("Next Post"), button)+`</h6>%link</div>`),
			S(sprintf(`<div class="nav-content"><span>%2$s</span> %1$s</div>`, getPostThumbnail(next.Get("ID"), thumb75, false), "%title")))
		w("\n</section>\n")
		do("bloghash_entry_after_prev_next_posts")
	})

	template("template-parts/entry/entry-show-comments.php", func() {
		if isP("post_password_required") {
			return
		}
		count := get("get_comments_number")
		title := EscHTML(__("Leave a Comment"))
		if count.Num().Float() > 0 {
			title = EscHTML(sprintf(site.h.Plural("Show %s Comment", "Show %s Comments", count.Int(), ""), count.String()))
		}
		w("<a href=\"#\" id=\"bloghash-comments-toggle\" class=\"bloghash-btn btn-large btn-fw btn-left-icon\">\n\t", svg("chat"), "\t<span>", title, "</span>\n</a>\n")
	})

	template("template-parts/entry/entry-summary-footer.php", func() {
		w("\n")
		do("bloghash_before_entry_footer")
		w("<footer class=\"entry-footer\">\n\t")
		text := optS("blog_read_more")
		w("\t<a href=\"", escURLValue(entryGetPermalink()), "\" class=\"bloghash-btn btn-text-1\"><span>", EscHTML(text), "</span></a>\n</footer>\n")
		do("bloghash_after_entry_footer")
	})

	template("template-parts/entry/entry-summary.php", func() {
		w("\n")
		do("bloghash_before_entry_summary")
		w("<div class=\"entry-summary bloghash-entry\"")
		schemaMarkup("text")
		w(">\n\n\t")
		if isP("post_password_required") {
			w(EscHTML(__("This content is password protected. To view it please go to the post page and enter the password.")))
		} else {
			excerpt(-1, none)
		}
		w("\n</div>\n")
		do("bloghash_after_entry_summary")
	})

	template("template-parts/entry/entry-thumbnail.php", func() {
		format := getP("get_post_format").String()
		if is("is_single") {
			format = ""
		}
		do("bloghash_before_entry_thumbnail")
		templatePart("template-parts/entry/format/media", format)
		do("bloghash_after_entry_thumbnail")
	})
}

func mediaPart() { templatePart("template-parts/entry/format/media", "") }

func formatTemplates() {
	template("template-parts/entry/format/media-audio.php", func() {
		if isP("post_password_required") {
			return
		}
		if media := getPostMedia("audio"); media != "" {
			w("\n\t<div class=\"post-thumb entry-media thumbnail\">\n\t\t<div class=\"bloghash-audio-wrapper\">\n\t\t\t", media, "\t\t</div>\n\t</div>\n\n")
		} else {
			w("\n\t")
			mediaPart()
			w("\n\t")
		}
	})

	template("template-parts/entry/format/media-gallery.php", func() {
		if isP("post_password_required") {
			return
		}
		mediaPart()
	})

	template("template-parts/entry/format/media-image.php", func() {
		media := getPostMedia("image")
		if media == "" || isP("post_password_required") {
			return
		}
		w("\n<div class=\"post-thumb entry-media thumbnail\">\n\n\t")
		if !is("is_single", postID()) {
			media = sprintf(`<a href="%1$s" class="entry-image-link">%2$s</a>`, escURLValue(entryGetPermalink()), media)
		}
		w(media, "</div>\n")
	})

	template("template-parts/entry/format/media-link.php", mediaPart)

	template("template-parts/entry/format/media-page.php", func() {
		media := getPostMedia("")
		if media == "" || isP("post_password_required") {
			return
		}
		id := postID()
		media = applyFilters("bloghash_post_thumbnail", S(media), id).String()
		classes := applyFilters("bloghash_post_thumbnail_wrapper_classes", List("post-thumb", "entry-media", "thumbnail"), id)
		var names []string
		seen := map[string]bool{}
		for _, c := range classes.Values() {
			if s := c.String(); !seen[s] {
				seen[s] = true
				names = append(names, s)
			}
		}
		class := strings.Trim(strings.Join(names, " "), " \t\n\r\x00\x0B")
		w(ksesPost(sprintf(`<div class="%2$s">%1$s</div>`, media, escAttr(class))))
	})

	template("template-parts/entry/format/media-quote.php", func() {
		if isP("post_password_required") {
			return
		}
		content := applyFilters("bloghash_post_format_quote_content", getP("get_the_content")).String()
		author := applyFilters("bloghash_post_format_quote_author", getP("get_the_title")).String()
		bg := ""
		if isP("has_post_thumbnail") {
			bg = ` style="background-image: url('` + escURLValue(getP("get_the_post_thumbnail_url").String()) + `')"`
		}
		w("\n<div class=\"bloghash-blog-entry-content\">\n\t<div class=\"entry-content bloghash-entry\"")
		schemaMarkup("text")
		w(">\n\n\t\t")
		if !is("is_single") {
			w("\t\t\t<a href=\"")
			thePermalink()
			w("\" class=\"quote-link\" aria-label=\"", escAttr(__("Read more")), "\"></a>\n\t\t")
		}
		allowed := getAllowedHTMLTags("post")
		w("\n\t\t\t<div class=\"quote-post-bg\"", bg, "></div>\n\n\t\t\t<div class=\"quote-inner\">\n\n\t\t\t\t", svg("quote", "class", "icon-quote"),
			"\n\t\t\t\t<h3>", kses(content, allowed), "</h3>\n\t\t\t\t<div class=\"author\">", kses(author, allowed),
			"</div>\n\n\t\t\t</div><!-- END .quote-inner -->\n\n\t</div>\n</div><!-- END .bloghash-blog-entry-content -->\n")
	})

	template("template-parts/entry/format/media-video.php", func() {
		if isP("post_password_required") {
			return
		}
		if isP("has_post_thumbnail") {
			mediaPart()
			return
		}
		if media := getPostMedia("video"); media != "" {
			w("\n\t\t<div class=\"post-thumb entry-media thumbnail\">\n\t\t\t<div class=\"bloghash-video-container wp-embed-responsive\">\n\t\t\t\t<figure class=\"is-type-video wp-embed-aspect-16-9 wp-has-aspect-ratio\">\n\t\t\t\t\t<div class=\"wp-block-embed__wrapper\">\n\t\t\t\t\t\t",
				media, "\t\t\t\t\t</div>\n\t\t\t\t</figure>\n\t\t\t</div>\n\t\t</div>\n\n\t\t")
		}
	})

	template("template-parts/entry/format/media.php", func() {
		media := getPostMedia("")
		if media == "" || isP("post_password_required") {
			return
		}
		format := getP("get_post_format")
		if format.Is("link") || !is("is_single", postID()) {
			icon := ""
			pair := func(name string) (string, string) {
				return svg(name, "class", "top-icon", "aria-hidden", "true"), svg(name, "aria-hidden", "true")
			}
			switch {
			case isP("is_sticky"):
				top, bottom := pair("pin")
				icon = sprintf(`<span class="entry-media-icon is_sticky" title="%1$s" aria-hidden="true"><span class="entry-media-icon-wrapper">%2$s%3$s</span></span>`, escAttr(__("Featured")), top, bottom)
			case format.Is("video"):
				top, bottom := pair("play-2")
				icon = sprintf(`<span class="entry-media-icon" aria-hidden="true"><span class="entry-media-icon-wrapper">%1$s%2$s</span></span>`, top, bottom)
			case format.Is("link"):
				top, bottom := pair("external-link")
				icon = sprintf(`<span class="entry-media-icon" title="%1$s" aria-hidden="true"><span class="entry-media-icon-wrapper">%2$s%3$s</span></span>`, escURLValue(entryGetPermalink()), top, bottom)
			}
			icon = applyFilters("bloghash_post_format_media_icon", S(icon), format).String()
			media = sprintf(`<a href="%1$s" class="entry-image-link">%2$s%3$s</a>`, escURLValue(entryGetPermalink()), media, icon)
		}
		media = applyFilters("bloghash_post_thumbnail", S(media)).String()
		w(kses(sprintf(`<div class="post-thumb entry-media thumbnail">%1$s</div>`, media), getAllowedHTMLTags("post")))
	})
}

func pageHeaderTemplates() {
	template("template-parts/header-page-title.php", func() {
		w("\n<div ")
		pageHeaderClasses()
		pageHeaderAtts()
		w(">\n\t<div class=\"bloghash-container\">\n\n\t")
		do("bloghash_page_header_start")
		w("\n\t")
		if pageHeaderHasTitle() {
			w("\n\t\t<div class=\"bloghash-page-header-wrapper\">\n\n\t\t\t<div class=\"bloghash-page-header-title\">\n\t\t\t\t")
			pageHeaderTitle()
			w("\t\t\t</div>\n\n\t\t\t")
			description := applyFilters("bloghash_page_header_description", S(getTheDescription(none))).String()
			w("\n\t\t\t")
			if Truthy(S(description)) {
				w("\n\t\t\t\t<div class=\"bloghash-page-header-description\">\n\t\t\t\t\t", kses(description, getAllowedHTMLTags("post")), "\t\t\t\t</div>\n\n\t\t\t")
			}
			w("\t\t</div>\n\n\t")
		}
		w("\n\t")
		do("bloghash_page_header_end")
		w("\n\t</div>\n</div>\n")
	})

	template("template-parts/header-page-title-single.php", func() {
		w("\n<div ")
		pageHeaderClasses()
		pageHeaderAtts()
		w(">\n\n\t")
		do("bloghash_page_header_start")
		w("\n\t")
		if optS("single_title_position") == "in-page-header" {
			w("\n\t\t<div class=\"bloghash-container\">\n\t\t\t<div class=\"bloghash-page-header-wrapper\">\n\n\t\t\t\t")
			if singlePostDisplays("category") {
				entryPart("category")
			}
			if pageHeaderHasTitle() {
				w(`<div class="bloghash-page-header-title">`)
				pageHeaderTitle()
				w(`</div>`)
			}
			if hasEntryMetaElements() {
				entryPart("meta")
			}
			w("\n\t\t\t</div>\n\t\t</div>\n\n\t")
		}
		w("\n\t")
		do("bloghash_page_header_end")
		w("\n</div>\n")
	})
}
