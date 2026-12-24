// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import "testing"

func TestV(t *testing.T) {
	// String.
	v := S("hello")
	if v.String() != "hello" {
		t.Errorf("S(hello).String() = %q", v.String())
	}
	if v.K != Str {
		t.Errorf("S(hello).K = %v", v.K)
	}

	// Int.
	v = I(42)
	if v.Int() != 42 {
		t.Errorf("I(42).Int() = %d", v.Int())
	}

	// Bool.
	v = B(true)
	if !Truthy(v) {
		t.Error("B(true) not truthy")
	}
	v = B(false)
	if Truthy(v) {
		t.Error("B(false) truthy")
	}

	// Array.
	a := NewArray()
	a.Set("key", S("val"))
	if a.Get("key").String() != "val" {
		t.Errorf("array Get = %q", a.Get("key").String())
	}
	if !a.Isset("key") {
		t.Error("array key not Isset")
	}
	if a.Isset("missing") {
		t.Error("array missing is Isset")
	}
}

func TestMap(t *testing.T) {
	m := Map("a", 1, "b", "two")
	if m.Get("a").Int() != 1 {
		t.Errorf("Map a = %v", m.Get("a"))
	}
	if m.Get("b").String() != "two" {
		t.Errorf("Map b = %v", m.Get("b"))
	}
}

func TestList(t *testing.T) {
	l := List("x", "y", "z")
	if l.Len() != 3 {
		t.Errorf("List len = %d", l.Len())
	}
}

func TestJSON(t *testing.T) {
	v, ok := DecodeJSON(`{"a":1,"b":"two"}`)
	if !ok {
		t.Fatal("DecodeJSON failed")
	}
	if v.Get("a").Int() != 1 {
		t.Errorf("JSON a = %v", v.Get("a"))
	}
	if v.Get("b").String() != "two" {
		t.Errorf("JSON b = %v", v.Get("b"))
	}
	encoded := EncodeJSON(v)
	if encoded == "" {
		t.Error("EncodeJSON empty")
	}
}

func TestEscHTML(t *testing.T) {
	cases := []struct{ in, want string }{
		{"hello", "hello"},
		{"<script>", "&lt;script&gt;"},
		{`a "b" c`, "a &quot;b&quot; c"},
		{"a & b", "a &amp; b"},
		{"a 'b' c", "a &#039;b&#039; c"},
	}
	for _, c := range cases {
		got := EscHTML(c.in)
		if got != c.want {
			t.Errorf("EscHTML(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestParseCSS(t *testing.T) {
	rules := Map(
		".container", Map("max-width", "1200px", "margin", "0 auto"),
	)
	css := parseCSS(rules, "", "")
	if css == "" {
		t.Error("parseCSS returned empty")
	}
	if !contains(css, ".container{") {
		t.Errorf("parseCSS missing selector: %s", css)
	}
	if !contains(css, "max-width:1200px;") {
		t.Errorf("parseCSS missing prop: %s", css)
	}

	// With media query.
	mqCSS := parseCSS(rules, "", "921px")
	if !contains(mqCSS, "@media (max-width:921px)") {
		t.Errorf("parseCSS missing media: %s", mqCSS)
	}
}

func TestGlobalPaletteCSS(t *testing.T) {
	Bind(nilHost{})
	css := globalPaletteCSS()
	if !contains(css, ":root{") {
		t.Errorf("missing :root: %s", css)
	}
	if !contains(css, "--ast-global-color-0:") {
		t.Errorf("missing palette var: %s", css)
	}
}

func TestDefaultStrings(t *testing.T) {
	Bind(nilHost{})
	s := astraDefaultStrings("string-header-skip-link")
	if s != "Skip to content" {
		t.Errorf("skip link = %q", s)
	}
	s = astraDefaultStrings("string-404-sub-title")
	if s == "" {
		t.Error("404 sub title empty")
	}
}

func contains(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// nilHost is a minimal Host for tests.
type nilHost struct{}

func (nilHost) Filter(hook string, value V, args ...V) V          { return value }
func (nilHost) Do(hook string, args ...V) string                   { return "" }
func (nilHost) Is(name string, args ...V) (bool, error)            { return false, nil }
func (nilHost) Print(name string, args ...V) (string, error)       { return "", nil }
func (nilHost) Get(name string, args ...V) (V, error)              { return none, nil }
func (nilHost) Context(name string, args ...V) (V, error)          { return none, nil }
func (nilHost) HavePosts() bool                                    { return false }
func (nilHost) ThePost()                                           {}
func (nilHost) RewindPosts()                                       {}
func (nilHost) ResetPostdata()                                     {}
func (nilHost) Part(kind Part, slug, name string, args V) string   { return "" }
func (nilHost) Option(name string) (V, bool, error)                { return none, false, nil }
func (nilHost) Meta(id int64, key string) (V, error)               { return S(""), nil }
func (nilHost) Can(capability string) bool                         { return false }
func (nilHost) Nonce(action string) string                         { return "" }
func (nilHost) Translate(text, context string) string              { return text }
func (nilHost) Plural(s, p string, n int64, ctx string) string     { return s }
func (nilHost) AddSupport(feature string, args ...V) error         { return nil }
func (nilHost) RegisterNavMenus(locations [][2]string) error       { return nil }
func (nilHost) RegisterSidebar(args V) (string, error)             { return "", nil }
func (nilHost) AddImageSize(n string, w, h uint32, crop V) error   { return nil }
func (nilHost) AddEditorStyle(files ...string) error               { return nil }
func (nilHost) SetContentWidth(width uint32) error                 { return nil }
func (nilHost) Register(a Asset) error                             { return nil }
func (nilHost) Enqueue(script bool, handle string) error           { return nil }
func (nilHost) Deregister(script bool, handle string) error        { return nil }
func (nilHost) AddInline(script bool, h, data string, b bool) error { return nil }
func (nilHost) Localize(handle, name string, l10n V) error         { return nil }
func (nilHost) RemoveCore(hook, fn string, priority int32) error   { return nil }
