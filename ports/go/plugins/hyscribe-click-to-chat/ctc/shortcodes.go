// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"regexp"
	"strings"
)

// scDefaults are the attributes every button shortcode takes, after its own.
var scDefaults = []string{"position", "top", "right", "bottom", "left", "home", "hide_mobile", "hide_desktop",
	"s5_img_position", "s5_img_url", "s5_line_2", "s8_width", "s8_icon_position"}

// shortcodeAtts is shortcode_atts( $pairs, $atts, $shortcode ): the
// defaults given first, as key and value, then the shared ones empty.
func (p *Plugin) shortcodeAtts(tag string, atts *Array, pairs ...string) *Array {
	out := NewArray()
	set := func(key, def string) {
		if v, ok := atts.Get(key); ok {
			out.Set(key, v)
			return
		}
		out.Set(key, Str(def))
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		set(pairs[i], pairs[i+1])
	}
	for _, key := range scDefaults {
		set(key, "")
	}
	if tag != "" {
		if f := castArray(p.H.Filter("shortcode_atts_"+tag, ArrV(out), ArrV(pairsArray(pairs)), ArrV(atts), Str(tag))); f != nil {
			out = f
		}
	}
	return out
}

func pairsArray(pairs []string) *Array {
	a := NewArray()
	for i := 0; i+1 < len(pairs); i += 2 {
		a.Set(pairs[i], Str(pairs[i+1]))
	}
	for _, key := range scDefaults {
		a.Set(key, Str(""))
	}
	return a
}

var cssOffset = regexp.MustCompile(`^[a-zA-Z0-9.%+\-\t\n\v\f\r (),!]+$`)

// CSSOffset is ctc_sanitize_css_offset().
func CSSOffset(v Value) string {
	if v.K == Arr || v.K == Bool || v.K == Null {
		return ""
	}
	s := v.String()
	if s == "" {
		return ""
	}
	s = Trim(strings.TrimRight(Trim(s), ";"))
	if s == "" || !cssOffset.MatchString(s) {
		return ""
	}
	return EscAttr(s)
}

// scCSS is the inline position a shortcode's attributes give its button.
func (p *Plugin) scCSS(a *Array) string {
	position := ""
	if v, ok := a.Get("position"); ok && v.K == String && v.S != "" {
		switch raw := asciiLower(Trim(v.S)); raw {
		case "fixed", "relative", "absolute", "static", "sticky":
			position = raw
		}
	}
	offset := func(key string) string {
		v, _ := a.Get(key)
		if v.String() == "" {
			return ""
		}
		return CSSOffset(v)
	}
	css := ""
	if position != "" {
		css += "position:" + position + ";"
	}
	for _, side := range []string{"top", "right", "bottom", "left"} {
		if o := offset(side); o != "" {
			css += side + ":" + o + ";"
		}
	}
	a.Set("s8_width", Str(offset("s8_width")))
	home := EscAttr(get(a, "home"))
	listing := p.is("is_home") || p.is("is_category") || p.is("is_archive")
	if position != "fixed" && home == "hide" && listing {
		css += "display:none;"
	}
	if position == "fixed" && home != "show" && listing {
		css += "display:none;"
	}
	return css
}

// hidden is whether a shortcode's hide_mobile or hide_desktop hides it on
// this device.
func hidden(a *Array, mobile bool) bool {
	if mobile {
		return EscAttr(get(a, "hide_mobile")) == "yes"
	}
	return EscAttr(get(a, "hide_desktop")) == "yes"
}

// buttonStyle is the style option set for this device.
func buttonStyle(o *Array, mobile bool) string {
	desktop := attr(o, "style_desktop", "2")
	if !mobile {
		return desktop
	}
	if o.Isset("same_settings") {
		return desktop
	}
	return attr(o, "style_mobile", "2")
}

