// SPDX-License-Identifier: AGPL-3.0-or-later

package asc

import "strings"

// contentNav is ascent_content_nav( $nav_id ). Whether the main query has
// more than one page is read from its page links, which a list page has
// exactly when $wp_query->max_num_pages is 2 or more.
func contentNav(id string) {
	single := is("is_single")
	if single {
		// get_post( $post->post_parent ) of an attachment is a post even
		// for no parent: get_post( 0 ) is the global post.
		previous := is("is_attachment") || Truthy(get("get_adjacent_post", B(false), S(""), B(true)))
		if !previous && !Truthy(get("get_adjacent_post", B(false), S(""), B(false))) {
			return
		}
	}
	listing := is("is_home") || is("is_archive") || is("is_search")
	var next, previous V
	if listing {
		next, previous = get("get_next_posts_link"), get("get_previous_posts_link")
		if !Truthy(next) && !Truthy(previous) {
			return
		}
	}
	class := "paging-navigation"
	if single {
		class = "post-navigation"
	}
	w("    <nav role=\"navigation\" id=\"", escAttr(id), "\" class=\"", escAttr(class), "\">\n\t<h1 class=\"screen-reader-text\">", escHTML__("Post navigation"), "</h1>\n\t<ul class=\"pager\">\n\n\t")
	switch {
	case single:
		w("\n\t    ")
		echo("previous_post_link", S(`<li class="nav-previous previous">%link</li>`), S(`<span class="meta-nav">`+x("&larr;", "Previous post link")+"</span> %title"))
		w("\t    ")
		echo("next_post_link", S(`<li class="nav-next next">%link</li>`), S(`%title <span class="meta-nav">`+x("&rarr;", "Next post link")+"</span>"))
		w("\n\t")
	case listing:
		w("\n\t    ")
		if Truthy(next) {
			w("\t    <li class=\"nav-previous previous\">")
			echo("next_posts_link", S(__(`<span class="meta-nav">&larr;</span> Older posts`)))
			w("</li>\n\t    ")
		}
		w("\n\t    ")
		if Truthy(previous) {
			w("\t    <li class=\"nav-next next\">")
			echo("previous_posts_link", S(__(`Newer posts <span class="meta-nav">&rarr;</span>`)))
			w("</li>\n\t    ")
		}
		w("\t")
	}
	w("\t</ul>\n    </nav><!-- #", EscHTML(id), " -->\n    ")
}

