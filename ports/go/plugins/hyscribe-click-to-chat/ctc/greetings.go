// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"strings"
	"unicode/utf8"
)

// greetings is $ht_ctc_greetings.
type greetings struct {
	template, header, main, bottom, cta, isOptIn, optIn string
}

func greetingsOf(a *Array) greetings {
	return greetings{template: get(a, "greetings_template"), header: get(a, "header_content"), main: get(a, "main_content"),
		bottom: get(a, "bottom_content"), cta: get(a, "call_to_action"), isOptIn: get(a, "is_opt_in"), optIn: get(a, "opt_in")}
}

func (g greetings) array() Value {
	a := NewArray()
	for _, kv := range [][2]string{{"greetings_template", g.template}, {"header_content", g.header}, {"main_content", g.main},
		{"bottom_content", g.bottom}, {"call_to_action", g.cta}, {"is_opt_in", g.isOptIn}, {"opt_in", g.optIn}} {
		a.Set(kv[0], Str(kv[1]))
	}
	return ArrV(a)
}

// translated is the WPML filter of a greetings string.
func (p *Plugin) translated(v, name string) string {
	return p.H.Filter("wpml_translate_single_string", Str(v), Str("Click to Chat for WhatsApp"), Str(name)).String()
}

// Greetings is HT_CTC_Chat_Greetings::greetings_dialog(), printed on
// ht_ctc_ah_in_fixed_position.
func (p *Plugin) Greetings() string {
	options := castArray(p.Option("ht_ctc_greetings_options"))
	chat := castArray(p.Option("ht_ctc_chat_options"))
	settings := castArray(p.Option("ht_ctc_greetings_settings"))
	g := greetings{template: attr(options, "greetings_template", ""), header: attr(options, "header_content", ""),
		main: attr(options, "main_content", ""), bottom: attr(options, "bottom_content", ""),
		cta: attr(options, "call_to_action", ""), isOptIn: attr(settings, "is_opt_in", ""), optIn: attr(settings, "opt_in", "")}
	if g.cta == "" {
		g.cta = "WhatsApp"
	}
	g.header = p.translated(g.header, "greetings_header_content")
	g.main = p.translated(g.main, "greetings_main_content")
	g.bottom = p.translated(g.bottom, "greetings_bottom_content")
	g.cta = p.translated(g.cta, "greetings_call_to_action")
	g.optIn = p.translated(g.optIn, "greetings_opt_in")
	position, size := attr(settings, "g_position", "next"), attr(settings, "g_size", "m")
	g = greetingsOf(castArray(p.H.Filter("ht_ctc_fh_greetings_start", g.array())))
	pg := p.pageOf(true)
	side2, mobileSide2 := attr(chat, "side_2", "right"), attr(chat, "mobile_side_2", "right")
	side1 := attr(chat, "side_1", "bottom")
	rtl := p.is("is_rtl")
	closeSide := "right"
	if rtl {
		closeSide = "left"
	}
	closeCSS := "position:absolute; top:0; " + closeSide + ":0; cursor:pointer; padding:5px; margin:4px; border-radius:50%; background-color: unset !important; z-index: 9999; line-height: 1;"
	boxClasses := ""
	if !chat.Isset("same_settings") && side2 != mobileSide2 && position != "modal" {
		if mobileSide2 == "left" {
			boxClasses += " ctc_m_p_left "
		} else {
			boxClasses += " ctc_m_p_right "
		}
	}
	g.template = sanitizeFileName(g.template)
	if g.main != "" && g.template != "" && g.template != "no" {
		g.main = p.renderShortcodes(g.main)
	}
	g = greetingsOf(castArray(p.H.Filter("ht_ctc_fh_greetings", g.array())))
	if g.template == "" || g.template == "no" {
		return ""
	}
	site := p.blogName()
	content := func(s string) string {
		return strReplace(p.text("wp_kses_post", Decode(s, false)), "{url}", pg.url, "{title}", pg.title, "{site}", site)
	}
	if g.header != "" {
		g.header = content(g.header)
	}
	if g.main != "" {
		g.main = content(g.main)
	}
	if g.bottom != "" {
		g.bottom = content(g.bottom)
	}
	if g.isOptIn != "" && g.optIn != "" {
		g.optIn = content(g.optIn)
	}
	shadow := "0px 1px 9px 0px rgba(0,0,0,.14)"
	if g.template == "greetings-2" {
		shadow = "0px 0px 5px 1px rgba(0,0,0,.14)"
	}
	minWidth, fullWidth := "300px", ""
	switch size {
	case "m":
		minWidth, fullWidth = "330px", "ctc_m_full_width"
	case "l":
		minWidth, fullWidth = "360px", "ctc_m_full_width"
	}
	layoutBG := "background-color: #ffffff;"
	if g.template == "greetings-1" || g.template == "greetings-2" {
		layoutBG = ""
	}
	var gPosition, boxCSS, layoutCSS string
	if position == "modal" {
		gPosition, fullWidth = "ctc_greetings_modal", ""
		boxCSS = "position: fixed; top: 50%; left: 50%; transform: translate(-50%, -50%); max-height: 90vh;"
		layoutCSS = "overflow-y:auto; " + layoutBG + " "
		shadow = "0 8px 32px rgba(0, 0, 0, 0.3)"
	} else {
		gPosition = "ctc_greetings_next"
		boxCSS = "position: absolute; " + side2 + ": 0px;"
		layoutCSS = "max-height: 84vh; overflow-y:auto; " + layoutBG + " "
		if side1 == "top" {
			boxCSS += "top: 100%; bottom: auto; margin-top: 70px;"
		} else {
			boxCSS += "bottom: 0px;"
		}
	}
	var body string
	switch g.template {
	case "greetings-1":
		body = p.greetings1(g, attr(settings, "g_size", "s"), rtl)
	case "greetings-2":
		body = p.greetings2(g)
	default:
		return ""
	}
	boxClasses += " template-" + g.template
	out := ""
	if rtl {
		out = "\t\t\t\t<style id=\"ht_ctc_rtl\">.g_header_badge_online {left: 0;right: unset;}</style>\n\t\t\t\t\t"
	}
	return out + "\t\t\t<div style=\"position: relative; bottom: 18px; cursor: auto; z-index:9;\" class=\"ht_ctc_greetings " +
		EscAttr(fullWidth) + "\">\n\n\t\t\t\t<div class=\"ht_ctc_chat_greetings_box " + EscAttr(boxClasses) + "  " + EscAttr(gPosition) +
		"\" style=\"display: none; " + EscAttr(boxCSS) + " min-width: " + EscAttr(minWidth) +
		"; max-width: 420px; \">\n\n\t\t\t\t\t<div class=\"ht_ctc_chat_greetings_box_layout\" style=\"" + EscAttr(layoutCSS) +
		"  box-shadow: " + EscAttr(shadow) + "; border-radius:8px;\">\n\n\t\t\t\t\t\t<span style=\"" + EscAttr(closeCSS) +
		"\" class=\"ctc_greetings_close_btn\">\n\t\t\t\t\t\t\t<svg style=\"color:lightgray; background-color: unset !important; border-radius:50%;\" xmlns=\"http://www.w3.org/2000/svg\" width=\"18\" height=\"18\" fill=\"currentColor\" class=\"bi bi-x\" viewBox=\"0 0 16 16\">\n\t\t\t\t\t\t\t\t<path d=\"M4.646 4.646a.5.5 0 0 1 .708 0L8 7.293l2.646-2.647a.5.5 0 0 1 .708.708L8.707 8l2.647 2.646a.5.5 0 0 1-.708.708L8 8.707l-2.646 2.647a.5.5 0 0 1-.708-.708L7.293 8 4.646 5.354a.5.5 0 0 1 0-.708z\"/>\n\t\t\t\t\t\t\t</svg>\n\t\t\t\t\t\t</span>\n\n\t\t\t\t\t\t<div class=\"ctc_greetings_template\">\n\t\t\t\t\t\t\t" +
		body + "\t\t\t\t\t\t</div>\n\t\t\t\t\t</div>\n\t\t\t\t</div>\n\t\t\t</div>\n\t\t\t\t"
}

