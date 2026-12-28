// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Comment is HT_CTC_Hooks::comment(), the plugin's own callback on
// ht_ctc_ah_before_fixed_position.
const Comment = "\t\t<!-- Click to Chat - https://holithemes.com/plugins/click-to-chat/  v" + Version + " -->\n\t\t\t"

// editorParams are the query arguments of page builders' editors, where
// the plugin prints nothing.
var editorParams = []string{"elementor-preview", "et_fb", "is-editor-iframe", "fl_builder",
	"siteorigin_panels_live_editor", "pagelayer-iframe", "vcv-editable"}

// isEditor is HT_CTC_Formatting::is_page_builder_editor().
func (p *Plugin) isEditor() bool {
	query := castArray(p.H.Call("get"))
	editor := "n"
	for _, param := range editorParams {
		if query.Isset(param) {
			editor = "y"
			break
		}
	}
	return p.H.Filter("ht_ctc_fh_is_page_builder_editor", Str(editor)).String() == "y"
}

var (
	nonDigits = regexp.MustCompile(`\D`)
	argentina = regexp.MustCompile(`^54([0-8])`)
	mexico    = regexp.MustCompile(`^52([02-9])`)
)

// WaNumber is HT_CTC_Formatting::wa_number().
func WaNumber(number string) string {
	number = strings.TrimLeft(nonDigits.ReplaceAllString(number, ""), "0")
	number = argentina.ReplaceAllString(number, "549$1")
	return mexico.ReplaceAllString(number, "521$1")
}

// chatSettings is HT_CTC_Hooks::chat_settings(), the plugin's own
// ht_ctc_fh_chat callback.
func chatSettings(chat *Array) {
	if !chat.Isset("number") {
		return
	}
	if chat.Isset("intl") {
		chat.Set("number", Str(WaNumber(get(chat, "number"))))
		return
	}
	chat.Set("number", Str(strings.TrimLeft(nonDigits.ReplaceAllString(get(chat, "number"), ""), "0")))
}

// otherSettings is HT_CTC_Hooks::other_settings(), the plugin's own
// ht_ctc_fh_os callback.
func (p *Plugin) otherSettings(os *Array) {
	others := p.stored("ht_ctc_othersettings")
	yes := func(key string) Value {
		if others.Isset(key) {
			return Str("yes")
		}
		return Str("no")
	}
	os.Set("v", Str(Version))
	os.Set("is_ga_enable", yes("g_an"))
	os.Set("is_fb_pixel", yes("fb_pixel"))
	os.Set("ga_ads", yes("ga_ads"))
	data := ""
	if os.Isset("data-attributes") {
		data = get(os, "data-attributes")
	}
	effect := attr(others, "show_effect", "")
	if effect == "corner" {
		os.Set("show_effect", IntV(150))
	} else {
		os.Set("show_effect", Str(effect))
	}
	os.Set("an_type", Str("no-animation"))
	if an := attr(others, "an_type", "no-animation"); an != "no-animation" {
		data += "data-an_type='ht_ctc_an_" + an + "' "
		os.Set("an_type", Str("ht_ctc_an_"+an))
	}
	if entry := attr(others, "show_effect", "no-show-effects"); entry != "" && entry != "no-show-effects" {
		os.Set("class_names", Str(attr(os, "class_names", "")+" ht_ctc_entry_animation ht_ctc_an_entry_"+entry))
	}
	if others.Isset("aria") {
		data += " aria-hidden=true "
		os.Set("attributes", Str(" aria-hidden=true"))
	}
	os.Set("data-attributes", Str(data))
}

// filterOS is ht_ctc_fh_os with the plugin's own callback first.
func (p *Plugin) filterOS(os *Array) *Array {
	p.otherSettings(os)
	return castArray(p.H.Filter("ht_ctc_fh_os", ArrV(os)))
}

// zIndex is the button's z-index option, a number or 99999999.
func zIndex(others *Array) string {
	z := "99999999"
	if v, ok := others.Get("zindex"); ok && v.K != Null && v.K != Arr && isNumeric(Trim(v.String())) {
		z = Trim(v.String())
	}
	return EscAttr(z)
}

// position is the button's fixed position of a side setting.
type position struct{ css, mobileCSS, side, mobileSide string }

