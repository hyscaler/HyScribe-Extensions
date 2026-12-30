// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"runtime"
	"strings"
	"testing"
)

// A long home page of v1 Containers around deep blocks of another plugin
// (reference/long-page.py) ran the component out of its 16 MiB on every
// view: the CSS made a copy of each block with its inner blocks for a
// filter no one had added, and each render_block call decoded the whole
// block it was handed. These tests hold what is left of that work.

// longPage is the long page's content as PHP printed its CSS for it.
func longPage(t *testing.T) string {
	t.Helper()
	for _, row := range golden(t, "pages.tsv.gz") {
		if row[0] == "default" && row[1] == "/?page_id=125" {
			return decode(t, row[2]).At("print", "content").String()
		}
	}
	t.Fatal("no row for the long page")
	return ""
}

// allocated is how many bytes f allocates.
func allocated(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// all is every block of a tree, inner blocks first, as they render.
func all(blocks []*Block) []*Block {
	var out []*Block
	for _, b := range blocks {
		out = append(out, all(b.Inner)...)
		out = append(out, b)
	}
	return out
}

func TestLongPageCSS(t *testing.T) {
	content := longPage(t)
	e := NewEnv(none, false, &fakeHost{})
	css := ""
	used := allocated(func() {
		e.Start()
		e.DynamicCSS(ParseBlocks(e.ContentForCSS(content, none)))
		css = e.InlineCSS()
	})
	if css == "" {
		t.Fatal("no CSS")
	}
	// About nine times the content, most of it the parse; the copies for
	// generateblocks_modify_block_data took it to 26 times.
	if limit := uint64(12 * len(content)); used > limit {
		t.Errorf("the CSS of a %d byte page allocated %d bytes, more than %d", len(content), used, limit)
	}
}

func TestLongPageRenderBlockDecodesOnlyItsOwnBlocks(t *testing.T) {
	blocks := all(ParseBlocks(longPage(t)))
	type handed struct {
		name, json string
	}
	var calls []handed
	var whole int
	for _, b := range blocks {
		raw := EncodeJSON(b.PHP())
		whole += len(raw)
		calls = append(calls, handed{b.Name, raw})
	}
	own := 0
	used := allocated(func() {
		for _, c := range calls {
			name, ok := BlockName(c.json)
			if !ok || name != c.name {
				t.Fatalf("name %q %v, want %q", name, ok, c.name)
			}
			if Renders(name) {
				own++
				_ = FromPHP(decode(t, c.json))
			}
		}
	})
	if own != 15 {
		t.Errorf("%d of the plugin's blocks, want 15", own)
	}
	// The plugin's own blocks are decoded with their inner blocks: the ten
	// Containers hold most of the page.
	if limit := uint64(whole); used > limit {
		t.Errorf("%d bytes for the %d byte blocks handed over, more than %d", used, whole, limit)
	}
}

// Every block the render_block filters skip is one they leave as it is.
func TestSkippedBlocksRenderUnchanged(t *testing.T) {
	e := NewEnv(none, false, &fakeHost{})
	for _, b := range all(ParseBlocks(longPage(t))) {
		if Renders(b.Name) {
			continue
		}
		content := b.InnerHTML
		if got := e.RenderBlock(content, b, &Ctx{}); got != content {
			t.Errorf("RenderBlock changed %s", b.Name)
		}
		if got := e.LateFilter(content, b); got != content {
			t.Errorf("LateFilter changed %s", b.Name)
		}
	}
	for _, name := range []string{"generateblocks/container", "generateblocks/media", "generateblocks-pro/x"} {
		if !Renders(name) {
			t.Errorf("%s is skipped", name)
		}
	}
}

func TestBlockName(t *testing.T) {
	for _, c := range []struct {
		json, name string
		ok         bool
	}{
		{`{"blockName":"core/paragraph","attrs":{}}`, "core/paragraph", true},
		{` { "attrs" : {"a":[1,2,{"b":"}\"]"}],"c":null,"d":true,"e":-1.5e3} , "innerHTML":"<p class=\"x\">\\</p>", "blockName" : "generateblocks\/text" }`, "generateblocks/text", true},
		{`{"innerBlocks":[],"blockName":null}`, "", true},
		{`{"blockName":"a\u00e9"}`, "aé", true},
		{`{"blockName":1}`, "", false},
		{`{"attrs":{}}`, "", false},
		{`{}`, "", false},
		{`[]`, "", false},
		{``, "", false},
		{`{"attrs":{"a":1}`, "", false},
		{`{"attrs" 1,"blockName":"x"}`, "", false},
		{`{"attrs":{"a" 1},"blockName":"x"}`, "", false},
		{`{"attrs":{"a":1;},"blockName":"x"}`, "", false},
		{`{"attrs":"open`, "", false},
		{`{"attrs":tru,"blockName":"x"}`, "", false},
		{`{"attrs":1 "blockName":"x"}`, "", false},
		{`{1:2}`, "", false},
		{`{"a\x01":1}`, "", false},
		{`{"attrs":`, "", false},
		{`{"attrs":{`, "", false},
	} {
		name, ok := BlockName(c.json)
		if name != c.name || ok != c.ok {
			t.Errorf("BlockName(%q) = %q %v, want %q %v", c.json, name, ok, c.name, c.ok)
		}
	}
	deep := `{"attrs":` + strings.Repeat("[", maxDepth+1) + strings.Repeat("]", maxDepth+1) + `,"blockName":"x"}`
	if _, ok := BlockName(deep); ok {
		t.Error("past the depth limit")
	}
}

// A string is a part of the input when it has no escapes, and decodes as
// before when it has them.
func TestDecodeStrings(t *testing.T) {
	for in, want := range map[string]string{
		`"plain"`:                          "plain",
		`"a\"b\\c\/d\n\u00e9\ud83d\ude00"`: "a\"b\\c/d\né\U0001F600",
		`""`:                               "",
	} {
		if v, ok := DecodeJSON(in); !ok || v.S != want {
			t.Errorf("%s: %q %v", in, v.S, ok)
		}
	}
	for _, in := range []string{`"open`, `"a\`, "\"a\x01\"", `"a\x"`, `"\ud83d"`, `"\ude00"`, "\"\xff\"", "\"a\\n\xff\""} {
		if _, ok := DecodeJSON(in); ok {
			t.Errorf("%q decoded", in)
		}
	}
}

// generateblocks_modify_block_data gets each block with its inner blocks
// once another extension adds a callback.
func TestModifyBlockDataOnlyWhenHooked(t *testing.T) {
	blocks := ParseBlocks(`<!-- wp:generateblocks/container {"uniqueId":"c1"} --><!-- wp:core/paragraph --><p>x</p><!-- /wp:core/paragraph --><!-- /wp:generateblocks/container -->`)
	calls := 0
	h := &fakeHost{filters: map[string]func(V) V{"generateblocks_modify_block_data": func(v V) V { calls++; return v }}}
	data := NewEnv(none, false, h).BlockData(blocks)
	if calls != 2 || data.Get("container").Len() != 1 {
		t.Errorf("%d calls, data %s", calls, EncodeJSON(data))
	}
	calls = 0
	if NewEnv(none, false, &fakeHost{}).BlockData(blocks).Get("container").Len() != 1 || calls != 0 {
		t.Error("without a callback")
	}
}
