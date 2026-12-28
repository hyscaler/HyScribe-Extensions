// SPDX-License-Identifier: AGPL-3.0-or-later

package hes

import (
	"net/url"
	"strings"
)

// The helpers of inc/helpers/layout-functions.php the front end uses.

// meta is get_post_meta( $id, $key, true ).
func meta(id int64, key string) string {
	v, err := site.h.Meta(id, key)
	if site.fail("get_post_meta", err) {
		return ""
	}
	return v.String()
}

func theID() int64 { return get("get_the_ID").Int() }

// currentPageID is hestia_get_current_page_id(): false is 0.
func currentPageID() V {
	if is("is_home") {
		if optionValue("show_on_front").Is("page") {
			return optionValue("page_for_posts")
		}
		return B(false)
	}
	if is("is_search") || is("is_archive") {
		return B(false)
	}
	return get("get_the_ID")
}

// blogLayoutDefault is hestia_get_blog_layout_default().
func blogLayoutDefault() string {
	if Truthy(themeMod("hestia_sidebar_on_single_post", B(false))) && Truthy(themeMod("hestia_sidebar_on_index", B(false))) {
		return "full-width"
	}
	return "sidebar-right"
}

// blogSidebarLayout is apply_filters( 'hestia_sidebar_layout', get_theme_mod( 'hestia_blog_sidebar_layout', $default ) ).
func blogSidebarLayout() string {
	return applyFilters("hestia_sidebar_layout", mod("hestia_blog_sidebar_layout", blogLayoutDefault())).String()
}

func pageSidebarLayout() string {
	return applyFilters("hestia_sidebar_layout", mod("hestia_page_sidebar_layout", "full-width")).String()
}

// hestiaLayout is hestia_layout().
func hestiaLayout() string {
	if is("is_page_template", S("page-templates/template-pagebuilder-full-width.php")) {
		return "main"
	}
	class := "main "
	general := themeMod("hestia_general_layout", applyFilters("hestia_boxed_layout_default", I(1)))
	if general.K != Null && Truthy(general) {
		class += applyFilters("hestia_boxed_layout", S(" main-raised ")).String()
	}
	return class
}

// excerptDefault is hestia_get_excerpt_default().
func excerptDefault() int64 {
	if is("is_active_sidebar", S("sidebar-1")) {
		return 40
	}
	return 75
}

// category is hestia_category(): the category links of a post, the current one for null.
func category(relTag bool, id V) string {
	disable := themeMod("hestia_disable_categories", S("one"))
	if !Truthy(disable) || disable.Is("none") {
		return ""
	}
	var b strings.Builder
	cats := get("get_the_category")
	if id.K != Null {
		cats = get("get_the_category", id)
	}
	for _, c := range cats.Values() {
		rel := ""
		if relTag {
			rel = ` rel="tag"`
		}
		name := c.Get("name").String()
		b.WriteString(`<a href="` + escURLValue(get("get_category_link", c.Get("term_id")).String()) + `" title="` +
			escAttr(sprintf(__("View all posts in %s"), name)) + `" ` + rel + `>` + EscHTML(name) + `</a> `)
		if disable.Is("one") {
			break
		}
	}
	return b.String()
}

// featuredPostsEnabled is hestia_featured_posts_enabled(): the categories, or null.
func featuredPostsEnabled() V {
	cats := themeMod("hestia_featured_posts_category", applyFilters("hestia_featured_posts_category_default", I(0)))
	if !Truthy(cats) {
		return none
	}
	if cats.K != Arr {
		l := NewArray()
		l.Push(cats)
		cats = l
	}
	if cats.Len() == 1 && !Truthy(cats.Values()[0]) {
		return none
	}
	return cats
}

// loadFA is hestia_load_fa(): Font Awesome is enqueued in the footer.
func loadFA() { setFlag("load_fa") }

// displayFAIcon is hestia_display_fa_icon().
func displayFAIcon(value string) string {
	loadFA()
	if !strings.HasPrefix(value, "fa-") {
		return value
	}
	return "fa " + value
}

