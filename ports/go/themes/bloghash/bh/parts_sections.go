// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import "strings"

// The header, footer, top bar, misc and preloader parts, and the sections
// that run a WP_Query of their own: the hero slider, the ticker, the
// featured links, "You May Have Missed" and the related posts.

// The host has no setup_postdata(): in a loop over a WP_Query of the
// theme's own, the post the loop is at is kept here and handed to the tags
// as their post argument.

// inPost is the post a loop of the theme's own is at, 0 in the main loop.
func inPost() int64 { return site.values["in post"].Int() }

func setInPost(id int64) { site.values["in post"] = I(id) }

// onPost appends the post of the theme's loop to a tag's arguments.
func onPost(args ...V) []V {
	if id := inPost(); id != 0 {
		return append(args, I(id))
	}
	return args
}

// getP is a template tag that answers a value, at the loop's post.
func getP(name string, args ...V) V { return get(name, onPost(args...)...) }

// isP is a conditional tag at the loop's post.
func isP(name string, args ...V) bool { return is(name, onPost(args...)...) }

// postID is get_the_ID().
func postID() V {
	if id := inPost(); id != 0 {
		return I(id)
	}
	return get("get_the_ID")
}

// themeQuery is new WP_Query( $args ): the IDs of the posts it found.
func themeQuery(args V) []int64 {
	ids, err := site.h.Posts(args)
	if site.fail("WP_Query", err) {
		return nil
	}
	return ids
}

// themeLoop is while ( $query->have_posts() ) { $query->the_post(); ... }
// then wp_reset_postdata(): what each post printed, in order.
func themeLoop(ids []int64, each func()) string {
	var b strings.Builder
	for _, id := range ids {
		setInPost(id)
		b.WriteString(capture(each))
	}
	setInPost(0)
	site.h.ResetPostdata()
	return b.String()
}

// absintList is array_filter( array_map( 'absint', (array) $value ) ), keys kept.
func absintList(v V) V {
	out := NewArray()
	switch v.K {
	case Null:
	case Arr:
		for i, k := range keysOf(v) {
			if n := absint(v.A.Vals[i]); n != 0 {
				out.Set(k, I(n))
			}
		}
	default:
		if n := absint(v); n != 0 {
			out.Set("0", I(n))
		}
	}
	return out
}

// sectionQuery is the WP_Query arguments of the hero, the ticker and
// PYML: published posts but quotes, of the categories set, if any.
func sectionQuery(perPage V, order []V, categories V) V {
	args := Map("post_type", "post", "post_status", "publish", "posts_per_page", perPage)
	if order != nil {
		args.Set("order", order[1])
		args.Set("orderby", order[0])
	}
	args.Set("ignore_sticky_posts", B(true))
	tax := NewArray()
	tax.Push(notQuotes())
	if cats := absintList(categories); cats.Len() > 0 {
		tax.Push(Map("taxonomy", "category", "field", "term_id", "terms", cats, "operator", "IN"))
	}
	args.Set("tax_query", tax)
	return args
}

func notQuotes() V {
	return Map("taxonomy", "post_format", "field", "slug", "terms", List("post-format-quote"), "operator", "NOT IN")
}

// orderOf is explode( '-', $orderby ), padded so that [1] is null when PHP's is unset.
func orderOf(orderby V) []V {
	parts := strings.Split(orderby.String(), "-")
	out := []V{S(parts[0]), none}
	if len(parts) > 1 {
		out[1] = S(parts[1])
	}
	return out
}

// loopTitle is the_title() at the loop's post.
func loopTitle() { w(getP("get_the_title").String()) }

// thumbnailOf is the_post_thumbnail( $size, $attr ) at the loop's post.
func thumbnailOf(args ...V) {
	w(get("get_the_post_thumbnail", append([]V{I(inPost())}, args...)...).String())
}

// categoryLimit is apply_filters( $hook, 3 ).
func categoryLimit(hook string) int64 { return applyFilters(hook, I(3)).Int() }

