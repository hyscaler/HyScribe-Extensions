// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import "strings"

// The blog, comment and pagination helpers of inc/helpers.php (lines 2660
// to 3920), with its theme branding, block template, link format and rich
// text helpers.

// registerContent adds the hooks of inc/helpers.php in this area, in its order.
func registerContent() {
	// inc/helpers.php:3396
	filter("ocean_header_style", 10, 1, func(a []V) V { return oceanSingleBlogHeaderStyle(bArg(a, 0)) })
	// inc/helpers.php:3601
	filter("comment_form_default_fields", 10, 1, func(a []V) V { return oceanwpModifyCommentFormFields(bArg(a, 0)) })
	registerContentTemplateHelpers()
	bTemplates()
	bEntryTemplates()
	bSingleTemplates()
}

// bArg is a hook's argument n, null when not given.
func bArg(a []V, n int) V {
	if n < len(a) {
		return a[n]
	}
	return none
}

// The theme's global $oceanwp_count: index.php runs in the global scope.
func bCount() V         { return site.values["oceanwp_count"] }
func bSetCount(n int64) { site.values["oceanwp_count"] = I(n) }

// oceanwpBlogWrapClasses is oceanwp_blog_wrap_classes(), which index.php
// calls without classes.
func oceanwpBlogWrapClasses() {
	style := oceanwpBlogEntryStyle()
	list := List("entries", "clr")
	if Loose(style, S("grid-entry")) {
		list.Push(S("oceanwp-row"))
		if oceanwpBlogGridStyle() == "masonry" {
			list.Push(S("blog-masonry-grid"))
		} else {
			list.Push(S("blog-grid"))
		}
	}
	columns := mod("ocean_blog_grid_columns", 2)
	tablet := mod("ocean_blog_grid_columns_tablet", 2)
	if Empty(tablet) {
		tablet = I(columns.Int())
	}
	tablet = applyFilters("ocean_blog_entry_columns_tablet", tablet)
	mobile := mod("ocean_blog_grid_columns_mobile", 1)
	if Empty(mobile) {
		mobile = tablet
	}
	mobile = applyFilters("ocean_blog_entry_columns_mobile", mobile)
	if !Empty(tablet) {
		list.Push(S("tablet-col"))
		list.Push(S("tablet-" + tablet.String() + "-col"))
	}
	if !Empty(mobile) {
		list.Push(S("mobile-col"))
		list.Push(S("mobile-" + mobile.String() + "-col"))
	}
	if oceanwpBlogEntryEqualHeights() {
		list.Push(S("blog-equal-heights"))
	}
	if Loose(S("infinite_scroll"), oceanwpBlogPaginationStyle()) {
		list.Push(S("infinite-scroll-wrap"))
	}
	if Loose(S("load_more"), oceanwpBlogPaginationStyle()) {
		list.Push(S("load-more-wrap"))
	}
	out := applyFilters("ocean_blog_wrap_classes", list)
	if out.IsArray() {
		out = S(bImplode(" ", out))
	}
	w(escAttr(out.String()))
}

func oceanwpPostEntryClasses() V {
	classes := NewArray()
	style := oceanwpBlogEntryStyle()
	classes.Push(S("blog-entry"))
	classes.Push(S("clr"))
	if oceanwpBlogGridStyle() == "masonry" {
		classes.Push(S("isotope-entry"))
	}
	if Loose(style, S("grid-entry")) {
		classes.Push(S("col"))
		classes.Push(S(oceanwpGridClass(oceanwpBlogEntryColumns().String())))
		if c := bCount(); Truthy(c) {
			classes.Push(S("col-" + c.String()))
		}
	}
	id := bID()
	if !is("has_post_thumbnail") &&
		Loose(S(""), bMeta(id, "ocean_post_self_hosted_shortcode")) &&
		Loose(S(""), bMeta(id, "ocean_post_oembed")) {
		classes.Push(S("no-featured-image"))
	}
	if Loose(S("infinite_scroll"), oceanwpBlogPaginationStyle()) || Loose(S("load_more"), oceanwpBlogPaginationStyle()) {
		classes.Push(S("item-entry"))
	}
	classes.Push(style)
	return applyFilters("ocean_blog_entry_classes", classes)
}

// bOr is `$v ? $v : $def`.
func bOr(v V, def string) V {
	if Truthy(v) {
		return v
	}
	return S(def)
}

