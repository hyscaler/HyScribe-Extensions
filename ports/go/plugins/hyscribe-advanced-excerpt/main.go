// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Advanced Excerpt: Advanced Excerpt 4.5's excerpt control, its
// settings page and shortcode. The plugin's own logic is in package ae;
// this file wires it to the host.
//
// SDK 0.8 wires: activation (defaults), the settings page under
// Settings > Excerpt, the get_the_excerpt and the_content filters,
// the [advanced_excerpt_text] shortcode, and the plugin settings link.
package main

import (
	"strings"

	"hyscribe-advanced-excerpt/ae"
	"hyscribe-advanced-excerpt/hs"
)

const (
	pluginFile = "advanced-excerpt/advanced-excerpt.php"
	pageHook   = "settings_page_" + ae.PageSlug
)

const (
	cbExcerpt uint32 = iota
	cbContent
	cbSettingsLink
	cbPage
	cbLoad
	cbShortcode
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:     register,
		Activate: activate,
		Callbacks: []hs.Callback{
			cbExcerpt:      excerptFilter,
			cbContent:      contentFilter,
			cbSettingsLink: settingsLink,
			cbPage:         page,
			cbLoad:         load,
			cbShortcode:    shortcode,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddFilter("get_the_excerpt", cbExcerpt, 10, 1) },
		func() error { return hs.AddFilter("the_content", cbContent, 10, 1) },
		func() error {
			return hs.AddFilter("plugin_action_links_"+pluginFile, cbSettingsLink, 10, 1)
		},
		func() error {
			return hs.AddOptionsPage(
				"Advanced Excerpt Options", "Excerpt",
				"manage_options", ae.PageSlug, cbPage,
			)
		},
		func() error { return hs.AddAction("load-"+pageHook, cbLoad, 10, 0) },
		func() error { return hs.AddShortcode("advanced_excerpt_text", cbShortcode) },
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
		return intStr64(v.F1)
	case hs.KindBool:
		if v.F1 != 0 {
			return "1"
		}
		return ""
	case hs.KindFloat:
		return intStr64(int64(v.F2))
	}
	return ""
}

func hostText(name string, args ...hs.Value) string {
	v, err := hs.Get(name, args...)
	if err != nil {
		return ""
	}
	return fromHost(v)
}

func getSettings() ae.Settings {
	if v, ok := hs.GetOption(ae.OptionName); ok {
		return ae.ParseSettings(fromHost(v))
	}
	return ae.DefaultSettings()
}

func hostBalanceTags(s string) string {
	v, err := hs.Get("force_balance_tags", hs.Text(s))
	if err != nil {
		return s
	}
	return fromHost(v)
}

// hostKses passes a saved value through wp_kses_post so a stored script
// cannot run on every listing page. Returns "" on host failure rather than
// the saved string, so a stored script never runs when the host is unwell.
func hostKses(s string) string {
	v, err := hs.Get("wp_kses_post", hs.Text(s))
	if err != nil {
		return ""
	}
	return fromHost(v)
}

// isExcluded checks if the current page type is in the exclude_pages list.
// The saved values are page kinds like "home", "feed", "search", "author",
// "category", "tag", matched against WordPress conditionals.
// Returns false on host errors so content is left alone, not silently cut.
func isExcluded(s *ae.Settings) bool {
	if len(s.ExcludePages) == 0 {
		return false
	}
	for _, p := range s.ExcludePages {
		if cond, ok := ae.ExcludeConditionals[p]; ok {
			match, err := hs.IsErr(cond)
			if err != nil {
				return false
			}
			if match {
				return true
			}
		}
	}
	return false
}

// excerptFilter handles get_the_excerpt.
func excerptFilter(args []hs.Value) (hs.Value, error) {
	content := ""
	if len(args) > 0 {
		content = fromHost(args[0])
	}
	s := getSettings()
	if !s.TheExcerpt || isExcluded(&s) {
		return hs.Text(content), nil
	}
	return hs.Text(filterExcerpt(content, &s)), nil
}

// contentFilter handles the_content.
func contentFilter(args []hs.Value) (hs.Value, error) {
	content := ""
	if len(args) > 0 {
		content = fromHost(args[0])
	}
	s := getSettings()
	if !s.TheContent || isExcluded(&s) {
		return hs.Text(content), nil
	}

	// Skip on singular pages; if the host refuses the conditional, leave
	// the content alone rather than cutting it on a single post.
	singular, singularErr := hs.IsErr("is_singular")
	if singularErr != nil {
		return hs.Text(content), nil
	}
	if singular {
		return hs.Text(content), nil
	}

	// Check the_content_no_break option
	if s.TheContentNoBreak {
		postContent := hostText("get_post_field", hs.Text("post_content"), hs.Int(hostInt("get_the_ID")))
		if strings.Contains(postContent, "<!--more-->") {
			return hs.Text(content), nil
		}
	}

	return hs.Text(filterExcerpt(content, &s)), nil
}

