// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import (
	"regexp"
	"strings"
)

// inc/helpers.php.

// postMeta is get_post_meta( $id, $key, true ).
func postMeta(id V, key string) V {
	v, err := site.h.Meta(id.Int(), key)
	if site.fail("get_post_meta", err) {
		return S("")
	}
	return v
}

// implode is implode( $sep, $list ).
func implode(sep string, list V) string {
	parts := make([]string, 0, list.Len())
	for _, v := range list.Values() {
		parts = append(parts, v.String())
	}
	return strings.Join(parts, sep)
}

func trim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0B") }

// enabledKeys is array_keys( $elements, true, true ).
func enabledKeys(elements V) V {
	out := NewArray()
	for i, k := range keysOf(elements) {
		if Same(elements.A.Vals[i], B(true)) {
			out.Push(S(k))
		}
	}
	return out
}

// classes prints class="..." of a list as the theme's *_classes() do, after their filter.
func printClasses(hook string, classes V, lead string) {
	classes = applyFilters(hook, classes)
	if !Empty(classes) {
		w(lead+`class="`, escAttr(trim(implode(" ", classes))), `"`)
	}
}

func getSiteURL() string { return applyFilters("bloghash_site_url", get("home_url", S("/"))).String() }

func getSiteTitle() string {
	return applyFilters("bloghash_site_title", get("get_bloginfo", S("name"))).String()
}

func getSiteDescription() string {
	return applyFilters("bloghash_site_description", get("get_bloginfo", S("description"))).String()
}

// getTheTitle is bloghash_get_the_title( $post_id ).
func getTheTitle(postID V) string {
	var title V = S("")
	switch {
	case Truthy(postID) || is("is_singular"):
		title = getTitle(postID)
	case is("is_front_page") && is("is_home"):
		title = applyFilters("bloghash_home_page_title", S(EscHTML(__("Home"))))
	case is("is_home"):
		page, ok := option("page_for_posts")
		if !ok {
			page = B(true)
		}
		title = applyFilters("bloghash_blog_page_title", getTitle(page))
	case is("is_404"):
		title = applyFilters("bloghash_404_page_title", S(EscHTML(__("This page doesn&rsquo;t seem to exist."))))
	case is("is_search"):
		title = applyFilters("bloghash_search_page_title", S(sprintf(__("Search results for: %s"), get("get_search_query").String())))
	case is("is_author"):
		title = applyFilters("bloghash_author_page_title", S(EscHTML(__("Posts by"))+" "+EscHTML(get("get_the_author").String())))
	case is("is_category") || is("is_tag") || is("is_tax"):
		title = get("single_term_title", S(""), B(false))
	case is("is_archive"):
		title = get("get_the_archive_title")
	}
	return title.String()
}

// getTitle is get_the_title( $post ): the current post's for 0.
func getTitle(post V) V {
	if !Truthy(post) {
		return get("get_the_title")
	}
	return get("get_the_title", I(post.Int()))
}

// getTheID is bloghash_get_the_id().
func getTheID() V {
	id := I(0)
	switch {
	case is("is_home") && optionValue("show_on_front").Is("page"):
		id = optionValue("page_for_posts")
	case is("is_front_page") && optionValue("show_on_front").Is("page"):
		id = optionValue("page_on_front")
	case is("is_singular"):
		id = get("get_the_ID")
	}
	return applyFilters("bloghash_get_the_id", id)
}

// getTheDescription is bloghash_get_the_description( $post_id ).
func getTheDescription(postID V) string {
	switch {
	case Truthy(postID):
		return get("get_the_excerpt", I(postID.Int())).String()
	case is("is_search"):
		found := get("bh_found_posts").Int()
		if found > 0 {
			return sprintf(site.h.Plural("%s result found", "%s results found", found, ""), get("number_format_i18n", I(found)).String())
		}
		return EscHTML(__("No results found"))
	case is("is_author"):
		return ""
	}
	return get("get_the_archive_description").String()
}

