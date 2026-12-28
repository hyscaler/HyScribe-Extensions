// SPDX-License-Identifier: AGPL-3.0-or-later

package hes

import (
	"regexp"
	"strings"
)

// Hestia_Header_Layout_Manager, Hestia_Blog_Post_Layout, Hestia_Additional_Views,
// Hestia_Featured_Posts, Hestia_Sidebar_Layout_Manager, Hestia_Content_404,
// Hestia_Metabox_View and Hestia_Tweaks.

// headerLayout is apply_filters( 'hestia_header_layout', get_theme_mod( 'hestia_header_layout', 'default' ) ).
func headerLayout() string {
	return applyFilters("hestia_header_layout", mod("hestia_header_layout", "default")).String()
}

// doPageHeader is do_page_header(): markup a plugin prints on hestia_do_page_header
// takes the place of the hook's other callbacks.
func doPageHeader(hook string) {
	out := capture(func() { do("hestia_do_page_header") })
	if out != "" {
		setFlag("removed " + hook)
		w(out)
	}
}

// unlessRemoved is a callback of a hook do_page_header() may have emptied.
func unlessRemoved(hook string, fn func()) func([]V) {
	return func([]V) {
		if !flag("removed " + hook) {
			fn()
		}
	}
}

func archiveTitle(title V) V {
	switch {
	case is("is_category"):
		return get("single_cat_title", S(""), B(false))
	case is("is_tag"):
		return get("single_tag_title", S(""), B(false))
	case is("is_author"):
		return S(`<span class="vcard">` + get("get_the_author").String() + `</span>`)
	case is("is_year"):
		return get("get_the_date", S("Y"))
	case is("is_month"):
		return get("get_the_date", S("F Y"))
	case is("is_day"):
		return get("get_the_date", S("F j, Y"))
	case is("is_post_type_archive"):
		return get("post_type_archive_title", S(""), B(false))
	case is("is_tax"):
		return get("single_term_title", S(""), B(false))
	}
	return title
}

func intval(v V) int64 { return v.Int() }

// headerLayoutFilter is get_header_layout(), on hestia_header_layout.
func headerLayoutFilter(layout V) V {
	pageID := currentPageID()
	template := get("get_page_template_slug", pageID)
	if intval(optionValue("page_on_front")) == intval(pageID) && !Truthy(template) && !Same(themeMod("disable_frontpage_sections", B(false)), B(true)) {
		layout = S("default")
	}
	if (is("is_home") && is("is_front_page")) || is("is_archive") {
		layout = S("default")
	}
	if get("get_post_type").Is("jetpack-portfolio") {
		layout = S("default")
	}
	individual := ""
	if is("is_singular") || Same(optionValue("page_for_posts"), pageID) {
		individual = meta(pageID.Int(), "hestia_header_layout")
	}
	if individual != "" && individual != "0" {
		return S(individual)
	}
	return layout
}

func postPageHeader() {
	layout := headerLayout()
	if layout == "classic-blog" {
		setFlag("classic_blog")
		return
	}
	displayHeader(layout, "post")
}

func postPageBeforeContent() {
	if layout := headerLayout(); layout != "default" {
		w(renderHeader(layout))
	}
}

func displayHeader(layout, kind string) {
	w(`<div id="primary" class="`, escAttr(boxedHeaderClass()), ` page-header header-small" data-parallax="active" >`)
	if kind == "generic" || layout != "no-content" {
		w(renderHeader(layout))
	}
	renderHeaderBackground()
	w(`</div>`)
}

func boxedHeaderClass() string {
	layout := themeMod("hestia_general_layout", applyFilters("hestia_boxed_layout_default", I(1)))
	if layout.K != Null && Truthy(layout) {
		return "boxed-layout-header"
	}
	return ""
}

func classicHeaderClass() string {
	layout := blogSidebarLayout()
	switch {
	case get("get_post_type").Is("jetpack-portfolio"):
		return "col-md-12"
	case is("is_404"):
		return "col-md-10 col-md-offset-2"
	case is("is_page"), is("is_active_sidebar", S("sidebar-1")):
		return "col-md-12"
	case (layout == "full-width" || !is("is_active_sidebar", S("sidebar-1"))) && featuredPostsEnabled().K == Null:
		return "col-md-12"
	}
	return "col-md-10 col-md-offset-1"
}

func renderHeader(layout string) string {
	if is("is_attachment") {
		layout = "default"
	}
	out := ""
	if layout != "default" {
		out += "\t<div class=\"row\"><div class=\"" + classicHeaderClass() + `">`
	}
	out += headerContent(layout)
	out += postMeta(layout)
	if layout == "classic-blog" {
		out += imageInContent()
	}
	if layout != "default" {
		out += "</div></div>"
	} else {
		out = `<div class="container"><div class="row"><div class="col-md-10 col-md-offset-1 text-center">` + out + `</div></div></div>`
	}
	return out
}

func imageInContent() string {
	src := pageBackground()
	if src == "" {
		return ""
	}
	id := get("attachment_url_to_postid", S(src))
	alt := ""
	if Truthy(id) {
		alt = meta(id.Int(), "_wp_attachment_image_alt")
	}
	return `<img class="wp-post-image image-in-page" src="` + escURLValue(src) + `" alt="` + escAttr(alt) + `">`
}

