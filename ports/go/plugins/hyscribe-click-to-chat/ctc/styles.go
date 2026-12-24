// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"path"
	"strings"
)

// scope is what a style file reads of the function that includes it.
type scope struct {
	typ string // $type: chat, group or share
	// cta is $call_to_action, which styles 1 and 4 fill when it is empty.
	cta   *string
	side2 string // $side_2
	// sameSide and mobileSide are the chat's $is_same_side and
	// $mobile_side, "" where the including function has none.
	sameSide, mobileSide string
	mobile               bool // $is_mobile
}

// styleNames are the style files of new/inc/styles, by the name
// sanitize_file_name() leaves of the option.
var styleNames = map[string]bool{"1": true, "2": true, "3": true, "3_1": true, "4": true, "5": true,
	"6": true, "7": true, "7_1": true, "8": true, "99": true}

// styleOptions is a style's options, HT_CTC_Utils::get_option() through
// its ht_ctc_fh_sN_options filter.
func (p *Plugin) styleOptions(n string) *Array {
	return castArray(p.H.Filter("ht_ctc_fh_s"+n+"_options", p.Option("ht_ctc_s"+n)))
}

// rtlCSS is the flex direction a right to left site reverses.
func (p *Plugin) rtlCSS() string {
	if p.is("is_rtl") {
		return "flex-direction:row-reverse;"
	}
	return ""
}

// order is a call to action's order: before the icon on the right.
func (s *scope) order() string {
	if s.side2 == "right" {
		return "0"
	}
	return "1"
}

// mobileOrder is the class that orders the call to action where the chat
// sits on another side on mobile.
func (s *scope) mobileOrder() string {
	if s.sameSide != "no" || s.mobileSide == "" {
		return ""
	}
	if s.mobileSide == "left" {
		return " ctc_m_cta_order_1 "
	}
	return " ctc_m_cta_order_0 "
}

// titled is a style's title attribute, printed where the call to action
// is hidden.
func titled(title string) string {
	if title == "" {
		return ""
	}
	return `title="` + EscAttr(title) + `"`
}

// ctaKind is the call to action's css and class for its type (hover,
// show or hide), and the title a hidden one leaves.
func ctaKind(kind, order, css, class, cta string) (string, string, string) {
	switch kind {
	case "hover":
		return css + " display: none; order: " + order + "; ", class + " ht-ctc-cta-hover ", ""
	case "show":
		return css + "order: " + order + "; ", class, ""
	case "hide":
		return css + " display: none; ", class, cta
	}
	return css, class, ""
}

// prefixed is "$prefix $value" for a value that is set, "" otherwise.
func prefixed(prefix, value string) string {
	if value == "" {
		return ""
	}
	return prefix + value
}

// Style is the markup of new/inc/styles/style-<n>.php in the scope of the
// function that includes it.
func (p *Plugin) Style(n string, s *scope) string {
	switch n {
	case "1":
		return p.style1(s)
	case "2":
		return p.style23(s, "2")
	case "3":
		return p.style23(s, "3")
	case "3_1":
		return p.style31(s)
	case "4":
		return p.style4(s)
	case "5":
		return p.style5(s)
	case "6":
		return p.style6(s)
	case "7":
		return p.style7(s)
	case "7_1":
		return p.style71(s)
	case "8":
		return p.style8(s)
	}
	return p.style99(s)
}

