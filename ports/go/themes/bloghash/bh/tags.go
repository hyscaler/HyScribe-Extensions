// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import (
	"regexp"
	"strings"
)

// inc/template-tags.php.

var schemas = map[string]string{
	"url":             `itemprop="url"`,
	"name":            `itemprop="name"`,
	"text":            `itemprop="text"`,
	"headline":        `itemprop="headline"`,
	"image":           `itemprop="image"`,
	"header":          `itemtype="https://schema.org/WPHeader" itemscope="itemscope"`,
	"site_navigation": `itemtype="https://schema.org/SiteNavigationElement" itemscope="itemscope"`,
	"logo":            `itemprop="logo"`,
	"description":     `itemprop="description"`,
	"organization":    `itemtype="https://schema.org/Organization" itemscope="itemscope" `,
	"footer":          `itemtype="http://schema.org/WPFooter" itemscope="itemscope"`,
	"sidebar":         `itemtype="http://schema.org/WPSideBar" itemscope="itemscope"`,
	"author":          `itemprop="author" itemscope="itemscope" itemtype="http://schema.org/Person"`,
	"datePublished":   `itemprop="datePublished"`,
	"dateModified":    `itemprop="dateModified"`,
	"article":         `itemscope="" itemtype="https://schema.org/CreativeWork"`,
	"comment":         `itemprop="comment" itemscope="" itemtype="https://schema.org/Comment"`,
}

// getSchemaMarkup is bloghash_get_schema_markup( $location ).
func getSchemaMarkup(location string) string {
	if !isSchemaEnabled() || location == "" {
		return ""
	}
	schema := schemas[location]
	switch location {
	case "main":
		schema = `itemtype="http://schema.org/WebPageElement" itemprop="mainContentOfPage"`
		if is("is_singular", S("post")) {
			schema = `itemscope itemtype="http://schema.org/Blog"`
		}
	case "html":
		schema = `itemscope itemtype="http://schema.org/Article"`
		if is("is_singular") {
			schema = `itemscope itemtype="http://schema.org/WebPage"`
		}
	}
	return " " + trim(applyFilters("bloghash_schema_markup", S(schema), S(location)).String())
}

func schemaMarkup(location string) { w(getSchemaMarkup(location)) }

// logo is bloghash_logo(), which prints.
func logo() {
	showTagline := optB("display_tagline")
	title := getSiteTitle()
	u := getSiteURL()
	logoOut := ""
	if hasLogo() {
		retina := opt("logo_default_retina").Get("background-image-id")
		if retina.K == Null {
			retina = B(false)
		}
		logoOut = getLogoImgOutput(getOption("custom_logo"), retina, "")
		logoOut = applyFilters("bloghash_logo_img_output", S(logoOut)).String()
	}
	tag := "span"
	if is("is_home") || is("is_front_page") {
		tag = "h1"
	}
	tag = applyFilters("bloghash_site_title_tag", S(tag)).String()
	class := ""
	if logoOut != "" {
		class = " screen-reader-text"
	}
	titleOut := applyFilters("bloghash_site_title_markup", S(sprintf("<%1$s class=\"site-title%6$s\"%4$s>\n\t\t\t\t\t<a href=\"%2$s\" rel=\"home\"%5$s>\n\t\t\t\t\t\t%3$s\n\t\t\t\t\t</a>\n\t\t\t\t</%1$s>",
		tagEscape(tag), escURLValue(u), EscHTML(title), getSchemaMarkup("name"), getSchemaMarkup("url"), escAttr(class)))).String()
	class = ""
	if !showTagline {
		class = " screen-reader-text"
	}
	descOut := ""
	if desc := getSiteDescription(); desc != "" && desc != "0" {
		descOut = applyFilters("bloghash_site_description_markup", S(sprintf("<p class=\"site-description%3$s\"%2$s>\n\t\t\t\t\t\t%1$s\n\t\t\t\t\t</p>",
			EscHTML(getSiteDescription()), getSchemaMarkup("description"), escAttr(class)))).String()
	}
	out := `<div class="logo-inner">` + logoOut + titleOut + descOut + "</div>"
	w(applyFilters("bloghash_logo_output", S(out)).String())
}

