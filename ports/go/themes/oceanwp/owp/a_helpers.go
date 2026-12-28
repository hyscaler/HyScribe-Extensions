// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import "strings"

// inc/helpers.php, lines 1 to 2067: general, top bar and header helpers.

// registerHeader adds the header's hooks of inc/helpers.php and then those
// of inc/header-content.php, in their order.
func registerHeader() {
	// helpers.php:340
	filter("body_class", 10, 1, func(a []V) V { return oceanwpBodyClasses(a[0]) })
	// helpers.php:713 adds oceanwp_sidebar_action on wp at 20, which adds
	// oceanwp_display_sidebar on one of these two hooks (helpers.php:709).
	action("ocean_before_primary", 10, 1, func([]V) {
		if aSidebarHook() == "ocean_before_primary" {
			oceanwpDisplaySidebar()
		}
	})
	action("ocean_after_primary", 10, 1, func([]V) {
		if aSidebarHook() == "ocean_after_primary" {
			oceanwpDisplaySidebar()
		}
	})
	// helpers.php:925
	action("ocean_top_bar", 10, 1, func([]V) { oceanwpTopBarTemplate() })
	// helpers.php:1063
	action("ocean_header", 10, 1, func([]V) { oceanwpHeaderTemplate() })
	// helpers.php:1591
	action("ocean_before_nav", 999, 1, func([]V) { oceanwpDisplayAfterHeaderContent() })
	// helpers.php:1932
	filter("wp_nav_menu_items", 11, 2, func(a []V) V {
		args := none
		if len(a) > 1 {
			args = a[1]
		}
		return S(oceanwpAddSearchToMenu(a[0].String(), args))
	})
	// logo.php and center-header.php add oceanwp_header_retina_logo around
	// the_custom_logo() only; it answers its arguments unchanged otherwise.
	filter("wp_get_attachment_image_attributes", 10, 3, func(a []V) V {
		if !Truthy(site.values["a_retina_logo"]) || len(a) < 2 {
			return a[0]
		}
		return oceanwpHeaderRetinaLogo(a[0], a[1])
	})
	// The rest of helpers.php's header hooks, then header-content.php's.
	aRegisterLate()
	aRegisterContent()
	aTemplates()
}

// oceanwpHtmlClasses is oceanwp_html_classes().
func oceanwpHtmlClasses() string {
	classes := aCombine(List("html"))
	return aImplode(" ", applyFilters("ocean_html_classes", classes))
}

