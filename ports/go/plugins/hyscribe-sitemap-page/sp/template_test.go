// SPDX-License-Identifier: AGPL-3.0-or-later

package sp

import (
	"strings"
	"testing"
)

func TestExpandTemplate(t *testing.T) {
	wp := newFakeWp()
	wp.titles[42] = "My Post"
	wp.links[42] = "/my-post/"
	wp.postCats[42] = "News"
	wp.times[42] = map[string]string{
		"Y": "2024", "m": "03", "d": "15",
		"H": "10", "i": "30", "s": "00",
	}

	template := `<a href="{permalink}">{title}</a> ({year}/{monthnum}/{day}) #{post_id} [{category}]`
	got := ExpandTemplate(template, wp, 42)

	for _, want := range []string{
		"/my-post/",
		"My Post",
		"2024",
		"03",
		"15",
		"42",
		"News",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in: %s", want, got)
		}
	}
}

func TestExpandTemplateDefault(t *testing.T) {
	wp := newFakeWp()
	wp.titles[1] = "Hello"
	wp.links[1] = "/hello/"
	template := `<a href="{permalink}">{title}</a>`
	got := ExpandTemplate(template, wp, 1)
	if got != `<a href="/hello/">Hello</a>` {
		t.Errorf("got %q", got)
	}
}

func TestExpandTemplateUnknownVar(t *testing.T) {
	wp := newFakeWp()
	template := `{unknown} text`
	got := ExpandTemplate(template, wp, 1)
	if !strings.Contains(got, "{unknown}") {
		t.Errorf("unknown vars should be preserved, got %q", got)
	}
}

func TestExpandTemplateNoVars(t *testing.T) {
	wp := newFakeWp()
	template := `plain text`
	got := ExpandTemplate(template, wp, 1)
	if got != "plain text" {
		t.Errorf("got %q", got)
	}
}