func headerContent(layout string) string {
	class := "hestia-title"
	if layout != "default" {
		class += " title-in-content"
	}
	switch {
	case is("is_404"):
		return `<h1 class="hestia-title">` + EscHTML(__("Oops! That page can&rsquo;t be found.")) + `</h1>`
	case is("is_archive"):
		out := ""
		if title := get("get_the_archive_title"); Truthy(title) {
			out += `<h1 class="hestia-title">` + title.String() + `</h1>`
		}
		if d := get("get_the_archive_description"); Truthy(d) {
			out += `<h5 class="description">` + d.String() + `</h5>`
		}
		return out
	case is("is_search"):
		return `<h1 class="` + escAttr(class) + `">` + sprintf(EscHTML(__("Search Results for: %s")), get("get_search_query").String()) + `</h1>`
	}
	show := optionValue("show_on_front")
	switch {
	case is("is_front_page") && show.Is("page") && Truthy(themeMod("disable_frontpage_sections", B(false))):
		return `<h1 class="` + escAttr(class) + `">` + get("single_post_title", S(""), B(false)).String() + `</h1>`
	case is("is_front_page") && show.Is("posts"):
		return `<h1 class="` + escAttr(class) + `">` + get("get_bloginfo", S("description")).String() + `</h1>`
	case is("is_home"):
		return `<h1 class="` + escAttr(class) + `">` + get("single_post_title", S(""), B(false)).String() + `</h1>`
	}
	entry := ""
	if !is("is_page") {
		entry = "entry-title"
	}
	return `<h1 class="` + escAttr(class) + ` ` + escAttr(entry) + `">` + ksesPost(get("get_the_title").String()) + `</h1>`
}

func postMeta(layout string) string {
	if !is("is_single") {
		return ""
	}
	author := get("get_post_field", S("post_author"))
	name := get("get_the_author_meta", S("display_name"), author).String()
	url := get("get_author_posts_url", get("get_the_author_meta", S("ID"), author)).String()
	open, end := `<p class="author meta-in-content">`, `</p>`
	if layout == "default" {
		open, end = `<h4 class="author">`, `</h4>`
	}
	return open + applyFilters("hestia_single_post_meta", S(sprintf(EscHTML(__("Published by %1$s on %2$s")),
		sprintf(`<a href="%2$s" class="vcard author"><strong class="fn">%1$s</strong></a>`, EscHTML(name), escURLValue(url)),
		headerTimeTags()))).String() + end
}

func headerTimeTags() string {
	format := optionValue("date_format")
	t := `<time class="entry-date published" datetime="` + escAttr(get("get_the_date", S("c")).String()) + `" content="` +
		escAttr(get("get_the_date", S("Y-m-d")).String()) + `">` + EscHTML(get("get_the_time", format).String()) + `</time>`
	if Same(get("get_the_time", S("U")), get("get_the_modified_time", S("U"))) {
		return t
	}
	return t + `<time class="updated hestia-hidden" datetime="` + escAttr(get("get_the_modified_date", S("c")).String()) + `">` +
		EscHTML(get("get_the_time", format).String()) + `</time>`
}

func renderHeaderBackground() {
	image := applyFilters("hestia_header_image_filter", S(pageBackground())).String()
	div := `<div class="header-filter`
	switch {
	case image != "" && image != "0":
		div += `" style="background-image: url(` + escURLValue(image) + `);"`
	case !Truthy(get("get_background_image")):
		div += ` header-filter-gradient"`
	default:
		div += `"`
	}
	div += `></div>`
	w(applyFilters("hestia_header_wrapper_background_filter", S(div)).String())
}

func postPageBackground() string {
	if is("is_archive") {
		return ""
	}
	pid := currentPageID()
	if !Truthy(pid) {
		return ""
	}
	return get("get_the_post_thumbnail_url", pid).String()
}

func pageBackground() string {
	if Truthy(themeMod("hestia_header_image_sitewide", B(false))) {
		return escURLValue(get("get_header_image").String())
	}
	if t := postPageBackground(); t != "" && t != "0" {
		return escURLValue(t)
	}
	return escURLValue(get("get_header_image").String())
}

// Hestia_Blog_Post_Layout.

func fullContent() bool { return mod("hestia_blog_post_content_type", "excerpt").Is("content") }

func blogPost(layout string) {
	articleClass := articleClass(layout)
	wrapper := ""
	switch layout {
	case "default", "alt-1":
		wrapper = "col-sm-12"
		if is("has_post_thumbnail") {
			wrapper = "col-ms-7 col-sm-7"
		}
	case "alt-2":
		wrapper = "col-md-12"
		if is("is_sticky") && is("is_home") && !is("is_paged") {
			wrapper += " card featured-alt-2"
		}
	}
	row := "row "
	if layout == "alt-1" {
		row = "row alternative-blog-row "
	}
	pid := get("get_the_ID")
	out := "<article \n\t\tid=\"post-" + escAttr(pid.String()) + "\" \n\t\tclass=\"" + joined(get("get_post_class", S(articleClass), pid)) + `">`
	out += `<div class="` + escAttr(row) + `">`
	if layout == "default" {
		out += postThumbnail("default")
	}
	if layout != "alt-2" {
		out += `<div class= "` + escAttr(wrapper) + `">` + postBody("default") + `</div>`
	}
	if layout == "alt-1" {
		out += postThumbnail("default")
	}
	if layout == "alt-2" {
		out += `<div class= "` + escAttr(wrapper) + `">` + postThumbnail("alt-2") + postBody("alt-2") + `</div>`
	}
	w(out + `</div></article>`)
}

