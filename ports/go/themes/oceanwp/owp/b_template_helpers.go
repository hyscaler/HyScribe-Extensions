// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/template-helpers.php: the post meta pieces, thumbnails, the single
// post header styles.

// registerContentTemplateHelpers adds the hooks of inc/template-helpers.php, in its order.
func registerContentTemplateHelpers() {
	// inc/template-helpers.php:515
	action("after_setup_theme", 5, 1, func([]V) { oceanRegisterImageSize() })
	// inc/template-helpers.php:623
	action("ocean_single_post_header_meta", 10, 1, func([]V) { oceanSinglePostHeaderMetaTemplatePart() })
}

// bDateW3C is PHP's DATE_W3C.
const bDateW3C = "Y-m-d\\TH:i:sP"

func oceanEditPost() {
	allowed := Map("span", Map("class", NewArray()))
	format := ctx("wp_kses", S(__("Edit <span class=\"screen-reader-text\">%s</span>")), allowed).String()
	link := sprintf(format, get("get_the_title").String())
	echo("edit_post_link", S(link), S("<span class=\"edit-link\">"), S("</span>"))
}

func oceanGetPostAuthor(args V) string {
	author := bAuthor()
	args = ParseArgs(args, Map(
		"prefix", oceanwpThemeStrings("owp-string-posted-by"),
		"aria_prefix", oceanwpThemeStrings("owp-string-all-posts-by"),
		"before", "",
		"after", "",
	))
	aria := sprintf(EscHTML(args.Get("aria_prefix").String()+" "+__("%s")), EscHTML(get("get_the_author").String()))
	schema := oceanwpGetSchemaMarkup("author_link")
	nameSchema := oceanwpGetSchemaMarkup("author_name")
	name := EscHTML(get("get_the_author_meta", S("display_name"), I(author)).String())
	if schema != "" {
		name = "<span" + nameSchema + ">" + name + "</span>"
	}
	link := sprintf(EscHTML(args.Get("prefix").String()+" "+__("%s")),
		"<a href=\""+escURL(get("get_author_posts_url", I(author)).String())+"\" rel=\"author\" aria-label=\""+escAttr(aria)+"\""+schema+">"+name+"</a>")
	return applyFilters("ocean_meta_author", S(args.Get("before").String()+link+args.Get("after").String())).String()
}

func oceanGetPostAuthorBio(args V) string {
	author := bAuthor()
	args = ParseArgs(args, Map("before", "", "after", ""))
	bio := get("get_the_author_meta", S("description"), I(author)).String()
	return applyFilters("ocean_meta_author_bio", S(args.Get("before").String()+bio+args.Get("after").String())).String()
}

// bDateFormat is get_option( 'date_format' ) through the theme's filter.
func bDateFormat(hook string) V { return applyFilters(hook, getOption("date_format", B(false))) }

func oceanGetPostDate(args V) string {
	args = ParseArgs(args, Map(
		"prefix", oceanwpThemeStrings("owp-string-posted-on"),
		"date_format", bDateFormat("ocean_get_post_date_format"),
		"before", "",
		"after", "",
	))
	args = applyFilters("ocean_get_post_date_args", args)
	format := args.Get("date_format")
	time := sprintf("<time class=\"meta-date published\" datetime=\"%1$s\"%3$s>%2$s</time>",
		escAttr(get("get_the_date", S(bDateW3C)).String()),
		EscHTML(get("get_the_date", format).String()),
		oceanwpGetSchemaMarkup("publish_date"))
	meta := args.Get("before").String() + args.Get("prefix").String() + " " + time + args.Get("after").String()
	return applyFilters("ocean_meta_date", S(meta)).String()
}

func oceanGetPostModifiedDate(args V) string {
	args = ParseArgs(args, Map(
		"prefix", oceanwpThemeStrings("owp-string-updated-on"),
		"date_format", bDateFormat("ocean_get_post_modified_date_format"),
	))
	args = applyFilters("ocean_get_post_modified_date_args", args)
	format := args.Get("date_format")
	time := sprintf("<time class=\"meta-mod-date updated\" datetime=\"%1$s\"%3$s>%2$s</time>",
		escAttr(get("get_the_modified_date", S(bDateW3C)).String()),
		EscHTML(get("get_the_modified_date", format).String()),
		oceanwpGetSchemaMarkup("modified_date"))
	meta := EscHTML(args.Get("prefix").String()) + " " + time
	return applyFilters("ocean_meta_modified_date", S(meta)).String()
}

func oceanGetPostReadingTime() string {
	t := oceanPostReadingTime(none, true)
	txt := oceanwpThemeStrings("owp-string-reading-one")
	if t.Num().Float() > 1 {
		txt = oceanwpThemeStrings("owp-string-reading-more")
	}
	out := sprintf(EscHTML(__("%s")+" "+txt), EscHTML(bNumberFormatI18n(t.Int())))
	return applyFilters("ocean_meta_reading_time", S(out)).String()
}

func oceanGetPostCategories(args V) string {
	args = ParseArgs(args, Map(
		"prefix", oceanwpThemeStrings("owp-string-posted-in"),
		"separator", " / ",
		"before", "",
		"after", "",
	))
	list := get("get_the_category_list", S(EscHTML(x(args.Get("separator").String(), "Category list separator"))))
	category := ""
	if Truthy(list) {
		category = sprintf(EscHTML(args.Get("prefix").String()+" "+__("%s")), list.String())
	}
	meta := args.Get("before").String() + category + args.Get("after").String()
	return applyFilters("ocean_meta_category_list", S(meta)).String()
}