// getLogoImgOutput is bloghash_get_logo_img_output( $logo, $retina, $class ).
func getLogoImgOutput(logo, retina V, class string) string {
	if !Truthy(logo) {
		return ""
	}
	url, width, height, imgClass := S(""), S(""), S(""), ""
	if src := get("wp_get_attachment_image_src", logo, S("full")); src.K == Arr {
		url, width, height = src.Get("0"), src.Get("1"), src.Get("2")
	}
	if strings.HasSuffix(strings.ToLower(url.String()), ".svg") {
		width, height, imgClass = S("100%"), S("100%"), "bloghash-svg-logo"
	}
	alt := postMeta(logo, "_wp_attachment_image_alt")
	if !Truthy(alt) {
		alt = S(getSiteTitle())
	}
	srcset := ""
	if Truthy(retina) {
		if img := get("wp_get_attachment_image_url", retina, S("full")); Truthy(img) {
			srcset = ` srcset="` + escAttr(url.String()) + " 1x, " + escAttr(img.String()) + ` 2x"`
		}
	}
	return sprintf("<a href=\"%1$s\" rel=\"home\" class=\"%2$s\"%3$s>\n\t\t\t\t\t<img src=\"%4$s\" alt=\"%5$s\" width=\"%6$s\" height=\"%7$s\" class=\"%8$s\"%9$s%10$s/>\n\t\t\t\t</a>",
		escURLValue(getSiteURL()), escAttr(trim(class)), getSchemaMarkup("url"), escURLValue(url.String()), escAttr(alt.String()),
		escAttr(width.String()), escAttr(height.String()), escAttr(imgClass), srcset, getSchemaMarkup("logo"))
}

// cur is the post of the theme's loop, none in the main loop.
func cur() V {
	if id := inPost(); id != 0 {
		return I(id)
	}
	return none
}

// postOr is a post argument, or the current post for none.
func postOr(v V) V {
	if v.K != Null {
		return v
	}
	return postID()
}

// authorMeta is get_the_author_meta( $field, $user ) of the post's author:
// the main loop's through $authordata, which the host serves.
func authorMeta(field string, user V) V {
	if inPost() == 0 {
		return get("get_the_author_meta", S(field))
	}
	return get("get_the_author_meta", S(field), user)
}

// editPostLink is bloghash_edit_post_link( $text, $before, $after ).
func editPostLink(text, before, after string) {
	if Truthy(applyFilters("bloghash_edit_post_link", B(true))) && Truthy(getP("get_edit_post_link")) {
		args := []V{S(text), S(before), S(after)}
		if inPost() != 0 {
			args = append(args, I(inPost()), S("post-edit-link"))
		} else {
			args = append(args, I(0), S("post-edit-link"))
		}
		echo("edit_post_link", args...)
	}
}

// pageHeaderTitle is bloghash_page_header_title(), which prints.
func pageHeaderTitle() {
	title := applyFilters("bloghash_page_header_title", S(getTheTitle(none))).String()
	tag := applyFilters("bloghash_page_header_title_tag", S("h1")).String()
	classes := applyFilters("bloghash_page_header_title_class", List("page-title"))
	class := ""
	if !Empty(classes) {
		class = ` class="` + escAttr(trim(implode(" ", classes))) + `"`
	}
	w("<"+tagEscape(tag)+class+getSchemaMarkup("headline")+">", kses(title, getAllowedHTMLTags("post")), "</"+tagEscape(tag)+">")
}

// hamburger is bloghash_hamburger( $button_title, $menu_id ).
func hamburger(title V, menuID string) {
	classes := applyFilters("bloghash_hamburger_menu_classes", List("bloghash-hamburger", "hamburger--spin", "bloghash-hamburger-"+escAttr(menuID)))
	w("\t\t<button class=\"", escAttr(trim(implode(" ", classes))), "\" aria-label=\"", escAttr(__("Menu")), "\" aria-controls=\"", escAttr(menuID), "\" type=\"button\">\n\n\t\t\t")
	if Truthy(title) || is("is_customize_preview") {
		w("\t\t\t\t<span class=\"hamburger-label uppercase-text\">", kses(title.String(), getAllowedHTMLTags("button")), "</span>\n\t\t\t")
	}
	w("\n\t\t\t<span class=\"hamburger-box\">\n\t\t\t\t<span class=\"hamburger-inner\"></span>\n\t\t\t</span>\n\n\t\t</button>\n\t\t")
}

