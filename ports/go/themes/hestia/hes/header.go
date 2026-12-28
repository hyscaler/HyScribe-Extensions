// SPDX-License-Identifier: AGPL-3.0-or-later

package hes

import (
	"regexp"
	"strconv"
	"strings"
)

// Hestia_Header, Hestia_Top_Bar and Hestia_Footer.

func componentOff(context string) bool {
	return Same(applyFilters("hestia_filter_components_toggle", B(false), S(context)), B(true))
}

func headerAlignment() string {
	return themeMod("hestia_header_alignment", applyFilters("hestia_header_alignment_default", S("left"))).String()
}

func fullScreenMenu() bool { return Truthy(themeMod("hestia_full_screen_menu", B(false))) }

// navigation is Hestia_Header::navigation().
func navigation() {
	if componentOff("header") {
		return
	}
	w("\t\t<nav class=\"navbar navbar-default ", escAttr(headerClasses()), "\">\n\t\t\t")
	do("hestia_before_header_content_hook")
	w("\t\t\t<div class=\"container\">\n\t\t\t\t")
	if !fullScreenMenu() {
		navbarSidebar()
	}
	navbarHeader()
	if Truthy(applyFilters("hestia_header_show_primary_menu", B(true))) {
		menu(Map("theme_location", "primary", "container", "div", "container_class", "collapse navbar-collapse",
			"container_id", "main-navigation", "menu_class", "nav navbar-nav"))
	}
	w("\t\t\t</div>\n\t\t\t")
	do("hestia_after_header_content_hook")
	w("\t\t</nav>\n\t\t")
}

func headerClasses() string {
	transparent := transparentNavClass()
	class := transparent
	if a := headerAlignment(); a != "" && a != "0" {
		class += " hestia_" + a
	}
	if fullScreenMenu() {
		class += " full-screen-menu"
	}
	if !Truthy(themeMod("hestia_top_bar_hide", B(true))) {
		class += " header-with-topbar"
	}
	blogFront := !optionValue("show_on_front").Is("page") && is("is_front_page")
	if !strings.Contains(transparent, "navbar-transparent") && (!is("is_front_page") || blogFront ||
		Truthy(themeMod("disable_frontpage_sections", B(false))) || Truthy(themeMod("hestia_big_title_hide", B(false)))) {
		class += " navbar-not-transparent"
	}
	if !Truthy(themeMod("hestia_navbar_sticky", B(true))) {
		class = strings.ReplaceAll(class, "navbar-color-on-scroll", "") + " navbar-static-top"
	} else {
		class += " navbar-fixed-top"
	}
	return class
}

func transparentNavClass() string {
	class := " navbar-color-on-scroll navbar-transparent"
	if is("is_front_page") && Truthy(themeMod("disable_frontpage_sections", B(false))) {
		class = ""
	}
	if !Truthy(headerTransparent()) {
		class = ""
	}
	if Truthy(themeMod("hestia_big_title_hide", B(false))) {
		class = " no-slider"
	}
	return class
}

// headerTransparent is handle_header_transparent(); the per page switch is Hestia Pro's.
func headerTransparent() V {
	nav := B(false)
	if !Truthy(nav) && is("is_front_page") && !is("is_home") {
		nav = themeMod("hestia_navbar_transparent", applyFilters("hestia_navbar_transparent_default", B(true)))
	}
	return nav
}

func navbarSidebar() {
	if headerAlignment() != "right" {
		return
	}
	w(`<div class="header-sidebar-wrapper">`)
	if is("is_active_sidebar", S("header-sidebar")) {
		w("\t\t\t\t<div class=\"header-widgets-wrapper\">\n\t\t\t\t\t")
		echo("dynamic_sidebar", S("header-sidebar"))
		w("\t\t\t\t</div>\n\t\t\t")
	}
	w(`</div>`)
}

func navbarHeader() {
	w("\t\t<div class=\"navbar-header\">\n\t\t\t<div class=\"title-logo-wrapper\">\n\t\t\t\t<a class=\"navbar-brand\" href=\"", escURLValue(get("home_url", S("/")).String()),
		"\"\n\t\t\t\t\t\ttitle=\"")
	echo("bloginfo", S("name"))
	w("\">\n\t\t\t\t\t", logo(), "</a>\n\t\t\t</div>\n\t\t\t")
	if fullScreenMenu() {
		navbarSidebar()
	}
	w("\t\t\t")
	navbarToggle()
	w("\t\t</div>\n\t\t")
}