// renderShortcodes is the dialog's render_shortcodes(). The host does not
// serve do_shortcode(), so the shortcodes stay as written; the rest is
// filtered and encoded again as PHP does it.
func (p *Plugin) renderShortcodes(content string) string {
	if !strings.Contains(content, "[") || !strings.Contains(content, "]") {
		return content
	}
	return specialcharsCompat(p.text("wp_kses_post", Decode(content, false)))
}

// specialcharsCompat is htmlspecialchars( $s, ENT_COMPAT | ENT_SUBSTITUTE ).
func specialcharsCompat(s string) string {
	var b strings.Builder
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		switch {
		case r == utf8.RuneError && size <= 1:
			b.WriteString("\uFFFD")
		case r == '&':
			b.WriteString("&amp;")
		case r == '"':
			b.WriteString("&quot;")
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		default:
			b.WriteString(s[:size])
		}
		s = s[size:]
	}
	return b.String()
}

// linkTag is the element the dialog's call to action is wrapped in, and
// its opening and closing tags.
func (p *Plugin) linkTag(g greetings, ctaStyle string) (string, string) {
	tag := ""
	if os := p.stored("ht_ctc_othersettings"); os != nil {
		if v, ok := os.Get("chat_wrapper_tag"); ok && v.K == String && (v.S == "a" || v.S == "button") {
			tag = v.S
		}
	}
	if ctaStyle == "1" {
		tag = ""
	}
	aria := g.cta
	if aria == "" {
		aria = "WhatsApp"
	}
	reset := "display:block;text-decoration:none;color:inherit;cursor:pointer;"
	switch tag {
	case "button":
		reset = "display:block;width:100%;margin:0;padding:0;border:0;background:none;color:inherit;font:inherit;line-height:inherit;text-align:inherit;letter-spacing:inherit;min-width:0;box-shadow:none;-webkit-appearance:none;appearance:none;cursor:pointer;"
		return "\t<button type=\"button\" class=\"ht_ctc_chat_greetings_box_link ctc-analytics\" aria-label=\"" + EscAttr(aria) +
			"\" style=\"" + EscAttr(reset) + "\">\n\t", "\t</button>\n\t"
	case "a":
		return "\t<a class=\"ht_ctc_chat_greetings_box_link ctc-analytics\" aria-label=\"" + EscAttr(aria) +
			"\" style=\"" + EscAttr(reset) + "\">\n\t", "\t</a>\n\t"
	}
	return "\t<div class=\"ht_ctc_chat_greetings_box_link ctc-analytics\">\n\t", "\t</div>\n\t"
}

