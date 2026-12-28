// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// The content area's top level templates: index.php, singular.php,
// page.php, search.php, image.php, comments.php and templates/landing.php.

// bContentOpen prints the wrappers every content template opens with, up to
// ocean_before_content_inner; content is the #content div's class.
func bContentOpen(nl, content string) {
	w(nl + "\t")
	do("ocean_before_content_wrap")
	w(nl + "\t<div id=\"content-wrap\" class=\"container clr\">" + nl + nl + "\t\t")
	do("ocean_before_primary")
	w(nl + "\t\t<div id=\"primary\" class=\"content-area clr\">" + nl + nl + "\t\t\t")
	do("ocean_before_content")
	w(nl + "\t\t\t<div id=\"content\" class=\"" + content + "\">" + nl + nl + "\t\t\t\t")
}

// bContentClose prints the wrappers from ocean_after_content_inner on.
func bContentClose(nl string) {
	do("ocean_after_content_inner")
	w(nl + "\t\t\t</div><!-- #content -->" + nl + nl + "\t\t\t")
	do("ocean_after_content")
	w(nl + "\t\t</div><!-- #primary -->" + nl + nl + "\t\t")
	do("ocean_after_primary")
	w(nl + "\t</div><!-- #content-wrap -->" + nl + nl + "\t")
	do("ocean_after_content_wrap")
	w(nl)
}

