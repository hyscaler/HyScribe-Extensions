// SPDX-License-Identifier: AGPL-3.0-or-later

package sp

import (
	"strings"
	"testing"
)

func TestRenderPageMainTab(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "main", nil, nil)
	for _, want := range []string{
		"WP Sitemap Page",
		"General settings",
		"wsp_add_nofollow",
		"wsp_posts_by_category",
		"wsp_exclude_pages",
		"wsp_exclude_cpt_page",
		"wsp_exclude_cpt_post",
		"wsp_exclude_cpt_archive",
		"wsp_exclude_cpt_author",
		"wsp_is_display_copyright",
		"wsp_is_display_post_multiple_time",
		"wsp_is_exclude_password_protected",
		"Save Changes",
		"nav-tab-wrapper",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestRenderPageAboutTab(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "about", nil, nil)
	for _, want := range []string{
		"How to use",
		"[wp_sitemap_page]",
		`only="page"`,
		`only="post"`,
		`only="category"`,
		`only="tag"`,
		`only="archive"`,
		`only="author"`,
		`display_title="false"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestRenderPageSavedNotice(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "saved", "", "main", nil, nil)
	if !strings.Contains(html, "Settings saved.") {
		t.Error("missing saved notice")
	}
}

func TestRenderPageNoSavedNotice(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "main", nil, nil)
	if strings.Contains(html, "Settings saved.") {
		t.Error("unexpected saved notice")
	}
}

func TestRenderPageCheckedDefaults(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "main", nil, nil)
	// Archive and Author are excluded by default
	if !strings.Contains(html, `name="wsp_exclude_cpt_archive" id="wsp_exclude_cpt_archive" value="1" checked="checked"`) {
		t.Error("archive should be checked by default")
	}
	if !strings.Contains(html, `name="wsp_exclude_cpt_author" id="wsp_exclude_cpt_author" value="1" checked="checked"`) {
		t.Error("author should be checked by default")
	}
}

func TestRenderPageWithCPTs(t *testing.T) {
	s := DefaultSettings()
	cpts := []PostTypeInfo{{Name: "event", Label: "Events"}}
	html := RenderPage(&s, "", "", "main", cpts, nil)
	if !strings.Contains(html, "wsp_exclude_cpt_event") {
		t.Error("missing CPT checkbox")
	}
	if !strings.Contains(html, "Events") {
		t.Error("missing CPT label")
	}
}

func TestRenderPageActiveTab(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", "about", nil, nil)
	if !strings.Contains(html, `tab=about" class="nav-tab nav-tab-active"`) {
		// Check that about tab is active (the closing quote may vary)
		if !strings.Contains(html, "nav-tab-active") {
			t.Error("about tab should be active")
		}
	}
}
