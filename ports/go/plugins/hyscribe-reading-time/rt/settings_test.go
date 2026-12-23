// SPDX-License-Identifier: AGPL-3.0-or-later

package rt

import (
	"strings"
	"testing"
)

func TestDefaultSettings(t *testing.T) {
	s := DefaultSettings()
	if s.WPM != 300 {
		t.Errorf("WPM = %f, want 300", s.WPM)
	}
	if s.Label != "Reading Time: " {
		t.Errorf("Label = %q", s.Label)
	}
	if s.Postfix != "minutes" {
		t.Errorf("Postfix = %q", s.Postfix)
	}
	if s.PostfixSingular != "minute" {
		t.Errorf("PostfixSingular = %q", s.PostfixSingular)
	}
	if !s.BeforeContent {
		t.Error("BeforeContent should be true")
	}
	if !s.BeforeExcerpt {
		t.Error("BeforeExcerpt should be true")
	}
	if s.ExcludeImages {
		t.Error("ExcludeImages should be false")
	}
	if s.IncludeShortcodes {
		t.Error("IncludeShortcodes should be false")
	}
	if !s.PostTypes["post"] || !s.PostTypes["page"] {
		t.Errorf("PostTypes = %v", s.PostTypes)
	}
}

func TestParseSettingsDefaults(t *testing.T) {
	s := ParseSettings("")
	d := DefaultSettings()
	if s.WPM != d.WPM {
		t.Errorf("WPM = %f, want %f", s.WPM, d.WPM)
	}
	if s.Label != d.Label {
		t.Errorf("Label = %q, want %q", s.Label, d.Label)
	}
}

func TestParseSettingsFromJSON(t *testing.T) {
	json := `{"label":"Read:","postfix":"min","postfix_singular":"min","wpm":250,"before_content":false,"before_excerpt":true,"exclude_images":true,"include_shortcodes":true,"post_types":{"post":true,"page":false,"product":true}}`
	s := ParseSettings(json)
	if s.Label != "Read:" {
		t.Errorf("Label = %q", s.Label)
	}
	if s.Postfix != "min" {
		t.Errorf("Postfix = %q", s.Postfix)
	}
	if s.WPM != 250 {
		t.Errorf("WPM = %f", s.WPM)
	}
	if s.BeforeContent {
		t.Error("BeforeContent should be false")
	}
	if !s.BeforeExcerpt {
		t.Error("BeforeExcerpt should be true")
	}
	if !s.ExcludeImages {
		t.Error("ExcludeImages should be true")
	}
	if !s.IncludeShortcodes {
		t.Error("IncludeShortcodes should be true")
	}
	if !s.PostTypes["post"] {
		t.Error("post should be true")
	}
	if s.PostTypes["page"] {
		t.Error("page should be false")
	}
	if !s.PostTypes["product"] {
		t.Error("product should be true")
	}
}

func TestParseSettingsDefaultsJSON(t *testing.T) {
	s := ParseSettings(DefaultsJSON)
	if s.WPM != 300 {
		t.Errorf("WPM = %f", s.WPM)
	}
	if s.Label != "Reading Time: " {
		t.Errorf("Label = %q", s.Label)
	}
	if !s.BeforeContent {
		t.Error("BeforeContent should be true")
	}
	if !s.PostTypes["post"] || !s.PostTypes["page"] {
		t.Errorf("PostTypes = %v", s.PostTypes)
	}
}