func navbarToggle() {
	if !is("has_nav_menu", S("primary")) {
		return
	}
	w("\t\t<div class=\"navbar-toggle-wrapper\">\n\t\t\t")
	do("hestia_before_navbar_toggle_hook")
	w("\t\t\t<button type=\"button\" class=\"navbar-toggle\" data-toggle=\"collapse\" data-target=\"#main-navigation\">\n\t\t\t\t")
	icon := `<span class="icon-bar"></span><span class="icon-bar"></span><span class="icon-bar"></span>`
	if Truthy(themeMod("hestia_mobile_menu_icon_status", B(false))) {
		if mobile := themeMod("hestia_mobile_menu_icon", S(icon)); Truthy(mobile) {
			icon = mobile.String()
		}
		w("\t\t\t\t")
	}
	w("\t\t\t\t", ksesPost(icon), "\t\t\t\t<span class=\"sr-only\">", EscHTML(__("Toggle Navigation")), "</span>\n\t\t\t</button>\n\t\t\t")
	do("hestia_after_navbar_toggle_hook")
	w("\t\t</div>\n\t\t")
}

// attachmentSrc is wp_get_attachment_image_src( $id, 'full' )[0], or "".
func attachmentSrc(id V) string {
	src := get("wp_get_attachment_image_src", id, S("full"))
	if src.K == Arr && src.Len() > 0 {
		return src.Values()[0].String()
	}
	return ""
}

func logoSize(id V) (string, string) {
	md := get("wp_get_attachment_metadata", id)
	width, height := "", ""
	if Truthy(md.Get("width")) {
		width = md.Get("width").String()
	}
	if Truthy(md.Get("height")) {
		height = md.Get("height").String()
	}
	return width, height
}

// logo is Hestia_Header::logo().
func logo() string {
	name := get("get_bloginfo", S("name")).String()
	out := "<p>" + name + "</p>"
	transparentHeader := themeMod("hestia_navbar_transparent", applyFilters("hestia_navbar_transparent_default", B(true)))
	customLogo := themeMod("custom_logo", none)
	display := mod("hestia_logo_display", "only-logo").String()
	main := attachmentSrc(customLogo)
	transparent := attachmentSrc(themeMod("hestia_transparent_header_logo", none))
	isTrue := Same(transparentHeader, B(true))
	if (main == "" || main == "0") && (transparent == "" || transparent == "0" || Same(transparentHeader, B(false))) {
		return out
	}
	if (main == "" || main == "0") && transparent != "" && isTrue {
		out = `<p class="hestia-hide-if-transparent">` + name + `</p>`
	}
	if main != "" && main != "0" {
		class := ""
		if transparent != "" && transparent != "0" {
			class = `class="hestia-hide-if-transparent"`
		}
		alt := meta(customLogo.Int(), "_wp_attachment_image_alt")
		if alt == "" || alt == "0" {
			alt = name
		}
		width, height := logoSize(customLogo)
		out = `<img ` + class + ` src="` + escURLValue(main) + `" alt="` + escAttr(alt) + `" width="` + escAttr(width) + `" height="` + escAttr(height) + `">`
	}
	if transparent != "" && transparent != "0" && isTrue {
		id := get("attachment_url_to_postid", S(transparent))
		width, height := logoSize(id)
		alt := meta(id.Int(), "_wp_attachment_image_alt")
		if alt == "" || alt == "0" {
			alt = name
		}
		out += `<img class="hestia-transparent-logo" src="` + escURLValue(transparent) + `" alt="` + escAttr(alt) + `" width="` + escAttr(width) + `" height="` + escAttr(height) + `">`
	}
	desc := get("get_bloginfo", S("description")).String()
	switch display {
	case "right-text":
		return sprintf(`<div class="hestia-title-with-logo hestia-text-right"><div class="hestia-logo">%s</div><div class="hestia-title-tagline-wrap"><div class="site-title">%s</div><small>%s</small></div></div>`, out, name, desc)
	case "left-text":
		return sprintf(`<div class="hestia-title-with-logo hestia-text-left"><div class="hestia-logo">%s</div><div class="hestia-title-tagline-wrap"><div class="site-title">%s</div><small>%s</small></div></div>`, out, name, desc)
	case "bottom-text":
		return sprintf(`<div class="hestia-logo-on-top hestia-text-bottom"><div class="hestia-logo">%s</div><div class="hestia-title-tagline-wrap"><div class="site-title">%s</div><small>%s</small></div></div>`, out, name, desc)
	}
	return out
}