func isSchemaEnabled() bool {
	return Truthy(applyFilters("bloghash_is_schema_enabled", opt("enable_schema")))
}

func hasLogo() bool { return is("has_custom_logo") }

// getSidebar is bloghash_get_sidebar(): "" for false.
func getSidebar() string {
	sidebar := applyFilters("bloghash_sidebar_name", S("sidebar-1")).String()
	if !is("is_active_sidebar", S(sidebar)) && !site.h.Can("edit_theme_options") {
		return ""
	}
	return sidebar
}

// getSiteLayout is bloghash_get_site_layout().
func getSiteLayout() string {
	def := applyFilters("bloghash_default_site_layout", opt("site_layout"), none)
	layout := def
	if post := getTheID(); Truthy(post) && post.Int() > 0 {
		layout = postMeta(post, "bloghash_content_layout")
		if Empty(layout) {
			layout = def
		}
	}
	return applyFilters("bloghash_site_layout", layout).String()
}

// getSidebarPosition is bloghash_get_sidebar_position().
func getSidebarPosition() V {
	var def V
	switch {
	case is("is_singular", S("post")):
		def = opt("single_post_sidebar_position")
	case is("is_singular", S("page")):
		def = opt("single_page_sidebar_position")
	case is("is_archive") || is("is_search"):
		def = opt("archive_sidebar_position")
	default:
		def = opt("sidebar_position")
	}
	if Empty(def) || def.Is("default") {
		def = opt("sidebar_position")
	}
	post := getTheID()
	def = applyFilters("bloghash_default_sidebar_position", def, post)
	position := def
	if Truthy(post) && post.Int() > 0 {
		position = postMeta(post, "bloghash_sidebar_position")
		if Empty(position) {
			position = def
		}
	}
	if is("is_404") {
		position = S("no-sidebar")
	}
	return applyFilters("bloghash_sidebar_position", position, post)
}

// isSidebarDisplayed is bloghash_is_sidebar_displayed().
func isSidebarDisplayed() bool {
	position := getSidebarPosition()
	displayed := !(position.Is("no-sidebar") || position.Is("") || Same(position, B(false)))
	if getSidebar() == "" {
		displayed = false
	}
	return Truthy(applyFilters("bloghash_is_sidebar_displayed", B(displayed)))
}

// getArticleFeedLayout is bloghash_get_article_feed_layout().
func getArticleFeedLayout() string {
	layout := S("")
	if is("is_front_page") || is("is_home") || is("is_archive") || is("is_search") {
		layout = opt("blog_layout")
	}
	return applyFilters("bloghash_article_feed_layout", layout).String()
}

// getSinglePostElements is bloghash_get_single_post_elements().
func getSinglePostElements() V {
	postID := get("get_the_ID")
	format := get("get_post_format", postID)
	options := getPageElements("single_post_elements")
	elements := NewArray()
	if !format.Is("quote") {
		layout := applyFilters("bloghash_single_title_position", opt("single_title_position"))
		if layout.Is("in-content") {
			if showPostThumbnail(postID) && InArray("thumb", options) {
				elements.Push(S("thumbnail"))
			}
			if InArray("category", options) {
				elements.Push(S("category"))
			}
			elements.Push(S("header"))
			elements.Push(S("meta"))
		}
		elements.Push(S("content"))
		elements.Push(S("content-footer"))
	}
	if InArray("about-author", options) {
		elements.Push(S("about-author"))
	}
	if InArray("prev-next-post", options) {
		elements.Push(S("prev-next-post"))
	}
	return applyFilters("bloghash_single_content_elements", elements)
}

func singlePostDisplays(element string) bool {
	return InArray(element, getPageElements("single_post_elements"))
}

func getBlogEntryElements() V {
	return applyFilters("bloghash_blog_entry_elements", getPageElements("blog_entry_elements"))
}

// getPageElements is bloghash_get_page_elements( $id ): the enabled ones.
func getPageElements(id string) V {
	elements := opt(id)
	if Empty(elements) {
		return NewArray()
	}
	return enabledKeys(elements)
}