// scStyles are the files of new/inc/styles-shortcode.
var scStyles = map[string]bool{"1": true, "2": true, "3": true, "3_1": true, "4": true, "5": true, "6": true,
	"7": true, "7_1": true, "8": true, "99": true}

// ChatShortcode is HT_CTC_Chat_Shortcode::shortcode(), [ht-ctc-chat].
func (p *Plugin) ChatShortcode(atts *Array, tag string) string {
	o := castArray(p.Option("ht_ctc_chat_options"))
	cta := p.translated(EscAttr(get(o, "call_to_action")), "call_to_action")
	prefilled := p.translated(EscAttr(get(o, "pre_filled")), "pre_filled")
	mobile := p.IsMobile()
	style := buttonStyle(o, mobile)
	a := p.shortcodeAtts(tag, atts, "number", "", "call_to_action", cta, "pre_filled", prefilled, "style", style)
	number := strings.TrimLeft(nonDigits.ReplaceAllString(get(a, "number"), ""), "0")
	pg := page{}
	if id := Intval(p.H.Call("get_the_ID")); id > 0 {
		pg.url = p.H.Call("get_permalink", IntV(id)).String()
		pg.title = p.postTitle(id)
	}
	prefilled = placeholders(EscAttr(get(a, "pre_filled")), pg, p.blogName())
	prefilled = placeholders(prefilled, pg, p.blogName())
	cta = EscAttr(get(a, "call_to_action"))
	if cta == "" && (style == "1" || style == "4" || style == "6" || style == "8") {
		cta = "WhatsApp us"
	}
	if hidden(a, mobile) {
		return ""
	}
	css := p.scCSS(a)
	style = sanitizeFileName(EscAttr(get(a, "style")))
	os := NewArray()
	os.Set("data-attributes", Str(""))
	os.Set("class_names", Str(""))
	p.filterOS(os)
	if !scStyles[style] {
		return ""
	}
	data := ""
	if number != "" {
		data = ` data-number="` + EscAttr(number) + `"`
	}
	return "<div " + data + ` data-pre_filled="` + EscAttr(prefilled) + `" data-style="` + style +
		`" style="display: inline; cursor: pointer; z-index: 99999999; ` + css + `" class="ht-ctc-sc ht-ctc-sc-chat sc-style-` +
		style + ` ht-ctc-inline">` + p.scStyle(style, "chat-sc", cta, a, mobile) + "</div>"
}

// LegacyShortcode is HT_CTC_Chat_Shortcode::legacy_shortcode(), the
// shortcode of the plugin's earlier version on a site migrated from it.
func (p *Plugin) LegacyShortcode(atts *Array) string {
	ccw := p.stored("ccw_options")
	if v, ok := ccw.Get("enable_sc"); ok && v.String() == "1" {
		return ""
	}
	n := NewArray()
	for _, key := range []string{"position", "top", "right", "bottom", "left", "home"} {
		if atts.Isset(key) {
			n.Set(key, valueOf(atts, key))
		}
	}
	for _, key := range []string{"hide_mobile", "hide_desktop"} {
		if v, ok := atts.Get(key); ok && v.K == String && v.S == "true" {
			n.Set(key, Str("yes"))
		}
	}
	styles := map[string]string{"1": "1", "2": "6", "3": "3", "4": "4", "4.1": "4", "5": "7", "6": "7", "7": "7",
		"8": "8", "8.1": "8", "9": "2", "99": "99"}
	style := get(ccw, "style")
	if atts.Isset("style") {
		style = get(atts, "style")
	}
	if s, ok := styles[Trim(style)]; ok {
		n.Set("style", Str(s))
	}
	for _, m := range [][2]string{{"num", "number"}, {"val", "call_to_action"}, {"text", "pre_filled"}} {
		if atts.Isset(m[0]) {
			n.Set(m[1], valueOf(atts, m[0]))
		}
	}
	return p.ChatShortcode(n, "ht-ctc-chat")
}

var shortcodeName = regexp.MustCompile(`[^A-Za-z0-9_\-]`)