func init() {
	template("template-parts/footer/base.php", func() {
		w("\n")
		do("bloghash_before_footer")
		w("<div id=\"bloghash-footer\" ")
		footerClasses()
		w(">\n\t<div class=\"bloghash-container\">\n\t\t<div class=\"bloghash-flex-row\" id=\"bloghash-footer-widgets\">\n\n\t\t\t")
		footerWidgets()
		w("\n\t\t</div><!-- END .bloghash-flex-row -->\n\t</div><!-- END .bloghash-container -->\n</div><!-- END #bloghash-footer -->\n")
		do("bloghash_after_footer")
	})

	template("template-parts/footer/copyright/copyright.php", func() {
		w("\n")
		do("bloghash_before_copyright")
		w("<div id=\"bloghash-copyright\" ")
		copyrightClasses()
		w(">\n\t<div class=\"bloghash-container\">\n\t\t<div class=\"bloghash-flex-row\">\n\n\t\t\t<div class=\"col-xs-12 center-xs col-md flex-basis-auto start-md\">")
		do("bloghash_copyright_widgets", S("start"))
		w("</div>\n\t\t\t<div class=\"col-xs-12 center-xs col-md flex-basis-auto end-md\">")
		do("bloghash_copyright_widgets", S("end"))
		w("</div>\n\n\t\t</div><!-- END .bloghash-flex-row -->\n\t</div>\n</div><!-- END #bloghash-copyright -->\n")
		do("bloghash_after_copyright")
	})

	template("template-parts/header/base.php", func() {
		do("bloghash_before_header")
		w("<div id=\"bloghash-header\" ")
		headerClasses()
		w(">\n\t")
		do("bloghash_header_content")
		w("</div><!-- END #bloghash-header -->\n")
		do("bloghash_after_header")
	})

	template("template-parts/header/header-layout-1.php", func() {
		w("\n<div class=\"bloghash-container bloghash-header-container\">\n\n\t")
		headerLogoTemplate()
		w("\n\t<span class=\"bloghash-header-element bloghash-mobile-nav\">\n\t\t")
		hamburger(opt("main_nav_mobile_label"), "bloghash-primary-nav")
		w("\t</span>\n\n\t")
		mainNavigationTemplate()
		do("bloghash_header_widget_location", List("left", "right"))
		w("\n</div><!-- END .bloghash-container -->\n")
	})

	template("template-parts/header/logo.php", func() {
		w("\n<div class=\"bloghash-logo bloghash-header-element\"")
		schemaMarkup("organization")
		w(">\n\t")
		logo()
		w("</div><!-- END .bloghash-logo -->\n")
	})

	template("template-parts/header/navigation.php", func() {
		w("\n<nav class=\"site-navigation main-navigation bloghash-primary-nav bloghash-nav bloghash-header-element\" role=\"navigation\"")
		schemaMarkup("site_navigation")
		w(" aria-label=\"", escAttr(__("Site Navigation")), "\">\n\n")
		if is("has_nav_menu", S("bloghash-primary")) {
			echo("wp_nav_menu", Map("theme_location", "bloghash-primary", "menu_id", "bloghash-primary-nav", "container", "",
				"link_before", "<span>", "link_after", "</span>"))
		} else {
			echo("wp_page_menu", Map("menu_class", "bloghash-primary-nav", "show_home", true, "container", "ul", "before", "", "after", "",
				"link_before", "<span>", "link_after", "</span>"))
		}
		w("</nav><!-- END .bloghash-nav -->\n")
	})

	template("template-parts/header/widgets/search.php", func() {
		style := ""
		for _, widget := range opt("header_widgets").Values() {
			if widget.Get("type").Is("search") {
				style = "rounded-fill"
				if s := widget.At("values", "style"); s.K != Null {
					style = s.String()
				}
				break
			}
		}
		w("\n<div aria-haspopup=\"true\">\n\t<a href=\"#\" class=\"bloghash-search ", escAttr(style), "\">\n\t\t", svg("search", "aria-label", EscHTML(__("Search"))),
			"\t</a><!-- END .bloghash-search -->\n\n\t<div class=\"bloghash-search-simple bloghash-search-container dropdown-item\">\n\t\t")
		w(searchForm(Map("aria_label", __("Search for:"), "icon", "arrow")))
		w("\t</div><!-- END .bloghash-search-simple -->\n</div>\n")
	})

	template("template-parts/misc/back-to-top.php", func() {
		w("\n<a href=\"#\" id=\"bloghash-scroll-top\" class=\"bloghash-smooth-scroll\" title=\"", escAttr(__("Scroll to Top")), "\" ")
		scrollTopClasses()
		w(">\n\t<span class=\"bloghash-scroll-icon\" aria-hidden=\"true\">\n\t\t", svg("arrow-up", "class", "top-icon"), "\t\t", svg("arrow-up"),
			"\t</span>\n\t<span class=\"screen-reader-text\">", EscHTML(__("Scroll to Top")), "</span>\n</a><!-- END #bloghash-scroll-to-top -->\n")
	})

	template("template-parts/misc/cursor-dot.php", func() {
		w("\n<div id=\"bloghash-cursor-dot\" class=\"bloghash-cursor bloghash-js-cursor\">\n\t<div class=\"bloghash-cursor-wrapper\">\n\t\t<div class=\"bloghash-cursor--follower bloghash-js-follower\"></div>\n\t\t<div class=\"bloghash-cursor--label bloghash-js-label\"></div>\n\t\t<div class=\"bloghash-cursor--icon bloghash-js-icon\"></div>\n\t</div>\n</div><!-- END #bloghash-cursor-dot -->\n")
	})

	template("template-parts/preloader/base.php", func() {
		w("\n<div id=\"bloghash-preloader\"")
		preloaderClasses()
		w(">\n\t")
		templatePart("template-parts/preloader/preloader", optS("preloader_style"))
		w("</div><!-- END #bloghash-preloader -->\n")
	})

	template("template-parts/preloader/preloader-1.php", func() {
		w("\n<div class=\"preloader-1\">\n\t<div></div>\n</div><!-- END .bloghash-preloader-1 -->\n")
	})

	template("template-parts/topbar/topbar.php", func() {
		w("\n")
		do("bloghash_before_topbar")
		w("<div id=\"bloghash-topbar\" ")
		topBarClasses()
		w(">\n\t<div class=\"bloghash-container\">\n\t\t<div class=\"bloghash-flex-row\">\n\t\t\t<div class=\"col-md flex-basis-auto start-sm\">")
		do("bloghash_topbar_widgets", S("left"))
		w("</div>\n\t\t\t<div class=\"col-md flex-basis-auto end-sm\">")
		do("bloghash_topbar_widgets", S("right"))
		w("</div>\n\t\t</div>\n\t</div>\n</div><!-- END #bloghash-topbar -->\n")
		do("bloghash_after_topbar")
	})

	template("template-parts/featured-links/featured-links-one.php", partFeaturedLinks)
	template("template-parts/hero/hero-horizontal-slider.php", partHero)
	template("template-parts/pyml/pyml-1.php", partPyml)
	template("template-parts/related-posts/related-posts.php", partRelatedPosts)
	template("template-parts/ticker/ticker.php", partTicker)
}