// oceanwpBodyClasses is oceanwp_body_classes(), the body_class filter.
func oceanwpBodyClasses(classes V) V {
	add := func(c string) {
		if classes.K == Arr {
			classes.Push(S(c))
		}
	}
	postLayout := oceanwpPostLayout()
	layoutStyle := mod("ocean_main_layout_style", "wide")
	postID := oceanwpPostId()
	mobileStyle := oceanwpMobileMenuStyle()

	if is("is_rtl") {
		add("rtl")
	}
	add("oceanwp-theme")
	add(mobileStyle + "-mobile")
	if is("has_header_video") {
		add("has-header-video")
	}
	if Loose(S("boxed"), layoutStyle) {
		add("boxed-layout")
		if Truthy(mod("ocean_boxed_dropdshadow", true)) {
			add("wrap-boxshadow")
		}
	}
	if Loose(S("separate"), layoutStyle) {
		add("separate-layout")
	}
	if Loose(S("separate"), layoutStyle) && (is("is_home") || is("is_category") || is("is_tag") || is("is_date") || is("is_author")) {
		add("separate-blog")
	}

	// Elementor Pro's header location is left out.
	style := S(oceanwpHeaderStyle())
	if Loose(S("top"), style) {
		add("top-header-style")
	}
	if Loose(S("medium"), style) {
		add("medium-header-style")
	}
	if Loose(S("vertical"), style) {
		add("vertical-header-style")
		position := mod("ocean_vertical_header_position", "left-header")
		if !Truthy(position) {
			position = S("left-header")
		}
		add(position.String())
		collapse := mod("ocean_vertical_header_collapse_width", "1280")
		if Empty(collapse) || Loose(S("1280"), collapse) {
			add("default-collapse")
		}
	}
	if Loose(S("transparent"), style) ||
		(Loose(S("full_screen"), style) && Truthy(mod("ocean_full_screen_header_transparent", false))) ||
		(Loose(S("center"), style) && Truthy(mod("ocean_center_header_transparent", false))) ||
		(Loose(S("medium"), style) && Truthy(mod("ocean_medium_header_transparent", false))) {
		add("has-transparent-header")
	}
	if Loose(S("vertical"), style) && Truthy(mod("ocean_vertical_header_transparent", false)) {
		add("has-vh-transparent")
	}
	if Loose(S("vertical"), style) && Truthy(mod("ocean_vertical_header_closed", false)) {
		add("vh-closed")
	}

	if !Truthy(mod("ocean_has_header_border_bottom", true)) {
		add("no-header-border")
	}
	if Loose(S("959"), mod("ocean_mobile_menu_breakpoints", "959")) {
		add("default-breakpoint")
	}
	layout := S(postLayout)
	if Loose(S("left-sidebar"), layout) || Loose(S("right-sidebar"), layout) || Loose(S("both-sidebars"), layout) {
		add("has-sidebar")
	}
	if Loose(S("sidebar-content"), S(oceanwpSidebarOrder())) {
		add("sidebar-content")
	}
	if Truthy(layout) {
		add("content-" + postLayout)
	}
	if Loose(S("full-width"), layout) && !Loose(S("0"), mod("ocean_blog_single_content_width", "700")) {
		add("content-max-width")
	}
	if Loose(S("both-sidebars"), layout) {
		add(oceanwpBothSidebarsStyle())
	}
	if is("is_singular", S("post")) {
		for _, cat := range get("get_the_category", postID).Values() {
			add("post-in-category-" + cat.Get("category_nicename").String())
		}
	}
	if is("is_page_template", S("templates/landing.php")) {
		add("landing-page")
	}
	if oceanwpDisplayTopbar() {
		add("has-topbar")
	}
	if Loose(S("background-image"), S(oceanwpPageHeaderStyle())) {
		add("page-with-background-title")
	}
	if !oceanwpHasPageHeader() {
		add("page-header-disabled")
	}
	if oceanwpHasBreadcrumbs() {
		add("has-breadcrumbs")
	}
	if Loose(S("grid-entry"), mod("ocean_blog_style", "large-entry")) {
		add("has-blog-grid")
	}
	if Loose(S("on"), mod("ocean_fixed_footer", "off")) {
		add("has-fixed-footer")
	}
	if Loose(S("on"), mod("ocean_parallax_footer", "off")) {
		add("has-parallax-footer")
	}
	align := mod("ocean_pagination_align", "right")
	if !Loose(S("right"), align) {
		add("pagination-" + align.String())
	}
	// WooCommerce is left out.
	if !oceanwpGalleryIsLightboxEnabled() && modIs("ocean_performance_lightbox", "enabled", "disabled") {
		add("no-lightbox")
	}
	if oceanwpSidebarBlockLinkColors() {
		add("owp-sidebar-block-link-colors")
	}
	return classes
}

// oceanwpPostId is oceanwp_post_id(): the singular post's ID, the posts
// page's on the blog, else "".
func oceanwpPostId() V {
	id := S("")
	if is("is_singular") {
		id = get("get_the_ID")
	} else if is("is_home") {
		// WooCommerce's shop page is left out.
		if p := getOption("page_for_posts", B(false)); Truthy(p) {
			id = p
		}
	}
	id = applyFilters("ocean_post_id", id)
	if !Truthy(id) {
		id = S("")
	}
	return id
}

// oceanwpUniqueId is oceanwp_unique_id(): wp_unique_id() of the host.
func oceanwpUniqueId(prefix string) string {
	return tag("wp_unique_id", S(prefix))
}

// oceanwpPostLayout is oceanwp_post_layout().
func oceanwpPostLayout() string {
	meta := applyFilters("ocean_post_layout_meta_value", aMeta(oceanwpPostId(), "ocean_post_layout"))
	if Truthy(meta) {
		return meta.String()
	}
	var class V
	switch {
	case is("is_page"):
		if is("is_page_template", S("templates/landing.php")) {
			class = S("full-width")
		} else if is("is_attachment") {
			class = S("full-width")
		} else {
			class = mod("ocean_page_single_layout", "right-sidebar")
		}
	case is("is_home") || is("is_category") || is("is_tag") || is("is_date") || is("is_author"):
		class = mod("ocean_blog_archives_layout", "right-sidebar")
	case is("is_singular", S("post")):
		class = mod("ocean_blog_single_layout", "right-sidebar")
	case is("is_singular", S("oceanwp_library")) || is("is_singular", S("elementor_library")):
		class = S("full-width")
	case is("is_search"):
		class = mod("ocean_search_layout", "right-sidebar")
	case is("is_404"):
		class = mod("ocean_error_page_layout", "full-width")
	default:
		class = S("right-sidebar")
	}
	if Empty(class) {
		class = S("right-sidebar")
	}
	return applyFilters("ocean_post_layout_class", class).String()
}

