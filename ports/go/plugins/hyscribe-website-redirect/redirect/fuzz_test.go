// SPDX-License-Identifier: AGPL-3.0-or-later

package redirect

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzDecide checks that any request and settings are decided without a
// panic, and that a redirect goes to an http or https URL with a host whose
// markup never carries the destination unescaped.
func FuzzDecide(f *testing.F) {
	for _, seed := range [][3]string{
		{"https://example.com", "/news/india?page=2", ""},
		{"http://127.0.0.1:8090/new", "/old?a=%zz&b=+", "mode=app,x[]"},
		{"https://u@[::1]:80/p?q#f", "/wp-admin#x", ",,="},
		{"javascript://alert(1)", "/?rest_route=/", "%"},
	} {
		f.Add(seed[0], seed[1], seed[2])
	}
	f.Fuzz(func(t *testing.T, url, uri, excluded string) {
		plan, ok := Decide(Settings{Status: "1", URL: url, ExcludeQuery: excluded, ExcludePaths: excluded}, uri, "http://127.0.0.1:8090/")
		if !ok {
			return
		}
		u, parsed := ParseURL(plan.Destination)
		if !parsed || !(asciiEqualFold(u.Scheme, "http") || asciiEqualFold(u.Scheme, "https")) {
			t.Fatalf("%q from %q is not an http URL", plan.Destination, url)
		}
		js := JSString(plan.Destination)
		if strings.ContainsAny(js[1:len(js)-1], "<>\"'&") || !strings.Contains(Page(plan.Destination), js) {
			t.Fatalf("script carries markup: %q", js)
		}
	})
}

// FuzzSanitize checks that the settings' sanitizers keep to what they allow.
func FuzzSanitize(f *testing.F) {
	for _, seed := range []string{"utm source, mode=app!,,x[]", " /a,\n<b>/c</b> ", "&amp;<'\"&#xD800;", "https://example.org:444/a?b"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		for _, c := range SanitizeQueryParams(raw) {
			if !(c < 0x80 && (isASCIIAlnum(byte(c)) || strings.ContainsRune("_-+[]=%,", c))) {
				t.Fatalf("query list keeps %q", c)
			}
		}
		if s := SanitizeTextField(raw); strings.ContainsAny(s, "\r\n\t") || s != phpTrim(s) || percentOctet(s) >= 0 || !utf8.ValidString(s) {
			t.Fatalf("text field keeps %q", s)
		}
		if s := EscHTML(raw); strings.ContainsAny(s, "<>\"'") {
			t.Fatalf("escaped text keeps markup: %q", s)
		}
		if d := SanitizeDestination(raw); d != "" && SanitizeDestination(d) != d {
			t.Fatalf("destination %q is not stable", d)
		}
	})
}
