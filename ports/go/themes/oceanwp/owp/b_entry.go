// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// partials/entry/: the blog entries of archives.

// bEditPost is the entries' edit link, unless Ocean Extra turned it off.
func bEditPost() {
	if Loose(getOption("oe_disable_edit_post_active_status", S("no")), S("no")) {
		oceanEditPost()
	}
}

// bOverlay is the featured image's overlay class: the Customizer preview
// alone shows it turned off.
func bOverlay() (string, bool) {
	preview := is("is_customize_preview")
	class := "overlay"
	if preview && Same(mod("ocean_blog_image_overlay", true), B(false)) {
		class = "no-overlay"
	}
	return class, preview || Same(mod("ocean_blog_image_overlay", true), B(true))
}

// bEntrySize is the featured image size of an entry.
func bEntrySize() string {
	if oceanwpBlogEntryStyle().Is("grid-entry") {
		return oceanwpBlogEntryImagesSize().String()
	}
	return "full"
}

// bImageFilters runs the image size filters of the Ocean Extra branch,
// whose result the theme only uses with Ocean Extra.
func bImageFilters(prefix, mods string) {
	applyFilters(prefix+"_width", I(absint(mod(mods+"_width", nil))))
	applyFilters(prefix+"_height", I(absint(mod(mods+"_height", nil))))
}

// bImgArgs are the featured image's attributes: its alt and the schema's itemprop.
func bImgArgs(alt string) V {
	args := Map("alt", alt)
	if oceanwpGetSchemaMarkup("image") != "" {
		args.Set("itemprop", S("image"))
	}
	return args
}

// bCaption prints the featured image's caption.
func bCaption(caption V) {
	if Truthy(caption) {
		w("\t\t<div class=\"thumbnail-caption\">\n\t\t\t")
		w(bKsesPost(caption.String()))
		w("\t\t</div>\n\t\t")
	}
}

// bAltText is the theme's featured image alt: its own text unless the
// setting asks for the image's alt and it has one.
func bAltText(setting, label, title string) string {
	seo := mod(setting, false)
	if !Truthy(seo) {
		seo = B(false)
	}
	alt := bThumbnailAlt()
	if Same(seo, B(false)) || (Same(seo, B(true)) && !Truthy(alt)) {
		return escAttr(oceanwpThemeStrings(label)) + " " + title
	}
	return escAttr(alt.String())
}

// bMetaItem prints one meta item of a list when on: its class, screen reader
// label, icon and content.
func bMetaItem(on bool, class, label, icon string, content func()) {
	if on {
		w("\t\t\t<li class=\"" + class + "\"><span class=\"screen-reader-text\">")
		w(escHTML__(label))
		w("</span>")
		w(bIcon(icon))
		content()
		w("</li>\n\t\t")
	}
	w("\n\t\t")
}

// bCommentsLink is comments_popup_link() as the theme calls it.
func bCommentsLink() {
	echo("comments_popup_link", S(escHTML__("0 Comments")), S(escHTML__("1 Comment")), S(escHTML__("% Comments")), S("comments-link"))
}

