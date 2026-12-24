// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

func FuzzFindHeadings(f *testing.F) {
	for _, s := range []string{"", "<h2>A</h2>", "<h2 id=\"x\">A <h3>B</h3></h2>", "<H6>a\nb</h6><h1>", "<h2>\xff</h2>", "<h7>x</h7><h2 a='>'>q</h2>"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, h := range FindHeadings(s) {
			if !strings.Contains(s, h.Match) || !utf8.ValidString(h.Inner) || h.Level < "1" || h.Level > "6" {
				t.Fatalf("heading %+v of %q", h, s)
			}
		}
	})
}

func FuzzGenerateID(f *testing.F) {
	for _, s := range []string{"", "Café: 50% off!", "&amp;&nbsp;&shy;", "\xe9\xff", "<b>x</b><br>y", "---___", "日本"} {
		f.Add(s, false, false)
	}
	f.Add("A B", true, true)
	f.Fuzz(func(t *testing.T, s string, lower, hyphen bool) {
		o := OptionsFrom(Defaults())
		o.Map().Set("lowercase", lower)
		o.Map().Set("hyphenate", hyphen)
		id := GenerateID(s, o)
		if id == "" {
			t.Fatalf("no ID for %q", s)
		}
		for i := 0; i < len(id); i++ {
			if id[i] <= ' ' || id[i] >= 0x7f || strings.IndexByte(`"<>\`, id[i]) >= 0 {
				t.Fatalf("ID %q of %q has %q", id, s, id[i])
			}
		}
	})
}

func FuzzTexturize(f *testing.F) {
	for _, s := range []string{"", "'q' \"d\" -- ---", "<pre>'x'</pre>", "[toc]'a'[/toc]", "<!-- 'c' -->", "9'' 1/2 (c)", "\xff'x'"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := texturize(s)
		if utf8.ValidString(s) && !utf8.ValidString(out) {
			t.Fatalf("texturize(%q) = %q", s, out)
		}
	})
}

func FuzzDecode(f *testing.F) {
	for _, s := range []string{"", "&amp;&#39;&#x27;&apos;&quot;", "&#0;&#xD800;&#99999999;", "&nbsp;&notin;&not", "&#x;&#;&"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if out := Decode(s); len(out) > len(s)*4+4 {
			t.Fatalf("Decode(%q) grew to %q", s, out)
		}
		_ = DecodeNoQuotes(s)
		_ = Htmlentities2(s)
	})
}

func FuzzSanitizeTextField(f *testing.F) {
	for _, s := range []string{"", "/?p=1&x=<b>", "%41%zz%2", "<<b>>", "<!-- x", "a\n\tb  c", "\xff"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := SanitizeTextField(s)
		if strings.ContainsAny(out, "\n\t\r") || out != Trim(out) {
			t.Fatalf("SanitizeTextField(%q) = %q", s, out)
		}
	})
}

func FuzzSanitizeCSS(f *testing.F) {
	for _, s := range []string{"", "#fff", "rgb(1, 2, 3)", "hsla(400,1%,1%,2)", "var(--x)", "red;}", "px", " em ", "700", "bold"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, out := range []string{SanitizeCSSColor(s), SanitizeCSSUnit(s, "%"), SanitizeFontWeight(s, "500")} {
			if strings.ContainsAny(out, ";{}<>\"'") {
				t.Fatalf("CSS value %q of %q", out, s)
			}
		}
	})
}

func FuzzHasShortcode(f *testing.F) {
	for _, s := range []string{"", "[toc]", "[toc-x]", "[[toc]]", "[toc a='b']", "[tocx]", "x [toc"} {
		f.Add(s, "toc")
	}
	f.Fuzz(func(t *testing.T, s, tag string) {
		if HasShortcode(s, tag) && !strings.Contains(s, "["+tag) {
			t.Fatalf("HasShortcode(%q, %q)", s, tag)
		}
	})
}

func FuzzStripTags(f *testing.F) {
	for _, s := range []string{"", "<a href='>'>x</a>", "<?php x ?>y", "<!-- a -->b", "<script>x</script>y", "a < b", "<<b>>"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if out := StripTags(s); len(out) > len(s) {
			t.Fatalf("StripTags(%q) = %q", s, out)
		}
		_ = StripAllTags(s)
		_ = preKsesLessThan(s)
	})
}

func FuzzJSON(f *testing.F) {
	for _, s := range []string{"", "{}", `{"a":[1,2.5,"x",true,null]}`, `[{"b":{}}]`, `"\u00e9\/"`, "{", "1e400"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v := DecodeJSON(s)
		if v == nil {
			return
		}
		again := EncodeJSON(v)
		if EncodeJSON(DecodeJSON(again)) != again {
			t.Fatalf("JSON of %q does not settle: %s", s, again)
		}
	})
}

// FuzzTheContent runs a page view's content filters over any content and
// settings.
func FuzzTheContent(f *testing.F) {
	f.Add("<p>a</p><h2>One</h2><p>b</p><h3>Two</h3><h2>Three</h2>", `{"position":"afterpara"}`)
	f.Add("<figure>x</figure><h2>A</h2><h2>B</h2><h2>C</h2>[toc]", `{"position":"aftercustomimg","custom_img_number":2}`)
	f.Add("<blockquote><p>q</p></blockquote><h2>A</h2><h2>B</h2><h2>C</h2>", `{"position":"aftercustompara","custom_para_number":"2","blockqoute_checkbox":true}`)
	f.Add("<h2>A</h2><!--nextpage--><h2>B</h2><h2>C</h2>", `{"position":"bottom","counter":"roman"}`)
	f.Fuzz(func(t *testing.T, content, settings string) {
		rec := &record{
			Posts:   []recPost{{ID: 5, Type: "post", Title: "T", Content: content, Permalink: "http://x/?p=5"}},
			URI:     "/?p=5",
			Options: map[string]json.RawMessage{},
			Conditionals: map[string]map[string]any{"head": {
				"is_feed": false, "is_front_page": false, "is_home": false, "is_singular": true, "is_archive": false, "is_category": false,
				"is_tag": false, "is_tax": false, "is_search": false, "in_the_loop": true, "is_admin": false, "is_main_query": true,
				"is_404": false, "the_id": float64(5), "queried_id": float64(5),
			}},
		}
		for _, name := range []string{"widget_block", "widget_text", "widget_custom_html", "sidebars_widgets"} {
			rec.Options[name] = []byte("null")
		}
		opts := OptionsFrom(Defaults())
		if m, ok := DecodeJSON(settings).(*Map); ok {
			for _, k := range m.Keys() {
				v, _ := m.Get(k)
				opts.Map().Set(k, v)
			}
		}
		pl := New(newFake(rec), opts)
		pl.Enqueue()
		pl.Capture(content)
		_ = pl.TheContent(content)
		_ = pl.Shortcode(Atts{"heading_levels": "2,3", "exclude": "A"}, "")
		_ = pl.Schema()
		_ = pl.Footer()
	})
}