// primaryMenuArgs is modify_primary_menu(), on wp_nav_menu_args.
func primaryMenuArgs(args V) V {
	if !args.Get("theme_location").Is("primary") {
		return args
	}
	out := args.Copy()
	out.Set("items_wrap", S(`<ul id="%1$s" class="%2$s">`+"%3$s"+applyFilters("hestia_after_primary_navigation_addons", S(searchInMenu())).String()+`</ul>`))
	return out
}

func searchInMenu() string {
	if !Truthy(themeMod("hestia_search_in_menu", B(false))) {
		return ""
	}
	return `<li class="hestia-search-in-menu">` + `<div class="hestia-nav-search">` + get("get_search_form", B(false)).String() + `</div>` +
		`<a class="hestia-toggle-search"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" width="16" height="16"><path d="M505 442.7L405.3 343c-4.5-4.5-10.6-7-17-7H372c27.6-35.3 44-79.7 44-128C416 93.1 322.9 0 208 0S0 93.1 0 208s93.1 208 208 208c48.3 0 92.7-16.4 128-44v16.3c0 6.4 2.5 12.5 7 17l99.7 99.7c9.4 9.4 24.6 9.4 33.9 0l28.3-28.3c9.4-9.4 9.4-24.6.1-34zM208 336c-70.7 0-128-57.2-128-128 0-70.7 57.2-128 128-128 70.7 0 128 57.2 128 128 0 70.7-57.2 128-128 128z"></path></svg></a>` +
		`</li>`
}

// maybeEnqueueMegaMenu is Hestia_Header::maybe_enqueue_mega_menu().
func maybeEnqueueMegaMenu() {
	locations := get("get_nav_menu_locations")
	if !locations.Exists("primary") {
		return
	}
	for _, item := range get("wp_get_nav_menu_items", locations.Get("primary")).Values() {
		classes := item.Get("classes")
		if classes.K != Arr {
			continue
		}
		if InArray("hestia-mega-menu", classes) || InArray("hestia-mm-col", classes) || InArray("hestia-mm-heading", classes) {
			if is("is_rtl") {
				register(false, "hestia-mega-menu-rtl", "assets/css/mega-menu-rtl.min.css", nil, "all")
			} else {
				register(false, "hestia-mega-menu", "assets/css/mega-menu.min.css", nil, "all")
			}
			return
		}
	}
}

// menu is wp_nav_menu() with Hestia_Bootstrap_Navwalker: WordPress's
// markup made into the walker's, or the walker's fallback. The walker
// calls nav_menu_css_class without the depth, so under a depth of 1 an item
// keeps menu-item-has-children: the whole tree is asked for and the sub
// menus taken out.
func menu(args V) {
	setFlag("walker")
	call := args.Copy()
	call.Set("fallback_cb", B(false))
	call.Set("echo", B(false))
	flat := args.Get("depth").Int() == 1
	if flat {
		call.Set("depth", I(0))
	}
	out := get("wp_nav_menu", call)
	if !Truthy(out) {
		menuFallback(applyFilters("wp_nav_menu_args", ParseArgs(args, Map("container", "div", "container_class", "", "container_id", "", "menu_class", "menu", "menu_id", ""))))
		return
	}
	markup := out.String()
	if flat {
		markup = dropSubMenus(markup)
	}
	w(walkerMarkup(markup))
}

