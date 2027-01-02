// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"bufio"
	"compress/gzip"
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
	"unsafe"
)

// golden reads a gzipped TSV of tests/golden.
func golden(t *testing.T, name string) [][]string {
	t.Helper()
	f, err := os.Open("../tests/golden/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	s := bufio.NewScanner(z)
	s.Buffer(make([]byte, 1<<20), 64<<20)
	for s.Scan() {
		rows = append(rows, strings.Split(s.Text(), "\t"))
	}
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}

func decode(t *testing.T, s string) V {
	t.Helper()
	v, ok := DecodeJSON(s)
	if !ok {
		t.Fatalf("bad JSON: %.200s", s)
	}
	return v
}

var urlStrip = regexp.MustCompile(`(?i)[^a-z0-9\-~+_.?#=!&;,/:%@$|*'()\[\]\x80-\xff]`)

// escURL is esc_url() for the URLs of the goldens.
func escURL(u string) string {
	u = strings.ReplaceAll(strings.TrimLeft(u, " \t\n\r\x00\x0b"), " ", "%20")
	u = urlStrip.ReplaceAllString(u, "")
	if u == "" {
		return u
	}
	for _, s := range []string{"%0d", "%0a", "%0D", "%0A"} {
		for strings.Contains(u, s) {
			u = strings.ReplaceAll(u, s, "")
		}
	}
	u = strings.ReplaceAll(u, ";//", "://")
	if !strings.Contains(u, ":") && !strings.ContainsAny(u[:1], "/#?") {
		u = "http://" + u
	}
	if i := strings.Index(u, ":"); i > 0 && !strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "#") && !strings.HasPrefix(u, "?") {
		switch strings.ToLower(u[:i]) {
		case "http", "https", "ftp", "ftps", "mailto", "news", "irc", "irc6", "ircs", "gopher", "nntp", "feed", "telnet", "mms", "rtsp", "sms", "svn", "tel", "fax", "xmpp", "webcal", "urn":
		default:
			if !strings.ContainsAny(u[:i], "/?#") {
				return ""
			}
		}
	}
	u = strings.ReplaceAll(normalizeEntities(u), "&amp;", "&#038;")
	return strings.ReplaceAll(u, "'", "&#039;")
}

var entityRef = regexp.MustCompile(`&([A-Za-z]{2,8}[0-9]{0,2}|#[0-9]{1,7}|#[xX][0-9A-Fa-f]{1,6});`)

// normalizeEntities is wp_kses_normalize_entities() for the URLs of the goldens.
func normalizeEntities(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	return regexp.MustCompile(`&amp;([A-Za-z]{2,8}[0-9]{0,2}|#[0-9]{1,7}|#[xX][0-9A-Fa-f]{1,6});`).ReplaceAllString(s, "&$1;")
}

// fakeHost answers as PHP answered in the golden's request.
type fakeHost struct {
	site    V
	filters map[string]func(V) V
	calls   map[string]V
	env     *Env
	media   V
	post    int64
	head    int64
	get     V
	uri     string
	queries []V
	scripts []string
	missed  map[string]bool
}

func (h *fakeHost) Apply(name string, v V, _ ...V) V {
	if f := h.filters[name]; f != nil {
		return f(v)
	}
	if name == "generateblocks_media_query" && h.media.K == Arr {
		for i, k := range h.media.A.Keys {
			v.Set(k, h.media.A.Vals[i])
		}
	}
	return v
}
func (h *fakeHost) Do(string, ...V)         {}
func (h *fakeHost) Hooked(name string) bool { return h.filters[name] != nil }
func (h *fakeHost) Current() V              { return S("render_block") }
func (h *fakeHost) DidAction(string) int64  { return h.head }
func (h *fakeHost) GetParam(name string) V  { return h.get.Get(name) }

func (h *fakeHost) Post(id int64) (Post, bool) {
	p := h.site.At("posts", I(id).String())
	if p.K != Arr {
		return Post{}, false
	}
	return Post{ID: p.Get("ID").Int(), Type: p.Get("post_type").String(), Status: p.Get("post_status").String(),
		Name: p.Get("post_name").String(), Title: p.Get("post_title").String(), Content: p.Get("post_content").String(),
		Excerpt: p.Get("post_excerpt").String(), DateGMT: p.Get("post_date_gmt").String(),
		ModifiedGMT: p.Get("post_modified_gmt").String(), Author: p.Get("post_author").Int(),
		Parent: p.Get("post_parent").Int(), MenuOrder: p.Get("menu_order").Int()}, true
}