// pagination is bloghash_pagination().
func pagination() {
	if get("max_num_pages").Int() <= 1 {
		return
	}
	w("\n\t\t<div class=\"bloghash-pagination bloghash-default\">\n\t\t\n\t\t")
	echo("the_posts_pagination", Map(
		"mid_size", 2,
		"prev_text", sprintf(`<span class="screen-reader-text">%s</span>`, EscHTML(__("Previous page")))+animatedArrow("left", "button", false),
		"next_text", sprintf(`<span class="screen-reader-text">%s</span>`, EscHTML(__("Next page")))+animatedArrow("right", "button", false),
	))
	w("\t\t</div>\n\t\n\t\t")
}

// linkPages is bloghash_link_pages().
func linkPages() {
	echo("wp_link_pages", Map(
		"before", `<div class="page-links"><em>`+EscHTML(__("Pages"))+"</em>",
		"after", "</div>",
		"link_before", "<span>",
		"link_after", "</span>",
	))
}

// animatedArrow is bloghash_animated_arrow( $style, $type, $echo ); a type
// of "" is false, the arrow without a button.
func animatedArrow(style, kind string, print bool) string {
	var out string
	if kind != "" {
		out = "\n\t\t\t<button type=\"" + escAttr(kind) + "\" class=\"bloghash-animate-arrow " + escAttr(style) + "-arrow\" aria-hidden=\"true\" role=\"button\" tabindex=\"0\">\n\t\t\t\t<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 25 18\"><path class=\"arrow-handle\" d=\"M2.511 9.007l7.185-7.221c.407-.409.407-1.071 0-1.48s-1.068-.409-1.476 0L.306 8.259a1.049 1.049 0 000 1.481l7.914 7.952c.407.408 1.068.408 1.476 0s.407-1.07 0-1.479L2.511 9.007z\"></path><path class=\"arrow-bar\" fill-rule=\"evenodd\" clip-rule=\"evenodd\" d=\"M1 8h28.001a1.001 1.001 0 010 2H1a1 1 0 110-2z\"></path></svg>\n\t\t\t</button>"
	} else {
		out = `<svg aria-hidden="true" class="bloghash-animate-arrow ` + escAttr(style) + `-arrow" xmlns="http://www.w3.org/2000/svg" width="30" height="18"><path class="arrow-handle" d="M2.511 9.007l7.185-7.221c.407-.409.407-1.071 0-1.48s-1.068-.409-1.476 0L.306 8.259a1.049 1.049 0 000 1.481l7.914 7.952c.407.408 1.068.408 1.476 0s.407-1.07 0-1.479L2.511 9.007z"/><path class="arrow-bar" fill-rule="evenodd" clip-rule="evenodd" d="M30 9a1 1 0 01-1 1H1a1 1 0 010-2h28.002c.552 0 .998.448.998 1z"/></svg>`
	}
	if print {
		w(out)
		return ""
	}
	return out
}

// excerpt is bloghash_excerpt( $length, $more ), which prints; length < 0 is null.
func excerpt(length int64, more V) {
	id := postID()
	content := get("get_post_field", S("post_content"), id).String()
	var out string
	switch {
	case is("has_excerpt", id):
		out = ksesPost(get("get_post_field", S("post_excerpt"), id).String())
	case strings.Index(content, "<!--more-->") > 0:
		out = get("bh_the_content_more", id).String()
	default:
		if length < 0 {
			length = applyFilters("excerpt_length", I(opt("excerpt_length").Int())).Int()
		}
		if more.K == Null {
			more = S(ksesPost(applyFilters("excerpt_more", opt("excerpt_more")).String()))
		}
		out = get("wp_trim_words", S(shortcodes("strip_shortcodes", content)), I(length), more).String()
	}
	w(out)
}

