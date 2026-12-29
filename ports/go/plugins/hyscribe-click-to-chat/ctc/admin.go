// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	_ "embed"
	"regexp"
	"strings"
)

// The settings page, its fields and the phone field's strings, as 4.49
// prints and answers them, recorded by reference/admin-data.php with the
// upgrade offers left out.
var (
	//go:embed data/page.html
	pageHTML string
	//go:embed data/fields.tsv
	fieldsTSV string
	//go:embed data/phone.json
	phoneJSON string
)

// SPAHook is the settings page's hook suffix, HT_CTC_Admin_Page_Scripts::SPA_HOOK.
const SPAHook = "toplevel_page_click-to-chat"

// Namespace is HT_CTC_Rest_API::get_namespace().
const Namespace = "click-to-chat-for-whatsapp/v1"

// MenuIcon is the menu's icon: the plugin's is a WhatsApp mark as an SVG
// data URI, which the host refuses, so the dashicon of the same mark.
const MenuIcon = "dashicons-whatsapp"

// Fields is HT_CTC_Admin_Settings_Fields of a group as get-fields names it
// (general-settings), the JSON wp_json_encode() gives; ok is false for a
// group with none. Two groups' fields follow the settings.
func (p *Plugin) Fields(group string) (string, bool) {
	variant := ""
	switch group {
	case "general-settings":
		if castArray(p.Option("ht_ctc_othersettings")).Isset("no-intl") {
			variant = "no-intl"
		}
	case "advanced-settings":
		o := castArray(p.Option("ht_ctc_greetings_options"))
		s := castArray(p.Option("ht_ctc_greetings_settings"))
		template, init := attr(o, "greetings_template", ""), attr(s, "g_init", "")
		if template != "" && template != "no" && (init == "open" || init == "default") {
			variant = "warning"
		}
	}
	prefix := group + "\t" + variant + "\t"
	for _, line := range strings.Split(fieldsTSV, "\n") {
		if strings.HasPrefix(line, prefix) {
			return line[len(prefix):], true
		}
	}
	return "", false
}

func checked(on bool) string {
	if on {
		return " checked='checked'"
	}
	return ""
}

// replaceAfter replaces the first old after the first mark in s.
func replaceAfter(s, mark, old, new string) string {
	i := strings.Index(s, mark)
	if i < 0 {
		return s
	}
	j := strings.Index(s[i:], old)
	if j < 0 {
		return s
	}
	return s[:i+j] + new + s[i+j+len(old):]
}

// AdminPage is HT_CTC_Admin_Settings_Page::display().
func (p *Plugin) AdminPage() string {
	if !p.H.Call("current_user_can", Str("manage_options")).Truthy() {
		return ""
	}
	settings := castArray(p.Option("ht_ctc_admin_settings"))
	theme := get(settings, "theme")
	if !settings.Isset("theme") {
		theme = "light"
	}
	out := pageHTML
	for _, t := range []string{"light", "dark", "system"} {
		base := `value="` + t + `" `
		out = strings.Replace(out, base+checked(t == "light")+" />", base+checked(theme == t)+" />", 1)
	}
	out = strings.Replace(out, `[auto_save]" `+"  value", `[auto_save]" `+checked(get(settings, "auto_save") == "1")+"  value", 1)
	os := castArray(p.Option("ht_ctc_othersettings"))
	for _, f := range []string{"group", "share"} {
		if os.Isset("enable_" + f) {
			out = replaceAfter(out, `data-watch="#enable_`+f+`"`, `class="ctc_init_display_none"`, "")
		}
	}
	const mark = "window.ht_ctc_fields_general_settings = "
	if i := strings.Index(out, mark); i >= 0 {
		start := i + len(mark)
		end := start + strings.Index(out[start:], ";\n")
		fields, _ := p.Fields("general-settings")
		out = out[:start] + fields + out[end:]
	}
	return out
}

