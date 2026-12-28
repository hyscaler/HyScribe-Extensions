// SPDX-License-Identifier: AGPL-3.0-or-later

package hes

// The front page sections: the big title, about, blog, contact and
// subscribe (the shop section needs WooCommerce, which the port leaves out).

func canEdit() bool { return site.h.Can("edit_theme_options") }

// customizerDefault is the default of a title the Customizer edits, for those who may edit it.
func customizerDefault(format, control, customizer string) V {
	if !canEdit() {
		return B(false)
	}
	return S(sprintf(format, sprintf(`<a href="%1$s" class="default-link">%2$s</a>`,
		escURLValue(ctx("admin_url", S("customize.php?autofocus&#91;control&#93;="+control)).String()), customizer)))
}

// sanitizeString is hestia_sanitize_string().
func sanitizeString(value string) string {
	allowed := applyFilters("hestia_sanitize_html_tags", Map(
		"a", Map("href", NewArray(), "title", NewArray(), "class", NewArray()),
		"br", NewArray(), "em", NewArray(), "strong", NewArray(), "i", Map("class", NewArray()), "b", NewArray(), "p", NewArray()))
	return kses(pure("force_balance_tags", value), allowed)
}

func parallaxLayer(n string) V {
	return themeMod("hestia_parallax_layer"+n, applyFilters("hestia_parallax_layer"+n+"_default", B(false)))
}

// shouldDisplayParallax is Hestia_Big_Title_Section::should_display_parallax().
func shouldDisplayParallax() bool {
	return themeMod("hestia_slider_type", applyFilters("hestia_slider_type_default", S("image"))).Is("parallax") && Truthy(parallaxLayer("1")) && Truthy(parallaxLayer("2"))
}

func bigTitleSection() {
	if Truthy(themeMod("hestia_big_title_hide", B(false))) {
		return
	}
	do("hestia_before_big_title_section_hook")
	w("\t\t<div id=\"carousel-hestia-generic\" class=\"carousel slide\" data-ride=\"carousel\" \n\t\t")
	w("\t\t>\n\t\t\t<div class=\"carousel slide\" data-ride=\"carousel\">\n\t\t\t\t<div class=\"carousel-inner\">\n\t\t\t\t\t")
	do("hestia_first_front_page_section_content")
	w("\t\t\t\t</div>\n\t\t\t</div>\n\t\t</div>\n\t\t")
	do("hestia_after_big_title_section_hook")
}

func bigTitleContent() {
	if shouldDisplayParallax() {
		w(`<div id="parallax_move">`,
			`<div class="layer layer1" data-depth="0.10" style="background-image: url(`, escURLValue(parallaxLayer("1").String()), `);"></div>`,
			`<div class="layer layer2" data-depth="0.20" style="background-image: url(`, escURLValue(parallaxLayer("2").String()), `);"></div>`,
			`</div>`)
	}
	content := bigTitleFields()
	background := bigTitleBackground()
	if background == "" && content.Len() == 0 {
		return
	}
	w("\n\t\t<div class=\"item active\">\n\t\t\t<div class=\"page-header\">\n\t\t\t\t")
	do("hestia_before_big_title_section_content_hook")
	w("\n\t\t\t\t<div class=\"container\">\n\t\t\t\t\t")
	do("hestia_top_big_title_section_content_hook")
	w("\t\t\t\t\t<div class=\"row hestia-big-title-content\">\n\t\t\t\t\t\t")
	showBigTitle(content)
	w("\t\t\t\t\t</div>\n\t\t\t\t\t")
	do("hestia_bottom_big_title_section_content_hook")
	w("\t\t\t\t</div><!-- /.container -->\n\n\t\t\t\t<div class=\"header-filter\"\n\t\t\t\t\t")
	if background != "" {
		w(`style="background-image: url(`, escURLValue(background), `)"`)
	}
	w("\t\t\t\t></div><!-- /.header-filter -->\n\t\t\t\t")
	do("hestia_after_big_title_section_content_hook")
	w("\t\t\t</div><!-- /.page-header -->\n\t\t</div>\n\t\t")
}

