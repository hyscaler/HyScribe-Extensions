// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import (
	"slices"
	"strings"
)

// The theme's callbacks in the order PHP adds them: functions.php's
// constructor requires inc/helpers.php and the files after it before it
// adds its own hooks, and the Customizer's CSS classes are created on
// after_setup_theme at 4, after every file's hooks.
func init() {
	registerHeader()
	registerFrame()
	registerContent()
	registerEmoji()
	registerHeaderIcons()
	registerGutenberg()
	registerTheme()
	registerCSS()
}

// registerTheme adds OCEANWP_Theme_Class's front end hooks (functions.php 45 to 95).
func registerTheme() {
	action("after_setup_theme", 10, 0, func([]V) { themeSetup() })
	action("widgets_init", 10, 0, func([]V) { registerSidebars() })
	action("wp_enqueue_scripts", 10, 0, func([]V) { themeJS() })
	action("wp_enqueue_scripts", 10, 0, func([]V) { themeCSS() })
	action("wp_head", 1, 0, func([]V) { pingbackHeader() })
	action("wp_head", 1, 0, func([]V) {
		w(applyFilters("ocean_meta_viewport", S(`<meta name="viewport" content="width=device-width, initial-scale=1">`)).String())
	})
	filter("wp_headers", 10, 1, func(a []V) V {
		h := a[0]
		if h.K == Arr {
			h = h.Copy()
			h.Set("X-UA-Compatible", S("IE=edge"))
		}
		return h
	})
	filter("wp_list_categories", 10, 1, func(a []V) V { return S(listCategoriesCount(a[0].String())) })
	filter("embed_oembed_html", 99, 4, func(a []V) V { return S(responsiveEmbed(a[0].String(), arg(a, 1).String())) })
	filter("post_class", 10, 3, func(a []V) V { return postClass(a[0], arg(a, 2)) })
	filter("the_author_posts_link", 10, 1, func(a []V) V { return S(authorPostsLink(a[0].String())) })
	filter("ocean_enqueue_generated_files", 10, 1, func([]V) V { return B(false) })
}

// arg is $args[i], null when the hook passed fewer.
func arg(a []V, i int) V {
	if i < len(a) {
		return a[i]
	}
	return none
}

// registerGutenberg is OceanWP_Gutenberg_Editor's front end hook.
func registerGutenberg() {
	action("after_setup_theme", 10, 0, func([]V) {
		for _, f := range []string{"align-wide", "wp-block-styles", "responsive-embeds", "editor-styles"} {
			site.fail("add_theme_support", site.h.AddSupport(f))
		}
		site.fail("add_editor_style", site.h.AddEditorStyle("assets/css/gutenberg/gutenberg-editor.min.css"))
	})
}

// registerEmoji is the block of helpers.php that takes WordPress's emoji
// scripts off when ocean_performance_emoji is disabled: decided per request.
func registerEmoji() {
	action("init", 10, 0, func([]V) {
		if !emojiDisabled() {
			return
		}
		for _, c := range []struct {
			hook, fn string
			priority int32
		}{
			{"the_content_feed", "wp_staticize_emoji", 10},
			{"comment_text_rss", "wp_staticize_emoji", 10},
			{"wp_mail", "wp_staticize_emoji_for_email", 10},
			{"wp_print_styles", "print_emoji_styles", 10},
			{"wp_head", "print_emoji_detection_script", 7},
		} {
			site.fail("remove_action", site.h.RemoveCore(c.hook, c.fn, c.priority))
		}
	})
	filter("emoji_svg_url", 10, 1, func(a []V) V {
		if emojiDisabled() {
			return B(false)
		}
		return a[0]
	})
}

// emojiDisabled is get_theme_mod( 'ocean_performance_emoji', 'enabled' ) === 'disabled',
// with OceanWP's migration of the older ocean_disable_emoji setting.
func emojiDisabled() bool {
	return Truthy(mod("ocean_disable_emoji", false)) || modIs("ocean_performance_emoji", "enabled", "disabled")
}

