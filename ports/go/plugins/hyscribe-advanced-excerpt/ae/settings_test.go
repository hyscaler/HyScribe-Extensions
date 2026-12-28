// SPDX-License-Identifier: AGPL-3.0-or-later

package ae

import (
	"strings"
	"testing"
)

func TestDefaultSettings(t *testing.T) {
	s := DefaultSettings()
	if s.Length != 40 {
		t.Errorf("Length = %d", s.Length)
	}
	if s.LengthType != "words" {
		t.Errorf("LengthType = %q", s.LengthType)
	}
	if !s.NoCustom {
		t.Error("NoCustom should be true")
	}
	if !s.NoShortcode {
		t.Error("NoShortcode should be true")
	}
	if s.Finish != "exact" {
		t.Errorf("Finish = %q", s.Finish)
	}
	if s.AllowedTagsOption != "dont_remove_any" {
		t.Errorf("AllowedTagsOption = %q", s.AllowedTagsOption)
	}
}

func TestParseSettingsFromJSON(t *testing.T) {
	json := `{"length":60,"length_type":"characters","no_custom":0,"finish":"word","ellipsis":"...","read_more":"Continue","add_link":1,"allowed_tags":["p","a","strong"],"allowed_tags_option":"remove_all_tags_except"}`
	s := ParseSettings(json)
	if s.Length != 60 {
		t.Errorf("Length = %d", s.Length)
	}
	if s.LengthType != "characters" {
		t.Errorf("LengthType = %q", s.LengthType)
	}
	if s.NoCustom {
		t.Error("NoCustom should be false")
	}
	if s.Finish != "word" {
		t.Errorf("Finish = %q", s.Finish)
	}
	if s.Ellipsis != "..." {
		t.Errorf("Ellipsis = %q", s.Ellipsis)
	}
	if !s.AddLink {
		t.Error("AddLink should be true")
	}
	if len(s.AllowedTags) != 3 {
		t.Errorf("AllowedTags = %v", s.AllowedTags)
	}
	if s.AllowedTagsOption != "remove_all_tags_except" {
		t.Errorf("AllowedTagsOption = %q", s.AllowedTagsOption)
	}
}

func TestParseSettingsDefaults(t *testing.T) {
	s := ParseSettings("")
	d := DefaultSettings()
	if s.Length != d.Length {
		t.Errorf("Length = %d, want %d", s.Length, d.Length)
	}
}

func TestParseSettingsDefaultsJSON(t *testing.T) {
	s := ParseSettings(DefaultsJSON)
	if s.Length != 40 {
		t.Errorf("Length = %d", s.Length)
	}
	if !s.TheExcerpt {
		t.Error("TheExcerpt should be true")
	}
}

func TestSettingsJSONRoundTrip(t *testing.T) {
	original := Settings{
		Length: 50, LengthType: "characters", NoCustom: true,
		Finish: "sentence", Ellipsis: "...", ReadMore: "More",
		AddLink: true, LinkNewTab: true, AllowedTagsOption: "remove_all_tags_except",
		AllowedTags: []string{"p", "a"}, TheExcerpt: true,
	}
	json := SettingsJSON(&original)
	parsed := ParseSettings(json)
	if parsed.Length != original.Length {
		t.Errorf("Length = %d", parsed.Length)
	}
	if parsed.Finish != original.Finish {
		t.Errorf("Finish = %q", parsed.Finish)
	}
	if parsed.AddLink != original.AddLink {
		t.Errorf("AddLink = %v", parsed.AddLink)
	}
	if len(parsed.AllowedTags) != len(original.AllowedTags) {
		t.Errorf("AllowedTags = %v", parsed.AllowedTags)
	}
}

func TestSaveSettings(t *testing.T) {
	post := map[string]string{
		"ae_save":             "1",
		"length":              "60",
		"length_type":         "characters",
		"finish":              "word",
		"ellipsis":            "...",
		"read_more":           "Continue",
		"add_link":            "on",
		"no_custom":           "on",
		"no_shortcode":        "on",
		"the_excerpt":         "on",
		"allowed_tags_option": "remove_all_tags_except",
	}
	s := SaveSettings(post)
	if s == nil {
		t.Fatal("expected settings")
	}
	if s.Length != 60 {
		t.Errorf("Length = %d", s.Length)
	}
	if !s.AddLink {
		t.Error("AddLink should be true")
	}
	if !s.NoCustom {
		t.Error("NoCustom should be true")
	}
}

func TestSaveSettingsNotSubmitted(t *testing.T) {
	if SaveSettings(map[string]string{"length": "50"}) != nil {
		t.Error("should return nil")
	}
}

func TestSettingsLink(t *testing.T) {
	link := SettingsLink()
	if !strings.Contains(link, PageSlug) {
		t.Errorf("missing page slug in %q", link)
	}
}