func oceanwpBlogEntryStyle() V {
	return applyFilters("ocean_blog_entry_style", bOr(mod("ocean_blog_style", "large-entry"), "large-entry"))
}

func oceanwpBlogEntryImagesSize() V {
	return applyFilters("ocean_blog_entry_images_size", bOr(mod("ocean_blog_grid_images_size", "medium"), "medium"))
}

func oceanwpBlogGridStyle() string {
	return applyFilters("ocean_blog_grid_style", bOr(mod("ocean_blog_grid_style", "fit-rows"), "fit-rows")).String()
}

func oceanwpBlogEntryEqualHeights() bool {
	if !Truthy(mod("ocean_blog_grid_equal_heights", false)) {
		return false
	}
	return Loose(S("grid-entry"), oceanwpBlogEntryStyle()) && oceanwpBlogGridStyle() != "masonry"
}

func oceanwpBlogEntryColumns() V {
	columns := mod("ocean_blog_grid_columns", 2)
	if !Truthy(columns) {
		columns = I(2)
	}
	return applyFilters("ocean_blog_entry_columns_desktop", columns)
}

// bPostID is `$post_id ? $post_id : get_the_ID()`.
func bPostID(postID V) int64 {
	if Truthy(postID) {
		return postID.Int()
	}
	return bID()
}

func oceanwpGalleryIsLightboxEnabled() bool {
	has := bMeta(bID(), "ocean_gallery_link_images")
	perf := mod("ocean_performance_lightbox", "enabled")
	return Loose(S("on"), has) && perf.Is("enabled")
}

func oceanwpGetPostMedia(postID V) V {
	id := bPostID(postID)
	video := S("")
	if m := bMeta(id, "ocean_post_video_embed"); Truthy(m) {
		video = m
	} else if m := bMeta(id, "ocean_post_self_hosted_media"); Truthy(m) {
		video = m
	} else if m := bMeta(id, "ocean_post_oembed"); Truthy(m) {
		video = m
	}
	return applyFilters("ocean_get_post_video", video)
}

func oceanwpBlogEntryElementsPositioning() V {
	sections := mod("ocean_blog_entry_elements_positioning", List("featured_image", "title", "meta", "content", "read_more"))
	return applyFilters("ocean_blog_entry_elements_positioning", bSections(sections))
}

func oceanwpBlogEntryMeta() V {
	sections := mod("ocean_blog_entry_meta", List("author", "date", "categories", "comments"))
	return applyFilters("ocean_blog_entry_meta", bSections(sections))
}

func oceanwpBlogSingleElementsPositioning() V {
	sections := mod("ocean_blog_single_elements_positioning", List("featured_image", "title", "meta", "content", "tags", "social_share", "next_prev", "author_box", "related_posts", "single_comments"))
	return applyFilters("ocean_blog_single_elements_positioning", bSections(sections))
}

func oceanwpBlogSingleMeta() V {
	sections := mod("ocean_blog_single_meta", List("author", "date", "categories", "comments"))
	return applyFilters("ocean_blog_single_meta", bSections(sections))
}

// oceanSingleBlogHeaderStyle filters ocean_header_style.
func oceanSingleBlogHeaderStyle(style V) V {
	header := mod("ocean_blog_single_header_type", "")
	if is("is_single") && bPostType().Is("post") && !Empty(header) {
		style = header
	}
	return style
}

func oceanPostReadingTime(postID V, applyWordCountFilter bool) V {
	id := bPostID(postID)
	content := ""
	if !is("post_password_required", I(id)) {
		content = get("get_post_field", S("post_content"), I(id)).String()
	}
	text := bStripAllTags(bStripShortcodes(content))
	words := I(int64(len(bSplitWords(text, -1, bIsSpace))))
	if applyWordCountFilter {
		words = applyFilters("ocean_post_reading_word_count", words)
	}
	perMinute := applyFilters("oceanwp_post_reading_time_words_per_minute", I(200))
	minutes := I(0)
	if d := perMinute.Num().Float(); d != 0 {
		q := words.Num().Float() / d
		c := int64(q)
		if float64(c) < q {
			c++
		}
		if c < 0 {
			c = -c
		}
		minutes = I(c)
	}
	return applyFilters("oceanwp_post_reading_time", minutes)
}

func oceanReadingTime() {
	t := oceanPostReadingTime(none, false)
	w(sprintf(n("%s min read", "%s mins read", t.Int()), bNumberFormatI18n(t.Int())))
}

