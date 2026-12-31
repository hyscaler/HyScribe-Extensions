// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
)

// record is one line of tests/golden/cases.jsonl.gz, as reference/case.php
// writes it.
type record struct {
	Name       string          `json:"name"`
	Options    json.RawMessage `json:"options"`
	URI        string          `json:"uri"`
	Home       string          `json:"home"`
	Rest       string          `json:"rest"`
	ForPosts   int64           `json:"for_posts"`
	Posts      []recPost       `json:"posts"`
	Published  []recQuery      `json:"published"`
	Categories []recTerm       `json:"categories"`
	Steps      []step          `json:"steps"`
	Widget     *struct {
		Args         json.RawMessage `json:"args"`
		Instance     json.RawMessage `json:"instance"`
		Out          string          `json:"out"`
		Conditionals map[string]any  `json:"conditionals"`
	} `json:"widget"`
	Assets map[string]*recAsset `json:"assets"`
	Kses   map[string]string    `json:"kses"`
}

type recPost struct {
	ID        int64  `json:"id"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	Parent    int64  `json:"parent"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Protected bool   `json:"protected"`
	Permalink string `json:"permalink"`
}

type recQuery struct {
	Type    string          `json:"type"`
	Order   string          `json:"order"`
	OrderBy json.RawMessage `json:"orderby"`
	IDs     []int64         `json:"ids"`
}

type recTerm struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Parent int64  `json:"parent"`
	Link   string `json:"link"`
}

type step struct {
	Kind         string          `json:"kind"`
	Tag          string          `json:"tag"`
	Atts         json.RawMessage `json:"atts"`
	In           string          `json:"in"`
	Out          string          `json:"out"`
	Conditionals map[string]any  `json:"conditionals"`
}

type recAsset struct {
	Src    string   `json:"src"`
	Deps   []string `json:"deps"`
	Ver    string   `json:"ver"`
	Footer bool     `json:"footer"`
	Data   string   `json:"data"`
	After  string   `json:"after"`
	Queued bool     `json:"queued"`
}

// fake is the host as a record saw WordPress.
type fake struct {
	t      *testing.T
	rec    *record
	cond   map[string]any
	assets map[string]*recAsset
}

func newFake(t *testing.T, rec *record) *fake {
	return &fake{t: t, rec: rec, assets: map[string]*recAsset{}}
}

func (f *fake) Is(tag string) bool {
	v, ok := f.cond[tag].(bool)
	if !ok {
		f.t.Fatalf("conditional not recorded: %s", tag)
	}
	return v
}

func (f *fake) number(key string) int64  { v, _ := f.cond[key].(float64); return int64(v) }
func (f *fake) TheID() int64             { return f.number("the_id") }
func (f *fake) QueriedID() int64         { return f.number("queried_id") }
func (f *fake) QueriedTaxonomy() string  { s, _ := f.cond["taxonomy"].(string); return s }
func (f *fake) HomeURL() string          { return f.rec.Home }
func (f *fake) RestPath() string         { return f.rec.Rest }
func (f *fake) PageForPosts() int64      { return f.rec.ForPosts }
func (f *fake) Protected(post Post) bool { p := f.post(post.ID); return p != nil && p.Protected }

func (f *fake) post(id int64) *recPost {
	for i := range f.rec.Posts {
		if f.rec.Posts[i].ID == id {
			return &f.rec.Posts[i]
		}
	}
	return nil
}

func asPost(p *recPost) Post {
	return Post{ID: p.ID, Type: p.Type, Status: p.Status, Parent: p.Parent, Title: p.Title, Content: p.Content}
}

func (f *fake) Post(id int64) (Post, bool) {
	if p := f.post(id); p != nil {
		return asPost(p), true
	}
	return Post{}, false
}

func (f *fake) Permalink(id int64) string {
	if p := f.post(id); p != nil {
		return p.Permalink
	}
	return ""
}

// EscURL is esc_url() of the permalinks.
func (f *fake) EscURL(url string) string {
	return strings.NewReplacer("&", "&#038;", "'", "&#039;").Replace(url)
}

func (f *fake) KsesPost(html string) string {
	out, ok := f.rec.Kses[html]
	if !ok {
		f.t.Fatalf("wp_kses_post() not recorded of %q", html)
	}
	return out
}

func (f *fake) Server(name string) string {
	if name == "REQUEST_URI" {
		return f.rec.URI
	}
	return ""
}

func (f *fake) Published(postType, order string, orderby any) []Post {
	for _, q := range f.rec.Published {
		if q.Type == postType && strings.EqualFold(q.Order, order) && EncodeJSON(DecodeJSON(string(q.OrderBy))) == EncodeJSON(orderby) {
			var out []Post
			for _, id := range q.IDs {
				p := f.post(id)
				out = append(out, asPost(p))
			}
			return out
		}
	}
	if postType == "page" || postType == "post" {
		f.t.Fatalf("query not recorded: %s %s %s", postType, order, EncodeJSON(orderby))
	}
	return nil
}

func (f *fake) Categories() []Term {
	var out []Term
	for _, c := range f.rec.Categories {
		out = append(out, Term{ID: c.ID, Name: c.Name, Parent: c.Parent})
	}
	return out
}

func (f *fake) Term(id int64) (Term, bool) {
	for _, c := range f.Categories() {
		if c.ID == id {
			return c, true
		}
	}
	return Term{}, false
}

func (f *fake) TermLink(id int64) string {
	for _, c := range f.rec.Categories {
		if c.ID == id {
			return c.Link
		}
	}
	return ""
}

func (f *fake) RegisterScript(handle, src string, deps []string, version string, footer bool) {
	if f.assets["script"] == nil {
		f.assets["script"] = &recAsset{Src: src, Deps: deps, Ver: version, Footer: footer}
	}
}