// getEntryMetaElements is bloghash_get_entry_meta_elements().
func getEntryMetaElements() V {
	var elements V
	if is("is_single") {
		elements = opt("single_post_meta_elements")
	} else {
		elements = opt("blog_entry_meta_elements")
	}
	return applyFilters("bloghash_entry_meta_elements", enabledKeys(elements))
}

// getHeroEntryMetaElements is bloghash_get_hero_entry_meta_elements().
func getHeroEntryMetaElements() V {
	elements := NewArray()
	if isHeroDisplayed() {
		elements = opt("hero_entry_meta_elements")
	}
	return applyFilters("bloghash_hero_entry_meta_elements", enabledKeys(elements))
}

func hasEntryMetaElements() bool { return !Empty(getEntryMetaElements()) }

// showPostThumbnail is bloghash_show_post_thumbnail( $post_id ); none for the default.
func showPostThumbnail(postID V) bool {
	if postID.K == Null {
		postID = getTheID()
	}
	display := !is("post_password_required", postID) && !is("is_attachment", postID) && is("has_post_thumbnail", postID)
	if Truthy(postMeta(postID, "bloghash_disable_thumbnail")) {
		display = false
	}
	return Truthy(applyFilters("bloghash_show_post_thumbnail", B(display)))
}

// embedOf is the video or audio of bloghash_get_video_from_post() and
// bloghash_get_audio_from_post(): the first embed of the rendered content
// that names one of kinds.
func embedOf(postID V, hook string, kinds ...string) string {
	content := get("bh_post_content", postOr(postID)).String()
	embeds := applyFilters(hook, get("get_media_embedded_in_content", S(content)))
	for _, embed := range embeds.Values() {
		for _, k := range kinds {
			if strings.Index(embed.String(), k) > 0 {
				return embed.String()
			}
		}
	}
	return ""
}

func getVideoFromPost(postID V) string {
	return embedOf(postID, "bloghash_get_post_video", "video", "youtube", "vimeo")
}

func getAudioFromPost(postID V) string {
	if embed := embedOf(postID, "bloghash_get_post_audio", "audio", "soundcloud"); embed != "" {
		return `<span class="bloghash-post-audio-wrapper">` + embed + "</span>"
	}
	return ""
}

var (
	galleryBlock = regexp.MustCompile(`(?i)<!-- wp:gallery.*-->([\s\S]*?)<!-- /wp:gallery -->`)
	gallerySrc   = regexp.MustCompile(`(?is)src=(?:'(.+?)'|"(.+?)")`)
	galleryID    = regexp.MustCompile(`(?is)data-id=(?:'(.+?)'|"(.+?)")`)
	imageBlock   = regexp.MustCompile(`(?i)<!-- wp:image.*"id"\s*:\s*([0-9]+).*-->`)
	imageTag     = regexp.MustCompile(`<img.*wp-image-([0-9]+).*>`)
)

func group(m []string) string {
	if m[1] != "" {
		return m[1]
	}
	return m[2]
}

// getPostGallery is bloghash_get_post_gallery( $post, false ).
func getPostGallery(postID V) V {
	if gallery := get("get_post_gallery", postID, B(false)); Truthy(gallery) {
		return gallery
	}
	return galleryOf(get("get_post_field", S("post_content"), postID).String())
}

// galleryOf is the polyfill's part of bloghash_get_post_gallery(): the
// first gallery block's image sources and IDs.
func galleryOf(content string) V {
	if !strings.Contains(content, "<!-- wp:") {
		return none
	}
	m := galleryBlock.FindStringSubmatch(content)
	if m == nil || m[1] == "" {
		return none
	}
	srcs := NewArray()
	for _, s := range gallerySrc.FindAllStringSubmatch(m[1], -1) {
		srcs.Push(S(group(s)))
	}
	var ids []string
	for _, s := range galleryID.FindAllStringSubmatch(m[1], -1) {
		ids = append(ids, group(s))
	}
	return Map("ids", strings.Join(ids, ","), "src", srcs)
}

