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
	// Check all defined keys return non-empty.
	keys := []string{
		"string-search-nothing-found", "string-search-nothing-found-message",
		"string-comment-reply-link", "string-comment-title-reply",
		"string-blog-page-links-before", "string-blog-meta-author-by",
		"string-blog-navigation-next", "string-blog-navigation-previous",
		"string-content-nothing-found-message",
	}
	for _, k := range keys {
		if astraDefaultStrings(k) == "" {
			t.Errorf("astraDefaultStrings(%q) is empty", k)
		}
	}
	// Unknown key returns empty.
	if astraDefaultStrings("nonexistent") != "" {
		t.Error("unknown key should return empty")
	}
}

func TestAstraAttr(t *testing.T) {
	Bind(nilHost{})
	out := astraAttr("sidebar", Map("id", "secondary", "class", "widget-area"))
	if !contains(out, "id=") {
		t.Errorf("astraAttr missing id: %s", out)
	}
	if !contains(out, "class=") {
		t.Errorf("astraAttr missing class: %s", out)
	}
	// Without attrs: default class = context.
	out = astraAttr("main-header-bar", NewArray())
	if !contains(out, "main-header-bar") {
		t.Errorf("astraAttr missing default class: %s", out)
	}
}

func TestAstraPageLayout(t *testing.T) {
	Bind(nilHost{})
	layout := astraPageLayout()
	// Default from defaults map is "right-sidebar".
	if layout != "right-sidebar" {
		t.Errorf("default layout = %q, want right-sidebar", layout)
	}
}

func TestAstraBodyClasses(t *testing.T) {
	Bind(nilHost{})
	classes := astraBodyClasses(NewArray())
	found := false
	for _, v := range classes.Values() {
		if v.String() == "ast-desktop" {
			found = true
		}
	}
	if !found {
		t.Error("body classes missing ast-desktop")
	}
	// Should have version class.
	hasVer := false
	for _, v := range classes.Values() {
		if contains(v.String(), "astra-") {
			hasVer = true
		}
	}
	if !hasVer {
		t.Error("body classes missing version class")
	}
}

func TestAstra404PageLayout(t *testing.T) {
	Bind(nilHost{})
	// Not on 404, should pass through.
	layout := astra404PageLayout("right-sidebar")
	if layout != "right-sidebar" {
		t.Errorf("non-404 layout = %q", layout)
	}
}

func TestTypographyCSS(t *testing.T) {
	Bind(nilHost{})
	css := typographyCSS()
	// Should contain the system font stack since body-font-family defaults to "inherit".
	if !contains(css, "font-family:") {
		t.Errorf("typography CSS missing font-family: %s", css)
	}
}