func gridLayout() V { return themeMod("hestia_grid_layout", I(1)) }

func articleClass(layout string) string {
	switch layout {
	case "default", "alt-1":
		if is("is_sticky") && is("is_home") && !is("is_paged") {
			return "card card-blog card-raised"
		}
		return "card card-blog card-plain"
	case "alt-2":
		grid := gridLayout()
		card := "card-no-width"
		if Same(grid, I(1)) {
			card = "card"
		}
		classes := card + " card-plain card-blog"
		if !fullContent() {
			classes += " text-center"
		}
		if !mod("hestia_alternative_blog_layout", "blog_normal_layout").Is("blog_alternative_layout2") {
			return classes
		}
		if Same(grid, I(1)) {
			return classes + " layout-alternative2 "
		}
		return classes + " layout-alternative2 col-sm-12 col-md-" + division(12, grid)
	}
	return ""
}

// division is PHP's 12 / $n as a string.
func division(a int64, n V) string {
	if d := n.Int(); d != 0 && n.K == Int && a%d == 0 {
		return itoa(a / d)
	}
	if n.Float() == 0 {
		return ""
	}
	return F(float64(a) / n.Float()).String()
}

func postThumbnail(kind string) string {
	if !is("has_post_thumbnail") {
		return ""
	}
	size, wrap := "hestia-blog", "col-ms-5 col-sm-5"
	if kind == "alt-2" {
		size, wrap = "medium_large", "card-header card-header-image"
	}
	return `<div class="` + escAttr(wrap) + `">` + `<div class="card-image">` + `<a href="` + escURLValue(get("get_the_permalink").String()) +
		`" title="` + titleAttribute(get("get_the_ID")) + `">` + get("get_the_post_thumbnail", none, S(size)).String() +
		`</a>` + `</div>` + `</div>`
}

func postBody(kind string) string {
	out := ""
	if kind == "alt-2" {
		out += `<div class="card-body">`
	}
	out += `<span class="category text-info">` + category(true, none) + `</span>`
	if title := get("get_the_title").String(); title != "" {
		out += sprintf(`<h2 class="card-title entry-title"><a href="%s" title="%s" rel="bookmark">`, escURLValue(get("get_permalink").String()),
			titleAttribute(get("get_the_ID"))) + title + `</a></h2>`
	}
	excerptClass := "entry-summary"
	if fullContent() {
		excerptClass = "entry-content"
	}
	out += `<div class="card-description ` + excerptClass + ` ">` + themeExcerpt(kind) + `</div>`
	if kind == "default" {
		out += blogPostMeta()
	}
	if kind == "alt-2" {
		out += readMoreButton() + `</div>`
	}
	return out
}

var moreLink = regexp.MustCompile(`(?i)<a (.*?)class="more-link"(.*?)>(.*?)</a>`)

// postContent is get_post_content(): the filtered content, shortcodes stripped.
func postContent() string {
	return pure("strip_shortcodes", get("hes_the_content", get("get_the_ID")).String())
}

func themeExcerpt(kind string) string {
	if is("is_post_type_archive") {
		return get("get_the_excerpt").String()
	}
	content := postContent()
	if fullContent() {
		return content
	}
	if is("has_excerpt") {
		return tag("the_excerpt")
	}
	if strings.Index(ctx("get_post_field", S("post_content"), get("get_the_ID")).String(), "<!--more") > 0 {
		if kind == "alt-2" {
			return moreLink.ReplaceAllString(content, "...")
		}
		return content
	}
	return tag("the_excerpt")
}

func blogPostMeta() string {
	author := get("get_the_author_meta", S("ID"))
	return `<div class="posted-by vcard author">` + applyFilters("hestia_blog_post_meta", S(sprintf(EscHTML(__("By %1$s, %2$s")),
		sprintf(`<a href="%2$s" title="%1$s" class="url"><b class="author-name fn">%1$s</b></a>`, EscHTML(get("get_the_author").String()), escURLValue(get("get_author_posts_url", author).String())),
		sprintf(EscHTML(__("%1$s ago %2$s")), sprintf(`<a href="%2$s">%1$s`, blogTimeTags(), escURLValue(get("get_permalink").String())), `</a>`)))).String() + `</div>`
}

func blogTimeTags() string {
	created := get("get_the_time", S("U"))
	format := optionValue("date_format")
	now := get("current_time", S("timestamp")).Int()
	t := `<time class="entry-date published" datetime="` + escAttr(get("date_i18n", S("c"), created).String()) + `" content="` +
		escAttr(get("date_i18n", S("Y-m-d"), created).String()) + `">` + EscHTML(humanTimeDiff(created.Int(), now)) + `</time>`
	if Same(created, get("get_the_modified_time", S("U"))) {
		return t
	}
	return t + `<time class="updated hestia-hidden" datetime="` + escAttr(get("get_the_modified_date", S("c")).String()) + `">` +
		EscHTML(get("date_i18n", format, created).String()) + `</time>`
}