// numberFormat is number_format_i18n() of a count in the default locale.
func numberFormat(n int64) string {
	s := itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func commentNavigation(above bool) {
	if !(get("get_comment_pages_count").Int() > 1 && Truthy(getOption("page_comments", B(false)))) {
		return
	}
	older, newer := S(__("&larr; Older Comments")), S(__("Newer Comments &rarr;"))
	if above {
		w("\t<nav id=\"comment-nav-above\" class=\"comment-navigation\" role=\"navigation\">\n\t    <h5 class=\"screen-reader-text\">", escHTML__("Comment navigation"), "</h5>\n\t    <ul class=\"pager\">\n\t\t<li class=\"nav-previous\">")
		echo("previous_comments_link", older)
		w("</li>\n\t\t<li class=\"nav-next\">")
		echo("next_comments_link", newer)
		w("</li>\n\t    </ul>\n\t</nav><!-- #comment-nav-above -->\n\t")
		return
	}
	w("\t<nav id=\"comment-nav-below\" class=\"comment-navigation\" role=\"navigation\">\n\t    <h1 class=\"screen-reader-text\">", escHTML__("Comment navigation"), "</h1>\n\t    <div class=\"nav-previous\">")
	echo("previous_comments_link", older)
	w("</div>\n\t    <div class=\"nav-next\">")
	echo("next_comments_link", newer)
	w("</div>\n\t</nav><!-- #comment-nav-below -->\n\t")
}

// comments is comments.php. wp_list_comments() gets its arguments but the
// callback ascent_comment, which the host cannot call (see README).
func comments() {
	if is("post_password_required") {
		return
	}
	w("\n")
	do("ascent_comments_before")
	w("\n<div id=\"comments\" class=\"comments-area\">\n\n    \n    ")
	if is("have_comments") {
		w("\t<header class=\"page-header\">\n\t    <h2 class=\"comments-title\">\n        ")
		count := get("get_comments_number")
		title := "<span>" + get("get_the_title").String() + "</span>"
		if count.String() == "1" {
			w(sprintf(EscHTML(x("One thought on &ldquo;%s&rdquo;", "comments title")), title))
		} else {
			w(sprintf(EscHTML(site.h.Plural("%1$s thought on &ldquo;%2$s&rdquo;", "%1$s thoughts on &ldquo;%2$s&rdquo;", count.Int(), "comments title")), numberFormat(count.Int()), title))
		}
		w("\t    </h2>\n\t</header>\n\n\t")
		commentNavigation(true)
		w("\n\t<ol class=\"comment-list media-list\">\n\t")
		echo("wp_list_comments", Map("avatar_size", 50))
		w("\t</ol><!-- .comment-list -->\n\n\t")
		commentNavigation(false)
		w("\n    ")
	}
	w("\n    ")
	if !is("comments_open") && !Loose(S("0"), get("get_comments_number")) && is("post_type_supports", get("get_post_type"), S("comments")) {
		w("    <p class=\"no-comments\">", escHTML__("Comments are closed."), "</p>\n    ")
	}
	w("\n    ")
	echo("comment_form", Map(
		"id_form", "commentform",
		"id_submit", "commentsubmit",
		"title_reply", __("Leave a Reply"),
		"title_reply_to", __("Leave a Reply to %s"),
		"cancel_reply_link", __("Cancel Reply"),
		"label_submit", __("Post Comment"),
		"comment_field", `<p><textarea placeholder="`+escAttr(__("Start typing..."))+`" id="comment" class="form-control" name="comment" cols="45" rows="8" aria-required="true"></textarea></p>`,
		"comment_notes_after", "",
	))
	w("</div><!-- #comments -->\n\n")
	do("ascent_comments_after")
}

// parentArgs are the arguments of a tag of the current post's parent:
// none for no parent, as get_post( 0 ) is the global post.
func parentArgs() []V {
	if parent := get("wp_get_post_parent_id"); Truthy(parent) {
		return []V{parent}
	}
	return nil
}

// stripTags is strip_tags() with no allowed tags: PHP's state machine.
func stripTags(s string) string {
	var b strings.Builder
	state, depth := 0, 0
	var inQ byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch state {
		case 0:
			switch c {
			case '<':
				if i+1 < len(s) && strings.IndexByte(" \t\n\r\v\f", s[i+1]) >= 0 {
					b.WriteByte(c)
					continue
				}
				state, depth, inQ = 1, 0, 0
			case '>':
				if depth > 0 {
					depth--
					continue
				}
				b.WriteByte(c)
			default:
				b.WriteByte(c)
			}
		case 1:
			switch c {
			case '<':
				if inQ == 0 {
					depth++
				}
			case '>':
				if depth > 0 {
					depth--
				} else if inQ == 0 {
					state = 0
				}
			case '"', '\'':
				if inQ == 0 {
					inQ = c
				} else if inQ == c {
					inQ = 0
				}
			case '!':
				if s[i-1] == '<' {
					state = 3
				}
			case '?':
				if s[i-1] == '<' {
					state = 2
				}
			}
		case 2:
			if c == '>' && s[i-1] == '?' {
				state = 0
			}
		case 3:
			switch c {
			case '>':
				if depth > 0 {
					depth--
				} else {
					state = 0
				}
			case '-':
				if i >= 2 && s[i-1] == '-' && s[i-2] == '!' {
					state = 4
				}
			}
		case 4:
			if c == '>' && i >= 2 && s[i-1] == '-' && s[i-2] == '-' {
				state = 0
			}
		}
	}
	return b.String()
}

// attachedImage is ascent_the_attached_image().
func attachedImage() {
	id := get("get_the_ID")
	size := applyFilters("ascent_attachment_size", Map("0", 1200, "1", 1200))
	next := get("wp_get_attachment_url").String()
	parent := get("wp_get_post_parent_id")
	ids := get("get_posts", Map("post_parent", parent, "fields", "ids", "numberposts", -1, "post_status", "inherit",
		"post_type", "attachment", "post_mime_type", "image", "order", "ASC", "orderby", "menu_order ID")).Values()
	if len(ids) > 1 {
		position := 0
		for i, v := range ids {
			if Loose(v, id) {
				position = i
				break
			}
		}
		next = get("get_attachment_link", ids[(position+1)%len(ids)]).String()
	}
	w(sprintf(`<a href="%1$s" title="%2$s" rel="attachment">%3$s</a>`, escURL(next),
		get("the_title_attribute", Map("echo", false)).String(), get("wp_get_attachment_image", id, size).String()))
}