// LegacyName is the earlier version's shortcode name where the site was
// migrated from it, "" otherwise.
func (p *Plugin) LegacyName() string {
	if !p.stored("ht_ctc_switch").Isset("auto_migrated") {
		return ""
	}
	name := ""
	if ccw := p.stored("ccw_options"); ccw.Isset("shortcode") {
		name = shortcodeName.ReplaceAllString(get(ccw, "shortcode"), "")
	}
	if name == "" {
		name = "chat"
	}
	if strings.HasPrefix(name, "ht-ctc-") {
		return ""
	}
	return name
}

// GroupShortcode is HT_CTC_Group_Shortcode::shortcode(), [ht-ctc-group].
func (p *Plugin) GroupShortcode(atts *Array, tag string) string {
	o := castArray(p.Option("ht_ctc_group"))
	mobile := p.IsMobile()
	a := p.shortcodeAtts(tag, atts, "group_id", EscAttr(get(o, "group_id")), "call_to_action", EscAttr(get(o, "call_to_action")),
		"style", buttonStyle(o, mobile))
	id := EscAttr(get(a, "group_id"))
	if hidden(a, mobile) {
		return ""
	}
	css := p.scCSS(a)
	link := p.text("esc_url", "https://chat.whatsapp.com/"+id)
	cta := EscAttr(get(a, "call_to_action"))
	style := sanitizeFileName(EscAttr(get(a, "style")))
	os := p.scOS()
	open := `<div data-ctc-link="` + link + `" data-return_type="group"`
	tail := ` data-is_ga_enable="` + EscAttr(get(os, "is_ga_enable")) + `" data-is_fb_pixel="` + EscAttr(get(os, "is_fb_pixel")) +
		`" data-ga_ads="` + EscAttr(get(os, "ga_ads")) + `" style="display: inline; cursor: pointer; z-index: 99999999; ` + css +
		`" class="ht-ctc-sc ht-ctc-sc-group sc-style-` + style + ` ht-ctc-inline">`
	if scStyles[style] {
		return open + ` data-group_id="` + EscAttr(id) + `"` + tail + p.scStyle(style, "group-sc", cta, a, mobile) + "</div>"
	}
	return open + tail + `<img class="img-icon-sc sc_item pointer style-3-sc" src="` +
		p.text("esc_url", p.text("plugins_url", "./new/inc/assets/img/whatsapp-logo.svg")) + `" alt="` + cta +
		`" style="height: 50px; ` + css + ` " ></div>`
}

// ShareShortcode is HT_CTC_Share_Shortcode::shortcode(), [ht-ctc-share].
func (p *Plugin) ShareShortcode(atts *Array, tag string) string {
	o := castArray(p.Option("ht_ctc_share"))
	mobile := p.IsMobile()
	a := p.shortcodeAtts(tag, atts, "share_text", EscAttr(get(o, "share_text")), "call_to_action", EscAttr(get(o, "call_to_action")),
		"style", buttonStyle(o, mobile))
	text := EscAttr(get(a, "share_text"))
	url, title := "", ""
	if id := Intval(p.H.Call("get_the_ID")); id > 0 {
		url = p.H.Call("get_permalink", IntV(id)).String()
		title = p.postTitle(id)
	}
	site := EscAttr(p.blogName())
	escURL := p.text("esc_url", url)
	text = strReplace(text, "{{url}}", escURL, "{url}", escURL, "{{title}}", title, "{title}", title,
		"{{site}}", site, "{site}", site)
	if hidden(a, mobile) {
		return ""
	}
	css := p.scCSS(a)
	api := "api"
	if o.Isset("webandapi") && !mobile {
		api = "web"
	}
	link := "https://" + api + ".whatsapp.com/send?text=" + text
	cta := EscAttr(get(a, "call_to_action"))
	style := sanitizeFileName(EscAttr(get(a, "style")))
	os := p.scOS()
	open := `<div data-ctc-link="` + link + `" data-return_type="share"`
	tail := ` data-is_ga_enable="` + get(os, "is_ga_enable") + `" data-is_fb_pixel="` + get(os, "is_fb_pixel") +
		`" data-ga_ads="` + get(os, "ga_ads") + `" style="display: inline; cursor: pointer; z-index: 99999999; ` + css +
		`" class="ht-ctc-sc ht-ctc-sc-share sc-style-` + style + ` ht-ctc-inline">`
	if scStyles[style] {
		return open + ` data-share_text="` + text + `"` + tail + p.scStyle(style, "share-sc", cta, a, mobile) + "</div>"
	}
	return open + tail + `<img class="img-icon-sc sc_item pointer style-3-sc" src="` +
		p.text("plugins_url", "./new/inc/assets/img/whatsapp-logo.svg") + `" alt="` + cta + `" style="height: 50px; ` + css + ` " ></div>`
}