// humanTimeDiff is human_time_diff( $from, $to ).
func humanTimeDiff(from, to int64) string {
	diff := to - from
	if diff < 0 {
		diff = -diff
	}
	const minute, hour, day, week, month, year = 60, 3600, 86400, 604800, 2592000, 31536000
	var since string
	unit := func(n int64, single, plural string) string {
		n = max(n, 1)
		return sprintf(site.h.Plural(single, plural, n, ""), itoa(n))
	}
	switch {
	case diff < minute:
		since = unit(diff, "%s second", "%s seconds")
	case diff < hour:
		since = unit(phpRound(diff, minute), "%s minute", "%s minutes")
	case diff < day:
		since = unit(phpRound(diff, hour), "%s hour", "%s hours")
	case diff < week:
		since = unit(phpRound(diff, day), "%s day", "%s days")
	case diff < month:
		since = unit(phpRound(diff, week), "%s week", "%s weeks")
	case diff < year:
		since = unit(phpRound(diff, month), "%s month", "%s months")
	default:
		since = unit(phpRound(diff, year), "%s year", "%s years")
	}
	return applyFilters("human_time_diff", S(since), I(diff), I(from), I(to)).String()
}

// phpRound is round( $a / $b ), halves away from zero.
func phpRound(a, b int64) int64 { return (2*a + b) / (2 * b) }

func readMoreButton() string {
	if fullContent() {
		return ""
	}
	text := themeMod("hestia_blog_read_more", S(EscHTML(__("Read more"))))
	return `<div class="text-center">` + `<a href="` + escURLValue(get("get_the_permalink").String()) + `" class="btn colored-button">` +
		applyFilters("hestia_blog_posts_button_text", text).String() + `</a>` + `</div>`
}

// Hestia_Additional_Views.

func iconInlineStyle() string {
	padding := jsonMod("hestia_scroll_button_padding_dimensions")
	size := jsonMod("hestia_scroll_icon_size")
	radius := themeMod("hestia_scroll_button_border_radius", I(50))
	css := ""
	for _, d := range [][2]string{{"mobile", ""}, {"tablet", "min-width: 480px"}, {"desktop", "min-width: 768px"}} {
		p, s := iconPaddingCSS(padding, d[0]), iconSizeCSS(size, d[0])
		if d[1] != "" {
			css += "@media( " + d[1] + " ) { " + p + " " + s + " }"
		} else {
			css += p + s
		}
	}
	return css + "\n\t\t.hestia-scroll-to-top {\n\t\t\tborder-radius : " + escAttr(radius.String()) + "%;\n\t\t\tbackground-color: " +
		escAttr(mod("hestia_scroll_icon_bg_color", "#999").String()) + ";\n\t\t}\n\t\t.hestia-scroll-to-top:hover {\n\t\t\tbackground-color: " +
		escAttr(mod("hestia_scroll_icon_bg_hover_color", "#999").String()) + ";\n\t\t}\n\t\t.hestia-scroll-to-top:hover svg, .hestia-scroll-to-top:hover p {\n\t\t\tcolor: " +
		escAttr(mod("hestia_scroll_icon_hover_color", "#fff").String()) + ";\n\t\t}\n\t\t.hestia-scroll-to-top svg, .hestia-scroll-to-top p {\n\t\t\tcolor: " +
		escAttr(mod("hestia_scroll_icon_color", "#fff").String()) + ";\n\t\t}\n\t\t"
}

// jsonMod is json_decode() of a theme mod, empty by default, as an array.
func jsonMod(name string) V {
	v, _ := DecodeJSON(mod(name, "").String())
	return v
}

func iconPaddingCSS(property V, device string) string {
	raw := property.Get(device)
	if !Truthy(raw) {
		return ""
	}
	values, _ := DecodeJSON(raw.String())
	if values.K != Arr {
		return ""
	}
	css := ".hestia-scroll-to-top {"
	for i, key := range values.A.Keys {
		css += "padding-" + strings.ReplaceAll(key, device+"_", "") + ": " + itoa(values.A.Vals[i].Int()) + "px;"
	}
	return css + "}"
}

func iconSizeCSS(property V, device string) string {
	raw := property.Get(device)
	if !Truthy(raw) {
		return ""
	}
	n := itoa(raw.Int())
	return ".hestia-scroll-to-top svg, .hestia-scroll-to-top img { width: " + n + "px; height: " + n + "px; }"
}

// addQueryArg is add_query_arg( $args, $url ) for a URL with no query:
// the values as they are, an empty one with no "=".
func addQueryArg(pairs [][2]string, u string) string {
	var parts []string
	for _, p := range pairs {
		if p[1] == "" {
			parts = append(parts, p[0])
		} else {
			parts = append(parts, p[0]+"="+p[1])
		}
	}
	return u + "?" + strings.Join(parts, "&")
}

