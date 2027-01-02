// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"strings"
	"testing"
)

func TestUserAgents(t *testing.T) {
	cases := []struct {
		ua                                      string
		accordion, alignment, firefox, timeline bool
	}{
		{"", false, false, false, false},
		{"Mozilla/5.0 (Macintosh) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.1 Safari/605.1.15", true, true, false, true},
		{"Mozilla/5.0 (Linux; Android 7.0) Chrome/60.0 Mobile Safari/537.36", true, false, false, false},
		{"Mozilla/5.0 (Windows NT 10.0; Trident/7.0; rv:11.0) like Gecko", true, false, false, false},
		{"Mozilla/5.0 (Windows NT 10.0) Chrome/80.0 Safari/537.36 Edg/80.0.361.62", false, false, false, false},
		{"Mozilla/5.0 (Windows NT 10.0) Chrome/70.0 Safari/537.36 Edge/18.19582", true, false, false, false},
		{"Mozilla/5.0 (Macintosh) Version/15.3 Safari/605.1.15", false, true, false, true},
		{"Mozilla/5.0 (Macintosh) Version/15.4 Safari/605.1.15", false, false, false, true},
		{"Mozilla/5.0 (Macintosh) Version/15 Safari/605.1.15", false, true, false, true},
		{"Mozilla/5.0 (Macintosh) Safari/605.1.15 Version/16.0", false, true, false, true},
		{"Mozilla/5.0 (iPad; CPU OS 16_0) Mobile/15E148", false, false, false, true},
		{"Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0", false, true, true, false},
		{"Mozilla/5.0 (X11) Chrome/126.0 Safari/537.36 Version/1.0", false, true, false, false},
	}
	for _, c := range cases {
		if got := AccordionPolyfill(c.ua); got != c.accordion {
			t.Errorf("accordion %q: %v", c.ua, got)
		}
		if got := AlignmentPolyfill(c.ua); got != c.alignment {
			t.Errorf("alignment %q: %v", c.ua, got)
		}
		if got := FirefoxPolyfill(c.ua); got != c.firefox {
			t.Errorf("firefox %q: %v", c.ua, got)
		}
		if got := TimelinePolyfill(c.ua); got != c.timeline {
			t.Errorf("timeline %q: %v", c.ua, got)
		}
	}
}

func TestSkipsOptimizedCSS(t *testing.T) {
	for _, pt := range []string{"attachment", "revision", "nav_menu_item", "wp_template", "wp_template_part", "stackable_temp_post"} {
		if !SkipsOptimizedCSS(pt) {
			t.Errorf("%s not skipped", pt)
		}
	}
	if SkipsOptimizedCSS("post") || SkipsOptimizedCSS("page") {
		t.Error("post or page skipped")
	}
}

// TestHooks checks that another plugin's callbacks on Stackable's own
// hooks are run, and what they answer is taken.
func TestHooks(t *testing.T) {
	var fired []string
	p := &Page{
		Opts: Options{},
		Filter: func(hook string, v Value, args ...Value) Value {
			fired = append(fired, hook)
			switch hook {
			case "stackable_force_css_load":
				return Value{K: Bool, B: true}
			case "stackable_enqueue_font":
				return Value{K: Bool, B: args[0].String() != "Blocked"}
			}
			return v
		},
		Action: func(hook string, args ...Value) { fired = append(fired, hook) },
	}
	p.ForceCSS()
	if !p.mainLoaded {
		t.Fatal("forced CSS not loaded")
	}
	p.ForceCSS()
	p.registerFont("Blocked")
	p.registerFont("Roboto")
	p.registerFont("Roboto")
	p.registerFont("serif")
	if len(p.fonts) != 1 || p.fonts[0] != "Roboto" {
		t.Errorf("fonts %v", p.fonts)
	}
	joined := strings.Join(fired, " ")
	for _, hook := range []string{"stackable_force_css_load", "stackable_block_enqueue_frontend_assets", "stackable_enqueue_font"} {
		if !strings.Contains(joined, hook) {
			t.Errorf("%s not fired: %s", hook, joined)
		}
	}
	if (&Page{}).filter("x", Str("v")).String() != "v" {
		t.Error("nil filter changed the value")
	}
	(&Page{}).action("x")
	if (&Page{}).random(5) != 0 {
		t.Error("nil random")
	}
	p.nativeColors = true
	if !p.NativeColorsSeen() {
		t.Error("native colors")
	}
}

