// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"strings"
	"testing"
)

// The parsers meet saved post content and options: none may panic, and
// what they answer must hold together.

func FuzzParseBlocks(f *testing.F) {
	f.Add(`<!-- wp:stackable/columns {"a":1} --><div><!-- wp:stackable/column /--></div><!-- /wp:stackable/columns -->`)
	f.Add(`<!-- wp:a --><!-- wp:b -->x`)
	f.Fuzz(func(t *testing.T, doc string) {
		var walk func([]Parsed)
		walk = func(blocks []Parsed) {
			for _, b := range blocks {
				inner := 0
				for _, part := range b.Parts {
					if part.Inner {
						inner++
					}
				}
				if inner != len(b.Inner) {
					t.Fatalf("%d inner parts for %d inner blocks", inner, len(b.Inner))
				}
				walk(b.Inner)
			}
		}
		walk(ParseBlocks(doc))
	})
}

func FuzzOptimizedCSS(f *testing.F) {
	f.Add(`<!-- wp:stackable/text {"uniqueId":"abc1234"} --><style>.stk-abc1234:hover{color:red}@media screen and (max-width:767px){.stk-abc1234 a,.stk-abc1234 b{margin:0}}</style><!-- /wp:stackable/text -->`)
	f.Fuzz(func(t *testing.T, content string) {
		css, raw := OptimizedCSS(content)
		if css != "" {
			StripStyles(content, raw, "abc1234")
		}
	})
}

func FuzzStripTags(f *testing.F) {
	f.Add(`<a href="x>y">link</a><br/><?php x ?><!-- c -->`)
	f.Fuzz(func(t *testing.T, s string) {
		if out := StripTags(s, []string{"<br>"}); len(out) > len(s) {
			t.Fatalf("strip_tags grew %q to %q", s, out)
		}
		StripAllTags(s, true)
	})
}

func FuzzJSON(f *testing.F) {
	f.Add(`{"a":[1,2.5,"\u00e9",true,null,{"b":{}}]}`)
	f.Fuzz(func(t *testing.T, s string) {
		v, ok := DecodeJSON(s, true)
		if !ok {
			return
		}
		out, ok := EncodeJSON(v)
		if !ok {
			return
		}
		// -0.0 encodes as -0, which decodes as the integer 0, as in PHP:
		// the text is stable from the second round on.
		again, ok := DecodeJSON(out, true)
		if !ok {
			t.Fatalf("%q encoded as %q, which does not decode", s, out)
		}
		second, _ := EncodeJSON(again)
		third, _ := DecodeJSON(second, true)
		if last, _ := EncodeJSON(third); last != second {
			t.Fatalf("%q: %q then %q", s, second, last)
		}
	})
}

func FuzzMarginPolyfill(f *testing.F) {
	f.Add(`<div class="a"><div class='stk-block-content'><p CLASS="stk--block-margin-top-auto"></p></div></div>`)
	f.Fuzz(func(t *testing.T, s string) {
		out := marginPolyfill(s)
		if out != s && !strings.Contains(out, "stk--height-100-polyfill") {
			t.Fatalf("changed without the class: %q", out)
		}
	})
}