// ThemeScript is add_theme_script() on admin_head.
func (p *Plugin) ThemeScript() string {
	script := ""
	switch p.adminTheme() {
	case "system":
		script = "if(window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches){document.documentElement.setAttribute('data-theme', 'dark');}"
	case "dark":
		script = "document.documentElement.setAttribute('data-theme', 'dark');"
	default:
		return ""
	}
	return "<script>\n" + script + "\n</script>\n"
}

var keyChars = regexp.MustCompile(`[^a-z0-9_\-]`)

// adminTheme is get_admin_theme().
func (p *Plugin) adminTheme() string {
	settings := castArray(p.Option("ht_ctc_admin_settings"))
	theme := "light"
	if settings.Isset("theme") {
		theme = keyChars.ReplaceAllString(strings.ToLower(get(settings, "theme")), "")
	}
	switch theme {
	case "light", "dark", "system":
		return theme
	}
	return "light"
}

var localeTag = regexp.MustCompile(`^[a-z]{2,3}(?:-[a-z0-9]+)*$`)

func allOf(s string, n int, in func(byte) bool) bool {
	if len(s) != n {
		return false
	}
	for i := 0; i < n; i++ {
		if !in(s[i]) {
			return false
		}
	}
	return true
}

func isLower(c byte) bool { return c >= 'a' && c <= 'z' }

// PhoneLocale is HT_CTC_Phone_Field::locale(): the language tag (language,
// script and region) and the offered strings' code, "" for English.
func PhoneLocale(wpLocale string) (tag, code string) {
	lang := strings.ToLower(strings.ReplaceAll(wpLocale, "_", "-"))
	if !localeTag.MatchString(lang) {
		return "en", ""
	}
	parts := strings.Split(lang, "-")
	tag = parts[0]
	i := 1
	if i < len(parts) && allOf(parts[i], 4, isLower) {
		tag += "-" + parts[i]
		i++
	}
	if i < len(parts) && (allOf(parts[i], 2, isLower) || allOf(parts[i], 3, isDigit)) {
		tag += "-" + parts[i]
	}
	all, _ := DecodeJSON(phoneJSON, true)
	offered := map[string]bool{}
	for _, v := range castArray(valueOf(all.A, "locales")).Values() {
		offered[v.String()] = true
	}
	for cur := lang; cur != ""; {
		if offered[cur] {
			code = cur
			break
		}
		i := strings.LastIndex(cur, "-")
		if i < 0 {
			break
		}
		cur = cur[:i]
	}
	if code == "en" {
		code = ""
	}
	return tag, code
}

// phoneStrings is HT_CTC_Phone_Field::locale_strings(): an empty array
// where the locale has none.
func phoneStrings(code string) Value {
	if code != "" {
		all, _ := DecodeJSON(phoneJSON, true)
		if v, ok := castArray(valueOf(all.A, "strings")).Get(code); ok {
			return v
		}
	}
	return ArrV(NewArray())
}

func pair(kv ...Value) *Array {
	a := NewArray()
	for i := 0; i+1 < len(kv); i += 2 {
		a.Set(kv[i].S, kv[i+1])
	}
	return a
}