func TestSettingsJSONRoundTrip(t *testing.T) {
	original := Settings{
		Label:            "Time:",
		Postfix:          "mins",
		PostfixSingular:  "min",
		WPM:              200,
		BeforeContent:    true,
		BeforeExcerpt:    false,
		ExcludeImages:    true,
		IncludeShortcodes: true,
		PostTypes:        map[string]bool{"post": true, "page": false},
	}
	json := SettingsJSON(&original)
	parsed := ParseSettings(json)
	if parsed.Label != original.Label {
		t.Errorf("Label = %q", parsed.Label)
	}
	if parsed.WPM != original.WPM {
		t.Errorf("WPM = %f", parsed.WPM)
	}
	if parsed.BeforeContent != original.BeforeContent {
		t.Errorf("BeforeContent = %v", parsed.BeforeContent)
	}
	if parsed.BeforeExcerpt != original.BeforeExcerpt {
		t.Errorf("BeforeExcerpt = %v", parsed.BeforeExcerpt)
	}
	if parsed.ExcludeImages != original.ExcludeImages {
		t.Errorf("ExcludeImages = %v", parsed.ExcludeImages)
	}
	if parsed.PostTypes["post"] != original.PostTypes["post"] {
		t.Errorf("PostTypes[post] = %v", parsed.PostTypes["post"])
	}
}

func TestSaveSettings(t *testing.T) {
	post := map[string]string{
		"rt_reading_time_hidden":           "Y",
		"rt_reading_time_label":            "Read:",
		"rt_reading_time_postfix":          "min",
		"rt_reading_time_postfix_singular": "min",
		"rt_reading_time_wpm":              "250",
		"rt_reading_time_check":            "on",
		"rt_reading_time_check_excerpt":    "on",
		"rt_reading_time_images":           "on",
		"rt_reading_time_shortcodes":       "on",
		"rt_reading_time_post_types[post]": "on",
		"rt_reading_time_post_types[page]": "on",
	}
	s := SaveSettings(post)
	if s == nil {
		t.Fatal("expected settings")
	}
	if s.Label != "Read:" {
		t.Errorf("Label = %q", s.Label)
	}
	if s.WPM != 250 {
		t.Errorf("WPM = %f", s.WPM)
	}
	if !s.BeforeContent {
		t.Error("BeforeContent should be true")
	}
	if !s.BeforeExcerpt {
		t.Error("BeforeExcerpt should be true")
	}
	if !s.ExcludeImages {
		t.Error("ExcludeImages should be true")
	}
	if !s.IncludeShortcodes {
		t.Error("IncludeShortcodes should be true")
	}
	if !s.PostTypes["post"] || !s.PostTypes["page"] {
		t.Errorf("PostTypes = %v", s.PostTypes)
	}
}

func TestSaveSettingsNotSubmitted(t *testing.T) {
	post := map[string]string{"rt_reading_time_wpm": "250"}
	if SaveSettings(post) != nil {
		t.Error("should return nil when not submitted")
	}
}

func TestSaveSettingsUnchecked(t *testing.T) {
	post := map[string]string{
		"rt_reading_time_hidden": "Y",
		"rt_reading_time_label":  "Label",
		"rt_reading_time_wpm":    "300",
	}
	s := SaveSettings(post)
	if s == nil {
		t.Fatal("expected settings")
	}
	if s.BeforeContent {
		t.Error("BeforeContent should be false when unchecked")
	}
	if s.BeforeExcerpt {
		t.Error("BeforeExcerpt should be false when unchecked")
	}
	if s.ExcludeImages {
		t.Error("ExcludeImages should be false when unchecked")
	}
}

func TestSaveSettingsZeroWPM(t *testing.T) {
	post := map[string]string{
		"rt_reading_time_hidden": "Y",
		"rt_reading_time_wpm":    "0",
	}
	s := SaveSettings(post)
	if s == nil {
		t.Fatal("expected settings")
	}
	if s.WPM != 300 {
		t.Errorf("WPM = %f, want 300 (default)", s.WPM)
	}
}

func TestSettingsLink(t *testing.T) {
	link := SettingsLink()
	if !strings.Contains(link, PageSlug) {
		t.Errorf("missing page slug in %q", link)
	}
	if !strings.Contains(link, "Settings") {
		t.Errorf("missing Settings text in %q", link)
	}
}
