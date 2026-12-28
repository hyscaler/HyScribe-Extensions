// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"bufio"
	"compress/gzip"
	"os"
	"strings"
	"testing"
)

// fake is the host as the oracle runs: Twenty Twenty-Five, no other
// extension's filters, no posts.
type fake struct {
	blockTheme, kadence, rtl, feed bool
	body                           int
	posts                          map[int64]Post
	filters                        map[string]func(V, []V) V
	enqueued                       []Asset
	roles                          map[string]bool
	localized                      []string
}

func (f *fake) Filter(hook string, v V, args ...V) V {
	if fn := f.filters[hook]; fn != nil {
		return fn(v, args)
	}
	return v
}
func (f *fake) DidAction(hook string) int {
	if hook == "wp_body_open" {
		return f.body
	}
	return 0
}
func (f *fake) GetPost(id int64) (Post, bool) { p, ok := f.posts[id]; return p, ok }
func (f *fake) BlockTheme() bool              { return f.blockTheme }
func (f *fake) Feed() bool                    { return f.feed }
func (f *fake) KadenceTheme() bool            { return f.kadence }
func (f *fake) LoggedIn() bool                { return len(f.roles) > 0 }
func (f *fake) URL(path string) string        { return "https://x/p/" + path }
func (f *fake) Localize(handle, object string, l10n V) {
	f.localized = append(f.localized, handle+" "+object+" "+EncodeJSON(l10n))
}
func (f *fake) UserCan(role string) bool   { return f.roles[role] }
func (f *fake) RTL() bool                  { return f.rtl }
func (f *fake) Shortcodes(s string) string { return s }
func (f *fake) Enqueue(a Asset)            { f.enqueued = append(f.enqueued, a) }

func lines(t *testing.T, path string) []string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var r *bufio.Scanner
	if strings.HasSuffix(path, ".gz") {
		z, err := gzip.NewReader(file)
		if err != nil {
			t.Fatal(err)
		}
		r = bufio.NewScanner(z)
	} else {
		r = bufio.NewScanner(file)
	}
	r.Buffer(make([]byte, 1<<20), 1<<24)
	var out []string
	for r.Scan() {
		if r.Text() != "" {
			out = append(out, r.Text())
		}
	}
	if err := r.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// caseBlock is a case of the oracle's corpus as parse_blocks() reads it.
func caseBlock(t *testing.T, line string) (string, *Block) {
	c, ok := DecodeJSON(line)
	if !ok {
		t.Fatalf("case %q", line)
	}
	if doc := c.Get("doc"); doc.K == Str {
		return c.Get("id").S, ParseBlocks(doc.S)[0]
	}
	html := c.Get("html").String()
	return c.Get("id").S, &Block{Name: "kadence/" + c.Get("block").S, Attrs: c.Get("attrs"), HTML: html, Content: []*string{&html}}
}

// fontsJSON is wp_json_encode( Kadence_Blocks_Google_Fonts::$gfonts ).
func fontsJSON(f Fonts) string {
	if len(f.Names) == 0 {
		return "[]"
	}
	out := NewArray()
	for _, name := range f.Names {
		font := f.By[name]
		entry := NewArray()
		entry.Set("fontfamily", font.Family)
		variants, subsets := NewArray(), NewArray()
		for _, v := range font.Variants {
			variants.Push(v)
		}
		for _, v := range font.Subsets {
			subsets.Push(v)
		}
		entry.Set("fontvariants", variants)
		entry.Set("fontsubsets", subsets)
		out.Set(name, entry)
	}
	return EncodeJSON(out)
}

const fatal = "(fatal error)"

// TestBlocksGolden compares every row the oracle wrote for the block
// corpus: the head walk's CSS and fonts, the render path's CSS and markup.
func TestBlocksGolden(t *testing.T) {
	cases := lines(t, "../tests/cases.jsonl.gz")
	rows := lines(t, "../tests/golden/blocks.tsv.gz")
	if len(cases) != len(rows) {
		t.Fatalf("%d cases, %d rows", len(cases), len(rows))
	}
	skipped := 0
	for i, line := range cases {
		id, block := caseBlock(t, line)
		want := strings.Split(rows[i], "\t")
		for j := range want {
			want[j] = Stripcslashes(want[j])
		}
		if want[0] != id {
			t.Fatalf("row %d is %q, case %q", i, want[0], id)
		}
		if want[1] == fatal || want[4] == fatal {
			skipped++
			continue
		}
		head := NewPage(&fake{blockTheme: true})
		if d := Defs[strings.TrimPrefix(block.Name, "kadence/")]; d != nil {
			head.HeadData(d, block)
		}
		check(t, id, "head css", head.Styles.join()+head.Custom.join(), want[1])
		check(t, id, "head fonts", fontsJSON(head.Fonts), want[2])
		render := NewPage(&fake{blockTheme: true})
		html := render.RenderTree(block)
		check(t, id, "render css", render.Styles.join()+render.Custom.join(), want[3])
		check(t, id, "markup", html, want[4])
	}
	t.Logf("%d rows, %d where PHP stops with an error", len(rows), skipped)
}

func check(t *testing.T, id, what, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	at := 0
	for at < len(got) && at < len(want) && got[at] == want[at] {
		at++
	}
	from := max(at-80, 0)
	t.Errorf("%s %s, from byte %d:\n got %q\nwant %q", id, what, from, got[from:min(at+200, len(got))], want[from:min(at+200, len(want))])
}
