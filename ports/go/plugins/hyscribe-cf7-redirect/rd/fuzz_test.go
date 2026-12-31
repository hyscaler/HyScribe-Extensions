// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// The parsers of what a visitor posts or a site stores: none panics, and
// each answer keeps the shape PHP's has.

func FuzzParseStr(f *testing.F) {
	for _, s := range []string{"a=1&b[c]=2", "e[=3&[f]=4", "%zz%4&+x=%41", "g%00h=5&=6&k"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		a := ParseStr(s)
		for i := 0; i < a.Len(); i++ {
			// PHP turns spaces and dots into "_" up to the first "[".
			k, _ := a.At(i)
			if name, _, _ := strings.Cut(k.String(), "_"); strings.ContainsAny(name, " .") {
				t.Errorf("%q: key %q", s, k.String())
			}
		}
	})
}

func FuzzReplaceTags(f *testing.F) {
	for _, s := range []string{"https://e.test/?n=[name]", "[[name]] [name]] [[name]", "[_site_url]", "[name \"a\" 'b']\n[\tname ]", "[x"} {
		f.Add(s, "v")
	}
	f.Fuzz(func(t *testing.T, s, v string) {
		posted := NewArray()
		posted.Set("name", Str(v))
		got, ok := ReplaceTags(s, posted)
		if !ok && got != "" {
			t.Errorf("%q: refused with %q", s, got)
		}
		if ok && !strings.Contains(s, "[") && got != s {
			t.Errorf("%q: changed to %q", s, got)
		}
	})
}

func FuzzAllowedScheme(f *testing.F) {
	for _, s := range []string{"https://e.test", "javascript:x", "&#106;s:x", "/a:b", "\x00ht\ttp:x"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if AllowedScheme(s) && strings.Contains(strings.ToLower(s), "javascript:") && !strings.ContainsAny(s, "/?#&") && strings.Index(strings.ToLower(s), "javascript:") == 0 {
			t.Errorf("%q allowed", s)
		}
	})
}

func FuzzMultiply(f *testing.F) {
	for _, s := range [][2]string{{"5", "3"}, {" 2.5", "4 "}, {"1e400", "1"}, {"7", "1x"}, {".", "1"}} {
		f.Add(s[0], s[1])
	}
	f.Fuzz(func(t *testing.T, a, b string) {
		got, ok := Multiply(Str(a), Str(b))
		if ok && got.K != Int && got.K != Float {
			t.Errorf("%q * %q: %v", a, b, got)
		}
	})
}

func FuzzJSON(f *testing.F) {
	for _, s := range []string{`{"a":[1,2.5,"\u00e9"]}`, `[]`, `"\ud83d\ude00"`, `{"redirect":[[]]}`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v, ok := DecodeJSON(s)
		if !ok {
			return
		}
		out, ok := EncodeJSON(v)
		if !ok {
			// As in PHP, a number past a float's range decodes to INF,
			// which json_encode() refuses.
			return
		}
		if !utf8.ValidString(out) {
			t.Fatalf("%q: %q", s, out)
		}
		// A float of no fraction is written as an integer, as PHP writes
		// it, so the text settles after one more round.
		again, _ := DecodeJSON(out)
		second, _ := EncodeJSON(again)
		third, _ := DecodeJSON(second)
		if back, _ := EncodeJSON(third); back != second {
			t.Errorf("%q: %s then %s", s, second, back)
		}
	})
}

func FuzzScan(f *testing.F) {
	for _, s := range []string{`[text* a "x|y"]`, `[select s "A|1" "B"] [submit]`, `[text`, `[[text a]]`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, tag := range Scan(s) {
			if tag.Name != "" && !isName(tag.RawName) {
				t.Fatalf("%q: name %q", s, tag.Name)
			}
			if len(tag.Values) != len(tag.RawValues) {
				t.Fatalf("%q: values", s)
			}
		}
		_ = Footer(FormMailTags(s))
	})
}

func FuzzOrderIDs(f *testing.F) {
	for _, s := range []string{"post[]=1&post[]=2", "a[b][c]=1&a[]=2", "[]=1&x=2", "p%5B%5D=3"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, id := range orderIDs(s) {
			if id.K != String && id.K != Arr {
				t.Fatalf("%q: %v", s, id)
			}
		}
	})
}
