// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

import (
	"strings"
	"testing"
)

func TestRenderPageContainsTabs(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", `<input type="hidden" name="_wpnonce" value="test123">`)

	tabs := []string{"General", "Defaults", "Post Types", "Permissions", "Advanced"}
	for _, tab := range tabs {
		if !strings.Contains(html, tab) {
			t.Errorf("page missing tab %q", tab)
		}
	}
}

func TestRenderPageContainsGeneralFields(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "")

	checks := []string{
		`name="mode"`,
		`name="single_after_duplication_action"`,
		`name="list_single_after_duplication_action"`,
		`name="list_multiple_after_duplication_action"`,
		"Basic",
		"Advanced",
		"Display Notice",
		"Refresh Page",
	}
	for _, want := range checks {
		if !strings.Contains(html, want) {
			t.Errorf("General tab missing %q", want)
		}
	}
}

func TestRenderPageContainsDefaultsFields(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "")

	checks := []string{
		`name="status"`,
		`name="type"`,
		`name="post_author"`,
		`name="timestamp"`,
		`name="title"`,
		`name="slug"`,
		`name="time_offset"`,
		"POST STATUS",
		"POST AUTHOR",
		"DUPLICATE TITLE",
		"DUPLICATE SLUG",
		"Offset Date",
	}
	for _, want := range checks {
		if !strings.Contains(html, want) {
			t.Errorf("Defaults tab missing %q", want)
		}
	}
}

func TestRenderPageContainsAdvancedFields(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "")

	checks := []string{
		`name="duplicate_other_draft"`,
		`name="duplicate_other_pending"`,
		`name="duplicate_other_private"`,
		`name="duplicate_other_password"`,
		`name="duplicate_other_future"`,
		`name="excluded_meta_keys"`,
		`name="additional_screens"`,
		"DRAFT POSTS",
		"PENDING POSTS",
		"Excluded Meta Keys",
		"Additional Admin Screens",
	}
	for _, want := range checks {
		if !strings.Contains(html, want) {
			t.Errorf("Advanced tab missing %q", want)
		}
	}
}

func TestRenderPageShowsSavedNotice(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "saved", "")
	if !strings.Contains(html, "Settings saved.") {
		t.Error("page missing saved notice")
	}
}

func TestRenderPageSelectedValues(t *testing.T) {
	s := DefaultSettings()
	s.Status = "publish"
	html := RenderPage(&s, "", "")
	if !strings.Contains(html, `value="publish" selected`) {
		t.Error("publish should be selected")
	}
}

func TestRenderPageModeAdvancedChecked(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "")
	// Default mode is "advanced", so that radio should be checked.
	if !strings.Contains(html, `name="mode" value="advanced" checked`) {
		t.Error("advanced mode should be checked by default")
	}
}

func TestRenderPageVersion(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "")
	if !strings.Contains(html, "v3.0.20") {
		t.Error("page should show version")
	}
}

func TestSaveSettingsAllFields(t *testing.T) {
	post := map[string]string{
		"mtphr_pd_save":                          "1",
		"mode":                                   "basic",
		"single_after_duplication_action":        "new_tab",
		"list_single_after_duplication_action":   "refresh",
		"list_multiple_after_duplication_action": "refresh",
		"status":                                 "publish",
		"type":                                   "page",
		"post_author":                            "original_user",
		"timestamp":                              "duplicate",
		"title":                                  "Clone",
		"slug":                                   "clone",
		"time_offset":                            "1",
		"time_offset_days":                       "7",
		"duplicate_other_draft":                  "disabled",
		"excluded_meta_keys":                     "_some_key",
		"additional_screens":                     "nestedpages",
	}
	json := SaveSettings(post)
	if json == "" {
		t.Fatal("expected JSON output")
	}
	s := ParseSettings(json)
	if s.Mode != "basic" {
		t.Errorf("mode = %q, want basic", s.Mode)
	}
	if s.SingleAfterDuplicationAction != "new_tab" {
		t.Errorf("single_after = %q, want new_tab", s.SingleAfterDuplicationAction)
	}
	if s.Status != "publish" {
		t.Errorf("status = %q, want publish", s.Status)
	}
	if s.PostAuthor != "original_user" {
		t.Errorf("post_author = %q, want original_user", s.PostAuthor)
	}
	if s.TitleSuffix != "Clone" {
		t.Errorf("title = %q, want Clone", s.TitleSuffix)
	}
	if s.DuplicateOtherDraft != "disabled" {
		t.Errorf("duplicate_other_draft = %q, want disabled", s.DuplicateOtherDraft)
	}
	if s.ExcludedMetaKeys != "_some_key" {
		t.Errorf("excluded_meta_keys = %q, want _some_key", s.ExcludedMetaKeys)
	}
	if s.AdditionalScreens != "nestedpages" {
		t.Errorf("additional_screens = %q, want nestedpages", s.AdditionalScreens)
	}
}

func TestSaveSettingsNotSubmitted(t *testing.T) {
	post := map[string]string{"status": "publish"}
	json := SaveSettings(post)
	if json != "" {
		t.Error("should return empty when form not submitted")
	}
}

func TestSettingsLink(t *testing.T) {
	link := SettingsLink()
	if !strings.Contains(link, "mtphr_post_duplicator") {
		t.Error("link should contain page slug")
	}
}

func TestParsePostData(t *testing.T) {
	m := ParsePostData(`{"mtphr_pd_save":"1","status":"draft"}`)
	if m["mtphr_pd_save"] != "1" {
		t.Error("missing mtphr_pd_save")
	}
}