// cardClasses are the border and shadow classes of a section's cards.
func cardClasses(section string) string {
	classes := ""
	if optB(section + "_card_border") {
		classes += " bloghash-card__boxed"
	}
	if optB(section + "_card_shadow") {
		classes += " bloghash-card-shadow"
	}
	return classes
}

func partFeaturedLinks() {
	titleType := opt("featured_links_title_type")
	var items strings.Builder
	features := site.args.Get("features")
	for i, key := range keysOf(features) {
		feature := features.A.Vals[i]
		items.WriteString(capture(func() {
			w("\t\n\t<div id=\"bloghsah-featured-item-", escAttr(key), "\" class=\"", escAttr("col-md-4 col-sm-6 col-xs-12"),
				"\">\n\t\t<div class=\"bloghash-post-item style-1 center\">\n\t\t\t<div class=\"bloghash-post-thumb\">\n\t\t\t\t<div class=\"inner bloghsah-featured-item-image\">\n\t\t\t\t\t")
			if id := feature.At("image", "id"); Truthy(id) {
				w(get("wp_get_attachment_image", id, S("large")).String())
			}
			w("\t\t\t\t</div>\n\t\t\t</div><!-- END .bloghash-post-thumb-->\n\t\t\t<div class=\"bloghash-post-content\">\n\n\t\t\t\t")
			if link := feature.Get("link"); Truthy(link) && Loose(titleType, S("1")) {
				target := link.Get("target").String()
				rel := ""
				if target == "_blank" {
					rel = ` rel="noopener"`
				}
				title := link.Get("title").String()
				w(sprintf(`<a href="%1$s" class="bloghash-btn btn-small btn-white" title="%2$s" target="%3$s"%5$s>%4$s</a>`,
					escURLValue(link.Get("url").String()), escAttr(title), escAttr(target), EscHTML(title), rel))
				w("\t\t\t\t\t\t")
			}
			w("\t\t\t</div><!-- END .bloghash-post-content -->\n\t\t</div><!-- END .bloghash-post-item -->\n\t</div>\n\t")
		}))
	}
	site.h.ResetPostdata()
	title := optS("featured_links_title")
	w("\n<div class=\"bloghash-featured featured-one slider-overlay-1 ", escAttr(cardClasses("featured_links")),
		"\">\n\t<div class=\"bloghash-featured-container bloghash-container\">\n\t\t<div class=\"bloghash-flex-row g-0\">\n\t\t\t<div class=\"col-xs-12\">\n\t\t\t\t<div class=\"bloghash-card-items\">\n\t\t\t\t\t")
	if Truthy(S(title)) {
		w("\t\t\t\t\t<div class=\"h4 widget-title\">\t\t\t\t\t\t\t\n\t\t\t\t\t\t<span>", EscHTML(title), "</span>\n\t\t\t\t\t</div>\n\t\t\t\t\t")
	}
	w("\t\t\t\t\t<div class=\"bloghash-flex-row gy-4\">\n\t\t\t\t\t\t", ksesPost(items.String()),
		"\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t</div><!-- END .bloghash-card-items -->\n\t</div>\n</div><!-- END .bloghash-featured -->\n")
}