func oceanwpModifyCommentFormFields(fields V) V {
	if !fields.IsArray() {
		fields = NewArray()
	}
	commenter := get("wp_get_current_commenter")
	req := Truthy(getOption("require_name_email", B(false)))
	labels := oceanwpIsAccessibilityFeatureEnabled("ocean_display_comment_form_label", none)
	name := oceanwpThemeStrings("owp-string-comment-name")
	email := oceanwpThemeStrings("owp-string-comment-email")
	website := oceanwpThemeStrings("owp-string-comment-website")
	required := ""
	if req {
		required = " required aria-required=\"true\""
	}
	author := escAttr(commenter.Get("comment_author").String())
	mail := escAttr(commenter.Get("comment_author_email").String())
	url := escAttr(commenter.Get("comment_author_url").String())
	if labels {
		authorLabel, emailLabel := name, email
		if req {
			authorLabel += " <span class=\"required\">*</span>"
			emailLabel += " <span class=\"required\">*</span>"
		}
		fields.Set("author", S("<div class=\"comment-form-author\"><label for=\"author\" class=\"comment-form-visible-label\">"+authorLabel+"</label><input type=\"text\" name=\"author\" id=\"author\" value=\""+author+"\" size=\"22\" tabindex=\"0\" autocomplete=\"name\""+required+" class=\"input-name\" /></div>"))
		fields.Set("email", S("<div class=\"comment-form-email\"><label for=\"email\" class=\"comment-form-visible-label\">"+emailLabel+"</label><input type=\"email\" name=\"email\" id=\"email\" value=\""+mail+"\" size=\"22\" tabindex=\"0\" autocomplete=\"email\""+required+" class=\"input-email\" /></div>"))
		fields.Set("url", S("<div class=\"comment-form-url\"><label for=\"url\" class=\"comment-form-visible-label\">"+website+"</label><input type=\"url\" name=\"url\" id=\"url\" value=\""+url+"\" size=\"22\" tabindex=\"0\" autocomplete=\"url\" class=\"input-website\" /></div>"))
	} else {
		authorLabel, emailLabel := name, email
		if req {
			authorLabel = oceanwpThemeStrings("owp-string-comment-name-req")
			emailLabel = oceanwpThemeStrings("owp-string-comment-email-req")
		}
		fields.Set("author", S("<div class=\"comment-form-author\"><label for=\"author\" class=\"screen-reader-text\">"+escHTML__("Enter your name or username to comment")+"</label><input type=\"text\" name=\"author\" id=\"author\" value=\""+author+"\" placeholder=\""+escAttr(authorLabel)+"\" size=\"22\" tabindex=\"0\""+required+" class=\"input-name\" /></div>"))
		fields.Set("email", S("<div class=\"comment-form-email\"><label for=\"email\" class=\"screen-reader-text\">"+escHTML__("Enter your email address to comment")+"</label><input type=\"text\" name=\"email\" id=\"email\" value=\""+mail+"\" placeholder=\""+escAttr(emailLabel)+"\" size=\"22\" tabindex=\"0\""+required+" class=\"input-email\" /></div>"))
		fields.Set("url", S("<div class=\"comment-form-url\"><label for=\"url\" class=\"screen-reader-text\">"+escHTML__("Enter your website URL (optional)")+"</label><input type=\"text\" name=\"url\" id=\"url\" value=\""+url+"\" placeholder=\""+escAttr(website)+"\" size=\"22\" tabindex=\"0\" class=\"input-website\" /></div>"))
	}
	return applyFilters("ocean_post_comment_form_fields", fields)
}

// bIcon is oceanwp_icon( $icon, false ).
func bIcon(name string) string { return oceanwpIcon(name, "", "", "", true, false) }

// bAngles are the previous and next arrows, swapped on a right to left site.
func bAngles() (string, string) {
	if is("is_rtl") {
		return bIcon("angle_right"), bIcon("angle_left")
	}
	return bIcon("angle_left"), bIcon("angle_right")
}

// bEntityDecode is html_entity_decode() of the entities esc_url() writes.
func bEntityDecode(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	return strings.NewReplacer("&#038;", "&", "&#38;", "&", "&amp;", "&", "&#039;", "'", "&#39;", "'", "&quot;", "\"", "&lt;", "<", "&gt;", ">").Replace(s)
}