// entryMetaAuthor is bloghash_entry_meta_author( $args ).
func entryMetaAuthor(given V) {
	single := is("is_single")
	args := ParseArgs(given, Map(
		"show_avatar", single && optB("single_entry_meta_icons") || !single && optB("entry_meta_icons"),
		"user_id", get("get_post_field", S("post_author"), postID()),
	))
	args = applyFilters("bloghash_entry_meta_author_args", args)
	user := args.Get("user_id")
	w("\t\t<span class=\"post-author\">\n\t\t\t<span class=\"posted-by vcard author\" ")
	schemaMarkup("author")
	w(">\n\t\t\t\t<span class=\"screen-reader-text\">", EscHTML(__("Posted by")), "</span>\n\n\t\t\t\t")
	if Truthy(args.Get("show_avatar")) {
		w("\t\t\t\t\t<span class=\"author-avatar\">\n\t\t\t\t\t\t", get("get_avatar", authorMeta("email", user), I(30)).String(), "\t\t\t\t\t</span>\n\t\t\t\t")
	}
	author := authorMeta("display_name", user)
	if inPost() == 0 {
		author = get("get_the_author")
	}
	w("\n\t\t\t\t<span>\n\t\t\t\t\t<a class=\"url fn n\" title=\"")
	w(sprintf(escAttr(__("View all posts by %1$s")), escAttr(author.String())))
	w("\" href=\"", escURLValue(get("get_author_posts_url", authorMeta("ID", user)).String()), "\" rel=\"author\" ")
	schemaMarkup("url")
	w(">\n\t\t\t\t\t\t<span class=\"author-name\" ")
	schemaMarkup("name")
	w(">", EscHTML(authorMeta("display_name", user).String()), "</span>\n\t\t\t\t\t</a>\n\t\t\t\t</span>\n\t\t\t</span>\n\t\t</span>\n\t\t")
}

// entryMetaDate is bloghash_entry_meta_date( $args ).
func entryMetaDate(given V) {
	args := ParseArgs(given, Map(
		"show_published", true,
		"show_modified", false,
		"modified_label", EscHTML(__("Last updated on")),
		"date_format", "",
		"before", `<span class="posted-on">`,
		"after", "</span>",
	))
	args = applyFilters("bloghash_entry_date_args", args)
	icon := metaIcon("date", svg("calendar", "aria-hidden", "true"), S(""))
	format := ""
	same := getP("get_the_time", S("U")).String() == getP("get_the_modified_time", S("U")).String()
	if Truthy(args.Get("show_published")) {
		if Truthy(args.Get("show_modified")) && !same {
			format = `<time class="entry-date published" datetime="%1$s"%2$s>%3$s</time><time class="updated" datetime="%4$s"%5$s>%6$s</time>`
		} else {
			format = `<time class="entry-date published updated" datetime="%1$s"%2$s>%3$s</time>`
		}
	} else if Truthy(args.Get("show_modified")) {
		if same {
			format = `<time class="entry-date published updated" datetime="%4$s"%5$s>%6$s</time>`
		} else {
			format = `<time class="entry-date updated" datetime="%4$s"%5$s>%6$s</time>`
		}
	}
	label := ""
	if l := args.Get("modified_label"); Truthy(l) {
		label = l.String() + " "
	}
	dateFormat := args.Get("date_format")
	time := sprintf(format,
		escAttr(getP("get_the_date", S("Y-m-d\\TH:i:sP")).String()),
		getSchemaMarkup("datePublished"),
		icon+EscHTML(getP("get_the_date", dateFormat).String()),
		escAttr(getP("get_the_modified_date", S("Y-m-d\\TH:i:sP")).String()),
		getSchemaMarkup("dateModified"),
		EscHTML(label)+EscHTML(getP("get_the_modified_date", dateFormat).String()),
	)
	w(kses(sprintf("%1$s%2$s%3$s", args.Get("before").String(), time, args.Get("after").String()), getAllowedHTMLTags("post")))
}

// entryMetaComments is bloghash_entry_meta_comments().
func entryMetaComments() {
	icon := metaIcon("comments", svg("message-square", "aria-hidden", "true"), S(""))
	if !isP("post_password_required") && (isP("comments_open") || Truthy(getP("get_comments_number"))) {
		post := kses(icon, getAllowedHTMLTags("post"))
		w(`<span class="comments-link">`)
		echo("comments_popup_link", S(post+EscHTML(__("No Comments"))), S(post+EscHTML(__("1"))), S(post+EscHTML(__("%"))), S("comments-link"))
		w("</span>")
	}
}

var categoryLink = regexp.MustCompile(`<a href="([^"]+)" rel="category">([^<]+)</a>`)