func TestTemplateFiles(t *testing.T) {
	files := Files()
	if len(files) == 0 {
		t.Fatal("no template files registered")
	}
	want := []string{
		"header.php", "footer.php", "index.php", "single.php", "page.php",
		"archive.php", "search.php", "404.php", "sidebar.php", "comments.php",
		"searchform.php", "template-parts/content-blog.php",
		"template-parts/header/header-main-layout.php",
		"template-parts/footer/footer-sml-layout.php",
		"template-parts/blog/blog-layout.php",
	}
	for _, w := range want {
		found := false
		for _, f := range files {
			if f == w {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing template %s", w)
		}
	}
}

func TestRender(t *testing.T) {
	Bind(nilHost{})
	// Render a simple template.
	out, err := Render("searchform.php")
	if err != nil {
		t.Fatalf("Render searchform: %v", err)
	}
	if !contains(out, "search-form") {
		t.Errorf("searchform output missing search-form class: %s", out[:min(len(out), 200)])
	}
}

func TestSmallFooter(t *testing.T) {
	Bind(nilHost{})
	// Default: empty section = no output.
	out := astraGetSmallFooter("footer-sml-section-1")
	if out != "" {
		t.Errorf("default small footer should be empty, got %q", out)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Extended V type tests for coverage.

func TestVFloat(t *testing.T) {
	v := F(3.14)
	if v.K != Float {
		t.Errorf("F kind = %v", v.K)
	}
	if v.Float() != 3.14 {
		t.Errorf("F(3.14).Float() = %f", v.Float())
	}
	if v.Int() != 3 {
		t.Errorf("F(3.14).Int() = %d", v.Int())
	}
	if v.String() != "3.14" {
		t.Errorf("F(3.14).String() = %q", v.String())
	}
}

func TestVStringConversions(t *testing.T) {
	cases := []struct {
		v    V
		want string
	}{
		{B(true), "1"},
		{B(false), ""},
		{I(0), "0"},
		{I(42), "42"},
		{I(-7), "-7"},
		{F(0.5), "0.5"},
		{S("hello"), "hello"},
		{none, ""},
	}
	for _, c := range cases {
		got := c.v.String()
		if got != c.want {
			t.Errorf("(%v).String() = %q, want %q", c.v.K, got, c.want)
		}
	}
}

func TestVArrayString(t *testing.T) {
	a := NewArray()
	s := a.String()
	if s != "Array" {
		t.Errorf("empty array String() = %q, want Array", s)
	}
}

func TestVEmpty(t *testing.T) {
	cases := []struct {
		v    V
		want bool
	}{
		{none, true},
		{B(false), true},
		{B(true), false},
		{I(0), true},
		{I(1), false},
		{I(-1), false},
		{F(0.0), true},
		{F(0.1), false},
		{S(""), true},
		{S("0"), true},
		{S("1"), false},
		{S("false"), false},
		{NewArray(), true},
	}
	for _, c := range cases {
		got := Empty(c.v)
		if got != c.want {
			t.Errorf("Empty(%v %q) = %v, want %v", c.v.K, c.v.String(), got, c.want)
		}
	}
}

func TestVTruthy(t *testing.T) {
	if Truthy(none) {
		t.Error("null should not be truthy")
	}
	if Truthy(B(false)) {
		t.Error("false should not be truthy")
	}
	if !Truthy(B(true)) {
		t.Error("true should be truthy")
	}
	if Truthy(I(0)) {
		t.Error("0 should not be truthy")
	}
	if !Truthy(I(1)) {
		t.Error("1 should be truthy")
	}
	if !Truthy(S("x")) {
		t.Error("non-empty string should be truthy")
	}
	if Truthy(S("")) {
		t.Error("empty string should not be truthy")
	}
	if Truthy(S("0")) {
		t.Error("'0' should not be truthy")
	}
}

func TestVIsNumeric(t *testing.T) {
	cases := []struct {
		v    V
		want bool
	}{
		{S("42"), true},
		{S("3.14"), true},
		{S("1e3"), true},
		{S("abc"), false},
		{S(""), false},
		{I(42), true},
		{F(3.14), true},
		{B(true), false},
	}
	for _, c := range cases {
		got := c.v.IsNumeric()
		if got != c.want {
			t.Errorf("IsNumeric(%q) = %v, want %v", c.v.String(), got, c.want)
		}
	}
}

func TestVIntConversions(t *testing.T) {
	cases := []struct {
		v    V
		want int64
	}{
		{S("42"), 42},
		{S("3.14"), 3},
		{S("abc"), 0},
		{S(""), 0},
		{I(99), 99},
		{F(2.9), 2},
		{B(true), 1},
		{B(false), 0},
	}
	for _, c := range cases {
		got := c.v.Int()
		if got != c.want {
			t.Errorf("(%v %q).Int() = %d, want %d", c.v.K, c.v.String(), got, c.want)
		}
	}
}

func TestVFloatConversions(t *testing.T) {
	cases := []struct {
		v    V
		want float64
	}{
		{S("3.14"), 3.14},
		{S("42"), 42},
		{I(5), 5},
		{F(2.5), 2.5},
		{B(true), 1},
		{B(false), 0},
	}
	for _, c := range cases {
		got := c.v.Float()
		if got != c.want {
			t.Errorf("(%v).Float() = %f, want %f", c.v.String(), got, c.want)
		}
	}
}

func TestVAt(t *testing.T) {
	v := Map("a", Map("b", Map("c", "deep")))
	got := v.At("a", "b", "c")
	if got.String() != "deep" {
		t.Errorf("At(a,b,c) = %q", got.String())
	}
	got = v.At("a", "missing")
	if got.K != Null {
		t.Error("At missing key should be null")
	}
}

func TestVExists(t *testing.T) {
	v := Map("key", "val")
	if !v.Exists("key") {
		t.Error("Exists should be true for existing key")
	}
	if v.Exists("nope") {
		t.Error("Exists should be false for missing key")
	}
}

func TestVUnset(t *testing.T) {
	v := Map("a", 1, "b", 2, "c", 3)
	v.Unset("b")
	if v.Isset("b") {
		t.Error("Unset should remove key")
	}
	if !v.Isset("a") || !v.Isset("c") {
		t.Error("Unset should not affect other keys")
	}
}

func TestVCopy(t *testing.T) {
	v := Map("x", 1, "y", 2)
	c := v.Copy()
	c.Set("x", I(99))
	if v.Get("x").Int() != 1 {
		t.Error("Copy should be independent")
	}
	if c.Get("x").Int() != 99 {
		t.Error("Copy mutation failed")
	}
}

func TestVIs(t *testing.T) {
	if !S("hello").Is("hello") {
		t.Error("Is should match")
	}
	if S("hello").Is("world") {
		t.Error("Is should not match")
	}
	if I(42).Is("42") {
		t.Error("Is only matches Str kind")
	}
}

func TestVLen(t *testing.T) {
	a := List("a", "b", "c")
	if a.Len() != 3 {
		t.Errorf("Len = %d, want 3", a.Len())
	}
	if S("hello").Len() != 0 {
		t.Error("non-array Len should be 0")
	}
}

func TestVValues(t *testing.T) {
	a := Map("x", 1, "y", 2)
	vals := a.Values()
	if len(vals) != 2 {
		t.Errorf("Values len = %d, want 2", len(vals))
	}
}

func TestVNum(t *testing.T) {
	v := S("42")
	n := v.Num()
	if n.K != Int || n.Int() != 42 {
		t.Errorf("Num('42') = %v %d", n.K, n.Int())
	}
	v = S("3.14")
	n = v.Num()
	if n.K != Float {
		t.Errorf("Num('3.14').K = %v", n.K)
	}
}

func TestLoose(t *testing.T) {
	if !Loose(S("1"), I(1)) {
		t.Error("Loose('1', 1) should be true")
	}
	if !Loose(S("0"), B(false)) {
		t.Error("Loose('0', false) should be true")
	}
	if !Loose(S(""), none) {
		t.Error("Loose('', null) should be true")
	}
	if Loose(S("a"), S("b")) {
		t.Error("Loose('a', 'b') should be false")
	}
}

func TestKeysOf(t *testing.T) {
	v := Map("b", 1, "a", 2, "c", 3)
	keys := keysOf(v)
	if len(keys) != 3 {
		t.Errorf("keysOf len = %d", len(keys))
	}
	// First key should be "b" (insertion order).
	if keys[0] != "b" {
		t.Errorf("first key = %q, want b", keys[0])
	}
}

func TestAbsint(t *testing.T) {
	if absint(I(-5)) != 5 {
		t.Error("absint(-5) failed")
	}
	if absint(I(5)) != 5 {
		t.Error("absint(5) failed")
	}
	if absint(I(0)) != 0 {
		t.Error("absint(0) failed")
	}
}

func TestRawurlencode(t *testing.T) {
	got := rawurlencode("hello world")
	if got != "hello%20world" {
		t.Errorf("rawurlencode = %q", got)
	}
	got = rawurlencode("a+b&c=d")
	if !contains(got, "%26") || !contains(got, "%3D") {
		t.Errorf("rawurlencode special chars = %q", got)
	}
}

func TestHexColor(t *testing.T) {
	// hexColor returns the sanitized hex or "" if invalid.
	if hexColor("#ff0000") == "" {
		t.Error("hexColor #ff0000 should be valid")
	}
	if hexColor("#FFF") == "" {
		t.Error("hexColor #FFF should be valid")
	}
	if hexColor("red") != "" {
		t.Error("hexColor red should be empty")
	}
	if hexColor("#gggggg") != "" {
		t.Error("hexColor #gggggg should be empty")
	}
}

func TestFloatString(t *testing.T) {
	v := F(3.14)
	s := v.String()
	if s != "3.14" {
		t.Errorf("F(3.14).String() = %q", s)
	}
	v = F(1.0)
	s = v.String()
	if s != "1" {
		t.Errorf("F(1.0).String() = %q", s)
	}
}

func TestJSONHex4(t *testing.T) {
	// Test through EncodeJSON with a string containing non-ASCII.
	v := S("caf\u00e9")
	encoded := EncodeJSON(v)
	if encoded == "" {
		t.Error("EncodeJSON empty")
	}
}

func TestJSONDecodeEdgeCases(t *testing.T) {
	// Whitespace.
	v, ok := DecodeJSON("  42  ")
	if !ok || v.Int() != 42 {
		t.Error("whitespace decode failed")
	}
	// Escaped string.
	v, ok = DecodeJSON(`"hello\nworld"`)
	if !ok || !contains(v.String(), "\n") {
		t.Errorf("escaped string = %q", v.String())
	}
	// Unicode escape.
	v, ok = DecodeJSON(`"\u0041"`)
	if !ok || v.String() != "A" {
		t.Errorf("unicode escape = %q", v.String())
	}
	// Nested.
	v, ok = DecodeJSON(`{"a":{"b":[1,2]}}`)
	if !ok || v.At("a", "b").Len() != 2 {
		t.Error("nested decode failed")
	}
	// Invalid.
	_, ok = DecodeJSON(`{invalid}`)
	if ok {
		t.Error("invalid JSON should fail")
	}
}

func TestVNumericString(t *testing.T) {
	cases := []struct {
		s    string
		want bool
	}{
		{"42", true}, {"3.14", true}, {"1e3", true}, {".5", true},
		{"+1", true}, {"-1.5e3", true}, {"", false}, {"abc", false},
		{" 1", true}, {"0x1A", false}, {"00", true},
	}
	for _, c := range cases {
		got := S(c.s).IsNumeric()
		if got != c.want {
			t.Errorf("IsNumeric(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}

func TestVPushToNonArray(t *testing.T) {
	v := S("not array")
	// Push on non-array is a no-op.
	v.Push(S("x"))
	if v.String() != "not array" {
		t.Error("Push on non-array should be no-op")
	}
}

func TestVSetOnNonArray(t *testing.T) {
	v := S("not array")
	v.Set("key", S("val"))
	// Set on non-array is a no-op.
	if v.String() != "not array" {
		t.Error("Set on non-array should be no-op")
	}
}

func TestVCopyNonArray(t *testing.T) {
	v := I(42)
	c := v.Copy()
	if c.Int() != 42 {
		t.Error("Copy of non-array should return same value")
	}
}

func TestVCopyNull(t *testing.T) {
	c := none.Copy()
	if c.K != Null {
		t.Error("Copy of null should be null")
	}
}

func TestEncodeJSONTypes(t *testing.T) {
	cases := []struct {
		v    V
		want string
	}{
		{none, "null"},
		{B(true), "true"},
		{B(false), "false"},
		{I(42), "42"},
		{S("hello"), `"hello"`},
	}
	for _, c := range cases {
		got := EncodeJSON(c.v)
		if got != c.want {
			t.Errorf("EncodeJSON(%v) = %q, want %q", c.v.K, got, c.want)
		}
	}
}

func TestEncodeJSONArray(t *testing.T) {
	a := List("a", "b")
	j := EncodeJSON(a)
	if j != `["a","b"]` {
		t.Errorf("EncodeJSON list = %q", j)
	}
	m := Map("key", "val")
	j = EncodeJSON(m)
	if j != `{"key":"val"}` {
		t.Errorf("EncodeJSON map = %q", j)
	}
}

func TestEncodeJSONEscaping(t *testing.T) {
	v := S("line1\nline2\ttab\"quote\\back")
	j := EncodeJSON(v)
	if !contains(j, `\n`) || !contains(j, `\t`) || !contains(j, `\"`) || !contains(j, `\\`) {
		t.Errorf("EncodeJSON escaping = %q", j)
	}
}

func TestDecodeJSONStrEscapes(t *testing.T) {
	v, ok := DecodeJSON(`"tab\there\nnewline\\backslash\/slash"`)
	if !ok {
		t.Fatal("decode failed")
	}
	s := v.String()
	if !contains(s, "\t") || !contains(s, "\n") || !contains(s, "\\") || !contains(s, "/") {
		t.Errorf("string escapes = %q", s)
	}
}

func TestDecodeJSONNumber(t *testing.T) {
	v, ok := DecodeJSON(`-3.14e2`)
	if !ok {
		t.Fatal("decode failed")
	}
	if v.Float() != -314.0 {
		t.Errorf("number = %f", v.Float())
	}
}

func TestMastheadToggleWithLabel(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("header-main-menu-label", "Menu")
	Bind(h)
	out := capture(mastheadToggleButtonsPrimary)
	if !contains(out, "mobile-menu") {
		t.Error("toggle with label missing mobile-menu span")
	}
}

func TestDynamicHeaderContentTextHTML(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map(
		"header-main-rt-section", "text-html",
		"header-display-outside-menu", true,
		"header-main-rt-section-html", "<p>Custom HTML</p>",
	)
	Bind(h)
	out := capture(headerCustomItemOutsideMenu)
	if !contains(out, "ast-custom-html") {
		t.Error("text-html header item missing class")
	}
}

func TestDynamicHeaderContentWidget(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map(
		"header-main-rt-section", "widget",
		"header-display-outside-menu", true,
	)
	Bind(h)
	out := capture(headerCustomItemOutsideMenu)
	if !contains(out, "ast-masthead-custom-menu-items") {
		t.Error("widget header item missing wrapper")
	}
}

func TestTypographyCSSWithExtras(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map(
		"body-font-family", "Roboto",
		"body-font-extras", Map(
			"line-height", "1.6",
			"line-height-unit", "em",
			"text-transform", "uppercase",
			"letter-spacing", "0.5",
			"letter-spacing-unit", "px",
		),
		"para-margin-bottom", "1.5",
	)
	Bind(h)
	css := typographyCSS()
	if !contains(css, "1.6em") {
		t.Error("missing line-height")
	}
	if !contains(css, "uppercase") {
		t.Error("missing text-transform")
	}
	if !contains(css, "0.5px") {
		t.Error("missing letter-spacing")
	}
	if !contains(css, "1.5em") {
		t.Error("missing para margin")
	}
}

func TestAllDefaultStrings(t *testing.T) {
	Bind(nilHost{})
	keys := []string{
		"string-header-skip-link", "string-404-sub-title",
		"string-search-nothing-found", "string-search-nothing-found-message",
		"string-full-width-search-message", "string-full-width-search-placeholder",
		"string-comment-reply-link", "string-comment-edit-link",
		"string-comment-awaiting-moderation", "string-comment-title-reply",
		"string-comment-cancel-reply-link", "string-comment-label-submit",
		"string-comment-label-message", "string-comment-label-name",
		"string-comment-label-email", "string-comment-label-website",
		"string-comment-closed", "string-comment-navigation-title",
		"string-comment-navigation-next", "string-comment-navigation-previous",
		"string-blog-page-links-before", "string-single-page-links-before",
		"string-blog-meta-author-by", "string-blog-meta-leave-a-comment",
		"string-blog-meta-one-comment", "string-blog-meta-multiple-comment",
		"string-blog-navigation-next", "string-blog-navigation-previous",
		"string-content-nothing-found-message",
	}
	for _, k := range keys {
		s := astraDefaultStrings(k)
		if s == "" {
			t.Errorf("astraDefaultStrings(%q) is empty", k)
		}
	}
}

func TestParseCSSNonArray(t *testing.T) {
	css := parseCSS(S("not an array"), "", "")
	if css != "" {
		t.Error("non-array should return empty")
	}
}

func TestOwnWithHooks(t *testing.T) {
	// own() runs the theme's own hooks. The hooks are populated by init().
	Bind(nilHost{})
	// body_class is a registered filter.
	v, out := own("body_class", []V{NewArray()})
	_ = out
	// Should have run the blog body classes filter.
	if v.K != Arr {
		t.Error("own body_class should return array")
	}
}

func TestOwnActionHooks(t *testing.T) {
	Bind(nilHost{})
	// wp_head is a registered action with multiple callbacks.
	_, out := own("wp_head", nil)
	_ = out // Multiple callbacks fire.
}

func TestOwnFilterChain(t *testing.T) {
	Bind(nilHost{})
	// excerpt_length is a registered filter.
	v, _ := own("excerpt_length", []V{I(55)})
	// Default excerpt count is 55, same as input.
	if v.Int() != 55 {
		t.Errorf("excerpt_length = %d, want 55", v.Int())
	}
}

func TestCallValid(t *testing.T) {
	Bind(nilHost{})
	// Call the first registered hook (after_setup_theme).
	v, err := Call(0, nil)
	_ = v
	if err != nil {
		t.Errorf("Call(0) error: %v", err)
	}
}

func TestFailWithError(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	s := &Site{h: h, values: map[string]V{}}
	site = s
	// Regular error.
	import_errors_New := func(msg string) error {
		return &testError{msg}
	}
	s.fail("test_fn", import_errors_New("some error"))
	if s.err == nil {
		t.Error("fail should record error")
	}
	// Second error should not overwrite first.
	s.fail("test_fn2", import_errors_New("second"))
	if !contains(s.err.Error(), "some error") {
		t.Error("first error should be kept")
	}
}

type testError struct{ msg string }

func (e *testError) Error() string { return e.msg }

func TestFailUnservedError(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	s := &Site{h: h, values: map[string]V{}}
	site = s
	s.fail("test_fn", &testError{"not served by this host yet"})
	if len(s.Unserved) != 1 {
		t.Error("unserved should be recorded")
	}
	if s.err != nil {
		t.Error("unserved should not set err")
	}
}

func TestVFloatConversionsMore(t *testing.T) {
	// Test dvalToLval path.
	v := F(1e18)
	i := v.Int()
	_ = i // Large float, may overflow.

	v = F(-1.5)
	if v.Int() != -1 {
		t.Errorf("F(-1.5).Int() = %d", v.Int())
	}
}

func TestVFloatStringMore(t *testing.T) {
	cases := []struct {
		f    float64
		want string
	}{
		{0, "0"},
		{1, "1"},
		{-1, "-1"},
		{0.5, "0.5"},
		{100.0, "100"},
		{1e15, "1.0E+15"},
	}
	for _, c := range cases {
		v := F(c.f)
		got := v.String()
		if got != c.want {
			t.Errorf("F(%g).String() = %q, want %q", c.f, got, c.want)
		}
	}
}

func TestVNumMore(t *testing.T) {
	// String that looks like float.
	v := S("1.5e2")
	n := v.Num()
	if n.Float() != 150 {
		t.Errorf("Num('1.5e2') = %f", n.Float())
	}
	// Non-numeric string.
	v = S("abc")
	n = v.Num()
	if n.Int() != 0 {
		t.Errorf("Num('abc').Int() = %d, want 0", n.Int())
	}
}

func TestLooseMore(t *testing.T) {
	// Array comparisons.
	if Loose(NewArray(), NewArray()) != true {
		t.Error("empty arrays should be loosely equal")
	}
	a := List("a")
	b := List("a")
	if !Loose(a, b) {
		t.Error("same arrays should be loosely equal")
	}
	if Loose(a, List("b")) {
		t.Error("different arrays should not be loosely equal")
	}
	// null vs false.
	if !Loose(none, B(false)) {
		t.Error("null == false should be true")
	}
	// null vs 0.
	if !Loose(none, I(0)) {
		t.Error("null == 0 should be true (PHP loose)")
	}
}

func TestGetPostThumbnailWithThumb(t *testing.T) {
	h := newFakeHost()
	h.conditionals["has_post_thumbnail"] = true
	Bind(h)
	out := capture(func() { astraGetPostThumbnail("<div>", "</div>") })
	if !contains(out, "<div>") || !contains(out, "</div>") {
		t.Error("thumbnail missing wrapper")
	}
}

func TestGetPostThumbnailNoThumb(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(func() { astraGetPostThumbnail("<div>", "</div>") })
	if out != "" {
		t.Error("no thumbnail should produce empty")
	}
}

func TestSmallFooterCustom(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("footer-sml-section-1", "custom", "footer-sml-section-1-credit", "My Copyright")
	Bind(h)
	out := astraGetSmallFooter("footer-sml-section-1")
	if !contains(out, "My Copyright") {
		t.Errorf("custom footer = %q", out)
	}
}

func TestSmallFooterMenu(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("footer-sml-section-1", "menu")
	Bind(h)
	out := astraGetSmallFooter("footer-sml-section-1")
	_ = out // wp_nav_menu returns empty from fakeHost.
}

func TestVFloatToInt(t *testing.T) {
	// dvalToLval converts float to int via PHP rules.
	cases := []struct {
		f    float64
		want int64
	}{
		{0, 0}, {1, 1}, {-1, -1}, {2.9, 2}, {-2.9, -2},
		{1e10, 10000000000}, {-1e10, -10000000000},
	}
	for _, c := range cases {
		got := F(c.f).Int()
		if got != c.want {
			t.Errorf("F(%g).Int() = %d, want %d", c.f, got, c.want)
		}
	}
}

func TestVNumAll(t *testing.T) {
	cases := []struct {
		s     string
		wantK Kind
	}{
		{"42", Int}, {"3.14", Float}, {"1e3", Float},
		{".5", Float}, {"+1", Int}, {"0", Int},
	}
	for _, c := range cases {
		n := S(c.s).Num()
		if n.K != c.wantK {
			t.Errorf("Num(%q).K = %v, want %v", c.s, n.K, c.wantK)
		}
	}
	// Bool converts to int.
	n := B(true).Num()
	if n.Int() != 1 {
		t.Errorf("Num(true).Int() = %d", n.Int())
	}
}

func TestVFloatAll(t *testing.T) {
	cases := []struct {
		v    V
		want float64
	}{
		{S(""), 0}, {S("3.14"), 3.14}, {S("1e3"), 1000},
		{S("abc"), 0}, {S(" 42"), 42},
		{NewArray(), 0},
	}
	for _, c := range cases {
		got := c.v.Float()
		if got != c.want {
			t.Errorf("(%v %q).Float() = %f, want %f", c.v.K, c.v.String(), got, c.want)
		}
	}
	// Non-empty array should return 1.
	a := List("x")
	if a.Float() != 1 {
		t.Errorf("non-empty array Float() = %f", a.Float())
	}
}

func TestDecodeJSONStringEscapes(t *testing.T) {
	// Test all JSON string escape sequences for str() coverage.
	cases := []struct {
		json string
		want string
	}{
		{`"\n"`, "\n"},
		{`"\r"`, "\r"},
		{`"\t"`, "\t"},
		{`"\\"`, "\\"},
		{`"\/"`, "/"},
		{`"\""`, "\""},
		{`"\b"`, "\b"},
		{`"\f"`, "\f"},
		{`"\u0041"`, "A"},
		{`"\u00e9"`, "\u00e9"},
	}
	for _, c := range cases {
		v, ok := DecodeJSON(c.json)
		if !ok {
			t.Errorf("decode %s failed", c.json)
			continue
		}
		if v.String() != c.want {
			t.Errorf("decode %s = %q, want %q", c.json, v.String(), c.want)
		}
	}
}

func TestEncodeJSONQuoteAll(t *testing.T) {
	// Test quote() coverage with special chars.
	v := S("line\n\r\t\b\f\\\"end")
	j := EncodeJSON(v)
	v2, ok := DecodeJSON(j)
	if !ok {
		t.Fatalf("round-trip failed for %q", j)
	}
	if v2.String() != v.String() {
		t.Errorf("round-trip: %q != %q", v2.String(), v.String())
	}
}

func TestEscHTMLNamedEntities(t *testing.T) {
	// Test named entity handling.
	cases := []struct {
		in, want string
	}{
		{"&amp;", "&amp;"},
		{"&lt;", "&lt;"},
		{"&gt;", "&gt;"},
		{"&quot;", "&quot;"},
		{"&#039;", "&#039;"},
		{"&copy;", "&copy;"},       // valid entity, kept
		{"&bogus;", "&amp;bogus;"}, // invalid entity, escaped
	}
	for _, c := range cases {
		got := EscHTML(c.in)
		if got != c.want {
			t.Errorf("EscHTML(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestGetOptionWithDefault(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	// Option doesn't exist, should return default.
	v := getOption("nonexistent", S("default-val"))
	if v.String() != "default-val" {
		t.Errorf("getOption default = %q", v.String())
	}
	// Option exists.
	h.options["my-option"] = S("stored")
	Bind(h)
	v = getOption("my-option", S("default-val"))
	if v.String() != "stored" {
		t.Errorf("getOption stored = %q", v.String())
	}
}

func TestValuesNonArray(t *testing.T) {
	v := S("hello")
	vals := v.Values()
	if vals != nil {
		t.Error("Values on non-array should be nil")
	}
}

func TestKeysOfNonArray(t *testing.T) {
	v := I(42)
	keys := keysOf(v)
	if keys != nil {
		t.Error("keysOf non-array should be nil")
	}
}

func TestSprintfEdgeCases(t *testing.T) {
	// Positional.
	got := sprintf("%2$s %1$s", "world", "hello")
	if got != "hello world" {
		t.Errorf("positional sprintf = %q", got)
	}
	// Escaped percent.
	got = sprintf("100%%")
	if got != "100%" {
		t.Errorf("escaped %% = %q", got)
	}
	// No args.
	got = sprintf("plain text")
	if got != "plain text" {
		t.Errorf("plain sprintf = %q", got)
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

func (nilHost) Filter(hook string, value V, args ...V) V            { return value }
func (nilHost) Do(hook string, args ...V) string                    { return "" }
func (nilHost) Is(name string, args ...V) (bool, error)             { return false, nil }
func (nilHost) Print(name string, args ...V) (string, error)        { return "", nil }
func (nilHost) Get(name string, args ...V) (V, error)               { return none, nil }
func (nilHost) Context(name string, args ...V) (V, error)           { return none, nil }
func (nilHost) HavePosts() bool                                     { return false }
func (nilHost) ThePost()                                            {}
func (nilHost) RewindPosts()                                        {}
func (nilHost) ResetPostdata()                                      {}
func (nilHost) Part(kind Part, slug, name string, args V) string    { return "" }
func (nilHost) Option(name string) (V, bool, error)                 { return none, false, nil }
func (nilHost) Meta(id int64, key string) (V, error)                { return S(""), nil }
func (nilHost) Can(capability string) bool                          { return false }
func (nilHost) Nonce(action string) string                          { return "" }
func (nilHost) Translate(text, context string) string               { return text }
func (nilHost) Plural(s, p string, n int64, ctx string) string      { return s }
func (nilHost) AddSupport(feature string, args ...V) error          { return nil }
func (nilHost) RegisterNavMenus(locations [][2]string) error        { return nil }
func (nilHost) RegisterSidebar(args V) (string, error)              { return "", nil }
func (nilHost) AddImageSize(n string, w, h uint32, crop V) error    { return nil }
func (nilHost) AddEditorStyle(files ...string) error                { return nil }
func (nilHost) SetContentWidth(width uint32) error                  { return nil }
func (nilHost) Register(a Asset) error                              { return nil }
func (nilHost) Enqueue(script bool, handle string) error            { return nil }
func (nilHost) Deregister(script bool, handle string) error         { return nil }
func (nilHost) AddInline(script bool, h, data string, b bool) error { return nil }
func (nilHost) Localize(handle, name string, l10n V) error          { return nil }
func (nilHost) RemoveCore(hook, fn string, priority int32) error    { return nil }