// positionOf is the position strings HT_CTC_Chat::chat() builds, filtered
// by its position type filters.
func (p *Plugin) positionOf(o *Array) position {
	typ := p.H.Filter("ht_ctc_fh_position_type", Str("fixed"), ArrV(o)).String()
	typMobile := p.H.Filter("ht_ctc_fh_position_type_mobile", Str("fixed"), ArrV(o)).String()
	side1, side1Value := attr(o, "side_1", "bottom"), attr(o, "side_1_value", "15px")
	side2 := p.H.Filter("ht_ctc_fh_side_2", Str(attr(o, "side_2", "right"))).String()
	side2Value := attr(o, "side_2_value", "15px")
	pos := position{css: "position: " + typ + "; " + side1 + ": " + side1Value + "; " + side2 + ": " + side2Value + ";", side: side2}
	pos.mobileCSS, pos.mobileSide = pos.css, side2
	if !o.Isset("same_settings") {
		m1, m1Value := attr(o, "mobile_side_1", side1), attr(o, "mobile_side_1_value", side1Value)
		m2 := p.H.Filter("ht_ctc_fh_mobile_side_2", Str(attr(o, "mobile_side_2", side2))).String()
		m2Value := attr(o, "mobile_side_2_value", side2Value)
		pos.mobileCSS = "position: " + typMobile + "; " + m1 + ": " + m1Value + "; " + m2 + ": " + m2Value + ";"
		pos.mobileSide = m2
	}
	return pos
}

// isValidHTTPURL is HT_CTC_Chat::is_valid_http_url().
func isValidHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// placeholders fills a prefilled message's {url}, {title} and {site}.
func placeholders(text string, pg page, site string) string {
	return strReplace(text, "{{url}}", pg.url, "{url}", pg.url, "{{title}}", pg.title, "{title}", pg.title,
		"{{site}}", site, "{site}", site)
}

// pageLevel is the post's ht_ctc_pagelevel meta.
func (p *Plugin) pageLevel(id int64) *Array {
	return castArray(p.H.Call("get_post_meta", IntV(id), Str("ht_ctc_pagelevel"), Value{K: Bool, B: true}))
}

