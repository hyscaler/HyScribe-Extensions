// SPDX-License-Identifier: AGPL-3.0-or-later

package rt

import (
	"strings"
	"testing"
)

func TestRenderPageFields(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", DefaultPostTypes)
	for _, want := range []string{
		`name="rt_reading_time_hidden"`,
		`name="rt_reading_time_label"`,
		`name="rt_reading_time_postfix"`,
		`name="rt_reading_time_postfix_singular"`,
		`name="rt_reading_time_wpm"`,
		`name="rt_reading_time_check"`,
		`name="rt_reading_time_check_excerpt"`,
		`name="rt_reading_time_images"`,
		`name="rt_reading_time_shortcodes"`,
		"Update Options",
		"Reading Time WP Settings",
		"Reading Time Settings",
		"Words per minute",
		"Select Post Types",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestRenderPagePostTypes(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", DefaultPostTypes)
	for _, want := range []string{
		`rt_reading_time_post_types[post]`,
		`rt_reading_time_post_types[page]`,
		"Posts",
		"Pages",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestRenderPageCheckedDefaults(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", DefaultPostTypes)
	// before_content and before_excerpt are on by default
	if !strings.Contains(html, `name="rt_reading_time_check" checked`) {
		t.Error("before_content should be checked")
	}
	if !strings.Contains(html, `name="rt_reading_time_check_excerpt" checked`) {
		t.Error("before_excerpt should be checked")
	}
	// exclude_images and include_shortcodes are off by default
	if strings.Contains(html, `name="rt_reading_time_images" checked`) {
		t.Error("exclude_images should not be checked")
	}
	if strings.Contains(html, `name="rt_reading_time_shortcodes" checked`) {
		t.Error("include_shortcodes should not be checked")
	}
}

func TestRenderPageSavedNotice(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "saved", "", DefaultPostTypes)
	if !strings.Contains(html, "Options saved.") {
		t.Error("missing saved notice")
	}
}

func TestRenderPageNoSavedNotice(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", DefaultPostTypes)
	if strings.Contains(html, "Options saved.") {
		t.Error("unexpected saved notice")
	}
}

func TestRenderPageShortcodeHint(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "", DefaultPostTypes)
	for _, want := range []string{
		"rt-shortcode-hint",
		"[rt_reading_time",
		"do_shortcode",
		"post_id",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing shortcode hint %q", want)
		}
	}
}

func TestRenderPageCustomPostTypes(t *testing.T) {
	s := DefaultSettings()
	s.PostTypes["product"] = true
	pts := append(DefaultPostTypes, PostType{Name: "product", Label: "Products"})
	html := RenderPage(&s, "", "", pts)
	if !strings.Contains(html, "Products") {
		t.Error("missing custom post type Products")
	}
	if !strings.Contains(html, `rt_reading_time_post_types[product]`) {
		t.Error("missing product checkbox")
	}
}

func TestRenderPageWPMValue(t *testing.T) {
	s := DefaultSettings()
	s.WPM = 250
	html := RenderPage(&s, "", "", DefaultPostTypes)
	if !strings.Contains(html, `value="250"`) {
		t.Error("missing WPM value 250")
	}
}