func image() {
	getHeader()
	w("\n<div class=\"row\">\n    <div class=\"col-sm-12 col-md-9\">\t\n\n\t")
	do("ascent_content_while_before")
	w("\n\t")
	loop(func() {
		w("\n\t\t")
		do("ascent_entry_before")
		w("\t\t\t\t\n\t\t<article itemtype=\"https://schema.org/CreativeWork\" itemscope=\"itemscope\" id=\"post-", get("get_the_ID").String(), "\" ")
		echo("post_class")
		w(">\n\n\t\t\t")
		do("ascent_entry_top")
		w("\n\t\t\t")
		do("ascent_entry_header_before")
		w("\t\t    <header class=\"entry-header\">\n\t\t\t\t")
		echo("the_title", S(`<h1 class="entry-title" itemprop="headline">`), S("</h1>"))
		w("\n\t\t\t\t<div class=\"entry-meta\">\n\t\t\t\t    ")
		metadata := get("wp_get_attachment_metadata")
		parent := parentArgs()
		title := get("get_the_title", parent...).String()
		w(sprintf(ksesPost(__(`Published <span class="entry-date"><time class="entry-date" datetime="%1$s">%2$s</time></span> at <a href="%3$s" title="Link to full-size image">%4$s &times; %5$s</a> in <a href="%6$s" title="Return to %7$s" rel="gallery">%8$s</a>`)),
			escAttr(get("get_the_date", S("c")).String()), EscHTML(get("get_the_date").String()), escURL(get("wp_get_attachment_url").String()),
			itoa(absint(metadata.Get("width"))), itoa(absint(metadata.Get("height"))), escURL(get("get_permalink", parent...).String()),
			escAttr(stripTags(title)), title))
		echo("edit_post_link", S(__("Edit")), S(`<span class="edit-link">`), S("</span>"))
		w("\t\t\t\t</div><!-- .entry-meta -->\n\n\t\t\t\t<nav role=\"navigation\" id=\"image-navigation\" class=\"image-navigation\">\n\t\t\t\t    <div class=\"nav-previous\">\n\t\t\t\t    \t")
		echo("previous_image_link", B(false), S(__(`<span class="meta-nav">&larr;</span> Previous`)))
		w("\t\t\t\t    </div>\n\t\t\t\t    <div class=\"nav-next\">\n\t\t\t\t    \t")
		echo("next_image_link", B(false), S(__(`Next <span class="meta-nav">&rarr;</span>`)))
		w("\t\t\t\t    </div>\n\t\t\t\t</nav><!-- #image-navigation -->\n\t\t    </header><!-- .entry-header -->\n\n\t\t    ")
		do("ascent_entry_header_after")
		w("\n\t\t    <div class=\"entry-content\">\n\t\t\t\t<div class=\"entry-attachment\">\n\t\t\t\t    <div class=\"attachment\">\n\t\t\t\t\t\t")
		attachedImage()
		w("\t\t\t\t    </div><!-- .attachment -->\n\n\t\t\t\t    ")
		if is("has_excerpt") {
			w("\t\t\t\t    <div class=\"entry-caption\">\n\t\t\t\t \t\t")
			echo("the_excerpt")
			w("\t\t\t\t    </div><!-- .entry-caption -->\n\t\t\t\t    ")
		}
		w("\t\t\t\t</div><!-- .entry-attachment -->\n\n\t\t\t\t")
		do("ascent_entry_content_before")
		w("\n\t\t\t\t")
		echo("the_content")
		w("\n\t\t\t\t")
		do("ascent_entry_content_after")
		w("\n\t\t\t\t")
		linkPages()
		w("\t\t    </div><!-- .entry-content -->\n\n\t\t    ")
		do("ascent_entry_footer_before")
		w("\t\t    <footer class=\"entry-meta\">\n\n\t\t\t\t")
		open, pings := is("comments_open"), is("pings_open")
		switch {
		case open && pings:
			w(sprintf(ksesPost(__(`<a class="comment-link" href="#respond" title="Post a comment">Post a comment</a> or leave a trackback: <a class="trackback-link" href="%s" title="Trackback URL for your post" rel="trackback">Trackback URL</a>.`)), escURL(get("get_trackback_url").String())))
		case pings:
			w(sprintf(ksesPost(__(`Comments are closed, but you can leave a trackback: <a class="trackback-link" href="%s" title="Trackback URL for your post" rel="trackback">Trackback URL</a>.`)), escURL(get("get_trackback_url").String())))
		case open:
			w(ksesPost(__(`Trackbacks are closed, but you can <a class="comment-link" href="#respond" title="Post a comment">post a comment</a>.`)))
		default:
			w(escHTML__("Both comments and trackbacks are currently closed."))
		}
		echo("edit_post_link", S(__("Edit")), S(` <span class="edit-link">`), S("</span>"))
		w("\t\t    </footer><!-- .entry-meta -->\n\t\t    ")
		do("ascent_entry_footer_after")
		w("\n\t\t    ")
		do("ascent_entry_bottom")
		w("\n\t\t</article><!-- #post-## -->\n\n\t\t")
		do("ascent_entry_after")
		w("\n\t\t")
		maybeComments()
		w("\n\t")
	})
	w("\n\t")
	do("ascent_content_while_after")
	w("\n\n    </div>\n    \n    <div class=\"col-sm-12 col-md-3\">\n        ")
	getSidebar("")
	w("    </div>\n</div>\n")
	getFooter()
}