// Chat is HT_CTC_Chat::chat(), printed on the chat's load hook.
func (p *Plugin) Chat() string {
	out := p.H.Action("ht_ctc_ah_start_the_chat")
	options := castArray(p.Option("ht_ctc_chat_options"))
	others := p.stored("ht_ctc_othersettings")
	greetingsSettings := p.stored("ht_ctc_greetings_settings")
	if options == nil || p.isEditor() {
		return out
	}
	pg := p.pageOf(false)
	var level *Array
	if others.Isset("disable_page_level_settings") {
		pg.own = false
	}
	if pg.own {
		level = p.pageLevel(pg.id)
	}
	pageDisplay := attr(level, "show_hide", "")
	display := true
	if pageDisplay != "show" {
		display = p.Shown(options, pg.id)
	}
	mobile := p.IsMobile()
	chat := NewArray()
	styleDesktop := attr(options, "style_desktop", "2")
	styleMobile := attr(options, "style_mobile", "2")
	if options.Isset("same_settings") {
		styleMobile = styleDesktop
	}
	chat.Set("style_desktop", Str(styleDesktop))
	chat.Set("style_mobile", Str(styleMobile))
	pos := p.positionOf(options)
	defaultPosition := pos.css
	if mobile {
		defaultPosition = pos.mobileCSS
	}
	chat.Set("position", Str(EscAttr(pos.css)))
	chat.Set("position_mobile", Str(EscAttr(pos.mobileCSS)))
	chat.Set("side_d", Str(EscAttr(pos.side)))
	chat.Set("side_m", Str(EscAttr(pos.mobileSide)))
	number := attr(options, "number", "")
	if number == "" {
		if cc, num := attr(options, "cc", ""), attr(options, "num", ""); cc != "" && num != "" {
			number = cc + num
		}
	}
	chat.Set("number", Str(number))
	chat.Set("call_to_action", Str(attr(options, "call_to_action", "")))
	chat.Set("pre_filled", Str(attr(options, "pre_filled", "")))
	chat.Set("custom_url_d", Str(attr(options, "custom_url_d", "")))
	chat.Set("custom_url_m", Str(attr(options, "custom_url_m", "")))
	for _, key := range []string{"number", "call_to_action", "pre_filled"} {
		chat.Set(key, Str(p.translated(get(chat, key), key)))
	}
	if level.Isset("number") {
		if n := attr(level, "number", ""); n != "" {
			chat.Set("number", Str(n))
			chat.Set("custom_url_d", Str(""))
			chat.Set("custom_url_m", Str(""))
		}
	}
	if level.Isset("call_to_action") {
		chat.Set("call_to_action", Str(attr(level, "call_to_action", "")))
	}
	if level.Isset("pre_filled") {
		chat.Set("pre_filled", Str(attr(level, "pre_filled", "")))
	}
	chat.Set("url_target_d", Str(attr(options, "url_target_d", "_blank")))
	chat.Set("url_structure_d", Str(attr(options, "url_structure_d", "")))
	chat.Set("url_structure_m", Str(attr(options, "url_structure_m", "")))
	if options.Isset("intl") {
		chat.Set("intl", Str("1"))
	}
	chat.Set("display_mobile", Str(attr(options, "display_mobile", "show")))
	chat.Set("display_desktop", Str(attr(options, "display_desktop", "show")))
	badge := "hide"
	if others.Isset("notification_badge") {
		badge = "show"
	}
	chat.Set("notification_badge", Str(badge))
	chat.Set("notification_count", Str(attr(others, "notification_count", "1")))
	notificationTime := attr(others, "notification_time", "")
	badgeBG := attr(others, "notification_bg_color", "#ff4c4c")
	badgeText := attr(others, "notification_text_color", "#ffffff")
	badgeBorder := ""
	if c := attr(others, "notification_border_color", ""); c != "" {
		badgeBorder = "border:2px solid " + c + ";"
	}
	chat.Set("class_names", Str("ht-ctc ht-ctc-chat ctc-analytics"))
	chat.Set("id", Str("ht-ctc-chat"))
	chat.Set("schedule", Str("no"))
	z := zIndex(others)
	analytics := attr(others, "analytics", "all")
	chat.Set("css", Str("cursor: pointer; z-index: "+z+";"))
	os := NewArray()
	for _, kv := range [][2]string{{"is_ga_enable", "yes"}, {"is_fb_pixel", "yes"}, {"ga_ads", "no"}, {"data-attributes", ""},
		{"attributes", ""}, {"class_names", ""}, {"show_effect", ""}, {"an_type", ""}} {
		os.Set(kv[0], Str(kv[1]))
	}
	chatSettings(chat)
	chat = castArray(p.H.Filter("ht_ctc_fh_chat", ArrV(chat)))
	os = p.filterOS(os)
	p.H.Filter("ht_ctc_fh_settings", ArrV(NewArray()))
	site := p.blogName()
	chat.Set("pre_filled", Str(placeholders(get(chat, "pre_filled"), pg, site)))
	style, device := get(chat, "style_desktop"), "ctc_wp_desktop"
	if mobile {
		style, device = get(chat, "style_mobile"), "ctc_wp_mobile"
	}
	cta := get(chat, "call_to_action")
	classNames := get(chat, "class_names") + " " + device + " style-" + style + " " + get(os, "class_names") + " "
	style = sanitizeFileName(style)
	styleDesktop, styleMobile = sanitizeFileName(get(chat, "style_desktop")), sanitizeFileName(get(chat, "style_mobile"))
	if cta == "" && (style == "1" || style == "4" || style == "6" || style == "8") {
		cta = "WhatsApp us"
	}
	side, mobileSide := attr(options, "side_2", "right"), attr(options, "mobile_side_2", "right")
	sameSide := "yes"
	if !options.Isset("same_settings") && side != mobileSide {
		sameSide = "no"
		classNames += " ctc_side_positions "
	}
	ctc := p.ctcSettings(chat, os, others, greetingsSettings, analytics, notificationTime, display, pageDisplay, pg.id)
	ctc = castArray(p.H.Filter("ht_ctc_fh_ctc", ArrV(ctc)))
	settings, _ := EncodeJSONHex(ArrV(decodedScalars(ctc)))
	p.H.Call("localize", Str("ht_ctc_app_js"), Str("ht_ctc_chat_var"), ArrV(ctc))
	p.H.Call("localize", Str("ht_ctc_app_js"), Str("ht_ctc_variables"), p.H.Filter("ht_ctc_fh_variables", ArrV(variables(others))))
	if !display || pageDisplay == "hide" {
		return out
	}
	if get(chat, "number") == "" {
		out += "\t\t\t<div class=\"ctc-no-number-message\" style=\"display:none; " + EscAttr(defaultPosition) + " z-index: " +
			strconv.FormatInt(stringToInt(z)+5, 10) +
			"; max-width:410px; background-color:#fff; margin:0; border:1px solid #fbfbfb; padding:11px; border-radius:4px; box-shadow:5px 10px 8px #888;\">\n\t\t\t\t<span onclick=\"this.closest('.ctc-no-number-message').style.display='none';\" style=\"position:absolute; top:5px; right:5px; background:transparent; border:none; font-size:18px; line-height:1; cursor:pointer;\">&times;</span>\n\t\t\t\t<p style=\"margin:0;\">No WhatsApp Number Found!</p>\n\t\t\t\t"
		if p.H.Call("current_user_can", Str("manage_options")).Truthy() {
			out += "\t\t\t\t\t<p style=\"margin:0;\">\n\t\t\t\t\t\t<small style=\"color:red;\">Admin Notice:</small><br>\n\t\t\t\t\t\t<small>\n\t\t\t\t\t\t\tAdd <a href=\"" +
				p.text("esc_url", p.text("esc_url", p.text("admin_url", "admin.php?page=click-to-chat"))) +
				"\">WhatsApp number</a> at plugin settings.<br>\n\t\t\t\t\t\t\tIf already added, <strong>clear the cache</strong> and try again.<br>\n\t\t\t\t\t\t\tIf still an issue, please contact plugin developers.\t\t\t\t\t\t</small>\n\t\t\t\t\t</p>\n\t\t\t\t\t"
		}
		out += "\t\t\t</div>\n\t\t\t\t"
	}
	if !styleNames[style] {
		return out
	}
	tag := ""
	if v, ok := others.Get("chat_wrapper_tag"); ok && v.K == String && (v.S == "a" || v.S == "button") {
		tag = v.S
	}
	if style == "1" || style == "6" {
		tag = ""
	}
	aria := cta
	if aria == "" {
		aria = "WhatsApp"
	}
	reset := "display:block;text-decoration:none;color:inherit;cursor:pointer;"
	if tag == "button" {
		reset = "display:block;margin:0;padding:0;border:0;background:none;color:inherit;font:inherit;line-height:inherit;text-align:inherit;letter-spacing:inherit;min-width:0;box-shadow:none;-webkit-appearance:none;appearance:none;cursor:pointer;"
	}
	out += Comment + p.H.Action("ht_ctc_ah_before_fixed_position")
	out += "\t\t\t\t\t\t<div class=\"" + EscAttr(classNames) + "\" id=\"" + EscAttr(get(chat, "id")) + "\"  \n\t\t\t\tstyle=\"display: none;  " +
		EscAttr(defaultPosition) + "\" " + EscAttr(get(os, "attributes")) + "  >\n\t\t\t\t"
	out += p.H.Action("ht_ctc_ah_in_fixed_position") + p.Greetings() + "\t\t\t\t"
	switch tag {
	case "button":
		out += "\t\t\t\t<button type=\"button\" class=\"ht_ctc_style ht_ctc_chat_style ctc-analytics\" aria-label=\"" + EscAttr(aria) +
			"\" style=\"" + EscAttr(reset) + "\">\n\t\t\t\t"
	case "a":
		out += "\t\t\t\t<a class=\"ht_ctc_style ht_ctc_chat_style ctc-analytics\" aria-label=\"" + EscAttr(aria) +
			"\" style=\"" + EscAttr(reset) + "\">\n\t\t\t\t"
	default:
		out += "\t\t\t\t<div class=\"ht_ctc_style ht_ctc_chat_style\">\n\t\t\t\t"
	}
	out += "\t\t\t\t"
	if badge == "show" {
		out += "\t\t\t\t\t<span class=\"ht_ctc_notification\" style=\"display:none; padding:0px; margin:0px; position:relative; float:right; z-index:9999999;\">\n\t\t\t\t\t\t<span class=\"ht_ctc_badge\" style=\"position: absolute; top: -11px; right: -11px; font-size:12px; font-weight:600; height:22px; width:22px; box-sizing:border-box; border-radius:50%; " +
			EscAttr(badgeBorder) + " background:" + EscAttr(badgeBG) + "; color:" + EscAttr(badgeText) +
			"; display:flex; justify-content:center; align-items:center;\">" + EscHTML(get(chat, "notification_count")) +
			"</span>\n\t\t\t\t\t</span>\n\t\t\t\t\t"
	}
	s := &scope{typ: "chat", cta: &cta, side2: pos.side, sameSide: sameSide, mobileSide: mobileSide, mobile: mobile}
	if options.Isset("select_styles_issue") {
		out += "\t\t\t\t\t<div class=\"ht_ctc_desktop_chat\">" + p.styleIf(styleDesktop, s) +
			"</div>\n\t\t\t\t\t<div class=\"ht_ctc_mobile_chat\">" + p.styleIf(styleMobile, s) + "</div>\n\t\t\t\t\t"
	} else {
		out += p.Style(style, s)
	}
	out += "\t\t\t\t"
	switch tag {
	case "button":
		out += "\t\t\t\t</button>\n\t\t\t\t"
	case "a":
		out += "\t\t\t\t</a>\n\t\t\t\t"
	default:
		out += "\t\t\t\t</div>\n\t\t\t\t"
	}
	out += "\t\t\t</div>\n\t\t\t\t" + p.H.Action("ht_ctc_ah_after_fixed_position")
	return out + "\t\t\t<template id=\"ht-ctc-chat-data\" class=\"ht_ctc_chat_data\" data-settings=\"" + EscAttr(settings) +
		"\"></template>\n\t\t\t\t"
}

