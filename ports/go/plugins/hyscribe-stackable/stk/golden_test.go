// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
	"unsafe"
)

type recCall struct {
	Name   string `json:"name"`
	In     string `json:"in"`
	Nine   string `json:"9"`
	Ten    string `json:"10"`
	Eleven string `json:"11"`
	End    string `json:"end"`
	Final  string `json:"final"`
}

type recPost struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Excerpt   string `json:"excerpt"`
	Author    string `json:"author"`
	Comments  int64  `json:"comments"`
	DateTime  string `json:"datetime"`
	Date      string `json:"date"`
	Link      string `json:"link"`
	Terms     string `json:"terms"`
	Thumbnail string `json:"thumbnail"`
}

type record struct {
	Calls    []recCall       `json:"calls"`
	Body     []string        `json:"body"`
	Excerpts json.RawMessage `json:"excerpts"`
	Posts    []struct {
		Query json.RawMessage `json:"query"`
		Posts []recPost       `json:"posts"`
	} `json:"posts"`
	Styles  [][2]string     `json:"styles"`
	Scripts [][2]string     `json:"scripts"`
	Head    string          `json:"head"`
	Footer  string          `json:"footer"`
	Fonts   string          `json:"fonts"`
	Options json.RawMessage `json:"options"`
	Theme   string          `json:"theme"`
	Post    struct {
		Title string `json:"title"`
		Date  string `json:"date"`
	} `json:"post"`
}

// recorded is one stage's value as the recorder keeps it: its text, or the
// SHA-256 of a long one.
type recorded struct{ text, hash string }

func (r recorded) matches(s string) bool {
	if r.hash != "" {
		sum := sha256.Sum256([]byte(s))
		return hex.EncodeToString(sum[:]) == r.hash
	}
	return r.text == s
}

func (r recorded) String() string {
	if r.hash != "" {
		return "sha256 " + r.hash
	}
	return r.text
}

func resolve(v string, prev recorded) recorded {
	switch {
	case v == "=":
		return prev
	case strings.HasPrefix(v, "h:"):
		return recorded{hash: v[2:]}
	}
	return recorded{text: strings.TrimPrefix(v, "t:")}
}

// fakeSite answers the Posts block's reads from what PHP read.
type fakeSite struct{ posts []recPost }

func (s fakeSite) find(id int64) recPost {
	for _, p := range s.posts {
		if p.ID == id {
			return p
		}
	}
	return recPost{}
}

func (s fakeSite) Recent(*Array) []PostItem {
	var out []PostItem
	for _, p := range s.posts {
		out = append(out, PostItem{ID: p.ID, Comments: p.Comments, Title: p.Title, Content: p.Content, Excerpt: p.Excerpt, Author: p.ID})
	}
	return out
}
func (s fakeSite) Thumbnail(id int64, _ string) string { return s.find(id).Thumbnail }
func (s fakeSite) Terms(id int64, _ string) string     { return s.find(id).Terms }
func (s fakeSite) Author(id int64) string              { return s.find(id).Author }
func (s fakeSite) Dates(id int64) (string, string)     { return s.find(id).DateTime, s.find(id).Date }
func (s fakeSite) Permalink(id int64) string           { return s.find(id).Link }
func (fakeSite) EscURL(url string) string              { return strings.ReplaceAll(url, "&", "&#038;") }
func (fakeSite) KsesPost(html string) string           { return html }
func (fakeSite) Excerpt(text string) string            { return TheExcerpt(text) }

var (
	blockID = regexp.MustCompile(`data-block-id="([a-z0-9]{7})"`)
	named   = map[string]bool{"stackable/accordion": true, "stackable/video-popup": true, "stackable/columns": true, "stackable/timeline": true, "stackable/icon-label": true, "stackable/progress-bar": true, "stackable/progress-circle": true}
)

var footerPieces = regexp.MustCompile(`(?s)<script type="application/ld\+json">.*?</script>|<script>requestAnimationFrame.*?</script>|<script>stackable = .*?</script>`)

func readPages(t *testing.T) []struct {
	state, page, ua string
	rec             record
} {
	f, err := os.Open("../tests/golden/pages.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		state, page, ua string
		rec             record
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		cols := strings.SplitN(sc.Text(), "\t", 4)
		if len(cols) != 4 {
			t.Fatalf("bad row %q", sc.Text())
		}
		var r record
		if err := json.Unmarshal([]byte(cols[3]), &r); err != nil {
			t.Fatalf("%s %s: %v", cols[0], cols[1], err)
		}
		rows = append(rows, struct {
			state, page, ua string
			rec             record
		}{cols[0], cols[1], cols[2], r})
	}
	if len(rows) == 0 {
		t.Fatal("no golden rows")
	}
	return rows
}