// entryMetaCategory is bloghash_entry_meta_category( $sep, $show_icon, $limit ), which prints.
func entryMetaCategory(sep string, showIcon bool, limit int64) {
	cats := getP("get_the_category").Values()
	if limit > 0 && int64(len(cats)) > limit {
		cats = cats[:limit]
	}
	var links []string
	for _, c := range cats {
		links = append(links, `<a href="`+escURLValue(get("get_category_link", c.Get("term_id")).String())+`" rel="category">`+EscHTML(c.Get("name").String())+"</a>")
	}
	list := strings.Join(links, sep)
	icon := ""
	if showIcon {
		icon = metaIcon("category", svg("folder-open", "aria-hidden", "true"), S(""))
	}
	if list == "" {
		return
	}
	list = categoryLink.ReplaceAllStringFunc(list, func(m string) string {
		g := categoryLink.FindStringSubmatch(m)
		id := get("get_cat_ID", S(g[2]))
		taxonomy := "category"
		if term := ctx("get_term", I(id.Int())); term.K == Arr {
			taxonomy = term.Get("taxonomy").String()
		}
		return sprintf(`<a href="%s" class="cat-%d" rel="`+taxonomy+`" >%s</a>`, g[1], id.String(), g[2])
	})
	w(kses(applyFilters("bloghash_entry_meta_category", S(sprintf(`<span class="cat-links"><span class="screen-reader-text">%1$s</span>%3$s%2$s</span>`,
		__("Posted in"), "<span>"+list+"</span>", icon))).String(), getAllowedHTMLTags("post")))
}

// entryMetaTag is bloghash_entry_meta_tag( $before, $sep, $after, $id, $show_icon ).
func entryMetaTag(before, sep, after string, id int64, showIcon bool) {
	if showIcon {
		before += kses(metaIcon("tags", svg("tag", "aria-hidden", "true"), S("")), getAllowedHTMLTags("post"))
	}
	args := []V{S(before), S(sep), S(after)}
	if id != 0 {
		args = append(args, I(id))
	} else {
		args = onPost(args...)
	}
	list := get("get_the_tag_list", args...)
	if Truthy(list) && !isP("post_password_required") {
		w(kses(applyFilters("bloghash_entry_meta_tag", S(sprintf(`<span class="screen-reader-text">%1$s </span>%2$s`, __("Tags:"), list.String()))).String(), getAllowedHTMLTags("post")))
	}
}

// getPostMedia is bloghash_get_post_media( $post_format ) at the loop's post.
func getPostMedia(format string) string {
	post := cur()
	out := ""
	switch format {
	case "video":
		out = getVideoFromPost(post)
	case "audio":
		out = shortcodes("do_shortcode", getAudioFromPost(post))
	case "gallery":
		if gallery := getPostGallery(post); gallery.Isset("ids") {
			for _, img := range strings.Split(gallery.Get("ids").String(), ",") {
				alt := postMeta(S(img), "_wp_attachment_image_alt")
				u := get("wp_get_attachment_url", S(img))
				out += `<a href="` + escURLValue(permalinkOf(post)) + `" >`
				out += `<img src="` + escURLValue(u.String()) + `" alt="` + escAttr(alt.String()) + `" >`
				out += "</a>"
			}
		}
	default:
		size := opt("blog_image_size")
		caption := false
		if isP("is_single") || isP("is_page") {
			caption = true
			if getSidebarPosition().Is("no-sidebar") {
				size = S("full")
			}
		}
		if isP("has_post_thumbnail") {
			out = getPostThumbnail(post, size, caption)
		} else if format == "image" {
			out = getImageFromPost(post).String()
		}
	}
	return applyFilters("bloghash_get_post_media", S(out), S(format), post).String()
}

// permalinkOf is get_permalink( $post ): the current post's for null.
func permalinkOf(post V) string {
	if post.K == Null {
		return get("get_permalink").String()
	}
	return ctx("get_permalink", I(post.Int())).String()
}

// topBarWidgetText is bloghash_top_bar_widget_text( $options ).
func topBarWidgetText(options V) {
	content := applyFilters("bloghash_dynamic_strings", S(options.Get("content").String())).String()
	w("<span>" + kses(shortcodes("do_shortcode", content), getAllowedHTMLTags("post")) + "</span>")
}

// widgetNav is bloghash_top_bar_widget_nav() and bloghash_copyright_widget_nav().
func widgetNav(options V, id, hook, control, before string) {
	options = ParseArgs(options, Map("menu_id", id, "container", false, "menu_class", false, "link_before", "<span>", "link_after", "</span>", "menu", ""))
	options = applyFilters(hook, options)
	if Empty(options.Get("menu")) {
		if is("is_user_logged_in") && site.h.Can("edit_theme_options") {
			w("\t\t\t\t<ul>\n\t\t\t\t\t<li class=\"bloghash-empty-nav\">\n\t\t\t\t\t\t")
			if is("is_customize_preview") {
				w(EscHTML(__("Menu not assigned")))
			} else {
				w("\t\t\t\t\t\t\t<a href=\"", escURLValue(get("admin_url", S("customize.php?autofocus[control]="+control)).String()), "\">", EscHTML(__("Assign a menu")), "</a>\n\t\t\t\t\t\t")
			}
			w("\t\t\t\t\t</li>\n\t\t\t\t</ul>\n\t\t\t\t")
		}
		return
	}
	if before == "" {
		before = `<nav class="bloghash-nav" role="navigation" aria-label="` + escAttr(options.Get("menu").String()) + `">`
	}
	options.Set("before_nav", S(before))
	options.Set("after_nav", S("</nav>"))
	navigation(options)
}

