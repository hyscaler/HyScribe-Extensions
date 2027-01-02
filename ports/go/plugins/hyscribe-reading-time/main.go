// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Reading Time: Reading Time WP 2.0.18's estimated reading time, its
// shortcode, content and excerpt filters, and its settings page. The plugin's
// own logic is in package rt; this file wires it to the host.
//
// SDK 0.8 wires: activation (defaults), the settings page under
// Settings > Reading Time WP, the Settings link on the Plugins screen, the
// [rt_reading_time] shortcode, and the the_content and get_the_excerpt filters.
package main

import (
	"hyscribe-reading-time/hs"
	"hyscribe-reading-time/rt"
)

const (
	pluginFile = "reading-time-wp/rt-reading-time.php"
	pageHook   = "settings_page_" + rt.PageSlug
)

// Callback numbers, the same in every instance.
const (
	cbShortcode uint32 = iota
	cbContent
	cbExcerpt
	cbSettingsLink
	cbPage
	cbLoad
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:     register,
		Activate: activate,
		Callbacks: []hs.Callback{
			cbShortcode:    shortcode,
			cbContent:      contentFilter,
			cbExcerpt:      excerptFilter,
			cbSettingsLink: settingsLink,
			cbPage:         page,
			cbLoad:         load,
		},
	})
}

