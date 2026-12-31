// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Custom CSS: Simple Custom CSS 4.0.7's custom CSS injection, its
// admin page under Appearance > Custom CSS, and the plugin settings link.
// The plugin's own logic is in package cc; this file wires it to the host.
//
// SDK 0.8 wires: activation, the admin page under Appearance > Custom CSS,
// the wp_head action to output CSS, and the Settings link on the Plugins screen.
package main

import (
	"hyscribe-custom-css/cc"
	"hyscribe-custom-css/hs"
)

const (
	pluginFile = "simple-custom-css/simple-custom-css.php"
	pageHook   = "appearance_page_" + cc.PageSlug
)

const (
	cbHead uint32 = iota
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
			cbHead:         head,
			cbSettingsLink: settingsLink,
			cbPage:         page,
			cbLoad:         load,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddAction("wp_head", cbHead, 101, 0) },
		func() error {
			return hs.AddFilter("plugin_action_links_"+pluginFile, cbSettingsLink, 10, 1)
		},
		func() error {
			return hs.AddThemePage(
				"Simple Custom CSS", "Custom CSS",
				"edit_theme_options", cc.PageSlug, cbPage,
			)
		},
		func() error { return hs.AddAction("load-"+pageHook, cbLoad, 10, 0) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func fromHost(v hs.Value) string {
	switch v.F0 {
	case hs.KindText:
		return v.F3
	case hs.KindJSON:
		return v.F3
	case hs.KindInt:
		return itoa64(v.F1)
	case hs.KindBool:
		if v.F1 != 0 {
			return "1"
		}
		return ""
	case hs.KindFloat:
		return itoa64(int64(v.F2))
	}
	return ""
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func getCSS() string {
	if v, ok := hs.GetOption(cc.OptionName); ok {
		return cc.ParseCSS(fromHost(v))
	}
	return ""
}

// head outputs the custom CSS in a <style> tag in wp_head.
func head([]hs.Value) (hs.Value, error) {
	css := getCSS()
	html := cc.RenderStyle(css)
	return hs.Text(html), nil
}

// settingsLink appends the "Add CSS" link to plugin action links.
// The host sends a JSON object ({"deactivate":"..."}), not an array.
func settingsLink(args []hs.Value) (hs.Value, error) {
	raw := ""
	if len(args) > 0 {
		raw = trimJSON(fromHost(args[0]))
	}
	link := jsonEsc(cc.SettingsLink())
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

func trimJSON(s string) string {
	i, j := 0, len(s)
	for i < j && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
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
		case '\r':
			out = append(out, '\\', 'r')
		case '\t':
			out = append(out, '\\', 't')
		default:
			if s[i] < 0x20 {
				out = append(out, '\\', 'u', '0', '0',
					"0123456789abcdef"[s[i]>>4],
					"0123456789abcdef"[s[i]&0xf])
			} else {
				out = append(out, s[i])
			}
		}
	}
	return string(out)
}

var saved string

func load([]hs.Value) (hs.Value, error) {
	if !hs.Can("edit_theme_options") {
		return hs.Null(), nil
	}
	raw := hs.PostJSON()
	if raw == "" || raw == "{}" {
		return hs.Null(), nil
	}
	post := cc.ParsePostData(raw)
	if post["sccss_save"] != "1" {
		return hs.Null(), nil
	}
	if ok, _ := hs.Get("check_admin_referer", hs.Text(cc.NonceName), hs.Text("_wpnonce")); fromHost(ok) == "" {
		return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
	}
	css := post["sccss_content"]
	json := cc.SettingsJSON(css)
	if err := hs.UpdateOption(cc.OptionName, hs.JSON(json)); err != nil {
		return hs.Null(), err
	}
	saved = "saved"
	return hs.Null(), nil
}

func page([]hs.Value) (hs.Value, error) {
	css := getCSS()
	nonceField := hs.NonceField(cc.NonceName)
	html := cc.RenderPage(css, saved, nonceField)
	saved = ""
	return hs.Text(html), nil
}

func activate() error {
	if _, ok := hs.GetOption(cc.OptionName); ok {
		return nil
	}
	return hs.AddOption(cc.OptionName, hs.JSON(`{"sccss-content":""}`))
}
