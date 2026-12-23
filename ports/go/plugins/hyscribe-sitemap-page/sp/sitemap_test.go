// SPDX-License-Identifier: AGPL-3.0-or-later

package sp

import (
	"strings"
	"testing"
)

type fakeWp struct {
	options    map[string]string
	pages      string
	categories []Category
	posts      map[int][]Post
	archives   string
	authors    string
	tags       []Tag
	cpts       []PostTypeInfo
	taxes      []TaxonomyInfo
	terms      map[string][]Term
	titles     map[int]string
	links      map[int]string
	catLinks   map[int]string
	tagLinks   map[int]string
	termLinks  map[int]string
	times      map[int]map[string]string
	postCats   map[int]string
}

func newFakeWp() *fakeWp {
	return &fakeWp{
		options:   map[string]string{},
		posts:     map[int][]Post{},
		titles:    map[int]string{},
		links:     map[int]string{},
		catLinks:  map[int]string{},
		tagLinks:  map[int]string{},
		termLinks: map[int]string{},
		times:     map[int]map[string]string{},
		postCats:  map[int]string{},
		terms:     map[string][]Term{},
	}
}

func (f *fakeWp) ListPages(exclude, sort string, privateOnly bool) string { return f.pages }
func (f *fakeWp) GetCategories(orderby string) []Category                 { return f.categories }
func (f *fakeWp) GetPostsByCategory(catID int, exclude, sort, order string) []Post {
	return f.posts[catID]
}
func (f *fakeWp) GetPermalink(postID int) string        { return f.links[postID] }
func (f *fakeWp) GetTitle(postID int) string             { return f.titles[postID] }
func (f *fakeWp) GetTime(format string, postID int) string {
	if m, ok := f.times[postID]; ok {
		return m[format]
	}
	return ""
}
func (f *fakeWp) GetPostCategory(postID int) string      { return f.postCats[postID] }
func (f *fakeWp) GetCategoryLink(catID int) string        { return f.catLinks[catID] }
func (f *fakeWp) GetArchives() string                     { return f.archives }
func (f *fakeWp) GetAuthors(sort string) string           { return f.authors }
func (f *fakeWp) GetTags() []Tag                          { return f.tags }
func (f *fakeWp) GetTagLink(tagID int) string             { return f.tagLinks[tagID] }
func (f *fakeWp) GetCustomPostTypes() []PostTypeInfo      { return f.cpts }
func (f *fakeWp) GetPostsByType(postType, exclude, sort string) []Post {
	return f.posts[-1]
}
func (f *fakeWp) GetCustomTaxonomies() []TaxonomyInfo { return f.taxes }
func (f *fakeWp) GetTerms(taxonomy string) []Term     { return f.terms[taxonomy] }
func (f *fakeWp) GetTermLink(termID int, taxonomy string) string {
	return f.termLinks[termID]
}
func (f *fakeWp) GetOption(name string) string { return f.options[name] }

func TestSitemapPagesOnly(t *testing.T) {
	wp := newFakeWp()
	wp.pages = `<li><a href="/about/">About</a></li>`
	s := DefaultSettings()
	atts := ParseShortcodeAtts(map[string]string{"only": "page"})
	html := GenerateSitemap(wp, &s, atts)
	if !strings.Contains(html, "wsp-pages-title") {
		t.Error("missing pages title")
	}
	if !strings.Contains(html, "About") {
		t.Error("missing page content")
	}
	if !strings.Contains(html, "wsp-container") {
		t.Error("missing container wrapper")
	}
}

func TestSitemapPostsOnly(t *testing.T) {
	wp := newFakeWp()
	wp.categories = []Category{{CatID: 1, Name: "News", Parent: 0}}
	wp.posts[1] = []Post{{ID: 10, Title: "Hello World"}}
	wp.catLinks[1] = "/category/news/"
	wp.links[10] = "/hello-world/"
	wp.titles[10] = "Hello World"
	s := DefaultSettings()
	atts := ParseShortcodeAtts(map[string]string{"only": "post"})
	html := GenerateSitemap(wp, &s, atts)
	if !strings.Contains(html, "wsp-posts-title") {
		t.Error("missing posts title")
	}
	if !strings.Contains(html, "Hello World") {
		t.Error("missing post content")
	}
	if !strings.Contains(html, "Category:") {
		t.Error("missing category wording")
	}
}

func TestSitemapCategoriesOnly(t *testing.T) {
	wp := newFakeWp()
	wp.categories = []Category{
		{CatID: 1, Name: "Tech", Parent: 0},
		{CatID: 2, Name: "Life", Parent: 0},
	}
	wp.catLinks[1] = "/category/tech/"
	wp.catLinks[2] = "/category/life/"
	s := DefaultSettings()
	atts := ParseShortcodeAtts(map[string]string{"only": "category"})
	html := GenerateSitemap(wp, &s, atts)
	if !strings.Contains(html, "wsp-categories-title") {
		t.Error("missing categories title")
	}
	if !strings.Contains(html, "Tech") || !strings.Contains(html, "Life") {
		t.Error("missing categories")
	}
}

func TestSitemapTagsOnly(t *testing.T) {
	wp := newFakeWp()
	wp.tags = []Tag{{TermID: 1, Name: "golang"}, {TermID: 2, Name: "wasm"}}
	wp.tagLinks[1] = "/tag/golang/"
	wp.tagLinks[2] = "/tag/wasm/"
	s := DefaultSettings()
	atts := ParseShortcodeAtts(map[string]string{"only": "tag"})
	html := GenerateSitemap(wp, &s, atts)
	if !strings.Contains(html, "wsp-tags-title") {
		t.Error("missing tags title")
	}
	if !strings.Contains(html, "golang") || !strings.Contains(html, "wasm") {
		t.Error("missing tags")
	}
}

