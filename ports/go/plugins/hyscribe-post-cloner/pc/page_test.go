// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

import (
	"strings"
	"testing"
)

func TestRenderPageTabs(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "general")
	for _, tab := range []string{"General", "Defaults", "Advanced"} {
		if !strings.Contains(html, tab) {
			t.Errorf("missing tab %q", tab)
		}
	}
}

func TestGeneralTab(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "general")
	for _, want := range []string{
		`name="mode"`, "Basic", "Advanced",
		`name="single_after_duplication_action"`, "Display Notice",
		`name="list_single_after_duplication_action"`, "Refresh Page",
		`name="list_multiple_after_duplication_action"`,
		"Save Settings",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("General tab missing %q", want)
		}
	}
}

func TestDefaultsTab(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "defaults")
	for _, want := range []string{
		`name="status"`, `name="type"`, `name="post_author"`,
		`name="timestamp"`, `name="title"`, `name="slug"`,
		`name="time_offset"`, "POST STATUS", "DUPLICATE TITLE",
		"Offset Date", "Save Settings",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Defaults tab missing %q", want)
		}
	}
}

func TestPostTypesTab(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "posttypes")
	for _, want := range []string{
		"Post Types Configuration", "Allow Duplication", "Allow Switch",
		"post", "page", "Save Settings",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Post Types tab missing %q", want)
		}
	}
}

func TestPermissionsTab(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "permissions")
	for _, want := range []string{
		"ADMINISTRATOR", "EDITOR", "AUTHOR", "CONTRIBUTOR", "SUBSCRIBER",
		"duplicate_posts", "duplicate_others_posts", "Save Settings",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Permissions tab missing %q", want)
		}
	}
}

func TestAdvancedTab(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "advanced")
	for _, want := range []string{
		`name="excluded_meta_keys"`, `name="additional_screens"`,
		`name="duplicate_other_draft"`, "DRAFT POSTS", "PENDING POSTS",
		"Excluded Meta Keys", "Additional Admin Screens", "Save Settings",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Advanced tab missing %q", want)
		}
	}
}

func TestSavedNotice(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "saved", "", "general")
	if !strings.Contains(html, "Settings saved.") {
		t.Error("missing saved notice")
	}
}

func TestVersion(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "general")
	if !strings.Contains(html, "v3.0.20") {
		t.Error("missing version")
	}
}

func TestActiveTabHighlighted(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "defaults")
	if !strings.Contains(html, `tab=defaults" class="nav-tab nav-tab-active"`) {
		t.Error("defaults tab should be active")
	}
}

func TestSaveSettingsGeneralTab(t *testing.T) {
	post := map[string]string{
		"mtphr_pd_save":                          "1",
		"mtphr_pd_tab":                           "general",
		"mode":                                   "basic",
		"single_after_duplication_action":        "new_tab",
		"list_single_after_duplication_action":   "refresh",
		"list_multiple_after_duplication_action": "refresh",
	}
	json := SaveSettings(post, DefaultsJSON)
	if json == "" {
		t.Fatal("expected JSON")
	}
	s := ParseSettings(json)
	if s.Mode != "basic" {
		t.Errorf("mode = %q", s.Mode)
	}
}

func TestSaveSettingsDefaultsTab(t *testing.T) {
	post := map[string]string{
		"mtphr_pd_save":    "1",
		"mtphr_pd_tab":     "defaults",
		"status":           "publish",
		"title":            "Clone",
		"slug":             "clone",
		"time_offset":      "1",
		"time_offset_days": "7",
	}
	json := SaveSettings(post, DefaultsJSON)
	s := ParseSettings(json)
	if s.Status != "publish" {
		t.Errorf("status = %q", s.Status)
	}
	if s.TitleSuffix != "Clone" {
		t.Errorf("title = %q", s.TitleSuffix)
	}
}

func TestSaveSettingsAdvancedTab(t *testing.T) {
	post := map[string]string{
		"mtphr_pd_save":         "1",
		"mtphr_pd_tab":          "advanced",
		"duplicate_other_draft": "disabled",
		"excluded_meta_keys":    "_some_key",
		"additional_screens":    "nestedpages",
	}
	json := SaveSettings(post, DefaultsJSON)
	s := ParseSettings(json)
	if s.DuplicateOtherDraft != "disabled" {
		t.Errorf("dup_other_draft = %q", s.DuplicateOtherDraft)
	}
	if s.ExcludedMetaKeys != "_some_key" {
		t.Errorf("excluded = %q", s.ExcludedMetaKeys)
	}
	if s.AdditionalScreens != "nestedpages" {
		t.Errorf("screens = %q", s.AdditionalScreens)
	}
}

func TestSaveSettingsTabDoesNotResetOther(t *testing.T) {
	// Save defaults tab with status=publish into stored option that has mode=basic.
	stored := `{"mode":"basic","status":"draft"}`
	post := map[string]string{
		"mtphr_pd_save": "1",
		"mtphr_pd_tab":  "defaults",
		"status":        "publish",
	}
	json := SaveSettings(post, stored)
	s := ParseSettings(json)
	if s.Mode != "basic" {
		t.Errorf("saving defaults tab reset mode: %q", s.Mode)
	}
	if s.Status != "publish" {
		t.Errorf("status not saved: %q", s.Status)
	}
}

func TestSaveSettingsNotSubmitted(t *testing.T) {
	if SaveSettings(map[string]string{"status": "publish"}, "") != "" {
		t.Error("should return empty")
	}
}

func TestSaveSettingsPreservesUnknownKeys(t *testing.T) {
	stored := `{"status":"draft","post_types_config":{"post":true,"page":true},"mode":"advanced"}`
	post := map[string]string{
		"mtphr_pd_save": "1",
		"mtphr_pd_tab":  "general",
		"mode":          "basic",
	}
	json := SaveSettings(post, stored)
	if json == "" {
		t.Fatal("expected JSON")
	}
	if !strings.Contains(json, "post_types_config") {
		t.Error("post_types_config was lost on save")
	}
	s := ParseSettings(json)
	if s.Mode != "basic" {
		t.Errorf("mode = %q, want basic", s.Mode)
	}
	// Status should be preserved from stored since we only saved the general tab.
	if s.Status != "draft" {
		t.Errorf("status = %q, want draft (preserved from stored)", s.Status)
	}
}

func TestSaveSettingsPostTypesTabReturnsEmpty(t *testing.T) {
	post := map[string]string{
		"mtphr_pd_save": "1",
		"mtphr_pd_tab":  "posttypes",
	}
	if SaveSettings(post, DefaultsJSON) != "" {
		t.Error("posttypes tab should return empty (not yet supported)")
	}
}
