// SPDX-License-Identifier: AGPL-3.0-or-later

package insp

import "strings"

// try prints a template tag with Inspiro's arguments, or, where the host
// does not serve them, as WordPress prints it without.
func try(name string, args ...V) {
	n := len(site.Unserved)
	out := tag(name, args...)
	if len(site.Unserved) > n && len(args) > 0 {
		out = tag(name)
	}
	w(out)
}

func theID() string { return itoa(get("get_the_ID").Int()) }

const readMore = `Read more<span class="screen-reader-text"> "%s"</span>`

func content() { try("the_content", S(sprintf(__(readMore), get("get_the_title").String()))) }

func linkPages(numbered bool) {
	args := Map("before", S(`<div class="page-links">`+__("Pages:")), "after", S(`</div>`))
	if numbered {
		args.Set("link_before", S(`<span class="page-number">`))
		args.Set("link_after", S(`</span>`))
	}
	try("wp_link_pages", args)
}

func singlePostTitle() {
	n := len(site.Unserved)
	out := tag("single_post_title")
	if len(site.Unserved) > n {
		out = EscHTML(ctx("get_post_field", S("post_title"), get("get_queried_object_id")).String())
	}
	w(out)
}

func pagination() { echo("the_posts_pagination", Map("prev_next", B(false))) }

func blogSidebar() bool {
	return is("is_single") && ModIs("layout_single_post", "side-right") && is("is_active_sidebar", S("blog-sidebar"))
}

func asideBlog(tail string) {
	w("\n\t\t<aside id=\"secondary\" class=\"widget-area\" role=\"complementary\">\n\t\t\t")
	echo("dynamic_sidebar", S("blog-sidebar"))
	w("\t\t</aside>\n\n", tail)
}

// mediaIn is get_media_embedded_in_content( $content, $types ): what
// #<(video|...)[^<]*?(?:>[\s\S]*?</\1>|\s*/>)# matches, in order.
func mediaIn(content string, types ...string) []string {
	var found []string
	for at := 0; at < len(content); at++ {
		if content[at] != '<' {
			continue
		}
		for _, t := range types {
			if !strings.HasPrefix(content[at+1:], t) {
				continue
			}
			if end := mediaEnd(content, at+1+len(t), t); end > 0 {
				found = append(found, content[at:end])
				at = end - 1
			}
			break
		}
	}
	return found
}

// mediaEnd is where the shortest match of a media tag ends, -1 for none.
func mediaEnd(s string, p int, tag string) int {
	for ; p <= len(s); p++ {
		if p < len(s) && s[p] == '>' {
			if k := strings.Index(s[p+1:], "</"+tag+">"); k >= 0 {
				return p + 1 + k + len(tag) + 3
			}
		}
		q := p
		for q < len(s) && strings.IndexByte(" \t\n\r\f\v", s[q]) >= 0 {
			q++
		}
		if strings.HasPrefix(s[q:], "/>") {
			return q + 2
		}
		if p == len(s) || s[p] == '<' {
			return -1
		}
	}
	return -1
}

// formatEntry is content-audio.php, content-video.php and content-gallery.php.
func formatEntry(kind string) {
	w("\n<article id=\"post-", theID(), "\" ")
	echo("post_class")
	w(">\n\n\t")
	templatePart("template-parts/post/article/header", "")
	var media []string
	gallery := V{}
	if kind == "gallery" {
		w("\n\t<div class=\"entry-content\">\n\n\t\t")
		gallery = get("get_post_gallery")
	} else {
		w("\n\t")
		text := tag("the_content")
		if !strings.Contains(text, "wp-playlist-script") {
			if kind == "audio" {
				media = mediaIn(text, "audio")
			} else {
				media = mediaIn(text, "video", "object", "embed", "iframe")
			}
		}
		w("\n\t<div class=\"entry-content\">\n\n\t\t")
	}
	single := is("is_single")
	if !single {
		for _, m := range media {
			w(`<div class="entry-`, kind, `">`, ctx("wp_kses_post", S(m)).String(), `</div>`)
			if kind == "audio" {
				w(`<!-- .entry-audio -->`)
			}
		}
		if Truthy(gallery) {
			w(`<div class="entry-gallery">`, ctx("wp_kses_post", gallery).String(), `</div>`)
		}
	}
	if single || (kind != "gallery" && len(media) == 0) || (kind == "gallery" && !Truthy(gallery)) {
		content()
		linkPages(true)
	}
	w("\n\t</div><!-- .entry-content -->\n\n\t")
	if blogSidebar() {
		asideBlog("\t")
	}
	w("\n\t")
	if single {
		entryFooter()
	}
	w("\n</article><!-- #post-", theID(), " -->\n")
}

// postLoop is the loop of index.php and archive.php.
func postLoop(pad string) {
	if !site.h.HavePosts() {
		templatePart("template-parts/post/content", "none")
		return
	}
	grid := Mod("blog_layout").Is("grid")
	if grid {
		w(`<div class="`, EscHTML(gridClasses()), `">`)
	}
	w(pad)
	for site.h.HavePosts() {
		site.h.ThePost()
		templatePart("template-parts/post/content", postFormat())
	}
	if grid {
		w(`</div>`)
	}
	pagination()
}

func coverImage(size string) {
	w(`<div class="entry-cover-image `, Mod("cover-size").String(), `">`, `<div class="single-featured-image-header">`,
		get("get_the_post_thumbnail", none, S(size)).String(), `</div><!-- .single-featured-image-header -->`)
}

func thumbnailLink(size V) {
	w("\t<div class=\"post-thumbnail\">\n\t\t<a href=\"")
	echo("the_permalink")
	w("\">\n\t\t\t")
	echo("the_post_thumbnail", size)
	w("\t\t</a>\n\t</div><!-- .post-thumbnail -->\n")
}

func hasThumbnail() bool { return get("get_the_post_thumbnail").String() != "" }