// dropSubMenus takes the sub menus out of core's markup as its walker
// leaves them out under a depth of 1: from the newline before each list to
// the one after it.
func dropSubMenus(core string) string {
	open := "\n" + subMenuUL
	var b strings.Builder
	for {
		next := strings.Index(core, open)
		if next < 0 {
			return b.String() + core
		}
		b.WriteString(core[:next])
		core = core[next+len(open):]
		for level := 1; level > 0; {
			o, c := strings.Index(core, "<ul"), strings.Index(core, "</ul>")
			if c < 0 {
				return b.String()
			}
			if o >= 0 && o < c {
				level++
				core = core[o+3:]
			} else {
				level--
				core = core[c+len("</ul>"):]
			}
		}
		core = strings.TrimPrefix(core, "\n")
	}
}

// menuFallback is Hestia_Bootstrap_Navwalker::fallback().
func menuFallback(args V) {
	if !site.h.Can("edit_theme_options") {
		return
	}
	out := ""
	container := args.Get("container").String()
	if Truthy(args.Get("container")) {
		out = "<" + container
		if Truthy(args.Get("container_id")) {
			out += ` id="` + args.Get("container_id").String() + `"`
		}
		if Truthy(args.Get("container_class")) {
			out += ` class="` + args.Get("container_class").String() + `"`
		}
		out += ">"
	}
	out += "<ul"
	if Truthy(args.Get("menu_id")) {
		out += ` id="` + args.Get("menu_id").String() + `"`
	}
	if Truthy(args.Get("menu_class")) {
		out += ` class="` + args.Get("menu_class").String() + `"`
	}
	out += `><li><a href="` + escURLValue(ctx("admin_url", S("nav-menus.php")).String()) + `">Add a menu</a></li></ul>`
	if Truthy(args.Get("container")) {
		out += "</" + container + ">"
	}
	w(kses(out, Map("a", Map("href", NewArray()), "div", Map("id", NewArray(), "class", NewArray()), "ul", Map("class", NewArray()), "li", NewArray())))
}

var (
	menuLI    = regexp.MustCompile(`<li((?:\s+[a-zA-Z_:-]+="[^"]*")*)>`)
	menuA     = regexp.MustCompile(`^<a((?:\s+[a-zA-Z_:-]+="[^"]*")*)>`)
	menuAttr  = regexp.MustCompile(`\s+([a-zA-Z_:-]+)="([^"]*)"`)
	tagsAny   = regexp.MustCompile(`<[^>]*>`)
	subMenuUL = `<ul class="sub-menu">`
)

func attrs(s string) ([]string, map[string]string) {
	var names []string
	values := map[string]string{}
	for _, m := range menuAttr.FindAllStringSubmatch(s, -1) {
		names = append(names, m[1])
		values[m[1]] = m[2]
	}
	return names, values
}

func hasClass(classes, name string) bool {
	for _, c := range strings.Fields(classes) {
		if c == name {
			return true
		}
	}
	return false
}

// stripTags is strip_tags().
func stripTags(s string) string { return tagsAny.ReplaceAllString(s, "") }

const caret = `<span class="caret"><svg aria-hidden="true" focusable="false" data-prefix="fas" data-icon="chevron-down" class="svg-inline--fa fa-chevron-down fa-w-14" role="img" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 448 512"><path d="M207.029 381.476L12.686 187.132c-9.373-9.373-9.373-24.569 0-33.941l22.667-22.667c9.357-9.357 24.522-9.375 33.901-.04L224 284.505l154.745-154.021c9.379-9.335 24.544-9.317 33.901.04l22.667 22.667c9.373 9.373 9.373 24.569 0 33.941L240.971 381.476c-9.373 9.372-24.569 9.372-33.942 0z"></path></svg></span></span></a>`