func (p *Plugin) style1(s *scope) string {
	o := p.styleOptions("1")
	css := "cursor:pointer; display:flex; align-items:center; justify-content:center;"
	css += prefixed("color:", attr(o, "s1_text_color", "")) + semi(attr(o, "s1_text_color", ""))
	css += prefixed("background-color:", attr(o, "s1_bg_color", "")) + semi(attr(o, "s1_bg_color", ""))
	addIcon := attr(o, "s1_add_icon", "")
	color, size := attr(o, "s1_icon_color", ""), attr(o, "s1_icon_size", "")
	if size == "" {
		size = "15"
	}
	if color == "" {
		color = "#ffffff"
	}
	if *s.cta == "" {
		*s.cta = "WhatsApp us"
	}
	out := ""
	if o.Isset("s1_m_fullwidth") {
		out += `<style id="ht-ctc-s1">` + EscHTML("@media(max-width:1201px){.ht-ctc.style-1{left:unset !important;right:0px !important;}.ht-ctc.style-1,.ht-ctc .s1_btn{width:100%;}}") + "</style>\n\t"
	}
	icon := ""
	if addIcon != "" {
		icon = singleColor(color, size, s.typ, "margin-right:6px;")
	}
	return out + "\n<button \n" + `style="` + EscAttr(css) + `"` + "class=\"ctc-analytics s1_btn ctc_s_1\">\n\t" + icon +
		"\t<span class=\"ctc_cta\">" + EscHTML(*s.cta) + "</span>\n</button>\n\n"
}

// semi closes a css declaration that was added.
func semi(value string) string {
	if value == "" {
		return ""
	}
	return ";"
}

// ctaColors is the call to action's colour declarations of styles 2, 3
// and 3_1, each left empty where its option is.
func ctaColors(o *Array) string {
	text := prefixed("color: ", attr(o, "cta_textcolor", ""))
	bg := prefixed("background-color: ", attr(o, "cta_bgcolor", "#ffffff"))
	size := prefixed("font-size: ", attr(o, "cta_font_size", ""))
	return "padding: 0px 16px; line-height: 1.6; " + size + "; " + bg + "; " + text + "; border-radius:10px; margin:0 10px; "
}

func (p *Plugin) style23(s *scope, n string) string {
	o := p.styleOptions(n)
	size := attr(o, "s"+n+"_img_size", "")
	if size == "" {
		size = "50px"
	}
	rtl := p.rtlCSS()
	css := "display: flex; justify-content: center; align-items: center; " + rtl + " "
	if n == "3" {
		css = "display:flex;justify-content:center;align-items:center;" + rtl + " "
	}
	ctaCSS, class, title := ctaKind(attr(o, "cta_type", "hover"), s.order(), ctaColors(o), "ht-ctc-cta ", *s.cta)
	class += s.mobileOrder()
	svgCSS := "pointer-events:none; display:block; height:" + size + "; width:" + size + ";"
	open, svg := `" class="ctc-analytics ctc_s_2">`, style2SVG(size, s.typ, svgCSS)
	if n == "3" {
		open, svg = `" class="ctc_s_3 ctc_nb" data-nb_top="-5px" data-nb_right="-5px">`, style3SVG(size, s.typ, svgCSS)
	}
	return "<div " + titled(title) + ` style="` + EscAttr(css) + open + "\n\t" + `<p class="ctc-analytics ctc_cta ctc_cta_stick ` +
		EscAttr(class) + `" style="` + EscAttr(ctaCSS) + `">` + EscHTML(*s.cta) + "</p>\n\t" + svg + "</div>\n"
}