func bTemplates() {
	template("image.php", func() {
		getHeader()
		bContentOpen("\n", "site-content")
		do("ocean_before_content_inner")
		w("\n\t\t\t\t")
		bLoop(func() {
			w("\n\t\t\t\t\t<article ")
			echo("post_class", S("image-attachment"))
			w(">\n\t\t\t\t\t\t<p>")
			w(get("wp_get_attachment_image", I(bID()), S("full")).String())
			w("</p>\n\t\t\t\t\t\t<div class=\"entry clr\">\n\t\t\t\t\t\t\t")
			echo("the_content")
			w("\t\t\t\t\t\t\t")
			if is("comments_open") || !get("get_comments_number").Is("0") {
				bCommentsTemplate()
			}
			w("\t\t\t\t\t\t</div><!-- .entry -->\n\t\t\t\t\t</article><!-- #post -->\n\n\t\t\t\t")
		})
		w("\n\t\t\t\t")
		bContentClose("\n")
		getFooter()
	})

	template("index.php", func() {
		getHeader()
		bContentOpen("\n", "site-content clr")
		do("ocean_before_content_inner")
		w("\n\t\t\t\t")
		if site.h.HavePosts() {
			// Easy Digital Downloads' archives are left out.
			w("\t\t\t\t\t\t<div id=\"blog-entries\" class=\"")
			oceanwpBlogWrapClasses()
			w("\">\n\n\t\t\t\t\t\t\t")
			count := int64(0)
			bSetCount(count)
			w("\n\t\t\t\t\t\t\t")
			bLoop(func() {
				w("\n\t\t\t\t\t\t\t\t")
				count++
				bSetCount(count)
				w("\n\t\t\t\t\t\t\t\t")
				templatePart("partials/entry/layout", bPostType().String())
				w("\n\t\t\t\t\t\t\t\t")
				if Same(oceanwpBlogEntryColumns(), I(count)) {
					count = 0
					bSetCount(count)
				}
				w("\n\t\t\t\t\t\t\t")
			})
			w("\n\t\t\t\t\t\t</div><!-- #blog-entries -->\n\n\t\t\t\t\t\t\t")
			oceanwpBlogPagination()
			w("\n\t\t\t\t\t")
		} else {
			w("\n\t\t\t\t\t\t")
			templatePart("partials/none", "")
			w("\n\t\t\t\t\t")
		}
		w("\n\t\t\t\t")
		bContentClose("\n")
		getFooter()
	})

	template("page.php", func() {
		getHeader()
		bContentOpen("\n", "site-content clr")
		do("ocean_before_content_inner")
		w("\n\t\t\t\t")
		bLoop(func() { templatePart("partials/page/layout", "") })
		w("\n\t\t\t\t")
		bContentClose("\n")
		getFooter()
	})

	template("search.php", func() {
		const nl = "\r\n"
		getHeader()
		bContentOpen(nl, "site-content clr")
		if logo := mod("ocean_search_logo", nil); !Empty(logo) {
			w("\t\t\t\t\t<img class=\"logo-search\" src=\"")
			w(escURL(logo.String()))
			w("\" alt=\"")
			w(escHTML__("Search Logo"))
			w("\" title=\"")
			w(escHTML__("Search Logo"))
			w("\" />\r\n\t\t\t\t")
		}
		w("\r\n\t\t\t\t")
		do("ocean_before_content_inner")
		w("\r\n\t\t\t\t")
		if site.h.HavePosts() {
			w("\r\n\t\t\t\t\t\t")
			bLoop(func() {
				w("\r\n\t\t\t\t\t\t\t")
				templatePart("partials/search/layout", "")
				w("\r\n\t\t\t\t\t\t")
			})
			w("\r\n\t\t\t\t\t")
			w(oceanwpPagination(none))
			w("\r\n\t\t\t\t")
		} else {
			w("\r\n\t\t\t\t\t")
			templatePart("partials/none", "")
			w("\r\n\t\t\t\t")
		}
		w("\r\n\t\t\t\t")
		bContentClose(nl)
		getFooter()
	})

	template("singular.php", func() {
		getHeader()
		bContentOpen("\n", "site-content clr")
		do("ocean_before_content_inner")
		w("\n\t\t\t\t")
		bLoop(func() {
			// Downloads and the library post types are left out.
			if is("is_singular", S("page")) {
				templatePart("partials/page/layout", "")
			} else {
				templatePart("partials/single/layout", bPostType().String())
			}
		})
		w("\n\t\t\t\t")
		bContentClose("\n")
		getFooter()
	})

	template("templates/landing.php", func() {
		w("\n<!DOCTYPE html>\n<html class=\"")
		w(escAttr(oceanwpHtmlClasses()))
		w("\" ")
		echo("language_attributes")
		w(">\n\t<head>\n\t\t<meta charset=\"")
		echo("bloginfo", S("charset"))
		w("\">\n\t\t<link rel=\"profile\" href=\"http://gmpg.org/xfn/11\">\n\n\t\t")
		echo("wp_head")
		w("\t</head>\n\n\t<!-- Begin Body -->\n\t<body ")
		echo("body_class")
		w(" ")
		oceanwpSchemaMarkup("html")
		w(">\n\n\t\t")
		echo("wp_body_open")
		w("\n\t\t")
		do("ocean_before_outer_wrap")
		w("\n\t\t<div id=\"outer-wrap\" class=\"site clr\">\n\n\t\t<a class=\"skip-link screen-reader-text\" href=\"#main\">")
		w(EscHTML(oceanwpThemeStrings("owp-string-header-skip-link")))
		w("</a>\n\n\t\t\t")
		do("ocean_before_wrap")
		w("\n\t\t\t<div id=\"wrap\" class=\"clr\">\n\n\t\t\t\t")
		do("ocean_before_main")
		w("\n\t\t\t\t<main id=\"main\" class=\"site-main clr\"")
		oceanwpSchemaMarkup("main")
		w(" role=\"main\">\n\n\t\t\t\t\t")
		do("ocean_before_content_wrap")
		w("\n\t\t\t\t\t<div id=\"content-wrap\" class=\"container clr\">\n\n\t\t\t\t\t\t")
		do("ocean_before_primary")
		w("\n\t\t\t\t\t\t<section id=\"primary\" class=\"content-area clr\">\n\n\t\t\t\t\t\t\t")
		do("ocean_before_content")
		w("\n\t\t\t\t\t\t\t<div id=\"content\" class=\"site-content clr\">\n\n\t\t\t\t\t\t\t\t")
		do("ocean_before_content_inner")
		w("\n\t\t\t\t\t\t\t\t")
		bLoop(func() {
			w("\n\t\t\t\t\t\t\t\t\t<div class=\"entry-content entry clr\">\n\t\t\t\t\t\t\t\t\t\t")
			echo("the_content")
			w("\t\t\t\t\t\t\t\t\t</div><!-- .entry-content -->\n\n\t\t\t\t\t\t\t\t")
		})
		w("\n\t\t\t\t\t\t\t\t")
		do("ocean_after_content_inner")
		w("\n\t\t\t\t\t\t\t</div><!-- #content -->\n\n\t\t\t\t\t\t\t")
		do("ocean_after_content")
		w("\n\t\t\t\t\t\t</section><!-- #primary -->\n\n\t\t\t\t\t\t")
		do("ocean_after_primary")
		w("\n\t\t\t\t\t</div><!-- #content-wrap -->\n\n\t\t\t\t\t")
		do("ocean_after_content_wrap")
		w("\n\t\t\t\t</main><!-- #main-content -->\n\n\t\t\t\t")
		do("ocean_after_main")
		w("\n\t\t\t</div><!-- #wrap -->\n\n\t\t\t")
		do("ocean_after_wrap")
		w("\n\t\t</div><!-- .outer-wrap -->\n\n\t\t")
		do("ocean_after_outer_wrap")
		w("\n\t\t")
		echo("wp_footer")
		w("\n\t</body>\n</html>\n")
	})

	template("comments.php", bComments)
}