// walkerMarkup makes Walker_Nav_Menu's items Hestia_Bootstrap_Navwalker's.
// What WordPress does not print is lost: an item's description, and a
// title attribute that matches the item's title.
func walkerMarkup(core string) string {
	var b strings.Builder
	depth := 0
	at := 0
	for at < len(core) {
		next := len(core)
		li := menuLI.FindStringSubmatchIndex(core[at:])
		if li != nil {
			next = at + li[0]
		}
		sub := strings.Index(core[at:], subMenuUL)
		if sub >= 0 && at+sub < next {
			next = at + sub
			b.WriteString(countUL(core[at:next], &depth))
			b.WriteString(`<ul role="menu" class="dropdown-menu">`)
			depth++
			at = next + len(subMenuUL)
			continue
		}
		if li == nil {
			b.WriteString(countUL(core[at:], &depth))
			break
		}
		b.WriteString(countUL(core[at:next], &depth))
		_, liAttrs := attrs(core[at+li[2] : at+li[3]])
		end := at + li[1]
		a := menuA.FindStringSubmatchIndex(core[end:])
		closeA := -1
		if a != nil {
			closeA = strings.Index(core[end+a[1]:], "</a>")
		}
		if !hasClass(liAttrs["class"], "menu-item") || a == nil || closeA < 0 {
			b.WriteString(core[next:end])
			at = end
			continue
		}
		_, aAttrs := attrs(core[end+a[2] : end+a[3]])
		text := core[end+a[1] : end+a[1]+closeA]
		b.WriteString(walkerItem(liAttrs, aAttrs, text, depth))
		at = end + a[1] + closeA + len("</a>")
	}
	return b.String()
}

// countUL follows the closing tags of sub menus.
func countUL(s string, depth *int) string {
	*depth -= strings.Count(s, "</ul>")
	*depth = max(*depth, 0)
	return s
}

func walkerItem(li, a map[string]string, text string, depth int) string {
	classes := li["class"]
	children := hasClass(classes, "menu-item-has-children")
	if children && !flag("accessibility_js") {
		setFlag("accessibility_js")
		site.fail("wp_add_inline_script", site.h.AddInline(true, "hestia_scripts", accessibilityJS, false))
	}
	attrTitle := a["title"]
	if strings.EqualFold(attrTitle, "divider") && depth >= 1 {
		return `<li role="presentation" class="divider">`
	}
	class := classes
	if children && depth == 0 {
		class += " dropdown"
	} else if children && depth > 0 {
		class += " dropdown dropdown-submenu"
	}
	if hasClass(classes, "current-menu-item") {
		class += " active"
	}
	out := "<li"
	if id, ok := li["id"]; ok {
		out += ` id="` + id + `"`
	}
	if class != "" {
		out += ` class="` + class + `"`
	}
	out += ">"
	title := attrTitle
	if title == "" {
		title = escAttr(stripTags(text))
	}
	rel := strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(a["rel"], "privacy-policy"), " "))
	href := a["href"]
	if children && href == "" {
		href = "#"
	}
	var atts strings.Builder
	for _, kv := range [][2]string{{"title", title}, {"target", a["target"]}, {"rel", rel}, {"href", href}} {
		if kv[1] != "" && kv[1] != "0" {
			atts.WriteString(" " + kv[0] + `="` + kv[1] + `"`)
		}
	}
	if children {
		atts.WriteString(` class="dropdown-toggle"`)
	}
	if hasClass(classes, "social-item") {
		text = ""
	}
	heading := hasClass(classes, "hestia-mm-heading")
	switch {
	case attrTitle != "":
		out += "<a" + atts.String() + `><i class="` + escAttr(displayFAIcon(attrTitle)) + `"></i>&nbsp;`
	case heading && a["href"] == "#":
		out += `<span class="mm-heading-wrapper">`
	case heading:
		out += `<span class="mm-heading-wrapper"><a` + atts.String() + ">"
	default:
		out += "<a" + atts.String() + ">"
	}
	out += text
	if children {
		out += ` <span class="caret-wrap" aria-pressed="false" aria-label="` + escAttr(__("Open Submenu")) + `" tabindex="0" role="button">` + caret
	} else {
		out += "</a>"
	}
	if depth >= 1 {
		if m := menuItemClass.FindStringSubmatch(classes); m != nil {
			if d := menuDescription(m[1]); d != "" && d != " " {
				out += `<span class="hestia-mm-description">` + d + `</span>`
			}
		}
	}
	return out
}

var menuItemClass = regexp.MustCompile(`(?:^| )menu-item-([0-9]+)(?: |$)`)

// menuDescription is the description wp_setup_nav_menu_item() gives a
// menu item: its text trimmed to 200 words, through nav_menu_description.
func menuDescription(id string) string {
	n, _ := strconv.ParseInt(id, 10, 64)
	content := ctx("get_post_field", S("post_content"), I(n)).String()
	return applyFilters("nav_menu_description", S(trimWords(content, 200))).String()
}