func bigTitleBackground() string {
	if shouldDisplayParallax() {
		return ""
	}
	def := applyFilters("hestia_big_title_background_default", S(templateURI()+"/assets/img/slider1.jpg"))
	bg := themeMod("hestia_big_title_background", def)
	if !Truthy(bg) {
		bg = applyFilters("hestia_big_title_background_default", S(templateURI()+"/assets/img/slider1.jpg"))
	}
	if !Truthy(bg) {
		return ""
	}
	return bg.String()
}

func bigTitleFields() V {
	out := NewArray()
	alignment := mod("hestia_slider_alignment", "center")
	class := "text-center"
	if Truthy(alignment) {
		class = "text-" + alignment.String()
	}
	out.Set("class_to_add", S(class))
	change := EscHTML(__("Change in the %s"))
	for _, f := range [][3]string{{"title", "hestia_big_title_title"}, {"text", "hestia_big_title_text"}} {
		if v := themeMod(f[1], customizerDefault(change, f[1], __("Customizer"))); Truthy(v) {
			out.Set(f[0], v)
		}
	}
	buttonText := B(false)
	buttonLink := B(false)
	if canEdit() {
		buttonText = S(EscHTML(__("Change in the Customizer")))
		buttonLink = S(escURLValue(ctx("admin_url", S("customize.php?autofocus&#91;control&#93;=hestia_big_title_button_text")).String()))
	}
	if v := themeMod("hestia_big_title_button_text", buttonText); Truthy(v) {
		out.Set("button_text", v)
	}
	if v := themeMod("hestia_big_title_button_link", buttonLink); Truthy(v) {
		out.Set("button_link", v)
	}
	return out
}

func bigTitleClasses(alignment string) (string, string) {
	slide, widget := " big-title-slider-content text-"+alignment, " col-md-5 "
	switch alignment {
	case "left":
		slide += " col-md-7 "
		widget += " hestia-slider-alignment-left "
	case "center":
		slide += " col-sm-8 col-sm-offset-2 "
	case "right":
		slide += " col-md-7 margin-left-auto "
		widget += " hestia-slider-alignment-right "
	}
	return slide, widget
}

func bigTitleWidgets(alignment, position string) {
	if alignment != position {
		return
	}
	_, widget := bigTitleClasses(alignment)
	w(`<div class="big-title-sidebar-wrapper `, escAttr(widget), `">`)
	echo("dynamic_sidebar", S("sidebar-big-title"))
	w(`</div>`)
}

func showBigTitle(content V) {
	alignment := mod("hestia_slider_alignment", "center").String()
	slide, _ := bigTitleClasses(alignment)
	bigTitleWidgets(alignment, "right")
	strings := NewArray()
	for _, k := range []string{"title", "text"} {
		if content.Exists(k) {
			strings.Push(content.Get(k))
		}
	}
	maybeTriggerFA(strings)
	w("\t\t<div class=\"\n\t\t")
	if slide != "" {
		w(escAttr(slide))
	}
	w("\t\t\">\n\t\t\t")
	if Truthy(content.Get("title")) {
		w("\t\t\t\t<h1 class=\"hestia-title\">", ksesPost(content.Get("title").String()), "</h1>\n\t\t\t")
	}
	w("\t\t\t")
	if Truthy(content.Get("text")) {
		w("\t\t\t\t<span class=\"sub-title\">", ksesPost(content.Get("text").String()), "</span>\n\t\t\t")
	}
	w("\t\t\t")
	if link, text := content.Get("button_link"), content.Get("button_text"); Truthy(link) && Truthy(text) {
		w("\t\t\t\t<div class=\"buttons\">\n\t\t\t\t\t<a href=\"", escURLValue(link.String()), "\"\n\t\t\t\t\t\t\ttitle=\"", EscHTML(text.String()),
			"\"\n\t\t\t\t\t\t\tclass=\"btn btn-primary\" ", isExternalURL(link.String()), ">", EscHTML(text.String()), "</a>\n\t\t\t\t\t")
		do("hestia_big_title_section_buttons", B(false))
		w("\t\t\t\t</div>\n\t\t\t")
	}
	w("\t\t</div>\n\t\t")
	bigTitleWidgets(alignment, "left")
}