// scOS is the group and share shortcodes' other settings.
func (p *Plugin) scOS() *Array {
	os := NewArray()
	for _, kv := range [][2]string{{"is_ga_enable", "yes"}, {"is_fb_pixel", "yes"}, {"ga_ads", "no"}, {"data-attributes", ""}, {"class_names", ""}} {
		os.Set(kv[0], Str(kv[1]))
	}
	return p.filterOS(os)
}

// scStyle is new/inc/styles-shortcode/sc-style-<n>.php.
func (p *Plugin) scStyle(n, typ, cta string, a *Array, mobile bool) string {
	switch n {
	case "1":
		return p.scStyle1(typ, cta)
	case "2":
		size := attr(castArray(p.Option("ht_ctc_s2")), "s2_img_size", "50px")
		return "\n<img class=\"img-icon ctc-analytics ctc_cta\" title=\"" + cta + "\" style=\"height: " + size + ";\" src=\"" +
			p.text("plugins_url", "./new/inc/assets/img/whatsapp-icon-square.svg") + "\" alt=\"" + cta + "\">\n"
	case "3":
		size := attr(castArray(p.Option("ht_ctc_s3")), "s3_img_size", "50px")
		if size == "" {
			size = "50px"
		}
		return "\n<img class=\"img-icon ctc-analytics ctc_cta\" title=\"" + cta + "\" style=\"display: inline-block; width: " + size +
			";  height: " + size + ";\" src=\"" + p.text("plugins_url", "./new/inc/assets/img/whatsapp-logo.svg") + "\" alt=\"" + cta + "\">\n"
	case "3_1":
		return p.scStyle31(typ, cta)
	case "4":
		return p.scStyle4(typ, cta)
	case "5":
		return p.scStyle5(cta, a)
	case "6":
		return p.scStyle6(cta)
	case "7":
		return p.scStyle7(typ, cta)
	case "7_1":
		return p.scStyle71(typ, cta)
	case "8":
		return p.scStyle8(typ, cta, a)
	}
	return p.scStyle99(cta, mobile)
}

func (p *Plugin) scStyle1(typ, cta string) string {
	o := castArray(p.Option("ht_ctc_s1"))
	css := ""
	if c := attr(o, "s1_text_color", ""); c != "" {
		css += "color:" + c + ";"
	}
	if c := attr(o, "s1_bg_color", ""); c != "" {
		css += "background-color:" + c + ";"
	}
	style := ""
	if css != "" {
		style = "style='" + css + "'"
	}
	color, size := attr(o, "s1_icon_color", ""), attr(o, "s1_icon_size", "")
	if size == "" {
		size = "15"
	}
	if color == "" {
		color = "#ffffff"
	}
	if cta == "" {
		cta = "WhatsApp us"
	}
	icon := ""
	if attr(o, "s1_add_icon", "") != "" {
		icon = singleColor(color, size, typ, "margin-right:6px;")
	}
	return "\n    <button " + style + " class=\"ctc-analytics\" style=\"display:flex; align-items:center;\">\n        " + icon +
		"\n        <span class=\"ctc_cta\">" + EscHTML(cta) + "</span>\n    </button>\n"
}

