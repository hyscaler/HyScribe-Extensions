// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

import "testing"

func TestParseSettingsDefaults(t *testing.T) {
	s := ParseSettings("{}")
	if s.Status != "draft" {
		t.Errorf("status = %q, want draft", s.Status)
	}
	if s.TitleSuffix != "Copy" {
		t.Errorf("title = %q, want Copy", s.TitleSuffix)
	}
	if s.SlugSuffix != "copy" {
		t.Errorf("slug = %q, want copy", s.SlugSuffix)
	}
	if s.PostAuthor != "current_user" {
		t.Errorf("post_author = %q, want current_user", s.PostAuthor)
	}
	if s.Mode != "advanced" {
		t.Errorf("mode = %q, want advanced", s.Mode)
	}
}

func TestParseSettingsFromJSON(t *testing.T) {
	s := ParseSettings(`{"status":"publish","title":"Clone","slug":"clone","post_author":"original_user","mode":"basic"}`)
	if s.Status != "publish" {
		t.Errorf("status = %q, want publish", s.Status)
	}
	if s.TitleSuffix != "Clone" {
		t.Errorf("title = %q, want Clone", s.TitleSuffix)
	}
	if s.SlugSuffix != "clone" {
		t.Errorf("slug = %q, want clone", s.SlugSuffix)
	}
	if s.PostAuthor != "original_user" {
		t.Errorf("post_author = %q, want original_user", s.PostAuthor)
	}
	if s.Mode != "basic" {
		t.Errorf("mode = %q, want basic", s.Mode)
	}
}

func TestParseSettingsDefaultsJSON(t *testing.T) {
	s := ParseSettings(DefaultsJSON)
	if s.Status != "draft" {
		t.Errorf("status = %q, want draft", s.Status)
	}
	if s.TitleSuffix != "Copy" {
		t.Errorf("title = %q, want Copy", s.TitleSuffix)
	}
	if s.DuplicateOtherDraft != "enabled" {
		t.Errorf("duplicate_other_draft = %q, want enabled", s.DuplicateOtherDraft)
	}
	if s.TimeOffset {
		t.Error("time_offset should be false")
	}
}

func TestHasStatus(t *testing.T) {
	if !HasStatus(`{"status":"draft"}`) {
		t.Error("should have status")
	}
	if HasStatus(`{"mode":"advanced"}`) {
		t.Error("should not have status")
	}
	if HasStatus(`not json`) {
		t.Error("should not have status for invalid JSON")
	}
}

func TestApplyTitle(t *testing.T) {
	s := DefaultSettings()
	got := s.ApplyTitle("Hello World", "")
	if got != "Hello World Copy" {
		t.Errorf("got %q, want %q", got, "Hello World Copy")
	}
	got = s.ApplyTitle("Hello World", "Custom Title")
	if got != "Custom Title" {
		t.Errorf("got %q, want %q", got, "Custom Title")
	}
}

func TestApplySlug(t *testing.T) {
	s := DefaultSettings()
	got := s.ApplySlug("hello-world", "")
	if got != "hello-world-copy" {
		t.Errorf("got %q, want %q", got, "hello-world-copy")
	}
	got = s.ApplySlug("hello-world", "custom-slug")
	if got != "custom-slug" {
		t.Errorf("got %q, want %q", got, "custom-slug")
	}
}

func TestApplyStatus(t *testing.T) {
	s := DefaultSettings()
	if got := s.ApplyStatus("publish", ""); got != "draft" {
		t.Errorf("got %q, want draft", got)
	}
	if got := s.ApplyStatus("publish", "pending"); got != "pending" {
		t.Errorf("got %q, want pending", got)
	}
	s.Status = "same"
	if got := s.ApplyStatus("publish", ""); got != "publish" {
		t.Errorf("got %q, want publish", got)
	}
}

func TestApplyPostType(t *testing.T) {
	s := DefaultSettings()
	if got := s.ApplyPostType("post", ""); got != "post" {
		t.Errorf("got %q, want post", got)
	}
	if got := s.ApplyPostType("post", "page"); got != "page" {
		t.Errorf("got %q, want page", got)
	}
}

func TestExcludedMetaKeysList(t *testing.T) {
	s := DefaultSettings()
	keys := s.ExcludedMetaKeysList()
	if len(keys) != 3 {
		t.Fatalf("got %d keys, want 3", len(keys))
	}
	s.ExcludedMetaKeys = "custom_key\nanother_key"
	keys = s.ExcludedMetaKeysList()
	if len(keys) != 5 {
		t.Fatalf("got %d keys, want 5", len(keys))
	}
}