func (p *Plugin) style31(s *scope) string {
	o := p.styleOptions("3_1")
	size := attr(o, "s3_img_size", "")
	if size == "" {
		size = "40px"
	}
	ctaCSS, class, title := ctaKind(attr(o, "cta_type", "hover"), s.order(), ctaColors(o), "ht-ctc-cta ", *s.cta)
	svgCSS := "pointer-events:none; display:block; height:" + size + "; width:" + size + ";"
	css := "display:flex;justify-content:center;align-items:center;" + p.rtlCSS() + " "
	padding := attr(o, "s3_padding", "")
	bg, bgHover := attr(o, "s3_bg_color", "#25D366"), attr(o, "s3_bg_color_hover", "#25D366")
	shadow, shadowHover := "", ""
	if o.Isset("s3_box_shadow") {
		shadow = "box-shadow: 0px 0px 11px rgba(0,0,0,.5);"
	}
	extend := "background-color: " + bg + "; padding: " + padding + "; border-radius: 50%; " + shadow
	if o.Isset("s3_box_shadow_hover") {
		shadowHover = "box-shadow:0px 0px 11px rgba(0,0,0,.5);"
	}
	hover := "background-color:" + bgHover + " !important;" + shadowHover
	class += s.mobileOrder()
	return "<style id=\"ht-ctc-s3\">\n.ht-ctc .ctc_s_3_1:hover svg stop{stop-color:" + EscAttr(bgHover) +
		";}.ht-ctc .ctc_s_3_1:hover .ht_ctc_padding,.ht-ctc .ctc_s_3_1:hover .ctc_cta_stick{" + EscAttr(hover) +
		"}\n</style>\n\n<div " + titled(title) + ` style="` + EscAttr(css) +
		"\" class=\"ctc_s_3_1 ctc_s3_1 ctc_nb\" data-nb_top=\"-4px\" data-nb_right=\"-4px\">\n\t<p class=\"ctc-analytics ctc_cta ctc_cta_stick " +
		EscAttr(class) + `" style="` + EscAttr(ctaCSS) + `">` + EscHTML(*s.cta) +
		"</p>\n\t<div class=\"ctc-analytics ht_ctc_padding\" style=\"" + EscAttr(extend) + "\">\n\t\t" +
		style31SVG(size, s.typ, svgCSS, bg) + "\t</div>\n</div>\n"
}

func (p *Plugin) style4(s *scope) string {
	o := p.styleOptions("4")
	text, bg := attr(o, "s4_text_color", "#000000"), attr(o, "s4_bg_color", "#e4e4e4")
	img, position := attr(o, "s4_img_url", ""), attr(o, "s4_img_position", "left")
	size := attr(o, "s4_img_size", "")
	if size == "" {
		size = "32px"
	}
	if *s.cta == "" {
		*s.cta = "WhatsApp us"
	}
	margin, order := "0 -12px 0 8px;", "1"
	if position == "left" {
		margin, order = "0 8px 0 -12px;", "0"
	}
	chip := "display:flex;justify-content: center;align-items: center;background-color:" + bg + ";color:" + text +
		";padding:0 12px;border-radius:25px;font-size:13px;line-height:32px;" + p.rtlCSS() + " "
	out := "\n<div class=\"ctc_chip ctc-analytics ctc_s_4 ctc_nb\" style=\"" + EscAttr(chip) +
		"\" data-nb_top=\"-10px\" data-nb_right=\"-10px\">\n\t"
	if img == "" {
		svgCSS := "pointer-events:none; display: block; height:" + size + "; width:" + size + ";"
		out += "\t\t<span class=\"s4_img\" style=\"" + EscAttr("margin:"+margin+";order:"+order+";") + "\">\n\t\t" +
			style3SVG(size, s.typ+"-s4", svgCSS) + "\t\t</span>\n\t\t"
	} else {
		imgCSS := "margin:" + margin + ";order:" + order + ";height:" + size + ";width:" + size + ";border-radius:50%"
		out += "\t\t<img class=\"s4_img\" style=\"" + EscAttr(imgCSS) + "\" src=\"" + p.text("esc_url", img) +
			"\" alt=\"" + EscAttr(*s.cta) + "\">\n\t\t"
	}
	return out + "\t<span class=\"ctc_cta\">" + EscHTML(*s.cta) + "</span>\n</div>\n"
}