func (p *Plugin) scStyle31(typ, cta string) string {
	o := castArray(p.Option("ht_ctc_s3_1"))
	size := attr(o, "s3_img_size", "36px")
	if size == "" {
		size = "40px"
	}
	svgCSS := "pointer-events:none; display:block; height:" + size + "; width:" + size + ";"
	padding := attr(o, "s3_padding", "")
	bg, bgHover := attr(o, "s3_bg_color", "#25D366"), attr(o, "s3_bg_color_hover", "#25D366")
	shadow, shadowHover := "", ""
	if o.Isset("s3_box_shadow") {
		shadow = "box-shadow: 0px 0px 11px rgba(0,0,0,.5);"
	}
	if o.Isset("s3_box_shadow_hover") {
		shadowHover = "box-shadow: 0px 0px 11px rgba(0,0,0,.5);"
	}
	extend := "background-color: " + bg + "; padding: " + padding + "; border-radius: 50%; " + shadow
	hover := "background-color:" + bgHover + " !important;" + shadowHover
	return "<style id=\"ht-ctc-sc-s8\">.ht-ctc-sc:hover svg stop{stop-color:" + bgHover + ";}.ht-ctc-sc:hover .ht_ctc_padding{" + hover +
		"}</style>\n<div title=\"" + cta + "\" class=\"ctc-analytics ht_ctc_padding\" style=\"" + extend + " display:inline-flex;\">\n    " +
		style31SVG(size, typ, svgCSS, bg) + "\n</div>\n"
}

func (p *Plugin) scStyle4(typ, cta string) string {
	o := castArray(p.Option("ht_ctc_s4"))
	text, bg := attr(o, "s4_text_color", "#7f7d7d"), attr(o, "s4_bg_color", "#e4e4e4")
	img, position := attr(o, "s4_img_url", ""), attr(o, "s4_img_position", "left")
	size := attr(o, "s4_img_size", "")
	if size == "" {
		size = "32px"
	}
	if cta == "" {
		cta = "WhatsApp us"
	}
	margin, order := "0 -12px 0 8px;", "1"
	if position == "left" {
		margin, order = "0 8px 0 -12px;", "0"
	}
	rtl := ""
	if p.is("is_rtl") {
		rtl = "flex-direction:row-reverse"
	}
	chip := "display:inline-flex;" + rtl + ";justify-content:center;align-items:center;background-color:" + bg + ";color:" + text +
		";padding:0 12px;border-radius:25px;font-size:13px;line-height:32px;"
	var icon string
	if img == "" {
		svgCSS := "pointer-events:none; display: block; height:" + size + "; width:" + size + ";"
		icon = "<span style=\"margin:" + margin + ";order:" + order + ";\">" + style3SVG(size, typ, svgCSS) + "</span>"
	} else {
		icon = "<img style=\"margin:" + margin + ";order:" + order + ";height:" + size + ";width:" + size + ";border-radius:50%\" src=\"" +
			img + "\" alt=\"" + cta + "\">"
	}
	return "\n    <div class=\"ctc_chip ctc-analytics ctc_cta\" style=\"" + chip + "\">\n        " + icon + "\n        <span>" + cta +
		"</span>\n    </div>\n"
}