func partHero() {
	args := sectionQuery(opt("hero_slider_post_number"), orderOf(opt("hero_slider_orderby")), opt("hero_slider_category"))
	args = applyFilters("bloghash_hero_slider_query_args", args)
	ids := themeQuery(args)
	if len(ids) == 0 {
		return
	}
	elements := arrayCast(opt("hero_slider_elements"))
	readMore := Truthy(elements.Get("read_more"))
	readMoreText := optS("hero_slider_read_more")
	items := themeLoop(ids, func() {
		w("\t<div class=\"swiper-slide\">\n\t\t<article id=\"post-")
		theID()
		w("\" ")
		postClass(S("bloghash-article"))
		schemaMarkup("article")
		w(">\n\t\t\t<div class=\"bloghash-blog-entry-wrapper bloghash-thumb-hero bloghash-thumb-left\">\n\t\t\t\t<div class=\"post-thumb entry-media thumbnail\">\n\t\t\t\t\t<a href=\"",
			escURLValue(entryGetPermalink()), "\" class=\"entry-image-link\">\n\t\t\t\t\t\t")
		thumbnailOf(postID(), S("full"))
		w("\t\t\t\t\t</a>\n\t\t\t\t</div>\n\t\t\t\t<div class=\"bloghash-entry-content-wrapper\">\n\n\t\t\t\t")
		if Truthy(elements.Get("category")) {
			w("\t\t\t\t\t<div class=\"post-category\">\n\t\t\t\t\t\t")
			entryMetaCategory(" ", false, categoryLimit("bloghash_hero_horizontal_category_limit"))
			w("\t\t\t\t\t</div>\n\t\t\t\t")
		}
		w("\n\t\t\t\t")
		if Truthy(getP("get_the_title")) {
			w("\t\t\t\t<header class=\"entry-header\">\n\t\t\t\t\t<h4 class=\"entry-title\"><a href=\"", escURLValue(entryGetPermalink()), "\">")
			loopTitle()
			w("</a></h4>\n\t\t\t\t</header>\n\t\t\t\t")
		}
		w("\n\t\t\t\t")
		templatePart("template-parts/entry/entry-summary", "")
		w("\n\t\t\t\t")
		if readMore {
			w("\t\t\t\t\t<footer class=\"entry-footer\">\n\t\t\t\t\t\t<a href=\"", escURLValue(entryGetPermalink()), "\" class=\"bloghash-btn btn-text-1\" role=\"button\"><span>",
				EscHTML(readMoreText), "</span></a>\n\t\t\t\t\t</footer>\n\t\t\t\t")
		}
		w("\n\t\t\t\t")
		if Truthy(elements.Get("meta")) {
			w("\t\t\t\t\t")
			templatePart("template-parts/entry/entry", "meta", Map("bloghash_meta_callback", "bloghash_get_hero_entry_meta_elements"))
			w("\t\t\t\t\t<!-- END .entry-meta -->\n\t\t\t\t")
		}
		w("\n\t\t\t</div><!-- END .slide-inner -->\n\t\t</article><!-- END article -->\n\t</div>\n\t")
	})
	w("<div class=\"bloghash-hero-slider bloghash-blog-horizontal\">\n\t<div class=\"bloghash-horizontal-slider\">\n\n\t\t<div class=\"bloghash-hero-container bloghash-container\">\n\t\t\t<div class=\"bloghash-flex-row\">\n\t\t\t\t<div class=\"col-xs-12\">\n\t\t\t\t\t<div class=\"bloghash-swiper swiper\" data-swiper-options='{\n\t\t\t\t\t\t\"spaceBetween\": 24,\n\t\t\t\t\t\t\"slidesPerView\": 1,\n\t\t\t\t\t\t\"breakpoints\": {\n\t\t\t\t\t\t\t\"0\": {\n\t\t\t\t\t\t\t\t\"spaceBetween\": 16\n\t\t\t\t\t\t\t},\n\t\t\t\t\t\t\t\"768\": {\n\t\t\t\t\t\t\t\t\"spaceBetween\": 16\n\t\t\t\t\t\t\t},\n\t\t\t\t\t\t\t\"1200\": {\n\t\t\t\t\t\t\t\t\"spaceBetween\": 24\n\t\t\t\t\t\t\t}\n\t\t\t\t\t\t},\n\t\t\t\t\t\t\"loop\": true,\n\t\t\t\t\t\t\"autoHeight\": true,\n\t\t\t\t\t\t\"autoplay\": {\"delay\": 12000, \"disableOnInteraction\": false},\n\t\t\t\t\t\t\"speed\": 1000,\n\t\t\t\t\t\t\"navigation\": {\"nextEl\": \".hero-next\", \"prevEl\": \".hero-prev\"}\n\t\t\t\t\t}'>\n\t\t\t\t\t\t<div class=\"swiper-wrapper\">\n\t\t\t\t\t\t\t")
	w(kses(items, getAllowedHTMLTags("post")))
	w(" \n\t\t\t\t\t\t</div>\n\t\t\t\t\t\t<div class=\"swiper-button-next hero-next\"></div>\n\t\t\t\t\t\t<div class=\"swiper-button-prev hero-prev\"></div>\n\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t</div>\n\n\t\t<div class=\"bloghash-spinner visible\">\n\t\t\t<div></div>\n\t\t\t<div></div>\n\t\t</div>\n\t</div>\n</div><!-- END .bloghash-hero-slider -->\n")
}

