// SPDX-License-Identifier: AGPL-3.0-or-later

package asc

import (
	"regexp"
	"strings"
)

// The theme's callbacks, in the order functions.php and the files it
// requires add them.
func init() {
	action("after_setup_theme", 10, 0, func([]V) { setupTheme() })
	action("widgets_init", 10, 0, func([]V) { widgetsInit() })
	action("wp_enqueue_scripts", 1, 0, func([]V) { scripts() })
	filter("current_theme_supports-ascent_hooks", 10, 3, func(a []V) V { return B(hooksSupported(arg(a, 1), arg(a, 2))) })
	filter("wp_page_menu_args", 10, 1, func(a []V) V {
		args := arg(a, 0).Copy()
		args.Set("show_home", B(true))
		return args
	})
	filter("body_class", 10, 1, func(a []V) V {
		classes := arg(a, 0).Copy()
		if is("is_multi_author") {
			classes.Push(S("group-blog"))
		}
		return classes
	})
	filter("attachment_link", 10, 2, func(a []V) V { return S(imageNavigation(arg(a, 0).String(), arg(a, 1))) })
	// The Google font and the colour scheme are stylesheets of no version,
	// printed where wp_print_styles() prints them (see README).
	action("wp_head", 7, 0, func([]V) { fontLink() })
	action("wp_head", 8, 0, func([]V) { colorSchemeLink() })
	action("wp_head", 10, 0, func([]V) { dynamicCSS() })
	action("wp_head", 10, 0, func([]V) { customStyle() })
	filter("wp_get_attachment_metadata", 10, 1, func(a []V) V { return legacySizes(arg(a, 0)) })
}

func arg(args []V, i int) V {
	if i < len(args) {
		return args[i]
	}
	return none
}

// hookAreas are the areas of add_theme_support( 'ascent_hooks' ).
var hookAreas = List("all", "html", "body", "head", "header", "content", "entry", "comments", "sidebars", "sidebar", "footer")

// hooksSupported is ascent_current_theme_supports( $bool, $args, $registered ).
func hooksSupported(args, registered V) bool {
	areas := registered.Get("0")
	return inArrayLoose(args.Get("0"), areas) || inArrayLoose(S("all"), areas)
}

// inArrayLoose is in_array( $needle, $haystack ) with its loose comparison.
func inArrayLoose(needle, haystack V) bool {
	for _, v := range haystack.Values() {
		if Loose(needle, v) {
			return true
		}
	}
	return false
}

func support(feature string, args ...V) {
	site.fail("add_theme_support", site.h.AddSupport(feature, args...))
}

// setupTheme is ascent_setup(), without its import of the options of
// Ascent 1, which writes (see README).
func setupTheme() {
	site.fail("content_width", site.h.SetContentWidth(750))
	support("ascent_hooks", hookAreas)
	support("automatic-feed-links")
	support("post-thumbnails")
	support("title-tag")
	support("html5", List("comment-form", "comment-list", "gallery", "caption", "navigation-widgets"))
	support("wp-block-styles")
	support("align-wide")
	support("responsive-embeds")
	support("editor-styles")
	site.fail("add_editor_style", site.h.AddEditorStyle("assets/css/editor-style.css"))
	support("custom-logo", Map("height", 200, "width", 120, "flex-height", true))
	support("post-formats", List("aside", "image", "video", "quote", "link"))
	support("custom-background", applyFilters("ascent_custom_background_args", Map("default-color", "ffffff", "default-image", "")))
	banner := text("asc_default_banner_image")
	if !on("asc_default_banner_image") {
		banner = "%s/assets/images/banner.jpg"
		// A host that answers no template tag before a page renders gets
		// WordPress's placeholder, which get_header_image() fills in the same.
		if _, err := site.h.Get("get_template_directory_uri"); err == nil {
			banner = themeURI() + "assets/images/banner.jpg"
		}
	}
	support("custom-header", Map("width", 1920, "height", 300, "flex-height", false, "flex-width", false, "default-image", banner))
	site.fail("register_nav_menus", site.h.RegisterNavMenus([][2]string{{"main-menu", __("Main Menu")}}))
	size := func(name string, width, height uint32, crop bool) {
		site.fail("add_image_size", site.h.AddImageSize(name, width, height, B(crop)))
	}
	size("ascent-blog-page", 732, 9999, false)
	size("ascent-default-page", 1140, 9999, false)
	size("ascent-blog-post-thumb", 732, 447, true)
}

