// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import "strings"

// widgetID is the sticky widget's ID as the_widget() sets it.
const widgetID = "ez_toc_widget_sticky--1"

// toggleHidden is the hidden label of the widget's toggle.
const toggleHidden = `<span style="border: 0;padding: 0;margin: 0;position: absolute !important;height: 1px;width: 1px;overflow: hidden;clip: rect(1px 1px 1px 1px);clip: rect(1px, 1px, 1px, 1px);clip-path: inset(50%);white-space: nowrap;">Toggle Table of Content</span>`

const toggleButton = "ez-toc-widget-sticky-pull-right ez-toc-widget-sticky-btn ez-toc-widget-sticky-btn-xs ez-toc-widget-sticky-btn-default ez-toc-widget-sticky-toggle"

// stickyInstance is the instance the `[ez-toc-widget-sticky]` shortcode
// gives the widget, from its attributes and the settings.
type stickyInstance struct {
	title                          string
	highlight                      string
	advanced                       string
	scrollFixed                    int64
	width, top, maxHeight          any
	widthUnit, topUnit, heightUnit string
	navigationScrollBar            string
	titleSize                      any
	titleUnit, titleWeight         any
	titleColor                     string
	size                           any
	sizeUnit, weight               any
	color, background, titleBack   string
	showToggle                     string
}

func (pl *Plugin) stickyInstance(atts Atts) stickyInstance {
	o := pl.Opts
	get := func(key, def string) string {
		if v, ok := atts[key]; ok {
			return v
		}
		return def
	}
	given := func(key string) (string, bool) {
		v, ok := atts[key]
		return v, ok && Truthy(v)
	}
	// A size is "auto" or a whole number of the text without its tags.
	size := func(v string) any {
		if v == "auto" {
			return v
		}
		return Int(StripAllTags(v))
	}
	sizeOr := func(key string, def any) any {
		if v, ok := given(key); ok {
			return size(v)
		}
		return def
	}
	in := stickyInstance{}
	in.title = o.Str("heading_text", "Table of Contents")
	if v, ok := given("title"); ok {
		in.title = v
	}
	in.highlight = SanitizeCSSColor(get("highlight_color", "#ededed"))
	if in.highlight == "" {
		in.highlight = "#ededed"
	}
	in.advanced = get("advanced_options", "")
	in.scrollFixed = Int(o.Get("smooth_scroll_offset", num(30)))
	if v, ok := given("scroll_fixed_position"); ok {
		in.scrollFixed = Int(v)
	}
	orDefault := func(v, def string) string {
		if Truthy(v) {
			return v
		}
		return def
	}
	in.width = "auto"
	if v := get("sidebar_width", "auto"); Truthy(v) {
		in.width = size(v)
	}
	in.widthUnit = orDefault(get("sidebar_width_size_unit", "none"), "none")
	in.top = any(int64(30))
	if v := get("fixed_top_position", "30"); Truthy(v) {
		in.top = size(v)
	}
	in.topUnit = orDefault(get("fixed_top_position_size_unit", "px"), "px")
	in.navigationScrollBar = orDefault(get("navigation_scroll_bar", "on"), "on")
	in.maxHeight = "auto"
	if v := get("scroll_max_height", "auto"); Truthy(v) {
		in.maxHeight = size(v)
	}
	in.heightUnit = orDefault(get("scroll_max_height_size_unit", "none"), "none")
	in.titleSize = sizeOr("title_font_size", Int(o.Get("title_font_size", num(120))))
	in.titleUnit = o.Get("title_font_size_units", "%")
	if v, ok := atts["title_font_size_unit"]; ok {
		in.titleUnit = SanitizeCSSUnit(v, "%")
	}
	in.titleWeight = o.Get("title_font_weight", "600")
	if _, ok := atts["title_font_weight"]; ok {
		if w := SanitizeFontWeight(atts["title_font_weight"], "600"); Truthy(w) {
			in.titleWeight = w
		}
	}
	in.titleColor = SanitizeCSSColor(o.Get("custom_title_colour", ""))
	if c := SanitizeCSSColor(atts["title_font_color"]); hasKey(atts, "title_font_color") && Truthy(c) {
		in.titleColor = c
	}
	in.size = sizeOr("text_font_size", Int(o.Get("font_size", num(95))))
	in.sizeUnit = o.Get("font_size_units", "%")
	if v, ok := atts["text_font_size_unit"]; ok {
		in.sizeUnit = SanitizeCSSUnit(v, "%")
	}
	in.weight = o.Get("font_weight", "400")
	if _, ok := atts["text_font_weight"]; ok {
		if w := SanitizeFontWeight(atts["text_font_weight"], "400"); Truthy(w) {
			in.weight = w
		}
	}
	in.color = SanitizeCSSColor(o.Get("custom_link_colour", ""))
	if c := SanitizeCSSColor(atts["text_font_color"]); hasKey(atts, "text_font_color") && Truthy(c) {
		in.color = c
	}
	in.background = SanitizeCSSColor(o.Get("custom_background_colour", ""))
	if c := SanitizeCSSColor(atts["toc_background_color"]); hasKey(atts, "toc_background_color") && Truthy(c) {
		in.background = c
	}
	in.titleBack = SanitizeCSSColor(o.Get("custom_title_background", ""))
	if c := SanitizeCSSColor(atts["toc_title_background_color"]); hasKey(atts, "toc_title_background_color") && Truthy(c) {
		in.titleBack = c
	}
	in.showToggle = get("show_toggle", "true")
	return in
}