func topBarWidgetNav(options V) {
	widgetNav(options, "bloghash-topbar-nav", "bloghash_top_bar_navigation_args", "bloghash_top_bar_widgets", "")
}

func copyrightWidgetNav(options V) {
	widgetNav(options, "bloghash-footer-nav", "bloghash_copyright_navigation_args", "bloghash_copyright_widgets", `<nav role="navigation" class="bloghash-nav">`)
}

// headerWidgetDarkmode is bloghash_header_widget_darkmode( $options ).
func headerWidgetDarkmode(options V) {
	class := "rounded-border"
	if options.Isset("style") {
		class = options.Get("style").String()
	}
	w(kses(sprintf(`<button type="button" class="bloghash-darkmode %1$s"><span></span></button>`, escAttr(trim(class))), getAllowedHTMLTags("post")))
}

// headerWidgetButton is bloghash_header_widget_button( $options ).
func headerWidgetButton(options V) {
	class := List(options.Get("class").String())
	if options.Isset("style") {
		class.Push(options.Get("style"))
	}
	class.Push(S("bloghash-btn"))
	class = applyFilters("bloghash_header_widget_button_class", class)
	text := options.Get("text").String()
	if Empty(options.Get("text")) {
		text = __("Add Button Text")
	}
	target := `target="_self"`
	if options.Get("target").Is("_blank") {
		target = `target="_blank" rel="noopener noreferrer"`
	}
	w(kses(sprintf(`<a href="%1$s" class="%2$s" %3$s role="button"><span>%4$s</span></a>`,
		escURLValue(options.Get("url").String()), escAttr(trim(implode(" ", class))), target, text), getAllowedHTMLTags("post")))
}

// The widgets each location's bloghash_*_widget_{$type}() functions print.
var (
	topBarWidgets = map[string]func(V){
		"text": topBarWidgetText, "nav": topBarWidgetNav, "socials": socialLinks,
	}
	headerWidgets = map[string]func(V){
		"text": topBarWidgetText, "advertisements": topBarWidgetText, "socials": socialLinks,
		"darkmode": headerWidgetDarkmode, "button": headerWidgetButton,
		"search": func(V) { templatePart("template-parts/header/widgets/search", "") },
	}
	copyrightWidgets = map[string]func(V){
		"text": topBarWidgetText, "nav": copyrightWidgetNav, "socials": socialLinks,
	}
	aboutWidgets = map[string]func(V){"button": headerWidgetButton}
	ctaWidgets   = map[string]func(V){"button": headerWidgetButton, "text": topBarWidgetText}
	adWidgets    = map[string]func(V){"advertisements": adWidgetAdvertisements}
)

// footerWidgets is bloghash_footer_widgets().
func footerWidgets() {
	columns := getFooterColumnClass(optS("footer_layout"))
	for i, class := range columns.Values() {
		id := "bloghash-footer-" + itoa(int64(i+1))
		w("\t\t\t\t<div class=\"bloghash-footer-column ", escAttr(class.String()), "\">\n\t\t\t\t\t")
		if is("is_active_sidebar", S(id)) {
			echo("dynamic_sidebar", S(id))
		} else if site.h.Can("edit_theme_options") {
			w("\t\t\t\t\t\t\t<div class=\"bloghash-footer-widget bloghash-widget bloghash-no-widget\">\n\n\t\t\t\t\t\t\t\t<div class='h4 widget-title'>", EscHTML(getSidebarNameByID(id)), "</div>\n\n\t\t\t\t\t\t\t\t<p class='no-widget-text'>\n\t\t\t\t\t\t\t\t\t")
			if is("is_customize_preview") {
				w("\t\t\t\t\t\t\t\t\t\t<a href='#' class=\"bloghash-set-widget\" data-sidebar-id=\"", escAttr(id), "\">\n\t\t\t\t\t\t\t\t\t\t")
			} else {
				w("\t\t\t\t\t\t\t\t\t\t\t<a href='", escURLValue(get("admin_url", S("widgets.php")).String()), "'>\n\t\t\t\t\t\t\t\t\t\t\t")
			}
			w("\t\t\t\t\t\t\t\t\t\t\t", EscHTML(__("Click here to assign a widget.")), "\t\t\t\t\t\t\t\t\t\t\t</a>\n\t\t\t\t\t\t\t\t</p>\n\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t\t")
		}
		w("\t\t\t\t</div>\n\t\t\t\t")
	}
}