func aboutSection() {
	if Truthy(themeMod("hestia_about_hide", B(false))) {
		return
	}
	style, class := "", ""
	if featured := mod("hestia_feature_thumbnail", templateURI()+"/assets/img/slider1.jpg"); Truthy(featured) {
		class = "section-image"
		style += "background-image: url('" + escURLValue(featured.String()) + "');"
	}
	style = `style="` + style + `"`
	do("hestia_before_about_section_hook")
	w("\t\t\t<section class=\"hestia-about ", escAttr(class), "\" id=\"about\" data-sorder=\"hestia_about\" ", ksesPost(style), ">\n\t\t\t\t")
	w("\t\t\t\t<div class=\"container\">\n\t\t\t\t\t<div class=\"row hestia-about-content\">\n\t\t\t\t\t\t")
	loopOr("template-parts/content", "frontpage")
	w("\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t</section>\n\t\t\t")
	do("hestia_after_about_section_hook")
}

func blogSection(shortcode bool) {
	if !shortcode && Truthy(themeMod("hestia_blog_hide", B(false))) {
		return
	}
	var subtitle V
	if canEdit() {
		subtitle = themeMod("hestia_blog_subtitle", S(sprintf(__("Change this subtitle in the %s."), sprintf(`<a href="%1$s" class="default-link">%2$s</a>`,
			escURLValue(ctx("admin_url", S("customize.php?autofocus&#91;control&#93;=hestia_blog_subtitle")).String()), __("Customizer")))))
	} else {
		subtitle = themeMod("hestia_blog_subtitle", none)
	}
	title := themeMod("hestia_blog_title", S(__("Blog")))
	wrapper, container := "", "container"
	if shortcode {
		title, subtitle, wrapper, container = S(""), S(""), "is-shortcode", ""
	}
	maybeTriggerFA(listOf(title, subtitle))
	do("hestia_before_blog_section_hook")
	w("\t\t<section class=\"hestia-blogs ", escAttr(wrapper), "\" id=\"blog\"\n\t\t\tdata-sorder=\"hestia_blog\" ", ">\n\t\t\t")
	do("hestia_before_blog_section_content_hook")
	w("\t\t\t<div class=\"", escAttr(container), "\">\n\t\t\t\t")
	do("hestia_top_blog_section_content_hook")
	if !shortcode {
		w("\t\t\t\t\t<div class=\"row\">\n\t\t\t\t\t\t<div class=\"col-md-8 col-md-offset-2 text-center hestia-blogs-title-area\">\n\t\t\t\t\t\t\t")
		if Truthy(title) {
			w(`<h2 class="hestia-title">`, ksesPost(title.String()), `</h2>`)
		}
		if Truthy(subtitle) {
			w(`<h5 class="description">`, sanitizeString(subtitle.String()), `</h5>`)
		}
		w("\t\t\t\t\t\t</div>\n\t\t\t\t\t</div>\n\t\t\t\t\t")
	}
	w("\t\t\t\t<div class=\"hestia-blog-content\">\n\t\t\t\t")
	blogContent()
	w("\t\t\t\t</div>\n\t\t\t\t")
	do("hestia_bottom_blog_section_content_hook")
	w("\t\t\t</div>\n\t\t\t")
	do("hestia_after_blog_section_content_hook")
	w("\t\t</section>\n\t\t")
	do("hestia_after_blog_section_hook")
}

func listOf(vs ...V) V {
	l := NewArray()
	for _, v := range vs {
		l.Push(v)
	}
	return l
}

