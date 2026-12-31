// SPDX-License-Identifier: AGPL-3.0-or-later

package rt

import "strings"

// OptionName is the WordPress option that stores the plugin's settings.
const OptionName = "rt_reading_time_options"

// PageSlug is the settings page's slug, matching PHP's add_options_page call.
const PageSlug = "rt-reading-time-settings"

// NonceName is the nonce action for the settings form.
const NonceName = "reading_time_settings"

// Settings holds the parsed plugin settings from the option.
type Settings struct {
	Label             string
	Postfix           string
	PostfixSingular   string
	WPM               float64
	BeforeContent     bool
	BeforeExcerpt     bool
	ExcludeImages     bool
	IncludeShortcodes bool
	PostTypes         map[string]bool
}

// DefaultSettings returns the settings with their default values.
func DefaultSettings() Settings {
	return Settings{
		Label:             "Reading Time: ",
		Postfix:           "minutes",
		PostfixSingular:   "minute",
		WPM:               300,
		BeforeContent:     true,
		BeforeExcerpt:     true,
		ExcludeImages:     false,
		IncludeShortcodes: false,
		PostTypes: map[string]bool{
			"post": true,
			"page": true,
		},
	}
}

// DefaultsJSON is the default settings as JSON, stored on activation.
const DefaultsJSON = `{"label":"Reading Time: ","postfix":"minutes","postfix_singular":"minute","wpm":300,"before_content":true,"before_excerpt":true,"exclude_images":false,"include_shortcodes":false,"post_types":{"post":true,"page":true}}`

// ParseSettings reads settings from JSON. Fields not present keep defaults.
func ParseSettings(json string) Settings {
	s := DefaultSettings()
	m := parseJSONObject(json)
	if m == nil {
		return s
	}
	if v, ok := m["label"]; ok {
		s.Label = v
	}
	if v, ok := m["postfix"]; ok {
		s.Postfix = v
	}
	if v, ok := m["postfix_singular"]; ok {
		s.PostfixSingular = v
	}
	if v, ok := m["wpm"]; ok {
		f := atof(v)
		if f > 0 {
			s.WPM = f
		}
	}
	if v, ok := m["before_content"]; ok {
		s.BeforeContent = v == "true" || v == "1"
	}
	if v, ok := m["before_excerpt"]; ok {
		s.BeforeExcerpt = v == "true" || v == "1"
	}
	if v, ok := m["exclude_images"]; ok {
		s.ExcludeImages = v == "true" || v == "1"
	}
	if v, ok := m["include_shortcodes"]; ok {
		s.IncludeShortcodes = v == "true" || v == "1"
	}
	if v, ok := m["post_types"]; ok {
		pt := parseJSONBoolMap(v)
		if pt != nil {
			s.PostTypes = pt
		}
	}
	return s
}

// SettingsJSON serializes settings to JSON for update_option, matching the
// PHP plugin's option format.
func SettingsJSON(s *Settings) string {
	var b strings.Builder
	b.WriteString(`{"label":`)
	b.WriteString(JSONString(s.Label))
	b.WriteString(`,"postfix":`)
	b.WriteString(JSONString(s.Postfix))
	b.WriteString(`,"postfix_singular":`)
	b.WriteString(JSONString(s.PostfixSingular))
	b.WriteString(`,"wpm":`)
	b.WriteString(formatFloat(s.WPM))
	b.WriteString(`,"before_content":`)
	b.WriteString(boolJSON(s.BeforeContent))
	b.WriteString(`,"before_excerpt":`)
	b.WriteString(boolJSON(s.BeforeExcerpt))
	b.WriteString(`,"exclude_images":`)
	b.WriteString(boolJSON(s.ExcludeImages))
	b.WriteString(`,"include_shortcodes":`)
	b.WriteString(boolJSON(s.IncludeShortcodes))
	b.WriteString(`,"post_types":{`)
	first := true
	for k, v := range s.PostTypes {
		if !first {
			b.WriteByte(',')
		}
		b.WriteString(JSONString(k))
		b.WriteByte(':')
		b.WriteString(boolJSON(v))
		first = false
	}
	b.WriteString(`}}`)
	return b.String()
}

func boolJSON(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

// MergeJSON overlays newJSON keys onto storedJSON, preserving keys in
// storedJSON that newJSON does not set.
func MergeJSON(storedJSON, newJSON string) string {
	stored := parseJSONObject(storedJSON)
	overlay := parseJSONObject(newJSON)
	if stored == nil {
		return newJSON
	}
	if overlay == nil {
		return storedJSON
	}
	for k, v := range overlay {
		stored[k] = v
	}
	var b strings.Builder
	b.WriteByte('{')
	first := true
	for k, v := range stored {
		if !first {
			b.WriteByte(',')
		}
		b.WriteString(JSONString(k))
		b.WriteByte(':')
		// If value looks like JSON (starts with { [ " or is a number/bool), write raw.
		v = strings.TrimSpace(v)
		if len(v) > 0 && (v[0] == '{' || v[0] == '[' || v[0] == '"' || v == "true" || v == "false" || v == "null" || (v[0] >= '0' && v[0] <= '9') || v[0] == '-') {
			b.WriteString(v)
		} else {
			b.WriteString(JSONString(v))
		}
		first = false
	}
	b.WriteByte('}')
	return b.String()
}

func formatFloat(f float64) string {
	if f == float64(int(f)) {
		return intStr(int(f))
	}
	return floatStr(f)
}

func floatStr(f float64) string {
	s := ""
	if f < 0 {
		s = "-"
		f = -f
	}
	whole := int(f)
	frac := f - float64(whole)
	s += intStr(whole)
	if frac > 0.0001 {
		s += "."
		for i := 0; i < 4; i++ {
			frac *= 10
			d := int(frac)
			s += string(rune('0' + d))
			frac -= float64(d)
			if frac < 0.0001 {
				break
			}
		}
	}
	return s
}

func intStr(n int) string {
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

// SaveSettings reads the form POST data and returns the updated Settings.
// Returns nil if the form was not submitted.
func SaveSettings(post map[string]string) *Settings {
	if post["rt_reading_time_hidden"] != "Y" {
		return nil
	}
	s := &Settings{
		Label:             post["rt_reading_time_label"],
		Postfix:           post["rt_reading_time_postfix"],
		PostfixSingular:   post["rt_reading_time_postfix_singular"],
		WPM:               atof(post["rt_reading_time_wpm"]),
		BeforeContent:     post["rt_reading_time_check"] != "",
		BeforeExcerpt:     post["rt_reading_time_check_excerpt"] != "",
		ExcludeImages:     post["rt_reading_time_images"] != "",
		IncludeShortcodes: post["rt_reading_time_shortcodes"] != "",
		PostTypes:         map[string]bool{},
	}
	if s.WPM <= 0 {
		s.WPM = 300
	}
	// Post types come as rt_reading_time_post_types[typename]=on in PHP's
	// $_POST. The host nests them as a JSON object:
	// {"rt_reading_time_post_types":{"post":"on","page":"on"}}
	if nested, ok := post["rt_reading_time_post_types"]; ok {
		inner := parseJSONObject(nested)
		for name, v := range inner {
			if v != "" {
				s.PostTypes[name] = true
			}
		}
	}
	return s
}