// sendButton is the dialog's call to action with its opt-in.
func (p *Plugin) sendButton(g greetings, css, ctaStyle string) string {
	out := "\n<div class=\"ctc_g_sentbutton\" style=\"" + EscAttr(css) + "\">\n\t"
	if g.isOptIn != "" {
		out += p.optIn(g)
	}
	open, end := p.linkTag(g, ctaStyle)
	out += "\t\t" + open + "\t"
	switch ctaStyle {
	case "1":
		out += p.gCTA1(g)
	case "7_1":
		out += p.gCTA71(g)
	}
	return out + "\t" + end + "</div>\n\n"
}

// bottom is the dialog's bottom content.
func (p *Plugin) bottom(g greetings, css string) string {
	if g.bottom == "" {
		return ""
	}
	return "<div class=\"ctc_g_bottom\" style=\"" + EscAttr(css) + "\">\n\t" + p.autopPost(g.bottom) + "</div>\n\t"
}

// autopPost is wp_kses_post( wpautop( $s ) ); the kses pass is the host's.
func (p *Plugin) autopPost(s string) string { return p.text("wp_kses_post", Wpautop(s)) }

func (p *Plugin) greetings1(g greetings, size string, rtl bool) string {
	o := castArray(p.H.Filter("ht_ctc_fh_g1_options", p.Option("ht_ctc_greetings_1")))
	options := castArray(p.Option("ht_ctc_greetings_options"))
	headerCSS := "display: flex; align-items: center; padding: 12px 25px 12px 25px;"
	mainCSS, boxCSS := "", "margin: 8px 5px;"
	send := "text-align:center; padding: 11px 25px 9px 25px; cursor:pointer;background-color:#ffffff;"
	bottomCSS := "padding: 2px 25px 2px 25px; text-align:center; font-size:12px;background-color:#ffffff;"
	headerBG := attr(o, "header_bg_color", "")
	if headerBG == "" {
		headerBG = "#ffffff"
	}
	mainBG := attr(o, "main_bg_color", "")
	if mainBG == "" {
		mainBG = "#ffffff"
	}
	boxBG := attr(o, "message_box_bg_color", "")
	bgImage := o.Isset("main_bg_image")
	headerCSS += "background-color:" + headerBG + ";"
	mainCSS += "background-color:" + mainBG + ";"
	paddingBottom, minus := "40px", "20px"
	if bgImage {
		paddingBottom = "72px"
	}
	switch size {
	case "s":
		minus = "15px"
	case "m":
		paddingBottom, minus = "98px", "30px"
	case "l":
		paddingBottom, minus = "108px", "40px"
	}
	imageCSS := "border-radius:50%;height:50px; width:50px;"
	if rtl {
		mainCSS += "padding: 18px 18px " + paddingBottom + " 24px;"
		imageCSS += "margin-left:9px;"
	} else {
		mainCSS += "padding: 18px 24px " + paddingBottom + " 18px;"
		imageCSS += "margin-right:9px;"
	}
	if boxBG != "" {
		boxCSS += "padding:6px 8px 8px 9px;background-color:" + boxBG + ";"
	}
	ctaStyle := "7_1"
	if o.Isset("cta_style") {
		ctaStyle = sanitizeFileName(get(o, "cta_style"))
	}
	image := attr(options, "g_header_image", "")
	if image != "" {
		headerCSS += "line-height:1.1;"
	} else {
		headerCSS += "line-height:1.3;"
	}
	out := "<style>\n"
	if bgImage {
		out += ".ctc_g_content_for_bg_image:before {\n\tcontent: \"\";\n\tposition: absolute;\n\ttop: 0;\n\tleft: 0;\n\twidth: 100%;\n\theight: 100%;\n\tbackground: url('" +
			p.text("esc_url", p.text("plugins_url", "./new/inc/assets/img/wa_bg.png")) + "');\n\topacity: 0.07;\n}\n\t"
	}
	if boxBG != "" {
		out += ":root {\n\t--ctc_g_message_box_bg_color: " + EscAttr(boxBG) +
			";\n}\n.template-greetings-1 .ctc_g_message_box {\n\tposition: relative;\n\tmax-width: calc(100% - " + EscAttr(minus) +
			");\n\tbackground-color: var(--ctc_g_message_box_bg_color);\n}\n.template-greetings-1 .ctc_g_message_box {\n\tbox-shadow: 0 1px 0.5px 0 rgba(0,0,0,.14);\n}\n.template-greetings-1 .ctc_g_message_box:before {\n\tcontent: \"\";\n\tposition: absolute;\n\ttop: 0px;\n\theight: 18px;\n\twidth: 9px;\n\tbackground-color: var(--ctc_g_message_box_bg_color);\n}\n\t"
		if rtl {
			out += ".ctc_g_message_box {\n\tborder-radius: 7px 0px 7px 7px;\n}\n.ctc_g_message_box:before {\n\tleft: 100%;\n\tclip-path: polygon(0% 0%, 0% 50%, 100% 0%);\n\t-webkit-clip-path: polygon(0% 0%, 0% 50%, 100% 0%);\n}\n\t\t"
		} else {
			out += ".ctc_g_message_box {\n\tborder-radius: 0px 7px 7px 7px;\n}\n.ctc_g_message_box:before {\n\tright: 99.7%;\n\tclip-path: polygon(0% 0%, 100% 0%, 100% 50%);\n\t-webkit-clip-path: polygon(0% 0%, 100% 0%, 100% 50%);\n}\n\t\t"
		}
	}
	out += "</style>\n"
	if g.header != "" {
		out += "\t<div class=\"ctc_g_heading\" style=\"" + EscAttr(headerCSS) + "\">\n\t\t"
		if image != "" {
			out += "\t\t\t<div class=\"greetings_header_image\" style=\"" + EscAttr(imageCSS) + "\">\n\t\t\t\t" +
				"\t\t\t\t<img style=\"display:inline-block; border-radius:50%; height:50px; width:50px;\" src=\"" +
				p.text("esc_url", image) + "\" alt=\"" + EscAttr(filename(image)) + "\">\n\t\t\t\t"
			if options.Isset("g_header_online_status") {
				status := attr(options, "g_header_online_status_color", "")
				if status == "" {
					status = "#06e376"
				}
				out += "\t\t\t\t\t<span class=\"for_greetings_header_image_badge\" style=\"display:none; border: 2px solid " +
					EscAttr(headerBG) + "; background-color: " + EscAttr(status) + ";\"></span>\n\t\t\t\t\t"
			}
			out += "\t\t\t</div>\n\t\t\t"
		}
		out += "\t\t<div class=\"ctc_g_header_content\">\n\t\t\t" + p.autopPost(g.header) + "\t\t</div>\n\t</div>\n\t"
	}
	out += "\n"
	if g.main != "" {
		if bgImage {
			out += "\t\t<div class=\"ctc_g_content\" style=\"" + EscAttr(mainCSS) +
				" position:relative;\">\n\t\t\t<div class=\"ctc_g_content_for_bg_image\">\n\t\t\t\t<div class=\"ctc_g_message_box ctc_g_message_box_width\" style=\"" +
				EscAttr(boxCSS) + "\">" + p.autopPost(g.main) + "</div>\n\t\t\t</div>\n\t\t</div>\n\t\t"
		} else {
			out += "\t\t<div class=\"ctc_g_content\" style=\"" + EscAttr(mainCSS) +
				"\">\n\t\t\t<div class=\"ctc_g_message_box ctc_g_message_box_width\" style=\"" + EscAttr(boxCSS) + "\">" +
				p.autopPost(g.main) + "</div>\n\t\t</div>\n\t\t"
		}
	}
	return out + p.sendButton(g, send, ctaStyle) + p.bottom(g, bottomCSS)
}