// trimWords is wp_trim_words( $text, $num_words ) for languages that count words.
func trimWords(original string, n int) string {
	more := __("&hellip;")
	words := strings.FieldsFunc(pure("wp_strip_all_tags", original), func(r rune) bool {
		return r == '\n' || r == '\r' || r == '\t' || r == ' '
	})
	text := strings.Join(words, " ")
	if len(words) > n {
		text = strings.Join(words[:n], " ") + more
	}
	return applyFilters("wp_trim_words", S(text), I(int64(n)), S(more), S(original)).String()
}

const accessibilityJS = "\n\t\tvar menuCarets = document.querySelectorAll(\n\t\t\t'ul.nav li > a > .caret-wrap'\n\t\t);\n\t\tArray.prototype.forEach.call(menuCarets, function (caretElem) {\n \t\t\tcaretElem.addEventListener( 'keydown', function (event) {\n\t\t\t\tconst key = event.key;\n \t\t\t\tconst keyCode = event.keyCode || event.which;\n \t\t\t\tconst isEnter = key === 'Enter' || keyCode === 13;\n\t\t\t\tif ( isEnter ) {\n \t\t\t\t\tevent.preventDefault();\n \t\t\t\t\tevent.stopPropagation();\n \t\t\t\t\tcaretElem.parentElement.classList.toggle('active');\n \t\t\t\t\tif ( caretElem.getAttribute('aria-pressed') ) {\n \t\t\t\t\t\tcaretElem.setAttribute(\n \t\t\t\t\t\t\t'aria-pressed',\n \t\t\t\t\t\t\tcaretElem.getAttribute('aria-pressed') === 'true' ? 'false' : 'true'\n \t\t\t\t\t\t);\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t});\n\t\t\tcaretElem.parentElement.parentElement.addEventListener( 'focusout', function (event) {\n\t\t\t\t// If focus is still in the element, do nothing\n\t\t\t\tif ( caretElem.parentElement.parentElement.contains(event.relatedTarget) ) {\n\t\t\t\t\treturn;\n\t\t\t\t}\n\t\t\t\tcaretElem.parentElement.classList.remove('active');\n\t\t\t\tcaretElem.setAttribute('aria-pressed', 'false');\n\t\t\t});\n\t\t} );\n\t\t"

// sidebarAccessibilityStyle is the walker's inline_style_for_sidebar(), once.
func sidebarAccessibilityStyle() {
	if !flag("walker") || flag("walker_style") {
		return
	}
	setFlag("walker_style")
	w(`<style>ul.navbar-nav li:focus-within > a.active:has(.caret-wrap) + .dropdown-menu { opacity: 1; visibility: visible; }</style>`)
}

// topBar is Hestia_Top_Bar::top_bar_content().
func topBar() {
	if componentOff("header") || Truthy(themeMod("hestia_top_bar_hide", B(true))) {
		return
	}
	w(`<div class="hestia-top-bar">`)
	w("\t\t<div class=\"container\">\n\t\t\t<div class=\"row\">\n\t\t\t\t")
	if is("is_active_sidebar", S("sidebar-top-bar")) {
		w("\t\t\t\t\t<div class=\"", escAttr(topBarSidebarClass()), "\">\n\t\t\t\t\t\t")
		echo("dynamic_sidebar", S("sidebar-top-bar"))
		w("\t\t\t\t\t</div>\n\t\t\t\t\t")
	}
	w("\t\t\t\t<div class=\"", escAttr(topBarMenuClass()), "\">\n\t\t\t\t\t")
	menu(Map("theme_location", "top-bar-menu", "depth", 1, "container", "div", "container_id", "top-bar-navigation", "menu_class", "nav top-bar-nav"))
	w("\t\t\t\t</div>\n\t\t\t</div><!-- /.row -->\n\t\t</div><!-- /.container -->\n\t\t")
	w(`</div>`)
}

func topBarLeft() bool {
	return themeMod("hestia_top_bar_alignment", applyFilters("hestia_top_bar_alignment_default", S("right"))).Is("left")
}

func topBarSidebarClass() string {
	class := "pull-left"
	if topBarLeft() {
		class = "pull-right"
	}
	class += " col-md-6"
	if !is("has_nav_menu", S("top-bar-menu")) && !site.h.Can("edit_theme_options") {
		class += " col-md-12"
	}
	return class
}