// lightboxSetting is ocean_performance_lightbox with its migration from ocean_disable_lightbox.
func lightboxSetting() V {
	if Truthy(mod("ocean_disable_lightbox", false)) {
		return S("disabled")
	}
	return mod("ocean_performance_lightbox", "enabled")
}

// themeSetup is OCEANWP_Theme_Class::theme_setup().
func themeSetup() {
	site.fail("content_width", site.h.SetContentWidth(1200))
	site.fail("register_nav_menus", site.h.RegisterNavMenus([][2]string{
		{"topbar_menu", escHTML__("Top Bar")},
		{"main_menu", escHTML__("Main")},
		{"footer_menu", escHTML__("Footer")},
		{"mobile_menu", escHTML__("Mobile (optional)")},
	}))
	site.fail("add_theme_support", site.h.AddSupport("post-formats", List("video", "gallery", "audio", "quote", "link")))
	for _, f := range []string{"title-tag", "automatic-feed-links", "post-thumbnails"} {
		site.fail("add_theme_support", site.h.AddSupport(f))
	}
	site.fail("add_theme_support", site.h.AddSupport("custom-header", applyFilters("ocean_custom_header_args",
		Map("width", 2000, "height", 1200, "flex-height", true, "video", true, "video-active-callback", "__return_true"))))
	site.fail("add_theme_support", site.h.AddSupport("custom-logo", applyFilters("ocean_custom_logo_args",
		Map("height", 45, "width", 164, "flex-height", true, "flex-width", true))))
	site.fail("add_theme_support", site.h.AddSupport("html5", List("comment-form", "comment-list", "gallery", "caption", "style", "script", "widgets")))
	for _, f := range []string{"woocommerce", "wc-product-gallery-zoom", "wc-product-gallery-lightbox", "wc-product-gallery-slider"} {
		site.fail("add_theme_support", site.h.AddSupport(f))
	}
	site.fail("add_editor_style", site.h.AddEditorStyle("assets/css/editor-style.min.css"))
	site.fail("add_theme_support", site.h.AddSupport("customize-selective-refresh-widgets"))
	themeLog()
}

// themeLog is OCEANWP_Theme_Class::oceanwp_theme_log(): the version first
// installed is kept once, as PHP keeps it on its first page view.
func themeLog() {
	if Truthy(getOption("oceanwp_theme_installed_version", B(false))) {
		return
	}
	site.fail("update_option", site.h.UpdateOption("oceanwp_theme_installed_version", S(Version)))
}

// addImageSize is add_image_size().
func addImageSize(name string, width, height int64, crop V) {
	site.fail("add_image_size", site.h.AddImageSize(name, uint32(width), uint32(height), crop))
}

// registerSidebars is OCEANWP_Theme_Class::register_sidebars().
func registerSidebars() {
	heading := applyFilters("ocean_sidebar_widget_heading_tag", mod("ocean_sidebar_widget_heading_tag", "h4")).String()
	foot := applyFilters("ocean_footer_widget_heading_tag", mod("ocean_footer_widget_heading_tag", "h4")).String()
	add := func(name, id, description, box, tag string) {
		_, err := site.h.RegisterSidebar(Map("name", escHTML__(name), "id", id, "description", escHTML__(description),
			"before_widget", `<div id="%1$s" class="`+box+` %2$s clr">`, "after_widget", "</div>",
			"before_title", "<"+tag+` class="widget-title">`, "after_title", "</"+tag+">"))
		site.fail("register_sidebar", err)
	}
	add("Default Sidebar", "sidebar", "Widgets in this area will be displayed in the left or right sidebar area if you choose the Left or Right Sidebar layout.", "sidebar-box", heading)
	add("Left Sidebar", "sidebar-2", "Widgets in this area are used in the left sidebar region if you use the Both Sidebars layout.", "sidebar-box", heading)
	if Truthy(mod("ocean_search_custom_sidebar", true)) {
		add("Search Results Sidebar", "search_sidebar", "Widgets in this area are used in the search result page.", "sidebar-box", heading)
	}
	add("Footer 1", "footer-one", "Widgets in this area are used in the first footer region.", "footer-widget", foot)
	add("Footer 2", "footer-two", "Widgets in this area are used in the second footer region.", "footer-widget", foot)
	add("Footer 3", "footer-three", "Widgets in this area are used in the third footer region.", "footer-widget", foot)
	add("Footer 4", "footer-four", "Widgets in this area are used in the fourth footer region.", "footer-widget", foot)
}