func hasKey(atts Atts, key string) bool {
	_, ok := atts[key]
	return ok
}

// StickyWidget is the `[ez-toc-widget-sticky]` shortcode: the sticky
// sidebar widget as the_widget() prints it, its stylesheet and script.
func (pl *Plugin) StickyWidget(atts Atts) string {
	h, o := pl.Host, pl.Opts
	if pl.rendering {
		return ""
	}
	in := pl.stickyInstance(atts)
	if h.Is("is_404") || h.Is("is_archive") || h.Is("is_search") || (!h.Is("is_front_page") && h.Is("is_home")) {
		return ""
	}
	post := pl.Get(h.TheID(), "", false)
	if post == nil || !post.HasItems() {
		return ""
	}
	class := []string{"ez-toc-widget-sticky-v" + versionClass, "ez-toc-widget-sticky"}
	if o.Has("show_hierarchy") {
		class = append(class, "counter-hierarchy")
	} else {
		class = append(class, "counter-flat")
	}
	if o.Is("heading-text-direction", "ltr", "ltr") {
		class = append(class, "ez-toc-widget-sticky-container")
	}
	if o.Is("heading-text-direction", "ltr", "rtl") {
		class = append(class, "ez-toc-widget-sticky-container-rtl")
	}
	class = append(class, "ez-toc-widget-sticky-direction")
	if custom := o.Str("css_container_class", ""); custom != "" {
		class = append(class, strings.Split(custom, " ")...)
	}
	title := widgetTitle(in.title)
	if strings.Contains(title, "%PAGE_TITLE%") || strings.Contains(title, "%PAGE_NAME%") {
		title = strings.ReplaceAll(title, "%PAGE_TITLE%", h.Title())
	}
	id := EscAttr(widgetID)
	var b strings.Builder
	b.WriteString(`<div class="widget ez-toc-widget-sticky">`)
	b.WriteString(`<div id="ez-toc-widget-sticky-container" class="ez-toc-widget-sticky-container ez-toc-widget-sticky-container-` + id + " " + EscAttr(strings.Join(cleanClasses(class), " ")) + `">` + nl)
	if title != "" {
		b.WriteString(`<h2 class="widgettitle">`)
		b.WriteString("\r\n                    ")
		titleSize := Str(Int(in.titleSize)) + SanitizeCSSUnit(in.titleUnit, "%")
		b.WriteString("\r\n                    <span class=\"ez-toc-widget-sticky-title-container\">\r\n                        <style>\r\n                            #" + id +
			" .ez-toc-widget-sticky-title , .ez-toc-widget-sticky-container-" + id + " .ez-toc-widget-sticky-title {\r\n                                font-size: " + EscAttr(titleSize) +
			";\r\n                                font-weight: " + EscAttr(Str(in.titleWeight)) +
			";\r\n                                color: " + EscAttr(SanitizeCSSColor(in.titleColor)) +
			";\r\n                            }\r\n                            #" + id + " .ez-toc-widget-sticky-list li a , .ez-toc-widget-sticky-container-" + id + " .ez-toc-widget-sticky-list li a{\r\n\t\t\t\t\t\t\t\t\t\t\t\t")
		b.WriteString("\t\t\t                                    font-size: " + EscAttr(Str(Int(in.size))+SanitizeCSSUnit(in.sizeUnit, "%")))
		b.WriteString(";\r\n\t\t\t\t\t\t\t\t\t\t\t\t")
		if Truthy(in.weight) {
			b.WriteString("\t\t\t                                    font-weight: " + EscAttr(Str(in.weight)))
		}
		b.WriteString(";\r\n\t\t\t\t\t\t\t\t\t\t\t\t")
		if in.color != "" {
			b.WriteString("\t\t\t                                    color: " + EscAttr(SanitizeCSSColor(in.color)))
		}
		b.WriteString(";\r\n\r\n\t\t\t\t\t\t\t}\r\n                            #" + id + " .ez-toc-widget-sticky-container ul.ez-toc-widget-sticky-list li.active > a, .ez-toc-widget-sticky-container-" + id +
			" ul.ez-toc-widget-sticky-list li.active > a{\r\n                                background-color: " + EscAttr(SanitizeCSSColor(in.highlight)) +
			";\r\n                                color: ;\r\n                            }\r\n                            ")
		if in.background != "" {
			bg := EscAttr(SanitizeCSSColor(in.background))
			b.WriteString("                            .ez-toc-widget-sticky-container-" + id + " { background-color: " + bg + " !important; }\r\n                            .ez-toc-widget-sticky-container-" + id +
				" .ez-toc-sidebar { background-color: " + bg + " !important; }\r\n                            ")
		}
		b.WriteString("                            ")
		if in.titleBack != "" {
			bg := EscAttr(SanitizeCSSColor(in.titleBack))
			b.WriteString("                            .ez-toc-widget-sticky-container-" + id + " .ez-toc-widget-sticky-title-container { background-color: " + bg + " !important; }\r\n                            .ez-toc-widget-sticky-container-" + id +
				" .ez-toc-sticky-title-container { background-color: " + bg + " !important; }\r\n                            ")
		}
		b.WriteString("                        </style>\r\n                        ")
		label := `<span class="ez-toc-widget-sticky-title ez-toc-toggle" style="cursor: pointer">` + EscHTML(title) + `</span>`
		b.WriteString("                        <span class=\"ez-toc-widget-sticky-title-toggle\">\r\n                            ")
		css := o.Is("toc_loading", false, "css")
		cssID := ""
		if !css {
			b.WriteString("\r\n\r\n\r\n\r\n                                ")
			b.WriteString(label)
			if in.showToggle == "true" || (!Truthy(in.showToggle) && o.Has("visibility")) {
				b.WriteString(`<a href="#" class="` + toggleButton + `" aria-label="Widget Easy TOC toggle icon">` + toggleHidden + ToggleIcon(o, "") + `</a>`)
			}
			b.WriteString("\r\n\r\n\r\n\r\n                            ")
		} else {
			b.WriteString("                                ")
			cssID = h.Uniqid()
			icon := EscHTML(ToggleIcon(o, "widget-with-visibility_on_header_text"))
			if o.Has("visibility_on_header_text") {
				b.WriteString(`<label for="ez-toc-widget-sticky-cssicon-toggle-item-` + EscAttr(cssID) + `" style="cursor:pointer">` + EscHTML(label) + `<span class="` + toggleButton + `">` + toggleHidden + icon + `</span></label>`)
			} else {
				b.WriteString(label)
				b.WriteString(`<label for="ez-toc-widget-sticky-cssicon-toggle-item-` + EscAttr(cssID) + `" class="` + toggleButton + `">` + toggleHidden + icon + `</label>`)
			}
			b.WriteString("                            ")
		}
		b.WriteString("                        </span>\r\n                    </span>\r\n\r\n                    ")
		b.WriteString("</h2>")
		b.WriteString("                    ")
		if css {
			b.WriteString("                        <label for=\"ez-toc-widget-sticky-cssicon-toggle-item-count-" + EscAttr(cssID) + "\" class=\"cssiconcheckbox\">1</label><input type=\"checkbox\" id=\"ez-toc-widget-sticky-cssicon-toggle-item-" + EscAttr(cssID) + "\"  style=\"display:none\" />\r\n                    ")
		}
		b.WriteString("                    ")
	}
	b.WriteString("<nav>" + nl + post.List("ez-toc-widget-sticky", nil) + "</nav>" + nl)
	b.WriteString("</div>" + nl)
	b.WriteString("</div>")
	pl.stickyWidgetAssets(in)
	return b.String()
}