// linkPages is the theme's wp_link_pages() call.
func linkPages() {
	echo("wp_link_pages", Map("before", `<div class="page-links">`+__("Pages:"), "after", "</div>"))
}

// postMeta is the date and comment count of a post, in the whitespace
// of content.php or content-single.php.
func postMeta(ws [4]string) {
	w("\t        <div class=\"post-meta-info col-sm-12 col-md-2\">\n\n\t        \t")
	do("ascent_entry_meta_before")
	w(ws[0], "<time class=\"entry-time updated\" itemprop=\"datePublished\" datetime=\"")
	theTime("c")
	w("\"><i class=\"far fa-clock nt-mobile\"></i> ")
	theTime("M")
	w("<strong>")
	theTime("d")
	w("</strong></time>", ws[1], "<span class=\"comments_count clearfix entry-comments-link\"><i class=\"fas fa-comment-dots nt-mobile\"></i>  ")
	echo("comments_popup_link", S("0"), S("1"), S("%"))
	w(ws[2])
	do("ascent_entry_meta_after")
	w(ws[3])
}

// theTime is the_time( $format ).
func theTime(format string) {
	w(applyFilters("the_time", get("get_the_time", S(format)), S(format)).String())
}

// featured is the linked featured image of content.php and content-single.php.
func featured() {
	w("\t\t\t\t")
	if !is("has_post_thumbnail", get("get_the_ID")) {
		return
	}
	w("\t\t\t\t    ")
	full := get("wp_get_attachment_url", get("get_post_thumbnail_id")).String()
	w("\t\t\t\t    ")
	if get("get_the_post_thumbnail").String() != "" {
		w("\t\t\t\t\t\t<figure>\n\t\t\t\t\t\t    <a class=\"swipebox\" href=\"", escURL(full), "\" title=\"")
		echo("the_title_attribute")
		w("\">\n\t\t\t\t\t\t\t")
		echo("the_post_thumbnail", S("ascent-blog-page"))
		w("\t\t\t\t\t\t    </a>\n\t\t\t\t\t\t</figure>\n\t\t\t\t    ")
	}
	w("\t\t\t\t")
}

// termsMeta is the categories and tags of a post, in the whitespace of
// content.php or content-single.php.
func termsMeta(ws [9]string) {
	w(ws[0])
	categories := get("get_the_category_list", S(__(", "))).String()
	w(ws[1])
	tags := get("get_the_tag_list", S(""), S(__(", "))).String()
	w(ws[2])
	cats := Truthy(S(categories)) && categorizedBlog()
	if cats || Truthy(S(tags)) {
		w(ws[3])
		if cats {
			w(ws[4], sprintf(ksesPost(__(`<i class="fas fa-folder"></i> %1$s`)), categories), ws[5])
		}
		w(ws[6])
		if Truthy(S(tags)) {
			w(ws[7], sprintf(ksesPost(__(`<i class="fas fa-tags"></i> %1$s`)), tags), ws[5])
		}
		w(ws[8])
	}
	w("\t\t\t\t")
}

// columnClass is the post content's column: narrower beside a post's meta.
func columnClass(post bool) string {
	if post {
		return "col-sm-12 col-md-10"
	}
	return "col-sm-12 col-md-12"
}

