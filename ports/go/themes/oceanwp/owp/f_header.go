// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import "strings"

// The page header, its title and subheading, the taxonomy description and
// the breadcrumbs' hook, from inc/helpers.php, and their templates.

// registerFrame adds the callbacks of inc/helpers.php this area ports.
func registerFrame() {
	// inc/helpers.php:2077
	action("ocean_page_header", 10, 1, func([]V) { oceanwpPageHeaderTemplate() })
	// inc/helpers.php:2366
	action("ocean_before_content_inner", 10, 1, func([]V) { oceanwpTaxDescription() })
	// inc/helpers.php:2423
	action("ocean_breadcrumbs_main", 10, 1, func([]V) { oceanBreadcrumbsView() })
	// inc/helpers.php:4000
	action("ocean_footer", 10, 1, func([]V) { oceanwpFooterTemplate() })
	// inc/breadcrumbs.php, included on after_setup_theme at 4.
	fRegisterBreadcrumbs()
	fHeaderTemplates()
	fFooterTemplates()
	fOtherTemplates()
}

// oceanwpPageHeaderTemplate is oceanwp_page_header_template().
func oceanwpPageHeaderTemplate() {
	if is("is_singular", S("post")) {
		templatePart(oceanSinglePostHeaderTemplate().String(), "")
	} else {
		templatePart("partials/page-header", "")
	}
}

// oceanwpHasPageHeader is oceanwp_has_page_header().
func oceanwpHasPageHeader() bool {
	ret := true
	style := oceanwpPageHeaderStyle()
	if !Same(mod("ocean_page_title_display", true), B(true)) ||
		Loose(S("hide-all-devices"), mod("ocean_page_header_visibility", false)) ||
		style == "hidden" ||
		is("is_page_template", S("templates/landing.php")) {
		ret = false
	}
	return Truthy(applyFilters("ocean_display_page_header", B(ret)))
}

// oceanwpHasPageHeaderHeading is oceanwp_has_page_header_heading().
func oceanwpHasPageHeaderHeading() bool {
	return Truthy(applyFilters("ocean_display_page_header_heading", B(true)))
}

// oceanwpPageHeaderStyle is oceanwp_page_header_style(): false, its default, reads as "".
func oceanwpPageHeaderStyle() string {
	style := mod("ocean_page_header_style", false)
	if Loose(B(true), mod("ocean_blog_single_featured_image_title", false)) &&
		is("is_singular", S("post")) &&
		is("has_post_thumbnail") {
		style = S("background-image")
	}
	if Loose(S("default"), style) {
		style = S("")
	}
	return applyFilters("ocean_page_header_style", style).String()
}

// oceanwpHasPageTitle is oceanwp_has_page_title(): the page header's title.
func oceanwpHasPageTitle() string {
	title := none
	postID := oceanwpPostId()
	switch {
	case is("is_front_page") && !is("is_singular", S("page")):
		if desc := get("get_bloginfo", S("description")); Truthy(desc) {
			title = desc
		} else {
			title = S(escHTML__("Recent Posts"))
		}
	case is("is_home") && !is("is_singular", S("page")):
		title = get("get_the_title", getOption("page_for_posts", B(true)))
	case is("is_search"):
		// $wp_query->found_posts.
		title = S(`<span id="search-results-count">` + get("found_posts").String() + `</span> ` + escHTML__("Search Results Found"))
	case is("is_archive"):
		switch {
		case is("is_author"):
			title = get("get_the_archive_title")
		case is("is_post_type_archive"):
			title = get("post_type_archive_title", S(""), B(false))
		case is("is_day"):
			title = S(sprintf(escHTML__("Daily Archives: %s"), get("get_the_date").String()))
		case is("is_month"):
			title = S(sprintf(escHTML__("Monthly Archives: %s"), get("get_the_date", S(EscHTML(x("F Y", "Page title monthly archives date format")))).String()))
		case is("is_year"):
			title = S(sprintf(escHTML__("Yearly Archives: %s"), get("get_the_date", S(EscHTML(x("Y", "Page title yearly archives date format")))).String()))
		default:
			title = get("single_term_title", S(""), B(false))
			if !Truthy(title) {
				title = get("get_the_title", postID)
			}
		}
	case is("is_404"):
		title = S(escHTML__("404: Page Not Found"))
	case Truthy(postID):
		switch {
		case is("is_singular", S("page")) || is("is_singular", S("attachment")):
			title = get("get_the_title", postID)
		case is("is_singular", S("post")):
			if Loose(S("post-title"), mod("ocean_blog_single_page_header_title", "blog")) {
				title = get("get_the_title")
			} else {
				title = S(escHTML__("Blog"))
			}
		default:
			title = get("get_the_title", postID)
		}
	}
	if !Truthy(title) {
		title = get("get_the_title")
	}
	return applyFilters("ocean_title", title).String()
}

// oceanwpGetPageSubheading is oceanwp_get_page_subheading(). A search
// with search_key in the query string reads s from it in PHP; the port
// reads the query's search term, as PHP does without it.
func oceanwpGetPageSubheading() V {
	sub := none
	switch {
	case is("is_search"):
		term := get("get_search_query", B(false)).String()
		sub = S(escHTML__("You searched for:") + " &quot;" + EscHTML(term) + "&quot;")
	case is("is_author"):
		sub = S(escHTML__("This author has written") + " " + get("get_the_author_posts").String() + " " + escHTML__("articles"))
	case is("is_post_type_archive"):
		sub = get("get_the_archive_description")
	}
	return applyFilters("ocean_post_subheading", sub)
}

