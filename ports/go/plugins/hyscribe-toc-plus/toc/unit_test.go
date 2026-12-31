// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"encoding/json"
	"strings"
	"testing"
)

// site is a small host for the branches the recorded pages do not reach.
type site struct {
	is         map[string]bool
	id         int64
	queried    int64
	posts      map[int64]Post
	published  map[string][]Post
	categories []Term
	taxonomy   string
	protected  bool
	uri, rest  string
}

func (s *site) Is(tag string) bool                                    { return s.is[tag] }
func (s *site) TheID() int64                                          { return s.id }
func (s *site) QueriedID() int64                                      { return s.queried }
func (s *site) Post(id int64) (Post, bool)                            { p, ok := s.posts[id]; return p, ok }
func (s *site) Protected(Post) bool                                   { return s.protected }
func (s *site) Permalink(int64) string                                { return "" }
func (s *site) EscURL(u string) string                                { return u }
func (s *site) KsesPost(h string) string                              { return h }
func (s *site) Server(string) string                                  { return s.uri }
func (s *site) HomeURL() string                                       { return "http://example.test/blog/" }
func (s *site) RestPath() string                                      { return s.rest }
func (s *site) PageForPosts() int64                                   { return 0 }
func (s *site) Published(t, _ string, _ any) []Post                   { return s.published[t] }
func (s *site) Categories() []Term                                    { return s.categories }
func (s *site) TermLink(int64) string                                 { return "" }
func (s *site) QueriedTaxonomy() string                               { return s.taxonomy }
func (s *site) RegisterScript(string, string, []string, string, bool) {}
func (s *site) DeregisterScript(string)                               {}
func (s *site) RegisterStyle(string, string, string)                  {}
func (s *site) Enqueue(bool, string)                                  {}
func (s *site) InlineStyle(string, string)                            {}
func (s *site) Localize(string, string, *Map)                         {}
func (s *site) Term(id int64) (Term, bool) {
	for _, c := range s.categories {
		if c.ID == id {
			return c, true
		}
	}
	return Term{}, false
}

const three = "<h2>A</h2><h2>B</h2><h2>C</h2>"

func eligible(s *site, options string) bool {
	return New(s, NewOptions(options)).IsEligible(false)
}

func TestEligibility(t *testing.T) {
	s := &site{id: 1, posts: map[int64]Post{1: {ID: 1, Type: "post", Content: three}}, rest: "/blog/wp-json/"}
	for _, c := range []struct {
		uri, options string
		feed, want   bool
	}{
		{uri: "/blog/a/", want: true},
		{uri: "/blog/wp-json/wp/v2/posts/1", want: false},
		{uri: "/blog/?rest_route=/wp/v2/posts", want: false},
		{uri: "/blog/?rest_route=/wp/v2/posts", options: `{"rest_toc_output":true}`, want: true},
		{uri: "/blog/a/", feed: true, want: false},
		{uri: "/blog/wiki/x", options: `{"restrict_path":"/wiki/"}`, want: true},
		{uri: "/blog/a/", options: `{"restrict_path":"/wiki/"}`, want: false},
	} {
		s.uri, s.is = c.uri, map[string]bool{"is_feed": c.feed}
		if got := eligible(s, c.options); got != c.want {
			t.Errorf("%s %s: eligible = %v", c.uri, c.options, got)
		}
	}
	s.id = 0
	if eligible(s, "") || New(s, NewOptions("")).currentTitle() != "" {
		t.Error("no global post is eligible or titled")
	}
	if got := New(s, NewOptions("")).Widget(NewMap(), NewMap()); got != "" {
		t.Errorf("widget with no post: %q", got)
	}
}

func TestTitles(t *testing.T) {
	s := &site{}
	p := New(s, NewOptions(""))
	if got := p.Title(Post{Title: "T", Status: "private"}); got != "Private: T" {
		t.Error(got)
	}
	s.protected = true
	if got := p.Title(Post{Title: "T"}); got != "Protected: T" {
		t.Error(got)
	}
	s.id, s.posts = 1, map[int64]Post{1: {ID: 1, Type: "post", Content: three}}
	if got := p.Widget(NewMap(), NewMap()); got != "" {
		t.Errorf("a password post's headings: %q", got)
	}
}