func content() {
	w("\n\n<article itemtype=\"https://schema.org/CreativeWork\" itemscope=\"itemscope\" id=\"post-", get("get_the_ID").String(), "\" ")
	echo("post_class")
	w(">\n  ")
	post := get("get_post_type").Is("post")
	w("    \t\n\t")
	do("ascent_entry_top")
	w("\n    <div class=\"row\">\n\t    ")
	if post {
		postMeta([4]string{"\n\t    \t    <div class=\"entry-meta\">\n    \t\t      \t", "\n\t    \t        ",
			"</span>\n\t    \t    </div><!-- .entry-meta -->\n\n\t        \t", "\n\t      </div><!--.post-meta-info-->\n\t    "})
	}
	w("\n\n\t\t<div class=\"post-content-wrap ", escAttr(columnClass(post)), "\">\n\n\t\t\t")
	do("ascent_entry_header_before")
	w("\n\t\t    <header class=\"page-header\">\n\t\t\t\t<h1 class=\"entry-title\" itemprop=\"headline\"><a href=\"")
	echo("the_permalink")
	w("\" rel=\"bookmark\">")
	echo("the_title")
	w("</a></h1>\n\t\t\t\t<span class=\"entry-author\" itemtype=\"https://schema.org/Person\" itemprop=\"author\">\n\t\t\t\t    ", escHTML__("Posted by"), "\t\t\t\t    <span class=\"author vcard entry-author-link\">\n\t\t\t\t\t")
	echo("the_author_posts_link")
	w("\t\t\t\t    </span>\n\t\t\t\t</span>\n\t\t    </header><!-- .entry-header -->\n\n\t\t    ")
	do("ascent_entry_header_after")
	w("\n\t\t\t")
	readMore := func() {
		w("<a class=\"read-more\" href=\"")
		echo("the_permalink")
		w("\">", escHTML__("Read More &rarr;"), "</a>\n")
	}
	if is("is_search") || is("is_archive") {
		w("\t\t\t    <div class=\"entry-summary\" itemprop=\"text\">\n\n\t\t    \t")
		do("ascent_entry_content_before")
		w("\n\t\t\t\t")
		echo("the_excerpt")
		w("\n\t\t\t\t")
		do("ascent_entry_content_before")
		w("\n\t\t\t\t")
		readMore()
		w("\t\t\t    </div><!-- .entry-summary -->\n\n\t\t\t")
	} else {
		w("\n\t\t\t    <div class=\"entry-content\">\n\t\t\t\t")
		featured()
		w("\n\t\t\t\t")
		do("ascent_entry_content_before")
		w("\n\t\t\t\t")
		echo("the_excerpt")
		w("\n\t\t\t\t")
		do("ascent_entry_content_before")
		w("\n\t\t\t\t")
		linkPages()
		w("\t\t\t\t")
		readMore()
		w("\n\t\t\t    </div><!-- .entry-content -->\n\t\t\t")
	}
	w("\n\t\t\t")
	do("ascent_entry_footer_before")
	w("\n\t\t    <footer class=\"footer-meta\">\n\t\t\t\t")
	if post {
		termsMeta([9]string{"\n\t\t\t\t    ", "\t\t\t\t    ", "\n\t\t\t\t    ", "\t\t\t\t\t\t<div class=\"cat-tag-meta-wrap\">\n\t\t\t\t\t\t    ",
			"\t\t\t\t\t\t\t<span class=\"cats-meta\">", "</span>\n\t\t\t\t\t\t    ", "\t\t\t\t\t\t    ", "\t\t\t\t\t\t\t<span class=\"tags-meta\">",
			"\t\t\t\t\t\t</div>\n\t\t\t\t    "})
	}
	w("\t\t    </footer><!-- .entry-meta -->\n\n\t\t    ")
	do("ascent_entry_footer_after")
	w("\n\t\t</div><!--.post-content-wrap-->\n\n    </div><!--.row-->\n\n    ")
	do("ascent_entry_bottom")
	w("\n</article><!-- #post-## -->\n")
}

