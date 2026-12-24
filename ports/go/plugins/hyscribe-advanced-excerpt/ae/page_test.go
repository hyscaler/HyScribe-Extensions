// SPDX-License-Identifier: AGPL-3.0-or-later

package ae

import (
	"strings"
	"testing"
)

func TestRenderPageFields(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "")
	for _, want := range []string{
		"Advanced Excerpt Options",
		`name="length"`,
		`name="length_type"`,
		`name="ellipsis"`,
		`name="finish"`,
		`name="read_more"`,
		`name="add_link"`,
		`name="no_custom"`,
		`name="no_shortcode"`,
		`name="the_excerpt"`,
		`name="the_content"`,
		`name="allowed_tags_option"`,
		"Save Changes",
		"Excerpt Length:",
		"Ellipsis:",
		"Read More Link:",
		"Strip Tags:",
		"Disable On:",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestRenderPageSavedNotice(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "saved", "")
	if !strings.Contains(html, "Options saved.") {
		t.Error("missing saved notice")
	}
}

func TestRenderPageExcludePages(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "")
	for _, want := range []string{"Home Page", "Search Archive", "Author Archive", "Category Archive", "Tag Archive"} {
		if !strings.Contains(html, want) {
			t.Errorf("missing exclude page %q", want)
		}
	}
}

func TestRenderPageFinishOptions(t *testing.T) {
	s := DefaultSettings()
	html := RenderPage(&s, "", "")
	for _, val := range []string{"exact", "exact_w_spaces", "word", "sentence"} {
		if !strings.Contains(html, `value="`+val+`"`) {
			t.Errorf("missing finish option %q", val)
		}
	}
}
