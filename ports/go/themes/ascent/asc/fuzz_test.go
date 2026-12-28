// SPDX-License-Identifier: AGPL-3.0-or-later

package asc

import (
	"strconv"
	"strings"
	"testing"
)

// intKey agrees with the canonical integer strings strconv reads and prints.
func FuzzIntKey(f *testing.F) {
	for _, s := range []string{"0", "-0", "007", "12", "-12", "9223372036854775807", "-9223372036854775808", "9223372036854775808", "-", "+1", " 1", "1e3"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		n, ok := intKey(s)
		want, err := strconv.ParseInt(s, 10, 64)
		wantOK := err == nil && strconv.FormatInt(want, 10) == s
		if ok != wantOK || (ok && n != want) {
			t.Fatalf("%q: %d %v, want %d %v", s, n, ok, want, wantOK)
		}
	})
}

// sprintf never panics, and text without a % is printed as it is.
func FuzzSprintf(f *testing.F) {
	for _, s := range []string{"%s and %d", "%2$s %1$s", "100%%", "%", "%9$s", "%x"} {
		f.Add(s, "a", "12px")
	}
	f.Fuzz(func(t *testing.T, format, a, b string) {
		out := sprintf(format, a, b)
		if !strings.Contains(format, "%") && out != format {
			t.Fatalf("%q: %q", format, out)
		}
	})
}

// The video URL readers never panic, and an embed URL they answer is the provider's.
func FuzzVideoURLs(f *testing.F) {
	for _, s := range []string{"https://www.youtube.com/watch?v=abc_D-1", "https://youtu.be/xyz?t=1", "https://vimeo.com/76979871", "//www.vimeo.com/1/", "x", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if u := youtubeEmbed(s); u != "" && !strings.HasPrefix(u, "https://www.youtube.com/embed/") {
			t.Fatalf("%q: %q", s, u)
		}
		if u := vimeoEmbed(s); u != "" && !strings.HasPrefix(u, "https://player.vimeo.com/video/") {
			t.Fatalf("%q: %q", s, u)
		}
		_ = videoType(s)
	})
}

// stripTags never panics, only takes away and leaves no tag.
func FuzzStripTags(f *testing.F) {
	for _, s := range []string{"a <b>c</b>", "<a href='>'>x</a>", "1 < 2", "<", "<!-- c -->d", "x<y"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := stripTags(s)
		if len(out) > len(s) {
			t.Fatalf("%q: %q is longer", s, out)
		}
		if stripTags(out) != out {
			t.Fatalf("%q: %q is not stable", s, out)
		}
	})
}

// sanitizeFileName never panics and leaves none of the removed characters.
func FuzzSanitizeFileName(f *testing.F) {
	for _, s := range []string{"green", "Dodger Blue", "a/../b", "-x_.", "%20+", "a\u00a0b"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := sanitizeFileName(s)
		if strings.ContainsAny(out, "?[]/\\=<>:;,'\"&$#*()|~`!{}%+") {
			t.Fatalf("%q: %q", s, out)
		}
	})
}

// adjustBrightness of a colour answers a colour.
func FuzzAdjustBrightness(f *testing.F) {
	f.Add("#1e73be", int64(190))
	f.Add("#abc", int64(-60))
	f.Fuzz(func(t *testing.T, s string, steps int64) {
		if c := hexColor(s); c != "" {
			if out := adjustBrightness(c, steps); hexColor(out) == "" || len(out) != 7 {
				t.Fatalf("%q %d: %q", s, steps, out)
			}
		}
	})
}

// setURLScheme never panics and answers a URL of the scheme for one with a scheme.
func FuzzSetURLScheme(f *testing.F) {
	for _, s := range []string{"http://fonts.googleapis.com/css?family=Roboto", "//x.test/a", " https://a.test ", "a"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if out := setURLScheme(s, "https"); schemePrefix.MatchString(strings.Trim(s, " \t\n\r\x00\x0b")) && !strings.HasPrefix(out, "https://") {
			t.Fatalf("%q: %q", s, out)
		}
	})
}
