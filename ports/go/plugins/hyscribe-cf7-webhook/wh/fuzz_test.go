// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import (
	"testing"
	"unicode/utf8"
)

// The parsers of what a visitor posts or a site stores: none panics, and
// each answer keeps the shape PHP's has.

func FuzzJSON(f *testing.F) {
	for _, s := range []string{`{"a":[1,2.5,"\u00e9"]}`, `[]`, `{}`, `"\ud83d\ude00"`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, decode := range []func(string) (Value, bool){DecodeJSON, DecodeObjects} {
			v, ok := decode(s)
			if !ok {
				continue
			}
			for _, encode := range []func(Value) (string, bool){EncodeJSON, EncodePretty} {
				if out, ok := encode(v); ok && !utf8.ValidString(out) {
					t.Fatalf("%q: %q", s, out)
				}
			}
		}
	})
}

func FuzzScan(f *testing.F) {
	for _, s := range []string{`[text* a "x|y"]`, `[checkbox c free_text "a" "b"] [select s]`, `[text`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, tag := range Scan(s) {
			if tag.Name != "" && !isName(tag.Name) {
				t.Fatalf("%q: name %q", s, tag.Name)
			}
		}
		_ = AdminTags(Scan(s))
	})
}

func FuzzBody(f *testing.F) {
	f.Add(`{"a": "[x]", "b": [x]}`, "v")
	f.Add(`"\"[x]\\"`, "\"")
	f.Fuzz(func(t *testing.T, body, value string) {
		data := NewArray()
		data.Set("x", Str(value))
		if out, fail := ReplaceBody(body, data, Scan("[checkbox x]")); fail == nil && utf8.ValidString(body) && utf8.ValidString(value) && !utf8.ValidString(out) {
			t.Fatalf("%q %q: %q", body, value, out)
		}
	})
}

func FuzzAddresses(f *testing.F) {
	f.Add("a@example.test", "http://11.200.0.10:8080/x")
	f.Add(`"a\"b"@[IPv6:::1]`, "http://user@h/")
	f.Fuzz(func(t *testing.T, email, url string) {
		_ = ValidEmail(email)
		_ = ValidURL(url, "http://wp.test")
		_ = Scrub(Str(email))
		_, _ = Canonical(url)
	})
}

func FuzzSpecialTags(f *testing.F) {
	f.Add("[_raw_a key] [_site_title]\n[x y z]")
	f.Fuzz(func(t *testing.T, s string) {
		props := NewArray()
		props.Set("special_mail_tags", Str(s))
		_, _ = SpecialData(props, NewArray(), func(_ string, given Value) (Value, error) { return given, nil })
		_ = Placeholders(s)
	})
}