func (p *Plugin) greetings2(g greetings) string {
	o := castArray(p.H.Filter("ht_ctc_fh_g2_options", p.Option("ht_ctc_greetings_2")))
	bg := attr(o, "bg_color", "")
	if bg == "" {
		bg = "#ffffff"
	}
	mainCSS := "padding: 18px 20px 15px 20px;background-color:" + bg + ";"
	send := "text-align:center; padding: 11px 20px 9px 20px; cursor:pointer;background-color:" + bg + ";"
	bottomCSS := "padding: 2px 20px 2px 20px;text-align:center; font-size:12px;background-color:" + bg + ";"
	return "\n<div class=\"ctc_g_content\" style=\"" + EscAttr(mainCSS) + "\">\n\t<div class=\"ctc_g_message_box\" style=\"\">" +
		p.autopPost(g.main) + "</div>\n</div>\n" + p.sendButton(g, send, "1") + p.bottom(g, bottomCSS)
}

// optIn is greetings_styles/opt-in.php.
func (p *Plugin) optIn(g greetings) string {
	out := "<div class=\"ctc_opt_in\" style=\"display:none; text-align:center;\">\n\t<div class=\"ctc_opt\" style=\"display:inline-flex;justify-content:center;align-items:center;padding:0 4px;\">\n\t\t<input type=\"checkbox\" name=\"\" id=\"ctc_opt\" style=\"margin: 0 5px;\">\n\t\t"
	if g.optIn != "" && g.optIn != "0" {
		out += "\t\t\t<label for=\"ctc_opt\">" + p.text("wp_kses_post", g.optIn) + "</label>\n\t\t"
	}
	return out + "\t</div>\n</div>\n"
}