// oceanwpPagination is oceanwp_pagination( $query ) of the main query, as
// it prints it: the query argument stands for the main one.
func oceanwpPagination(query V) string {
	prev, next := bAngles()
	total := bMaxNumPages()
	if total <= 1 {
		return ""
	}
	current := get("get_query_var", S("paged"))
	if !Truthy(current) {
		current = get("get_query_var", S("page"))
		if !Truthy(current) {
			current = I(1)
		}
	}
	if !(current.Num().Float() > 1) {
		current = I(1)
	}
	format := "&paged=%#%"
	if Truthy(getOption("permalink_structure", B(false))) {
		if is("is_page") {
			format = "page/%#%/"
		} else {
			format = "/%#%/"
		}
	}
	base := strings.ReplaceAll(bEntityDecode(get("get_pagenum_link", I(999999999)).String()), "999999999", "%#%")
	args := applyFilters("ocean_pagination_args", Map(
		"base", base,
		"format", format,
		"current", current,
		"total", I(total),
		"mid_size", 3,
		"type", "list",
		"prev_text", "<span class=\"screen-reader-text\">"+escHTML__("Go to the previous page")+"</span>"+prev,
		"next_text", "<span class=\"screen-reader-text\">"+escHTML__("Go to the next page")+"</span>"+next,
	))
	return "<div class=\"oceanwp-pagination clr\">" + tag("paginate_links", args) + "</div>"
}

// bNewer and bOlder are the posts links of the next and previous pages.
func bNewer() string {
	return get("get_previous_posts_link", S("<span aria-hidden=\"true\">&larr;</span> "+escHTML__("Newer Posts"))).String()
}

func bOlder() string {
	return get("get_next_posts_link", S(escHTML__("Older Posts")+" <span aria-hidden=\"true\">&rarr;</span>")).String()
}

// oceanwpPagejump is oceanwp_pagejump(), as it prints it.
func oceanwpPagejump(pages V, rng int64) string {
	if bMaxNumPages() <= 1 {
		return ""
	}
	out := "<div class=\"page-jump clr\">" +
		"<div class=\"alignleft newer-posts\">" + bNewer() + "</div>" +
		"<div class=\"alignright older-posts\">" + bOlder() + "</div>" +
		"</div>"
	return bKsesPost(out)
}

func oceanwpInfiniteScroll(typ string) {
	last := oceanwpTmTranslation("ocean_blog_infinite_scroll_last_text", mod("ocean_blog_infinite_scroll_last_text", nil))
	last = bOr(last, escHTML__("End of content"))
	errText := oceanwpTmTranslation("ocean_blog_infinite_scroll_error_text", mod("ocean_blog_infinite_scroll_error_text", nil))
	errText = bOr(errText, escHTML__("No more pages to load"))
	out := "<div class=\"scroller-status\">" +
		"<div class=\"loader-ellips infinite-scroll-request\">" +
		"<span class=\"loader-ellips__dot\"></span>" +
		"<span class=\"loader-ellips__dot\"></span>" +
		"<span class=\"loader-ellips__dot\"></span>" +
		"<span class=\"loader-ellips__dot\"></span>" +
		"</div>" +
		"<p class=\"scroller-status__message infinite-scroll-last\">" + last.String() + "</p>" +
		"<p class=\"scroller-status__message infinite-scroll-error\">" + errText.String() + "</p>" +
		"</div>" +
		"<div class=\"infinite-scroll-nav clr\">" +
		"<div class=\"alignleft newer-posts\">" + bNewer() + "</div>" +
		"<div class=\"alignright older-posts\">" + bOlder() + "</div>" +
		"</div>"
	w(bKsesPost(applyFilters("oceanwp_infinite_scroll_output", S(out)).String()))
}

func oceanwpLoadMorePagination() {
	more := oceanwpTmTranslation("oceanwp_blog_load_more_text", mod("oceanwp_blog_load_more_text", nil))
	more = bOr(more, escHTML__("Load More"))
	noMore := oceanwpTmTranslation("oceanwp_blog_no_more_posts_text", mod("oceanwp_blog_no_more_posts_text", nil))
	noMore = bOr(noMore, escHTML__("No more posts to load"))
	out := "<div class=\"load-more-post load-more-pagination\">" +
		"<button class=\"load-more-button button\">" + EscHTML(more.String()) + "</button>" +
		"<p class=\"load-more-status__message load-more-eror\">" + EscHTML(noMore.String()) + "</p>" +
		"<div class=\"load-more-nav clr\">" +
		"<div class=\"alignleft newer-posts\">" + bNewer() + "</div>" +
		"<div class=\"alignright older-posts\">" + bOlder() + "</div>" +
		"</div>" +
		"</div>"
	w(bKsesPost(applyFilters("oceanwp_load_more_pagination_output", S(out)).String()))
}