// maybeTriggerFA is maybe_trigger_fa_loading() over strings, or arrays of them.
func maybeTriggerFA(v V) bool {
	if flag("load_fa") {
		return true
	}
	if !Truthy(v) {
		return false
	}
	if v.K == Arr {
		for _, s := range v.Values() {
			if s.K == Arr && maybeTriggerFA(s) {
				return true
			}
			if s.K == Str && strings.Contains(s.S, "fa-") {
				loadFA()
				return true
			}
		}
		return false
	}
	if strings.Contains(v.String(), "fa-") {
		loadFA()
		return true
	}
	return false
}

// hestiaEscAttr is hestia_esc_attr(): key="value" pairs from a string of them.
func hestiaEscAttr(attributes string) string {
	if attributes != "" && attributes != "0" {
		var out []string
		for _, a := range strings.Split(attributes, " ") {
			if a == "" || a == "0" {
				continue
			}
			parts := strings.Split(a, "=")
			out = append(out, escAttr(parts[0])+`="`+escAttr(strings.ReplaceAll(parts[len(parts)-1], `"`, ""))+`"`)
		}
		attributes = strings.Join(out, " ")
	}
	return " " + attributes
}

// isExternalURL is hestia_is_external_url(): a target attribute for a link to another host.
func isExternalURL(link string) string {
	attr := ""
	if u, err := url.Parse(link); err == nil && u.Host != "" {
		home, _ := url.Parse(get("home_url").String())
		if home == nil || u.Hostname() != home.Hostname() {
			attr = `target="_blank"`
		}
	}
	return applyFilters("hestia_external_url_attr", S(hestiaEscAttr(attr))).String()
}

// hexdec is PHP's hexdec(), which skips what is not a hex digit.
func hexdec(s string) int64 {
	var n int64
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			n = n*16 + int64(c-'0')
		case c >= 'a' && c <= 'f':
			n = n*16 + int64(c-'a'+10)
		case c >= 'A' && c <= 'F':
			n = n*16 + int64(c-'A'+10)
		}
	}
	return n
}

// hexRGB is hestia_hex_rgb(): nil for what is not a colour.
func hexRGB(input string) []int64 {
	if input == "" || input == "0" {
		return nil
	}
	input = strings.TrimPrefix(input, "#")
	switch len(input) {
	case 6:
		return []int64{hexdec(input[0:2]), hexdec(input[2:4]), hexdec(input[4:6])}
	case 3:
		return []int64{hexdec(input[0:1] + input[0:1]), hexdec(input[1:2] + input[1:2]), hexdec(input[2:3] + input[2:3])}
	}
	return nil
}

// rgbToRGBA is hestia_rgb_to_rgba().
func rgbToRGBA(rgb []int64, opacity V) string {
	if rgb == nil {
		return ""
	}
	parts := make([]string, len(rgb))
	for i, c := range rgb {
		parts[i] = itoa(c)
	}
	if Truthy(opacity) {
		o := opacity.String()
		if f := opacity.Float(); f > 1 || f < -1 {
			o = "1"
		}
		return EscHTML("rgba(" + strings.Join(parts, ",") + "," + o + ")")
	}
	return EscHTML("rgb(" + strings.Join(parts, ",") + ")")
}

// hexRGBA is hestia_hex_rgba().
func hexRGBA(input, opacity string) string { return rgbToRGBA(hexRGB(input), S(opacity)) }

// gradientColor is hestia_generate_gradient_color().
func gradientColor(input string, opacity V) string {
	rgb := hexRGB(input)
	if rgb == nil {
		return ""
	}
	rgb[0] = min(rgb[0]+66, 255)
	rgb[1] = min(rgb[1]+28, 255)
	rgb[2] = max(rgb[2]-21, 0)
	return rgbToRGBA(rgb, opacity)
}

// pure is a text helper of the host; one it does not serve leaves the text as it is.
func pure(name string, text string, args ...V) string {
	v := ctx(name, append([]V{S(text)}, args...)...)
	if v.K == Null {
		return text
	}
	return v.String()
}

// kses is wp_kses(); the host takes the allowed tags as JSON.
func kses(text string, allowed V) string { return pure("wp_kses", text, S(EncodeJSON(allowed))) }

func ksesPost(text string) string { return pure("wp_kses_post", text) }

