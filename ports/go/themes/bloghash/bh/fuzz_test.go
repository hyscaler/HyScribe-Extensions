// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import (
	"strings"
	"testing"
)

// minify never panics, never grows the text and is stable.
func FuzzMinify(f *testing.F) {
	for _, s := range []string{"a { color: #ffffff; }", "/* x */ .a{b:0.5em;}", "@media (x){ .a , .b{ c:0px } }", "/*", "*/ */"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := minify(s)
		if len(out) > len(s) {
			t.Fatalf("%q grows to %q", s, out)
		}
		if again := minify(out); len(again) > len(out) {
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

// The colour helpers never panic, and sanitizeColor answers a colour or "".
// It is not idempotent, as in PHP: "rgba(0,0,0,1e1000" gives
// "rgba(0,0,0,INF)", which gives "rgba(0,0,0,)" (helpers.tsv has both).
func FuzzColors(f *testing.F) {
	for _, s := range []string{"", "#fff", "rgba(1,2,3,0.5)", "rgba(1,2)", "rgb(", "#12345", "rgba(-1,300,2,9e9)", "rgba(1,2,3,.)"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if clean := sanitizeColor(S(s)); clean != "" && !strings.HasPrefix(clean, "#") && !strings.HasPrefix(clean, "rgba(") {
			t.Fatalf("%q gives %q", s, clean)
		}
		hex2rgba(S(s), 0.5)
		rgba2hex(s)
		luminance(S(s), 0.2)
		isLightColor(S(s))
	})
}

// galleryOf never panics, and finds sources and IDs only in a gallery block.
func FuzzGallery(f *testing.F) {
	for _, s := range []string{
		"<!-- wp:gallery {\"ids\":[1]} --><img src=\"a.jpg\" data-id=\"1\"/><img src='b.jpg' data-id='2'/><!-- /wp:gallery -->",
		"<!-- wp:paragraph --><img src=\"a.jpg\"/><!-- /wp:paragraph -->", "<!-- wp:gallery --><!-- /wp:gallery -->", "<!-- wp:", "src=\"",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		g := galleryOf(s)
		if g.K == Null {
			return
		}
		if !strings.Contains(strings.ToLower(s), "wp:gallery") {
			t.Fatalf("%q: a gallery without a gallery block", s)
		}
		if g.Get("src").Len() > strings.Count(strings.ToLower(s), "src=") {
			t.Fatalf("%q: more sources than the text holds", s)
		}
	})
}

// imageIDOf never panics and answers no ID without an image block or tag.
func FuzzImageID(f *testing.F) {
	for _, s := range []string{"<!-- wp:image {\"id\":12} -->", "<img class=\"wp-image-5\">", "<!-- wp:image {\"id\":99999999999999999999} -->", "<img", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if id := imageIDOf(s); id != 0 && !strings.Contains(strings.ToLower(s), "wp:image") && !strings.Contains(s, "<img") {
			t.Fatalf("%q gives %d", s, id)
		}
	})
}
