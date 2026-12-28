// SPDX-License-Identifier: AGPL-3.0-or-later

package ae

import "strings"

// OptionName is the WordPress option storing all settings.
const OptionName = "advanced_excerpt"

// PageSlug is the settings page slug.
const PageSlug = "advanced-excerpt"

// NonceName is the nonce action for the settings form.
const NonceName = "advanced_excerpt_update_options"

// Settings holds the parsed plugin settings.
type Settings struct {
	Length              int
	LengthType          string // "words" or "characters"
	NoCustom            bool
	NoCustomFromCustom  bool
	LinkExcerpt         bool
	NoShortcode         bool
	Finish              string // "exact", "exact_w_spaces", "word", "sentence"
	Ellipsis            string
	ReadMore            string
	AddLink             bool
	LinkNewTab          bool
	LinkScreenReader    bool
	LinkExcludeLength   bool
	LinkOnCustomExcerpt bool
	AllowedTags         []string
	TheExcerpt          bool
	TheContent          bool
	TheContentNoBreak   bool
	ExcludePages        []string
	AllowedTagsOption   string // "dont_remove_any" or "remove_all_tags_except"
}

// DefaultSettings returns the settings with their default values.
func DefaultSettings() Settings {
	return Settings{
		Length:            40,
		LengthType:        "words",
		NoCustom:          true,
		NoShortcode:       true,
		Finish:            "exact",
		Ellipsis:          "&hellip;",
		ReadMore:          "Read the rest",
		TheExcerpt:        true,
		TheContent:        true,
		AllowedTagsOption: "dont_remove_any",
	}
}

// DefaultsJSON is the default settings as JSON for activation.
const DefaultsJSON = `{"length":40,"length_type":"words","no_custom":1,"no_custom_from_custom":0,"link_excerpt":0,"no_shortcode":1,"finish":"exact","ellipsis":"&hellip;","read_more":"Read the rest","add_link":0,"link_new_tab":0,"link_screen_reader":0,"link_exclude_length":0,"link_on_custom_excerpt":0,"allowed_tags":[],"the_excerpt":1,"the_content":1,"the_content_no_break":0,"exclude_pages":[],"allowed_tags_option":"dont_remove_any"}`

// ParseSettings reads settings from JSON.
func ParseSettings(json string) Settings {
	s := DefaultSettings()
	m := parseJSONObject(json)
	if m == nil {
		return s
	}
	if v, ok := m["length"]; ok {
		n := atoi(v)
		if n > 0 {
			s.Length = n
		}
	}
	if v, ok := m["length_type"]; ok {
		s.LengthType = v
	}
	if v, ok := m["no_custom"]; ok {
		s.NoCustom = v == "1" || v == "true"
	}
	if v, ok := m["no_custom_from_custom"]; ok {
		s.NoCustomFromCustom = v == "1" || v == "true"
	}
	if v, ok := m["link_excerpt"]; ok {
		s.LinkExcerpt = v == "1" || v == "true"
	}
	if v, ok := m["no_shortcode"]; ok {
		s.NoShortcode = v == "1" || v == "true"
	}
	if v, ok := m["finish"]; ok {
		s.Finish = v
	}
	if v, ok := m["ellipsis"]; ok {
		s.Ellipsis = v
	}
	if v, ok := m["read_more"]; ok {
		s.ReadMore = v
	}
	if v, ok := m["add_link"]; ok {
		s.AddLink = v == "1" || v == "true"
	}
	if v, ok := m["link_new_tab"]; ok {
		s.LinkNewTab = v == "1" || v == "true"
	}
	if v, ok := m["link_screen_reader"]; ok {
		s.LinkScreenReader = v == "1" || v == "true"
	}
	if v, ok := m["link_exclude_length"]; ok {
		s.LinkExcludeLength = v == "1" || v == "true"
	}
	if v, ok := m["link_on_custom_excerpt"]; ok {
		s.LinkOnCustomExcerpt = v == "1" || v == "true"
	}
	if v, ok := m["allowed_tags"]; ok {
		s.AllowedTags = parseJSONStringArray(v)
	}
	if v, ok := m["the_excerpt"]; ok {
		s.TheExcerpt = v == "1" || v == "true"
	}
	if v, ok := m["the_content"]; ok {
		s.TheContent = v == "1" || v == "true"
	}
	if v, ok := m["the_content_no_break"]; ok {
		s.TheContentNoBreak = v == "1" || v == "true"
	}
	if v, ok := m["exclude_pages"]; ok {
		s.ExcludePages = parseJSONStringArray(v)
	}
	if v, ok := m["allowed_tags_option"]; ok {
		s.AllowedTagsOption = v
	}
	return s
}