func oceanwpBlogPagination() {
	blogStyle := mod("ocean_blog_style", "large-entry")
	style := mod("ocean_blog_pagination_style", "standard")
	if is("is_category") {
		term := get("get_query_var", S("cat"))
		data := optionIfGranted("category_"+term.String(), B(false))
		termPagination := ""
		if data.Isset("oceanwp_term_pagination") && !Loose(S(""), data.Get("oceanwp_term_pagination")) {
			termPagination = data.Get("oceanwp_term_pagination").String()
		}
		if termPagination != "" && termPagination != "0" {
			style = S(termPagination)
		}
	}
	infinite := "standard"
	if Loose(S("grid-entry"), blogStyle) {
		infinite = "standard-grid"
	}
	switch {
	case Loose(S("infinite_scroll"), style):
		oceanwpInfiniteScroll(infinite)
	case Loose(S("load_more"), style):
		oceanwpLoadMorePagination()
	case Loose(style, S("next_prev")):
		w(oceanwpPagejump(S(""), 4))
	default:
		w(oceanwpPagination(none))
	}
}

func oceanwpBlogPaginationStyle() V {
	return applyFilters("ocean_blog_pagination_style", mod("ocean_blog_pagination_style", "standard"))
}

func oceanwpExcerpt(length V) V {
	id := bID()
	out := S("")
	if id > 0 && is("post_password_required") {
		out = get("get_the_excerpt")
	} else if id > 0 && is("has_excerpt") {
		out = get("get_post_field", S("post_excerpt"), I(id), S("raw"))
	} else if id > 0 {
		content := get("get_post_field", S("post_content"), I(id), S("raw")).String()
		if strings.Index(content, "<!--more-->") > 0 {
			out = applyFilters("the_content", get("get_the_content"))
		} else {
			out = bTrimWords(bStripShortcodes(content), length.Int(), none)
		}
	}
	return applyFilters("oceanwp_excerpt", out)
}

// oceanIsBlockTemplate is ocean_is_block_template( $get_id ): a post whose
// content parses to blocks. A first block without a name counts, as the
// theme compares its null name with an empty string.
func oceanIsBlockTemplate(getID V) bool {
	// get_post() of an ID that is not a positive number is null in PHP,
	// where get_post_field() of 0 would read the global post instead.
	if !Truthy(getID) || getID.Int() <= 0 {
		return false
	}
	return get("get_post_field", S("post_content"), I(getID.Int()), S("raw")).String() != ""
}

func oceanLinkPostUrl(id int64) V {
	ext := bMeta(id, "ocean_link_format")
	link := get("get_permalink", I(id))
	if Truthy(ext) {
		link = ext
	}
	return applyFilters("ocean_link_post_url", link)
}

func oceanLinkPostUrlTarget(id int64) V {
	target := bMeta(id, "ocean_link_format_target")
	out := ""
	if target.Is("blank") {
		out = "_" + target.S
	}
	return applyFilters("ocean_link_post_url_target", S(out))
}

func oceanwpRichTextAllowsStyle() bool {
	allowed := !InArray("do_not_allow", get("map_meta_cap", S("unfiltered_html"), I(0)))
	return Truthy(applyFilters("oceanwp_rich_text_allow_style", B(allowed)))
}

// bTrue is an array of attributes allowed with true.
func bTrue(names ...string) V {
	a := NewArray()
	for _, n := range names {
		a.Set(n, B(true))
	}
	return a
}

// bUnion is PHP's array union `$a + $b + ...`.
func bUnion(arrays ...V) V {
	out := NewArray()
	for _, a := range arrays {
		for i, k := range keysOf(a) {
			if !out.Exists(k) {
				out.Set(k, a.A.Vals[i])
			}
		}
	}
	return out
}