// getImageFromPost is bloghash_get_image_from_post( $post, true ).
func getImageFromPost(postID V) V {
	attachment := imageIDOf(get("get_post_field", S("post_content"), postID).String())
	if attachment == 0 {
		if media := get("get_attached_media", S("image"), postID); media.Len() > 0 {
			attachment = media.Values()[0].Get("ID").Int()
		}
	}
	if attachment == 0 {
		return B(false)
	}
	atts := Map("alt", get("get_the_title", postID))
	if getSchemaMarkup("image") != "" {
		atts.Set("itemprop", S("image"))
	}
	return get("wp_get_attachment_image", I(attachment), S("full"), B(false), atts)
}

// imageIDOf is the attachment ID bloghash_get_image_from_post() finds in
// the content: an image block's, else absint() of the whole image tag
// matched, as the original takes it.
func imageIDOf(content string) int64 {
	if strings.Contains(content, "<!-- wp:") {
		if m := imageBlock.FindStringSubmatch(content); m != nil {
			if id := absint(S(m[1])); id != 0 {
				return id
			}
		}
	}
	if m := imageTag.FindStringSubmatch(content); m != nil {
		return absint(S(m[0]))
	}
	return 0
}

// getPostThumbnail is bloghash_get_post_thumbnail( $post, $size, $caption ).
func getPostThumbnail(post V, size V, caption bool) string {
	attachment := get("get_post_thumbnail_id", post)
	alt := trim(ctx("wp_strip_all_tags", postMeta(attachment, "_wp_attachment_image_alt")).String())
	altV := S(alt)
	if alt == "" || alt == "0" {
		altV = get("get_the_title", post)
	}
	atts := Map("alt", altV)
	if getSchemaMarkup("image") != "" {
		atts.Set("itemprop", S("image"))
	}
	sizeV := applyFilters("bloghash_post_thumbnail_default_size", size)
	atts = applyFilters("bloghash_post_thumbnail_default_size", atts)
	html := get("get_the_post_thumbnail", post, sizeV, atts).String()
	if caption {
		if c := get("wp_get_attachment_caption", attachment).String(); c != "" && c != "0" {
			html += `<div class="post-thumb-caption">` + kses(c, getAllowedHTMLTags("button")) + "</div>"
		}
	}
	return applyFilters("bloghash_post_thumbnail_html", S(html), post, attachment, sizeV, atts).String()
}

// entryGetPermalink is bloghash_entry_get_permalink() at the loop's post.
func entryGetPermalink() string {
	var link V
	if getP("get_post_format").Is("link") {
		content := get("get_the_content")
		if inPost() != 0 {
			content = get("get_post_field", S("post_content"), cur())
		}
		link = get("get_url_in_content", content)
	} else {
		link = getP("get_permalink")
	}
	return applyFilters("bloghash_entry_permalink", link).String()
}

// pageHeaderHasTitle is bloghash_page_header_has_title().
func pageHeaderHasTitle() bool {
	postID := getTheID()
	display := true
	if is("is_singular", S("post")) && !opt("single_title_position").Is("in-page-header") {
		display = false
	}
	if Truthy(postMeta(postID, "bloghash_disable_page_title")) {
		display = false
	}
	if display && !Truthy(applyFilters("bloghash_page_header_title", S(getTheTitle(none)))) {
		display = false
	}
	return Truthy(applyFilters("bloghash_page_header_has_title", B(display)))
}

// commentsDisplayed is bloghash_comments_displayed().
func commentsDisplayed() bool {
	display := true
	if !is("is_singular") || (!is("comments_open") && !Truthy(get("get_comments_number"))) || !is("post_type_supports", get("get_post_type"), S("comments")) {
		display = false
	}
	if is("post_password_required") {
		return false
	}
	return Truthy(applyFilters("bloghash_display_comments", B(display)))
}