// AdminVar is build_localize_data(), ht_ctc_admin_var, with the nonces the
// host made.
func (p *Plugin) AdminVar(restNonce, adminNonce string) Value {
	const ver = "?ver=" + Version
	url := func(path string) string { return p.text("plugins_url", path) }
	module := func(path string) Value { return Str(url("new/admin2/assets/min/js/modules/"+path) + ver) }
	locale := p.text("get_user_locale")
	tag, code := PhoneLocale(locale)

	initial, lists, revisions := NewArray(), NewArray(), NewArray()
	for _, group := range GroupNames() {
		initial.Set(group, p.Option(group))
		revisions.Set(group, Str(p.Revision(group)))
		if l := ListPaths(group); l.Len() > 0 {
			lists.Set(group, ArrV(l))
		}
	}
	dir := url("new/tools/phone-field/intl-tel-input/")
	tabs := func(t ...string) Value {
		a := NewArray()
		for _, s := range t {
			a.Append(Str(s))
		}
		return ArrV(a)
	}
	route := func(path string) Value {
		return Str(p.escURLRaw(p.text("rest_url", Namespace+"/"+path)))
	}
	gmt := p.H.Call("get_option", Str("gmt_offset"))
	ctc := pair(
		Str("version"), Str(Version),
		Str("locale"), Str(locale),
		Str("initialSettings"), ArrV(initial),
		Str("listPaths"), ArrV(lists),
		Str("revisions"), ArrV(revisions),
		Str("paths"), ArrV(pair(
			Str("plugin_url"), Str(url("")+"/"),
			Str("front_css"), Str(url("new/inc/assets/css/main.css")+ver),
			Str("ajaxurl"), Str(p.text("admin_url", "admin-ajax.php")),
			Str("phoneInput"), ArrV(pair(
				Str("intlTelInput"), Str(dir+"js/intlTelInput.esm.min.js"+ver),
				Str("intlTelInputUtils"), Str(dir+"js/utils.js"+ver),
				Str("version"), Str("29.1.2"),
				Str("locale"), Str(tag),
				Str("uiStrings"), phoneStrings(code),
			)),
		)),
		Str("api"), ArrV(pair(Str("settings"), ArrV(pair(Str("save"), route("save-settings/"), Str("getFields"), route("get-fields/"))))),
		Str("wprest_nonce"), Str(restNonce),
		Str("nonce"), Str(adminNonce),
		Str("i18n"), ArrV(pair(
			Str("save"), Str("Save"),
			Str("saved"), Str("Settings saved successfully."),
			Str("error"), Str("Error saving settings."),
			Str("delete"), Str("Are you sure you want to delete this?"),
			Str("deleteSuccess"), Str("Deleted successfully."),
			Str("deleteError"), Str("Error deleting."),
		)),
		Str("theme"), Str(p.adminTheme()),
		Str("preview"), ArrV(pair(
			Str("templatesBasePath"), Str(url("new/admin2/assets/min/js/modules/preview/templates/")),
			Str("site"), Str(p.blogName()),
			Str("wpTzOffset"), gmt,
			Str("homeUrl"), Str(p.text("home_url", "/")),
		)),
		Str("modulesPath"), ArrV(pair(
			Str("phoneInput"), ArrV(pair(Str("path"), module("logic/PhoneInput.js"), Str("method"), Str("initPhoneInput"), Str("arg"), Str("intl_number"))),
			Str("displaySettings"), ArrV(pair(Str("path"), module("logic/DisplaySettings.js"),
				Str("tabs"), tabs("display-settings", "group-settings", "share-settings"), Str("method"), Str("initDisplaySettings"), Str("delay"), IntV(5000))),
			Str("repeater"), ArrV(pair(Str("path"), module("managers/RepeaterManager.js"),
				Str("selector"), Str(".ctc_repeater_add_button, .ctc-remove-button"),
				Str("tabs"), tabs("general-settings", "greetings-settings", "display-settings", "analytics-settings"), Str("managerId"), Str("repeater"))),
			Str("actions"), ArrV(pair(Str("path"), module("logic/Actions.js"), Str("tabs"), tabs("advanced-settings"),
				Str("method"), Str("initActions"), Str("delay"), IntV(5000))),
			Str("preview"), ArrV(pair(Str("path"), module("managers/PreviewManager.js"), Str("managerId"), Str("preview"), Str("delay"), IntV(1000))),
			Str("editor"), ArrV(pair(Str("path"), module("components/layouts/BlockEditorTinymce.js"),
				Str("tabs"), tabs("greetings-settings", "woo-overwrite-settings"), Str("rendererId"), Str("block_editor_tinymce"))),
		)),
	)
	return p.H.Filter("ht_ctc_fh_admin_var", ArrV(ctc))
}

// AdminData is the inline script that defines ht_ctc_admin_var.
func AdminData(v Value) string {
	raw, ok := EncodeJSONHex(v)
	if !ok {
		raw = "{}"
	}
	return "var ht_ctc_admin_var = " + raw + ";"
}