// sidebarName is bloghash_get_sidebar_name_by_id(): the names widgets.php registers.
func getSidebarNameByID(id string) string {
	switch id {
	case "sidebar-1":
		return __("Default Sidebar")
	case "bloghash-footer-1":
		return __("Footer 1")
	case "bloghash-footer-2":
		return __("Footer 2")
	case "bloghash-footer-3":
		return __("Footer 3")
	case "bloghash-footer-4":
		return __("Footer 4")
	}
	return ""
}

// adWidgetAdvertisements is bloghash_ad_widget_advertisements( $options ).
func adWidgetAdvertisements(options V) {
	w("\t\t\t<div class=\"bloghash-promo-banner bloghash-container\">\n\t\t\t")
	image := get("wp_get_attachment_image", options.Get("image_id"), S("full")).String()
	if u := options.Get("url"); u.K != Null && !u.Is("") {
		target := options.Get("target").String()
		rel := ""
		if target == "_blank" {
			rel = ` rel="noopener"`
		}
		w(sprintf(`<a href="%s" target="%s"%s>%s</a>`, escURLValue(u.String()), escAttr(target), rel, image))
	} else {
		w(image)
	}
	w("\t\t\t</div><!-- .bloghash-promo-banner -->\n\t\t")
}

// promoWidgetTypeClass is bloghash_get_promo_widget_type_class( $type ).
func promoWidgetTypeClass(kind string) string {
	if kind == "advertisements" {
		return "banner"
	}
	return ctx("sanitize_html_class", S(kind)).String()
}

// archiveAds are the ad widgets shown between the posts of an archive.
func archiveAds() []V {
	var out []V
	for _, widget := range opt("ad_widgets").Values() {
		if area := widget.At("values", "display_area"); area.K != Null && inArrayLoose(S("random_post_archives"), area) {
			out = append(out, widget)
		}
	}
	return out
}

// randomPostArchiveAdvertisementPart is bloghash_random_post_archive_advertisement_part( $n ).
func randomPostArchiveAdvertisementPart(n V) {
	ads := archiveAds()
	i := int(n.Int())
	if n.K == Null || i < 0 || i >= len(ads) {
		return
	}
	widget := ads[i]
	classes := List("bloghash-promo-widget__"+promoWidgetTypeClass(widget.Get("type").String()), "bloghash-promo-widget")
	if v := widget.At("values", "visibility"); Truthy(v) {
		classes.Push(S("bloghash-" + escAttr(v.String())))
	}
	classes = applyFilters("bloghash_ad_widget_classes", classes, widget)
	w(`<div class="`, escAttr(trim(implode(" ", classes))), `">`)
	adWidgetAdvertisements(widget.Get("values"))
	w("</div>")
}