// arrayCast is (array) $value.
func arrayCast(v V) V {
	switch v.K {
	case Arr:
		return v
	case Null:
		return NewArray()
	}
	out := NewArray()
	out.Push(v)
	return out
}

// shortMeta is the author and date meta of PYML and the related posts.
func shortMeta(author, date bool) {
	w("\t\t\t\t\t<div class=\"entry-meta\">\n\t\t\t\t\t\t<div class=\"entry-meta-elements\">\n\t\t\t\t\t\t\t")
	if author {
		entryMetaAuthor(NewArray())
	}
	if date {
		entryMetaDate(Map("show_modified", false, "published_label", ""))
	}
	w("\t\t\t\t\t\t</div>\n\t\t\t\t\t</div><!-- END .entry-meta -->\n\t\t\t\t")
}

func partPyml() {
	args := sectionQuery(opt("pyml_post_number"), orderOf(opt("pyml_orderby")), opt("pyml_category"))
	args = applyFilters("bloghash_pyml_query_args", args)
	ids := themeQuery(args)
	if len(ids) == 0 {
		return
	}
	elements := arrayCast(opt("pyml_elements"))
	classes := templatePartColumnClasses(args.Get("posts_per_page"))
	items := themeLoop(ids, func() {
		w("\t<div class=\"", escAttr(classes), "\">\n\t\t<div class=\"bloghash-post-item style-1 end rounded\">\n\t\t\t<div class=\"bloghash-post-thumb\">\n\t\t\t\t<a href=\"",
			escURLValue(entryGetPermalink()), "\" tabindex=\"0\"></a>\n\t\t\t\t<div class=\"inner\">")
		thumbnailOf(postID(), S("full"))
		w("</div>\n\t\t\t</div><!-- END .bloghash-post-thumb -->\n\t\t\t<div class=\"bloghash-post-content\">\n\t\t\t\t\t\t\t\n\t\t\t\t")
		if Truthy(elements.Get("category")) {
			w("\t\t\t\t\t<div class=\"post-category\">\n\t\t\t\t\t\t")
			entryMetaCategory(" ", false, categoryLimit("bloghash_pyml_category_limit"))
			w("\t\t\t\t\t</div>\n\t\t\t\t")
		}
		w("\n\t\t\t\t")
		templatePart("template-parts/entry/entry-header", "")
		w("\n\t\t\t\t")
		if Truthy(elements.Get("meta")) {
			shortMeta(true, true)
		}
		w("\n\t\t\t</div><!-- END .bloghash-post-content -->\t\t\t\n\t\t</div><!-- END .bloghash-post-item -->\n\t</div>\n\t")
	})
	container := "bloghash-container"
	if optS("pyml_container") == "full-width" {
		container = "bloghash-container bloghash-container__wide"
	}
	title := opt("pyml_title")
	w("\n<div class=\"bloghash-pyml slider-overlay-1 ", escAttr(cardClasses("pyml")), "\">\n\t<div class=\"bloghash-pyml-container ", escAttr(container),
		"\">\n\t\t<div class=\"bloghash-flex-row\">\n\t\t\t<div class=\"col-xs-12\">\n\t\t\t\t<div class=\"bloghash-card-items\">\n\t\t\t\t\t<div class=\"h4 widget-title\">\n\t\t\t\t\t\t")
	if Truthy(title) {
		w("\t\t\t\t\t\t<span>", EscHTML(title.String()), "</span>\n\t\t\t\t\t\t")
	}
	w("\t\t\t\t\t</div>\n\t\t\t\t\t<div class=\"bloghash-flex-row gy-4\">\n\t\t\t\t\t\t", ksesPost(items),
		"\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t</div><!-- END .bloghash-card-items -->\n\t</div>\n</div><!-- END .bloghash-pyml -->\n")
}