// gCTA1 is greetings_styles/g-cta-1.php.
func (p *Plugin) gCTA1(g greetings) string {
	o := castArray(p.Option("ht_ctc_s1"))
	css := "padding:9px;width:100%;cursor:pointer; display:flex; align-items:center; justify-content:center;"
	if c := attr(o, "s1_text_color", ""); c != "" {
		css += "color:" + c + ";"
	}
	if c := attr(o, "s1_bg_color", ""); c != "" {
		css += "background-color:" + c + ";"
	}
	color, size := attr(o, "s1_icon_color", ""), attr(o, "s1_icon_size", "")
	if size == "" {
		size = "15"
	}
	if color == "" {
		color = "#ffffff"
	}
	out := "<button \n" + `style="` + EscAttr(css) + `"` + "class=\"ctc-analytics g_s1_cta_btn ctc_cta\">\n"
	if attr(o, "s1_add_icon", "") != "" {
		out += singleColor(color, size, "greetings_chat", "margin-right:6px;")
	}
	return out + EscHTML(g.cta) + "</button>\n"
}

// gCTA71 is greetings_styles/g-cta-7_1.php.
func (p *Plugin) gCTA71(g greetings) string {
	o := castArray(p.H.Filter("ht_ctc_fh_s7_1_options", p.Option("ht_ctc_s7_1")))
	size, color := attr(o, "s7_icon_size", ""), attr(o, "s7_icon_color", "")
	colorHover, bg, bgHover := attr(o, "s7_icon_color_hover", ""), attr(o, "s7_bgcolor", ""), attr(o, "s7_bgcolor_hover", "")
	font := attr(o, "cta_font_size", "")
	if font != "" {
		font = "font-size: " + font
	}
	rtl := ""
	if p.is("is_rtl") {
		rtl = "flex-direction:row-reverse;"
	}
	box := "display:flex;justify-content:center;align-items:center;" + rtl + " " +
		"padding:5px; background-color:" + bg + ";border-radius:25px; cursor: pointer;"
	cta := font + "; padding:1px 0px; color:" + color + "; border-radius:10px; margin:0 10px; order:1; "
	hover := ".ht-ctc .g_ctc_s_7_1:hover{background-color:" + bgHover + " !important;}.ht-ctc .g_ctc_s_7_1:hover .g_ctc_s_7_1_cta{color:" +
		colorHover + " !important;}.ht-ctc .g_ctc_s_7_1:hover svg g path{fill:" + colorHover + " !important;}"
	svgCSS := "pointer-events:none; display:block; height:" + size + "; width:" + size + ";"
	return "<style id=\"ht-ctc-s7_1\">\n" + EscHTML(hover) + "</style>\n\n<div class=\"g_ctc_s_7_1 ctc-analytics\" style=\"" +
		EscAttr(box) + "\">\n\t<p class=\"g_ctc_s_7_1_cta ctc-analytics ctc_cta ht-ctc-cta \" style=\"" + EscAttr(cta) + "\">" +
		EscHTML(g.cta) + "</p>\n\t<div class=\"g_ctc_s_7_icon_padding ctc-analytics \" style=\"\">\n\t\t" +
		singleColor(color, size, "greetings_chat", svgCSS) + "\t</div>\n</div>\n"
}