// oceanwpGetTaxDescription is oceanwp_get_tax_description().
func oceanwpGetTaxDescription() V {
	desc := none
	if is("is_category") || is("is_tag") {
		desc = get("term_description")
	}
	return applyFilters("ocean_tax_description", desc)
}

// oceanwpTaxDescription is oceanwp_tax_description() (helpers.php has CRLF lines).
func oceanwpTaxDescription() {
	desc := oceanwpGetTaxDescription()
	if !Truthy(desc) {
		return
	}
	w("\r\n\t\t\t<div class=\"clr tax-desc\">\r\n\t\t\t\t", fDoShortcode(desc.String()), "\t\t\t</div>\r\n\r\n\t\t\t")
}

// oceanwpHasBreadcrumbs is oceanwp_has_breadcrumbs().
func oceanwpHasBreadcrumbs() bool {
	ret := true
	if !Loose(B(true), mod("ocean_breadcrumbs", true)) {
		ret = false
	}
	return Truthy(applyFilters("ocean_display_breadcrumbs", B(ret)))
}

// oceanBreadcrumbsView is ocean_breadcrumbs_view(); its WooCommerce branch is left out.
func oceanBreadcrumbsView() {
	if !oceanwpHasBreadcrumbs() || is("is_front_page") {
		return
	}
	oceanwpBreadcrumbTrail(NewArray())
}

// fDoShortcode is do_shortcode(): text without a bracket comes back as it is.
func fDoShortcode(s string) string {
	if !strings.Contains(s, "[") {
		return s
	}
	return ctx("do_shortcode", S(s)).String()
}

// fCmp is PHP 8's <=> between two scalars.
func fCmp(a, b V) int {
	num := func(v V) (float64, bool) {
		switch v.K {
		case Int, Float:
			return v.Float(), true
		case Str:
			return numericString(v.S)
		}
		return 0, false
	}
	three := func(x, y float64) int {
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	}
	if a.K == Null && b.K == Str {
		return strings.Compare("", b.S)
	}
	if b.K == Null && a.K == Str {
		return strings.Compare(a.S, "")
	}
	if a.K == Bool || b.K == Bool || a.K == Null || b.K == Null {
		x, y := 0, 0
		if Truthy(a) {
			x = 1
		}
		if Truthy(b) {
			y = 1
		}
		return x - y
	}
	fa, oka := num(a)
	fb, okb := num(b)
	if oka && okb {
		return three(fa, fb)
	}
	return strings.Compare(a.String(), b.String())
}

// fInArrayStrict is in_array( $needle, $haystack, true ).
func fInArrayStrict(needle, haystack V) bool {
	for _, v := range haystack.Values() {
		if Same(needle, v) {
			return true
		}
	}
	return false
}

// fHeaderTemplates adds the page header templates.
func fHeaderTemplates() {
	template("partials/page-header.php", func() {
		if !oceanwpHasPageHeader() {
			return
		}
		classes := []string{"page-header"}
		style := oceanwpPageHeaderStyle()
		if style != "" && style != "0" {
			classes = append(classes, style+"-page-header")
		}
		visibility := mod("ocean_page_header_visibility", "all-devices")
		if !visibility.Is("all-devices") {
			classes = append(classes, visibility.String())
		}
		heading := mod("ocean_page_header_heading_tag", "h1")
		if !Truthy(heading) {
			heading = S("h1")
		}
		heading = applyFilters("ocean_page_header_heading", heading)
		w("\r\n")
		do("ocean_before_page_header")
		w("\r\n<header class=\"")
		w(escAttr(strings.Join(classes, " ")))
		w("\">\r\n\r\n\t")
		do("ocean_before_page_header_inner")
		w("\r\n\t<div class=\"container clr page-header-inner\">\r\n\r\n\t\t")
		if oceanwpHasPageHeaderHeading() {
			w("\r\n\t\t\t<")
			w(escAttr(heading.String()))
			w(" class=\"page-header-title clr\"")
			if !is("is_singular", S("post")) {
				oceanwpSchemaMarkup("headline")
			}
			w(">")
			w(ctx("wp_kses_post", S(oceanwpHasPageTitle())).String())
			w("</")
			w(escAttr(heading.String()))
			w(">\r\n\r\n\t\t\t")
			templatePart("partials/page-header-subheading", "")
			w("\r\n\t\t")
		}
		w("\r\n\t\t")
		do("ocean_breadcrumbs_main")
		w("\r\n\t</div><!-- .page-header-inner -->\r\n\r\n\t")
		oceanwpPageHeaderOverlay()
		w("\r\n\t")
		do("ocean_after_page_header_inner")
		w("\r\n</header><!-- .page-header -->\r\n\r\n")
		do("ocean_after_page_header")
	})

	template("partials/page-header-subheading.php", func() {
		sub := oceanwpGetPageSubheading()
		if !Truthy(sub) {
			return
		}
		w("\n\t<div class=\"clr page-subheading\">\n\t\t")
		if is("is_search") {
			w(ctx("wp_kses_post", sub).String())
		} else {
			w(fDoShortcode(sub.String()))
		}
		w("\t</div><!-- .page-subheading -->\n\n")
	})
}
