// SPDX-License-Identifier: AGPL-3.0-or-later

package sp

import "testing"

func TestDefaultSettings(t *testing.T) {
	s := DefaultSettings()
	if s.PostsByCategory != `<a href="{permalink}">{title}</a>` {
		t.Errorf("PostsByCategory = %q", s.PostsByCategory)
	}
	if !s.ExcludeCPTArchive {
		t.Error("ExcludeCPTArchive should be true by default")
	}
	if !s.ExcludeCPTAuthor {
		t.Error("ExcludeCPTAuthor should be true by default")
	}
	if s.AddNofollow {
		t.Error("AddNofollow should be false by default")
	}
}

func TestReadSettings(t *testing.T) {
	wp := newFakeWp()
	wp.options[OptPostsByCategory] = `<a href="{permalink}">{title} ({year})</a>`
	wp.options[OptAddNofollow] = "1"
	wp.options[OptExcludeCPTPage] = "1"
	wp.options[OptExcludeCPTArchive] = ""
	s := ReadSettings(wp)
	if s.PostsByCategory != `<a href="{permalink}">{title} ({year})</a>` {
		t.Errorf("PostsByCategory = %q", s.PostsByCategory)
	}
	if !s.AddNofollow {
		t.Error("AddNofollow should be true")
	}
	if !s.ExcludeCPTPage {
		t.Error("ExcludeCPTPage should be true")
	}
	if s.ExcludeCPTArchive {
		t.Error("ExcludeCPTArchive should be false")
	}
}

func TestReadSettingsDefaults(t *testing.T) {
	wp := newFakeWp()
	s := ReadSettings(wp)
	if s.PostsByCategory != `<a href="{permalink}">{title}</a>` {
		t.Errorf("PostsByCategory should default, got %q", s.PostsByCategory)
	}
}

func TestSaveSettings(t *testing.T) {
	post := map[string]string{
		"wsp_save":                          "1",
		"wsp_posts_by_category":             `<a href="{permalink}">{title}</a>`,
		"wsp_exclude_pages":                 "1,5,10",
		"wsp_add_nofollow":                  "1",
		"wsp_is_display_copyright":          "1",
		"wsp_is_display_post_multiple_time": "",
		"wsp_exclude_cpt_page":              "1",
		"wsp_exclude_cpt_post":              "",
		"wsp_exclude_cpt_archive":           "1",
		"wsp_exclude_cpt_author":            "1",
	}
	opts := SaveSettings(post)
	if opts == nil {
		t.Fatal("expected options")
	}
	if opts[OptExcludePages] != "1,5,10" {
		t.Errorf("ExcludePages = %q", opts[OptExcludePages])
	}
	if opts[OptAddNofollow] != "1" {
		t.Errorf("AddNofollow = %q", opts[OptAddNofollow])
	}
	if opts[OptExcludeCPTPage] != "1" {
		t.Errorf("ExcludeCPTPage = %q", opts[OptExcludeCPTPage])
	}
	if opts[OptExcludeCPTPost] != "" {
		t.Errorf("ExcludeCPTPost = %q", opts[OptExcludeCPTPost])
	}
}

func TestSaveSettingsNotSubmitted(t *testing.T) {
	if SaveSettings(map[string]string{"foo": "bar"}) != nil {
		t.Error("should return nil when not submitted")
	}
}

func TestKeepNumericOrComma(t *testing.T) {
	tests := []struct{ input, want string }{
		{"1,2,3", "1,2,3"},
		{"abc", ""},
		{"1, 2, 3", "1,2,3"},
		{"<script>1</script>", "1"},
	}
	for _, tc := range tests {
		got := keepNumericOrComma(tc.input)
		if got != tc.want {
			t.Errorf("keepNumericOrComma(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestSettingsLink(t *testing.T) {
	link := SettingsLink()
	if !contains(link, PageSlug) {
		t.Errorf("missing page slug in %q", link)
	}
}

func contains(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
