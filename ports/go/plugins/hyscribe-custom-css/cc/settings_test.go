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
		// StripTags treats </style... as a tag start (/ follows <), and
		// <script... likewise. With no literal > to close, the tag
		// scanner consumes through to the end. The result is empty,
		// which is safe (no script can run).
		{"</style&gt;<script&gt;alert(1)</script&gt;", ""},
		// XSS: nested tag hides </style>.
		// StripTags strips <b>, leaving </style> and <script> tags
		// which the second StripTags pass removes. Safe: no script.
		{"<<b>/style><script>alert(1)</script>", "alert(1)"},
		// Split injection: removeStyleClose bypass.
		// </st</styleyle -> after StripTags (/ follows <), consumed as tag.
		{"</st</styleyle>alert(1)", "alert(1)"},
		// CSS4 media query: < not followed by letter or / is preserved.
		{"@media (width < 600px) { nav > a { color: red; } }", "@media (width < 600px) { nav > a { color: red; } }"},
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

func TestEscTextarea(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{`<script>`, "&lt;script&gt;"},
		{`"hello"`, "&quot;hello&quot;"},
		// EscTextarea always encodes &, even in valid entities.
		{"&gt;", "&amp;gt;"},
		{"&amp;", "&amp;amp;"},
		{"Q&A", "Q&amp;A"},
		// CSS with &gt; should encode the & so it round-trips correctly.
		{"h1 &gt; h2 { color: red; }", "h1 &amp;gt; h2 { color: red; }"},
	}
	for _, tc := range tests {
		got := EscTextarea(tc.input)
		if got != tc.want {
			t.Errorf("EscTextarea(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestEscTextareaInPage(t *testing.T) {
	// When stored CSS contains &gt;, the textarea must show &amp;gt; so the
	// browser sends back &gt; unchanged on the next save.
	html := RenderPage("h1 &gt; h2 {}", "", "")
	if strings.Contains(html, `>h1 &gt;`) || !strings.Contains(html, "&amp;gt;") {
		t.Errorf("textarea should encode & in &gt; as &amp;gt;, got page containing the textarea value unescaped")
	}
}