func (p *Plugin) scStyle5(cta string, a *Array) string {
	o := castArray(p.Option("ht_ctc_s5"))
	line1 := attr(o, "s5_line_1", "")
	color1, color2 := attr(o, "s5_line_1_color", "#000000"), attr(o, "s5_line_2_color", "#000000")
	bg, border := attr(o, "s5_background_color", "#ffffff"), attr(o, "s5_border_color", "#dddddd")
	imgHeight, imgWidth := attr(o, "s5_img_height", "70px"), attr(o, "s5_img_width", "70px")
	height, width := attr(o, "s5_content_height", "70px"), attr(o, "s5_content_width", "270px")
	position := "left"
	if EscAttr(get(a, "s5_img_position")) == "right" {
		position = "right"
	}
	imgURL := p.text("esc_url", get(a, "s5_img_url"))
	line2 := EscAttr(get(a, "s5_line_2"))
	if line2 == "" {
		line2 = attr(o, "s5_line_2", "We will respond as soon as possible")
	}
	img := imgURL
	if img == "" && o.Isset("s5_img") {
		img = p.text("esc_url", get(o, "s5_img"))
	}
	if img == "" {
		img = p.text("plugins_url", "./new/inc/assets/img/new_style8.jpg")
	}
	if line1 == "" {
		line1 = cta
	}
	imgCSS := "height: " + imgHeight + "; width: " + imgWidth + "; z-index: 999999;  "
	content := "flex-direction: column; justify-content: center; align-items: center;    " + " background-color: " + bg +
		"; border: 1px solid " + border + "; height: " + height + "; width: " + width + ";  "
	if position == "right" {
		imgCSS += "order: 1;"
		content += "margin-right: -4px;"
	} else {
		content += "margin-left: -4px;"
	}
	return "<style>" + s5Base + "\n" + s5Rest +
		"\n</style>\n    <div class=\"ht-ctc-style-5 ctc-analytics\" style=\"display: inline-block; cursor: pointer; z-index: 99999999;\" >\n        <div class=\"s5_cta ctc-analytics\" style=\"display: -ms-flexbox; display: -webkit-flex; display: flex;\"   >\n            <img class=\"s5_img ctc-analytics\" src=\"" +
		img + "\" style=\"" + imgCSS + "\" alt=\"" + cta + "\">\n            <div class=\"s5_content " + position + "\" style=\"" + content +
		"\" >\n                <span class=\"heading ctc-analytics ctc_cta\" style=\"color: " + color1 + "\">" + line1 +
		"</span>\n                <span class=\"description ctc-analytics\" style=\"color: " + color2 + "\">" + line2 +
		"</span>\n            </div>\n        </div>\n    </div>\n"
}

func (p *Plugin) scStyle6(cta string) string {
	o := castArray(p.Option("ht_ctc_s6"))
	color, hover := attr(o, "s6_txt_color", ""), attr(o, "s6_txt_color_on_hover", "")
	decoration, decorationHover := attr(o, "s6_txt_decoration", ""), attr(o, "s6_txt_decoration_on_hover", "")
	over := "this.style.color='" + p.text("esc_js", hover) + "', this.style.textDecoration='" + p.text("esc_js", decorationHover) + "'"
	out := "this.style.color='" + p.text("esc_js", color) + "', this.style.textDecoration='" + p.text("esc_js", decoration) + "'"
	return "\n    <a class=\"ctc-analytics ctc_cta\" style=\"color: " + color + "; text-decoration: " + decoration +
		";\"\n    onmouseover = \"" + over + "\" \n    onmouseout  = \"" + out + "\"\n    >\n    " + cta + "\n    </a>\n"
}