func topBarMenuClass() string {
	class := "pull-right"
	if topBarLeft() {
		class = "pull-left"
	}
	if is("is_active_sidebar", S("sidebar-top-bar")) {
		return class + " col-md-6 top-widgets-placeholder"
	}
	return class + " col-md-12"
}

func topBarCSS() string {
	css := ""
	background := mod("hestia_top_bar_background_color", "#363537")
	if Truthy(background) {
		css += ".hestia-top-bar, .hestia-top-bar .widget.widget_shopping_cart .cart_list {\n\t\t\tbackground-color: " + EscHTML(background.String()) + "\n\t\t}\n\t\t.hestia-top-bar .widget .label-floating input[type=search]:-webkit-autofill {\n\t\t\t-webkit-box-shadow: inset 0 0 0px 9999px " + EscHTML(background.String()) + "\n\t\t}"
	}
	text := mod("hestia_top_bar_text_color", "#ffffff").String()
	if Truthy(background) {
		css += ".hestia-top-bar, .hestia-top-bar .widget .label-floating input[type=search], .hestia-top-bar .widget.widget_search form.form-group:before, .hestia-top-bar .widget.widget_product_search form.form-group:before, .hestia-top-bar .widget.widget_shopping_cart:before {\n\t\t\tcolor: " + EscHTML(text) + "\n\t\t} \n\t\t.hestia-top-bar .widget .label-floating input[type=search]{\n\t\t\t-webkit-text-fill-color:" + EscHTML(text) + " !important \n\t\t}\n\t\t.hestia-top-bar div.widget.widget_shopping_cart:before, .hestia-top-bar .widget.widget_product_search form.form-group:before, .hestia-top-bar .widget.widget_search form.form-group:before{\n\t\t\tbackground-color: " + EscHTML(text) + "\n\t\t}"
	}
	if link := mod("hestia_top_bar_link_color", "#ffffff"); Truthy(link) {
		css += ".hestia-top-bar a, .hestia-top-bar .top-bar-nav li a {\n\t\t\tcolor: " + EscHTML(link.String()) + "\n\t\t}\n\t\t.hestia-top-bar ul li a[href*=\"mailto:\"]:before, .hestia-top-bar ul li a[href*=\"tel:\"]:before{\n\t\t\tbackground-color: " + EscHTML(link.String()) + "\n\t\t}\n\t\t"
	}
	if hover := mod("hestia_top_bar_link_color_hover", "#eeeeee"); Truthy(hover) {
		css += ".hestia-top-bar a:hover, .hestia-top-bar .top-bar-nav li a:hover {\n\t\t\tcolor: " + EscHTML(hover.String()) + "\n\t\t}\n\t\t.hestia-top-bar ul li:hover a[href*=\"mailto:\"]:before, .hestia-top-bar ul li:hover a[href*=\"tel:\"]:before{\n\t\t\tbackground-color: " + EscHTML(hover.String()) + "\n\t\t}\n\t\t"
	}
	return css
}

// inlineStyle is wp_add_inline_style( 'hestia_style', ... ).
func inlineStyle(css string) {
	site.fail("wp_add_inline_style", site.h.AddInline(false, "hestia_style", css, false))
}

var footerSidebars = []string{"footer-one-widgets", "footer-two-widgets", "footer-three-widgets", "footer-four-widgets"}

// footerWidgetAreas is get_theme_mod( 'hestia_nr_footer_widgets', '3' ) of the footer sidebars.
func footerWidgetAreas() []string {
	n := int(mod("hestia_nr_footer_widgets", "3").Int())
	if n < 0 {
		n = max(0, len(footerSidebars)+n)
	}
	return footerSidebars[:min(n, len(footerSidebars))]
}

func footerHasWidgets() bool {
	for _, s := range footerWidgetAreas() {
		if is("is_active_sidebar", S(s)) {
			return true
		}
	}
	return false
}

func creditsDefault() string {
	return sprintf(EscHTML(__("%1$s | Developed by %2$s")), EscHTML(__("Hestia")),
		sprintf(`<a href="%1$s" rel="nofollow">%2$s</a>`, escURLValue(__("https://themeisle.com")), "ThemeIsle"))
}