func commentsToggleDisplayed() bool {
	return Truthy(applyFilters("bloghash_display_comments_toggle", opt("single_toggle_comments")))
}

// headerBackground is the style bloghash_masthead_atts() and
// bloghash_page_header_atts() add over a single post's featured image.
func headerBackground(atts V, transparent bool, postID V) V {
	if is("is_singular", S("post")) && opt("single_title_position").Is("in-page-header") && isHeaderTransparent(postID) == transparent {
		if showPostThumbnail(postID) && singlePostDisplays("thumb") {
			style := atts.Get("style").String()
			url := get("wp_get_attachment_image_url", get("get_post_thumbnail_id", postID), S("full")).String()
			atts.Set("style", S(style+"background-image: url("+url+");"))
		}
	}
	return atts
}

func printAtts(atts V) {
	if Empty(atts) {
		return
	}
	out := ""
	for i, k := range keysOf(atts) {
		out += ctx("sanitize_title", S(k)).String() + `="` + escAttr(atts.A.Vals[i].String()) + `"`
	}
	if out != "" {
		w(" " + out)
	}
}

// mastheadAtts is bloghash_masthead_atts().
func mastheadAtts() {
	atts := headerBackground(NewArray(), true, S(""))
	printAtts(applyFilters("bloghash_masthead_atts", atts, S("")))
}

// pageHeaderAtts is bloghash_page_header_atts().
func pageHeaderAtts() {
	atts := headerBackground(NewArray(), false, S(""))
	printAtts(applyFilters("bloghash_page_header_atts", atts, S("")))
}

func headerClasses() {
	classes := NewArray()
	if opt("header_container_width").Is("full-width") {
		classes.Push(S("bloghash-container__wide"))
	}
	printClasses("bloghash_header_classes", classes, "")
}

func topBarClasses() {
	classes := NewArray()
	if opt("top_bar_container_width").Is("full-width") {
		classes.Push(S("bloghash-container__wide"))
	}
	if v := opt("top_bar_visibility"); !v.Is("all") {
		classes.Push(S("bloghash-" + v.String()))
	}
	printClasses("bloghash_top_bar_classes", classes, "")
}

func pageHeaderClasses() {
	classes := List("page-header")
	if is("is_singular", S("post")) && opt("single_title_position").Is("in-page-header") {
		classes.Push(S("bloghash-page-title-has-bg-img"))
	}
	if pageHeaderHasTitle() {
		classes.Push(S("bloghash-has-page-title"))
	}
	if pageHeaderHasBreadcrumbs(none) {
		classes.Push(S("bloghash-has-breadcrumbs"))
	}
	printClasses("bloghash_page_header_classes", classes, "")
}

func visibilityClasses(hook, setting, lead string) {
	classes := NewArray()
	if v := opt(setting); !v.Is("all") {
		classes.Push(S("bloghash-" + v.String()))
	}
	printClasses(hook, classes, lead)
}

func scrollTopClasses() {
	visibilityClasses("bloghash_scroll_top_classes", "scroll_top_visibility", "")
}

func preloaderClasses() { visibilityClasses("bloghash_preloader_classes", "preloader_visibility", " ") }

func footerClasses() { visibilityClasses("bloghash_footer_classes", "footer_visibility", "") }

func getFooterColumnCount() int64 {
	return applyFilters("bloghash_footer_column_count", I(4)).Int()
}

// footerColumns are bloghash_get_footer_column_class()'s layouts.
var footerColumns = map[string][]string{
	"layout-1": {"3", "3", "3", "3"},
	"layout-2": {"4", "4", "4"},
	"layout-3": {"8", "4"},
	"layout-4": {"4", "8"},
	"layout-5": {"6", "3", "3"},
	"layout-6": {"3", "3", "6"},
	"layout-7": {"6", "6"},
}