// pingbackHeader is OCEANWP_Theme_Class::pingback_header().
func pingbackHeader() {
	if is("is_singular") && is("pings_open") {
		w(`<link rel="pingback" href="`, escURL(get("get_bloginfo", S("pingback_url")).String()), "\">\n")
	}
}

// The theme's paths in the package's public/ folder.
const (
	jsDir  = "assets/js/"
	cssDir = "assets/css/"
)

func register(script bool, handle, src string, deps []string, version, placement string) {
	site.fail("wp_register", site.h.Register(Asset{Script: script, Handle: handle, Src: src, Deps: deps, Version: version, Placement: placement}))
}

func enqueue(script bool, handle string) { site.fail("wp_enqueue", site.h.Enqueue(script, handle)) }

// enqueueNew is wp_enqueue_script() or wp_enqueue_style() of a handle with its file.
func enqueueNew(script bool, handle, src string, deps []string, version, placement string) {
	register(script, handle, src, deps, version, placement)
	enqueue(script, handle)
}

// themeCSS is OCEANWP_Theme_Class::theme_css().
func themeCSS() {
	site.fail("wp_deregister_style", site.h.Deregister(false, "font-awesome"))
	site.fail("wp_deregister_style", site.h.Deregister(false, "fontawesome"))
	if modIs("ocean_performance_fontawesome", "enabled", "enabled") {
		enqueueNew(false, "font-awesome", "assets/fonts/fontawesome/css/all.min.css", nil, "6.7.2", "all")
	}
	if modIs("ocean_performance_simple_line_icons", "enabled", "enabled") {
		enqueueNew(false, "simple-line-icons", cssDir+"third/simple-line-icons.min.css", nil, "2.4.0", "all")
	}
	enqueueNew(false, "oceanwp-style", cssDir+"style.min.css", nil, Version, "all")
	if !modIs("oceanwp_single_post_header_style", "default", "default") && is("is_single") && get("get_post_type").Is("post") {
		enqueueNew(false, "oceanwp-blog-headers", cssDir+"blog/blog-post-headers.css", nil, Version, "all")
	}
	register(false, "ow-perfect-scrollbar", cssDir+"third/perfect-scrollbar.css", nil, "1.5.0", "all")
	register(false, "oceanwp-hamburgers", cssDir+"third/hamburgers/hamburgers.min.css", nil, Version, "all")
	styles := oceanwpHamburgersStyles()
	for _, class := range keysOf(styles) {
		register(false, "oceanwp-"+class, cssDir+"third/hamburgers/types/"+class+".css", nil, Version, "all")
	}
	if menu := mod("ocean_mobile_menu_open_hamburger", "default"); !Empty(menu) && !menu.Is("default") {
		enqueue(false, "oceanwp-hamburgers")
		// WordPress queues no handle it has not registered.
		if slices.Contains(keysOf(styles), menu.String()) {
			enqueue(false, "oceanwp-"+menu.String())
		}
	}
	if oceanwpHeaderStyle() == "vertical" {
		enqueue(false, "oceanwp-hamburgers")
		enqueue(false, "oceanwp-spin")
		enqueue(false, "ow-perfect-scrollbar")
	}
	if oceanwpIsAccessibilityFeatureEnabled("ocean_accessibility_mode", none) {
		enqueueNew(false, "oceanwp-a11y-style", cssDir+"a11y.min.css", nil, Version, "all")
	}
}

