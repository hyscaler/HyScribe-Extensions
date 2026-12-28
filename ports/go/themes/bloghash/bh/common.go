// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import "strings"

// inc/common.php, but its colour functions (colors.go).

func tags(pairs ...any) V { return Map(pairs...) }

func attrs(names ...string) V {
	a := NewArray()
	for _, n := range names {
		a.Set(n, NewArray())
	}
	return a
}

func allowed(names ...string) V {
	a := NewArray()
	for _, n := range names {
		a.Set(n, B(true))
	}
	return a
}

// allowedHTMLTags is bloghash_get_allowed_html_tags( $type ).
func getAllowedHTMLTags(kind string) V {
	return once("allowed "+kind, func() V {
		img := attrs("src", "alt", "width", "height", "class", "id")
		a := attrs("href", "rel", "target", "class", "role", "id")
		svgTags := func() V {
			return tags(
				"svg", allowed("class", "xmlns", "width", "height", "viewbox", "aria-hidden", "role", "focusable"),
				"path", allowed("fill", "fill-rule", "d", "transform"),
				"polygon", allowed("fill", "fill-rule", "points", "transform", "focusable"),
				"title", NewArray(),
			)
		}
		var t V
		switch kind {
		case "basic":
			t = tags("strong", NewArray(), "em", NewArray(), "b", NewArray(), "br", NewArray(), "i", attrs("class"), "img", img, "span", attrs("class"), "a", a)
		case "button":
			t = tags("strong", NewArray(), "em", NewArray(), "span", attrs("class"), "i", attrs("class"))
		case "span":
			t = tags("span", attrs("class"))
		case "icon":
			t = tags("i", NewArray(), "span", NewArray(), "img", NewArray())
		case "post":
			extra := svgTags()
			extra.Set("data-mce-style", S(""))
			extra.Set("iframe", allowed("title", "src", "width", "height", "loading", "frameborder"))
			extra.Set("time", allowed("datetime", "class"))
			base := get("wp_kses_allowed_html", S("post"))
			if base.K == Null {
				base, _ = DecodeJSON(postTagsJSON)
			}
			t = Merge(base, extra)
		case "svg":
			t = svgTags()
		default:
			t = tags("strong", NewArray(), "em", NewArray(), "b", NewArray(), "i", NewArray(), "img", img, "span", NewArray(), "a", a)
		}
		return applyFilters("bloghash_allowed_html_tags", t, S(kind))
	})
}

// kses is wp_kses( $text, $allowed ): the host takes the allowed tags as JSON.
func kses(text string, allowed V) string {
	list, ok := site.lists[allowed.A]
	if !ok {
		list = EncodeJSON(allowed)
		site.lists[allowed.A] = list
	}
	return ctx("wp_kses", S(text), S(list)).String()
}

// shortcodes is do_shortcode() or strip_shortcodes(), which both answer
// text without a bracket unchanged.
func shortcodes(name, text string) string {
	if !strings.Contains(text, "[") {
		return text
	}
	return ctx(name, S(text)).String()
}

// ksesPost is wp_kses_post( $text ).
func ksesPost(text string) string { return ctx("wp_kses_post", S(text)).String() }

// templatePartColumnClasses is bloghash_template_part_column_classes( $post_count ).
func templatePartColumnClasses(postCount V) string {
	count := max(1, postCount.Int())
	md := "3"
	switch {
	case count <= 2:
		md = "6"
	case count <= 3:
		md = "4"
	case count%4 == 0:
		md = "3"
	case count%3 == 0:
		md = "4"
	}
	return "col-md-" + md + " col-sm-6 col-xs-12"
}

// postOrTheID is the theme's `if ( ! $post_id ) $post_id = bloghash_get_the_id();`.
func postOrTheID(postID V) V {
	if !Truthy(postID) {
		return getTheID()
	}
	return postID
}

func displayed(hook string, value V, postID V) bool {
	return Truthy(applyFilters(hook, value, postID))
}

// isTopBarDisplayed is bloghash_is_top_bar_displayed().
func isTopBarDisplayed() bool {
	postID := postOrTheID(none)
	shown := opt("top_bar_enable")
	if Truthy(postID) && Truthy(shown) {
		shown = B(!Truthy(postMeta(postID, "bloghash_disable_topbar")))
	}
	if is("is_404") {
		shown = B(false)
	}
	return displayed("bloghash_is_top_bar_displayed", shown, postID)
}

func isPreloaderDisplayed() bool {
	return Truthy(applyFilters("bloghash_is_preloader_displayed", B(optB("preloader"))))
}

// isHeaderDisplayed is bloghash_is_header_displayed().
func isHeaderDisplayed() bool {
	postID := postOrTheID(none)
	shown := true
	if Truthy(postID) {
		shown = !Truthy(postMeta(postID, "bloghash_disable_header"))
	}
	return displayed("bloghash_is_header_displayed", B(shown), postID)
}

// isHeaderTransparent is bloghash_is_header_transparent( $post_id ).
func isHeaderTransparent(postID V) bool {
	postID = postOrTheID(postID)
	enabled := opt("tsp_header")
	if Truthy(enabled) && isSectionDisabled(opt("tsp_header_disable_on"), postID) {
		enabled = B(false)
	}
	if Truthy(postID) {
		switch m := postMeta(postID, "bloghash_transparent_header"); {
		case m.Is("enable"):
			enabled = B(true)
		case m.Is("disable"):
			enabled = B(false)
		}
	}
	return displayed("bloghash_transparent_header", enabled, postID)
}