// linkPages is hestia_wp_link_pages() over the current post's pages.
func linkPages(args V) {
	r := ParseArgs(args, Map("before", `<ul class="nav pagination pagination-primary">`, "after", `</ul>`,
		"link_before", "", "link_after", "", "next_or_number", "number",
		"nextpagelink", EscHTML(__("Next page")), "previouspagelink", EscHTML(__("Previous page")),
		"pagelink", "%", "echo", 1))
	r = applyFilters("wp_link_pages_args", r)
	pages := get("hes_link_pages")
	page, numpages, more := pages.Get("page").Int(), pages.Get("numpages").Int(), Truthy(pages.Get("more"))
	var b strings.Builder
	if Truthy(pages.Get("multipage")) {
		if r.Get("next_or_number").Is("number") {
			b.WriteString(r.Get("before").String())
			for i := int64(1); i < numpages+1; i++ {
				j := strings.ReplaceAll(r.Get("pagelink").String(), "%", itoa(i))
				link := r.Get("link_before").String()
				linked := i != page || (!more && page == 1)
				if linked {
					link += get("_wp_link_page", I(i)).String()
				} else {
					link += `<span class="page-numbers current">`
				}
				link += j
				if linked {
					link += "</a>"
				} else {
					link += "</span>"
				}
				link += r.Get("link_after").String()
				b.WriteString(" " + applyFilters("wp_link_pages_link", S(link), I(i)).String())
			}
			b.WriteString(r.Get("after").String())
		} else if more {
			b.WriteString(r.Get("before").String())
			if i := page - 1; i != 0 {
				link := get("_wp_link_page", I(i)).String() + r.Get("link_before").String() + r.Get("previouspagelink").String() + r.Get("link_after").String() + "</a>"
				b.WriteString(applyFilters("wp_link_pages_link", S(link), I(i)).String())
			}
			if i := page + 1; i <= numpages {
				link := get("_wp_link_page", I(i)).String() + r.Get("link_before").String() + r.Get("nextpagelink").String() + r.Get("link_after").String() + "</a>"
				b.WriteString(applyFilters("wp_link_pages_link", S(link), I(i)).String())
			}
			b.WriteString(r.Get("after").String())
		}
	}
	if Truthy(r.Get("echo")) {
		w(kses(b.String(), linkPagesTags))
	}
}

var linkPagesTags = Map("div", Map("class", NewArray(), "id", NewArray()), "ul", Map("class", NewArray()),
	"a", Map("href", NewArray(), "class", NewArray(), "rel", NewArray(), "title", NewArray(), "aria-current", NewArray()),
	"li", NewArray(), "span", Map("class", NewArray(), "aria-current", NewArray()))

var pagedLinks = Map("before", `<div class="text-center"> <ul class="nav pagination pagination-primary">`, "after", `</ul> </div>`, "link_before", `<li>`, "link_after", `</li>`)

// singlePagination is hestia_single_pagination().
func singlePagination() {
	w("\t\t<div class=\"section section-blog-info\">\n\t\t\t<div class=\"row\">\n\t\t\t\t<div class=\"col-md-8 col-md-offset-2\">\n\t\t\t\t\t<div class=\"row\">\n\t\t\t\t\t\t<div class=\"col-md-12\">\n\t\t\t\t\t\t\t")
	linkPages(pagedLinks)
	w("\t\t\t\t\t\t</div>\n\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t</div>\n\t\t")
}