func TestContentEdges(t *testing.T) {
	if got := findReplace([]string{"éé"}, []string{"<x>"}, "abcd"); got != "<x>cd" {
		t.Error(got)
	}
	if got := byFirstParagraph("<p>a", "T", true); got != "<p>aT" {
		t.Error(got)
	}
	s := &site{id: 1, posts: map[int64]Post{1: {ID: 1, Type: "post"}}}
	p := New(s, NewOptions(""))
	if got := p.TheContent("<p>a</p><!--TOC-->"); got != "<p>a</p><!--TOC-->" {
		t.Errorf("no headings leaves the content: %q", got)
	}
	if got := p.TheContent("<h2>\xff</h2>"); got != "<h2>\xff</h2>" {
		t.Errorf("invalid UTF-8 has no headings: %q", got)
	}
	if find, _, _ := p.ExtractHeadings("<h9>x</h9> <h2 <h2>a</h2> <h2"); len(find) != 0 {
		t.Errorf("unexpected %q", find)
	}
	if got := New(s, NewOptions(`{"start":0,"heading_levels":[6]}`)); true {
		if _, _, items := got.ExtractHeadings(three); items != "" {
			t.Errorf("items of no wanted heading: %q", items)
		}
	}
	for n, want := range map[int64]string{0: "0", 4000: "4000", 1994: "MCMXCIV"} {
		if got := roman(n); got != want {
			t.Errorf("roman(%d) = %s", n, got)
		}
	}
	if formatNumber(28, "upper-alpha") != "AB" || formatNumber(3, "none") != "3" {
		t.Error("format_number")
	}
}

func TestSitemapEdges(t *testing.T) {
	pages := []Post{{ID: 10, Type: "doc", Title: "Root"}, {ID: 11, Type: "doc", Title: "Child", Parent: 10}}
	posts := map[int64]Post{10: pages[0], 11: pages[1], 12: {ID: 12, Type: "doc", Parent: 99}}
	s := &site{posts: posts, published: map[string][]Post{"doc": pages}, queried: 11, is: map[string]bool{"is_singular": true}}
	p := New(s, NewOptions(""))
	got := p.SitemapPages(Atts{"post_type": "doc", "child_of": "x"})
	for _, want := range []string{"current_page_ancestor", "current_page_item", "current_page_parent"} {
		if !strings.Contains(got, want) {
			t.Errorf("%s not in %s", want, got)
		}
	}
	s.queried = 12
	if got := p.currentPage(); got != 12 {
		t.Error(got)
	}
	if got := p.ancestors(posts[12]); len(got) != 1 {
		t.Error(got)
	}
	s.published["flat"] = []Post{{ID: 20, Type: "flat"}}
	if got := p.ListPages("flat", nil, nil, 0); got != "" {
		t.Errorf("a type with no child is not hierarchical: %q", got)
	}
	if got := p.postType(Atts{"post_type": "nothing"}, "page"); got != "page" {
		t.Error(got)
	}
	if got := p.ListPages("page", nil, nil, 0); got != "" {
		t.Errorf("no pages: %q", got)
	}
	var out []int64
	walk([]node{{2, 1}, {3, 1}, {4, 2}}, func(i, _ int) { out = append(out, int64(i)) }, func(int) {}, func(int) {}, func() {})
	walk(nil, nil, nil, nil, nil)
	if len(out) != 3 {
		t.Error(out)
	}
	// An untitled post takes no letter and opens no section.
	s.published["post"] = []Post{{ID: 30, Type: "post"}}
	if got := p.SitemapPosts(Atts{}); strings.Contains(got, "toc_sitemap_posts_letter") {
		t.Error(got)
	}
	s.published["post"] = nil
	if got := p.SitemapPosts(Atts{}); got != "" {
		t.Error(got)
	}
}