// styleIf is a style's markup, nothing for a style file that does not
// exist.
func (p *Plugin) styleIf(n string, s *scope) string {
	if !styleNames[n] {
		return ""
	}
	return p.Style(n, s)
}

// ctcSettings is the chat's $ctc, the settings app.js reads.
func (p *Plugin) ctcSettings(chat, os, others, greetingsSettings *Array, analytics, notificationTime string, display bool, pageDisplay string, pageID int64) *Array {
	ctc := NewArray()
	for _, kv := range [][2]string{{"number", "number"}, {"pre_filled", "pre_filled"}, {"dis_m", "display_mobile"},
		{"dis_d", "display_desktop"}, {"css", "css"}, {"pos_d", "position"}, {"pos_m", "position_mobile"},
		{"side_d", "side_d"}, {"side_m", "side_m"}, {"schedule", "schedule"}} {
		ctc.Set(kv[0], valueOf(chat, kv[1]))
	}
	ctc.Set("se", valueOf(os, "show_effect"))
	ctc.Set("ani", valueOf(os, "an_type"))
	if pageID > 0 {
		ctc.Set("page_id", IntV(pageID))
	} else {
		ctc.Set("page_id", Value{K: Bool})
	}
	if get(chat, "url_structure_d") == "web" {
		ctc.Set("url_structure_d", Str("web"))
	}
	if get(chat, "url_structure_m") == "wa_colon" {
		ctc.Set("url_structure_m", Str("wa_colon"))
	}
	ctc.Set("url_target_d", valueOf(chat, "url_target_d"))
	for _, d := range []string{"d", "m"} {
		if get(chat, "url_structure_"+d) == "custom_url" && isValidHTTPURL(get(chat, "custom_url_"+d)) {
			ctc.Set("custom_url_"+d, Str(p.text("esc_url", get(chat, "custom_url_"+d))))
		}
	}
	if analytics == "session" {
		ctc.Set("analytics", Str(analytics))
	}
	if get(os, "is_ga_enable") == "yes" {
		ctc.Set("ga", Str("yes"))
	}
	if others.Isset("gtm") {
		ctc.Set("gtm", valueOf(others, "gtm"))
	}
	if get(os, "ga_ads") == "yes" {
		ctc.Set("ads", Str("yes"))
	}
	if get(os, "is_fb_pixel") == "yes" {
		ctc.Set("fb", Str("yes"))
	}
	if !display {
		ctc.Set("display", Str("no"))
	}
	if pageDisplay == "hide" {
		ctc.Set("page_display", Str("hide"))
	}
	if hook := attr(others, "hook_url", ""); hook != "" {
		ctc.Set("hook_url", Str(hook))
		if v, ok := others.Get("hook_v"); ok && v.K == Arr {
			list := NewArray()
			for _, item := range v.A.Values() {
				if item.Truthy() {
					list.Append(Str(EscAttr(item.String())))
				}
			}
			if list.Len() > 0 {
				ctc.Set("hook_v", ArrV(list))
			}
		}
	}
	if attr(others, "webhook_format", "json") == "json" {
		ctc.Set("webhook_format", Str("json"))
	}
	if notificationTime != "" {
		ctc.Set("n_time", Str(notificationTime))
	}
	ctc.Set("g_init", Str(attr(greetingsSettings, "g_init", "default")))
	if device := attr(greetingsSettings, "g_device", "all"); device != "all" {
		ctc.Set("g_device", Str(device))
	}
	ctc.Set("g_an_event_name", Str(attr(others, "g_an_event_name", "click to chat")))
	ctc.Set("gtm_event_name", Str(attr(others, "gtm_event_name", "click to chat")))
	ctc.Set("pixel_event_name", Str(pixelEventName(others)))
	if get(chat, "number") == "" {
		ctc.Set("no_number", Str("No WhatsApp Number Found!"))
	}
	return ctc
}