func (h *fakeHost) Query(args V) *Found {
	for _, q := range h.queries {
		if EncodeJSON(q.Get("args")) != EncodeJSON(args) {
			continue
		}
		f := &Found{Total: q.Get("total").Int(), MaxPages: q.Get("max").Int()}
		for _, id := range q.Get("posts").Values() {
			p, _ := h.Post(id.Int())
			f.Posts = append(f.Posts, p)
		}
		return f
	}
	h.miss("query " + EncodeJSON(args))
	return nil
}

func (h *fakeHost) miss(key string) {
	if h.missed == nil {
		h.missed = map[string]bool{}
	}
	h.missed[key] = true
}

func (h *fakeHost) Call(name string, args ...V) V {
	if v, ok := h.calls[name]; ok {
		return v
	}
	if name == "get_the_excerpt" {
		h.excerptBlocks(args[0].Int())
	}
	switch name {
	case "get_the_ID":
		return I(h.post)
	case "esc_url":
		return S(escURL(args[0].String()))
	case "wp_kses_post":
		return args[0]
	case "get_option":
		if v := h.site.Get("options"); v.Exists(args[0].String()) {
			return v.Get(args[0].String())
		}
		return B(false)
	case "REQUEST_URI":
		return S(h.uri)
	case "is_home", "is_paged":
		return h.site.At("is", name)
	case "current_user_can":
		return B(false)
	case "wp_enqueue_script":
		h.scripts = append(h.scripts, args[0].String())
		return none
	}
	key := name + EncodeJSON(List())
	if len(args) > 0 {
		list := NewArray()
		for _, a := range args {
			list.Push(a)
		}
		key = name + EncodeJSON(list)
	}
	calls := h.site.Get("calls")
	if calls.Exists(key) {
		return calls.Get(key)
	}
	h.miss(key)
	switch name {
	case "get_post_meta":
		return S("")
	case "get_post_thumbnail_id":
		return I(0)
	}
	return none
}

// excerptBlocks renders the blocks wp_trim_excerpt() keeps of a post with
// no excerpt of its own, as the host does through the render_block filter.
func (h *fakeHost) excerptBlocks(id int64) {
	p, ok := h.Post(id)
	if !ok || p.Excerpt != "" || h.env == nil {
		return
	}
	for _, b := range ParseBlocks(p.Content) {
		if slices.Contains(ExcerptBlocks, b.Name) {
			h.env.render(b, &Ctx{PostID: id, Source: id}, true)
		}
	}
}

// lent holds a callback's arguments as the component holds them: lifted
// into a buffer that the next callback's arguments use again (hs/realloc.go).
// spoil overwrites them once the callback returned, so that what the port
// keeps of them without a copy shows in what it prints later.
type lent [][]byte

func (l *lent) lend(s string) string {
	if s == "" {
		return ""
	}
	b := []byte(s)
	*l = append(*l, b)
	return unsafe.String(&b[0], len(b))
}

func (l *lent) spoil() {
	for _, b := range *l {
		for i := range b {
			b[i] = '#'
		}
	}
	*l = nil
}

// hosted renders a parsed block as the host does: its inner blocks first,
// then the plugin's two render_block filters, each handed the content and
// the block's JSON as lent arguments, decoded by Handed and spoilt once
// its answer is read. handed, when set, is given each call's arguments and
// runs the port's part of it.
func hosted(e *Env, b *Block, ctx *Ctx, handed func(content, raw string, port func())) string {
	var out strings.Builder
	i := 0
	for _, chunk := range b.Content {
		if chunk != nil {
			out.WriteString(*chunk)
		} else if i < len(b.Inner) {
			out.WriteString(hosted(e, b.Inner[i], ctx, handed))
			i++
		}
	}
	content := out.String()
	raw := EncodeJSON(b.PHP())
	for _, late := range []bool{false, true} {
		var args lent
		c, r := args.lend(content), args.lend(raw)
		port := func() {
			block, ok := Handed(r, late)
			switch {
			case !ok:
			case late:
				c = e.LateFilter(c, block)
			default:
				c = e.RenderBlock(c, block, ctx)
			}
		}
		if handed == nil {
			port()
		} else {
			handed(c, r, port)
		}
		content = strings.Clone(c)
		args.spoil()
	}
	return content
}