func partRelatedPosts() {
	if !optB("related_posts_enable") {
		return
	}
	number := opt("related_post_number")
	if !Truthy(number) {
		number = I(3)
	}
	id := get("get_the_ID")
	notIn := NewArray()
	notIn.Push(id)
	tax := NewArray()
	tax.Push(notQuotes())
	args := Map("post_type", "post", "post_status", "publish", "posts_per_page", number, "orderby", "date", "ignore_sticky_posts", true,
		"category__in", get("wp_get_post_categories", id), "post__not_in", notIn, "tax_query", tax)
	args = applyFilters("bloghash_related_posts_query_args", args)
	ids := themeQuery(args)
	if len(ids) == 0 {
		return
	}
	col := opt("related_posts_column").String()
	items := themeLoop(ids, func() {
		w("\n\t<div class=\"col-md-", escAttr(col), " col-sm-6 col-xs-12\">\n\t\t<div class=\"bloghash-post-item style-1 end rounded\">\n\t\t\t<div class=\"bloghash-post-thumb\">\n\t\t\t\t<a href=\"",
			escURLValue(entryGetPermalink()), "\" tabindex=\"0\"></a>\n\t\t\t\t<div class=\"inner\">")
		thumbnailOf(postID(), S("full"))
		w("</div>\n\t\t\t</div><!-- END .bloghash-post-thumb -->\n\t\t\t<div class=\"bloghash-post-content\">\n\t\t\t\t\t\t\t\n\t\t\t\t<div class=\"post-category\">\n\t\t\t\t\t")
		entryMetaCategory(" ", false, categoryLimit("bloghash_pyml_category_limit"))
		w("\t\t\t\t</div>\n\n\t\t\t\t")
		templatePart("template-parts/entry/entry-header", "")
		w("\n\t\t\t\t<div class=\"entry-meta\">\n\t\t\t\t\t<div class=\"entry-meta-elements\">\n\t\t\t\t\t\t")
		entryMetaAuthor(NewArray())
		w("\t\t\t\t\t</div>\n\t\t\t\t</div><!-- END .entry-meta -->\n\n\t\t\t</div><!-- END .bloghash-post-content -->\t\t\t\n\t\t</div><!-- END .bloghash-post-item -->\n\t</div>\n\t")
	})
	title := opt("related_posts_heading")
	w("<div id=\"related_posts\" class=\"mt-5\">\n\t<div class=\"bloghash-rp slider-overlay-1\">\n\t\t<div class=\"bloghash-rp-container\">\n\t\t\t<div class=\"bloghash-flex-row\">\n\t\t\t\t<div class=\"col-xs-12\">\n\t\t\t\t\t<div class=\"bloghash-card-items\">\n\t\t\t\t\t\t<div class=\"h4 widget-title\">\n\t\t\t\t\t\t\t")
	if Truthy(title) {
		w("\t\t\t\t\t\t\t\t", EscHTML(title.String()), "\t\t\t\t\t\t\t")
	}
	w("\t\t\t\t\t\t</div>\n\t\t\t\t\t\t<div class=\"bloghash-flex-row gy-4\">\n\t\t\t\t\t\t\t", items,
		"\t\t\t\t\t\t</div>\n\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t</div><!-- END .bloghash-card-items -->\n\t\t</div>\n\t</div><!-- END .bloghash-rp -->\n</div><!-- END #related_posts -->\n")
}