func socialIcons() {
	if !Truthy(themeMod("hestia_enable_sharing_icons", B(true))) {
		return
	}
	link := escURLValue(get("get_the_permalink").String())
	title := get("get_the_title").String()
	text := rawurlencode(htmlEntityDecode(pure("wp_strip_all_tags", title)))
	facebook := addQueryArg([][2]string{{"u", link}}, "https://www.facebook.com/sharer.php")
	x := addQueryArg([][2]string{{"url", link}, {"text", text}}, "https://x.com/share")
	email := addQueryArg([][2]string{{"subject", pure("wp_strip_all_tags", strings.ReplaceAll(title, "&", "%26"))}, {"body", link}}, "mailto:")
	links := "\n        <div class=\"col-md-6\">\n            <div class=\"entry-social\">\n                <a target=\"_blank\" rel=\"tooltip\"\n                   data-original-title=\"" + escAttr(__("Share on Facebook")) + "\"\n                   class=\"btn btn-just-icon btn-round btn-facebook\"\n                   href=\"" + escURLValue(facebook) + "\">\n                   <svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 320 512\" width=\"20\" height=\"17\"><path fill=\"currentColor\" d=\"M279.14 288l14.22-92.66h-88.91v-60.13c0-25.35 12.42-50.06 52.24-50.06h40.42V6.26S260.43 0 225.36 0c-73.22 0-121.08 44.38-121.08 124.72v70.62H22.89V288h81.39v224h100.17V288z\"></path></svg>\n                </a>\n                \n                <a target=\"_blank\" rel=\"tooltip\"\n                   data-original-title=\"" + escAttr(__("Share on X")) + "\"\n                   class=\"btn btn-just-icon btn-round btn-twitter\"\n                   href=\"" + escURLValue(x) + "\">\n                   <svg width=\"20\" height=\"17\" viewBox=\"0 0 1200 1227\" fill=\"none\" xmlns=\"http://www.w3.org/2000/svg\">\n                   <path d=\"M714.163 519.284L1160.89 0H1055.03L667.137 450.887L357.328 0H0L468.492 681.821L0 1226.37H105.866L515.491 750.218L842.672 1226.37H1200L714.137 519.284H714.163ZM569.165 687.828L521.697 619.934L144.011 79.6944H306.615L611.412 515.685L658.88 583.579L1055.08 1150.3H892.476L569.165 687.854V687.828Z\" fill=\"#FFFFFF\"/>\n                   </svg>\n\n                </a>\n                \n                <a rel=\"tooltip\"\n                   data-original-title=\" " + escAttr(__("Share on Email")) + "\"\n                   class=\"btn btn-just-icon btn-round\"\n                   href=\"" + escURLValue(email) + "\">\n                    <svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 512 512\" width=\"20\" height=\"17\"><path fill=\"currentColor\" d=\"M502.3 190.8c3.9-3.1 9.7-.2 9.7 4.7V400c0 26.5-21.5 48-48 48H48c-26.5 0-48-21.5-48-48V195.6c0-5 5.7-7.8 9.7-4.7 22.4 17.4 52.1 39.5 154.1 113.6 21.1 15.4 56.7 47.8 92.2 47.6 35.7.3 72-32.8 92.3-47.6 102-74.1 131.6-96.3 154-113.7zM256 320c23.2.4 56.6-29.2 73.4-41.4 132.7-96.3 142.8-104.7 173.4-128.7 5.8-4.5 9.2-11.5 9.2-18.9v-19c0-26.5-21.5-48-48-48H48C21.5 64 0 85.5 0 112v19c0 7.4 3.4 14.3 9.2 18.9 30.6 23.9 40.7 32.4 173.4 128.7 16.8 12.2 50.2 41.8 73.4 41.4z\"></path></svg>\n               </a>\n            </div>\n\t\t</div>"
	w(applyFilters("hestia_filter_blog_social_icons", S(links)).String())
}

func postAfterArticle() {
	categories := get("get_the_category", get("get_the_ID"))
	cats := Truthy(themeMod("hestia_enable_categories", B(true)))
	tags := Truthy(themeMod("hestia_enable_tags", B(true)))
	sharing := Truthy(themeMod("hestia_enable_sharing_icons", B(true)))
	w("\n\t\t<div class=\"section section-blog-info\">\n\t\t\t<div class=\"row\">\n\t\t\t\t")
	if cats || tags || sharing {
		w("\t\t\t\t\t<div class=\"col-md-6\">\n\t\t\t\t\t\t")
		if cats {
			w("\t\t\t\t\t\t\t<div class=\"entry-categories\">", EscHTML(__("Categories:")), "\t\t\t\t\t\t\t\t")
			for _, c := range categories.Values() {
				w(`<span class="label label-primary"><a href="`, escURLValue(get("get_category_link", c.Get("term_id")).String()), `">`, EscHTML(c.Get("name").String()), `</a></span>`)
			}
			w("\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t")
		}
		w("\t\t\t\t\t\t")
		if tags {
			echo("the_tags", S(`<div class="entry-tags">`+EscHTML(__("Tags:"))+` `+`<span class="entry-tag">`), S(`</span><span class="entry-tag">`), S(`</span></div>`))
		}
		w("\t\t\t\t\t</div>\n\t\t\t\t\t")
		do("hestia_blog_social_icons")
		w("\t\t\t\t")
	}
	w("\t\t\t</div>\n\t\t\t<hr>\n\t\t\t")
	authorBox()
	maybeComments()
	w("\t\t</div>\n\t\t")
}