// oceanwpBothSidebarsStyle is oceanwp_both_sidebars_style().
func oceanwpBothSidebarsStyle() string {
	meta := applyFilters("ocean_both_sidebars_style_value", aMeta(oceanwpPostId(), "ocean_both_sidebars_style"))
	if Truthy(meta) {
		return meta.String()
	}
	var class V
	switch {
	case is("is_page"):
		class = mod("ocean_page_single_both_sidebars_style", "scs-style")
	case is("is_home") || is("is_category") || is("is_tag") || is("is_date") || is("is_author"):
		class = mod("ocean_blog_archives_both_sidebars_style", "scs-style")
	case is("is_singular", S("post")):
		class = mod("ocean_blog_single_both_sidebars_style", "scs-style")
	case is("is_search"):
		class = mod("ocean_search_both_sidebars_style", "scs-style")
	default:
		class = S("scs-style")
	}
	if Empty(class) {
		class = S("scs-style")
	}
	return applyFilters("ocean_both_sidebars_style", class).String()
}

// oceanwpSidebarOrder is oceanwp_sidebar_order().
func oceanwpSidebarOrder() string {
	var order V
	switch {
	case is("is_page"):
		order = mod("ocean_page_single_sidebar_order", "content-sidebar")
	case is("is_home") || is("is_category") || is("is_tag") || is("is_date") || is("is_author"):
		order = mod("ocean_blog_archives_sidebar_order", "content-sidebar")
	case is("is_singular", S("post")):
		order = mod("ocean_single_post_sidebar_order", "content-sidebar")
	case is("is_search"):
		order = mod("ocean_search_sidebar_order", "content-sidebar")
	default:
		order = S("content-sidebar")
	}
	if Empty(order) {
		order = S("content-sidebar")
	}
	return applyFilters("ocean_sidebar_order", order).String()
}

// oceanwpDisplaySidebar is oceanwp_display_sidebar().
func oceanwpDisplaySidebar() {
	layout := oceanwpPostLayout()
	if layout == "full-screen" || layout == "full-width" {
		return
	}
	if oceanwpPostLayout() == "both-sidebars" {
		getSidebar("left")
	}
	getSidebar("")
}

// aSidebarHook is the hook oceanwp_sidebar_action() adds the sidebar on,
// decided once on wp as PHP does.
func aSidebarHook() string {
	return once("a_sidebar_hook", func() V {
		if Loose(S("sidebar-content"), S(oceanwpSidebarOrder())) && !Loose(S("both-sidebars"), S(oceanwpPostLayout())) {
			return S("ocean_before_primary")
		}
		return S("ocean_after_primary")
	}).String()
}

// oceanwpGetSidebar is oceanwp_get_sidebar( $sidebar ).
func oceanwpGetSidebar(sidebar string) string {
	s := S(sidebar)
	if is("is_search") && Truthy(mod("ocean_search_custom_sidebar", true)) {
		s = S("search_sidebar")
	}
	s = applyFilters("ocean_get_sidebar", s)
	if !is("is_active_sidebar", s) {
		s = S("sidebar")
	}
	return s.String()
}

// oceanwpGetSecondSidebar is oceanwp_get_second_sidebar( $sidebar ).
func oceanwpGetSecondSidebar(sidebar string) string {
	s := applyFilters("ocean_get_second_sidebar", S(sidebar))
	if !is("is_active_sidebar", s) {
		s = S("sidebar-2")
	}
	return s.String()
}

// oceanwpGridClass is oceanwp_grid_class( $col ).
func oceanwpGridClass(col string) string {
	return EscHTML(applyFilters("ocean_grid_class", S("span_1_of_"+col)).String())
}

// oceanwpCorrectUrlScheme is oceanwp_correct_url_scheme().
func oceanwpCorrectUrlScheme(url string) string {
	return strings.ReplaceAll(strings.ReplaceAll(url, "https://", "//"), "http://", "//")
}

// aSizeSuffix finds /-\d+x\d+(?=\.(exts)$)/i in s, or without its dash:
// where the match starts and ends, or -1.
func aSizeSuffix(s string, exts []string, dash bool) (int, int) {
	dot := strings.LastIndexByte(s, '.')
	if dot < 0 {
		return -1, -1
	}
	ext := strings.ToLower(s[dot+1:])
	known := false
	for _, e := range exts {
		known = known || e == ext
	}
	if !known {
		return -1, -1
	}
	digits := func(end int) int {
		i := end
		for i > 0 && s[i-1] >= '0' && s[i-1] <= '9' {
			i--
		}
		return i
	}
	h := digits(dot)
	if h == dot || h == 0 || (s[h-1] != 'x' && s[h-1] != 'X') {
		return -1, -1
	}
	wd := digits(h - 1)
	if wd == h-1 {
		return -1, -1
	}
	if !dash {
		return wd, dot
	}
	if wd == 0 || s[wd-1] != '-' {
		return -1, -1
	}
	return wd - 1, dot
}