// bGlobalAttributes is _wp_add_global_attributes() of WordPress 7.1.
func bGlobalAttributes(value V) V {
	global := bTrue("aria-controls", "aria-current", "aria-describedby", "aria-details", "aria-expanded",
		"aria-hidden", "aria-label", "aria-labelledby", "aria-live", "class", "data-*", "dir", "hidden",
		"id", "lang", "style", "tabindex", "title", "role", "xml:lang")
	if value.K == Bool && value.I == 1 {
		value = NewArray()
	}
	if value.IsArray() {
		return Merge(value, global)
	}
	return value
}

func oceanwpRichTextAllowedHtml() V {
	presentation := bTrue("class", "id", "style", "role", "aria-hidden", "aria-label", "aria-labelledby",
		"focusable", "transform", "fill", "fill-opacity", "fill-rule", "clip-rule", "clip-path", "mask",
		"opacity", "stroke", "stroke-width", "stroke-linecap", "stroke-linejoin", "stroke-miterlimit",
		"stroke-dasharray", "stroke-dashoffset", "stroke-opacity", "vector-effect", "color", "display", "visibility")
	size := bTrue("x", "y", "width", "height")
	svg := NewArray()
	svg.Set("svg", bUnion(presentation, size, bTrue("xmlns", "xmlns:xlink", "viewbox", "preserveaspectratio", "version")))
	svg.Set("g", presentation.Copy())
	svg.Set("defs", presentation.Copy())
	svg.Set("symbol", bUnion(presentation, size, bTrue("viewbox", "preserveaspectratio")))
	svg.Set("use", bUnion(presentation, size, bTrue("href")))
	svg.Set("title", bTrue("id"))
	svg.Set("desc", bTrue("id"))
	svg.Set("path", bUnion(presentation, bTrue("d", "pathlength")))
	svg.Set("circle", bUnion(presentation, bTrue("cx", "cy", "r")))
	svg.Set("ellipse", bUnion(presentation, bTrue("cx", "cy", "rx", "ry")))
	svg.Set("line", bUnion(presentation, bTrue("x1", "y1", "x2", "y2")))
	svg.Set("rect", bUnion(presentation, size, bTrue("rx", "ry")))
	svg.Set("polygon", bUnion(presentation, bTrue("points")))
	svg.Set("polyline", bUnion(presentation, bTrue("points")))
	svg.Set("text", bUnion(presentation, size, bTrue("dx", "dy", "text-anchor", "dominant-baseline", "font-family", "font-size", "font-weight")))
	svg.Set("tspan", bUnion(presentation, size, bTrue("dx", "dy", "text-anchor", "font-size", "font-weight")))
	svg.Set("lineargradient", bTrue("id", "x1", "y1", "x2", "y2", "gradientunits", "gradienttransform", "spreadmethod"))
	svg.Set("radialgradient", bTrue("id", "cx", "cy", "r", "fx", "fy", "gradientunits", "gradienttransform", "spreadmethod"))
	svg.Set("stop", bTrue("offset", "stop-color", "stop-opacity", "style", "class"))
	svg.Set("clippath", bUnion(presentation, bTrue("clippathunits")))
	svg.Set("mask", bUnion(presentation, size, bTrue("maskunits")))

	allowed := Merge(get("wp_kses_allowed_html", S("post")), svg)
	fields := [][]string{
		{"form", "action", "accept", "accept-charset", "autocomplete", "enctype", "method", "name", "novalidate", "target"},
		{"input", "type", "name", "value", "placeholder", "checked", "disabled", "readonly", "required", "autocomplete", "inputmode", "min", "max", "step", "minlength", "maxlength", "size", "pattern", "multiple", "accept", "list", "form", "alt"},
		{"select", "name", "multiple", "required", "disabled", "size", "autocomplete", "form"},
		{"option", "value", "selected", "disabled", "label"},
		{"optgroup", "label", "disabled"},
		{"datalist"},
		{"textarea", "placeholder", "required", "minlength", "maxlength", "autocomplete", "wrap", "form"},
		{"button", "form"},
	}
	for _, f := range fields {
		current := NewArray()
		if c := allowed.Get(f[0]); c.IsArray() {
			current = c
		}
		allowed.Set(f[0], bGlobalAttributes(Merge(current, bTrue(f[1:]...))))
	}
	if oceanwpRichTextAllowsStyle() {
		allowed.Set("style", bTrue("media", "id"))
	}
	return applyFilters("oceanwp_rich_text_allowed_html", allowed)
}

func oceanwpKsesRichText(content string) string {
	return ctx("wp_kses", S(content), oceanwpRichTextAllowedHtml()).String()
}