func authorBox() {
	desc := get("get_the_author_meta", S("description"))
	if !Truthy(desc) {
		return
	}
	id := get("get_the_author_meta", S("ID"))
	w("\t\t<div class=\"card card-profile card-plain\">\n\t\t\t<div class=\"row\">\n\t\t\t\t<div class=\"col-md-2\">\n\t\t\t\t\t<div class=\"card-avatar\">\n\t\t\t\t\t\t<a href=\"",
		escURLValue(get("get_author_posts_url", id).String()), "\"\n\t\t\t\t\t\t\t\ttitle=\"", escAttr(get("get_the_author").String()), "\">",
		get("get_avatar", id, I(100)).String(), "</a>\n\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t\t<div class=\"col-md-10\">\n\t\t\t\t\t<h4 class=\"card-title\">")
	echo("the_author")
	w("</h4>\n\t\t\t\t\t<p class=\"description\">")
	echo("the_author_meta", S("description"))
	w("</p>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t</div>\n\t\t")
}

func scrollToTop() {
	if !Truthy(themeMod("hestia_enable_scroll_to_top", applyFilters("hestia_scroll_to_top_default", I(0)))) {
		return
	}
	kind := mod("hestia_scroll_to_top_icon_type", "icon").String()
	side := mod("hestia_scroll_to_top_side", "right").String()
	icon := scrollIcons().Get(mod("hestia_scroll_to_top_icon", "stt-icon-style-1").String())
	label := mod("hestia_scroll_to_top_label", "").String()
	hide := Truthy(themeMod("hestia_scroll_to_top_hide_mobile", B(false)))
	image := mod("hestia_scroll_to_top_image", "").String()
	if !Truthy(icon) {
		return
	}
	class := "hestia-scroll-left "
	if side == "right" {
		class = "hestia-scroll-right "
	}
	if hide {
		class += "hestia-scroll-hide-on-mobile "
	}
	w("\n\t\t<button class=\"hestia-scroll-to-top ", escAttr(class), "\" title=\"", escAttr(__("Enable Scroll to Top")), "\">\n\t\t\t")
	if kind == "icon" {
		w("\t\t\t\t", kses(icon.String(), iconTags()), "\t\t\t")
	} else if kind == "image" && image != "" && image != "0" {
		w("\t\t\t\t<img src=\"", escAttr(image), "\" alt=\"", escAttr(__("Enable Scroll to Top")), "\">\n\t\t\t")
	}
	w("\t\t\t")
	if label != "" && label != "0" {
		w("\t\t\t\t<p>", EscHTML(label), "</p>\n\t\t\t")
	}
	w("\t\t</button>\n\t\t")
}

var titleTags = Map("br", NewArray(), "em", NewArray(), "strong", NewArray(), "i", Map("class", NewArray()), "span", NewArray())

// posts is new WP_Query( $args ): the IDs it found.
func posts(args V) []int64 {
	ids, err := site.h.Posts(args)
	if site.fail("WP_Query", err) {
		return nil
	}
	return ids
}

// cardTitle is wp_kses( force_balance_tags( get_the_title() ), $allowed_html ).
func cardTitle(id V) string {
	return kses(pure("force_balance_tags", get("get_the_title", id).String()), titleTags)
}

func relatedPosts() {
	if !Truthy(themeMod("hestia_enable_related_posts", B(true))) {
		return
	}
	pid := get("get_the_ID")
	cats := get("wp_get_object_terms", pid, S("category"), Map("fields", "ids"))
	notIn := NewArray()
	notIn.Push(pid)
	ids := posts(Map("posts_per_page", 3, "cat", cats, "orderby", "date", "ignore_sticky_posts", true, "post__not_in", notIn))
	if len(ids) == 0 {
		return
	}
	w("\t\t\t<div class=\"section related-posts\">\n\t\t\t\t<div class=\"container\">\n\t\t\t\t\t<div class=\"row\">\n\t\t\t\t\t\t<div class=\"col-md-12\">\n\t\t\t\t\t\t\t<h2 class=\"hestia-title text-center\">",
		applyFilters("hestia_related_posts_title", S(EscHTML(__("Related Posts")))).String(), "</h2>\n\t\t\t\t\t\t\t<div class=\"row\">\n\t\t\t\t\t\t\t\t")
	for _, n := range ids {
		id := I(n)
		w("\t\t\t\t\t\t\t\t\t<div class=\"col-md-4\">\n\t\t\t\t\t\t\t\t\t\t<div class=\"card card-blog\">\n\t\t\t\t\t\t\t\t\t\t\t")
		titleAttr := titleAttribute(id)
		if is("has_post_thumbnail", id) {
			w("\t\t\t\t\t\t\t\t\t\t\t\t<div class=\"card-image\">\n\t\t\t\t\t\t\t\t\t\t\t\t\t<a href=\"", permalink(id), "\" title=\"", titleAttr,
				"\">\n\t\t\t\t\t\t\t\t\t\t\t\t\t\t", get("get_the_post_thumbnail", id, S("hestia-blog")).String(),
				"\t\t\t\t\t\t\t\t\t\t\t\t\t</a>\n\t\t\t\t\t\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t\t\t\t\t\t")
		}
		w("\t\t\t\t\t\t\t\t\t\t\t<div class=\"content\">\n\t\t\t\t\t\t\t\t\t\t\t\t<span class=\"category text-info\">", category(false, id),
			"</span>\n\t\t\t\t\t\t\t\t\t\t\t\t<h4 class=\"card-title\">\n\t\t\t\t\t\t\t\t\t\t\t\t\t<a class=\"blog-item-title-link\" href=\"",
			escURLValue(ctx("get_permalink", id).String()), "\" title=\"", titleAttr, "\" rel=\"bookmark\">\n\t\t\t\t\t\t\t\t\t\t\t\t\t\t",
			cardTitle(id), "\t\t\t\t\t\t\t\t\t\t\t\t\t</a>\n\t\t\t\t\t\t\t\t\t\t\t\t</h4>\n\t\t\t\t\t\t\t\t\t\t\t\t<p class=\"card-description\">",
			ksesPost(get("get_the_excerpt", id).String()), "</p>\n\t\t\t\t\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t\t\t")
	}
	w("\t\t\t\t\t\t\t\t", "\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t</div>\n\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t\t")
}