func partTicker() {
	args := sectionQuery(opt("ticker_post_number"), nil, opt("ticker_category"))
	args = applyFilters("bloghash_ticker_query_args", args)
	ids := themeQuery(args)
	if len(ids) == 0 {
		return
	}
	elements := arrayCast(opt("ticker_elements"))
	kind := optS("ticker_type")
	slide := ""
	if kind == "one-ticker" {
		slide = "ticker-item"
	}
	items := themeLoop(ids, func() {
		w("\t<div class=\"", escAttr(slide), "\">\n\t\t<div class=\"ticker-slide-item\">\n\n\t\t\t")
		if isP("has_post_thumbnail") {
			w("\t\t\t<div class=\"ticker-slider-backgrounds\">\n\t\t\t\t<a href=\"", escURLValue(entryGetPermalink()), "\">\n\t\t\t\t\t")
			thumbnailOf(S("thumbnail"))
			w("\t\t\t\t</a>\n\t\t\t</div><!-- END .ticker-slider-items -->\n\t\t\t")
		}
		w("\n\t\t\t<div class=\"slide-inner\">\t\t\t\t\n\n\t\t\t\t")
		if Truthy(getP("get_the_title")) {
			w("\t\t\t\t\t<h6><a href=\"", escURLValue(entryGetPermalink()), "\">")
			loopTitle()
			w("</a></h6>\n\t\t\t\t")
		}
		w("\n\t\t\t\t")
		if Truthy(elements.Get("meta")) {
			shortMeta(false, true)
		}
		w("\n\t\t\t</div><!-- END .slide-inner -->\n\t\t</div><!-- END .ticker-slide-item -->\n\t</div><!-- END .swiper-slide -->\n\t")
	})
	title := opt("ticker_title")
	w("\n<div class=\"bloghash-ticker ", escAttr(kind), "\">\n\t<div class=\"bloghash-ticker-container bloghash-container\">\n\t\t<div class=\"bloghash-flex-row\">\n\t\t\t<div class=\"col-xs-12\">\n\t\t\t\t<div class=\"bloghash-card-items\">\n\t\t\t\t\t")
	if Truthy(title) {
		w("\t\t\t\t\t<div class=\"h4 widget-title\">\n\t\t\t\t\t\t", EscHTML(title.String()), "\t\t\t\t\t</div>\n\t\t\t\t\t")
	}
	w("\t\t\t\t\t")
	direction, dir := "left", "ltr"
	if is("is_rtl") {
		direction = "right"
	}
	w("\t\t\t\t\t")
	if kind == "one-ticker" {
		w("\t\t\t\t\t<div class=\"ticker-slider-box\">\n\t\t\t\t\t\t<div class=\"ticker-slider-wrap\" direction=\"", escAttr(direction), "\" dir=\"", escAttr(dir), "\">\n\t\t\t\t\t\t\t",
			ksesPost(items), "\t\t\t\t\t\t</div>\n\t\t\t\t\t</div>\n\t\t\t\t\t<div class=\"ticker-slider-controls\">\n\t\t\t\t\t\t<button class=\"ticker-slider-pause\"><i class=\"fas fa-pause\"></i></button>\t\t\t\t\t\t\n\t\t\t\t\t</div>\n\t\t\t\t\t")
	}
	w("\t\t\t\t</div>\n\t\t\t</div>\n\t\t</div><!-- END .ticker-slider-items -->\n\t</div>\n</div><!-- END .bloghash-ticker -->\n")
}