func blogContent() {
	items := themeMod("hestia_blog_items", I(3))
	args := Map("ignore_sticky_posts", true)
	if Truthy(items) {
		args.Set("posts_per_page", I(absint(items)))
	} else {
		args.Set("posts_per_page", I(3))
	}
	if cats := themeMod("hestia_blog_categories", none); cats.K == Arr && cats.Len() >= 1 && Truthy(cats.Get("0")) {
		args.Set("tax_query", listOf(Map("taxonomy", "category", "field", "term_id", "terms", cats)))
	}
	ids := posts(args)
	if len(ids) == 0 {
		return
	}
	perRow := applyFilters("hestia_blog_per_row_no", I(3))
	w(`<div class="row" `, "", `>`)
	for i, n := range ids {
		id := I(n)
		titleAttr := titleAttribute(id)
		w("\t\t\t<article class=\"col-xs-12 col-ms-10 col-ms-offset-1 col-sm-8 col-sm-offset-2 ", escAttr(applyFilters("hestia_blog_per_row_class", S("col-md-4")).String()),
			" hestia-blog-item\">\n\t\t\t\t<div class=\"card card-plain card-blog\">\n\t\t\t\t\t")
		if is("has_post_thumbnail", id) {
			w("\t\t\t\t\t\t\t<div class=\"card-image\">\n\t\t\t\t\t\t\t\t<a href=\"", permalink(id), "\" title=\"", titleAttr, "\">\n\t\t\t\t\t\t\t\t\t",
				get("get_the_post_thumbnail", id, S("hestia-blog")).String(), "\t\t\t\t\t\t\t\t</a>\n\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t")
		}
		w("\t\t\t\t\t<div class=\"content\">\n\t\t\t\t\t\t<span class=\"category\">", category(true, id),
			"</span>\n\t\t\t\t\t\t<h4 class=\"card-title entry-title\">\n\t\t\t\t\t\t\t<a class=\"blog-item-title-link\" href=\"", escURLValue(ctx("get_permalink", id).String()),
			"\" title=\"", titleAttr, "\" rel=\"bookmark\">\n\t\t\t\t\t\t\t\t", cardTitle(id),
			"\t\t\t\t\t\t\t</a>\n\t\t\t\t\t\t</h4>\n\t\t\t\t\t\t<p class=\"card-description\">", ksesPost(get("get_the_excerpt", id).String()),
			"</p>\n\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t\t</article>\n\t\t\t\t")
		if p := perRow.Int(); p != 0 && int64(i+1)%p == 0 {
			w(`</div><!-- /.row -->`, `<div class="row" `, "", `>`)
		}
	}
	w(`</div>`)
}