// oceanwpGetAttachmentIdFromUrl is oceanwp_get_attachment_id_from_url():
// the uploads' attachment of the URL, its size suffix taken off, through
// attachment_url_to_postid() in place of the theme's own query.
func oceanwpGetAttachmentIdFromUrl(url V) V {
	if url.K != Str || url.S == "" {
		return S("")
	}
	full := get("wp_upload_dir").Get("baseurl").String()
	base := full
	u := url.S
	if strings.HasPrefix(u, "//") {
		base = oceanwpCorrectUrlScheme(base)
	}
	if !strings.Contains(u, base) {
		return B(false)
	}
	if i, j := aSizeSuffix(u, []string{"jpg", "jpeg", "png", "gif", "tiff", "svg"}, true); i >= 0 {
		u = u[:i] + u[j:]
	}
	// The theme matches the path under the uploads folder, whatever the
	// URL's scheme: the same path under the uploads' own URL.
	id := get("attachment_url_to_postid", S(full+"/"+strings.Replace(u, base+"/", "", 1)))
	if !Truthy(id) {
		id = none
	}
	return applyFilters("wpml_object_id", id, S("attachment"))
}

// oceanwpGetAttachmentDataFromUrl is oceanwp_get_attachment_data_from_url().
func oceanwpGetAttachmentDataFromUrl(url V) V {
	if Loose(S(""), url) {
		return B(false)
	}
	data := NewArray()
	u := url.String()
	exts := []string{"jpg", "jpeg", "png", "gif"}
	stripped := u
	if i, j := aSizeSuffix(u, exts, true); i >= 0 {
		stripped = u[:i] + u[j:]
	}
	data.Set("url", S(stripped))
	data.Set("id", oceanwpGetAttachmentIdFromUrl(S(stripped)))
	if !Truthy(data.Get("id")) {
		return B(false)
	}
	if i, j := aSizeSuffix(u, exts, false); i >= 0 {
		wd, h, ok := strings.Cut(u[i:j], "x")
		data.Set("width", S(wd))
		if ok {
			data.Set("height", S(h))
		} else {
			data.Set("height", none)
		}
	} else {
		src := get("wp_get_attachment_image_src", data.Get("id"), S("full"))
		data.Set("width", src.Get("1"))
		data.Set("height", src.Get("2"))
	}
	data.Set("alt", get("get_post_field", S("_wp_attachment_image_alt"), data.Get("id")))
	data.Set("caption", get("get_post_field", S("post_excerpt"), data.Get("id")))
	data.Set("title", get("get_post_field", S("post_title"), data.Get("id")))
	return data
}

// oceanwpDisplayTopbar is oceanwp_display_topbar().
func oceanwpDisplayTopbar() bool {
	ret := true
	if !Truthy(mod("ocean_top_bar", true)) {
		ret = false
	}
	return Truthy(applyFilters("ocean_display_top_bar", B(ret)))
}

// oceanwpTopBarTemplate is oceanwp_top_bar_template(), on ocean_top_bar.
func oceanwpTopBarTemplate() {
	if !oceanwpDisplayTopbar() {
		return
	}
	templatePart("partials/topbar/layout", "")
}

// oceanwpTopbarClasses is oceanwp_topbar_classes().
func oceanwpTopbarClasses() string {
	classes := List("clr")
	if v := mod("ocean_top_bar_visibility", "all-devices"); !Loose(S("all-devices"), v) {
		classes.Push(v)
	}
	return aImplode(" ", applyFilters("ocean_topbar_classes", aCombine(classes)))
}

// oceanwpTopBarStyle is oceanwp_top_bar_style().
func oceanwpTopBarStyle() string {
	style := mod("ocean_top_bar_style", nil)
	if !Truthy(style) {
		style = S("one")
	}
	return applyFilters("ocean_top_bar_style", style).String()
}

// oceanwpTopbarContentClasses is oceanwp_topbar_content_classes().
func oceanwpTopbarContentClasses() string {
	classes := List("clr")
	if Truthy(mod("ocean_top_bar_content", nil)) {
		classes.Push(S("has-content"))
	}
	switch style := S(oceanwpTopBarStyle()); {
	case Loose(S("one"), style):
		classes.Push(S("top-bar-left"))
	case Loose(S("two"), style):
		classes.Push(S("top-bar-right"))
	case Loose(S("three"), style):
		classes.Push(S("top-bar-centered"))
	}
	return EscHTML(aImplode(" ", applyFilters("ocean_top_bar_classes", classes)))
}

