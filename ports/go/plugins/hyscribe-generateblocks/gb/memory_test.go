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
// block it was handed. A REST collection of a site's pages
// (reference/site-pages.py) still did, as each callback's arguments were
// kept for the rest of the request. These tests hold what is left of that
// work.

// pageContent is a page's content as PHP printed its CSS for it.
func pageContent(t *testing.T, path string) string {
	t.Helper()
	for _, row := range golden(t, "pages.tsv.gz") {
		if row[0] == "default" && row[1] == path {
			return decode(t, row[2]).At("print", "content").String()
		}
	}
	t.Fatalf("no row for %s", path)
	return ""
}

func longPage(t *testing.T) string { return pageContent(t, "/?page_id=125") }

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
			for _, late := range []bool{false, true} {
				b, ok := Handed(c.json, late)
				if ok != Renders(c.name) || ok && (b.Name != c.name || len(b.Inner) > 0 && (late || c.name != "generateblocks/button-container")) {
					t.Fatalf("%s late %v: %v", c.name, late, ok)
				}
				if ok && !late {
					own++
				}
			}
		}
	})
	if own != 15 {
		t.Errorf("%d of the plugin's blocks, want 15", own)
	}
	// The ten Containers hold most of the page, and both filters read them
	// without their inner blocks: decoding them whole in both took nine
	// tenths of what was handed over, this a sixteenth.
	if limit := uint64(whole / 12); used > limit {
		t.Errorf("%d bytes for the %d byte blocks handed over, more than %d", used, whole, limit)
	}
}

// A REST collection of the site's pages, and the long page, renders each
// one's content and its excerpt in one instance. 2.5.2-3 kept every
// callback's arguments and decoded each of its own blocks whole in both
// filters, more than the instance's 16 MiB over these pages, and grew the
// copies of the block defaults for each block's attributes. Now the
// arguments take one buffer, at most twice the largest call's, and the port
// allocates about 4 MB, which a component with a leaking collector keeps.
func TestSitePagesInOneRequest(t *testing.T) {
	e := NewEnv(none, false, &fakeHost{})
	var lifted, peak, size int
	var used, whole uint64
	var before, after runtime.MemStats
	since := func(f func()) uint64 {
		runtime.ReadMemStats(&before)
		f()
		runtime.ReadMemStats(&after)
		return after.TotalAlloc - before.TotalAlloc
	}
	meter := func(content, raw string, port func()) {
		lifted += len(content) + len(raw)
		peak = max(peak, len(content)+len(raw))
		if name, _ := BlockName(raw); Renders(name) {
			whole += since(func() { _ = FromPHP(decode(t, raw)) })
		}
		used += since(port)
	}
	for _, path := range []string{"/?page_id=125", "/?page_id=126", "/?page_id=127"} {
		content := pageContent(t, path)
		size += len(content)
		for range 2 {
			for _, b := range ParseBlocks(content) {
				hosted(e, b, &Ctx{PostID: 1, Source: 1}, meter)
			}
		}
	}
	t.Logf("pages %d, arguments %d, largest call %d, whole blocks %d, port %d", size, lifted, peak, whole, used)
	if kept := uint64(lifted) + whole + used; kept < 16<<20 {
		t.Errorf("2.5.2-3 would keep %d bytes, within the instance's memory", kept)
	}
	if now := uint64(2*peak) + used; now > 6<<20 {
		t.Errorf("%d bytes for the request, more than 6 MiB", now)
	}
}

// Handed reads past the inner blocks except where the filters read them.
func TestHanded(t *testing.T) {
	inner := `[{"blockName":"core/paragraph","attrs":{},"innerBlocks":[],"innerHTML":"<p>x</p>","innerContent":["<p>x</p>"]}]`
	for _, c := range []struct {
		name, html string
		late       bool
		ok         bool
		inner      int
	}{
		{"generateblocks/container", "<div>", false, true, 0},
		{"generateblocks/container", "<div>{{post_title}}", false, true, 1},
		{"generateblocks/query", "<div>", false, true, 1},
		{"generateblocks/looper", "<div>", false, true, 1},
		{"generateblocks/button-container", "<div>", false, true, 1},
		{"generateblocks/query", "<div>", true, true, 0},
		{"generateblocks/container", "<div>{{post_title}}", true, true, 0},
		{"core/group", "<div>", false, false, 0},
	} {
		raw := `{"blockName":"` + c.name + `","attrs":{"uniqueId":"a"},"innerBlocks":` + inner +
			`,"innerHTML":"` + c.html + `</div>","innerContent":["` + c.html + `",null,"</div>"]}`
		b, ok := Handed(raw, c.late)
		if ok != c.ok || ok && (len(b.Inner) != c.inner || b.Name != c.name || len(b.Content) != 3 ||
			b.Attrs.Get("uniqueId").String() != "a" || b.InnerHTML != c.html+"</div>") {
			t.Errorf("%s %s late %v: %v %+v", c.name, c.html, c.late, ok, b)
		}
	}
	for _, raw := range []string{`{"blockName":"generateblocks/text","innerBlocks":[}`, `{"blockName":"generateblocks/text","innerBlocks":[]`, `{"blockName":"generateblocks/text"} x`, `[]`} {
		if _, ok := Handed(raw, false); ok {
			t.Errorf("%s decoded", raw)
		}
	}
	// Only the block's own inner blocks are read past.
	if v, ok := DecodeBlock(`{"attrs":{"innerBlocks":[1]},"innerBlocks":[2]}`, false); !ok || EncodeJSON(v) != `{"attrs":{"innerBlocks":[1]},"innerBlocks":[]}` {
		t.Errorf("DecodeBlock: %s %v", EncodeJSON(v), ok)
	}
	if v, ok := DecodeBlock(`{"innerBlocks":[2]}`, true); !ok || EncodeJSON(v) != `{"innerBlocks":[2]}` {
		t.Errorf("DecodeBlock with inner blocks: %s %v", EncodeJSON(v), ok)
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
