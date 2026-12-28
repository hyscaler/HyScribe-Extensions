// SPDX-License-Identifier: AGPL-3.0-or-later

package cc

import (
	"strings"
	"testing"
)

func TestParseCSS(t *testing.T) {
	tests := []struct {
		json string
		want string
	}{
		{`{"sccss-content":"body { color: red; }"}`, "body { color: red; }"},
		{`{"sccss-content":""}`, ""},
		{`{}`, ""},
		{``, ""},
		{`{"sccss-content":"h1 { font-size: 2em; }\n.test { margin: 0; }"}`, "h1 { font-size: 2em; }\n.test { margin: 0; }"},
	}
	for _, tc := range tests {
		got := ParseCSS(tc.json)
		if got != tc.want {
			t.Errorf("ParseCSS(%q) = %q, want %q", tc.json, got, tc.want)
		}
	}
}

func TestSettingsJSON(t *testing.T) {
	css := "body { color: red; }"
	json := SettingsJSON(css)
	parsed := ParseCSS(json)
	if parsed != css {
		t.Errorf("round trip: got %q, want %q", parsed, css)
	}
}

func TestSettingsJSONSpecialChars(t *testing.T) {
	css := `h1 > .child { content: "hello"; }`
	json := SettingsJSON(css)
	parsed := ParseCSS(json)
	if parsed != css {
		t.Errorf("round trip: got %q, want %q", parsed, css)
	}
}

func TestStripTags(t *testing.T) {
	tests := []struct{ input, want string }{
		{"body { color: red; }", "body { color: red; }"},
		{"<script>alert(1)</script>body{}", "alert(1)body{}"},
		{"h1 > h2 {}", "h1 > h2 {}"},
		{"", ""},
	}
	for _, tc := range tests {
		got := StripTags(tc.input)
		if got != tc.want {
			t.Errorf("StripTags(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestCleanCSS(t *testing.T) {
	tests := []struct{ input, want string }{
		{"body { color: red; }", "body { color: red; }"},
		{"h1 &gt; h2 { margin: 0; }", "h1 > h2 { margin: 0; }"},
		{"<style>body{}</style>", "body{}"},
		{"", ""},
		// XSS: entity-encoded close + script must not survive.
		{"</style&gt;<script&gt;alert(1)</script&gt;", "alert(1)"},
		// XSS: nested tag hides </style>.
		{"<<b>/style><script>alert(1)</script>", "alert(1)"},
	}
	for _, tc := range tests {
		got := CleanCSS(tc.input)
		if got != tc.want {
			t.Errorf("CleanCSS(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestRenderStyle(t *testing.T) {
	css := "body { color: red; }"
	got := RenderStyle(css)
	if !strings.Contains(got, `<style id="sccss">`) {
		t.Errorf("missing style tag")
	}
	if !strings.Contains(got, css) {
		t.Errorf("missing CSS content")
	}
	if !strings.HasSuffix(got, "</style>") {
		t.Errorf("missing closing style tag")
	}
}

func TestRenderStyleEmpty(t *testing.T) {
	if RenderStyle("") != "" {
		t.Error("empty CSS should return empty string")
	}
}

func TestRenderStyleXSS(t *testing.T) {
	got := RenderStyle("<script>alert(1)</script>body{}")
	if strings.Contains(got, "<script>") {
		t.Error("script tags should be stripped")
	}
	if !strings.Contains(got, "body{}") {
		t.Error("CSS should remain")
	}
}

func TestSettingsLink(t *testing.T) {
	link := SettingsLink()
	if !strings.Contains(link, PageSlug) {
		t.Errorf("missing page slug")
	}
	if !strings.Contains(link, "Add CSS") {
		t.Errorf("missing link text")
	}
}

func TestReadStringEscapes(t *testing.T) {
	tests := []struct {
		json string
		want string
	}{
		// \b and \f
		{`{"k":"a\bb"}`, "a\bb"},
		{`{"k":"a\fb"}`, "a\fb"},
		// \uXXXX BMP
		{`{"k":"\u0048\u0049"}`, "HI"},
		// surrogate pair: U+1F600 = \uD83D\uDE00
		{`{"k":"\uD83D\uDE00"}`, "\U0001F600"},
		// lone low surrogate kept as replacement char
		{`{"k":"\uDC00"}`, string(rune(0xDC00))},
	}
	for _, tc := range tests {
		m := ParsePostData(tc.json)
		if m["k"] != tc.want {
			t.Errorf("ParsePostData(%s)[k] = %q, want %q", tc.json, m["k"], tc.want)
		}
	}
}

func TestEscHTML(t *testing.T) {
	got := EscHTML(`<script>"hello"</script>`)
	if strings.Contains(got, "<") || strings.Contains(got, ">") {
		t.Errorf("EscHTML should escape angle brackets, got %q", got)
	}
}