// permalink is the_permalink() of a post.
func permalink(id V) string {
	return escURLValue(applyFilters("the_permalink", ctx("get_permalink", id), id).String())
}

// Hestia_Featured_Posts.

func renderFeaturedPosts() {
	if is("is_404") {
		return
	}
	if paged := get("get_query_var", S("paged")); Truthy(paged) && !Same(paged, I(1)) {
		return
	}
	cats := featuredPostsEnabled()
	if cats.K == Null {
		return
	}
	number := applyFilters("hestia_blog_featured_posts_number", I(3))
	perPage := I(3)
	if Truthy(number) {
		perPage = I(absint(number))
	}
	ids := posts(Map("post_type", "post", "posts_per_page", perPage, "order", "DESC", "ignore_sticky_posts", true, "category__in", cats))
	if len(ids) == 0 {
		return
	}
	readMore := themeMod("hestia_blog_read_more", S(EscHTML(__("Read more"))))
	total := get("get_category", cats.Values()[0]).Get("category_count").Int()
	w(`<div class="hestia-blog-featured-posts `, escAttr(featuredWrapperClass()), `"><div class="row">`)
	for i, n := range ids {
		id := I(n)
		inner, thumb := "card card-raised", ""
		if is("has_post_thumbnail", id) {
			inner += " card-background"
			thumb = `style="background-image:url(` + escURLValue(get("get_the_post_thumbnail_url", id).String()) + `)"`
		}
		skipped := site.values["featured"]
		if skipped.K != Arr {
			skipped = NewArray()
			site.values["featured"] = skipped
		}
		skipped.Push(id)
		url := escURLValue(ctx("get_permalink", id).String())
		title := get("get_the_title", id).String()
		content := featuredMore.ReplaceAllString(get("get_the_excerpt", id).String(), "...")
		w(`<article class="hestia-blog-featured-card `, joined(get("get_post_class", S(""), id)), ` `, escAttr(cardClass(i+1, total)), `">`,
			`<div class="`, escAttr(inner), `" `, thumb, `>`, `<div class="card-body">`, `<span class="category text-info">`, category(true, id), `</span>`)
		if title != "" {
			w(`<a href="`, escURLValue(url), `" rel="bookmark">`, `<h2 class="card-title entry-title">`, ksesPost(title), `</h2>`, `</a>`)
		}
		if content != "" {
			w(`<p class="card-description entry-summary">`, ksesPost(content), `</p>`)
		}
		if Truthy(readMore) {
			w(`<a href="`, escURLValue(url), `" class="btn colored-button">`, applyFilters("hestia_features_blog_posts_button_text", readMore).String(), `</a>`)
		}
		w(`</div>`, `</div>`, `</article>`)
	}
	w(`</div></div>`)
}

var featuredMore = regexp.MustCompile(`(?i)<a class="moretag" (.*?)>(.*?)</a>`)

func cardClass(index int, total int64) string {
	if total > 1 {
		switch index % 3 {
		case 1, 2:
			return "col-md-6"
		}
		return "col-md-12"
	}
	return ""
}

func featuredWrapperClass() string {
	layout := applyFilters("hestia_sidebar_layout", mod("hestia_blog_sidebar_layout", blogLayoutDefault())).String()
	if layout == "full-width" || !is("is_active_sidebar", S("sidebar-1")) {
		return " col-md-10 col-md-offset-1 "
	}
	return " col-md-12 "
}

// Hestia_Sidebar_Layout_Manager.

func sidebarLayoutFilter(layout V) V {
	pid := currentPageID()
	if !Truthy(pid) {
		return layout
	}
	if individual := meta(pid.Int(), "hestia_layout_select"); individual != "" && individual != "0" && individual != "default" {
		return S(individual)
	}
	return layout
}

func sidebarOffset() string {
	width := themeMod("hestia_sidebar_width", I(25))
	if f := width.Float(); f >= 80 || f <= 3 {
		return ""
	}
	return "col-md-offset-1"
}

func pageContentClasses(classes V) V {
	if pageSidebarLayout() == "full-width" || !is("is_active_sidebar", S("sidebar-1")) {
		return S(classes.String() + " col-md-offset-2")
	}
	return classes
}

func postContentClasses(classes V) V {
	layout := blogSidebarLayout()
	offset := sidebarOffset()
	active := is("is_active_sidebar", S("sidebar-1"))
	switch layout {
	case "full-width":
		return S(classes.String() + " col-md-offset-2")
	case "sidebar-left":
		if active {
			return S(classes.String() + " " + escAttr(offset))
		}
		return S(classes.String() + " col-md-offset-2")
	case "sidebar-right":
		if active {
			return classes
		}
		return S(classes.String() + " col-md-offset-2")
	}
	return classes
}