// widgetsInit is ascent_widgets_init().
func widgetsInit() {
	add := func(name, id, before string) {
		_, err := site.h.RegisterSidebar(Map("name", __(name), "id", id, "before_widget", before,
			"after_widget", "</aside>", "before_title", `<h3 class="widget-title">`, "after_title", "</h3>"))
		site.fail("register_sidebar", err)
	}
	add("Sidebar", "sidebar-1", `<aside id="%1$s" class="widget %2$s">`)
	add("Sidebar Footer", "sidebar-footer", `<aside id="%1$s" class="widget %2$s col-3">`)
}

// The minified files, as SCRIPT_DEBUG off picks them.
const (
	jsDir  = "assets/js/minified/"
	cssDir = "assets/css/minified/"
)

func enqueue(a Asset) {
	if !site.fail("wp_register", site.h.Register(a)) {
		site.fail("wp_enqueue", site.h.Enqueue(a.Script, a.Handle))
	}
}

func style(handle, src, version string) {
	enqueue(Asset{Handle: handle, Src: src, Version: version, Placement: "all"})
}

func script(handle, src, version string, deps ...string) {
	enqueue(Asset{Script: true, Handle: handle, Src: src, Deps: deps, Version: version})
}

// openSans is the font Ascent loads when no body font is chosen.
const openSans = "https://fonts.googleapis.com/css?family=Open+Sans:300italic,400italic,600italic,700italic,800italic,400,300,600,700,800"

// fontStyle is the Google font stylesheet ascent_scripts() queues: its handle and URL.
func fontStyle() (string, string) {
	family := text("asc_body_font_family")
	if !on("asc_body_font_family") {
		return "ascent-google-opensans", openSans
	}
	if _, u, _ := strings.Cut(family, "|||"); u != "" {
		u, _, _ = strings.Cut(u, "|||")
		return "ascent-google-font", setURLScheme(u, "https")
	}
	return "", ""
}

var schemePrefix = regexp.MustCompile(`^\w+://`)

// setURLScheme is set_url_scheme( $url, $scheme ) for http and https.
func setURLScheme(u, scheme string) string {
	u = strings.Trim(u, " \t\n\r\x00\x0b")
	if strings.HasPrefix(u, "//") {
		u = "http:" + u
	}
	return schemePrefix.ReplaceAllLiteralString(u, scheme+"://")
}

