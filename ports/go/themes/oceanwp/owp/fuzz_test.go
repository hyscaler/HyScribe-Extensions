// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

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

// cMinify never panics and only takes away.
func FuzzMinifyCSS(f *testing.F) {
	for _, s := range []string{"a { color: red; }\n", "/* c */ b>c , d{x:y ;}", "  ", ";}", "a{b:c;\t}"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if out := cMinify(s); len(out) > len(s) {
			t.Fatalf("%q: %q is longer", s, out)
		}
	})
}