// socialLinks is bloghash_social_links( $args ).
func socialLinks(given V) {
	args := ParseArgs(given, Map(
		"fallback_cb", "",
		"menu", "",
		"container", "nav",
		"container_class", "bloghash-social-nav",
		"menu_class", "bloghash-socials-menu",
		"depth", 1,
		"link_before", `<span class="screen-reader-text">`,
		"link_after", "</span>"+svg("external-link", "aria-hidden", "true")+svg("external-link", "aria-hidden", "true", "class", "bottom-icon")+"</span>",
		"style", "",
		"size", "",
		"align", "",
	))
	args = applyFilters("bloghash_social_links_args", args)
	if style := args.Get("style"); !Empty(style) {
		args.Set("container_class", S(args.Get("container_class").String()+" "+escAttr(style.String())))
	}
	if align := args.Get("align"); !Empty(align) {
		args.Set("menu_class", S(args.Get("menu_class").String()+" "+escAttr(align.String())))
	}
	if size := args.Get("size"); !Empty(size) {
		args.Set("container_class", S(args.Get("container_class").String()+" bloghash-"+escAttr(size.String())))
	}
	if menu := args.Get("menu"); !Empty(menu) && is("is_nav_menu", menu) {
		echo("wp_nav_menu", args)
		return
	}
	item := func(u, label, icon string) string {
		return "\n\t\t\t\t<li class=\"menu-item\">\n\t\t\t\t\t<a href=\"" + u + "\">\n\t\t\t\t\t\t<span class=\"screen-reader-text\">" + label + "</span>\n\t\t\t\t\t\t<span class=\"" + icon + "\">\n\t\t\t\t\t\t" +
			svg(icon, "aria-hidden", "true") + "\n\t\t\t\t\t\t" + svg(icon, "aria-hidden", "true", "class", "bottom-icon") + "\n\t\t\t\t\t\t</span>\n\t\t\t\t\t</a>\n\t\t\t\t</li>"
	}
	out := `<nav class="bloghash-social-nav ` + escAttr(args.Get("style").String()) + ` bloghash-` + escAttr(args.Get("size").String()) + "\">\n\t\t\t<ul id=\"menu-social-menu-default\" class=\"bloghash-socials-menu\">" +
		item("https://www.facebook.com/", "facebook.com", "facebook")
	// The twitter item's label line has one tab less.
	out += strings.Replace(item("https://twitter.com/", "twitter.com", "twitter"), "\n\t\t\t\t\t\t<span class=\"screen-reader-text\">", "\n\t\t\t\t\t<span class=\"screen-reader-text\">", 1)
	out += item("https://t.me/", "t.me", "telegram") + item("https://www.instagram.com/", "instagram.com", "instagram") + item("https://youtube.com/", "youtube.com", "youtube")
	w(out + "\n\t\t\t</ul>\n\t\t\t</nav>")
}

// navigation is bloghash_navigation( $args ).
func navigation(given V) {
	args := ParseArgs(given, Map("before_nav", "", "after_nav", ""))
	wrap := `<ul id="%1$s" class="%2$s">%3$s</ul>`
	if args.Isset("items_wrap") {
		wrap = args.Get("items_wrap").String()
	}
	args.Set("items_wrap", S(args.Get("before_nav").String()+wrap+args.Get("after_nav").String()))
	args = applyFilters("bloghash_navigation_args", args)
	if menu := args.Get("menu"); !Empty(menu) && is("is_nav_menu", menu) {
		echo("wp_nav_menu", args)
	}
}

// widgetOutput prints the widgets of a location as the topbar, copyright
// and ad widget loops do: prefix names the classes, open and close wrap each.
func widgetOutput(kind string, widget V, table map[string]func(V), hook, open, close string) {
	fn, ok := table[widget.Get("type").String()]
	if !ok {
		return
	}
	classes := List("bloghash-"+kind+"-widget__"+escAttr(widget.Get("type").String()), "bloghash-"+kind+"-widget")
	if v := widget.At("values", "visibility"); Truthy(v) {
		classes.Push(S("bloghash-" + escAttr(v.String())))
	}
	classes = applyFilters(hook, classes, widget)
	w(sprintf(open, escAttr(trim(implode(" ", classes)))))
	fn(widget.Get("values"))
	w(close)
}

// headerWidgetOutput is bloghash_header_widget_output( $locations, $all_widgets ).
func headerWidgetOutput(locations, all V) {
	byLocation := all
	class := ""
	if !Empty(locations) {
		byLocation = NewArray()
		for _, location := range locations.Values() {
			class = " bloghash-widget-location-" + location.String()
			list := NewArray()
			for _, widget := range all.Values() {
				if Same(location, widget.At("values", "location")) {
					list.Push(widget)
				}
			}
			byLocation.Set(location.String(), list)
		}
	}
	w(`<div class="bloghash-header-widgets bloghash-header-element`, escAttr(class), `">`)
	for i, location := range keysOf(byLocation) {
		do("bloghash_header_widgets_before_" + location)
		for _, widget := range byLocation.A.Vals[i].Values() {
			widgetOutput("header", widget, headerWidgets, "bloghash_header_widget_classes", `<div class="%s"><div class="bloghash-widget-wrapper">`, "</div></div><!-- END .bloghash-header-widget -->")
		}
		do("bloghash_header_widgets_after_" + location)
	}
	w("</div><!-- END .bloghash-header-widgets -->")
}