func TestFontsURL(t *testing.T) {
	p := &Page{Opts: Options{}, Locale: "ru_RU", fonts: []string{"Open Sans", ""}}
	want := "https://fonts.googleapis.com/css?family=Open+Sans:100,100italic,200,200italic,300,300italic,400,400italic,500,500italic,600,600italic,700,700italic,800,800italic,900,900italic%7C&display=swap&subset=cyrillic"
	if got := p.FontsURL(); got != want {
		t.Errorf("got %s", got)
	}
}

func TestEnsureAlt(t *testing.T) {
	cases := [][3]string{
		{`<img src="a" alt="kept">`, "T", `<img src="a" alt="kept">`},
		{`<img src="a" alt="">`, `A "T"`, `<img src="a" alt="A &quot;T&quot;">`},
		{`<img src="a" alt="">`, "", `<img src="a" alt="">`},
		{`<img src="a">`, "", `<img alt="" src="a">`},
		{`<img src="a">`, "T", `<img alt="T" src="a">`},
		{`<figure></figure>`, "T", `<figure></figure>`},
	}
	for _, c := range cases {
		if got := ensureAlt(c[0], c[1]); got != c[2] {
			t.Errorf("%q %q: got %q", c[0], c[1], got)
		}
	}
}

func TestBlockAccessors(t *testing.T) {
	b := BlockOf(Str("not a block"))
	if b.Name() != "" || b.Attrs() != nil || b.Inner() != nil || b.IsStackable() {
		t.Error("empty block")
	}
	if _, ok := b.HTML(); ok {
		t.Error("HTML of an empty block")
	}
	if nth(nil, 2).Name() != "" {
		t.Error("nth out of range")
	}
}

func TestJSONEdges(t *testing.T) {
	for _, s := range []string{`"\u12"`, `"\uZZZZ"`, `"\x"`, "\"a\x01\"", `"\ud83d\ude00"`, `"\ud83dx"`, `[1,]`, `{"a" 1}`, `tru`, `-`, `1.`, `"unterminated`} {
		DecodeJSON(s, true)
	}
	v, _ := DecodeJSON(`["\u2028/é<>&'\"\\\n\t\b\f\r\u0001"]`, true)
	plain, _ := EncodeJSON(v)
	if plain != `["\u2028\/\u00e9<>&'\"\\\n\t\b\f\r\u0001"]` {
		t.Errorf("plain %s", plain)
	}
	flagged, _ := EncodeJSONFlags(v, UnescapedSlashes|UnescapedUnicode)
	if flagged != `["\u2028/é<>&'\"\\\n\t\b\f\r\u0001"]` {
		t.Errorf("flagged %s", flagged)
	}
	if _, ok := EncodeJSON(Str("\xff")); ok {
		t.Error("invalid UTF-8 encoded")
	}
}

func TestFooterVars(t *testing.T) {
	vars := NewArray()
	vars.Set("url", Str("https://x.org/"))
	if got := (&Page{}).Footer(ArrV(vars)); got != `<script>stackable = {"url":"https:\/\/x.org\/"}</script>` {
		t.Errorf("got %s", got)
	}
}

func TestOptionShapes(t *testing.T) {
	for _, v := range []string{`"x"`, `[]`, `["x"]`, `[{"h1":""}]`, `[[]]`, `[{"h1":"x"}]`} {
		o := Options{"stackable_global_typography": value([]byte(v))}
		if HasGlobalTypography(o) && v != `[{"h1":"x"}]` {
			t.Errorf("%s has global typography", v)
		}
		if css := NewTypography(o, nil, func(s string) string { return s }).CSS; css != "" {
			t.Errorf("%s: %q", v, css)
		}
	}
	got := BlockStylesCSS(value([]byte(`{"a":"x","b":["y",{"saveCss":"z"}]}`)))
	if got != "\n/* Global Block Styles (a) */\n\n/* Global Block Styles (b) */\nz" {
		t.Errorf("block styles %q", got)
	}
	if got := PresetsCSS(ThemePresets{}, value([]byte(`{"fontSizes":["x",{"slug":"s","size":"1px"}],"spacingSizes":"y"}`))); got != "\n/* Global Preset Controls */\n:root{--stk--preset--font-size--s:1px;}" {
		t.Errorf("presets %q", got)
	}
	if PresetsCSS(ThemePresets{}, Value{}) != "" || ColorsCSS("", Str("x")) != "" || NativeColorsCSS(Options{}) != "" {
		t.Error("empty options make CSS")
	}
}