// oceanwpDisplayHeader is oceanwp_display_header().
func oceanwpDisplayHeader() bool {
	return Truthy(applyFilters("ocean_display_header", B(true)))
}

// oceanwpHeaderTemplate is oceanwp_header_template(), on ocean_header.
func oceanwpHeaderTemplate() {
	if !oceanwpDisplayHeader() {
		return
	}
	templatePart("partials/header/layout", "")
}

// oceanwpHeaderStyle is oceanwp_header_style().
func oceanwpHeaderStyle() string {
	style := mod("ocean_header_style", "minimal")
	if !Truthy(style) {
		style = S("minimal")
	}
	return applyFilters("ocean_header_style", style).String()
}

// oceanwpCustomHeaderTemplate is oceanwp_custom_header_template().
func oceanwpCustomHeaderTemplate() V {
	return applyFilters("ocean_custom_header_template", mod("ocean_header_template", nil))
}

// oceanwpHeaderClasses is oceanwp_header_classes().
func oceanwpHeaderClasses() string {
	headerStyle := oceanwpHeaderStyle()
	hs := S(headerStyle)
	classes := NewArray()
	add := func(c string) { classes.Push(S(c)) }

	// Elementor Pro's header location is left out.
	add(headerStyle + "-header")
	if (Loose(S("full_screen"), hs) && Truthy(mod("ocean_full_screen_header_transparent", false))) ||
		(Loose(S("center"), hs) && Truthy(mod("ocean_center_header_transparent", false))) ||
		(Loose(S("medium"), hs) && Truthy(mod("ocean_medium_header_transparent", false))) ||
		(Loose(S("vertical"), hs) && Truthy(mod("ocean_vertical_header_transparent", false))) {
		add("is-transparent")
	}
	if Loose(S("overlay"), S(oceanwpMenuSearchStyle())) {
		add("search-overlay")
	}
	if Truthy(mod("ocean_menu_social", false)) {
		add("has-social")
	}
	if !Empty(mod("ocean_after_header_content", nil)) {
		add("has-after-header-content")
	}
	if Loose(S("minimal"), hs) || Loose(S("transparent"), hs) {
		if Loose(S("left-menu"), mod("ocean_menu_position", "right-menu")) {
			add("left-menu")
		} else if Loose(S("center-menu"), mod("ocean_menu_position", "right-menu")) {
			add("center-menu")
		}
	}
	if Loose(S("medium"), hs) && Truthy(mod("ocean_medium_header_hidden_menu", true)) && !Truthy(mod("ocean_medium_header_stick_menu", false)) {
		add("hidden-menu")
	}
	if Loose(S("vertical"), hs) {
		if Truthy(mod("ocean_vertical_header_shadow", true)) {
			add("has-shadow")
		}
		position := mod("ocean_vertical_header_logo_position", "center-logo")
		if !Truthy(position) {
			position = S("vh-center-logo")
		}
		add("vh-" + position.String())
	}
	if Loose(S("header_replace"), S(oceanwpMenuSearchStyle())) {
		add("header-replace")
	}
	if is("has_header_image") {
		add("has-header-media")
	}
	if !Loose(S("medium"), hs) && !Loose(S("vertical"), hs) && !Loose(S("top"), hs) &&
		!Loose(S("one"), mod("ocean_mobile_elements_positioning", "one")) {
		add("center-logo")
	}

	if effect := mod("ocean_menu_links_effect", "no"); !Loose(S("no"), effect) {
		add("effect-" + effect.String())
	}
	add("clr")
	return aImplode(" ", applyFilters("ocean_header_classes", aCombine(classes)))
}

// oceanwpTopHeaderClasses is oceanwp_top_header_classes(): "" when the
// header style is not top, as PHP answers null.
func oceanwpTopHeaderClasses() string {
	if !Loose(S("top"), S(oceanwpHeaderStyle())) {
		return ""
	}
	return aImplode(" ", applyFilters("ocean_top_header_classes", aCombine(List("header-top", "clr"))))
}

// oceanwpHeaderLogoSetting is oceanwp_header_logo_setting().
func oceanwpHeaderLogoSetting() V {
	return applyFilters("ocean_custom_logo", mod("custom_logo", nil))
}