// hamburgers are the styles of oceanwp_hamburgers_styles(), in order.
var hamburgers = [][2]string{
	{"default", "Default Icon"}, {"3dx", "3D X"}, {"3dx-r", "3D X Reverse"}, {"3dy", "3D Y"}, {"3dy-r", "3D Y Reverse"},
	{"3dxy", "3D XY"}, {"3dxy-r", "3D XY Reverse"}, {"arrow", "Arrow"}, {"arrow-r", "Arrow Reverse"}, {"arrowalt", "Arrowalt"},
	{"arrowalt-r", "Arrowalt Reverse"}, {"arrowturn", "Arrowturn"}, {"arrowturn-r", "Arrowturn Reverse"}, {"boring", "Boring"},
	{"collapse", "Collapse"}, {"collapse-r", "Collapse Reverse"}, {"elastic", "Elastic"}, {"elastic-r", "Elastic Reverse"},
	{"minus", "Minus"}, {"slider", "Slider"}, {"slider-r", "Slider Reverse"}, {"spin", "Spin"}, {"spin-r", "Spin Reverse"},
	{"spring", "Spring"}, {"spring-r", "Spring Reverse"}, {"stand", "Stand"}, {"stand-r", "Stand Reverse"},
	{"squeeze", "Squeeze"}, {"vortex", "Vortex"}, {"vortex-r", "Vortex Reverse"},
}

// oceanwpHamburgersStyles is oceanwp_hamburgers_styles().
func oceanwpHamburgersStyles() V {
	styles := NewArray()
	for _, h := range hamburgers {
		styles.Set(h[0], S(escHTML__(h[1])))
	}
	return applyFilters("ocean_hamburgers_styles", styles)
}

// themeJS is OCEANWP_Theme_Class::theme_js(); OceanWP adds no scripts under AMP, which HyScribe does not serve.
func themeJS() {
	localize := localizeArray()
	deps := []string{"jquery"}
	if is("is_singular") && is("comments_open") && Truthy(getOption("thread_comments", B(false))) {
		enqueue(true, "comment-reply")
	}
	enqueue(true, "imagesloaded")
	register(true, "ow-isotop", jsDir+"vendors/isotope.pkgd.min.js", []string{}, "3.0.6", "1")
	register(true, "ow-flickity", jsDir+"vendors/flickity.pkgd.min.js", []string{}, Version, "1")
	register(true, "ow-magnific-popup", jsDir+"vendors/magnific-popup.min.js", []string{"jquery"}, Version, "1")
	register(true, "ow-sidr", jsDir+"vendors/sidr.js", []string{}, Version, "1")
	register(true, "ow-perfect-scrollbar", jsDir+"vendors/perfect-scrollbar.min.js", []string{}, Version, "1")
	register(true, "ow-smoothscroll", jsDir+"vendors/smoothscroll.min.js", []string{}, Version, "")
	enqueueNew(true, "oceanwp-main", jsDir+"theme.min.js", deps, Version, "1")
	site.fail("wp_localize_script", site.h.Localize("oceanwp-main", "oceanwpLocalize", localize))
	deps = append(deps, "oceanwp-main")
	script := func(handle, file string) {
		enqueueNew(true, handle, jsDir+file, append([]string(nil), deps...), Version, "1")
	}
	if oceanwpBlogGridStyle() == "masonry" {
		deps = append(deps, "ow-isotop")
		enqueue(true, "ow-isotop")
		script("oceanwp-blog-masonry", "blog-masonry.min.js")
	}
	switch oceanwpHeaderStyle() {
	case "full_screen":
		script("oceanwp-full-screen-menu", "full-screen-menu.min.js")
	case "vertical":
		deps = append(deps, "ow-perfect-scrollbar")
		enqueue(true, "ow-perfect-scrollbar")
		script("oceanwp-vertical-header", "vertical-header.min.js")
	}
	switch oceanwpMobileMenuStyle() {
	case "dropdown":
		script("oceanwp-drop-down-mobile-menu", "drop-down-mobile-menu.min.js")
	case "fullscreen":
		script("oceanwp-full-screen-mobile-menu", "full-screen-mobile-menu.min.js")
	case "sidebar":
		deps = append(deps, "ow-sidr")
		enqueue(true, "ow-sidr")
		script("oceanwp-sidebar-mobile-menu", "sidebar-mobile-menu.min.js")
	}
	switch oceanwpMenuSearchStyle() {
	case "drop_down":
		script("oceanwp-drop-down-search", "drop-down-search.min.js")
	case "header_replace":
		script("oceanwp-header-replace-search", "header-replace-search.min.js")
	case "overlay":
		script("oceanwp-overlay-search", "overlay-search.min.js")
	}
	if oceanwpMobileMenuSearchStyle() != "disabled" {
		script("oceanwp-mobile-search-icon", "mobile-search-icon.min.js")
	}
	if oceanwpBlogEntryEqualHeights() {
		script("oceanwp-equal-height-elements", "equal-height-elements.min.js")
	}
	if oceanwpGalleryIsLightboxEnabled() || lightboxSetting().Is("enabled") {
		deps = append(deps, "ow-magnific-popup")
		enqueue(true, "ow-magnific-popup")
		script("oceanwp-lightbox", "ow-lightbox.min.js")
	}
	deps = append(deps, "ow-flickity")
	enqueue(true, "ow-flickity")
	script("oceanwp-slider", "ow-slider.min.js")
	if modIs("ocean_performance_scroll_effect", "enabled", "enabled") {
		script("oceanwp-scroll-effect", "scroll-effect.min.js")
	}
	if oceanwpDisplayScrollUpButton() {
		script("oceanwp-scroll-top", "scroll-top.min.js")
	}
	if modIs("ocean_performance_custom_select", "enabled", "enabled") {
		script("oceanwp-select", "select.min.js")
	}
	if modIs("ocean_blog_pagination_style", "standard", "infinite_scroll") || modIs("ocean_woo_pagination_style", "standard", "infinite_scroll") {
		script("oceanwp-infinite-scroll", "ow-infinite-scroll.min.js")
	}
	if modIs("ocean_blog_pagination_style", "standard", "load_more") || modIs("ocean_woo_pagination_style", "standard", "load_more") {
		script("oceanwp-load-more", "ow-load-more.min.js")
	}
	register(true, "nicescroll", jsDir+"vendors/support-old-oceanwp-addons/jquery.nicescroll.min.js", []string{"jquery"}, Version, "1")
}