func (f *fake) DeregisterScript(string) { delete(f.assets, "script") }

func (f *fake) RegisterStyle(handle, src, version string) {
	if f.assets["style"] == nil {
		f.assets["style"] = &recAsset{Src: src, Deps: []string{}, Ver: version}
	}
}

func (f *fake) asset(script bool) *recAsset {
	if script {
		return f.assets["script"]
	}
	return f.assets["style"]
}

func (f *fake) Enqueue(script bool, _ string) { f.asset(script).Queued = true }

func (f *fake) InlineStyle(_, css string) {
	a := f.asset(false)
	a.After = strings.TrimPrefix(a.After+"\n"+css, "\n")
}

// Localize prints what wp_localize_script() adds: strings entity decoded,
// true as "1".
func (f *fake) Localize(_, name string, vars *Map) {
	printed := NewMap()
	for _, k := range vars.Keys() {
		v, _ := vars.Get(k)
		printed.Set(k, Decode(Str(v)))
	}
	a := f.asset(true)
	data := "var " + name + " = " + strings.ReplaceAll(EncodeJSON(printed), `\/`, "/") + ";"
	a.Data = strings.TrimPrefix(a.Data+"\n"+data, "\n")
}

func lines(t testing.TB, path string, each func([]byte)) {
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	zipped, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	scan := bufio.NewScanner(zipped)
	scan.Buffer(nil, 1<<24)
	for scan.Scan() {
		each(scan.Bytes())
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
}

func records(t testing.TB) []*record {
	var out []*record
	lines(t, "../tests/golden/cases.jsonl.gz", func(line []byte) {
		r := &record{}
		if err := json.Unmarshal(line, r); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	})
	return out
}

func attsOf(raw json.RawMessage) Atts {
	out := Atts{}
	if m, ok := DecodeJSON(string(raw)).(*Map); ok {
		for _, k := range m.Keys() {
			v, _ := m.Get(k)
			out[k] = Str(v)
		}
	}
	// WordPress parses a positional attribute into a numbered key.
	if list, ok := DecodeJSON(string(raw)).([]any); ok {
		for i, v := range list {
			out[strconv.Itoa(i)] = Str(v)
		}
	}
	return out
}

func optionsOf(r *record) Options {
	if string(r.Options) == "null" {
		return NewOptions("")
	}
	return NewOptions(string(r.Options))
}

func diff(t *testing.T, what, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	at := 0
	for at < len(got) && at < len(want) && got[at] == want[at] {
		at++
	}
	from := max(0, at-80)
	t.Errorf("%s differs at byte %d\n got: %q\nwant: %q", what, at, got[from:min(len(got), at+160)], want[from:min(len(want), at+160)])
}

func TestGoldens(t *testing.T) {
	all := records(t)
	if len(all) < 90 {
		t.Fatalf("only %d cases", len(all))
	}
	for _, r := range all {
		t.Run(r.Name, func(t *testing.T) {
			f := newFake(t, r)
			pl := New(f, optionsOf(r))
			for i, s := range r.Steps {
				f.cond = s.Conditionals
				switch s.Kind {
				case "enqueue":
					// The later ones are [toc]'s own, which TOC() runs.
					if i == 0 {
						pl.Enqueue()
					}
				case "content":
					diff(t, "the_content", pl.TheContent(s.In), s.Out)
				case "shortcode":
					a := attsOf(s.Atts)
					var got string
					switch s.Tag {
					case "toc":
						got = pl.TOC(a)
					case "no_toc":
						got = pl.NoTOC()
					case "sitemap":
						got = pl.Sitemap()
					case "sitemap_pages":
						got = pl.SitemapPages(a)
					case "sitemap_categories":
						got = pl.SitemapCategories(a)
					case "sitemap_posts":
						got = pl.SitemapPosts(a)
					}
					// PHP's single byte of a longer letter is recorded
					// as the replacement character.
					diff(t, s.Tag, got, s.Out)
				}
			}
			if w := r.Widget; w != nil {
				f.cond = w.Conditionals
				object := func(raw json.RawMessage) *Map {
					if m, ok := DecodeJSON(string(raw)).(*Map); ok {
						return m
					}
					return NewMap()
				}
				diff(t, "widget", pl.Widget(object(w.Args), object(w.Instance)), w.Out)
			}
			for kind, want := range r.Assets {
				got := f.assets[kind]
				if got == nil || want == nil {
					if got != nil || want != nil {
						t.Errorf("%s: got %v want %v", kind, got, want)
					}
					continue
				}
				g, w := *got, *want
				diff(t, kind+" data", g.Data, w.Data)
				diff(t, kind+" after", g.After, w.After)
				if g.Src != w.Src || g.Ver != w.Ver || g.Footer != w.Footer || g.Queued != w.Queued || strings.Join(g.Deps, ",") != strings.Join(w.Deps, ",") {
					t.Errorf("%s: got %+v want %+v", kind, g, w)
				}
			}
		})
	}
}

// Each recorded save of TocSettings::saveSettings() over the stored option.
func TestSettingsGoldens(t *testing.T) {
	n := 0
	lines(t, "../tests/golden/settings.jsonl.gz", func(line []byte) {
		n++
		m := DecodeJSON(string(line)).(*Map)
		get := func(k string) any { v, _ := m.Get(k); return v }
		stored := NewOptions("")
		if get("stored") != nil {
			stored = NewOptions(EncodeJSON(get("stored")))
		}
		diff(t, Str(get("name")), EncodeJSON(Sanitize(get("body"), stored)), EncodeJSON(get("saved")))
	})
	if n < 5 {
		t.Fatalf("only %d saves", n)
	}
}