func TestFAQSchema(t *testing.T) {
	p := &Page{}
	for _, doc := range []string{
		`<!-- wp:stackable/accordion {"enableFAQ":true} --><!-- wp:stackable/column /--><!-- /wp:stackable/accordion -->`,
		`<!-- wp:stackable/accordion --><!-- wp:stackable/column /--><!-- wp:stackable/column /--><!-- /wp:stackable/accordion -->`,
		`<!-- wp:stackable/accordion {"enableFAQ":true} --><!-- wp:stackable/column --><!-- wp:stackable/icon-label --><!-- wp:stackable/icon /--><!-- wp:stackable/heading --><h4>Q &amp; <b>A</b>?</h4><!-- /wp:stackable/heading --><!-- /wp:stackable/icon-label --><!-- /wp:stackable/column --><!-- wp:stackable/column --><!-- wp:stackable/text --><p>Ans\u00e9 <br>two</p><!-- /wp:stackable/text --><!-- /wp:stackable/column --><!-- /wp:stackable/accordion -->`,
	} {
		p.faqSchema(BlockOf(ParseBlocks(doc)[0].Value()))
	}
	if len(p.faq) != 1 || !strings.Contains(p.faq[0], `"name": "Q &amp; A?"`) || !strings.Contains(p.faq[0], `"text": "Ans\\u00e9 <br>two"`) {
		t.Errorf("faq %q", p.faq)
	}
}

func TestPostsLimit(t *testing.T) {
	site := fakeSite{[]recPost{{ID: 1, Title: "One"}, {ID: 2, Title: "Two"}, {ID: 3, Title: "Three"}}}
	content := `<div><!-- stk-start:posts/template --><i>!#title!#</i><!-- /stk-end:post/template --></div>`
	for n, want := range map[int64]string{1: "<div><i>One</i></div>", -1: "<div><i>One</i><i>Two</i></div>", 5: "<div><i>One</i><i>Two</i><i>Three</i></div>"} {
		attrs := NewArray()
		attrs.Set("numberOfItems", IntV(n))
		if got := PostsRender(attrs, content, site, func(q *Array) *Array { return q }); got != want {
			t.Errorf("%d: %s", n, got)
		}
	}
}

// The user agent is read only when a polyfill check needs it, and once, so
// a page of blocks no polyfill could change stays out of the request's
// headers and in the host's page cache.
func TestUserAgentReadOnlyWhenNeeded(t *testing.T) {
	safari := "Mozilla/5.0 (Macintosh) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.1 Safari/605.1.15"
	reads := 0
	p := &Page{Agent: func() string { reads++; return safari }}
	plain := `<!-- wp:stackable/text --><div class="wp-block-stackable-text stk-block-text"><p>Hi</p></div><!-- /wp:stackable/text -->`
	b := BlockOf(ParseBlocks(plain)[0].Value())
	if got := p.alignmentPolyfills(plain, b); got != plain || reads != 0 {
		t.Fatalf("plain block: reads %d, changed %v", reads, got != plain)
	}
	container := `<!-- wp:stackable/columns --><div class="wp-block-stackable-columns stk-block-columns stk-container stk-block"><div class="stk-block-content"></div></div><!-- /wp:stackable/columns -->`
	cb := BlockOf(ParseBlocks(container)[0].Value())
	if got := p.alignmentPolyfills(container, cb); got != container || reads != 0 {
		t.Fatalf("container with no flex column: reads %d, changed %v", reads, got != container)
	}
	if got := (&Page{UA: safari}).alignmentPolyfills(container, cb); got != container {
		t.Errorf("Safari 13 changed a container with no flex column: %q", got)
	}
	flex := `<!-- wp:stackable/columns --><div class="wp-block-stackable-columns stk-block-columns stk-container stk-block"><div class="stk-block-content stk--column-flex"></div></div><!-- /wp:stackable/columns -->`
	fb := BlockOf(ParseBlocks(flex)[0].Value())
	got := p.alignmentPolyfills(flex, fb)
	if reads != 1 || !strings.Contains(got, "stk-container--has-child-column-flex-polyfill") {
		t.Fatalf("flex block: reads %d, got %q", reads, got)
	}
	want := (&Page{UA: safari}).alignmentPolyfills(flex, fb)
	if got != want {
		t.Errorf("lazy read changed the markup:\n got %q\nwant %q", got, want)
	}
	p.alignmentPolyfills(flex, fb)
	if reads != 1 {
		t.Errorf("user agent read %d times, want once", reads)
	}
	if got := (&Page{Agent: func() string { return "Mozilla/5.0 Chrome/120.0" }}).alignmentPolyfills(flex, fb); got != flex {
		t.Errorf("no polyfill for this browser, got %q", got)
	}
}