func indexContentClasses(classes V) V {
	layout := blogSidebarLayout()
	offset := sidebarOffset()
	switch layout {
	case "full-width":
		return S("col-md-10 col-md-offset-1 blog-posts-wrap")
	case "sidebar-left", "sidebar-right":
		if !is("is_active_sidebar", S("sidebar-1")) {
			return S("col-md-10 col-md-offset-1 blog-posts-wrap")
		}
		if layout == "sidebar-left" {
			return S(classes.String() + " " + escAttr(offset))
		}
	}
	return classes
}

func blogSidebarClasses(classes V) V {
	if is("is_page") || blogSidebarLayout() == "sidebar-left" {
		return classes
	}
	return S(classes.String() + " " + sidebarOffset())
}

// Hestia_Content_404.

func render404() {
	layout := blogSidebarLayout()
	wrapClass := applyFilters("hestia_filter_index_search_content_classes", S("col-md-8 blog-posts-wrap")).String()
	classes := hestiaLayout()
	do("hestia_before_index_wrapper")
	w(`<div class="`, escAttr(classes), `">`, `<div class="hestia-blogs" data-layout="`, escAttr(layout), `">`, `<div class="container">`)
	do("hestia_before_index_posts_loop")
	w(`<div class="row">`)
	if layout == "sidebar-left" {
		sidebar()
	}
	w(`<div class="`, escAttr(wrapClass), `">`)
	do("hestia_before_index_content")
	w(`<article id="post-0" class="section section-text">`, `<div class="row">`, `<div class="col-md-8 col-md-offset-2">`, `<p>`,
		EscHTML(__("It seems we can&rsquo;t find what you&rsquo;re looking for. Perhaps searching can help.")), `</p>`)
	echo("get_search_form")
	w(`</div>`, `</div>`, `</article>`, `</div>`)
	if layout == "sidebar-right" {
		sidebar()
	}
	w(`</div>`, `</div>`, `</div>`)
	do("hestia_after_archive_content")
}

// Hestia_Metabox_View.

func toggleComponents(value, context V) V {
	key := map[string]string{"header": "hestia_disable_navigation", "footer": "hestia_disable_footer"}[context.String()]
	if key == "" {
		return value
	}
	var id V
	switch {
	case optionValue("show_on_front").Is("page") && is("is_home"):
		id = optionValue("page_for_posts")
	default:
		id = get("get_the_ID")
	}
	if meta(id.Int(), key) == "on" {
		return B(true)
	}
	return value
}

// Hestia_Tweaks.

func excerptLength() V {
	if (optionValue("show_on_front").Is("page") && is("is_front_page")) || is("is_single") {
		return I(35)
	}
	if is("is_home") {
		return themeMod("hestia_excerpt_length", I(excerptDefault()))
	}
	return I(50)
}

func excerptMore(more V) V {
	readMore := themeMod("hestia_blog_read_more", S(EscHTML(__("Read more"))))
	tag := ""
	if id := get("get_the_ID"); Truthy(readMore) && Truthy(id) {
		tag = `<a class="moretag" href="` + escURLValue(ctx("get_permalink", id).String()) + `"> ` + readMore.String() + `</a>`
	}
	if optionValue("show_on_front").Is("page") && is("is_front_page") {
		return S(tag)
	}
	if is("is_home") && mod("hestia_alternative_blog_layout", "blog_normal_layout").Is("blog_alternative_layout2") {
		return S(" ...")
	}
	if is("is_single") || is("is_archive") || is("is_home") {
		return S(tag)
	}
	return more
}

// commentFieldsOrder is comment_message(): the comment and cookies fields last.
func commentFieldsOrder(fields V) V {
	out := fields.Copy()
	for _, k := range []string{"comment", "cookies"} {
		if out.Exists(k) {
			v := out.Get(k)
			out.Unset(k)
			out.Set(k, v)
		}
	}
	return out
}

func commentFormFields(fields V) V {
	req := Truthy(optionValue("require_name_email"))
	aria, star := "", ""
	if req {
		aria, star = " aria-required='true'", ` <span class="required">*</span>`
	}
	out := fields.Copy()
	out.Set("author", S(`<div class="row"> <div class="col-md-4"> <div class="form-group label-floating is-empty"> <label class="control-label">`+EscHTML(__("Name"))+star+`</label><input id="author" name="author" class="form-control" type="text"`+aria+` /> <span class="hestia-input"></span> </div> </div>`))
	out.Set("email", S(`<div class="col-md-4"> <div class="form-group label-floating is-empty"> <label class="control-label">`+EscHTML(__("Email"))+star+`</label><input id="email" name="email" class="form-control" type="email"`+aria+` /> <span class="hestia-input"></span> </div> </div>`))
	out.Set("url", S(`<div class="col-md-4"> <div class="form-group label-floating is-empty"> <label class="control-label">`+EscHTML(__("Website"))+`</label><input id="url" name="url" class="form-control" type="url"`+aria+` /> <span class="hestia-input"></span> </div> </div> </div>`))
	return out
}

// hiddenSidebars is hidden_sidebars(): its widgets show only in the Customizer.
func hiddenSidebars() { w(`<div style="display: none">`, `</div>`) }