// footerContent is Hestia_Footer::the_footer_content().
func footerContent() {
	if componentOff("footer") {
		return
	}
	credits := themeMod("hestia_general_credits", S(creditsDefault()))
	if !footerHasWidgets() && !is("has_nav_menu", S("footer")) && !Truthy(credits) {
		return
	}
	do("hestia_before_footer_hook")
	class := "footer-black"
	if !mod("hestia_footer_background_color", "#323437").Is("#323437") {
		class = ""
	}
	w("\t\t<footer class=\"footer ", escAttr(class), " footer-big\">\n\t\t\t")
	do("hestia_before_footer_content_hook")
	w("\t\t\t<div class=\"container\">\n\t\t\t\t")
	do("hestia_before_footer_widgets_hook")
	w("\t\t\t\t")
	if areas := footerWidgetAreas(); footerHasWidgets() && len(areas) > 0 {
		w("\n\t\t<div class=\"content\">\n\t\t\t<div class=\"row\">\n\t\t\t\t")
		for _, s := range areas {
			if is("is_active_sidebar", S(s)) {
				w(`<div class="`, escAttr(footerColumnClass()), `">`)
				echo("dynamic_sidebar", S(s))
				w(`</div>`)
			}
		}
		w("\t\t\t</div>\n\t\t</div>\n\t\t<hr/>\n\t\t")
	}
	w("\t\t\t\t")
	do("hestia_after_footer_widgets_hook")
	w("\t\t\t\t")
	w(`<div class="hestia-bottom-footer-content">`)
	do("hestia_do_bottom_footer_content")
	w(`</div>`)
	w("\t\t\t</div>\n\t\t\t")
	do("hestia_after_footer_content_hook")
	w("\t\t</footer>\n\t\t")
	do("hestia_after_footer_hook")
}

func footerColumnClass() string {
	n := mod("hestia_nr_footer_widgets", "3")
	if !Truthy(n) {
		return "col-md-4"
	}
	d := n.Int()
	if d != 0 && 12%d == 0 {
		return "col-md-" + itoa(max(12/d, -12/d))
	}
	f := 12 / n.Float()
	if f < 0 {
		f = -f
	}
	return "col-md-" + F(f).String()
}

func copyrightAlignment(left, center, otherwise string) string {
	switch mod("hestia_copyright_alignment", "right").String() {
	case "left":
		return left
	case "center":
		return center
	}
	return otherwise
}

// bottomFooter is Hestia_Footer::bottom_footer_content(), which prints the default credits.
func bottomFooter() {
	if is("has_nav_menu", S("footer")) {
		echo("wp_nav_menu", Map("theme_location", "footer", "depth", 1, "container", "ul", "menu_class", "footer-menu"))
	}
	w(`<div class="copyright `, escAttr(copyrightAlignment("pull-left", "hestia-center", "pull-right")), `">`, ksesPost(creditsDefault()), `</div>`)
}

// footerMenuArgs is modify_footer_menu_classes(), on wp_nav_menu_args.
func footerMenuArgs(args V) V {
	if !args.Get("theme_location").Is("footer") {
		return args
	}
	out := args.Copy()
	out.Set("menu_class", S(args.Get("menu_class").String()+" "+copyrightAlignment("pull-right", "hestia-center", "pull-left")))
	return out
}

func footerCSS() string {
	css := ""
	background := mod("hestia_footer_background_color", "#323437")
	text := mod("hestia_footer_text_color", "#fff")
	widgetText := mod("hestia_footer_widget_text_color", "#5e5e5e")
	selector := "footer.footer.footer-black"
	if !background.Is("#323437") {
		selector = "footer.footer"
	}
	if Truthy(background) {
		css += selector + " { background: " + EscHTML(background.String()) + "}"
	}
	if Truthy(text) {
		css += selector + ".footer-big { color: " + EscHTML(text.String()) + " }"
		css += selector + " a { color: " + EscHTML(text.String()) + "}"
	}
	if Truthy(widgetText) {
		css += selector + " hr { border-color: " + EscHTML(widgetText.String()) + "}"
		css += ".footer-big p, .widget, .widget code, .widget pre { color: " + EscHTML(widgetText.String()) + "}"
	}
	return css
}