func contactSection(shortcode bool) {
	if !shortcode && Truthy(themeMod("hestia_contact_hide", B(false))) {
		return
	}
	style := ""
	var subtitle V
	if canEdit() {
		subtitle = themeMod("hestia_contact_subtitle", S(sprintf(__("Change this subtitle in %s."), sprintf(`<a href="%1$s" class="default-link">%2$s</a>`,
			escURLValue(ctx("admin_url", S("customize.php?autofocus&#91;control&#93;=hestia_contact_subtitle")).String()), __("customizer")))))
	} else {
		subtitle = themeMod("hestia_contact_subtitle", none)
	}
	title := themeMod("hestia_contact_title", S(EscHTML(__("Get in Touch"))))
	areaTitle := themeMod("hestia_contact_area_title", S(EscHTML(__("Contact Us"))))
	background := themeMod("hestia_contact_background", applyFilters("hestia_contact_background_default", S(templateURI()+"/assets/img/slider1.jpg")))
	if Truthy(background) {
		style += "background-image: url(" + escURLValue(background.String()) + ");"
	}
	style = `style="` + style + `"`
	def := ""
	if canEdit() {
		def = contactDefault()
	}
	content := themeMod("hestia_contact_content_new", S(def))
	class := ""
	if shortcode {
		class = "is-shortcode "
	}
	if Truthy(background) {
		class += "section-image"
	}
	maybeTriggerFA(listOf(title, subtitle, content))
	do("hestia_before_contact_section_hook")
	w("\t\t<section class=\"hestia-contact contactus ", escAttr(class), "\" id=\"contact\"\n\t\t\t\tdata-sorder=\"hestia_contact\" ", ksesPost(style), ">\n\t\t\t")
	do("hestia_before_contact_section_content_hook")
	w("\t\t\t<div class=\"container\">\n\t\t\t\t")
	do("hestia_top_contact_section_content_hook")
	w("\t\t\t\t<div class=\"row\">\n\t\t\t\t\t<div class=\"col-md-5 hestia-contact-title-area\" ", "", ">\n\t\t\t\t\t\t")
	if Truthy(title) {
		w("\t\t\t\t\t\t\t<h2 class=\"hestia-title\">", ksesPost(title.String()), "</h2>\n\t\t\t\t\t\t")
	}
	w("\t\t\t\t\t\t")
	if Truthy(subtitle) {
		w("\t\t\t\t\t\t\t<h5 class=\"description\">", sanitizeString(subtitle.String()), "</h5>\n\t\t\t\t\t\t")
	}
	w("\t\t\t\t\t\t")
	if Truthy(content) {
		w(`<div class="hestia-description">`, contactField(pure("force_balance_tags", content.String())), `</div>`)
	}
	w("\t\t\t\t\t</div>\n\t\t\t\t\t")
	if shortcode := themeMod("hestia_contact_form_shortcode", none); Truthy(shortcode) {
		w("\t\t\t\t\t\t<div class=\"col-md-5 col-md-offset-2 hestia-contact-form-col\" ", "", ">\n\t\t\t\t\t\t\t<div class=\"card card-contact\">\n\t\t\t\t\t\t\t\t")
		if Truthy(areaTitle) {
			w("\t\t\t\t\t\t\t\t\t<div class=\"header header-raised header-primary text-center\">\n\t\t\t\t\t\t\t\t\t\t<h4 class=\"card-title\">", EscHTML(areaTitle.String()),
				"</h4>\n\t\t\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t\t\t")
		}
		w("\t\t\t\t\t\t\t\t<div class=\"content\">\n\t\t\t\t\t\t\t\t\t")
		w(get("do_shortcode", S(ksesPost(shortcode.String()))).String())
		w("\t\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t</div>\n\t\t\t\t\t\t")
	}
	w("\t\t\t\t</div>\n\t\t\t\t")
	do("hestia_bottom_contact_section_content_hook")
	w("\t\t\t</div>\n\t\t\t")
	do("hestia_after_contact_section_content_hook")
	w("\t\t</section>\n\t\t")
	do("hestia_after_contact_section_hook")
}

// contactField is Hestia_Contact_Controls::sanitize_contact_field(): kses of posts, iframes too.
func contactField(content string) string {
	allowed := get("wp_kses_allowed_html", S("post"))
	if allowed.K != Arr {
		return ksesPost(content)
	}
	allowed = allowed.Copy()
	t := B(true)
	allowed.Set("iframe", Map("src", t, "height", t, "width", t, "frameborder", t, "allowfullscreen", t))
	return kses(content, allowed)
}

func contactDefault() string {
	html := "<div class=\"hestia-info info info-horizontal\">\n\t\t\t<div class=\"icon icon-primary\">\n\t\t\t\t<i class=\"fas fa-map-marker-alt\"></i>\n\t\t\t</div>\n\t\t\t<div class=\"description\">\n\t\t\t\t<h4 class=\"info-title\"> Find us at the office </h4>\n\t\t\t\t<p>Bld Mihail Kogalniceanu, nr. 8,7652 Bucharest, Romania</p>\n\t\t\t</div>\n\t\t</div>\n\t\t<div class=\"hestia-info info info-horizontal\">\n\t\t\t<div class=\"icon icon-primary\">\n\t\t\t\t<i class=\"fas fa-mobile-alt\"></i>\n\t\t\t</div>\n\t\t\t<div class=\"description\">\n\t\t\t\t<h4 class=\"info-title\">Give us a ring</h4>\n\t\t\t\t<p>Michael Jordan <br> +40 762 321 762<br>Mon - Fri, 8:00-22:00</p>\n\t\t\t</div>\n\t\t</div>"
	return applyFilters("hestia_contact_content_default", S(contactField(html))).String()
}