func contentSingle() {
	w("\n\n<article itemtype=\"https://schema.org/CreativeWork\" id=\"post-", get("get_the_ID").String(), "\" ")
	echo("post_class")
	w(">\n  ")
	post := get("get_post_type").Is("post")
	w("\n  \t")
	do("ascent_entry_top")
	w("\n    <div class=\"row\">\n\t    ")
	if post {
		postMeta([4]string{"\n\t      \t\t<div class=\"entry-meta\">\n\t      \t\t    ", "\n\t      \t\t    ",
			"</span>\n\t      \t\t</div><!-- .entry-meta -->\n\n\t      \t\t", "\n\t        </div><!--.post-meta-info-->\n\t     "})
	}
	w("\n\t\t<div class=\"post-content-wrap ", escAttr(columnClass(post)), "\">\n\n\t\t\t")
	do("ascent_entry_header_before")
	w("\n\t\t    <header class=\"page-header\">\n\t\t\t\t<h1 class=\"entry-title\" itemprop=\"headline\">")
	echo("the_title")
	w("</h1>\n\t\t\t\t ")
	if post {
		w("\t\t\t\t    <span class=\"entry-author\" itemtype=\"https://schema.org/Person\" itemprop=\"author\">\n\t\t\t\t\t", escHTML__("Posted by"), "\t\t\t\t\t<span class=\"author vcard entry-author-link\">\n\t\t\t\t\t    ")
		echo("the_author_posts_link")
		w("\t\t\t\t\t</span>\n\t\t\t\t    </span>\n\t\t\t\t")
	}
	w("\t\t    </header><!-- .entry-header -->\n\n\t\t    ")
	do("ascent_entry_header_after")
	w("\n\n\t\t    <div class=\"entry-content\" itemprop=\"text\">\n\n\t\t\t\t")
	featured()
	w("\n\t\t\t\t")
	do("ascent_entry_content_before")
	w("\n\t\t\t\t")
	echo("the_content")
	w("\n\t\t\t\t")
	do("ascent_entry_content_after")
	w("\n\t\t\t\t")
	linkPages()
	w("\n\t\t    </div><!-- .entry-content -->\n\n\t\t    ")
	do("ascent_entry_footer_before")
	w("\n\t\t    <footer class=\"footer-meta\">\n\n\t\t\t\t")
	if post {
		termsMeta([9]string{"\t\t\t\t    ", "\t\t\t\t    ", "\n\t\t\t\t    ", "\n\t\t\t\t\t    <div class=\"cat-tag-meta-wrap\">\n\t\t\t\t\t\t\t",
			"\t\t\t\t\t\t\t    <span class=\"cats-meta\">", "</span>\n\t\t\t\t\t\t\t", "\t\t\t\t\t\t\t", "\t\t\t\t\t\t\t    <span class=\"tags-meta\">",
			"\t\t\t\t\t    </div>\n\t\t\t\t    "})
	}
	w("\n\t\t    </footer><!-- .entry-meta -->\n\n\t\t    ")
	do("ascent_entry_footer_after")
	w("\n\t\t</div><!--.post-content-wrap-->\n    </div><!--.row-->\n\n    ")
	do("ascent_entry_bottom")
	w("\n</article><!-- #post-## -->\n")
}

func contentPage() {
	w("\n<article itemtype=\"https://schema.org/CreativeWork\" itemscope=\"itemscope\" id=\"post-", get("get_the_ID").String(), "\" ")
	echo("post_class")
	w(">\n\n\t")
	do("ascent_entry_top")
	w("\n\t<header class=\"page-header\">\n\t\t")
	do("ascent_entry_header_before")
	w("\n\t\t<h1 class=\"entry-title\" itemprop=\"headline\">")
	echo("the_title")
	w("</h1>\n\n\t\t")
	do("ascent_entry_header_after")
	w("\t</header><!-- .entry-header -->\n\n\t<div class=\"entry-content\" itemprop=\"text\">\n\t\t")
	do("ascent_entry_content_before")
	w("\n\t\t")
	echo("the_content")
	w("\t\t\n\t\t")
	do("ascent_entry_content_after")
	w("\n\t\t")
	linkPages()
	w("\n\t</div><!-- .entry-content -->\n\n\t")
	do("ascent_entry_footer_before")
	w("\n\t\t")
	echo("edit_post_link", S(__("Edit")), S(`<footer class="entry-meta"><span class="edit-link">`), S("</span></footer>"))
	w("\t\t\n\t")
	do("ascent_entry_footer_after")
	w("\n\n\t")
	do("ascent_entry_bottom")
	w("\n</article><!-- #post-## -->\n")
}

// categorizedBlog is ascent_categorized_blog(), counted on each request
// instead of kept in a transient.
func categorizedBlog() bool {
	return once("categorized", func() V { return B(get("get_categories", Map("hide_empty", 1)).Len() != 1) }).I != 0
}