// bComments is comments.php. wp_list_comments() gets PHP's arguments but
// its callback: the host prints the comments as oceanwpComment does.
func bComments() {
	if is("post_password_required") {
		return
	}
	number := get("get_comments_number")
	classes := "comments-area clr"
	if !Same(number, I(0)) {
		classes += " has-comments"
	}
	if !is("comments_open") && number.Num().Float() < 1 {
		return
	}
	if oceanwpPostLayout() == "full-screen" {
		classes += " container"
	}
	position := applyFilters("ocean_comment_form_position", mod("ocean_comment_form_position", nil))
	position = bOr(position, "after")
	visible := oceanwpIsAccessibilityFeatureEnabled("ocean_display_comment_form_label", none)
	labelClass := "screen-reader-text"
	if visible {
		labelClass = "comment-form-visible-label"
	}
	labelText := escHTML__("Comment")
	placeholder := ""
	if visible {
		labelText += " <span class=\"required\">*</span>"
	} else {
		placeholder = escAttr(oceanwpThemeStrings("owp-string-comment-placeholder"))
	}
	field := "<div class=\"comment-textarea\">" +
		"<label for=\"comment\" class=\"" + escAttr(labelClass) + "\">" + labelText + "</label>" +
		"<textarea name=\"comment\" id=\"comment\" cols=\"39\" rows=\"4\" tabindex=\"0\" class=\"textarea-comment\" required aria-required=\"true\""
	if placeholder != "" {
		field += " placeholder=\"" + placeholder + "\""
	}
	field += "></textarea></div>"
	permalink := get("get_permalink")
	user := get("wp_get_current_user")
	identity := user.At("data", "display_name").String()
	args := Map(
		"must_log_in", "<p class=\"must-log-in\">"+sprintf(escHTML__("You must be %1$slogged in%2$s to post a comment."),
			"<a href=\""+get("wp_login_url", applyFilters("the_permalink", permalink)).String()+"\">", "</a>")+"</p>",
		"logged_in_as", "<p class=\"logged-in-as\">"+escHTML__("Logged in as")+" <a href=\""+get("admin_url", S("profile.php")).String()+"\">"+identity+
			"</a>.<span class=\"screen-reader-text\">"+EscHTML(oceanwpThemeStrings("owp-string-comment-profile-edit"))+
			"</span> <a href=\""+get("wp_logout_url", permalink).String()+"\" aria-label=\""+escAttr(oceanwpThemeStrings("owp-string-comment-logout-text"))+
			"\">"+escHTML__("Log out &raquo;")+"</a></p>",
		"comment_notes_before", false,
		"comment_notes_after", false,
		"comment_field", field,
		"id_submit", "comment-submit",
		"label_submit", EscHTML(oceanwpThemeStrings("owp-string-comment-post-button")),
	)
	w("\n<section id=\"comments\" class=\"")
	w(escAttr(classes))
	w("\" aria-label=\"")
	w(escAttr(x("Comments", "Aria label for the comments section")))
	w("\">\n\n\t")
	if position.Is("before") {
		echo("comment_form", args)
	}
	w("\n\t")
	if is("have_comments") {
		w("\n\t\t")
		count := bNumberFormatI18n(number.Int())
		title := ""
		if count == "1" {
			title = escHTML__("This Post Has One Comment")
		} else {
			title = sprintf(escHTML__("This Post Has %s Comments"), count)
		}
		title = applyFilters("ocean_comments_title", S(title)).String()
		w("\n\t\t<h3 class=\"theme-heading comments-title\">\n\t\t\t<span class=\"text\">")
		w(EscHTML(title))
		w("</span>\n\t\t</h3>\n\n\t\t<ol class=\"comment-list\">\n\t\t\t")
		echo("wp_list_comments", Map("style", "ol", "format", "html5"))
		w("\t\t</ol><!-- .comment-list -->\n\n\t\t")
		// the_comments_navigation() exists in every supported WordPress.
		prev, next := bAngles()
		echo("the_comments_navigation", Map(
			"prev_text", prev+"<span class=\"screen-reader-text\">"+escHTML__("Previous comment")+"</span>"+escHTML__("Previous"),
			"next_text", escHTML__("Next")+next+"</i><span class=\"screen-reader-text\">"+escHTML__("Next comment")+"</span>",
		))
		w("\n\t\t")
		if !is("comments_open") && Truthy(number) {
			w("\t\t\t<p class=\"no-comments\">")
			w(escHTML__("Comments are closed."))
			w("</p>\n\t\t")
		}
		w("\n\t")
	}
	w("\n\t")
	if position.Is("after") {
		echo("comment_form", args)
	}
	w("\n</section><!-- #comments -->\n")
}