// scrollIcons is hestia_scroll_icons().
func scrollIcons() V {
	return applyFilters("hestia_scroll_icons", Map(
		"stt-icon-style-1", `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 320 512" width="12.5px" height="20px"><path fill="currentColor" d="M177 255.7l136 136c9.4 9.4 9.4 24.6 0 33.9l-22.6 22.6c-9.4 9.4-24.6 9.4-33.9 0L160 351.9l-96.4 96.4c-9.4 9.4-24.6 9.4-33.9 0L7 425.7c-9.4-9.4-9.4-24.6 0-33.9l136-136c9.4-9.5 24.6-9.5 34-.1zm-34-192L7 199.7c-9.4 9.4-9.4 24.6 0 33.9l22.6 22.6c9.4 9.4 24.6 9.4 33.9 0l96.4-96.4 96.4 96.4c9.4 9.4 24.6 9.4 33.9 0l22.6-22.6c9.4-9.4 9.4-24.6 0-33.9l-136-136c-9.2-9.4-24.4-9.4-33.8 0z"></path></svg>`,
		"stt-icon-style-2", `<svg aria-hidden="true" role="img" xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 15 15"><rect width="15" height="15" fill="none"/><path fill="currentColor" d="M2,8.48l-.65-.65a.71.71,0,0,1,0-1L7,1.14a.72.72,0,0,1,1,0l5.69,5.7a.71.71,0,0,1,0,1L13,8.48a.71.71,0,0,1-1,0L8.67,4.94v8.42a.7.7,0,0,1-.7.7H7a.7.7,0,0,1-.7-.7V4.94L3,8.47a.7.7,0,0,1-1,0Z"/></svg>`,
		"stt-icon-style-3", `<svg aria-hidden="true" role="img" xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 15 15"><rect width="15" height="15" fill="none"/><path fill="currentColor" d="M14,12a1,1,0,0,1-.73-.32L7.5,5.47,1.76,11.65a1,1,0,0,1-1.4,0A1,1,0,0,1,.3,10.3l6.47-7a1,1,0,0,1,1.46,0l6.47,7a1,1,0,0,1-.06,1.4A1,1,0,0,1,14,12Z"/></svg>`,
		"stt-icon-style-4", `<svg aria-hidden="true" role="img" xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 15 15"><rect width="15" height="15" fill="none"/><path fill="currentColor" d="M14.71,10.3l-6.48-7a1,1,0,0,0-1.46,0l-6.48,7A1,1,0,0,0,1,12H14a1,1,0,0,0,.73-1.68Z"/></svg>`,
		"stt-icon-style-5", `<svg aria-hidden="true" role="img" xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 15 15"><rect width="15" height="15" fill="none"/><path fill="currentColor" d="M2,10.91l-.65-.65a.69.69,0,0,1,0-1L7,3.57a.72.72,0,0,1,1,0l5.69,5.7a.71.71,0,0,1,0,1l-.65.65a.71.71,0,0,1-1,0L8.67,7.37v6.56a.7.7,0,0,1-.7.7H7a.7.7,0,0,1-.7-.7V7.37L3,10.9A.69.69,0,0,1,2,10.91Z"/><rect fill="currentColor" x="1" y="0.37" width="13" height="2" rx="0.4"/></svg>`,
		"stt-icon-style-6", `<svg aria-hidden="true" role="img" xmlns="http://www.w3.org/2000/svg" width="15" height="15" viewBox="0 0 15 15"><rect width="15" height="15" fill="none"/><path fill="currentColor" d="M7.86,1.93l5.83,10.2a.8.8,0,0,1-1.08,1.1L8,10.65a.83.83,0,0,0-.78,0L2.39,13.36a.79.79,0,0,1-1.1-1L6.45,2A.8.8,0,0,1,7.86,1.93Z"/></svg>`,
	))
}

// iconTags is hestia_allow_icon_tag().
func iconTags() V {
	t := B(true)
	return applyFilters("hestia_allow_icon_tag", Map(
		"svg", Map("xmlns", t, "viewbox", t, "width", t, "height", t, "role", t, "aria-hidden", t),
		"path", Map("d", t, "fill", t),
		"rect", Map("width", t, "height", t, "x", t, "y", t, "fill", t, "rx", t),
	))
}

// noContentHeader is hestia_no_content_get_header().
func noContentHeader() {
	w("\t\t<!DOCTYPE html>\n\t\t<html ")
	echo("language_attributes")
	w(" class=\"no-js\">\n\t\t<head>\n\t\t\t<meta charset=\"")
	echo("bloginfo", S("charset"))
	w("\">\n\t\t\t<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n\t\t\t<link rel=\"profile\" href=\"http://gmpg.org/xfn/11\">\n\t\t\t")
	echo("wp_head")
	w("\t\t</head>\n\n\t\t<body ")
	echo("body_class")
	w(">\n\t\t")
	do("hestia_page_builder_content_body_before")
}

// noContentFooter is hestia_no_content_get_footer().
func noContentFooter() {
	do("hestia_page_builder_content_body_after")
	echo("wp_footer")
	w("\t\t</body>\n\t\t</html>\n\t\t")
}