func TestCurrentCategory(t *testing.T) {
	s := &site{
		categories: []Term{{ID: 1, Name: "A"}, {ID: 2, Name: "B", Parent: 1}, {ID: 3, Name: "C", Parent: 2}},
		queried:    3, taxonomy: "category", is: map[string]bool{"is_category": true},
	}
	got := New(s, NewOptions("")).ListCategories(nil)
	for _, want := range []string{
		`cat-item-1 current-cat-ancestor"`, `cat-item-2 current-cat-parent current-cat-ancestor"`,
		`cat-item-3 current-cat"><a aria-current="page">C</a>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("%s not in %s", want, got)
		}
	}
	s.categories = s.categories[2:]
	if got := New(s, NewOptions("")).ListCategories(nil); !strings.Contains(got, "current-cat") {
		t.Error(got)
	}
}

func TestSettingsPage(t *testing.T) {
	o := NewOptions(`{"heading_text":"<\"Mine\">","start":12,"width":"200px","theme":100,"auto_insert_post_types":["page","book"],"exclude_css":true}`)
	html := Page(o, `<input type="hidden" name="option_page" value="toc-options">`, "http://x/hs-admin/options.php")
	for _, want := range []string{
		`action="http://x/hs-admin/options.php"`, `name="option_page"`,
		`name="toc-options[heading_text]" value="&lt;&quot;Mine&quot;&gt;"`,
		`<option value="12" selected="selected">12</option>`, `<option value="200px" selected="selected">200px</option>`,
		`<option value="100" selected="selected">Custom</option>`,
		`name="toc-options[auto_insert_post_types][]" value="book" checked="checked"`,
		`name="toc-options[auto_insert_post_types][]" value="post">`,
		`name="toc-options[exclude_css]" value="1" checked="checked"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	// Every option the save reads has a field.
	for _, key := range Defaults().Keys() {
		if !strings.Contains(html, `name="`+OptionName+"["+key+"]") {
			t.Errorf("no field for %s", key)
		}
	}
	if got := Sanitize("", o); got.Len() != Defaults().Len() {
		t.Error("a post that is not an array")
	}
}

func TestPHPValues(t *testing.T) {
	for _, c := range []struct {
		v     any
		str   string
		n     int64
		truth bool
	}{
		{nil, "", 0, false}, {true, "1", 1, true}, {false, "", 0, false}, {float64(3), "3", 3, true},
		{2.5, "2.5", 2, true}, {1e20, "1.0E+20", 0, true}, {int64(-4), "-4", -4, true}, {7, "7", 7, true},
		{json.Number("275.0"), "275", 275, true}, {"1e999", "1e999", 0, true}, {"x", "x", 0, true},
		{[]any{}, "Array", 0, false}, {struct{}{}, "Array", 1, true},
	} {
		if got := Str(c.v); got != c.str {
			t.Errorf("Str(%#v) = %q", c.v, got)
		}
		if f, ok := c.v.(float64); !ok || f < 1e19 {
			if got := Int(c.v); got != c.n {
				t.Errorf("Int(%#v) = %d", c.v, got)
			}
		}
		if got := Truthy(c.v); got != c.truth {
			t.Errorf("Truthy(%#v) = %v", c.v, got)
		}
	}
	for _, v := range []any{nil, false, true, 2.5, int64(2), 2, "1e+2", "-.5"} {
		if _, ok := number(v); !ok {
			t.Errorf("number(%#v)", v)
		}
	}
	var none *Map
	if _, ok := none.Get("x"); ok || DecodeJSON(`1 2`) != nil || DecodeJSON(`{"a":}`) != nil || DecodeJSON(`[1,`) != nil || DecodeJSON(`{1:2}`) != nil {
		t.Error("broken input decoded")
	}
	m := NewMap()
	m.Set("1", "a")
	for want, v := range map[string]any{
		"7": 7, "8": int64(8), "2.5": 2.5, "3.0": float64(3), "null": struct{}{},
		`"\b\f\u0001\ud83d\ude00?"`: "\b\f\x01\U0001F600\xff", `{"1":"a"}`: m,
	} {
		if got := EncodeJSON(v); got != want {
			t.Errorf("EncodeJSON(%#v) = %s, want %s", v, got, want)
		}
	}
	if !InArray("a", []any{"a"}) || InArray(true, []any{"1"}) || !InArray(true, []any{true}) {
		t.Error("in_array")
	}
}
