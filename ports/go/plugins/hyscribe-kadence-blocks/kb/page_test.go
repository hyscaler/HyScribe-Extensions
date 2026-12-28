// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"strings"
	"testing"
)

// queue is the handles a page enqueued, as the oracle lists them: styles
// then scripts, each once, core's own block styles left to the host.
func queue(assets []Asset, css, custom string) string {
	var styles, scripts []string
	seen := map[string]bool{}
	for _, a := range assets {
		kind := "style:"
		if a.Script {
			kind = "script:"
		}
		if seen[kind+a.Handle] {
			continue
		}
		seen[kind+a.Handle] = true
		if a.Script {
			scripts = append(scripts, kind+a.Handle)
		} else {
			styles = append(styles, kind+a.Handle)
		}
	}
	if css != "" {
		styles = append(styles, "style:kadence_blocks_css")
	}
	if custom != "" {
		styles = append(styles, "style:kadence_blocks_custom_css")
	}
	return strings.Join(append(styles, scripts...), " ")
}

func coreStylesOut(q string) string {
	var out []string
	for _, h := range strings.Fields(q) {
		if !strings.HasPrefix(h, "style:wp-block-") {
			out = append(out, h)
		}
	}
	return strings.Join(out, " ")
}

// unported are the outputs of a page the port leaves out, and why.
var unported = map[string]string{
	// The tabs' and count up's CSS are not ported, so kadence_blocks_css is not enqueued either.
	"page-unported css":        "",
	"page-unported head queue": "",
	// The advanced form's markup is its post's, which the port does not render; its script posts to admin-ajax.
	"page-references head queue": "",
}

// TestPagesGolden compares a page's head walk, its head and footer output
// and its rendered content with the oracle's, for each document of
// reference/pages.jsonl, under Twenty Twenty-Five, a classic theme and
// Kadence. Content marked false holds blocks the host or unported code
// renders, and is not compared.
func TestPagesGolden(t *testing.T) {
	for _, theme := range []struct {
		golden         string
		block, kadence bool
	}{{"pages.tsv", true, false}, {"pages-classic.tsv", false, false}, {"pages-kadence.tsv", false, true}} {
		t.Run(theme.golden, func(t *testing.T) { pagesGolden(t, theme.golden, theme.block, theme.kadence) })
	}
}

func pagesGolden(t *testing.T, golden string, block, kadence bool) {
	cases := lines(t, "../reference/pages.jsonl")
	rows := lines(t, "../tests/golden/"+golden)
	if len(cases) != len(rows) {
		t.Fatalf("%d cases, %d rows", len(cases), len(rows))
	}
	for i, line := range cases {
		c, _ := DecodeJSON(line)
		id, doc := c.Get("id").S, c.Get("doc").S
		want := strings.Split(rows[i], "\t")
		for j := range want {
			want[j] = Stripcslashes(want[j])
		}
		if want[0] != id {
			t.Fatalf("row %d is %q, case %q", i, want[0], id)
		}
		host := &fake{blockTheme: block, kadence: kadence, rtl: Truthy(c.Get("rtl")), posts: map[int64]Post{}, filters: map[string]func(V, []V) V{}}
		filters := c.Get("filters")
		for j, hook := range keysOf(filters) {
			value := filters.A.Vals[j]
			host.filters[hook] = func(V, []V) V { return value }
		}
		for _, post := range c.Get("posts").Values() {
			id := post.Get("ID").Int()
			host.posts[id] = Post{ID: id, Type: post.Get("post_type").S, Status: post.Get("post_status").S, Content: post.Get("post_content").S}
		}
		p := NewPage(host)
		p.Walk(doc)
		css, custom := p.BlockCSS()
		compare := func(what, got, want string) {
			if _, gap := unported[id+" "+what]; gap {
				if got == want {
					t.Errorf("%s %s matches PHP: no longer a gap", id, what)
				}
				return
			}
			check(t, id, what, got, want)
		}
		compare("css", css, want[1])
		check(t, id, "custom css", custom, want[2])
		compare("head queue", queue(host.enqueued, css, custom), coreStylesOut(want[3]))
		check(t, id, "head fonts", p.HeadFonts(), want[4])
		check(t, id, "faq", p.FAQSchema(), want[5])
		host.enqueued = nil
		var html strings.Builder
		for _, b := range ParseBlocks(doc) {
			html.WriteString(p.RenderTree(b))
		}
		if c.Get("content").K == Null {
			// Core's paragraph class is the host's (block supports).
			check(t, id, "content", html.String(), strings.ReplaceAll(want[6], `<p class="wp-block-paragraph">`, "<p>"))
		}
		check(t, id, "render queue", queue(host.enqueued, "", ""), coreStylesOut(want[7]))
		check(t, id, "footer fonts", p.FooterFontsLink(), want[8])
	}
}

// TestPaletteGolden compares the stored palette's CSS with the oracle's.
func TestPaletteGolden(t *testing.T) {
	cases := lines(t, "../reference/palettes.jsonl")
	rows := lines(t, "../tests/golden/palettes.tsv")
	if len(cases) != len(rows) {
		t.Fatalf("%d cases, %d rows", len(cases), len(rows))
	}
	for i, line := range cases {
		c, _ := DecodeJSON(line)
		want := strings.SplitN(rows[i], "\t", 2)
		check(t, want[0], "palette", PaletteCSS(c.Get("option").S), Stripcslashes(want[1]))
	}
}