// oceanwpHeaderRetinaLogoSetting is oceanwp_header_retina_logo_setting().
func oceanwpHeaderRetinaLogoSetting() V {
	return applyFilters("ocean_retina_logo", mod("ocean_retina_logo", nil))
}

// oceanwpHeaderRetinaLogo is oceanwp_header_retina_logo(), the
// wp_get_attachment_image_attributes filter while the logo prints.
func oceanwpHeaderRetinaLogo(attr, attachment V) V {
	attr = attr.Copy()
	attr.Set("srcset", S(""))
	customLogo := oceanwpHeaderLogoSetting()
	if id := attachment.Get("ID"); id.K == Int && customLogo.Int() == id.I {
		// The logo data's URL is "": no attachment data replaces the source.
		ext := get("wp_check_filetype", attr.Get("src")).Get("ext")
		if ext.Is("svg") {
			attr.Set("width", S("100%"))
			attr.Set("height", S("100%"))
			attr.Set("class", S(attr.Get("class").String()+" oceanwp-logo-svg"))
		}
		if retina := oceanwpHeaderRetinaLogoSetting(); Truthy(retina) {
			src := get("wp_get_attachment_image_src", customLogo, S("full"))
			attr.Set("srcset", S(src.Get("0").String()+" 1x, "+retina.String()+" 2x"))
		}
	}
	return attr
}

// aLogoData is the logo data of the full screen and responsive logos.
func aLogoData(url V) V {
	data := Map("url", url, "width", "", "height", "", "alt", "")
	if a := oceanwpGetAttachmentDataFromUrl(url); Truthy(a) {
		data.Set("width", a.Get("width"))
		data.Set("height", a.Get("height"))
		data.Set("alt", a.Get("alt"))
	}
	return data
}

// oceanwpHeaderFullScreenLogo is oceanwp_header_full_screen_logo(): false
// for another header style, else the logo's markup or "".
func oceanwpHeaderFullScreenLogo() V {
	if !Loose(S("full_screen"), S(oceanwpHeaderStyle())) {
		return B(false)
	}
	html := ""
	logoURL := mod("ocean_full_screen_header_logo", nil)
	retinaURL := mod("ocean_full_screen_header_retina_logo", nil)
	srcset := ""
	if Truthy(logoURL) {
		data := aLogoData(logoURL)
		if Truthy(retinaURL) {
			srcset = escURL(logoURL.String()) + " 1x, " + escURL(retinaURL.String()) + " 2x"
			srcset = "srcset=\"" + EscHTML(srcset) + "\""
		}
		html = sprintf("<a href=\"%1$s\" class=\"full-screen-logo-link\" rel=\"home\""+oceanwpGetSchemaMarkup("url")+"><img src=\"%2$s\" class=\"full-screen-logo\" width=\"%3$s\" height=\"%4$s\" alt=\"%5$s\" %6$s /></a>",
			aHomeURL(),
			escURL(data.Get("url").String()),
			EscHTML(data.Get("width").String()),
			EscHTML(data.Get("height").String()),
			EscHTML(data.Get("alt").String()),
			srcset)
	}
	return applyFilters("ocean_full_screen_header_logo", S(html))
}

// oceanwpCustomFullScreenLogo is oceanwp_custom_full_screen_logo().
func oceanwpCustomFullScreenLogo() { w(oceanwpHeaderFullScreenLogo().String()) }

// oceanwpHeaderResponsiveLogo is oceanwp_header_responsive_logo().
func oceanwpHeaderResponsiveLogo() V {
	html := ""
	if logoURL := mod("ocean_responsive_logo", nil); Truthy(logoURL) {
		data := aLogoData(logoURL)
		html = sprintf("<a href=\"%1$s\" class=\"responsive-logo-link\" rel=\"home\""+oceanwpGetSchemaMarkup("url")+"><img src=\"%2$s\" class=\"responsive-logo\" width=\"%3$s\" height=\"%4$s\" alt=\"%5$s\" /></a>",
			aHomeURL(),
			escURL(data.Get("url").String()),
			EscHTML(data.Get("width").String()),
			EscHTML(data.Get("height").String()),
			EscHTML(data.Get("alt").String()))
	}
	return applyFilters("ocean_responsive_logo", S(html))
}

// oceanwpCustomResponsiveLogo is oceanwp_custom_responsive_logo().
func oceanwpCustomResponsiveLogo() {
	w(ctx("wp_kses_post", oceanwpHeaderResponsiveLogo()).String())
}