// widgetTitle is the widget_title filter: wptexturize(), convert_chars()
// and esc_html().
func widgetTitle(title string) string { return EscHTML(ConvertChars(texturize(title))) }

func (pl *Plugin) stickyWidgetAssets(in stickyInstance) {
	h := pl.Host
	h.RegisterStyle("eztoc-widget-sticky", "assets/css/ez-toc-widget-sticky.min.css", nil, Modified)
	h.Enqueue(false, "eztoc-widget-sticky")
	h.InlineStyle("eztoc-widget-sticky", pl.Counting(pl.Opts.Str("heading-text-direction", "ltr"), "ez-toc-widget-sticky-direction", "ez-toc-widget-sticky-container", "counter"))
	h.RegisterScript("eztoc-widget-stickyjs", "assets/js/ez-toc-widget-sticky.min.js", []string{"jquery"}, Modified, true)
	h.Enqueue(true, "eztoc-widget-stickyjs")
	vars := NewMap()
	vars.Set("appearance_options", "")
	vars.Set("advanced_options", in.advanced)
	if in.scrollFixed == 0 {
		vars.Set("scroll_fixed_position", "30")
	} else {
		vars.Set("scroll_fixed_position", num(in.scrollFixed))
	}
	whole := func(v, def any) any {
		if n, ok := v.(int64); ok && n != 0 {
			return num(n)
		}
		return def
	}
	vars.Set("sidebar_sticky_title_size", whole(in.titleSize, num(120)))
	vars.Set("sidebar_sticky_title_size_unit", "%")
	vars.Set("sidebar_sticky_title_weight", "500")
	vars.Set("sidebar_sticky_title_color", "#000")
	vars.Set("sidebar_sticky_item_size", num(100))
	vars.Set("sidebar_sticky_item_size_unit", "%")
	vars.Set("sidebar_sticky_item_weight", "500")
	vars.Set("sidebar_sticky_item_color", "#000")
	vars.Set("sidebar_width", whole(in.width, "auto"))
	vars.Set("sidebar_width_size_unit", in.widthUnit)
	vars.Set("fixed_top_position", whole(in.top, "30"))
	vars.Set("fixed_top_position_size_unit", in.topUnit)
	vars.Set("navigation_scroll_bar", in.navigationScrollBar)
	vars.Set("scroll_max_height", whole(in.maxHeight, "auto"))
	vars.Set("scroll_max_height_size_unit", in.heightUnit)
	vars.Set("heading_label_tag", "default")
	h.Localize("eztoc-widget-stickyjs", "ezTocWidgetSticky", vars)
}