// localizeArray is OCEANWP_Theme_Class::localize_array().
func localizeArray() V {
	target := oceanwpMobileMenuDropdownTarget()
	side := mod("ocean_mobile_menu_sidr_direction", "left")
	if !Truthy(side) {
		side = S("left")
	}
	offset := mod("ocean_scroll_effect_offset_value", false)
	if !Truthy(offset) {
		offset = I(0)
	}
	return applyFilters("ocean_localize_array", Map(
		"nonce", site.h.Nonce("oceanwp"),
		"isRTL", B(is("is_rtl")),
		"menuSearchStyle", oceanwpMenuSearchStyle(),
		"mobileMenuSearchStyle", oceanwpMobileMenuSearchStyle(),
		"sidrSource", oceanwpSidrMenuSource(),
		"sidrDisplace", Truthy(mod("ocean_mobile_menu_sidr_displace", true)),
		"sidrSide", side,
		"sidrDropdownTarget", target,
		"verticalHeaderTarget", oceanwpVerticalHeaderDropdownTarget(),
		"mobileDropdownTarget", target,
		"fullscreenDropdownTarget", oceanwpMobileMenuFullscreenDropdownTarget(),
		"semanticMobileHeader", oceanwpIsSemanticMobileHeaderEnabled(),
		"semanticDesktopHeader", oceanwpIsSemanticDesktopHeaderEnabled(),
		"customScrollOffset", offset,
		"customSelects", ".woocommerce-ordering .orderby, #dropdown_product_cat, .widget_categories select, .widget_archive select, .single-product .variations_form .variations select",
		"loadMoreLoadingText", escHTML__("Loading..."),
	))
}

// listCategoriesCount is OCEANWP_Theme_Class::wp_list_categories_args().
func listCategoriesCount(links string) string {
	links = strings.ReplaceAll(links, "</a> (", `</a> <span class="cat-count-span">(`)
	return strings.ReplaceAll(links, ")", ")</span>")
}