func filterExcerpt(content string, s *ae.Settings) string {
	// Build the excerpt from the content the filter receives: it already has
	// rendered blocks, respects the "more" tag, and for password-protected
	// posts it holds the password form instead of the stored text.
	postID := hostInt("get_the_ID")
	text := content
	if text == "" {
		return content
	}

	// Use custom excerpt if no_custom_from_custom is set, but never for
	// password-protected posts: the filter content already holds the
	// password form, and get_post_field would leak the stored excerpt.
	// Treat a host error as "password required" (safe side): on v0.2.13
	// the host does not answer post_password_required for plugins, so
	// this path has no effect until the host serves it.
	passwordRequired, pwErr := hs.IsErr("post_password_required")
	if ae.MayUseCustomExcerpt(s.NoCustom, s.NoCustomFromCustom, passwordRequired, pwErr) {
		customExcerpt := hostText("get_post_field", hs.Text("post_excerpt"), hs.Int(postID))
		if strings.TrimSpace(customExcerpt) != "" {
			text = customExcerpt
		}
	}

	// If not ignoring custom excerpts and content is non-empty
	if content != "" && !s.NoCustom {
		if !s.NoCustomFromCustom {
			if s.LinkOnCustomExcerpt && s.AddLink {
				permalink := hostText("esc_url", hs.Text(hostText("get_permalink", hs.Int(postID))))
				title := ae.EscHTML(hostText("get_post_field", hs.Text("post_title"), hs.Int(postID)))
				return ae.TextAddMore(content, "", hostKses(s.ReadMore), permalink, title, s.LinkNewTab, s.LinkScreenReader)
			}
			return content
		}
	}

	// Strip shortcodes via the host's strip_shortcodes.
	if s.NoShortcode {
		if stripped, err := hs.Get("strip_shortcodes", hs.Text(text)); err == nil {
			text = fromHost(stripped)
		}
	}

	// Replace CDATA end sequence
	text = strings.ReplaceAll(text, "]]>", "]]&gt;")

	// Strip tags based on settings
	if s.AllowedTagsOption == "remove_all_tags_except" {
		text = ae.StripTags(text, s.AllowedTags)
	}

	textBeforeTrimming := text

	// Create the excerpt, using the host's force_balance_tags.
	text = ae.TextExcerpt(text, s.Length, s.LengthType, s.Finish, hostBalanceTags)

	// Add ellipsis and read-more link
	lenBefore := len(strings.TrimSpace(textBeforeTrimming))
	lenAfter := len(strings.TrimSpace(text))

	if !s.LinkExcludeLength || lenAfter < lenBefore {
		permalink := hostText("esc_url", hs.Text(hostText("get_permalink", hs.Int(postID))))
		title := ae.EscHTML(hostText("get_post_field", hs.Text("post_title"), hs.Int(postID)))
		readMore := ""
		if s.AddLink {
			readMore = hostKses(s.ReadMore)
		}
		text = ae.TextAddMore(text, hostKses(s.Ellipsis), readMore, permalink, title, s.LinkNewTab, s.LinkScreenReader)
	}

	// Link whole excerpt
	if s.LinkExcerpt {
		permalink := hostText("esc_url", hs.Text(hostText("get_permalink", hs.Int(postID))))
		text = `<a href="` + permalink + `">` + text + `</a>`
	}

	return text
}

// shortcode handles [advanced_excerpt_text lang="en_US"]text[/advanced_excerpt_text]
func shortcode(args []hs.Value) (hs.Value, error) {
	atts := map[string]string{}
	scContent := ""
	if len(args) > 0 {
		atts = ae.ParsePostData(fromHost(args[0]))
	}
	if len(args) > 1 {
		scContent = fromHost(args[1])
	}

	lang := strings.ToLower(atts["lang"])
	if lang == "" {
		lang = "en_us"
	}
	locale := strings.ToLower(hostText("get_locale"))

	if locale == lang {
		return hs.Text(scContent), nil
	}
	return hs.Text(""), nil
}

// settingsLink appends the Settings link to plugin action links.
// The host sends a JSON object ({"deactivate":"..."}), not an array.
func settingsLink(args []hs.Value) (hs.Value, error) {
	raw := ""
	if len(args) > 0 {
		raw = trimJSON(fromHost(args[0]))
	}
	link := jsonEsc(ae.SettingsLink())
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
		default:
			out = append(out, s[i])
		}
	}
	return string(out)
}

var saved string

func load([]hs.Value) (hs.Value, error) {
	if !hs.Can("manage_options") {
		return hs.Null(), nil
	}
	raw := hs.PostJSON()
	if raw == "" || raw == "{}" {
		return hs.Null(), nil
	}
	post := ae.ParsePostData(raw)
	if post["ae_save"] != "1" {
		return hs.Null(), nil
	}
	if ok, _ := hs.Get("check_admin_referer", hs.Text(ae.NonceName), hs.Text("_wpnonce")); fromHost(ok) == "" {
		return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
	}
	s := ae.SaveSettings(post)
	if s == nil {
		return hs.Null(), nil
	}
	json := ae.SettingsJSON(s)
	if err := hs.UpdateOption(ae.OptionName, hs.JSON(json)); err != nil {
		return hs.Null(), err
	}
	saved = "saved"
	return hs.Null(), nil
}

func page([]hs.Value) (hs.Value, error) {
	s := getSettings()
	nonceField := hs.NonceField(ae.NonceName)
	html := ae.RenderPage(&s, saved, nonceField)
	saved = ""
	return hs.Text(html), nil
}

func activate() error {
	if _, ok := hs.GetOption(ae.OptionName); ok {
		return nil
	}
	return hs.AddOption(ae.OptionName, hs.JSON(ae.DefaultsJSON))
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

func intStr64(n int64) string {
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