func bEntryTemplates() {
	template("partials/entry/content.php", func() {
		w("\r\n")
		do("ocean_before_blog_entry_content")
		w("\r\n<div class=\"blog-entry-summary clr\"")
		oceanwpSchemaMarkup("entry_content")
		w(">\r\n\r\n\t")
		if !Same(mod("ocean_blog_entry_excerpt_length", 30), I(500)) {
			w("\r\n\t\t<p>\r\n\t\t\t")
			w(oceanwpExcerpt(mod("ocean_blog_entry_excerpt_length", 30)).String())
			w("\t\t</p>\r\n\r\n\t\t")
		} else {
			echo("the_content", S(""), S("&hellip;"))
		}
		w("\r\n</div><!-- .blog-entry-summary -->\r\n\r\n")
		do("ocean_after_blog_entry_content")
	})

	template("partials/entry/header.php", func() {
		heading := applyFilters("ocean_blog_entries_heading", bOr(mod("ocean_blog_entries_heading_tag", "h2"), "h2")).String()
		link := oceanLinkPostUrl(bID())
		target := oceanLinkPostUrlTarget(bID())
		w("\r\n")
		do("ocean_before_blog_entry_title")
		w("\r\n<header class=\"blog-entry-header clr\">\r\n\t<")
		w(escAttr(heading))
		w(" class=\"blog-entry-title entry-title\"")
		oceanwpSchemaMarkup("headline")
		w(">\r\n\t\t<a href=\"")
		w(escURL(link.String()))
		w("\" ")
		if Truthy(target) {
			w(" target=\"")
			w(escAttr(target.String()))
			w("\" ")
		}
		w(" rel=\"bookmark\">")
		bTheTitle("", "")
		w("</a>\r\n\t</")
		w(escAttr(heading))
		w("><!-- .blog-entry-title -->\r\n</header><!-- .blog-entry-header -->\r\n\r\n")
		do("ocean_after_blog_entry_title")
	})

	template("partials/entry/layout.php", func() {
		format := bFormat()
		style := mod("ocean_blog_style", "large-entry")
		if format.Is("quote") {
			templatePart("partials/entry/quote", "")
			return
		}
		if style.Is("thumbnail-entry") {
			templatePart("partials/entry/thumbnail-style/layout", "")
			return
		}
		classes := oceanwpPostEntryClasses()
		w("\n\t<article id=\"post-")
		w(get("get_the_ID").String())
		w("\" ")
		echo("post_class", classes)
		oceanwpSchemaMarkup("blog_posting")
		w(">\n\n\t\t<div class=\"blog-entry-inner clr\">\n\n\t\t\t")
		for _, element := range oceanwpBlogEntryElementsPositioning().Values() {
			switch {
			case element.Is("featured_image"):
				templatePart("partials/entry/media/blog-entry", format.String())
			case element.Is("title"):
				templatePart("partials/entry/header", "")
			case element.Is("meta"):
				templatePart("partials/entry/meta", "")
			case element.Is("content"):
				templatePart("partials/entry/content", "")
			case element.Is("read_more"):
				templatePart("partials/entry/readmore", "")
			}
		}
		w("\n\t\t\t")
		bEditPost()
		w("\n\t\t</div><!-- .blog-entry-inner -->\n\n\t</article><!-- #post-## -->\n\n\t")
	})

	// The audio, gallery and video formats and quotes need Ocean Extra.
	for _, f := range []string{"partials/entry/media/blog-entry-audio.php", "partials/entry/media/blog-entry-gallery.php",
		"partials/entry/media/blog-entry-video.php", "partials/entry/quote.php"} {
		template(f, func() {})
	}

	template("partials/entry/media/blog-entry-link.php", func() {
		if !is("has_post_thumbnail") {
			return
		}
		iconClass := ""
		if oceanwpThemeIconClass() == "svg" {
			iconClass = "link-post-svg-icon"
		}
		size := bEntrySize()
		class, overlay := bOverlay()
		args := bImgArgs(get("get_the_title").String())
		caption := get("get_the_post_thumbnail_caption")
		link := oceanLinkPostUrl(bID())
		target := oceanLinkPostUrlTarget(bID())
		w("\n<div class=\"thumbnail\">\n\n\t<a href=\"")
		w(escURL(link.String()))
		w("\"\n\t\t")
		if Truthy(target) {
			w("\t\t\ttarget=\"")
			w(escAttr(target.String()))
			w("\"\n\t\t")
		}
		w(" class=\"thumbnail-link\">\n\n\t\t")
		bImageFilters("ocean_blog_entry_image", "ocean_blog_entry_image")
		bThePostThumbnail(size, args)
		if overlay {
			w("\t\t\t<span class=\"")
			w(escAttr(class))
			w("\"></span>\n\t\t")
		}
		w("\n\t</a>\n\n\t")
		bCaption(caption)
		w("\n\t<div class=\"link-entry ")
		w(escAttr(iconClass))
		w(" clr\">\n\n\t\t<a aria-label=\"")
		w(escAttr(oceanwpThemeStrings("owp-string-link-post-format")))
		w("\" href=\"")
		w(escURL(link.String()))
		w("\"\n\t\t\t")
		if Truthy(target) {
			w("\t\t\t\ttarget=\"")
			w(escAttr(target.String()))
			w("\"\n\t\t\t")
		}
		w(">")
		w(bIcon("link"))
		w("\n\t\t\t")
		if target.Is("_blank") {
			w("\t\t\t\t<span class=\"screen-reader-text\">")
			w(EscHTML(oceanwpThemeStrings("owp-string-new-tab-alert")))
			w("</span>\n\t\t\t")
		}
		w("\n\t\t</a>\n\n\t</div>\n\n</div>\n")
	})

	template("partials/entry/media/blog-entry.php", func() {
		if !is("has_post_thumbnail") {
			return
		}
		size := bEntrySize()
		class, overlay := bOverlay()
		alt := bAltText("ocean_enable_be_fimage_alt", "owp-string-read-more-article", escAttr(get("get_the_title").String()))
		args := bImgArgs(escAttr(alt))
		caption := get("get_the_post_thumbnail_caption")
		w("\n<div class=\"thumbnail\">\n\n\t<a href=\"")
		echo("the_permalink")
		w("\" class=\"thumbnail-link\">\n\n\t\t")
		bImageFilters("ocean_blog_entry_image", "ocean_blog_entry_image")
		bThePostThumbnail(size, args)
		if overlay {
			w("\t\t\t<span class=\"")
			w(escAttr(class))
			w("\"></span>\n\t\t\t")
		}
		w("\n\t</a>\n\n\t")
		bCaption(caption)
		w("\n</div><!-- .thumbnail -->\n")
	})

	template("partials/entry/meta.php", func() {
		sections := oceanwpBlogEntryMeta()
		if Empty(sections) {
			return
		}
		class := oceanwpThemeBlogMetaSeparator()
		do("ocean_before_blog_entry_meta")
		w("\n<ul class=\"meta obem-")
		w(class)
		w(" clr\" aria-label=\"")
		w(escHTML__("Post details:"))
		w("\">\n\n\t")
		for _, s := range sections.Values() {
			w("\n\t\t")
			bMetaItem(s.Is("author"), "meta-author", "Post author:", "user", func() { echo("the_author_posts_link") })
			bMetaItem(s.Is("date"), "meta-date", "Post published:", "date", func() { w(oceanGetPostDate(Map("prefix", ""))) })
			bMetaItem(s.Is("mod-date"), "meta-mod-date", "Post last modified:", "m_date", func() { w(oceanGetPostModifiedDate(Map("prefix", ""))) })
			bMetaItem(s.Is("categories"), "meta-cat", "Post category:", "category", func() {
				echo("the_category", S("<span class=\"owp-sep\" aria-hidden=\"true\">/</span>"), I(bID()))
			})
			bMetaItem(s.Is("reading-time") && !is("post_password_required"), "meta-cat", "Reading time:", "r_time", oceanReadingTime)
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
		do("ocean_after_blog_entry_meta")
	})

	template("partials/entry/readmore.php", func() {
		icon := bIcon("angle_right")
		if is("is_rtl") {
			icon = bIcon("angle_left")
		}
		link := oceanLinkPostUrl(bID())
		target := oceanLinkPostUrlTarget(bID())
		more := capture(func() {
			w("\n<a href=\"")
			w(escURL(link.String()))
			w("\" \n\t")
			if Truthy(target) {
				w("\t\ttarget=\"")
				w(escAttr(target.String()))
				w("\" \n\t")
			}
			w(">\n\t")
			w(EscHTML(oceanwpThemeStrings("owp-string-post-continue-reading")))
			w("<span class=\"screen-reader-text\">")
			bTheTitle("", "")
			w("</span>")
			w(bKsesPost(icon))
			w("</a>\n\n")
		})
		w("\n")
		do("ocean_before_blog_entry_readmore")
		w("\n<div class=\"blog-entry-readmore clr\">\n\t")
		w(more)
		w("</div><!-- .blog-entry-readmore -->\n\n")
		do("ocean_after_blog_entry_readmore")
	})

	template("partials/entry/thumbnail-style/category.php", func() {
		if bPostType().Is("post") {
			w("\n\t<div class=\"blog-entry-category clr\">\n\t\t")
			echo("the_category", S(" / "), I(bID()))
			w("\t</div>\n\n\t")
		}
	})

	template("partials/entry/thumbnail-style/comments.php", func() {
		if bPostType().Is("post") {
			w("\n\t<div class=\"blog-entry-comments clr\">\n\t\t")
			w(bIcon("comment"))
			bCommentsLink()
			w("\t</div>\n\n\t")
		}
	})

	template("partials/entry/thumbnail-style/date.php", func() {
		if bPostType().Is("post") {
			w("\n\t<div class=\"blog-entry-date clr\">\n\t\t")
			w(get("get_the_date").String())
			w("\t</div>\n\n\t")
		}
	})

	template("partials/entry/thumbnail-style/layout.php", func() {
		format := bFormat()
		classes := oceanwpPostEntryClasses()
		position := bOr(mod("ocean_blog_thumbnail_image_position", "left"), "left")
		vertical := bOr(mod("ocean_blog_thumbnail_vertical_position", "center"), "center")
		inner := position.String() + "-position " + vertical.String()
		w("\n<article id=\"post-")
		w(get("get_the_ID").String())
		w("\" ")
		echo("post_class", classes)
		oceanwpSchemaMarkup("blog_posting")
		w(">\n\n\t<div class=\"blog-entry-inner clr ")
		w(escAttr(inner))
		w("\">\n\n\t\t")
		if position.Is("left") {
			templatePart("partials/entry/media/blog-entry", format.String())
		}
		w("\n\t\t<div class=\"blog-entry-content\">\n\n\t\t\t")
		templatePart("partials/entry/thumbnail-style/category", "")
		templatePart("partials/entry/header", "")
		templatePart("partials/entry/content", "")
		w("\n\t\t\t<div class=\"blog-entry-bottom clr\">\n\n\t\t\t\t")
		templatePart("partials/entry/thumbnail-style/comments", "")
		templatePart("partials/entry/thumbnail-style/date", "")
		w("\n\t\t\t</div><!-- .blog-entry-bottom -->\n\n\t\t</div><!-- .blog-entry-content -->\n\n\t\t")
		if position.Is("right") {
			templatePart("partials/entry/media/blog-entry", format.String())
		}
		w("\n\t\t")
		bEditPost()
		w("\n\t</div><!-- .blog-entry-inner -->\n\n</article><!-- #post-## -->\n")
	})
}