func subscribeSection(shortcode bool) {
	if !shortcode && Truthy(themeMod("hestia_subscribe_hide", B(true))) {
		return
	}
	style := ""
	var subtitle V
	if canEdit() {
		subtitle = themeMod("hestia_subscribe_subtitle", S(sprintf(__("Change this subtitle in %s."), sprintf(`<a href="%1$s" class="default-link">%2$s</a>`,
			escURLValue(ctx("admin_url", S("customize.php?autofocus&#91;control&#93;=hestia_subscribe_subtitle")).String()), __("customizer")))))
	} else {
		subtitle = themeMod("hestia_subscribe_subtitle", none)
	}
	title := themeMod("hestia_subscribe_title", S(__("Subscribe to our Newsletter")))
	background := mod("hestia_subscribe_background", templateURI()+"/assets/img/about.jpg")
	if Truthy(background) {
		style += "background-image: url(" + escURLValue(background.String()) + ");"
	}
	style = `style="` + escAttr(style) + `"`
	class := ""
	if shortcode {
		class = "is-shortcode "
	}
	if Truthy(background) {
		class += "subscribe-line-image"
	}
	maybeTriggerFA(listOf(title, subtitle))
	do("hestia_before_subscribe_section_hook")
	w("\t\t<section class=\"hestia-subscribe subscribe-line ", escAttr(class), "\" id=\"subscribe\"\n\t\t\t\tdata-sorder=\"hestia_subscribe\" ", ksesPost(style), ">\n\t\t\t")
	do("hestia_before_subscribe_section_content_hook")
	w("\t\t\t<div class=\"container\">\n\t\t\t\t")
	do("hestia_top_subscribe_section_content_hook")
	w("\t\t\t\t<div class=\"row text-center\">\n\t\t\t\t\t<div class=\"col-md-8 col-md-offset-2 text-center hestia-subscribe-title-area\">\n\t\t\t\t\t\t")
	if Truthy(title) {
		w("\t\t\t\t\t\t\t<h2 class=\"title\">", ksesPost(title.String()), "</h2>\n\t\t\t\t\t\t")
	}
	w("\t\t\t\t\t\t")
	if Truthy(subtitle) {
		w("\t\t\t\t\t\t\t<h5 class=\"subscribe-description\">", sanitizeString(subtitle.String()), "</h5>\n\t\t\t\t\t\t")
	}
	w("\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t\t")
	if is("is_active_sidebar", S("subscribe-widgets")) {
		w("\t\t\t\t\t<div class=\"row\">\n\t\t\t\t\t\t<div class=\"col-md-6 col-md-offset-3\">\n\t\t\t\t\t\t\t<div class=\"card card-raised card-form-horizontal\" ", "",
			">\n\t\t\t\t\t\t\t\t<div class=\"content\">\n\t\t\t\t\t\t\t\t\t<div class=\"row\">\n\t\t\t\t\t\t\t\t\t\t")
		loadFA()
		echo("dynamic_sidebar", S("subscribe-widgets"))
		w("\t\t\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t\t</div>\n\t\t\t\t\t\t</div>\n\t\t\t\t\t</div>\n\t\t\t\t")
	}
	w("\t\t\t\t")
	do("hestia_bottom_subscribe_section_content_hook")
	w("\t\t\t</div>\n\t\t\t")
	do("hestia_after_subscribe_section_content_hook")
	w("\t\t</section>\n\t\t")
	do("hestia_after_subscribe_section_hook")
}