// s5CSS is style 5's stylesheet, printed escaped; s5Rest its rules the
// shortcode's style 5 prints too.
const (
	s5Base = ".ht-ctc-style-5 .s5_content{display:none}.ht-ctc-style-5 .s5_cta:hover .s5_content{display:flex}"
	s5Rest = ".ht-ctc-style-5 .s5_img{box-shadow:2px 5px 10px rgba(0,0,0,.5)}.ht-ctc-style-5 .s5_content{box-shadow:2px 5px 10px rgba(0,0,0,.5);border-radius:5px}.ht-ctc-style-5 .s5_content span{padding:5px;overflow:hidden}.ht-ctc-style-5 .s5_content .heading{font-size:20px}.ht-ctc-style-5 .s5_content .description{font-size:12px}.ht-ctc-style-5 .s5_content.right{animation:1s s5_translate_right}.ht-ctc-style-5 .s5_content.left{animation:1s s5_translate_left}@keyframes s5_translate_right{0%{transform:translateX(55px)}100%{transform:translateX(0)}}@keyframes s5_translate_left{0%{transform:translateX(-55px)}100%{transform:translateX(0)}}"
	s5CSS  = s5Base + "\n" + s5Rest + "\n"
)

func (p *Plugin) style5(s *scope) string {
	o := p.styleOptions("5")
	line1, line2 := attr(o, "s5_line_1", ""), attr(o, "s5_line_2", "")
	color1, color2 := attr(o, "s5_line_1_color", "#000000"), attr(o, "s5_line_2_color", "#000000")
	bg, border := attr(o, "s5_background_color", "#ffffff"), attr(o, "s5_border_color", "#dddddd")
	img := attr(o, "s5_img", "")
	imgHeight, imgWidth := attr(o, "s5_img_height", "70px"), attr(o, "s5_img_width", "70px")
	height, width := attr(o, "s5_content_height", "70px"), attr(o, "s5_content_width", "270px")
	position := attr(o, "s5_img_position", "right")
	if img == "" {
		img = p.text("plugins_url", "./new/inc/assets/img/new_style8.jpg")
	}
	if line1 == "" {
		line1 = *s.cta
	}
	ctaCSS := "display: -ms-flexbox;display: -webkit-flex; display: flex;" + p.rtlCSS() + " "
	imgCSS := "height: " + imgHeight + "; width: " + imgWidth + "; z-index: 1; "
	content := "flex-direction: column; justify-content: center; align-items: center; box-sizing: border-box;" +
		" background-color: " + bg + "; border: 1px solid " + border + "; height: " + height + "; width: " + width + ";  "
	switch position {
	case "right":
		imgCSS += "order: 1;"
		content += "margin-right: -4px;"
	case "left":
		content += "margin-left: -4px;"
	}
	return "<style>\n" + EscHTML(s5CSS) + "</style>\n\n<div class=\"ht-ctc-style-5 ctc-analytics ctc_s_5\" style=\"cursor: pointer;\" >\n\n\t<div class=\"s5_cta\" style=\"" +
		EscAttr(ctaCSS) + "\"   >\n\t\t<img class=\"s5_img ctc-analytics\" src=\"" + p.text("esc_url", img) + "\" style=\"" +
		EscAttr(imgCSS) + "\" alt=\"" + EscAttr(*s.cta) + "\">\n\t\t<div class=\"s5_content ctc-analytics ctc_cta_stick " +
		EscAttr(position) + "\" style=\"" + EscAttr(content) + "\" >\n\t\t\t<span class=\"heading ctc-analytics ctc_cta\" style=\"color: " +
		EscAttr(color1) + "\">" + EscHTML(line1) + "</span>\n\t\t\t<span class=\"description ctc-analytics\" style=\"color: " +
		EscAttr(color2) + "\">" + EscHTML(line2) + "</span>\n\t\t</div>\n\t</div>\n\n</div>\n\n"
}

func (p *Plugin) style6(s *scope) string {
	o := p.styleOptions("6")
	color, hover := attr(o, "s6_txt_color", ""), attr(o, "s6_txt_color_on_hover", "")
	decoration, decorationHover := attr(o, "s6_txt_decoration", "none"), attr(o, "s6_txt_decoration_on_hover", "underline")
	css := ""
	if color != "" {
		css += "color: " + color + "; "
	}
	if decoration != "" {
		css += "text-decoration: " + decoration + "; "
	}
	return "\n<a class=\"ctc-analytics ctc_s_6 ctc_cta\" style=\"" + EscAttr(css) + "\"\n\tonmouseover = \"this.style.color = '" +
		p.text("esc_js", hover) + "', this.style.textDecoration = '" + p.text("esc_js", decorationHover) +
		"' \"\n\tonmouseout  = \"this.style.color = '" + p.text("esc_js", color) + "', this.style.textDecoration = '" +
		p.text("esc_js", decoration) + "' \"\n\t>\n\t" + EscHTML(*s.cta) + "</a>\n"
}