// oceanwpMediumHeaderElements is oceanwp_medium_header_elements().
func oceanwpMediumHeaderElements() V {
	array := mod("ocean_medium_header_top_header_elements", List("searchfrom", "logo", "social"))
	if array.K == Str {
		decoded, ok := DecodeJSON(array.S)
		if !ok {
			decoded = none
		}
		if !(decoded.K == Null && array.S != "") {
			array = decoded
		}
	}
	if Truthy(array) && !array.IsArray() {
		list := NewArray()
		for _, p := range strings.Split(array.String(), ",") {
			list.Push(S(strings.Trim(p, " \t\n\r\x00\x0B")))
		}
		array = list
	}
	return applyFilters("ocean_medium_header_elements_filter", array)
}

// oceanwpDisplayAfterHeaderContent is oceanwp_display_after_header_content(),
// on ocean_before_nav at 999; it prints the content and answers whether it did.
func oceanwpDisplayAfterHeaderContent() bool {
	style := S(oceanwpHeaderStyle())
	ret := false
	content := oceanwpTmTranslation("ocean_after_header_content", mod("ocean_after_header_content", nil))
	// The Customizer preview is left out.
	if (Loose(S("minimal"), style) || Loose(S("transparent"), style)) && !Empty(content) {
		ret = true
		w("\t\t\t<div class=\"after-header-content\">\r\n\t\t\t\t<div class=\"after-header-content-inner\">\r\n\t\t\t\t\t")
		if !Empty(content) {
			w(aDoShortcode(content).String())
		}
		w("\t\t\t\t</div>\r\n\t\t\t</div>\r\n\t\t\t")
	}
	return Truthy(applyFilters("ocean_display_after_header_content", B(ret)))
}

// oceanwpDisplayNavigation is oceanwp_display_navigation().
func oceanwpDisplayNavigation() bool {
	return Truthy(applyFilters("ocean_display_navigation", B(true)))
}

// oceanwpCustomNavTemplate is oceanwp_custom_nav_template().
func oceanwpCustomNavTemplate() V {
	return applyFilters("ocean_custom_nav_template", mod("ocean_custom_nav_template", nil))
}

// oceanwpNavTemplateContent is oceanwp_nav_template_content().
func oceanwpNavTemplateContent() V {
	return applyFilters("oceanwp_nav_template_content", aPostContent(oceanwpCustomNavTemplate()))
}

// oceanwpHeaderMenuClasses is oceanwp_header_menu_classes( $return ).
func oceanwpHeaderMenuClasses(ret string) string {
	headerStyle := S(oceanwpHeaderStyle())
	position := mod("ocean_medium_header_menu_position", "center-menu")
	classes := NewArray()
	if ret == "wrapper" {
		if !Truthy(mod("ocean_menu_dropdown_top_border", true)) {
			classes.Push(S("no-top-border"))
		}
		classes.Push(S("clr"))
		if Loose(S("medium"), headerStyle) && Truthy(position) {
			classes.Push(position)
		}
		classes = applyFilters("ocean_header_menu_wrap_classes", aCombine(classes))
	} else if ret == "inner" {
		classes = applyFilters("ocean_header_menu_classes", aCombine(List("navigation", "main-navigation", "clr")))
	}
	if classes.IsArray() {
		return aImplode(" ", classes)
	}
	return ret
}

// oceanwpHeaderCustomMenu is oceanwp_header_custom_menu().
func oceanwpHeaderCustomMenu() V { return applyFilters("ocean_custom_menu", S("")) }

// oceanwpHeaderLogoClasses is oceanwp_header_logo_classes().
func oceanwpHeaderLogoClasses() string {
	classes := List("clr")
	if !Loose(S(""), mod("ocean_responsive_logo", nil)) {
		classes.Push(S("has-responsive-logo"))
	}
	if Loose(S("full_screen"), S(oceanwpHeaderStyle())) && Truthy(oceanwpHeaderFullScreenLogo()) {
		classes.Push(S("has-full-screen-logo"))
	}
	return aImplode(" ", applyFilters("ocean_header_logo_classes", classes))
}

// oceanwpMenuSearchStyle is oceanwp_menu_search_style().
func oceanwpMenuSearchStyle() string {
	style := applyFilters("ocean_menu_search_style", mod("ocean_menu_search_style", "drop_down"))
	if !Truthy(style) {
		style = S("drop_down")
	}
	return style.String()
}

// oceanwpMobileMenuSearchStyle is oceanwp_mobile_menu_search_style().
func oceanwpMobileMenuSearchStyle() string {
	style := applyFilters("oceanwp_mobile_menu_search_style", mod("ocean_mobile_menu_search_style", "disabled"))
	if !Truthy(style) {
		style = S("disabled")
	}
	return style.String()
}

