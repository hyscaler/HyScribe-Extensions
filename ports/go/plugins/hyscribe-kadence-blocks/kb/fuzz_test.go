// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"strings"
	"testing"
)

// FuzzParseBlocks checks that any post content parses, walks and renders.
func FuzzParseBlocks(f *testing.F) {
	for _, line := range []string{
		`<!-- wp:kadence/advancedheading {"uniqueID":"_a"} --><h2 class="kt-adv-heading_a">x</h2><!-- /wp:kadence/advancedheading -->`,
		`<!-- wp:block {"ref":1} /--><!-- wp:kadence/accordion {"faqSchema":true,"uniqueID":"_f"} --><!-- wp:kadence/pane --><span class="kt-blocks-accordion-title">q</span><!-- wp:paragraph --><p>a</p><!-- /wp:paragraph --><!-- /wp:kadence/pane --><!-- /wp:kadence/accordion -->`,
		`<!-- wp:kadence/iconlist --><ul><!-- wp:kadence/listitem --><li><span data-name="USE_PARENT_DEFAULT_ICON" class="kadence-dynamic-icon"></span></li><!-- /wp:kadence/listitem --></ul><!-- /wp:kadence/iconlist -->`,
		`<!-- wp:a {"x": --><!-- /wp:b -->`,
	} {
		f.Add(line)
	}
	f.Fuzz(func(t *testing.T, doc string) {
		p := NewPage(&fake{posts: map[int64]Post{1: {ID: 1, Type: "wp_block", Content: doc}}})
		p.Walk(doc)
		p.BlockCSS()
		p.HeadFonts()
		p.FAQSchema()
		for _, b := range ParseBlocks(doc) {
			p.RenderTree(b)
		}
	})
}

// FuzzDecodeJSON checks that json_decode() of any text and its encoding
// round trip from the second encoding, as PHP's do: -0.0 encodes as -0,
// which decodes as the integer 0.
func FuzzDecodeJSON(f *testing.F) {
	for _, s := range []string{`{"a":[1,2.5,"x",true,null]}`, `"\ud83d\ude00"`, `[]`, `{"1":{"2":3}}`, `1e400`, `-0.0`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v, ok := DecodeJSON(s)
		if !ok || EncodeJSON(v) == "" {
			return
		}
		once, ok := DecodeJSON(EncodeJSON(v))
		if !ok {
			t.Fatalf("%q encodes as JSON it does not decode", s)
		}
		twice, ok := DecodeJSON(EncodeJSON(once))
		if !ok || EncodeJSON(twice) != EncodeJSON(once) {
			t.Fatalf("%q does not round trip", s)
		}
	})
}

// FuzzBlockCSS checks that the CSS generator takes any attributes of every
// block whose CSS is ported.
func FuzzBlockCSS(f *testing.F) {
	for _, s := range []string{
		`{"uniqueID":"_a","fontSize":[1,"md",{"a":1}],"typography":"Roboto","googleFont":true}`,
		`{"uniqueID":"_b","borderStyle":[{"top":["#000","solid",1]}],"padding":["sm",1,"",null]}`,
		`{"uniqueID":"_c","listStyles":[{"family":1}],"items":[{"icon":"fe_x"}]}`,
		`[1,2,3]`,
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		attrs, ok := DecodeJSON(s)
		if !ok {
			return
		}
		for name, d := range Defs {
			if d.CSS == nil && d.HTML == nil {
				continue
			}
			b := &Block{Name: "kadence/" + name, Attrs: attrs}
			p := NewPage(&fake{})
			p.HeadData(d, b)
			p.RenderBlock(b.Name, attrs, `<div class="wp-block-kadence-`+name+`"><span data-name="fe_star" class="kadence-dynamic-icon"></span></div>`)
		}
	})
}

// FuzzStripTagsAllowed checks the FAQ schema's tag stripping on any text:
// a tag it keeps whole is an allowed one.
func FuzzStripTagsAllowed(f *testing.F) {
	for _, s := range []string{`<p>a <b>b</b> <a href="x">c</a></p>`, `<<p>>`, `<!-- x --><p`, `<a title="<b>">x</a>`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := StripTagsAllowed(s, "<a><p>")
		if !strings.Contains(s, "<b>") && strings.Contains(out, "<b>") {
			t.Fatalf("%q made <b>: %q", s, out)
		}
	})
}