func init() {
	template("header.php", func() {
		w("<!DOCTYPE html>\n<html ")
		echo("language_attributes")
		w(" class=\"no-js\">\n<head>\n\t<meta charset=\"")
		echo("bloginfo", S("charset"))
		w("\" />\n\t<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" />\n\t")
		echo("wp_head")
		w("\n</head>\n\n<body ")
		echo("body_class")
		w(">\n")
		echo("wp_body_open")
		do("inspiro_after_body_open")
		w("<div id=\"page\" class=\"site\">\n\t<a class=\"skip-link screen-reader-text\" href=\"#content\">", EscHTML(__("Skip to content")), "</a>\n\n\t")
		do("inspiro_before_header")
		w("\n\t\t\t\t<header id=\"masthead\" class=\"site-header\" role=\"banner\">\n\t\t\t")
		do("inspiro_masthead_start")
		w("\t\t\t")
		templatePart("template-parts/navigation/navigation", "primary")
		w("\t\t</header><!-- #masthead -->\n\t\n    \n\t")
		if !is("is_page_template", S("page-templates/homepage-no-hero.php")) && !is("is_paged") && On("hero_enable") {
			switch {
			case is("is_front_page") && is("is_home"), is("is_front_page"), is("is_page") && frontpage(),
				is("is_page_template", S("page-templates/homepage-builder-bb.php")):
				templatePart("template-parts/header/header", "image")
			}
		}
		w("\n\t<div class=\"site-content-contain\">\n\t\t<div id=\"content\" class=\"site-content\">\n")
	})

	template("footer.php", func() {
		w("\n\t\t</div><!-- #content -->\n\n\t\t")
		do("inspiro_before_footer")
		w("\n\t\t\n\t\t\n\t\t\t")
		templatePart("template-parts/footer/footer", "instagram-widget")
		w("\n\t\t\t\t\t\t")
		if Truthy(themeMod("inspiro_footer_builder_enable", B(false))) {
			w("\t\t\t\t")
			renderFooter()
			w("\t\t\t")
		} else {
			w("\t\t\t\t<footer id=\"colophon\" ")
			footerClass()
			w(" role=\"contentinfo\">\n\t\t\t\t\t<div class=\"inner-wrap\">\n\t\t\t\t\t\t")
			templatePart("template-parts/footer/footer", "widgets")
			templatePart("template-parts/footer/site", "info")
			w("\t\t\t\t\t</div><!-- .inner-wrap -->\n\t\t\t\t</footer><!-- #colophon -->\n\t\t\t")
		}
		w("\n\t\t")
		w("\t</div><!-- .site-content-contain -->\n</div><!-- #page -->\n")
		echo("wp_footer")
		w("\n</body>\n</html>\n")
	})

	template("index.php", func() {
		header()
		w("\n<div class=\"inner-wrap\">\n\t")
		useH1 := true
		if !(is("is_home") && !is("is_front_page")) {
			useH1 = !On("hero_enable")
		}
		w("\n\t")
		if is("is_home") && !is("is_front_page") {
			w("\t\t<header class=\"page-header\">\n\t\t\t")
			if useH1 {
				w("\t\t\t\t<h1 class=\"page-title\">")
				singlePostTitle()
				w("</h1>\n\t\t\t")
			} else {
				w("\t\t\t\t<h2 class=\"page-title\">")
				singlePostTitle()
				w("</h2>\n\t\t\t")
			}
			w("\t\t</header>\n\t")
		} else {
			w("\t<header class=\"page-header\">\n\t\t")
			if useH1 {
				w("\t\t\t<h1 class=\"page-title\">", EscHTML(__("Latest Posts")), "</h1>\n\t\t")
			} else {
				w("\t\t\t<h2 class=\"page-title\">", EscHTML(__("Latest Posts")), "</h2>\n\t\t")
			}
			w("\t</header>\n\t")
		}
		w("\n\t<div id=\"primary\" class=\"content-area\">\n\t\t<main id=\"main\" class=\"site-main\" role=\"main\">\n\n\t\t\t")
		postLoop("")
		w("\n\t\t</main><!-- #main -->\n\t</div><!-- #primary -->\n\n\t")
		if ModIs("layout_blog_page", "side-right") && is("is_active_sidebar", S("blog-sidebar")) {
			w("\t\t<aside id=\"secondary\" class=\"widget-area\" role=\"complementary\">\n\t\t\t")
			echo("dynamic_sidebar", S("blog-sidebar"))
			w("\t\t</aside>\n\t")
		}
		w("\n</div><!-- .inner-wrap -->\n\n")
		footer()
	})

	template("single.php", func() {
		header()
		w("\n<main id=\"main\" class=\"site-main container-fluid\" role=\"main\">\n\n\t")
		for site.h.HavePosts() {
			site.h.ThePost()
			templatePart("template-parts/post/content", postFormat())
			if is("comments_open") || get("get_comments_number").Int() != 0 {
				commentsTemplate()
			}
			previousCover()
		}
		w("\n</main><!-- #main -->\n\n")
		footer()
	})

	template("page.php", func() {
		header()
		without := is("is_page") && !frontpage() && (!is("has_post_thumbnail") || !pageFeaturedHeader(-1))
		w("\n")
		if without {
			w("\n<div class=\"inner-wrap\">\n\t<div id=\"primary\" class=\"content-area\">\n\n")
		}
		w("\n\t\t<main id=\"main\" class=\"site-main\" role=\"main\">\n\n\t\t\t")
		for site.h.HavePosts() {
			site.h.ThePost()
			templatePart("template-parts/page/content", "page")
			if is("comments_open") || get("get_comments_number").Int() != 0 {
				commentsTemplate()
			}
		}
		w("\n\t\t</main><!-- #main -->\n\n")
		if without {
			w("\n\t</div><!-- #primary -->\n</div><!-- .inner-wrap -->\n\n")
		}
		w("\n")
		footer()
	})

	template("archive.php", func() {
		header()
		w("\n<div class=\"inner-wrap\">\n\n\t")
		if site.h.HavePosts() {
			w("\t\t<header class=\"page-header\">\n\t\t\t")
			echo("the_archive_title", S(`<h1 class="page-title">`), S(`</h1>`))
			echo("the_archive_description", S(`<div class="taxonomy-description">`), S(`</div>`))
			w("\t\t</header><!-- .page-header -->\n\t")
		}
		w("\n\t<div id=\"primary\" class=\"content-area\">\n\t\t<main id=\"main\" class=\"site-main\" role=\"main\">\n\n\t\t")
		postLoop("\t\t\t")
		w("\n\t\t</main><!-- #main -->\n\t</div><!-- #primary -->\n\n</div><!-- .inner-wrap -->\n\n")
		footer()
	})

	template("search.php", func() {
		header()
		w("\n<div class=\"inner-wrap\">\n\n\t<header class=\"page-header\">\n\t\t")
		if site.h.HavePosts() {
			w("\t\t\t<h1 class=\"page-title\">\n\t\t\t")
			w(sprintf(EscHTML(__("Search Results for: %s")), "<span>"+get("get_search_query").String()+"</span>"))
			w("\t\t\t</h1>\n\t\t")
		} else {
			w("\t\t\t<h1 class=\"page-title\">", EscHTML(__("Nothing Found")), "</h1>\n\t\t")
		}
		w("\t</header><!-- .page-header -->\n\n\t<div id=\"primary\" class=\"content-area\">\n\t\t<main id=\"main\" class=\"site-main\" role=\"main\">\n\n\t\t")
		if site.h.HavePosts() {
			for site.h.HavePosts() {
				site.h.ThePost()
				templatePart("template-parts/post/content", "excerpt")
			}
			pagination()
		} else {
			w("\n\t\t\t<p>", EscHTML(__("Sorry, but nothing matched your search terms. Please try again with some different keywords.")), "</p>\n\t\t\t")
			searchForm()
		}
		w("\n\t\t</main><!-- #main -->\n\t</div><!-- #primary -->\n\n</div><!-- .inner-wrap -->\n\n")
		footer()
	})

	template("404.php", func() {
		header()
		w("\n<div class=\"inner-wrap\">\n\t<div id=\"primary\" class=\"content-area\">\n\t\t<main id=\"main\" class=\"site-main\" role=\"main\">\n\n\t\t\t<section class=\"error-404 not-found\">\n\t\t\t\t<header class=\"page-header\">\n\t\t\t\t\t<h1 class=\"page-title\">",
			EscHTML(__("Oops! That page can&rsquo;t be found.")), "</h1>\n\t\t\t\t</header><!-- .page-header -->\n\t\t\t\t<div class=\"page-content\">\n\t\t\t\t\t<p>",
			EscHTML(__("It looks like nothing was found at this location. Maybe try a search?")), "</p>\n\n\t\t\t\t\t")
		searchForm()
		w("\n\t\t\t\t</div><!-- .page-content -->\n\t\t\t</section><!-- .error-404 -->\n\t\t</main><!-- #main -->\n\t</div><!-- #primary -->\n</div><!-- .inner-wrap -->\n\n")
		footer()
	})

	template("sidebar.php", func() {
		w("\n<aside id=\"side-nav\" class=\"side-nav\" tabindex=\"-1\">\n\t<div class=\"side-nav__scrollable-container\">\n\t\t<div class=\"side-nav__wrap\">\n\t\t\t<div class=\"side-nav__close-button\">\n\t\t\t\t<button type=\"button\" class=\"navbar-toggle\">\n\t\t\t\t\t<span class=\"screen-reader-text\">",
			EscHTML(__("Toggle navigation")), "</span>\n\t\t\t\t\t<span class=\"icon-bar\"></span>\n\t\t\t\t\t<span class=\"icon-bar\"></span>\n\t\t\t\t\t<span class=\"icon-bar\"></span>\n\t\t\t\t</button>\n\t\t\t</div>\n\t\t\t")
		if is("has_nav_menu", S("primary")) {
			w("\t\t\t\t<nav class=\"mobile-menu-wrapper\" aria-label=\"", EscHTML(x("Mobile Menu", "menu")), "\" role=\"navigation\">\n\t\t\t\t\t")
			w(get("wp_nav_menu", Map("menu_class", S("nav navbar-nav"), "theme_location", S("primary"), "container", S(""),
				"items_wrap", S(`<ul id="%1$s" class="%2$s" data-label="`+EscHTML(__("Menu"))+`">%3$s</ul>`), "echo", B(false))).String())
			w("\t\t\t\t</nav>\n\t\t\t")
		}
		w("\t\t\t")
		if is("is_active_sidebar", S("sidebar")) {
			echo("dynamic_sidebar", S("sidebar"))
		}
		w("\t\t</div>\n\t</div>\n</aside>\n<div class=\"side-nav-overlay\"></div>\n\n")
	})

	template("searchform.php", func() {
		id := get("wp_unique_id", S("search-form-")).String()
		w("\n\n<form role=\"search\" method=\"get\" class=\"search-form\" action=\"", escURLValue(get("home_url", S("/")).String()), "\">\n\t<label for=\"", EscHTML(id),
			"\">\n\t\t<span class=\"screen-reader-text\">", EscHTML(x("Search for:", "label")), "</span>\n\t</label>\n\t<input type=\"search\" id=\"", EscHTML(id),
			"\" class=\"search-field\" placeholder=\"", EscHTML(x("Search &hellip;", "placeholder")), "\" value=\"", get("get_search_query").String(),
			"\" name=\"s\" />\n\t<button type=\"submit\" class=\"search-submit\">", svg("search"), "<span>", EscHTML(x("Search", "submit button")), "</span></button>\n</form>\n")
	})

	template("comments.php", func() {
		if is("post_password_required") {
			return
		}
		w("\n<div id=\"comments\">\n\n")
		if is("have_comments") {
			w("\n\t<h3>", commentsNumber(), "</h3>\n\n\t<ol class=\"commentlist\">\n\t\t")
			// Inspiro's inspiro_comment() callback; the host lists comments in core's markup without it.
			try("wp_list_comments", Map("callback", S("inspiro_comment")))
			w("\t</ol>\n\n\t")
			if get("get_comment_pages_count").Int() > 1 && Truthy(optionValue("page_comments")) {
				w("\t\t<div class=\"navigation\">\n\t\t\t")
				echo("paginate_comments_links", Map("prev_text", S(__(`<span class="meta-nav">&larr;</span> Older Comments`)),
					"next_text", S(__(`Newer Comments <span class="meta-nav">&rarr;</span>`))))
				w("\t\t</div><!-- .navigation -->\n\t")
			}
			w("\n\n\t")
		} else if !is("comments_open") {
			w("\t\t<p class=\"nocomments\">", EscHTML(__("Comments are closed.")), "</p>\n\t")
			w("\n")
		} else {
			w("\n")
		}
		w("\n")
		commentForm()
		w("\n</div><!-- #comments -->\n")
	})

	pageBuilder := func(head, open, mid, close, tail string, loop bool) func() {
		return func() {
			header()
			w(head)
			body := func() {
				w(open, theID(), mid)
				echo("the_content")
				w(close)
			}
			if loop {
				for site.h.HavePosts() {
					site.h.ThePost()
					body()
				}
			} else {
				body()
			}
			w(tail)
			footer()
		}
	}
	template("page-templates/full-width-builder-bb.php", func() {
		header()
		w("\n<main id=\"main\" class=\"site-main\" role=\"main\">\n\n\t")
		for site.h.HavePosts() {
			site.h.ThePost()
			w("\n\t\t<div class=\"builder-wrap full-width\">\n\n\t\t\t")
			templatePart("template-parts/page/content", "page")
			w("\n\t\t</div><!-- .full-width -->\n\n\t")
		}
		w("\n</main><!-- #main -->\n\n")
		footer()
	})
	fullWidth := pageBuilder("\n<main id=\"main\" class=\"site-main\" role=\"main\">\n\n\t",
		"\n\t\t<div class=\"builder-wrap full-width\">\n\n\t\t\t<article id=\"post-", "\">\n\n\t\t\t\t<div class=\"entry-content\">\n\t\t\t\t\t",
		"\t\t\t\t</div><!-- .entry-content -->\n\n\t\t\t</article><!-- #post-## -->\n\n\t\t</div><!-- .full-width -->\n\n\t", "\n</main><!-- #main -->\n\n", true)
	template("page-templates/full-width-no-title.php", fullWidth)
	template("page-templates/full-width-transparent.php", fullWidth)
	template("page-templates/homepage-builder-bb.php", pageBuilder(
		"\n<main id=\"content\" class=\"clearfix\" role=\"main\">\n\n\t<div class=\"builder-wrap full-width\">\n\n        ",
		"<article id=\"post-", "\">\n\n            <div class=\"entry-content\">\n                ",
		"            </div><!-- .entry-content -->\n\n        </article><!-- #post-## -->\n\n    ", "</div><!-- .full-width -->\n\n</main><!-- #content -->\n\n", false))
	template("page-templates/homepage-no-hero.php", pageBuilder("\n<main id=\"main\" class=\"site-main\" role=\"main\">\n\n    ",
		"\n        <div class=\"builder-wrap full-width\">\n\n            <article id=\"post-", "\">\n\n                <div class=\"entry-content\">\n                    ",
		"                </div><!-- .entry-content -->\n\n            </article><!-- #post-## -->\n\n        </div><!-- .full-width -->\n\n    ", "\n</main><!-- #main -->\n\n", true))
	template("page-templates/no-title.php", func() {
		header()
		w("\n<main id=\"main\" class=\"site-main\" role=\"main\">\n\n    ")
		for site.h.HavePosts() {
			site.h.ThePost()
			w("\n        <article id=\"post-", theID(), "\" ")
			echo("post_class")
			w(">\n\n            <div class=\"entry-content\">\n                ")
			echo("the_content")
			w("            </div><!-- .entry-content -->\n        </article><!-- #post-", theID(), " -->\n\n    ")
		}
		w("\n</main><!-- #main -->\n\n\n")
		footer()
	})

	template("template-parts/footer/footer-instagram-widget.php", func() {
		if !is("is_active_sidebar", S("footer_instagram_section")) {
			return
		}
		w("\n<section class=\"site-widgetized-section section-footer\">\n\t<div class=\"widgets clearfix\">\n\t\t")
		echo("dynamic_sidebar", S("footer_instagram_section"))
		w("\t</div>\n</section><!-- .site-widgetized-section -->\n\n")
	})

	template("template-parts/footer/footer-widgets.php", func() {
		columns := Mod("footer-widget-areas")
		if !Same(columns, I(0)) && Empty(columns) {
			columns = I(3)
		}
		if columns.Num().Float() <= 0 {
			return
		}
		w("\n")
		active := false
		for i := 1; i <= 4; i++ {
			active = active || is("is_active_sidebar", S("footer_"+itoa(int64(i))))
		}
		if !active {
			return
		}
		w("\n\t<aside class=\"footer-widgets widgets widget-columns-", itoa(columns.Int()), "\" role=\"complementary\" aria-label=\"", EscHTML(__("Footer")), "\">\n\n\t\t")
		for i := int64(0); i <= columns.Int(); i++ {
			if is("is_active_sidebar", S("footer_"+itoa(i))) {
				w("\t\t\t\t\t<div class=\"widget-column footer-widget-", itoa(i), "\">\n\t\t\t\t\t")
				echo("dynamic_sidebar", S("footer_"+itoa(i)))
				w("\t\t\t\t\t</div>\n\t\t\t\t")
			}
		}
		w("\n\t</aside><!-- .widget-area -->\n\n\t<div class=\"site-footer-separator\"></div>\n\n")
	})

	template("template-parts/footer/site-info.php", func() {
		text := copyrightSetting()
		w("\n<div class=\"site-info\">\n\t")
		echo("the_privacy_policy_link", S(""), S(`<span role="separator" aria-hidden="true"></span>`))
		w("\t<span class=\"copyright\">\n\t\t<span>\n\t\t\t")
		if text != "" && text != "0" {
			w("\t\t\t\t", copyrightText(text))
			w("\t\t\t")
		}
		w("\t\t</span>\n\t\t")
		templatePart("template-parts/footer/site-info", "theme-credit")
		w("\t</span>\n</div><!-- .site-info -->\n")
	})

	template("template-parts/footer/site-info-theme-credit.php", func() {
		w("<span>\n\t<a href=\"", escURLValue("https://www.wpzoom.com/themes/inspiro/?utm_source=inspiro-lite&utm_medium=theme&utm_campaign=inspiro-lite-footer"),
			"\" target=\"_blank\" rel=\"nofollow\">Inspiro Theme</a>\n\t", EscHTML(__("by")), "\t<a href=\"", escURLValue("https://www.wpzoom.com/"),
			"\" target=\"_blank\" rel=\"nofollow\">WPZOOM</a>\n</span>\n")
	})

	template("template-parts/header/header-button.php", func() {
		title, url := Mod("header_button_title"), Mod("header_button_url")
		target, display := "_self", "none"
		if On("header_button_link_open") {
			target = "_blank"
		}
		if !Empty(title) && !Empty(url) {
			display = "inline-block"
		}
		w("<div class=\"custom-header-button-wrapper\">\n\t\t<a class=\"custom-header-button button\" href=\"", escURLValue(url.String()), "\" target=\"", target,
			"\" rel=\"nofollow\" style=\"display: ", display, ";\">\n\t\t", EscHTML(title.String()), "\t</a>\n</div><!-- .custom-header-button -->\n")
	})

	template("template-parts/header/header-image.php", func() {
		w("<div class=\"custom-header\">\n\t")
		templatePart("template-parts/header/site", "branding")
		w("\n    \n\t<div class=\"custom-header-media")
		if !On("overlay_show") {
			w(" hide_overlay")
		}
		w("\">\n\t\t")
		echo("the_custom_header_markup")
		w("\t</div>\n\n\t")
		if frontpage() || (is("is_home") && is("is_front_page")) {
			w("\t<div id=\"scroll-to-content\" title=\"", EscHTML(__("Scroll down to content")), "\">\n\t\t<span class=\"screen-reader-text\">",
				EscHTML(__("Scroll down to content")), "</span>\n\t</div>\n\t")
		}
		w("</div><!-- .custom-header -->\n")
	})

	template("template-parts/header/search-form.php", func() {
		w("\n<form method=\"get\" id=\"searchform\" action=\"", escURLValue(get("home_url").String()), "/\">\n\t<label for=\"search-form-input\">\n\t\t<span class=\"screen-reader-text\">",
			EscHTML(__("Search for:")), "</span>\n\t\t<input type=\"search\" class=\"sb-search-input\" placeholder=\"", EscHTML(__("Type your keywords and hit Enter...")),
			"\" name=\"s\" id=\"search-form-input\" autocomplete=\"off\" />\n\t</label>\n\t<button class=\"sb-search-button-open\" aria-expanded=\"false\">\n\t\t<span class=\"sb-icon-search\">\n\t\t\t",
			svg("search"), "\t\t</span>\n\t</button>\n\t<button class=\"sb-search-button-close\" aria-expanded=\"false\">\n\t\t<span class=\"sb-icon-search\">\n\t\t\t",
			svg("cross"), "\t\t</span>\n\t</button>\n</form>\n")
	})

	template("template-parts/header/site-branding.php", func() {
		title, description, url := Mod("header_site_title"), Mod("header_site_description"), Mod("header_button_url")
		target := "_self"
		if On("header_button_link_open") {
			target = "_blank"
		}
		w("<div class=\"site-branding\">\n\t<div class=\"inner-wrap\">\n\t\t\n\t\t<div class=\"site-branding-text\">\n\t\t\t\n\t\t\t")
		if site.h.Can("editor") || site.h.Can("administrator") {
			link := ctx("admin_url", S("customize.php")).String() + "?autofocus[panel]=homepage_media_panel"
			w("\t\t\t\t<small class=\"edit-link\"><a href=\"", escURLValue(link), "\">", EscHTML(__("[Edit]")), "</a></small>\n\t\t\t")
		}
		w("\n\t\t\t")
		el := "p"
		if is("is_front_page") {
			el = "h1"
		}
		w("\t\t\t\t<", el, " class=\"site-title\"><a href=\"", escURLValue(url.String()), "\" target=\"", target, "\">", EscHTML(title.String()), "</a></", el, ">\n\t\t\t")
		w("\n\t\t\t")
		if Truthy(description) {
			w("\t\t\t\t<p class=\"site-description\">", EscHTML(description.String()), "</p>\n\t\t\t")
		}
		w("\t\t</div><!-- .site-branding-text -->\n\n\t\t")
		templatePart("template-parts/header/header", "button")
		w("\n\t</div><!-- .inner-wrap -->\n</div><!-- .site-branding -->\n")
	})

	template("template-parts/misc/back-to-top.php", func() {
		if !On("back_to_top_enable") {
			return
		}
		style := cssVars("--inspiro-btt-bg", Mod("back_to_top_bg_color"), "--inspiro-btt-icon", Mod("back_to_top_icon_color"))
		w("\n<a\n\thref=\"#top\"\n\tid=\"inspiro-back-to-top\"\n\tclass=\"inspiro-back-to-top\"\n\taria-label=\"", EscHTML(__("Scroll to top")), "\"\n\t", styleAttr(style),
			">\n\t<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"16\" height=\"16\" viewBox=\"0 0 16 16\" aria-hidden=\"true\" focusable=\"false\">\n\t\t<path d=\"M8 3.5 2 9.5l1 1L8 5.5l5 5 1-1z\" fill=\"currentColor\"/>\n\t</svg>\n\t<span class=\"screen-reader-text\">",
			EscHTML(__("Scroll to top")), "</span>\n</a>\n")
	})

	template("template-parts/navigation/navigation-primary.php", func() {
		search := "none"
		if Truthy(themeMod("header_search_show", B(true))) {
			search = "block"
		}
		w("<div id=\"site-navigation\" class=\"navbar\">\n\t<div class=\"header-inner inner-wrap ", sanitizeHTMLClass(Mod("header-layout-type").String()), " ",
			sanitizeHTMLClass(Mod("header-menu-style").String()), "\">\n\n\t\t")
		if Truthy(themeMod("inspiro_header_builder_enable", B(false))) {
			w("\t\t\t")
			renderHeader(search)
			w("\t\t")
		} else {
			w("\t\t\t<div class=\"header-logo-wrapper\">\n\t\t\t\t")
			customLogo()
			w("\t\t\t</div>\n\n\t\t\t<div class=\"header-navigation-wrapper\">\n\t\t\t\t")
			if !On("header_hide_main_menu") {
				w("\t\t\t\t<nav class=\"primary-menu-wrapper navbar-collapse collapse\" aria-label=\"", EscHTML(x("Top Horizontal Menu", "menu")), "\" role=\"navigation\">\n\t\t\t\t\t")
				primaryMenu()
				w("\t\t\t\t</nav>\n\t\t\t\t")
			}
			w("\t\t\t</div>\n\n\t\t\t<div class=\"header-widgets-wrapper\">\n\t\t\t\t")
			if is("is_active_sidebar", S("header_social")) {
				w("\t\t\t\t\t<div class=\"header_social\">\n\t\t\t\t\t\t")
				echo("dynamic_sidebar", S("header_social"))
				w("\t\t\t\t\t</div>\n\t\t\t\t")
			}
			w("\n\t\t\t\t<div id=\"sb-search\" class=\"sb-search\" style=\"display: ", search, ";\">\n\t\t\t\t\t")
			templatePart("template-parts/header/search", "form")
			w("\t\t\t\t</div>\n\n\t\t\t\t")
			if is("has_nav_menu", S("primary")) || is("is_active_sidebar", S("sidebar")) {
				w("\t\t\t\t\t<button type=\"button\" class=\"navbar-toggle\">\n\t\t\t\t\t\t<span class=\"screen-reader-text\">", EscHTML(__("Toggle sidebar &amp; navigation")),
					"</span>\n\t\t\t\t\t\t<span class=\"icon-bar\"></span>\n\t\t\t\t\t\t<span class=\"icon-bar\"></span>\n\t\t\t\t\t\t<span class=\"icon-bar\"></span>\n\t\t\t\t\t</button>\n\t\t\t\t")
			}
			w("\t\t\t</div>\n\t\t")
		}
		w("\t</div><!-- .inner-wrap -->\n</div><!-- #site-navigation -->\n")
	})

	template("template-parts/page/content-page.php", func() {
		cover := (is("is_single") || (is("is_page") && !frontpage())) && is("has_post_thumbnail")
		if cover && is("is_page") && !pageFeaturedHeader(get("get_the_ID").Int()) {
			cover = false
		}
		w("\n<article id=\"post-", theID(), "\" ")
		echo("post_class")
		w(">\n\n\t")
		if cover {
			coverImage("inspiro-featured-image")
		}
		w("\n\t<header class=\"entry-header\">\n\n\t\t")
		heading := "h1"
		if frontpage() && On("hero_enable") {
			heading = "h2"
		}
		w(`<div class="inner-wrap">`)
		echo("the_title", S("<"+heading+` class="entry-title">`), S("</"+heading+">"))
		w(`</div><!-- .inner-wrap -->`)
		w("\n\t</header><!-- .entry-header -->\n\n\t")
		if cover {
			w(`</div><!-- .entry-cover-image -->`)
		}
		w("\n\t<div class=\"entry-content\">\n\t\t")
		echo("the_content")
		linkPages(false)
		w("\t</div><!-- .entry-content -->\n</article><!-- #post-", theID(), " -->\n")
	})

	template("template-parts/post/content-audio.php", func() { formatEntry("audio") })
	template("template-parts/post/content-video.php", func() { formatEntry("video") })
	template("template-parts/post/content-gallery.php", func() { formatEntry("gallery") })

	template("template-parts/post/content-excerpt.php", func() {
		w("\n<article id=\"post-", theID(), "\" ")
		echo("post_class")
		w(">\n\n\t")
		if hasThumbnail() && !is("is_single") {
			w("\t\t<div class=\"post-thumbnail\">\n\t\t\t<a href=\"")
			echo("the_permalink")
			w("\">\n\t\t\t\t")
			echo("the_post_thumbnail", S("inspiro-loop"))
			w("\t\t\t</a>\n\t\t</div><!-- .post-thumbnail -->\n\t")
		}
		w("\n\t<header class=\"entry-header\">\n\t\t")
		h := "h2"
		if is("is_front_page") && !is("is_home") {
			h = "h3"
		}
		echo("the_title", S("<"+h+` class="entry-title"><a href="`+escURLValue(get("get_permalink").String())+`" rel="bookmark">`), S("</a></"+h+">"))
		w("\n\t\t")
		if get("get_post_type").Is("post") {
			w("\t\t\t<div class=\"entry-meta\">\n\t\t\t\t")
			entryMeta()
			w("\t\t\t</div><!-- .entry-meta -->\n\t\t")
		} else if get("get_post_type").Is("page") && Truthy(get("get_edit_post_link")) {
			w("\t\t\t<div class=\"entry-meta\">\n\t\t\t\t")
			editLink()
			w("\t\t\t</div><!-- .entry-meta -->\n\t\t")
		}
		w("\t</header><!-- .entry-header -->\n\n\t<div class=\"entry-summary\">\n\t\t")
		echo("the_excerpt")
		w("\t</div><!-- .entry-summary -->\n\n</article><!-- #post-", theID(), " -->\n")
	})

	template("template-parts/post/content-image.php", func() {
		w("\n<article id=\"post-", theID(), "\" ")
		echo("post_class")
		w(">\n\n\t")
		templatePart("template-parts/post/article/header", "")
		w("\n\t<div class=\"entry-content\">\n\n\t\t")
		single := is("is_single")
		if single || !hasThumbnail() {
			content()
			linkPages(true)
		}
		w("\n\t</div><!-- .entry-content -->\n\n\t")
		if blogSidebar() {
			asideBlog("\t")
		}
		w("\n\t")
		if single {
			entryFooter()
		}
		w("\n</article><!-- #post-", theID(), " -->\n")
	})

	template("template-parts/post/content-none.php", func() {
		w("\n<section class=\"no-results not-found\">\n\t<header class=\"page-header\">\n\t\t<div class=\"inner-wrap\">\n\t\t\t<h1 class=\"page-title\">",
			EscHTML(__("Nothing Found")), "</h1>\n\t\t</div>\n\t</header>\n\t<div class=\"page-content\">\n\t\t")
		if is("is_home") && site.h.Can("publish_posts") {
			w("\n\t\t\t<p>\n\t\t\t", sprintf(__(`Ready to publish your first post? <a href="%s">Get started here</a>.`), escURLValue(ctx("admin_url", S("post-new.php")).String())), "\t\t\t</p>\n\n\t\t")
		} else {
			w("\n\t\t\t<p>", EscHTML(__("It seems we can&rsquo;t find what you&rsquo;re looking for. Perhaps searching can help.")), "</p>\n\t\t\t")
			searchForm()
		}
		w("\t</div><!-- .page-content -->\n</section><!-- .no-results -->\n")
	})

	template("template-parts/post/content.php", func() {
		w("\n<article id=\"post-", theID(), "\" ")
		echo("post_class")
		w(">\n\n\t")
		templatePart("template-parts/post/article/header", "")
		w("\n\t")
		single := is("is_single")
		display := Mod("display_content")
		if !single && display.Is("excerpt") {
			w("\t\t<div class=\"entry-summary\">\n\t\t\t")
			echo("the_excerpt")
			if is("has_excerpt") {
				w(readMoreLink())
			}
			w("\t\t</div><!-- .entry-summary -->\n\t")
		}
		w("\n\t")
		aside := blogSidebar()
		if aside {
			w(`<div class="entry-wrapper">`)
		}
		w("\n\t")
		if single || display.Is("full-content") {
			w("\t\t<div class=\"entry-content\">\n\t\t\t")
			content()
			linkPages(true)
			w("\t\t</div><!-- .entry-content -->\n\t")
		}
		w("\n\t")
		if aside {
			asideBlog("\t\t</div><!-- .entry-wrapper -->\n\n\t\t<div class=\"clear\"></div>\n\n\t")
		}
		w("\n\t")
		if single {
			entryFooter()
		}
		w("\n</article><!-- #post-", theID(), " -->\n")
	})

	template("template-parts/pre-footer/base.php", func() {
		if !preFooterShown() {
			return
		}
		w("\n<div id=\"inspiro-pre-footer\">\n\t")
		templatePart("template-parts/pre-footer/call-to-action", "")
		w("</div>\n")
	})

	template("template-parts/pre-footer/call-to-action.php", func() {
		text := applyFilters("inspiro_pre_footer_cta_text", themeMod("pre_footer_cta_text", S(EscHTML(__("Ready to start your next project with us?")))))
		button := themeMod("pre_footer_cta_btn_text", S(EscHTML(__("Get in touch"))))
		url := themeMod("pre_footer_cta_btn_url", S("#"))
		style := ""
		if bg := themeMod("pre_footer_cta_bg_color", S("#111111")); Truthy(bg) {
			style += "background-color:" + EscHTML(bg.String()) + ";"
		}
		if color := themeMod("pre_footer_cta_text_color", S("#ffffff")); Truthy(color) {
			style += "color:" + EscHTML(color.String()) + ";"
		}
		w("\n<div class=\"inspiro-pre-footer-cta\" ", styleAttr(style), ">\n\t<div class=\"inspiro-pre-footer-cta__inner\">\n\t\t<div class=\"pre-footer-cta-text\">\n\t\t\t",
			ctx("wp_kses_post", S(autop(text.String()))).String(), "\t\t</div>\n\n\t\t")
		if Truthy(button) {
			href := "#"
			if Truthy(url) {
				href = url.String()
			}
			newTab := ""
			if Truthy(themeMod("pre_footer_cta_btn_new_tab", B(false))) {
				newTab = `target="_blank" rel="noopener noreferrer"`
			}
			w("\t\t\t<div class=\"pre-footer-cta-button-wrap\">\n\t\t\t\t<a\n\t\t\t\t\thref=\"", escURLValue(href), "\"\n\t\t\t\t\tclass=\"pre-footer-cta-button button\"\n\t\t\t\t\t",
				newTab, "\t\t\t\t>\n\t\t\t\t\t", EscHTML(button.String()), "\t\t\t\t</a>\n\t\t\t</div>\n\t\t")
		}
		w("\t</div>\n</div>\n")
	})

	template("template-parts/preloader/preloader.php", func() {
		if !On("preloader_enable") {
			return
		}
		style := cssVars("--inspiro-preloader-bg", Mod("preloader_bg_color"), "--inspiro-preloader-color", Mod("preloader_spinner_color"))
		w("\n<div id=\"inspiro-preloader\" class=\"inspiro-preloader\" role=\"status\" aria-label=\"", EscHTML(__("Page is loading")), "\" ", styleAttr(style),
			">\n\t<div class=\"inspiro-preloader__spinner\" aria-hidden=\"true\"></div>\n</div>\n")
	})

	template("template-parts/topbar/topbar.php", func() {
		if !On("topbar_enable") {
			return
		}
		left, right := themeMod("topbar_left_text", S("")), themeMod("topbar_right_text", S(""))
		style := cssVars("--inspiro-topbar-bg", themeMod("topbar_bg_color", S("#000000")), "--inspiro-topbar-color", themeMod("topbar_text_color", S("#ffffff")),
			"--inspiro-topbar-link", themeMod("topbar_link_color", S("#ffffff")))
		blank := func(v V) bool { return strings.TrimSpace(ctx("wp_strip_all_tags", v).String()) == "" }
		if blank(left) && blank(right) {
			return
		}
		w("\n<div id=\"inspiro-topbar\" class=\"inspiro-topbar\" ", styleAttr(style), ">\n\t<div class=\"inner-wrap inspiro-topbar__inner\">\n\t\t<div class=\"topbar-col topbar-col--left\">\n\t\t\t",
			ctx("wp_kses_post", left).String(), "\t\t</div>\n\t\t<div class=\"topbar-col topbar-col--right\">\n\t\t\t", ctx("wp_kses_post", right).String(), "\t\t</div>\n\t</div>\n</div>\n")
	})

	template("template-parts/post/article/header.php", func() {
		single := is("is_single")
		pageNotFront := is("is_page") && !frontpage()
		show := (single || pageNotFront) && is("has_post_thumbnail") && On("display_featured_image")
		above := show && ModIs("featured_image_position", "above_title")
		asCover := show && !above
		w("\n")
		if is("is_sticky") && is("is_home") {
			w(svg("thumb-tack"))
		}
		w("\n")
		templatePart("template-parts/post/article/post-thumbnail", postFormat())
		w("\n")
		if asCover {
			coverImage("inspiro-featured-image")
		}
		if above {
			w(`<div class="single-featured-image-above">`, `<div class="inner-wrap">`, get("get_the_post_thumbnail", none, Mod("featured_image_above_size")).String(),
				`</div><!-- .inner-wrap -->`, `</div><!-- .single-featured-image-above -->`)
		}
		w("\n<header class=\"entry-header\">\n\n\t")
		if single || pageNotFront {
			w(`<div class="inner-wrap">`)
		}
		link := `<a href="` + escURLValue(get("get_permalink").String()) + `" rel="bookmark">`
		switch {
		case single:
			echo("the_title", S(`<h1 class="entry-title">`), S(`</h1>`))
		case is("is_front_page") && is("is_home"):
			echo("the_title", S(`<h3 class="entry-title">`+link), S(`</a></h3>`))
		default:
			echo("the_title", S(`<h2 class="entry-title">`+link), S(`</a></h2>`))
		}
		if get("get_post_type").Is("post") {
			w(`<div class="entry-meta">`)
			if single {
				singleEntryMeta()
			} else {
				entryMeta()
			}
			w(`</div><!-- .entry-meta -->`)
		}
		if single || pageNotFront {
			w(`</div><!-- .inner-wrap -->`)
		}
		w("</header><!-- .entry-header -->\n\n")
		if asCover {
			w(`</div><!-- .entry-cover-image -->`)
		}
	})

	template("template-parts/post/article/post-thumbnail-gallery.php", func() {
		w("\n")
		if hasThumbnail() && !is("is_single") && !Truthy(get("get_post_gallery")) {
			thumbnailLink(S("inspiro-loop"))
		}
	})

	template("template-parts/post/article/post-thumbnail.php", func() {
		size := themeMod("blog_thumbnail_size", S("inspiro-loop"))
		if size.Is("inspiro-loop") && blogGrid() {
			size = S("large")
		}
		w("\n\n")
		if hasThumbnail() && !is("is_single") {
			thumbnailLink(size)
		}
	})

	template("template-parts/post/article/post-thumbnail-video.php", func() {
		w("\n")
		text := tag("the_content")
		var video []string
		if !strings.Contains(text, "wp-playlist-script") {
			video = mediaIn(text, "video", "object", "embed", "iframe")
		}
		w("\n")
		if hasThumbnail() && !is("is_single") && len(video) == 0 {
			thumbnailLink(S("inspiro-loop"))
		}
	})
}

// cssVars are the custom properties of a style attribute, each set when its value is.
func cssVars(pairs ...any) string {
	var b strings.Builder
	for i := 0; i+1 < len(pairs); i += 2 {
		if v := pairs[i+1].(V); Truthy(v) {
			b.WriteString(pairs[i].(string) + ":" + EscHTML(v.String()) + ";")
		}
	}
	return b.String()
}

func styleAttr(style string) string {
	if style == "" {
		return ""
	}
	return `style="` + EscHTML(style) + `"`
}

// preFooterShown is inspiro_is_pre_footer_cta_displayed().
func preFooterShown() bool {
	if !On("pre_footer_cta_enable") {
		return false
	}
	shown := true
	switch {
	case ModIs("pre_footer_cta_visibility", "home"):
		shown = is("is_front_page")
	case ModIs("pre_footer_cta_visibility", "singular"):
		shown = is("is_singular")
	}
	return Truthy(applyFilters("inspiro_pre_footer_cta_displayed", B(shown)))
}

// commentsNumber is comments_number() with Inspiro's three texts.
func commentsNumber() string {
	n := get("get_comments_number").Int()
	switch n {
	case 0:
		return __("No Comments")
	case 1:
		return __("One Comment")
	}
	return strings.ReplaceAll(__("% Comments"), "%", itoa(n))
}

// previousCover is single.php's cover of the previous post's featured image.
func previousCover() {
	previous := get("get_previous_post")
	if !Truthy(previous) || !On("display_post_navigation") {
		return
	}
	image := get("wp_get_attachment_image_src", get("get_post_thumbnail_id", previous.Get("ID")), S("inspiro-featured-image"))
	src := image.Get("0")
	if !Truthy(image) || src.K == Null {
		return
	}
	cover := `<div class="previous-cover" style="background-image: url(` + escURLValue(src.String()) + `)"></div>`
	w(`<div class="previous-post-cover">`)
	echo("the_post_navigation", Map("prev_text", S(`<div class="previous-info">`+cover+`<div class="previous-content"><span class="screen-reader-text">`+
		__("Previous")+`</span><span aria-hidden="true" class="nav-subtitle">`+__("Previous")+`</span> <span class="nav-title">%title</span></div></div>`), "next_text", S("")))
	w(`</div><!-- .previous-post-cover -->`)
}

// autop is wpautop() of plain text: paragraphs at blank lines, a line
// break at each other newline. Block markup is left as it is given.
func autop(text string) string {
	text = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n"))
	if text == "" {
		return ""
	}
	var b strings.Builder
	var para []string
	flush := func() {
		if len(para) > 0 {
			b.WriteString("<p>" + strings.Join(para, "<br />\n") + "</p>\n")
			para = nil
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			flush()
		} else {
			para = append(para, line)
		}
	}
	flush()
	return b.String()
}

// commentsTemplate is comments_template(): the host names the theme's file.
func commentsTemplate() {
	if file := get("comments_template"); file.K == Str {
		include(file.S)
	}
}

// searchForm is get_search_form(): the host fires its hooks and answers the
// arguments searchform.php sees, or the form when the theme has none.
func searchForm() {
	args := get("get_search_form")
	if args.K != Arr {
		w(args.String())
		return
	}
	form := capture(func() { include("searchform.php") })
	if out := applyFilters("get_search_form", S(form), args); out.K != Null {
		form = out.String()
	}
	if Truthy(args.Get("echo")) {
		w(form)
	}
}

// commentForm is comments.php's comment_form(). The host takes only the title
// of a theme's arguments and never runs a theme's own callbacks in the call it
// makes, so core's form, with the commenter's fields filled from the cookies and
// the comment_form hooks run, is printed with Inspiro's arguments put in.
func commentForm() {
	w(inspiroForm(tag("comment_form", Map("title_reply", S(__("Leave a Comment"))))))
}

// inspiroForm replaces in core's form what Inspiro's arguments change: the
// fields, the comment field, the greeting and the cancel link. A field another
// extension's filter changed is left as that filter made it.
func inspiroForm(form string) string {
	req, required, mark := "", "", ""
	if Truthy(optionValue("require_name_email")) {
		req, required, mark = " aria-required='true'", " required", ` <span class="required">*</span>`
	}
	// The values are core's, escaped as esc_attr() leaves them.
	author, email, url := fieldValue(form, "author", "text"), fieldValue(form, "email", "email"), fieldValue(form, "url", "url")
	consent, checked := "", ""
	if Truthy(S(email)) {
		consent, checked = ` checked="checked"`, " checked"
	}
	// last is where the last of the visitor's fields ends.
	last := -1
	replace := func(core, own string) bool {
		at := strings.Index(form, core)
		if at < 0 {
			return false
		}
		form = form[:at] + own + form[at+len(core):]
		last = at + len(own)
		return true
	}
	replace(`<p class="comment-form-author"><label for="author">Name`+mark+`</label> <input id="author" name="author" type="text" value="`+author+`" size="30" maxlength="245" autocomplete="name"`+required+` /></p>`,
		`<div class="form_fields"><p class="comment-form-author"><label for="author">`+__("Name:")+`</label> <input id="author" name="author" type="text" value="`+author+`" size="30"`+req+` class="required" /></p>`)
	replace(`<p class="comment-form-email"><label for="email">Email`+mark+`</label> <input id="email" name="email" type="email" value="`+email+`" size="30" maxlength="100" aria-describedby="email-notes" autocomplete="email"`+required+` /></p>`,
		`<p class="comment-form-email"><label for="email">`+__("Email Address:")+`</label> <input id="email" name="email" type="text" value="`+email+`" size="30"`+req+` class="required email" /></p>`)
	replace(`<p class="comment-form-url"><label for="url">Website</label> <input id="url" name="url" type="url" value="`+url+`" size="30" maxlength="200" autocomplete="url" /></p>`,
		`<p class="comment-form-url"><label for="url">`+__("Website:")+`</label> <input id="url" name="url" type="text" value="`+url+`" size="30"`+req+` /></p></div><div class="clear"></div>`)
	cookies := `<p class="comment-form-cookies-consent"><input id="wp-comment-cookies-consent" name="wp-comment-cookies-consent" type="checkbox" value="yes"` + consent +
		` /><label for="wp-comment-cookies-consent">` + __("Save my name, email, and website in this browser for the next time I comment.") + `</label></p>`
	after := last
	if !replace(`<p class="comment-form-cookies-consent"><input id="wp-comment-cookies-consent" name="wp-comment-cookies-consent" type="checkbox" value="yes"`+checked+` /> <label for="wp-comment-cookies-consent">Save my name, email, and website in this browser for the next time I comment.</label></p>`, cookies) && after >= 0 {
		// Inspiro has the field also where the site offers no cookies.
		form = form[:after] + "\n" + cookies + form[after:]
	}
	replace(`<p class="comment-form-comment"><label for="comment">Comment <span class="required">*</span></label> <textarea id="comment" name="comment" cols="45" rows="8" maxlength="65525" required></textarea></p>`,
		`<p class="comment-form-comment"><label for="comment">`+__("Message:")+`</label> <textarea id="comment" name="comment" cols="35" rows="5" aria-required="true" class="required"></textarea></p><div class="clear"></div>`)
	if before, link, ok := strings.Cut(form, `id="cancel-comment-reply-link"`); ok {
		form = before + `id="cancel-comment-reply-link"` + strings.Replace(link, ">Cancel reply</a>", ">"+__("Cancel")+"</a>", 1)
	}
	return loggedInAs(form)
}

// fieldValue is the value of a field of core's form, "" without the field.
func fieldValue(form, name, kind string) string {
	_, rest, _ := strings.Cut(form, `id="`+name+`" name="`+name+`" type="`+kind+`" value="`)
	value, _, _ := strings.Cut(rest, `"`)
	return value
}

// loggedInAs puts Inspiro's greeting of a logged in user in place of core's,
// with core's name and log out link.
func loggedInAs(form string) string {
	const open = `<p class="logged-in-as">Logged in as `
	before, rest, ok := strings.Cut(form, open)
	if !ok {
		return form
	}
	greeting, after, ended := strings.Cut(rest, "</p>")
	name, links, named := strings.Cut(greeting, `. <a href="`)
	_, links, edited := strings.Cut(links, `">Edit your profile</a>. <a href="`)
	logout, _, out := strings.Cut(links, `">Log out?</a>`)
	if !ended || !named || !edited || !out {
		return form
	}
	return before + open + `<a href="` + ctx("admin_url", S("profile.php")).String() + `">` + name + `</a>. <a href="` + logout + `">Log out?</a></p>` + after
}
