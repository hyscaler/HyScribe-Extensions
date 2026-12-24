// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

// pairs is a list of key and value pairs, as the analytics settings keep
// their event parameters.
func pairs(kv ...string) Value {
	list := NewArray()
	for i := 0; i+1 < len(kv); i += 2 {
		pair := NewArray()
		pair.Set("key", Str(kv[i]))
		pair.Set("value", Str(kv[i+1]))
		list.Append(ArrV(pair))
	}
	return ArrV(list)
}

// mergeOver is array_merge( $values, $db ) of a stored option.
func mergeOver(values *Array, db Value) *Array {
	out := values.Copy()
	if db.K != Arr {
		return out
	}
	for i := 0; i < db.A.Len(); i++ {
		k, v := db.A.At(i)
		if k.IsInt {
			out.Append(v)
			continue
		}
		out.SetKey(k, v)
	}
	return out
}

func (p *Plugin) update(name string, v *Array) {
	p.H.Call("update_option", Str(name), ArrV(v))
	p.cache[name] = ArrV(v)
}

// Activate is what HT_CTC_DB does when the plugin is activated: the
// defaults of the chat and other settings merged under what is stored,
// and the plugin's details. The upgrades of HT_CTC_Update_DB and the
// migration from the earlier interface are left out, as a site this
// replaces already runs 4.49.
func (p *Plugin) Activate(now int64) {
	details := p.stored("ht_ctc_plugin_details")
	fresh := !details.Isset("version")

	os := NewArray()
	for _, kv := range [][2]string{{"an_type", "no-animation"}, {"an_delay", "0"}, {"an_itr", "1"},
		{"show_effect", "no-show-effects"}, {"amp", "1"}} {
		os.Set(kv[0], Str(kv[1]))
	}
	if fresh {
		os.Set("show_effect", Str("corner"))
		os.Set("g_an", Str("ga4"))
		os.Set("g_an_event_name", Str("click to chat"))
		os.Set("g_an_params", pairs("number", "{number}", "title", "{title}", "url", "{url}"))
		os.Set("gtm", Str("1"))
		os.Set("gtm_event_name", Str("Click to Chat"))
		os.Set("gtm_params", pairs("type", "chat", "number", "{number}", "title", "{title}", "url", "{url}", "ref", "dataLayer push"))
		os.Set("fb_pixel", Str("1"))
		os.Set("pixel_event_type", Str("trackCustom"))
		os.Set("pixel_custom_event_name", Str("Click to Chat by HoliThemes"))
		os.Set("pixel_standard_event_name", Str("Lead"))
		os.Set("pixel_params", pairs("Category", "Click to Chat for WhatsApp", "ID", "{number}", "Title", "{title}", "URL", "{url}"))
	}
	p.update("ht_ctc_othersettings", mergeOver(os, p.option("ht_ctc_othersettings")))

	chat := NewArray()
	for _, kv := range [][2]string{{"cc", ""}, {"num", ""}, {"number", ""}, {"pre_filled", ""}, {"call_to_action", "WhatsApp us"},
		{"style_desktop", "2"}, {"style_mobile", "2"}, {"side_1", "bottom"}, {"side_1_value", "15px"}, {"side_2", "right"},
		{"side_2_value", "15px"}} {
		chat.Set(kv[0], Str(kv[1]))
	}
	stored := p.stored("ht_ctc_chat_options")
	if !stored.Isset("mobile_side_1_value") && !stored.Isset("mobile_side_2_value") {
		chat.Set("mobile_side_1", Str(attr(stored, "side_1", "bottom")))
		chat.Set("mobile_side_1_value", Str(attr(stored, "side_1_value", "10px")))
		chat.Set("mobile_side_2", Str(attr(stored, "side_2", "right")))
		chat.Set("mobile_side_2_value", Str(attr(stored, "side_2_value", "10px")))
	}
	if fresh {
		chat.Set("same_settings", Str("1"))
		chat.Set("display_desktop", Str("show"))
		chat.Set("display_mobile", Str("show"))
		display := NewArray()
		display.Set("global_display", Str("show"))
		chat.Set("display", ArrV(display))
	}
	p.update("ht_ctc_chat_options", mergeOver(chat, p.option("ht_ctc_chat_options")))

	d := NewArray()
	d.Set("version", Str(Version))
	d.Set("first_version", Str(Version))
	for _, k := range []string{"first_install_time", "v3", "v3_3_3", "v3_3_5", "v3_23", "v3_31", "v4_34", "v4_36", "v4_41"} {
		d.Set(k, IntV(now))
	}
	d = mergeOver(d, p.option("ht_ctc_plugin_details"))
	d.Set("version", Str(Version))
	p.update("ht_ctc_plugin_details", d)
}

// uninstalled are the options HT_CTC_Register::uninstall() deletes by
// name, then those its LIKE 'ht_ctc_s%' and 'ht_ctc_g%' match among the
// plugin's settings groups.
var uninstalled = []string{"ht_ctc_chat_options", "ht_ctc_plugin_details", "ht_ctc_group", "ht_ctc_othersettings", "ccw_options",
	"ccw_options_cs", "ht_ccw_ga", "ht_ccw_fb", "ccw_plugin_details", "ht_ctc_admin_pages", "ht_ctc_cs_options", "ht_ctc_code_blocks",
	"ht_ctc_woo_options", "ht_ctc_admin_settings", "ht_ctc_notices", "ht_ctc_one_time",
	"ht_ctc_s1", "ht_ctc_s2", "ht_ctc_s3", "ht_ctc_s3_1", "ht_ctc_s4", "ht_ctc_s5", "ht_ctc_s6", "ht_ctc_s7", "ht_ctc_s7_1",
	"ht_ctc_s8", "ht_ctc_s99", "ht_ctc_share", "ht_ctc_switch", "ht_ctc_greetings_options", "ht_ctc_greetings_settings",
	"ht_ctc_greetings_1", "ht_ctc_greetings_2"}

// Uninstall is HT_CTC_Register::uninstall(): the options it names when
// the "delete settings" option is set; the options to delete.
func (p *Plugin) Uninstall() []string {
	if !p.stored("ht_ctc_othersettings").Isset("delete_options") {
		return nil
	}
	return uninstalled
}