// SettingsJSON serializes settings to JSON for update_option.
func SettingsJSON(s *Settings) string {
	var b strings.Builder
	b.WriteString(`{"length":`)
	b.WriteString(intStr(s.Length))
	b.WriteString(`,"length_type":`)
	b.WriteString(jsonString(s.LengthType))
	b.WriteString(`,"no_custom":`)
	b.WriteString(boolInt(s.NoCustom))
	b.WriteString(`,"no_custom_from_custom":`)
	b.WriteString(boolInt(s.NoCustomFromCustom))
	b.WriteString(`,"link_excerpt":`)
	b.WriteString(boolInt(s.LinkExcerpt))
	b.WriteString(`,"no_shortcode":`)
	b.WriteString(boolInt(s.NoShortcode))
	b.WriteString(`,"finish":`)
	b.WriteString(jsonString(s.Finish))
	b.WriteString(`,"ellipsis":`)
	b.WriteString(jsonString(s.Ellipsis))
	b.WriteString(`,"read_more":`)
	b.WriteString(jsonString(s.ReadMore))
	b.WriteString(`,"add_link":`)
	b.WriteString(boolInt(s.AddLink))
	b.WriteString(`,"link_new_tab":`)
	b.WriteString(boolInt(s.LinkNewTab))
	b.WriteString(`,"link_screen_reader":`)
	b.WriteString(boolInt(s.LinkScreenReader))
	b.WriteString(`,"link_exclude_length":`)
	b.WriteString(boolInt(s.LinkExcludeLength))
	b.WriteString(`,"link_on_custom_excerpt":`)
	b.WriteString(boolInt(s.LinkOnCustomExcerpt))
	b.WriteString(`,"allowed_tags":`)
	b.WriteString(stringArrayJSON(s.AllowedTags))
	b.WriteString(`,"the_excerpt":`)
	b.WriteString(boolInt(s.TheExcerpt))
	b.WriteString(`,"the_content":`)
	b.WriteString(boolInt(s.TheContent))
	b.WriteString(`,"the_content_no_break":`)
	b.WriteString(boolInt(s.TheContentNoBreak))
	b.WriteString(`,"exclude_pages":`)
	b.WriteString(stringArrayJSON(s.ExcludePages))
	b.WriteString(`,"allowed_tags_option":`)
	b.WriteString(jsonString(s.AllowedTagsOption))
	b.WriteString(`}`)
	return b.String()
}

func boolInt(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

func stringArrayJSON(a []string) string {
	if len(a) == 0 {
		return "[]"
	}
	var b strings.Builder
	b.WriteByte('[')
	for i, s := range a {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(jsonString(s))
	}
	b.WriteByte(']')
	return b.String()
}

// SaveSettings reads the form POST data and returns updated Settings.
// Returns nil if not submitted.
func SaveSettings(post map[string]string) *Settings {
	if post["ae_save"] != "1" {
		return nil
	}
	s := &Settings{}
	s.Length = atoi(post["length"])
	if s.Length <= 0 {
		s.Length = 40
	}
	s.LengthType = post["length_type"]
	if s.LengthType == "" {
		s.LengthType = "words"
	}
	s.Finish = post["finish"]
	if s.Finish == "" {
		s.Finish = "exact"
	}
	s.Ellipsis = post["ellipsis"]
	s.ReadMore = post["read_more"]

	checkboxes := []struct {
		key  string
		dest *bool
	}{
		{"no_custom", &s.NoCustom},
		{"no_custom_from_custom", &s.NoCustomFromCustom},
		{"no_shortcode", &s.NoShortcode},
		{"add_link", &s.AddLink},
		{"link_new_tab", &s.LinkNewTab},
		{"link_screen_reader", &s.LinkScreenReader},
		{"link_exclude_length", &s.LinkExcludeLength},
		{"link_on_custom_excerpt", &s.LinkOnCustomExcerpt},
		{"the_excerpt", &s.TheExcerpt},
		{"the_content", &s.TheContent},
		{"the_content_no_break", &s.TheContentNoBreak},
		{"link_excerpt", &s.LinkExcerpt},
	}
	for _, cb := range checkboxes {
		*cb.dest = post[cb.key] != ""
	}

	s.AllowedTagsOption = post["allowed_tags_option"]
	if s.AllowedTagsOption == "" {
		s.AllowedTagsOption = "dont_remove_any"
	}

	// Parse allowed_tags and exclude_pages from POST (array fields)
	s.AllowedTags = parseArrayField(post, "allowed_tags")
	s.ExcludePages = parseArrayField(post, "exclude_pages")

	return s
}

// parseArrayField reads an array field from POST data. The host sends PHP
// array fields as nested JSON arrays, e.g. {"allowed_tags":["p","br","a"]},
// so the value under the key is a raw JSON array string.
func parseArrayField(post map[string]string, key string) []string {
	v, ok := post[key]
	if !ok || v == "" {
		return nil
	}
	v = strings.TrimSpace(v)
	if len(v) >= 2 && v[0] == '[' {
		return parseJSONStringArray(v)
	}
	return []string{v}
}

// SettingsLink returns the HTML for the plugin action link.
func SettingsLink() string {
	return `<a href="options-general.php?page=` + PageSlug + `">Settings</a>`
}