// oceanwpAddSearchToMenu is oceanwp_add_search_to_menu(), the
// wp_nav_menu_items filter: the search toggle after the main menu's items.
func oceanwpAddSearchToMenu(items string, args V) string {
	if !Loose(S("main_menu"), args.Get("theme_location")) {
		return items
	}
	searchStyle := S(oceanwpMenuSearchStyle())
	headerStyle := oceanwpHeaderStyle()
	if !Truthy(searchStyle) || Loose(S("disabled"), searchStyle) || headerStyle == "top" || headerStyle == "vertical" {
		return items
	}
	class, ariaCtrls := "", ""
	switch {
	case Loose(S("drop_down"), searchStyle):
		class, ariaCtrls = " search-dropdown-toggle", "searchform-dropdown"
	case Loose(S("header_replace"), searchStyle):
		class, ariaCtrls = " search-header-replace-toggle", "searchform-header-replace"
	case Loose(S("overlay"), searchStyle):
		class, ariaCtrls = " search-overlay-toggle", "searchform-overlay"
	}
	var b strings.Builder
	b.WriteString(items)
	b.WriteString("<li class=\"search-toggle-li\" " + applyFilters("oceanwp_attrs_nav_search_bar", S("")).String() + ">")
	if headerStyle == "full_screen" {
		b.WriteString("<form action=\"" + aHomeURL() + "\" class=\"header-searchform\" aria-label=\"" + EscHTML(oceanwpThemeStrings("owp-string-search-form-label")) + "\">")
		b.WriteString("<span class=\"search-text\">" + EscHTML(oceanwpThemeStrings("owp-string-mobile-fs-search-text")) + "<span><i></i><i></i><i></i></span></span>")
		b.WriteString("<input aria-label=\"" + EscHTML(oceanwpThemeStrings("owp-string-fullscreen-submit-search")) + "\" type=\"search\" name=\"s\" value=\"\" autocomplete=\"off\" />")
		// WPML's language field is left out.
		b.WriteString("</form>")
	} else {
		tag, attrs := "a", ""
		if oceanwpIsAccessibilityFeatureEnabled("ocean_accessibility_header_search_tags", none) {
			tag, attrs = "button", "type=\"button\""
		} else {
			// The Customizer preview's "#" is left out.
			attrs = "href=\"" + escURL(get("home_url", S("/#")).String()) + "\""
		}
		b.WriteString("<" + tag + " " + attrs + " class=\"site-search-toggle" + class + "\" aria-expanded=\"false\" aria-controls=\"" + EscHTML(ariaCtrls) + "\">")
		b.WriteString("<span class=\"screen-reader-text\">")
		b.WriteString(EscHTML(oceanwpThemeStrings("owp-string-website-search-icon")))
		b.WriteString("</span>")
		b.WriteString(oceanwpIcon("search", "", "", "", true, false))
		b.WriteString("</" + tag + ">")
	}
	b.WriteString("</li>")
	return b.String()
}

// oceanwpTopHeaderSearch is oceanwp_top_header_search().
func oceanwpTopHeaderSearch() {
	searchStyle := S(oceanwpMenuSearchStyle())
	if !Loose(S("top"), S(oceanwpHeaderStyle())) || !Truthy(searchStyle) || Loose(S("disabled"), searchStyle) {
		return
	}
	class := ""
	switch {
	case Loose(S("drop_down"), searchStyle):
		class = " search-dropdown-toggle"
	case Loose(S("header_replace"), searchStyle):
		class = " search-header-replace-toggle"
	case Loose(S("overlay"), searchStyle):
		class = " search-overlay-toggle"
	}
	ariaAttrs := "aria-label=\"" + escHTML__("Search website") + "\" aria-expanded=\"false\""
	tag, attrs := "a", ""
	if oceanwpIsSemanticDesktopHeaderEnabled() {
		tag = "button"
		attrs = "type=\"button\" class=\"site-search-toggle" + EscHTML(class) + "\" " + ariaAttrs
	} else {
		attrs = "href=\"" + escURL(get("home_url", S("/#")).String()) + "\" class=\"site-search-toggle" + EscHTML(class) + "\" " + ariaAttrs
	}
	w("<div id=\"search-toggle\">")
	w("<" + tag + " " + attrs + ">")
	w(oceanwpIcon("search", "", "", "", true, false))
	w("</" + tag + ">")
	w("</div>")
}

// oceanwpMobileMenuStyle is oceanwp_mobile_menu_style().
func oceanwpMobileMenuStyle() string {
	style := mod("ocean_mobile_menu_style", "dropdown")
	if !Truthy(style) {
		style = S("dropdown")
	}
	return applyFilters("ocean_mobile_menu_style", style).String()
}