func optionsOf(raw json.RawMessage) Options {
	o := Options{}
	v, _ := DecodeJSON(string(raw), true)
	for i := 0; i < v.A.Len(); i++ {
		k, val := v.A.At(i)
		o[k.String()] = val
	}
	return o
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

// handed runs f as a callback the host hands content and the block to:
// the block's JSON decoded whole, by DecodeBlock and by DecodeBlock with its
// inner blocks, all from lent arguments, and f's answer read before they
// are spoilt.
func handed(t *testing.T, b Parsed, content string, f func(content string, whole, head, deep Block) string) string {
	t.Helper()
	raw, ok := EncodeJSON(b.Value())
	if !ok {
		t.Fatalf("%s does not encode", b.Name)
	}
	var args lent
	content, raw = args.lend(content), args.lend(raw)
	v, ok := DecodeJSON(raw, true)
	h, okHead := DecodeBlock(raw, false)
	d, okDeep := DecodeBlock(raw, true)
	if !ok || !okHead || !okDeep {
		t.Fatalf("%s does not decode: %v %v %v", b.Name, ok, okHead, okDeep)
	}
	out := strings.Clone(f(content, BlockOf(v), BlockOf(h), BlockOf(d)))
	args.spoil()
	return out
}

// TestPages replays each recorded page view: every block's render_block
// stages, then the assets, body classes, head and footer.
func TestPages(t *testing.T) {
	for _, row := range readPages(t) {
		row := row
		t.Run(row.state+"/"+row.page, func(t *testing.T) { replay(t, row.ua, row.rec, row.page) })
	}
}

func replay(t *testing.T, ua string, rec record, page string) {
	html, err := os.ReadFile("../reference/pages/" + page + ".html")
	if err != nil {
		t.Fatal(err)
	}
	content := string(html)
	theme, ok := Themes[rec.Theme]
	if !ok {
		theme = Themes[""]
	}
	shuffles := 0
	p := &Page{
		Opts: optionsOf(rec.Options), Theme: theme, UA: ua, Locale: "en_US", Singular: true,
		Random: func(n int) int { shuffles++; return shuffles % n },
	}
	p.HeadCheck(1, content)
	if p.OptimizeOn() && p.UseCachedCSS() {
		if css, raw := OptimizedCSS(content); css != "" {
			p.OptimizedCSS, p.CSSRaw = css, raw
		}
	}
	p.ForceCSS()
	native := NativeColorsCSS(p.Opts)
	excerpts := map[string]string{}
	json.Unmarshal(rec.Excerpts, &excerpts)
	for in, out := range excerpts {
		if got := TheExcerpt(in); got != out {
			t.Errorf("the_excerpt %q:\n got %q\nwant %q", in, got, out)
		}
	}
	postsAt := 0
	calls := rec.Calls
	var masks []string
	var render func(b Parsed) string
	render = func(b Parsed) string {
		var in strings.Builder
		i := 0
		for _, part := range b.Parts {
			if part.Inner {
				in.WriteString(render(b.Inner[i]))
				i++
			} else {
				in.WriteString(part.HTML)
			}
		}
		s := in.String()
		if b.Name == "stackable/posts" && postsAt < len(rec.Posts) {
			got := rec.Posts[postsAt]
			postsAt++
			attrs := b.Attrs.A
			s = PostsRender(attrs, s, fakeSite{got.Posts}, func(q *Array) *Array { return q })
		}
		// Each callback reads the block as the component reads what the
		// host hands over: its name and attributes for render_block, with
		// its inner blocks' for the named filters, the whole of it for the
		// accordion's.
		at := func(priority int) func(string, Block, Block, Block) string {
			return func(c string, _, head, _ Block) string { return p.RenderBlock(priority, c, head) }
		}
		late := func(priority int) func(string, Block, Block, Block) string {
			return func(c string, whole, _, deep Block) string {
				if b.Name == "stackable/accordion" {
					deep = whole
				}
				return p.RenderNamed(priority, c, deep)
			}
		}
		stages := []string{s}
		handed(t, b, s, at(1))
		s = handed(t, b, s, at(9))
		stages = append(stages, s)
		s = handed(t, b, s, at(10))
		stages = append(stages, s)
		s = handed(t, b, s, at(11))
		stages = append(stages, s)
		s = handed(t, b, s, late(10))
		if b.Name == "stackable/video-popup" {
			handed(t, b, s, func(c string, _, _, deep Block) string {
				p.VideoSchema(deep, p.Opts.Get("gmt_offset"), VideoPost{rec.Post.Title, rec.Post.Date}, func(u string) string { return u })
				return c
			})
		}
		s = handed(t, b, s, late(99))
		stages = append(stages, s)
		if b.Name == "" {
			return s
		}
		if len(calls) == 0 {
			t.Fatalf("no recorded call left for %s", b.Name)
		}
		call := calls[0]
		calls = calls[1:]
		if call.Name != b.Name {
			t.Fatalf("recorded %s, replayed %s", call.Name, b.Name)
		}
		r := resolve(call.In, recorded{})
		r = resolve(call.Nine, r)
		want := []recorded{r}
		r = resolve(call.Ten, r)
		want = append(want, r)
		r = resolve(call.Eleven, r)
		want = append(want, r)
		r = resolve(call.End, r)
		want = append(want, r)
		want = append(want, resolve(call.Final, r))
		if stages[1] != stages[0] {
			if m := blockID.FindStringSubmatch(stages[1]); m != nil {
				masks = append(masks, m[1])
			}
		}
		names := []string{"input", "after 9", "after 10", "after 11", "final"}
		if !named[b.Name] {
			want, names = want[:4], names[:4]
		}
		for k := range want {
			for _, m := range masks {
				stages[k] = strings.ReplaceAll(stages[k], m, "%id%")
			}
			if !want[k].matches(stages[k]) {
				t.Errorf("%s %s:\n got %s\nwant %s", b.Name, names[k], stages[k], want[k])
				break
			}
		}
		return s
	}
	for _, b := range ParseBlocks(content) {
		render(b)
	}
	if len(calls) != 0 {
		t.Errorf("%d recorded calls not replayed", len(calls))
	}
	checkAssets(t, p, native, p.FontsURL() != "", rec)
	if got := strings.TrimPrefix(p.OptimizedStyles(), "\n"); got != rec.Head {
		t.Errorf("head:\n got %q\nwant %q", got, rec.Head)
	}
	if got := strings.Join(footerPieces.FindAllString(p.Footer(Value{}), -1), ""); got != rec.Footer {
		t.Errorf("footer:\n got %q\nwant %q", got, rec.Footer)
	}
	fonts := ""
	if url := p.FontsURL(); url != "" {
		fonts = "<link rel='stylesheet' id='stackable-google-fonts-css' href='" + strings.ReplaceAll(url+"&ver=7.2", "&", "&#038;") + "'"
	}
	if fonts != rec.Fonts {
		t.Errorf("fonts:\n got %q\nwant %q", fonts, rec.Fonts)
	}
	if got := strings.Join(p.BodyClasses(), " "); got != strings.Join(rec.Body, " ") {
		t.Errorf("body classes: got %q, want %q", got, strings.Join(rec.Body, " "))
	}
}

// checkAssets compares the handles enqueued, in order, and their inline
// styles and script data with what PHP printed.
func checkAssets(t *testing.T, p *Page, native string, fonts bool, rec record) {
	type asset struct{ handle, data string }
	var styles, scripts []asset
	inline := map[string][]string{}
	localized := map[string]string{}
	dequeued := map[string]bool{}
	add := func(list *[]asset, handle string) {
		for _, a := range *list {
			if a.handle == handle {
				return
			}
		}
		*list = append(*list, asset{handle: handle})
	}
	for _, e := range p.TakeEffects() {
		switch e.Op {
		case "style":
			add(&styles, e.Handle)
		case "script":
			add(&scripts, e.Handle)
		case "inline":
			inline[e.Handle] = append(inline[e.Handle], e.Data)
		case "localize":
			localized[e.Handle] = "var " + e.Name + " = " + e.Data + ";"
		case "dequeue":
			dequeued[e.Handle] = true
		}
	}
	if native != "" {
		styles = append([]asset{{handle: "ugb-dep-native-global-style-css-nodep"}}, styles...)
		inline["ugb-dep-native-global-style-css-nodep"] = []string{native}
	}
	var got [][2]string
	for _, s := range styles {
		if !dequeued[s.handle] {
			got = append(got, [2]string{s.handle, strings.Join(inline[s.handle], "\n")})
		}
	}
	if fonts {
		got = append(got, [2]string{"stackable-google-fonts", ""})
	}
	if !sameAssets(got, rec.Styles) {
		t.Errorf("styles:\n got %q\nwant %q", got, rec.Styles)
	}
	got = nil
	for _, s := range scripts {
		got = append(got, [2]string{s.handle, localized[s.handle]})
	}
	if !sameAssets(got, rec.Scripts) {
		t.Errorf("scripts:\n got %q\nwant %q", got, rec.Scripts)
	}
}

// sameAssets compares as sets in order of PHP's printing: WordPress prints
// dependencies first, so only membership and data are compared.
func sameAssets(got, want [][2]string) bool {
	if len(got) != len(want) {
		return false
	}
	seen := map[[2]string]int{}
	for _, g := range got {
		seen[g]++
	}
	for _, w := range want {
		if seen[w] == 0 {
			return false
		}
		seen[w]--
	}
	return true
}