// oembedHosts are the hosts of OCEANWP_Theme_Class::add_responsive_wrap_to_oembeds(),
// matched as strpos() matches them, the patterns among them as text too.
var oembedHosts = []string{
	"vimeo.com", "youtube.com", "youtu.be", "blip.tv", "money.cnn.com", "dailymotion.com", "flickr.com", "hulu.com",
	"kickstarter.com", "vine.co", "soundcloud.com",
	`#http://((m|www)\.)?youtube\.com/watch.*#i`, `#https://((m|www)\.)?youtube\.com/watch.*#i`,
	`#http://((m|www)\.)?youtube\.com/playlist.*#i`, `#https://((m|www)\.)?youtube\.com/playlist.*#i`,
	`#http://youtu\.be/.*#i`, `#https://youtu\.be/.*#i`, `#https?://(.+\.)?vimeo\.com/.*#i`,
	`#https?://(www\.)?dailymotion\.com/.*#i`, `#https?://dai\.ly/*#i`, `#https?://(www\.)?hulu\.com/watch/.*#i`,
	`#https?://wordpress\.tv/.*#i`, `#https?://(www\.)?funnyordie\.com/videos/.*#i`, `#https?://vine\.co/v/.*#i`,
	`#https?://(www\.)?collegehumor\.com/video/.*#i`, `#https?://(www\.|embed\.)?ted\.com/talks/.*#i`,
}

// responsiveEmbed is OCEANWP_Theme_Class::add_responsive_wrap_to_oembeds().
func responsiveEmbed(html, url string) string {
	hosts := NewArray()
	for _, h := range oembedHosts {
		hosts.Push(S(h))
	}
	for _, h := range applyFilters("ocean_oembed_responsive_hosts", hosts).Values() {
		if strings.Contains(url, h.String()) {
			return `<p class="responsive-video-wrap clr">` + html + `</p>`
		}
	}
	return `<div class="oceanwp-oembed-wrap clr">` + html + `</div>`
}

// postClass is OCEANWP_Theme_Class::post_class(). PHP reads the global
// post, which is the filter's post wherever OceanWP prints post_class(),
// related posts included: the port, which does not loop them, reads that.
func postClass(classes, post V) V {
	classes = classes.Copy()
	if classes.K != Arr {
		classes = NewArray()
	}
	classes.Push(S("entry"))
	id := post.Int()
	media := func(key string) bool {
		v, err := site.h.Meta(id, key)
		site.fail("get_post_meta", err)
		return Truthy(v)
	}
	if is("has_post_thumbnail", I(id)) || media("ocean_post_self_hosted_media") || media("ocean_post_oembed") || media("ocean_post_video_embed") {
		classes.Push(S("has-media"))
	}
	return classes
}

// authorPostsLink is OCEANWP_Theme_Class::the_author_posts_link().
func authorPostsLink(link string) string {
	schema := oceanwpGetSchemaMarkup("author_link")
	name := oceanwpGetSchemaMarkup("author_name")
	if schema == "" {
		return link
	}
	link = strings.Replace(link, `rel="author"`, `rel="author"`+schema, -1)
	if name != "" && !strings.Contains(link, `itemprop="name"`) {
		link = wrapFirstLinkText(link, `<span`+name+`>`, `</span>`)
	}
	return link
}

// wrapFirstLinkText is preg_replace( '/(<a\b[^>]*>)(.*?)(<\/a>)/is', '$1'.$open.'$2'.$close.'$3', $link, 1 ).
func wrapFirstLinkText(s, open, close string) string {
	lower := strings.ToLower(s)
	for at := 0; ; {
		i := strings.Index(lower[at:], "<a")
		if i < 0 {
			return s
		}
		i += at
		next := i + 2
		if next < len(s) && isWordByte(s[next]) {
			at = next
			continue
		}
		gt := strings.IndexByte(s[next:], '>')
		if gt < 0 {
			return s
		}
		start := next + gt + 1
		end := strings.Index(lower[start:], "</a>")
		if end < 0 {
			at = next
			continue
		}
		end += start
		return s[:start] + open + s[start:end] + close + s[end:]
	}
}

func isWordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}