// sectionDisplayed is bloghash_is_hero_displayed() and its siblings.
func sectionDisplayed(enable, on, hook string) bool {
	shown := optB(enable)
	if shown && !isSectionDisabled(opt(on), I(0)) {
		shown = false
	}
	return displayed(hook, B(shown), I(0))
}

func isHeroDisplayed() bool {
	return sectionDisplayed("enable_hero", "hero_enable_on", "bloghash_is_hero_displayed")
}

func isFeaturedLinksDisplayed() bool {
	return sectionDisplayed("enable_featured_links", "featured_links_enable_on", "bloghash_is_featured_links_displayed")
}

func isPymlDisplayed() bool {
	return sectionDisplayed("enable_pyml", "pyml_enable_on", "bloghash_is_pyml_displayed")
}

func isTickerDisplayed() bool {
	return sectionDisplayed("enable_ticker", "ticker_enable_on", "bloghash_is_ticker_displayed")
}

// isFooterDisplayed is bloghash_is_footer_displayed().
func isFooterDisplayed() bool {
	postID := postOrTheID(none)
	shown := opt("enable_footer")
	if Truthy(postID) && Truthy(shown) {
		shown = B(!Truthy(postMeta(postID, "bloghash_disable_footer")))
	}
	if is("is_404") {
		shown = B(false)
	}
	if Truthy(shown) && !site.h.Can("edit_theme_options") {
		active := false
		for i := int64(1); i <= getFooterColumnCount(); i++ {
			active = active || is("is_active_sidebar", S("bloghash-footer-"+itoa(i)))
		}
		shown = B(active)
	}
	return displayed("bloghash_is_footer_displayed", shown, postID)
}

// isCopyrightBarDisplayed is bloghash_is_copyright_bar_displayed().
func isCopyrightBarDisplayed() bool {
	postID := postOrTheID(none)
	shown := opt("enable_copyright")
	widgets := opt("copyright_widgets")
	if Truthy(shown) && widgets.K != Arr || Empty(widgets) {
		shown = B(false)
	}
	if Truthy(postID) && Truthy(shown) {
		shown = B(!Truthy(postMeta(postID, "bloghash_disable_copyright")))
	}
	if is("is_404") {
		shown = B(false)
	}
	return displayed("bloghash_is_copyright_displayed", shown, postID)
}

// isBlogCardBorderDisplayed is bloghash_is_blog_card_border_displayed().
func isBlogCardBorderDisplayed() bool {
	postID := postOrTheID(none)
	shown := opt("blog_card_border")
	if Truthy(postID) && Truthy(shown) {
		shown = B(!Truthy(postMeta(postID, "bloghash_disable_blog_card_border")))
	}
	if is("is_404") {
		shown = B(false)
	}
	return displayed("bloghash_is_blog_card_border_displayed", shown, postID)
}

// isColophonDisplayed is bloghash_is_colophon_displayed().
func isColophonDisplayed() bool {
	postID := postOrTheID(none)
	shown := true
	if !isFooterDisplayed() && !isCopyrightBarDisplayed() {
		shown = false
	}
	if is("is_404") {
		shown = false
	}
	return displayed("bloghash_is_colophon_displayed", B(shown), postID)
}

// isPageHeaderDisplayed is bloghash_is_page_header_displayed().
func isPageHeaderDisplayed() bool {
	postID := postOrTheID(none)
	shown := opt("page_header_enable")
	if Truthy(postID) && Truthy(shown) {
		shown = B(pageHeaderHasTitle() || pageHeaderHasBreadcrumbs(postID))
	} else if is("is_404") {
		shown = B(false)
	}
	if is("is_front_page") {
		shown = B(false)
	}
	return displayed("bloghash_is_page_header_displayed", shown, postID)
}

// inArrayStrict is in_array( $needle, $haystack, true ).
func inArrayStrict(needle, haystack V) bool {
	for _, x := range haystack.Values() {
		if Same(needle, x) {
			return true
		}
	}
	return false
}

// isSectionDisabled is bloghash_is_section_disabled( $disabled_on, $post_id ).
func isSectionDisabled(on, postID V) bool {
	switch {
	case is("is_front_page") && inArrayStrict(S("home"), on):
		return true
	case is("is_home") && inArrayStrict(S("posts_page"), on):
		return true
	case is("is_search") && inArrayStrict(S("search"), on):
		return true
	case is("is_archive") && inArrayStrict(S("archive"), on):
		return true
	case is("is_404") && inArrayStrict(I(404), on):
		return true
	case (is("is_singular") || !Empty(postID)) && !is("is_front_page"):
		if Empty(postID) {
			postID = getTheID()
		}
		return inArrayStrict(get("get_post_type", I(postID.Int())), on)
	}
	return false
}

// pageHasPluginBody is bloghash_page_has_plugin_body(): none of the plugins it asks about runs on HyScribe.
func pageHasPluginBody() bool {
	return Truthy(applyFilters("bloghash_page_has_plugin_body", B(false), get("get_queried_object_id")))
}