// getFooterColumnClass is bloghash_get_footer_column_class( $layout ).
func getFooterColumnClass(layout string) V {
	all := NewArray()
	for _, name := range []string{"layout-1", "layout-2", "layout-3", "layout-4", "layout-5", "layout-6", "layout-7"} {
		cols := NewArray()
		for _, md := range footerColumns[name] {
			cols.Push(S("col-xs-12 col-sm-6 stretch-xs col-md-" + md))
		}
		all.Set(name, cols)
	}
	all.Set("layout-8", List("col-xs-12 col-sm-12 stretch-xs col-md-12"))
	all = applyFilters("bloghash_footer_column_classes", all, S(layout))
	classes := all.Get(layout)
	if classes.K != Arr {
		classes = NewArray()
	}
	if optB("footer_widgets_align_center") && !Empty(classes) {
		out := NewArray()
		for i, k := range keysOf(classes) {
			out.Set(k, S(classes.A.Vals[i].String()+" center-text"))
		}
		classes = out
	}
	return classes
}

func copyrightClasses() {
	classes := NewArray()
	if v := opt("copyright_visibility"); !v.Is("all") {
		classes.Push(S("bloghash-" + v.String()))
	}
	if sep := opt("copyright_separator"); Truthy(sep) && !sep.Is("none") {
		classes.Push(sep)
	}
	printClasses("bloghash_copyright_classes", classes, "")
}

// bodyClasses is bloghash_body_classes().
func bodyClasses(classes V) V {
	add := func(s string) { classes.Push(S(s)) }
	if sep := opt("top_bar_widgets_separator"); Truthy(sep) {
		add("bloghash-topbar__separators-" + sep.String())
	}
	if is("wp_is_mobile") {
		add("bloghash-is-mobile")
	}
	add("bloghash-layout__" + getSiteLayout())
	if isBlogCardBorderDisplayed() {
		add("bloghash-layout__boxed-separated")
	}
	if optB("blog_card_shadow") && isBlogCardBorderDisplayed() {
		add("bloghash-layout-shadow")
	}
	if isHeaderDisplayed() {
		add("bloghash-header-" + optS("header_layout"))
		add("bloghash-menu-animation-" + optS("main_nav_hover_animation"))
		add("bloghash-header__separators-" + optS("header_widgets_separator"))
	}
	if is("is_front_page") || is("is_home") || is("is_archive") || is("is_search") {
		if layout := getArticleFeedLayout(); layout != "" {
			add("bloghash-" + getArticleFeedLayout())
		}
	}
	if is("is_singular", S("post")) {
		add("bloghash-single-title-" + optS("single_title_position"))
		if opt("single_content_width").Is("narrow") {
			add("narrow-content")
		}
	}
	if is("is_single") {
		add("bloghash-page-title-align-" + optS("single_title_alignment"))
	} else {
		add("bloghash-page-title-align-" + optS("page_header_alignment"))
	}
	if is("is_singular") && is("comments_open") {
		add("comments-open")
	}
	if is("is_rtl") {
		add("bloghash-is-rtl")
	}
	if isSidebarDisplayed() {
		add("bloghash-has-sidebar")
		if sticky := opt("sidebar_sticky"); Truthy(sticky) {
			add("bloghash-sticky-" + sticky.String())
		}
		add("bloghash-sidebar-style-" + optS("sidebar_style"))
		add("bloghash-sidebar-position__" + getSidebarPosition().String())
	} else {
		add("bloghash-no-sidebar")
	}
	add("entry-media-hover-style-1")
	if commentsDisplayed() && commentsToggleDisplayed() {
		add("bloghash-has-comments-toggle")
	}
	if isCopyrightBarDisplayed() {
		add("bloghash-copyright-" + optS("copyright_layout"))
	}
	add("is-section-heading-init-s" + itoa(absint(opt("section_heading_style"))))
	add("is-footer-heading-init-s" + itoa(absint(opt("footer_widget_heading_style"))))
	if optB("custom_input_style") {
		add("bloghash-input-supported")
	}
	if optB("blog_image_wrap") {
		add("bloghash-blog-image-wrap")
	}
	add("validate-comment-form")
	add("bloghash-menu-accessibility")
	return classes
}

