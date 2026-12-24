// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import "strings"

// queriedID is get_queried_object_id(), else get_the_ID(): the post
// show-hide.php checks where its caller names none.
func (p *Plugin) queriedID() int64 {
	object := castArray(p.H.Call("get_queried_object"))
	for _, key := range []string{"ID", "term_id"} {
		if id := Intval(valueOf(object, key)); id > 0 {
			return id
		}
	}
	return Intval(p.H.Call("get_the_ID"))
}

// ksesData is wp_kses_data() of the attributes an animation adds.
func (p *Plugin) ksesData(s string) string {
	if !strings.ContainsAny(s, "<&") {
		return s
	}
	return p.H.Call("wp_kses", Str(s), Str("data")).String()
}

// fixedButton is HT_CTC_Group::group() and HT_CTC_Share::share() from
// their style on: the fixed button and its data attributes.
func (p *Plugin) fixedButton(typ string, o, others, settings *Array) string {
	mobile := p.IsMobile()
	pos := p.positionOf(o)
	styleDesktop := attr(o, "style_desktop", "2")
	styleMobile := attr(o, "style_mobile", "2")
	if o.Isset("same_settings") {
		styleMobile = styleDesktop
	}
	settings.Set("style_desktop", Str(styleDesktop))
	settings.Set("style_mobile", Str(styleMobile))
	settings.Set("position", Str(pos.css))
	settings.Set("position_mobile", Str(pos.mobileCSS))
	settings.Set("display_mobile", Str(attr(o, "display_mobile", "show")))
	settings.Set("display_desktop", Str(attr(o, "display_desktop", "show")))
	settings.Set("css", Str("display: none; cursor: pointer; z-index: "+zIndex(others)+";"))
	os := NewArray()
	for _, kv := range [][2]string{{"is_ga_enable", "yes"}, {"is_fb_pixel", "yes"}, {"ga_ads", "no"}, {"data-attributes", ""},
		{"show_effect", ""}, {"class_names", ""}} {
		os.Set(kv[0], Str(kv[1]))
	}
	settings = castArray(p.H.Filter("ht_ctc_fh_"+typ, ArrV(settings)))
	os = p.filterOS(os)
	style := get(settings, "style_desktop")
	if mobile {
		style = get(settings, "style_mobile")
	}
	cta := get(settings, "call_to_action")
	classes := get(settings, "class_names") + " style-" + style + " " + get(os, "class_names")
	if cta == "" && (style == "1" || style == "4" || style == "6" || style == "8") {
		cta = "WhatsApp Share"
	}
	style = sanitizeFileName(style)
	if !styleNames[style] {
		return ""
	}
	out := Comment + p.H.Action("ht_ctc_ah_before_fixed_position")
	out += "\t\t\t<div class=\"" + EscAttr(classes) + "\" \n\t\t\t\tstyle=\"display: none;\"\n\t\t\t\tdata-return_type=\"" + typ + "\" \n\t\t\t\t"
	field := func(name, value string) string { return "data-" + name + "=\"" + EscAttr(value) + "\" \n\t\t\t\t" }
	if typ == "group" {
		out += field("group_id", get(settings, "group_id"))
	} else {
		out += field("share_text", get(settings, "share_text"))
	}
	out += field("is_ga_enable", get(os, "is_ga_enable")) + field("is_fb_pixel", get(os, "is_fb_pixel")) + field("ga_ads", get(os, "ga_ads"))
	if typ == "share" {
		out += field("webandapi", get(settings, "webandapi"))
	}
	out += field("display_mobile", get(settings, "display_mobile")) + field("display_desktop", get(settings, "display_desktop")) +
		field("css", get(settings, "css")) + field("position", get(settings, "position")) +
		field("position_mobile", get(settings, "position_mobile")) + field("show_effect", get(os, "show_effect")) +
		p.ksesData(get(os, "data-attributes")) + "\t\t\t\t>\n\t\t\t\t"
	s := &scope{typ: typ, cta: &cta, side2: pos.side, mobile: mobile}
	if o.Isset("select_styles_issue") {
		out += "\t\t\t\t\t<div class=\"ht_ctc_desktop_" + typ + "\">" + p.styleIf(sanitizeFileName(get(settings, "style_desktop")), s) +
			"</div>\n\t\t\t\t\t<div class=\"ht_ctc_mobile_" + typ + "\">" + p.styleIf(sanitizeFileName(get(settings, "style_mobile")), s) +
			"</div>\n\t\t\t\t\t"
	} else {
		out += p.Style(style, s)
	}
	return out + "\t\t\t</div>\n\t\t\t\t" + p.H.Action("ht_ctc_ah_after_fixed_position")
}

// Group is HT_CTC_Group::group(), printed on wp_footer.
func (p *Plugin) Group() string {
	o := castArray(p.Option("ht_ctc_group"))
	others := p.stored("ht_ctc_othersettings")
	if o == nil || !o.Isset("group_id") || !p.Shown(o, p.queriedID()) {
		return ""
	}
	g := NewArray()
	g.Set("call_to_action", Str(p.translated(EscAttr(get(o, "call_to_action")), "call_to_action__group")))
	g.Set("class_names", Str("ht-ctc ht-ctc-group "))
	id := Intval(p.H.Call("get_the_ID"))
	level := p.pageLevel(id)
	groupID := EscAttr(get(o, "group_id"))
	if level.Isset("group_id") {
		groupID = EscAttr(get(level, "group_id"))
	}
	groupID = p.translated(groupID, "group_id__group")
	if groupID == "" {
		return ""
	}
	g.Set("group_id", Str(groupID))
	return p.fixedButton("group", o, others, g)
}

// Share is HT_CTC_Share::share(), printed on wp_footer.
func (p *Plugin) Share() string {
	o := castArray(p.Option("ht_ctc_share"))
	others := p.stored("ht_ctc_othersettings")
	if o == nil || !o.Isset("share_text") {
		return ""
	}
	text := p.translated(EscAttr(get(o, "share_text")), "share_text__share")
	if text == "" || !p.Shown(o, p.queriedID()) {
		return ""
	}
	s := NewArray()
	s.Set("share_text", Str(text))
	s.Set("call_to_action", Str(p.translated(EscHTML(get(o, "call_to_action")), "call_to_action__share")))
	s.Set("class_names", Str("ht-ctc ht-ctc-share"))
	pg := page{}
	if id := Intval(p.H.Call("get_the_ID")); id > 0 {
		pg.url = p.H.Call("get_permalink", IntV(id)).String()
		pg.title = p.postTitle(id)
	}
	if p.is("is_home") || !p.is("is_singular") {
		pg.url, pg.title = p.text("get_bloginfo", "url"), p.blogName()
	}
	s.Set("share_text", Str(placeholders(text, pg, p.blogName())))
	webandapi := "api"
	if o.Isset("webandapi") {
		webandapi = "webapi"
	}
	s.Set("webandapi", Str(webandapi))
	return p.fixedButton("share", o, others, s)
}
