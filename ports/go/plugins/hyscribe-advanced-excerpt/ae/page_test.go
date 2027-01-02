// SPDX-License-Identifier: AGPL-3.0-or-later

package ae

import (
	"errors"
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

func TestExcludeConditionals(t *testing.T) {
	// Every key in ExcludePagesList must have a matching conditional.
	for _, ep := range ExcludePagesList {
		if ep.Key == "woocommerce" {
			continue // WooCommerce is a third-party conditional, not mapped.
		}
		cond, ok := ExcludeConditionals[ep.Key]
		if !ok {
			t.Errorf("ExcludePagesList key %q has no conditional mapping", ep.Key)
			continue
		}
		if cond == "" {
			t.Errorf("ExcludeConditionals[%q] is empty", ep.Key)
		}
	}
	// Verify the expected mappings.
	tests := map[string]string{
		"home":     "is_home",
		"feed":     "is_feed",
		"search":   "is_search",
		"author":   "is_author",
		"category": "is_category",
		"tag":      "is_tag",
	}
	for key, want := range tests {
		got, ok := ExcludeConditionals[key]
		if !ok {
			t.Errorf("missing conditional for %q", key)
		} else if got != want {
			t.Errorf("ExcludeConditionals[%q] = %q, want %q", key, got, want)
		}
	}
}

// TestTextExcerptPasswordProtected verifies that the excerpt function works
// on the content the filter receives (which for password-protected posts is
// the password form, not the stored text). The actual protection is in
// main.go which passes the filter's content parameter to filterExcerpt.
func TestTextExcerptPasswordProtected(t *testing.T) {
	// Simulate what the host gives for a password-protected post: the
	// password form HTML, not the stored content.
	passwordForm := `<form action="https://example.com/wp-login.php?action=postpass" method="post"><p>This content is password protected.</p><p><label>Password: <input name="post_password" type="password" size="20" /></label><input type="submit" name="Submit" value="Enter" /></p></form>`
	got := TextExcerpt(passwordForm, 5, "words", "exact", BalanceTags)
	// The excerpt should contain words from the password form, not from
	// any stored content. It should not panic or return empty.
	if got == "" {
		t.Error("excerpt of password form should not be empty")
	}
	if !strings.Contains(got, "password") {
		t.Errorf("excerpt should contain password form text: %q", got)
	}
}

// TestPasswordProtectedContentStays verifies that when
// post_password_required returns true (the post is still protected),
// MayUseCustomExcerpt returns false so the filter content (the
// password form) stays as it was given and the stored excerpt is
// never used.
func TestPasswordProtectedContentStays(t *testing.T) {
	if MayUseCustomExcerpt(true, true, true, nil) {
		t.Error("MayUseCustomExcerpt should be false when post is password-protected")
	}
	// The excerpt function on the password form must return the form
	// text, not leak stored content.
	passwordForm := `<form><p>This content is password protected.</p></form>`
	got := TextExcerpt(passwordForm, 55, "words", "exact", BalanceTags)
	if got != passwordForm {
		t.Errorf("content should stay as given for protected post, got %q", got)
	}
}

// TestPasswordCheckRefusedContentStays verifies that when the host
// refuses to answer post_password_required (returns an error), the
// filter content stays as given. This is the safe default: the post
// might be protected and we cannot tell, so we must not replace the
// content with the stored excerpt.
func TestPasswordCheckRefusedContentStays(t *testing.T) {
	err := errors.New("invalid: post_password_required is not served")
	if MayUseCustomExcerpt(true, true, false, err) {
		t.Error("MayUseCustomExcerpt should be false when host refuses post_password_required")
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