// modifyReadMoreLink is bloghash_modify_read_more_link().
func modifyReadMoreLink() string {
	class := ""
	if InArray("summary-footer", getBlogEntryElements()) {
		class = " bloghash-hide"
	}
	return `<footer class="entry-footer` + escAttr(class) + `"><a class="bloghash-btn btn-text-1" href="` + escURLValue(getP("get_the_permalink").String()) + `" role="button"><span>` + EscHTML(__("Continue Reading")) + `</span></a></footer>`
}

// dynamicStrings is bloghash_dynamic_strings().
func dynamicStrings(content string) string {
	content = strings.ReplaceAll(content, "{{the_year}}", get("date_i18n", S("Y")).String())
	content = strings.ReplaceAll(content, "{{the_date}}", get("date_i18n", optionValue("date_format")).String())
	content = strings.ReplaceAll(content, "{{site_title}}", get("get_bloginfo", S("name")).String())
	content = strings.ReplaceAll(content, "{{theme_link}}", `<a href="https://wordpress.org/themes/bloghash/" class="imprint" target="_blank" rel="noopener noreferrer">Bloghash WordPress Theme</a>`)
	if strings.Contains(content, "{{current_user}}") {
		// wp_get_current_user()->display_name: "" for a visitor.
		name := S("")
		if is("is_user_logged_in") {
			name = get("get_the_author_meta", S("display_name"), get("get_current_user_id"))
		}
		content = strings.ReplaceAll(content, "{{current_user}}", applyFilters("bloghash_logged_out_user_name", name).String())
	}
	return applyFilters("bloghash_parse_dynamic_strings", S(content)).String()
}

// headerMenuDesc is bloghash_header_menu_desc().
func headerMenuDesc(output, item V) V {
	if desc := item.Get("description"); Truthy(desc) {
		return S(strings.ReplaceAll(output.String(), "</span>", `<span class="description">`+desc.String()+"</span></span>"))
	}
	return output
}

// adsInArchive is bloghash_algorithm_to_push_ads_in_archive(): nil for false.
// PHP draws the posts the ads follow with rand(); the port draws them from
// the clock, so which posts they follow differs.
func adsInArchive() V {
	count := int64(0)
	for _, widget := range opt("ad_widgets").Values() {
		if area := widget.At("values", "display_area"); area.K != Null && inArrayLoose(S("random_post_archives"), area) {
			count++
		}
	}
	if count <= 0 {
		return none
	}
	maxPages := absint(get("max_num_pages"))
	paged := get("get_query_var", S("paged")).Int()
	if paged != 0 {
		paged--
	}
	paged = absint(I(paged))
	perPage := map[int64]V{}
	var adsID, loop int64
	n := int64(1)
	for i := count; i > 0; i-- {
		if n > maxPages {
			continue
		}
		single := (i + maxPages - 1) / maxPages
		if single > 1 {
			ads := NewArray()
			for j := int64(0); j < single; j++ {
				ads.Push(I(adsID))
				adsID++
			}
			perPage[loop] = ads
		} else {
			perPage[loop] = I(adsID)
			adsID++
		}
		n++
		loop++
	}
	current := get("bh_post_count").Int()
	ads, ok := perPage[paged]
	if !ok {
		ads = none
	}
	adsCount := 1
	if ads.K == Arr {
		adsCount = ads.Len()
	}
	seed := uint64(site.h.Time())
	numbers := NewArray()
	for i := 0; i < adsCount; i++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		if current > 0 {
			numbers.Push(I(int64(seed>>33) % current))
		} else {
			numbers.Push(I(0))
		}
	}
	return Map("random_numbers", numbers, "ads_to_render", ads)
}

// inArrayLoose is in_array( $needle, $haystack ).
func inArrayLoose(needle, haystack V) bool {
	for _, x := range haystack.Values() {
		if Loose(needle, x) {
			return true
		}
	}
	return false
}