func register() error {
	steps := []func() error{
		// [rt_reading_time] shortcode.
		func() error { return hs.AddShortcode("rt_reading_time", cbShortcode) },
		// Content and excerpt filters are always registered; the callbacks
		// check the before_content / before_excerpt settings at runtime.
		func() error { return hs.AddFilter("the_content", cbContent, 10, 1) },
		func() error { return hs.AddFilter("get_the_excerpt", cbExcerpt, 1000, 1) },
		// Settings link on the Plugins screen.
		func() error {
			return hs.AddFilter("plugin_action_links_"+pluginFile, cbSettingsLink, 10, 1)
		},
		// Settings page under Settings.
		func() error {
			return hs.AddOptionsPage(
				"Reading Time WP Settings", "Reading Time WP",
				"manage_options", rt.PageSlug, cbPage,
			)
		},
		// Form save runs before the page renders.
		func() error { return hs.AddAction("load-"+pageHook, cbLoad, 10, 0) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// fromHost converts a host value to a string.
func fromHost(v hs.Value) string {
	switch v.F0 {
	case hs.KindText:
		return v.F3
	case hs.KindJSON:
		return v.F3
	case hs.KindInt:
		return intStr(v.F1)
	case hs.KindBool:
		if v.F1 != 0 {
			return "1"
		}
		return ""
	case hs.KindFloat:
		return intStr(int64(v.F2))
	}
	return ""
}

func intStr(n int64) string {
	if n == 0 {
		return "0"
	}
	s := ""
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}

func hostText(name string, args ...hs.Value) string {
	v, err := hs.Get(name, args...)
	if err != nil {
		return ""
	}
	return fromHost(v)
}

// wpKses filters HTML through the host's wp_kses with the plugin's allowed
// tags (br, em, b, strong with no attributes).
func wpKses(s string) string {
	return hostText("wp_kses", hs.Text(s), hs.JSON(rt.KsesAllowed))
}

// hostStripShortcodes calls the host's strip_shortcodes().
func hostStripShortcodes(s string) string {
	return hostText("strip_shortcodes", hs.Text(s))
}

// stripShortcodesFunc returns the strip function when shortcodes should be
// stripped (includeShortcodes is false), or nil to keep them.
func stripShortcodesFunc(includeShortcodes bool) func(string) string {
	if includeShortcodes {
		return nil
	}
	return hostStripShortcodes
}

// hostStripTags calls the host's wp_strip_all_tags().
func hostStripTags(s string) string {
	return hostText("wp_strip_all_tags", hs.Text(s))
}

func hostInt(name string, args ...hs.Value) int64 {
	v, err := hs.Get(name, args...)
	if err != nil {
		return 0
	}
	if v.F0 == hs.KindInt {
		return v.F1
	}
	return 0
}

// getSettings reads the plugin settings from the option, with defaults.
func getSettings() rt.Settings {
	if v, ok := hs.GetOption(rt.OptionName); ok {
		return rt.ParseSettings(fromHost(v))
	}
	return rt.DefaultSettings()
}

// shortcode handles [rt_reading_time label="..." postfix="..." postfix_singular="..." post_id="..."]
func shortcode(args []hs.Value) (hs.Value, error) {
	settings := getSettings()

	// Parse shortcode attributes. The host passes them as the first argument.
	label := ""
	postfix := ""
	postfixSingular := ""
	postID := int64(0)

	if len(args) > 0 {
		atts := rt.ParsePostData(fromHost(args[0]))
		if v, ok := atts["label"]; ok {
			label = v
		}
		if v, ok := atts["postfix"]; ok {
			postfix = v
		}
		if v, ok := atts["postfix_singular"]; ok {
			postfixSingular = v
		}
		if v, ok := atts["post_id"]; ok && v != "" {
			for _, c := range v {
				if c >= '0' && c <= '9' {
					postID = postID*10 + int64(c-'0')
				}
			}
		}
	}

	// If post_id was specified and exists, use it; otherwise use current post.
	// get_post_status is not served; use get_post_field("post_status") instead.
	if postID > 0 {
		status := hostText("get_post_field", hs.Text("post_status"), hs.Int(postID))
		if status == "" {
			postID = hostInt("get_the_ID")
		}
	} else {
		postID = hostInt("get_the_ID")
	}

	content := hostText("get_post_field", hs.Text("post_content"), hs.Int(postID))
	readingTime := rt.CalculateReadingTime(content, settings.WPM, settings.ExcludeImages, stripShortcodesFunc(settings.IncludeShortcodes), hostStripTags)

	calculatedPostfix := rt.AddPostfix(readingTime, postfixSingular, postfix)
	output := rt.GenerateOutput(wpKses(label), readingTime, wpKses(calculatedPostfix), "")

	return hs.Text(output), nil
}

// contentFilter prepends reading time before the_content.
func contentFilter(args []hs.Value) (hs.Value, error) {
	content := ""
	if len(args) > 0 {
		content = fromHost(args[0])
	}

	settings := getSettings()
	if !settings.BeforeContent {
		return hs.Text(content), nil
	}

	// get_post_type is not served; use get_post_field("post_type") instead.
	postID := hostInt("get_the_ID")
	postType := hostText("get_post_field", hs.Text("post_type"), hs.Int(postID))
	if !settings.PostTypes[postType] {
		return hs.Text(content), nil
	}

	rawContent := hostText("get_post_field", hs.Text("post_content"), hs.Int(postID))
	readingTime := rt.CalculateReadingTime(rawContent, settings.WPM, settings.ExcludeImages, stripShortcodesFunc(settings.IncludeShortcodes), hostStripTags)

	calculatedPostfix := rt.AddPostfix(readingTime, settings.PostfixSingular, settings.Postfix)
	output := rt.GenerateOutput(wpKses(settings.Label), readingTime, wpKses(calculatedPostfix), "block")

	return hs.Text(output + content), nil
}

// excerptFilter prepends reading time before get_the_excerpt.
func excerptFilter(args []hs.Value) (hs.Value, error) {
	content := ""
	if len(args) > 0 {
		content = fromHost(args[0])
	}

	settings := getSettings()
	if !settings.BeforeExcerpt {
		return hs.Text(content), nil
	}

	// get_post_type is not served; use get_post_field("post_type") instead.
	postID := hostInt("get_the_ID")
	postType := hostText("get_post_field", hs.Text("post_type"), hs.Int(postID))
	if !settings.PostTypes[postType] {
		return hs.Text(content), nil
	}

	rawContent := hostText("get_post_field", hs.Text("post_content"), hs.Int(postID))
	readingTime := rt.CalculateReadingTime(rawContent, settings.WPM, settings.ExcludeImages, stripShortcodesFunc(settings.IncludeShortcodes), hostStripTags)

	calculatedPostfix := rt.AddPostfix(readingTime, settings.PostfixSingular, settings.Postfix)
	output := rt.GenerateOutput(wpKses(settings.Label), readingTime, wpKses(calculatedPostfix), "block")

	return hs.Text(output + content), nil
}

// settingsLink appends the Settings link to the plugin's action links.
// The host sends a JSON object keyed by action name (e.g. {"deactivate":"..."}).
func settingsLink(args []hs.Value) (hs.Value, error) {
	raw := ""
	if len(args) > 0 {
		raw = trimWS(fromHost(args[0]))
	}
	link := jsonEsc(rt.SettingsLink())
	if raw == "" || raw == "{}" {
		return hs.JSON(`{"settings":"` + link + `"}`), nil
	}
	// Prepend: the original uses array_unshift, so Settings comes first.
	if len(raw) > 1 && raw[len(raw)-1] == '}' {
		return hs.JSON(`{"settings":"` + link + `",` + raw[1:]), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == ']' {
		return hs.JSON(`["` + link + `",` + raw[1:]), nil
	}
	return hs.JSON(`{"settings":"` + link + `"}`), nil
}

func trimWS(s string) string {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	j := len(s)
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '\n' || s[j-1] == '\r') {
		j--
	}
	return s[i:j]
}

func jsonEsc(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			out = append(out, '\\', '"')
		case '\\':
			out = append(out, '\\', '\\')
		case '\n':
			out = append(out, '\\', 'n')
		default:
			out = append(out, s[i])
		}
	}
	return string(out)
}

// saved is what the load action stored for the page callback.
var saved string

// load handles the form submission before the settings page renders.
func load([]hs.Value) (hs.Value, error) {
	if !hs.Can("manage_options") {
		return hs.Null(), nil
	}
	raw := hs.PostJSON()
	if raw == "" || raw == "{}" {
		return hs.Null(), nil
	}
	post := rt.ParsePostData(raw)
	if post["rt_reading_time_hidden"] != "Y" {
		return hs.Null(), nil
	}
	// Verify nonce: abort the save when the check fails.
	if ok, _ := hs.Get("check_admin_referer", hs.Text(rt.NonceName), hs.Text("_wpnonce")); fromHost(ok) == "" {
		return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
	}
	s := rt.SaveSettings(post)
	if s != nil {
		newJSON := rt.SettingsJSON(s)
		// Merge into stored option to preserve unknown keys.
		storedJSON := ""
		if v, ok := hs.GetOption(rt.OptionName); ok {
			storedJSON = fromHost(v)
		}
		merged := rt.MergeJSON(storedJSON, newJSON)
		if err := hs.UpdateOption(rt.OptionName, hs.JSON(merged)); err != nil {
			return hs.Null(), err
		}
		saved = "saved"
	}
	return hs.Null(), nil
}

// page renders the settings page.
func page([]hs.Value) (hs.Value, error) {
	settings := getSettings()
	nonceField := hs.NonceField(rt.NonceName)
	html := rt.RenderPage(&settings, saved, nonceField, rt.DefaultPostTypes)
	saved = ""
	return hs.Text(html), nil
}

func activate() error {
	if _, ok := hs.GetOption(rt.OptionName); ok {
		return nil
	}
	return hs.AddOption(rt.OptionName, hs.JSON(rt.DefaultsJSON))
}