// scripts is Ascent_Enqueue_Scripts::ascent_scripts(), but for the Google
// font, which fontLink prints.
func scripts() {
	style("bootstrap", "assets/resources/bootstrap/css/bootstrap.min.css", "")
	swipebox := on("asc_enable_swipebox")
	if swipebox {
		style("swipebox", cssDir+"swipebox.min.css", "")
	}
	style("owl-carousel", cssDir+"owl.carousel.min.css", "")
	style("owl-theme", cssDir+"owl.theme.default.min.css", "")
	style("ascent-animations", cssDir+"animations.min.css", "")
	style("meanmenu", cssDir+"meanmenu.min.css", "")
	style("ascent-bootstrap-wp", cssDir+"bootstrap-wp.min.css", "")
	style("ascent-main", cssDir+"main.min.css", Version)
	style("ascent-style", "style.css", "")
	script("bootstrap", "assets/resources/bootstrap/js/bootstrap.min.js", "", "jquery")
	script("ascent-bootstrapwp", jsDir+"bootstrap-wp.min.js", Version, "jquery")
	enqueue(Asset{Script: true, Handle: "ascent-skip-link-focus-fix", Src: jsDir + "skip-link-focus-fix.min.js", Version: Version, Placement: "true"})
	if is("is_singular") && is("comments_open") && Truthy(getOption("thread_comments", B(false))) {
		site.fail("wp_enqueue_script", site.h.Enqueue(true, "comment-reply"))
	}
	if is("is_singular") && is("wp_attachment_is_image") {
		script("ascent-keyboard-image-navigation", jsDir+"keyboard-image-navigation.min.js", Version, "jquery")
	}
	if swipebox {
		script("swipebox", jsDir+"jquery.swipebox.min.js", Version, "jquery")
		script("ascent-swipebox-config", jsDir+"swipebox-config.min.js", Version, "jquery")
	}
	script("owl-carousel", jsDir+"owl.carousel.min.js", Version, "jquery")
	script("appear", jsDir+"jquery.appear.min.js", Version, "jquery")
	script("meanmenu", jsDir+"jquery.meanmenu.min.js", Version, "jquery")
	script("velocity", jsDir+"jquery.velocity.min.js", "", "jquery")
	script("ascent-appear-config", jsDir+"appear.config.min.js", "", "jquery")
	script("ascent-themejs", jsDir+"main.min.js", Version, "jquery")
	settings := Map("sliderPagination", on("asc_enable_home_slider_pagination"), "sliderNav", on("asc_enable_home_slider_navigation"),
		"menuLabel", __("Menu"), "submenuLabel", __("Submenu"))
	site.fail("wp_add_inline_script", site.h.AddInline(true, "ascent-themejs", "var ascentSettings = "+wpJSON(settings)+";", true))
	if on("asc_enable_sticky_header") {
		script("ascent-enable-sticky-header", jsDir+"enable-sticky-header.min.js", "", "jquery")
	}
}

// wpJSON is wp_json_encode() with its default flags: slashes and
// non-ASCII escaped.
func wpJSON(v V) string {
	var b strings.Builder
	for _, r := range EncodeJSON(v) {
		switch {
		case r == '/':
			b.WriteString(`\/`)
		case r > 0x7f && r <= 0xffff:
			b.WriteString(`\u` + hex4(r))
		case r > 0xffff:
			r -= 0x10000
			b.WriteString(`\u` + hex4(0xd800+(r>>10)) + `\u` + hex4(0xdc00+(r&0x3ff)))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func hex4(r rune) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[r>>12&15], digits[r>>8&15], digits[r>>4&15], digits[r&15]})
}

// styleLink is the tag wp_print_styles() prints for a stylesheet of no version.
func styleLink(handle, u string) {
	w("<link rel='stylesheet' id='", escAttr(handle), "-css' href='", escURL(u), "' media='all' />\n")
}

// fontLink prints the Google font ascent_scripts() queues first.
func fontLink() {
	if handle, u := fontStyle(); handle != "" {
		styleLink(handle, u)
	}
}

// colorSchemeLink is ascent_options_stylesheets_alt_style()'s stylesheet.
func colorSchemeLink() {
	scheme := text("asc_theme_color_scheme")
	if !on("asc_theme_color_scheme") || scheme == "default" {
		return
	}
	styleLink("ascent-color-scheme", themeURI()+"assets/css/theme-color-scheme/"+sanitizeFileName(scheme)+".css")
}

// imageNavigation is ascent_enhanced_image_navigation( $url, $id ).
func imageNavigation(u string, id V) string {
	if !is("is_attachment") && !is("wp_attachment_is_image", id) {
		return u
	}
	if parent := get("wp_get_post_parent_id", id); Truthy(parent) && !Loose(parent, id) {
		u += "#main"
	}
	return u
}

// legacySizes is ascent_legacy_image_sizes( $metadata ).
func legacySizes(metadata V) V {
	if !metadata.IsArray() || Empty(metadata.Get("sizes")) {
		return metadata
	}
	out := metadata.Copy()
	sizes := out.Get("sizes")
	for _, size := range []string{"blog-page", "default-page", "blog-post-thumb"} {
		if sizes.Isset(size) && !sizes.Isset("ascent-"+size) {
			sizes.Set("ascent-"+size, sizes.Get(size))
		}
	}
	return out
}