func (p *Plugin) style7(s *scope) string {
	o := p.styleOptions("7")
	size, color := attr(o, "s7_icon_size", "20px"), attr(o, "s7_icon_color", "#ffffff")
	colorHover, border := attr(o, "s7_icon_color_hover", "#f4f4f4"), attr(o, "s7_border_size", "12px")
	borderColor, borderHover := attr(o, "s7_border_color", "#25D366"), attr(o, "s7_border_color_hover", "#25d366")
	radius := attr(o, "s7_border_radius", "50%")
	text, bg := attr(o, "cta_textcolor", ""), attr(o, "cta_bgcolor", "#ffffff")
	font := attr(o, "cta_font_size", "")
	if font != "" {
		font = "font-size: " + font + ";"
	}
	box := "display:flex;justify-content:center;align-items:center;" + p.rtlCSS() + " "
	icon := "font-size: " + size + "; color: " + color + "; padding: " + border + "; background-color: " + borderColor + "; border-radius: " + radius + ";"
	base := "padding: 0px 16px; " + font + " color: " + text + "; background-color: " + bg + "; border-radius:10px; margin:0 10px; "
	ctaCSS, class, title := ctaKind(attr(o, "cta_type", "hover"), s.order(), base, "ht-ctc-cta ", *s.cta)
	svgCSS := "pointer-events:none; display:block; height:" + size + "; width:" + size + ";"
	hover := ".ht-ctc .ctc_s_7:hover .ctc_s_7_icon_padding, .ht-ctc .ctc_s_7:hover .ctc_cta_stick{background-color:" + borderHover +
		" !important;}.ht-ctc .ctc_s_7:hover svg g path{fill:" + colorHover + " !important;}"
	class += s.mobileOrder()
	return "<style id=\"ht-ctc-s7\">\n" + EscHTML(hover) + "</style>\n\n<div " + titled(title) +
		" class=\"ctc_s_7 ctc-analytics ctc_nb\" style=\"" + EscAttr(box) +
		"\" data-nb_top=\"-7.8px\" data-nb_right=\"-7.8px\">\n\t<p class=\"ctc_s_7_cta ctc_cta ctc_cta_stick ctc-analytics " +
		EscAttr(class) + "\" style=\"" + EscAttr(ctaCSS) + "\">" + EscHTML(*s.cta) +
		"</p>\n\t<div class=\"ctc_s_7_icon_padding ctc-analytics \" style=\"" + EscAttr(icon) + "\">\n\t\t" +
		singleColor(color, size, s.typ, svgCSS) + "\t</div>\n</div>\n"
}

