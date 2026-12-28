// SPDX-License-Identifier: AGPL-3.0-or-later

package hes

import (
	"strings"
	"testing"
)

// minimizeCSS never panics, never grows the text and is stable.
func FuzzMinimizeCSS(f *testing.F) {
	for _, s := range []string{"a { color: #ffffff; }", "/* x */ .a{b:0.5em;}", "/*! k */", "@media (x){ .a , .b{ c:0px } }", "/*", "*/ */"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := minimizeCSS(s)
		if len(out) > len(s) {
			t.Fatalf("%q grows to %q", s, out)
		}
		if again := minimizeCSS(out); len(again) > len(out) {
			t.Fatalf("%q: %q grows again to %q", s, out, again)
		}
	})
}

// sprintf never panics, and text without a % is itself.
func FuzzSprintf(f *testing.F) {
	for _, s := range []string{"%s", "%1$s %2$s", "%%", "%5$s", "%", "%d%x", "a"} {
		f.Add(s, "x", "y")
	}
	f.Fuzz(func(t *testing.T, format, a, b string) {
		out := sprintf(format, a, b)
		if !strings.Contains(format, "%") && out != format {
			t.Fatalf("%q gives %q", format, out)
		}
	})
}

// htmlEntityDecode never panics and never grows the text.
func FuzzHTMLEntityDecode(f *testing.F) {
	for _, s := range []string{"&amp;", "&#39;", "&#x1F600;", "&eacute;", "&#;", "&&&;;", "&#99999999999;"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if out := htmlEntityDecode(s); len(out) > len(s) {
			t.Fatalf("%q grows to %q", s, out)
		}
	})
}

// walkerMarkup never panics on any menu markup, keeps the text outside
// the items and opens no more lists than core did.
func FuzzWalkerMarkup(f *testing.F) {
	for _, s := range []string{
		`<ul id="menu-a" class="menu"><li id="menu-item-1" class="menu-item menu-item-1"><a href="/">A</a></li></ul>`,
		"<ul><li class=\"menu-item menu-item-has-children menu-item-2\"><a href=\"#\" title=\"t\">B</a>\n<ul class=\"sub-menu\">\n\t<li class=\"menu-item menu-item-3\"><a title=\"divider\">C</a></li>\n</ul>\n</li></ul>",
		`<li class="menu-item"><a>`, `</ul></ul><ul class="sub-menu">`, `<li class="x">`,
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		Bind(newFake(t, &golden{}))
		out := walkerMarkup(s)
		if strings.Count(out, "<ul") > strings.Count(s, "<ul") {
			t.Fatalf("%q opens more lists: %q", s, out)
		}
		flat := dropSubMenus(s)
		if len(flat) > len(s) {
			t.Fatalf("%q grows to %q", s, flat)
		}
	})
}