func (p *Plugin) scStyle7(typ, cta string) string {
	o := castArray(p.Option("ht_ctc_s7"))
	size, color := attr(o, "s7_icon_size", "20px"), attr(o, "s7_icon_color", "#ffffff")
	colorHover, border := attr(o, "s7_icon_color_hover", "#f4f4f4"), attr(o, "s7_border_size", "12px")
	borderColor, borderHover := attr(o, "s7_border_color", "#25D366"), attr(o, "s7_border_color_hover", "#25d366")
	radius, kind := attr(o, "s7_border_radius", "50%"), attr(o, "cta_type", "hover")
	text, bg := attr(o, "cta_textcolor", ""), attr(o, "cta_bgcolor", "#ffffff")
	font := attr(o, "cta_font_size", "")
	if font != "" {
		font = "font-size: " + font + ";"
	}
	icon := "display:inline-flex; font-size: " + size + "; color: " + color + "; padding: " + border + "; background-color: " +
		borderColor + "; border-radius: " + radius + ";"
	ctaCSS := "padding: 0px 16px; " + font + " color: " + text + "; background-color: " + bg + "; border-radius:10px; margin:0 10px; "
	class, title := "ht-ctc-cta ", ""
	switch kind {
	case "hover":
		ctaCSS += " display: none; order: 1; "
		class += " ht-ctc-cta-hover "
		title = `title="` + cta + `"`
	case "show":
		ctaCSS += "order: 1; "
	case "hide":
		ctaCSS += " display: none; "
		title = `title="` + cta + `"`
	}
	svgCSS := "pointer-events:none; display:block; height:" + size + "; width:" + size + ";"
	return "<style id=\"ht-ctc-sc-s7\">.ht-ctc-sc.sc-style-7:hover .ctc_s_7_icon_padding{background-color:" + borderHover +
		" !important;}.ht-ctc-sc.sc-style-7:hover svg g path{fill:" + colorHover + " !important;}</style>\n    <div " + title +
		" class=\"ctc_s_7 ctc-analytics\" style=\"display:inline-flex;justify-content:center;align-items:center;\">\n        <p class=\"ctc_s_7_cta ctc-analytics ctc_cta " +
		class + "\" style=\"" + ctaCSS + "\">" + cta + "</p>\n        <div class=\"ctc_s_7_icon_padding ctc-analytics \" style=\"" + icon +
		"\">\n            " + singleColor(color, size, typ, svgCSS) + "\n        </div>\n    </div>\n"
}

func (p *Plugin) scStyle71(typ, cta string) string {
	o := castArray(p.Option("ht_ctc_s7_1"))
	size, color := attr(o, "s7_icon_size", "20px"), attr(o, "s7_icon_color", "#ffffff")
	colorHover := attr(o, "s7_icon_color_hover", "#f4f4f4")
	bg, bgHover := attr(o, "s7_bgcolor", "#25D366"), attr(o, "s7_bgcolor_hover", "#00d34d")
	font := attr(o, "cta_font_size", "")
	if font != "" {
		font = "font-size: " + font + "; "
	}
	box := "display:inline-flex;justify-content:center;align-items:center;padding:5px 25px; background-color:" + bg + ";border-radius:25px;"
	ctaCSS := font + "padding: 1px 16px; color: " + color + "; border-radius:10px; margin:0 10px; order: 1; "
	svgCSS := "pointer-events:none; display:block; height:" + size + "; width:" + size + ";"
	return "<style id=\"ht-ctc-sc-s7_1\">.ht-ctc-sc.sc-style-7_1:hover .ctc_s_7_1{background-color:" + bgHover +
		" !important;}.ht-ctc-sc.sc-style-7_1:hover .ctc_s_7_1_cta{color:" + colorHover +
		" !important;}.ht-ctc-sc.sc-style-7_1:hover svg g path{fill:" + colorHover + " !important;}</style>\n    <div class=\"ctc_s_7_1 ctc-analytics\" style=\"" +
		box + "\">\n        <p class=\"ctc_s_7_1_cta ctc-analytics ctc_cta ht-ctc-cta \" style=\"" + ctaCSS + "\">" + cta +
		"</p>\n        <div class=\"ctc_s_7_icon_padding ctc-analytics \" style=\"display:inline-flex; \">\n            " +
		singleColor(color, size, typ, svgCSS) + "\n        </div>\n    </div>\n"
}