func (p *Plugin) style71(s *scope) string {
	o := p.styleOptions("7_1")
	size, color := attr(o, "s7_icon_size", "20px"), attr(o, "s7_icon_color", "#ffffff")
	colorHover := attr(o, "s7_icon_color_hover", "#f4f4f4")
	bg, bgHover := attr(o, "s7_bgcolor", "#25D366"), attr(o, "s7_bgcolor_hover", "#00d34d")
	border, kind := attr(o, "s7_border_size", "12px"), attr(o, "cta_type", "hover")
	font := attr(o, "cta_font_size", "")
	if font != "" {
		font = "font-size: " + font + "; "
	}
	order, hoverPadding, showPadding := "1", "padding: 0px 21px 0px 0px;", "padding:5px 5px 5px 20px;"
	if s.side2 == "right" {
		order, hoverPadding, showPadding = "0", "padding: 0px 0px 0px 21px;", "padding:5px 20px 5px 5px;"
	}
	rtl := ""
	if p.is("is_rtl") {
		rtl = "flex-direction:row-reverse;"
		if s.side2 == "right" {
			showPadding = "padding:5px 5px 5px 20px;"
		} else {
			showPadding = "padding:5px 20px 5px 5px;"
		}
	}
	box := "display:flex;justify-content:center;align-items:center;" + rtl + " "
	ctaCSS, iconCSS, class, hover := font, "", "ht-ctc-cta ", ""
	switch kind {
	case "hover":
		box += "background-color: " + bg + "; border-radius:25px;"
		ctaCSS += " display: none; order: " + order + "; color: " + color + "; " + hoverPadding + "  margin:0 10px; border-radius: 25px; "
		class += " ht-ctc-cta-hover ctc_cta_stick "
		iconCSS += "padding: " + border + ";background-color: " + bg + ";border-radius: 25px; "
		hover = ".ht-ctc .ctc_s_7_1:hover .ctc_s_7_icon_padding, .ht-ctc .ctc_s_7_1:hover{background-color:" + bgHover +
			" !important;border-radius: 25px;}.ht-ctc .ctc_s_7_1:hover .ctc_s_7_1_cta{color:" + colorHover +
			" !important;}.ht-ctc .ctc_s_7_1:hover svg g path{fill:" + colorHover + " !important;}"
	case "show":
		box += showPadding + " background-color:" + bg + ";border-radius:25px;"
		ctaCSS += "color: " + color + "; border-radius:10px; margin:0 10px; order: " + order + "; padding: 1px 16px;"
		hover = ".ht-ctc .ctc_s_7_1:hover{background-color:" + bgHover + " !important;}.ht-ctc .ctc_s_7_1:hover .ctc_s_7_1_cta{color:" +
			colorHover + " !important;}.ht-ctc .ctc_s_7_1:hover svg g path{fill:" + colorHover + " !important;}"
	}
	svgCSS := "pointer-events:none; display:block; height:" + size + "; width:" + size + ";"
	class += s.mobileOrder()
	return "<style id=\"ht-ctc-s7_1\">\n" + EscHTML(hover) + "</style>\n\n<div class=\"ctc_s_7_1 ctc-analytics ctc_nb\" style=\"" +
		EscAttr(box) + "\" data-nb_top=\"-7.8px\" data-nb_right=\"-7.8px\">\n\t<p class=\"ctc_s_7_1_cta ctc-analytics ctc_cta " +
		EscAttr(class) + "\" style=\"" + EscAttr(ctaCSS) + "\">" + EscHTML(*s.cta) +
		"</p>\n\t<div class=\"ctc_s_7_icon_padding ctc-analytics \" style=\"" + EscAttr(iconCSS) + "\">\n\t\t" +
		singleColor(color, size, s.typ, svgCSS) + "\t</div>\n</div>\n"
}