func TestSitemapArchivesOnly(t *testing.T) {
	wp := newFakeWp()
	wp.archives = `<li><a href="/2024/01/">January 2024</a></li>`
	s := DefaultSettings()
	atts := ParseShortcodeAtts(map[string]string{"only": "archive"})
	html := GenerateSitemap(wp, &s, atts)
	if !strings.Contains(html, "wsp-archives-title") {
		t.Error("missing archives title")
	}
	if !strings.Contains(html, "January 2024") {
		t.Error("missing archive content")
	}
}

func TestSitemapAuthorsOnly(t *testing.T) {
	wp := newFakeWp()
	wp.authors = `<li><a href="/author/admin/">Admin</a></li>`
	s := DefaultSettings()
	atts := ParseShortcodeAtts(map[string]string{"only": "author"})
	html := GenerateSitemap(wp, &s, atts)
	if !strings.Contains(html, "wsp-authors-title") {
		t.Error("missing authors title")
	}
}

func TestSitemapNoTitle(t *testing.T) {
	wp := newFakeWp()
	wp.pages = `<li>Page</li>`
	s := DefaultSettings()
	atts := ParseShortcodeAtts(map[string]string{"only": "page", "display_title": "false"})
	html := GenerateSitemap(wp, &s, atts)
	if strings.Contains(html, "wsp-pages-title") {
		t.Error("title should be hidden")
	}
}

func TestSitemapNofollow(t *testing.T) {
	wp := newFakeWp()
	wp.pages = `<li><a href="/about/">About</a></li>`
	s := DefaultSettings()
	s.AddNofollow = true
	atts := ParseShortcodeAtts(map[string]string{"only": "page"})
	html := GenerateSitemap(wp, &s, atts)
	if !strings.Contains(html, `rel="nofollow"`) {
		t.Error("missing nofollow")
	}
}

func TestSitemapCopyright(t *testing.T) {
	wp := newFakeWp()
	wp.pages = `<li>Page</li>`
	s := DefaultSettings()
	s.DisplayCopyright = true
	atts := ParseShortcodeAtts(map[string]string{"only": "page"})
	html := GenerateSitemap(wp, &s, atts)
	if !strings.Contains(html, "Powered by") {
		t.Error("missing copyright")
	}
}

func TestSitemapFullExcludes(t *testing.T) {
	wp := newFakeWp()
	wp.pages = `<li>Page</li>`
	wp.archives = `<li>Archive</li>`
	wp.authors = `<li>Author</li>`
	s := DefaultSettings()
	s.ExcludeCPTPage = true
	s.ExcludeCPTArchive = true
	s.ExcludeCPTAuthor = true
	atts := ParseShortcodeAtts(map[string]string{})
	html := GenerateSitemap(wp, &s, atts)
	if strings.Contains(html, "wsp-pages-title") {
		t.Error("pages should be excluded")
	}
	if strings.Contains(html, "wsp-archives-title") {
		t.Error("archives should be excluded")
	}
	if strings.Contains(html, "wsp-authors-title") {
		t.Error("authors should be excluded")
	}
}

func TestSitemapHierarchicalCategories(t *testing.T) {
	wp := newFakeWp()
	wp.categories = []Category{
		{CatID: 1, Name: "Parent", Parent: 0},
		{CatID: 2, Name: "Child", Parent: 1},
	}
	wp.catLinks[1] = "/category/parent/"
	wp.catLinks[2] = "/category/child/"
	wp.posts[1] = []Post{{ID: 10, Title: "Post A"}}
	wp.posts[2] = []Post{{ID: 11, Title: "Post B"}}
	wp.links[10] = "/post-a/"
	wp.links[11] = "/post-b/"
	wp.titles[10] = "Post A"
	wp.titles[11] = "Post B"
	s := DefaultSettings()
	atts := ParseShortcodeAtts(map[string]string{"only": "post"})
	html := GenerateSitemap(wp, &s, atts)
	if !strings.Contains(html, "Parent") || !strings.Contains(html, "Child") {
		t.Error("missing hierarchical categories")
	}
	if !strings.Contains(html, "Post A") || !strings.Contains(html, "Post B") {
		t.Error("missing posts")
	}
}

func TestSitemapEmptyContent(t *testing.T) {
	wp := newFakeWp()
	s := DefaultSettings()
	atts := ParseShortcodeAtts(map[string]string{"only": "page"})
	html := GenerateSitemap(wp, &s, atts)
	if !strings.Contains(html, "wsp-container") {
		t.Error("should still have container")
	}
	if strings.Contains(html, "wsp-pages-title") {
		t.Error("should not render empty sections")
	}
}

func TestSitemapNoCategoryWording(t *testing.T) {
	wp := newFakeWp()
	wp.categories = []Category{{CatID: 1, Name: "News", Parent: 0}}
	wp.posts[1] = []Post{{ID: 10, Title: "Post"}}
	wp.catLinks[1] = "/category/news/"
	wp.links[10] = "/post/"
	wp.titles[10] = "Post"
	s := DefaultSettings()
	atts := ParseShortcodeAtts(map[string]string{"only": "post", "display_category_title_wording": "false"})
	html := GenerateSitemap(wp, &s, atts)
	if strings.Contains(html, "Category:") {
		t.Error("category wording should be hidden")
	}
}