func oceanGetPostTags(args V) string {
	args = ParseArgs(args, Map(
		"prefix", oceanwpThemeStrings("owp-string-tagged-as"),
		"separator", ", ",
		"before", "",
		"after", "",
	))
	list := get("get_the_tag_list", S(""), S(EscHTML(x(args.Get("separator").String(), "Tag list separator"))))
	tags := ""
	if Truthy(list) {
		tags = sprintf(EscHTML(args.Get("prefix").String()+" "+__("%s")), list.String())
	}
	meta := args.Get("before").String() + tags + args.Get("after").String()
	return applyFilters("ocean_meta_tags_list", S(meta)).String()
}

func oceanGetPostAuthorAvatar(args V) string {
	author := bAuthor()
	args = ParseArgs(args, Map(
		"size", 150,
		"alt", oceanwpThemeStrings("owp-string-author-img"),
		"aria_hidden", true,
		"before", "",
		"after", "",
	))
	hidden := ""
	if Truthy(args.Get("aria_hidden")) {
		hidden = " aria-hidden=\"true\""
	}
	avatar := "<a href=\"" + escURL(get("get_author_posts_url", I(author)).String()) + "\" rel=\"author\"" + hidden + ">"
	avatar += get("get_avatar", I(author), applyFilters("ocean_author_bio_avatar_size", args.Get("size")), S(""), S(escAttr(args.Get("alt").String()))).String()
	avatar += "</a>"
	out := args.Get("before").String() + avatar + args.Get("after").String()
	return applyFilters("ocean_post_author_avatar", S(out)).String()
}

// bNoThumbnail is `! has_post_thumbnail() || is_attachment() || post_password_required()`.
func bNoThumbnail() bool {
	return !is("has_post_thumbnail") || is("is_attachment") || is("post_password_required")
}

func oceanwpPaintPostThumbnail(imgSize string, imgArgs V) string {
	if bNoThumbnail() {
		return ""
	}
	imgArgs = ParseArgs(imgArgs, Map("class", "post-thumbnail", "name", "ocean-post-thumb-xl"))
	size := applyFilters("ocean_single_post_thumbnail_img_size", S(imgSize))
	html := "<figure class=\"" + imgArgs.Get("class").String() + " " + imgArgs.Get("name").String() + "\">"
	html += get("get_the_post_thumbnail", none, size).String()
	html += "</figure>"
	return applyFilters("ocean_single_post_thumbnail_img_html", S(html)).String()
}

func oceanPaintPostBackground(imgSize string, postID V) {
	if bNoThumbnail() {
		return
	}
	url := applyFilters("ocean_single_header_background_img", get("get_the_post_thumbnail_url", postID, S(imgSize)))
	if Truthy(url) {
		out := applyFilters("ocean_single_header_background_img_output", S("style=\"background-image: url("+url.String()+")\""))
		w(out.String())
	}
}

func oceanRegisterImageSize() {
	addImageSize("ocean-thumb-m", 600, 600, B(true))
	addImageSize("ocean-thumb-ml", 800, 450, B(true))
	addImageSize("ocean-thumb-l", 1200, 700, B(true))
}

func oceanSinglePostHeaderStyle() V {
	return applyFilters("oceanwp_single_post_header_style", bOr(mod("oceanwp_single_post_header_style", nil), "default"))
}

func oceanSinglePostHeaderTemplate() V {
	path := ""
	switch s := oceanSinglePostHeaderStyle(); {
	case s.Is("default"):
		path = "partials/page-header"
	case s.Is("sph_style_2"):
		path = "partials/single/headers/header-2"
	case s.Is("sph_style_3"):
		path = "partials/single/headers/header-3"
	case s.Is("sph_style_4"):
		path = "partials/single/headers/header-4"
	case s.Is("sph_style_5"):
		path = "partials/single/headers/header-5"
	case s.Is("sph_style_6"):
		path = "partials/single/headers/header-6"
	case s.Is("sph_style_7"):
		path = "partials/single/headers/header-7"
	}
	return applyFilters("oceanwp_single_post_header_template", S(path))
}

func oceanSinglePostHeaderMetaStyle() V {
	return applyFilters("oceanwp_single_post_header_meta_style", bOr(mod("oceanwp_single_post_header_meta_style", nil), "spm_style_2"))
}

func oceanSinglePostHeaderMetaTemplate() V {
	path := ""
	switch s := oceanSinglePostHeaderMetaStyle(); {
	case s.Is("spm_style_2"):
		path = "partials/single/metas/meta-2"
	case s.Is("spm_style_3"):
		path = "partials/single/metas/meta-3"
	}
	return applyFilters("oceanwp_single_post_header_meta_template", S(path))
}

func oceanSinglePostHeaderMetaTemplatePart() {
	templatePart(oceanSinglePostHeaderMetaTemplate().String(), "")
}

func oceanBlogSingleHeaderMeta() V {
	sections := mod("oceanwp_blog_single_header_meta", List("author", "date", "categories", "comments", "mod-date", "reading-time", "tags"))
	return applyFilters("oceanwp_blog_single_header_meta", bSections(sections))
}

func oceanBlogSingleHeaderMetaSeparatorStyle() V {
	return applyFilters("oceanwp_blog_single_header_meta_separator_style", bOr(mod("oceanwp_single_post_header_meta_separator", "stylish"), "stylish"))
}

func oceanBlogSingleHeaderMetaSeparatorClass() V {
	sep := oceanBlogSingleHeaderMetaSeparatorStyle()
	if sep.Is("none") {
		return none
	}
	class := ""
	switch {
	case sep.Is("classic"):
		class = "hms-style-classic"
	case sep.Is("modern"):
		class = "hms-style-modern"
	case sep.Is("stylish"):
		class = "hms-style-stylish"
	}
	return applyFilters("oceanwp_blog_single_header_meta_separator_class", S(class))
}