func (p *Plugin) style8(s *scope) string {
	o := p.styleOptions("8")
	iconColor, iconHover := attr(o, "s8_icon_color", "#ffffff"), attr(o, "s8_icon_color_on_hover", "#ffffff")
	text, textHover := attr(o, "s8_txt_color", "#ffffff"), attr(o, "s8_txt_color_on_hover", "#ffffff")
	bg, bgHover := attr(o, "s8_bg_color", "#26a69a"), attr(o, "s8_bg_color_on_hover", "#26a69a")
	position, button := attr(o, "s8_icon_position", "left"), attr(o, "s8_btn_size", "btn")
	iconSize := "16px"
	if v, ok := o.Get("s8_icon_size"); ok && v.K != Null && !(v.K == String && v.S == "") {
		iconSize = EscAttr(v.String())
	}
	textSize := prefixed("font-size: ", attr(o, "s8_text_size", "16px")) + semi(attr(o, "s8_text_size", "16px"))
	height := "36px"
	if button == "btn-large" {
		height = "54px"
	}
	full := ""
	if o.Isset("s8_m_fullwidth") {
		full = "@media(max-width:1201px){.ht-ctc.style-8{left:unset !important;right:0px !important;}.ht-ctc.style-8,.ht-ctc-style-8,.ht-ctc-style-8 .s_8{width: 100%;}}"
	}
	iconCSS := "order:0;margin-right:15px;"
	if position == "right" {
		iconCSS = "order:1;margin-left:15px;"
	}
	textCSS := "height: 100%; color:" + text + "; " + textSize + " "
	span := "display: flex; " + p.rtlCSS() + " padding: 0 2rem;letter-spacing: .5px;transition: .2s ease-out;text-align:center; justify-content: center;align-items: center;border-radius:4px;height:" +
		height + ";line-height:" + height + ";vertical-align:middle;box-shadow:0 2px 2px 0 rgba(0,0,0,.14), 0 1px 5px 0 rgba(0,0,0,.12), 0 3px 1px -2px rgba(0,0,0,.2);box-sizing:inherit;background-color:" +
		bg + "; overflow:hidden;"
	icon := ""
	if position != "hide" {
		icon = singleColor(iconColor, iconSize, s.typ, "display:block;")
	}
	return "\n<style id=\"ht-ctc-s8\">\n.ht-ctc-style-8 .s_8 .s_8_icon{" + EscAttr(iconCSS) +
		";}.ht-ctc .ht-ctc-style-8:hover .s_8 svg g path{fill:" + EscAttr(iconHover) +
		" !important;}.ht-ctc .ht-ctc-style-8:hover .s_8 .ht-ctc-s8-text{color:" + EscAttr(textHover) +
		" !important;}.ht-ctc .ht-ctc-style-8:hover .s_8{box-shadow: 0 3px 3px 0 rgba(7,6,6,.14), 0 1px 7px 0 rgba(0,0,0,.12), 0 3px 1px -1px rgba(0,0,0,.2) !important; transition: .2s ease-out !important; background-color:" +
		EscAttr(bgHover) + " !important; }" + EscHTML(full) +
		"</style>\n\n<div class = \"ht-ctc-style-8 ctc_s_8 ctc-analytics\" >\n\t<span class=\"s_8 ctc-analytics\" style=\"" +
		EscAttr(span) + "\">\n\t<span class=\"s_8_icon\">\n\t\t" + icon +
		"\t</span>\n\t<span class=\"ht-ctc-s8-text s8_span ctc-analytics ctc_cta\" style=\"" + EscAttr(textCSS) + "\">\n\t\t" +
		EscHTML(*s.cta) + "\t</span>\n\t</span>\n</div>\n"
}

func (p *Plugin) style99(s *scope) string {
	o := p.styleOptions("99")
	height, width, own, def := attr(o, "s99_desktop_img_height", "50px"), attr(o, "s99_desktop_img_width", "50px"), "s99_dekstop_img_url", "height: 50px; "
	if s.mobile {
		height, width, own, def = attr(o, "s99_mobile_img_height", "40px"), attr(o, "s99_mobile_img_width", "40px"), "s99_mobile_img_url", "height: 40px; "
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
		img = EscHTML(get(o, own))
	}
	if img == "" {
		img = p.text("plugins_url", "./new/inc/assets/img/whatsapp-logo.svg")
	}
	return "\n<img class=\"own-img ctc-analytics ctc_s_99 ctc_cta\" title=\"" + EscAttr(*s.cta) + "\" id=\"style-99\" src=\"" +
		p.text("esc_url", img) + "\" style=\"" + EscAttr(css) + "\" alt=\"" + EscAttr(filename(img)) + "\">\n"
}

// filename is pathinfo( $path, PATHINFO_FILENAME ).
func filename(p string) string {
	base := p
	if i := strings.LastIndexByte(strings.TrimRight(p, "/"), '/'); i >= 0 {
		base = strings.TrimRight(p, "/")[i+1:]
	}
	if ext := path.Ext(base); ext != "" {
		return strings.TrimSuffix(base, ext)
	}
	return base
}