// pixelEventName is the Meta pixel's event name for its event type.
func pixelEventName(others *Array) string {
	key := "pixel_standard_event_name"
	if attr(others, "pixel_event_type", "trackCustom") == "trackCustom" {
		key = "pixel_custom_event_name"
	}
	if others.Isset(key) && get(others, key) != "" {
		return EscAttr(get(others, key))
	}
	return "Click to Chat by HoliThemes"
}

// variables is the chat's ht_ctc_variables: the analytics event names and
// parameters, in the lists of version 4 and the numbered keys before it.
func variables(others *Array) *Array {
	v := NewArray()
	v.Set("g_an_event_name", Str(attr(others, "g_an_event_name", "click to chat")))
	v.Set("gtm_event_name", Str(attr(others, "gtm_event_name", "click to chat")))
	v.Set("pixel_event_type", Str(attr(others, "pixel_event_type", "trackCustom")))
	v.Set("pixel_event_name", Str(pixelEventName(others)))
	for _, group := range []struct{ option, prefix string }{{"g_an_params", "g_an_param_"}, {"pixel_params", "pixel_param_"},
		{"gtm_params", "gtm_param_"}} {
		v4, named := NewArray(), NewArray()
		var numbered [][2]Value
		if list, ok := others.Get(group.option); ok && list.K == Arr {
			for i := 0; i < list.A.Len(); i++ {
				k, param := list.A.At(i)
				pa := castArray(param)
				if pa == nil {
					continue
				}
				key, value := attr(pa, "key", ""), attr(pa, "value", "")
				if !Str(key).Truthy() || !Str(value).Truthy() {
					continue
				}
				pair := NewArray()
				pair.Set("key", Str(key))
				pair.Set("value", Str(value))
				v4.Append(ArrV(pair))
				name := group.prefix + strconv.FormatInt(stringToInt(k.String())+1, 10)
				named.Append(Str(name))
				numbered = append(numbered, [2]Value{Str(name), ArrV(pair.Copy())})
			}
		}
		v.Set(group.option+"_v4", ArrV(v4))
		v.Set(group.option, ArrV(named))
		for _, n := range numbered {
			v.Set(n[0].S, n[1])
		}
	}
	return v
}

// decodedScalars is the chat's settings with each scalar a string with its
// entities decoded, as data-settings prints them.
func decodedScalars(ctc *Array) *Array {
	out := NewArray()
	for i := 0; i < ctc.Len(); i++ {
		k, v := ctc.At(i)
		if v.K != Arr && v.K != Null {
			v = Str(Decode(v.String(), false))
		}
		out.SetKey(k, v)
	}
	return out
}