func TestCSSGolden(t *testing.T) {
	rows := golden(t, "css.tsv.gz")
	if len(rows) < 3800 {
		t.Fatalf("%d cases", len(rows))
	}
	failed := 0
	for i, row := range rows {
		options := none
		h := &fakeHost{}
		switch row[0] {
		case "gp":
			h.site = Map("options", Map("template", "generatepress"))
		case "gpset":
			// golden.sh's $typography.
			h.site = Map("options", Map("template", "generatepress", "generate_settings", Map(
				"container_width", 1340, "body_font_size", 19, "paragraph_margin", "2", "heading_1_font_size", 50,
				"heading_1_margin_bottom", "33", "mobile_heading_1_font_size", "28", "heading_2_margin_bottom", "",
				"heading_3_font_size", "", "heading_3_margin_bottom", 0)))
		case "width":
			options = Map("container_width", 1240)
		case "breakpoints":
			h.media = Map("desktop", "(min-width: 1200px)", "tablet", "(max-width: 900px)",
				"tablet_only", "(min-width: 600px) and (max-width: 900px)", "mobile", "(max-width: 599px)")
		}
		e := NewEnv(options, row[0] == "rtl", h)
		var d Data
		d.Group(e.LegacyCSS(row[1], decode(t, row[2])))
		want := decode(t, row[3]).String()
		if got := d.Compiled(e.mediaQueries()); got != want {
			failed++
			if failed <= 5 {
				t.Errorf("case %d %s %s:\n got %s\nwant %s", i, row[1], row[2], got, want)
			}
		}
	}
	if failed > 0 {
		t.Errorf("%d of %d cases differ", failed, len(rows))
	}
}

func TestPagesGolden(t *testing.T) {
	rows := golden(t, "pages.tsv.gz")
	for _, row := range rows {
		state, path, page := row[0], row[1], decode(t, row[2])
		t.Run(state+" "+path, func(t *testing.T) {
			site := page.Get("site")
			h := &fakeHost{site: site, media: page.Get("media"), get: page.Get("get"), uri: page.Get("uri").String(), queries: page.Get("queries").Values()}
			e := NewEnv(site.At("options", "generateblocks"), Truthy(site.At("is", "is_rtl")), h)
			h.env = e
			blocks := page.Get("blocks").Values()
			replay := func(head bool) {
				for i, rec := range blocks {
					if (rec.Get("head").Int() > 0) != head {
						continue
					}
					h.post, h.head = rec.Get("post").Int(), rec.Get("head").Int()
					b := FromPHP(rec.Get("block"))
					got := hosted(e, b, &Ctx{PostID: h.post, Source: h.post}, nil)
					if want := rec.Get("output").String(); got != want {
						t.Errorf("block %d %s:\n got %q\nwant %q", i, b.Name, got, want)
					}
				}
			}
			replay(false)
			pr := page.Get("print")
			if pr.K == Arr {
				h.post, h.head = pr.Get("post").Int(), pr.Get("head").Int()
				e.Start()
				e.DynamicCSS(ParseBlocks(e.ContentForCSS(pr.Get("content").String(), site.At("options", "widget_block"))))
				if got, want := e.InlineCSS(), page.Get("css").String(); got != want {
					t.Errorf("inline CSS:\n got %q\nwant %q", got, want)
				}
			}
			replay(true)
			var want []string
			for _, s := range page.Get("scripts").Values() {
				want = append(want, s.String())
			}
			sort.Strings(h.scripts)
			if strings.Join(h.scripts, ",") != strings.Join(want, ",") {
				t.Errorf("scripts %v, want %v", h.scripts, want)
			}
			for k := range h.missed {
				t.Logf("not recorded: %s", k)
			}
		})
	}
}
