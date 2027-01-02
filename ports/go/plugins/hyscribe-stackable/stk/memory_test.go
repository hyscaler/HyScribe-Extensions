// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

// A long page of deep Stackable blocks (reference/long-page.py) ran the
// component out of its 16 MiB in render_block on every view: each of its
// four render_block filters decoded the whole block it was handed, inner
// blocks and their markup with it. These tests hold what is left of that.

// blocksOf is every block of a tree, inner blocks first, as they render.
func blocksOf(blocks []Parsed) []Parsed {
	var out []Parsed
	for _, b := range blocks {
		out = append(out, blocksOf(b.Inner)...)
		out = append(out, b)
	}
	return out
}

func page(t *testing.T, name string) []Parsed {
	t.Helper()
	html, err := os.ReadFile("../reference/pages/" + name + ".html")
	if err != nil {
		t.Fatal(err)
	}
	return blocksOf(ParseBlocks(string(html)))
}

func allocated(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

func TestLongPageRenderBlockDecoding(t *testing.T) {
	var raws []string
	whole := 0
	for _, b := range page(t, "long") {
		raw, _ := EncodeJSON(b.Value())
		raws = append(raws, raw)
		whole += len(raw)
	}
	names := 0
	used := allocated(func() {
		for priority := 0; priority < 4; priority++ {
			for _, raw := range raws {
				v, ok := DecodeBlock(raw, false)
				if !ok {
					t.Fatal("does not decode")
				}
				if BlockOf(v).IsStackable() {
					names++
				}
			}
		}
	})
	if names != 4*290 {
		t.Errorf("%d Stackable blocks over four filters, want %d", names, 4*290)
	}
	// Four filters over a page whose blocks are handed over as whole JSON:
	// only the names and attributes are kept, a small part of it.
	if limit := uint64(whole / 4); used > limit {
		t.Errorf("%d bytes for %d bytes of blocks handed over four times, more than %d", used, whole, limit)
	}
}

// DecodeBlock keeps what DecodeJSON does of a block's name, attributes and
// inner blocks, without their markup.
func TestDecodeBlockMatchesDecodeJSON(t *testing.T) {
	for _, name := range []string{"blocks", "edges", "core", "plain", "long"} {
		for _, b := range page(t, name) {
			raw, _ := EncodeJSON(b.Value())
			full, _ := DecodeJSON(raw, true)
			head, _ := DecodeBlock(raw, false)
			deep, _ := DecodeBlock(raw, true)
			if got, want := encoded(head), encoded(without(full, false)); got != want {
				t.Fatalf("%s %s head:\n got %s\nwant %s", name, b.Name, got, want)
			}
			if got, want := encoded(deep), encoded(without(full, true)); got != want {
				t.Fatalf("%s %s deep:\n got %s\nwant %s", name, b.Name, got, want)
			}
		}
	}
}

// without is a decoded block with only its name, attributes and, with
// deep, its inner blocks the same way.
func without(v Value, deep bool) Value {
	out := NewArray()
	for i := 0; i < v.A.Len(); i++ {
		k, x := v.A.At(i)
		switch k.String() {
		case "blockName", "attrs":
			out.SetKey(k, x)
		case "innerBlocks":
			if !deep {
				continue
			}
			inner := NewArray()
			for _, b := range x.A.Values() {
				inner.Append(without(b, true))
			}
			out.SetKey(k, ArrV(inner))
		}
	}
	return ArrV(out)
}

func TestDecodeBlockEdges(t *testing.T) {
	for _, c := range []struct {
		in, want string
		ok       bool
	}{
		{`{}`, `[]`, true},
		{` {"x":1, "blockName":"a\/b" , "attrs":{"k":[1,{"q":"}"}]},"innerHTML":"<p class=\"x\">\\</p>"} `, `{"blockName":"a/b","attrs":{"k":[1,{"q":"}"}]}}`, true},
		{`{"innerBlocks":[{"blockName":"c","innerContent":[null,"x"]},3,[]],"blockName":null}`, `{"innerBlocks":[{"blockName":"c"},3,[]],"blockName":null}`, true},
		{`{"innerBlocks":"none"}`, `{"innerBlocks":"none"}`, true},
		{`{"innerBlocks":[]}`, `{"innerBlocks":[]}`, true},
		{`[]`, ``, false},
		{``, ``, false},
		{"{\"blockName\":\"\xff\"}", ``, false},
		{`{"blockName":"a"} x`, ``, false},
		{`{"blockName" "a"}`, ``, false},
		{`{1:2}`, ``, false},
		{`{"blockName":"a\x"}`, ``, false},
		{`{"blockName":"a"`, ``, false},
		{`{"blockName":"a";}`, ``, false},
		{`{"attrs":tru}`, ``, false},
		{`{"x":tru}`, ``, false},
		{`{"x":"open`, ``, false},
		{`{"x":{"a" 1}}`, ``, false},
		{`{"x":{1:1}}`, ``, false},
		{`{"x":[1 2]}`, ``, false},
		{`{"x":[1`, ``, false},
		{`{"x":`, ``, false},
		{`{"x":{}`, ``, false},
		{`{"innerBlocks":[{"x":1} 2]}`, ``, false},
		{`{"innerBlocks":[{"x":1}`, ``, false},
		{`{"innerBlocks":[x]}`, ``, false},
	} {
		v, ok := DecodeBlock(c.in, true)
		if ok != c.ok || ok && encoded(v) != c.want {
			t.Errorf("DecodeBlock(%q) = %s %v, want %s %v", c.in, encoded(v), ok, c.want, c.ok)
		}
	}
	deep := func(open, close string) string {
		return strings.Repeat(open, maxDepth) + strings.Repeat(close, maxDepth)
	}
	for _, in := range []string{
		`{"x":` + deep("[", "]") + `}`,
		`{"innerBlocks":` + strings.Repeat(`[{"innerBlocks":`, maxDepth/2) + `[]` + strings.Repeat(`}]`, maxDepth/2) + `}`,
		`{"x":{"y":` + deep("[", "]") + `}}`,
	} {
		if _, ok := DecodeBlock(in, true); ok {
			t.Errorf("%.40s... past the depth limit decoded", in)
		}
	}
	if _, ok := DecodeBlock(`{"innerBlocks":`+strings.Repeat("[", maxDepth)+`]}`, true); ok {
		t.Error("deep inner blocks decoded")
	}
}

func TestStringsWithEscapes(t *testing.T) {
	for in, want := range map[string]string{`"plain"`: "plain", `"a\"b\\c\/d\n\u00e9"`: "a\"b\\c/d\né", `""`: ""} {
		if v, ok := DecodeJSON(in, true); !ok || v.S != want {
			t.Errorf("%s: %q %v", in, v.S, ok)
		}
	}
}

func TestStripos(t *testing.T) {
	for _, c := range []struct {
		haystack, needle string
		want             bool
	}{
		{`<p class="HAS-STK-Global-Color-1">`, "has-stk-global-color-", true},
		{"font-FAMILY:x", "family", true},
		{"famil", "family", false},
		{"", "family", false},
		{"fam\u212Aly", "famkly", false},
		{"x", "", true},
	} {
		if got := stripos(c.haystack, c.needle); got != c.want {
			t.Errorf("stripos(%q, %q) = %v", c.haystack, c.needle, got)
		}
	}
}

func TestAddExcerptBlocks(t *testing.T) {
	list, _ := DecodeJSON(`{"0":null,"3":"core/group","keep":"core/list","5":"core/column"}`, true)
	got := encoded(AddExcerptBlocks(list, []string{"stackable/a", "stackable/b"}))
	if want := `{"0":null,"1":"core/group","keep":"core/list","2":"core/column","3":"stackable/a","4":"stackable/b"}`; got != want {
		t.Errorf("got %s\nwant %s", got, want)
	}
	if got := encoded(AddExcerptBlocks(ArrV(NewArray()), ExcerptBlocks[:1])); got != `["stackable/button"]` {
		t.Errorf("empty list: %s", got)
	}
	if got := AddExcerptBlocks(Str("x"), ExcerptBlocks); got != Str("x") {
		t.Errorf("no array: %v", got)
	}
	if len(ExcerptWrapperBlocks) != 25 || len(ExcerptBlocks) != 19 {
		t.Errorf("%d wrappers and %d blocks", len(ExcerptWrapperBlocks), len(ExcerptBlocks))
	}
}