func (p *Plugin) scStyle8(typ, cta string, a *Array) string {
	o := castArray(p.Option("ht_ctc_s8"))
	iconColor := attr(o, "s8_icon_color", "#ffffff")
	text, textHover := attr(o, "s8_txt_color", "#ffffff"), attr(o, "s8_txt_color_on_hover", "#ffffff")
	bg, bgHover := attr(o, "s8_bg_color", "#26a69a"), attr(o, "s8_bg_color_on_hover", "#26a69a")
	button := attr(o, "s8_btn_size", "btn")
	iconSize := "17px"
	if v, ok := o.Get("s8_icon_size"); ok && v.K != Null && !(v.K == String && v.S == "") {
		iconSize = EscAttr(v.String())
	}
	textSize := attr(o, "s8_text_size", "16px")
	if textSize != "" {
		textSize = "font-size: " + textSize + ";"
	}
	position := attr(o, "s8_icon_position", "left")
	width := ""
	if w := EscAttr(get(a, "s8_width")); w != "" {
		width = "width: " + w + ";"
	}
	if pos := EscAttr(get(a, "s8_icon_position")); pos != "" {
		position = pos
	}
	height := "36px"
	if button == "btn-large" {
		height = "54px"
	}
	iconCSS := "order:0;margin-right: 15px;"
	if position == "right" {
		iconCSS = "order:1;margin-left: 15px;"
	}
	span := "display: flex;padding: 0 2rem;letter-spacing: .5px;transition: .2s ease-out;text-align: center;justify-content: center;align-items: center;border-radius:2px;height:" +
		height + ";line-height:" + height + ";vertical-align:middle;box-shadow:0 2px 2px 0 rgba(0,0,0,.14), 0 1px 5px 0 rgba(0,0,0,.12), 0 3px 1px -2px rgba(0,0,0,.2);box-sizing:inherit;background-color:" +
		bg + ";"
	icon := ""
	if position != "hide" {
		icon = singleColor(iconColor, iconSize, typ, "display:block;")
	}
	return "<style>.ht-ctc-sc .ht-ctc-style-8 .s_8 svg{" + iconCSS + "}.ht-ctc-sc:hover svg g path{fill:" + textHover +
		" !important;}.ht-ctc-sc:hover .ht-ctc-s8-text{color:" + textHover +
		" !important;}.ht-ctc-sc:hover .ht-ctc-style-8 .s_8{box-shadow: 0 3px 3px 0 rgba(7,6,6,.14), 0 1px 7px 0 rgba(0,0,0,.12), 0 3px 1px -1px rgba(0,0,0,.2) !important; transition: .2s ease-out !important; background-color:" +
		bgHover + " !important; }</style>\n  <div class=\"ht-ctc-style-8 ctc-analytics\" style=\"display: inline-block; " + width +
		" \" >\n    <span class=\"s_8 waves-effect waves-light ctc-analytics\" style=\"" + span + " \">\n      " + icon +
		"\n      <span class=\"ht-ctc-s8-text s8_span ctc-analytics ctc_cta\" style=\"color:" + text + "; " + textSize +
		" \">\n        " + cta + "\n      </span>\n    </span>\n  </div>\n"
}

func (p *Plugin) scStyle99(cta string, mobile bool) string {
	o := castArray(p.Option("ht_ctc_s99"))
	height, width, own, def := attr(o, "s99_desktop_img_height", "50px"), attr(o, "s99_desktop_img_width", ""), "s99_dekstop_img_url", "height: 50px; "
	if mobile {
		height, width, own, def = attr(o, "s99_mobile_img_height", "50px"), attr(o, "s99_mobile_img_width", ""), "s99_mobile_img_url", "height: 40px; "
	}
	css := def
	if height != "" {
		css = "height: " + height + "; "
	}
	if width != "" {
		css += "width: " + width + "; "
	}
	img := ""
	if o.Isset(own) {
		img = p.text("esc_url", get(o, own))
	}
	if img == "" {
		img = p.text("plugins_url", "./new/inc/assets/img/whatsapp-logo.svg")
	}
	return "\n    <img class=\"own-img ctc-analytics ctc_cta\" title=\"" + cta + "\" id=\"style-99\" src=\"" + img + "\" style=\"" + css +
		"\" alt=\"" + cta + "\">\n"
}
