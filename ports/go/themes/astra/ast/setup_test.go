// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import (
	"strings"
	"testing"
)

func TestThemeSetup(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	themeSetup()
	// No error from the host.
	if Err() != nil {
		t.Fatalf("themeSetup error: %v", Err())
	}
}

func TestWidgetsInit(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	widgetsInit()
	if Err() != nil {
		t.Fatalf("widgetsInit error: %v", Err())
	}
}

func TestEnqueueScripts(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	enqueueScripts()
	if Err() != nil {
		t.Fatalf("enqueueScripts error: %v", Err())
	}
}

func TestEnqueueScriptsWithComments(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_singular"] = true
	h.conditionals["comments_open"] = true
	h.options["thread_comments"] = B(true)
	Bind(h)
	enqueueScripts()
	if Err() != nil {
		t.Fatalf("enqueueScripts with comments error: %v", Err())
	}
}

func TestRenderHeader(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out, err := Render("header.php")
	if err != nil {
		t.Fatalf("Render header: %v", err)
	}
	checks := []string{
		"<!DOCTYPE html>",
		"<html ",
		"<head>",
		"<meta charset=",
		"viewport",
		"<body ",
		"skip-link",
		"hfeed site",
	}
	for _, c := range checks {
		if !strings.Contains(out, c) {
			t.Errorf("header missing %q", c)
		}
	}
}

func TestRenderFooter(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out, err := Render("footer.php")
	if err != nil {
		t.Fatalf("Render footer: %v", err)
	}
	if !strings.Contains(out, "ast-container") {
		t.Error("footer missing ast-container")
	}
	if !strings.Contains(out, "</body>") {
		t.Error("footer missing </body>")
	}
	if !strings.Contains(out, "</html>") {
		t.Error("footer missing </html>")
	}
}

func TestRenderSidebar(t *testing.T) {
	h := newFakeHost()
	h.sidebars["sidebar-1"] = true
	Bind(h)
	out, err := Render("sidebar.php")
	if err != nil {
		t.Fatalf("Render sidebar: %v", err)
	}
	if !strings.Contains(out, "secondary") {
		t.Error("sidebar missing secondary id")
	}
	if !strings.Contains(out, "sidebar-main") {
		t.Error("sidebar missing sidebar-main class")
	}
}

func TestRenderSearchform(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out, err := Render("searchform.php")
	if err != nil {
		t.Fatalf("Render searchform: %v", err)
	}
	if !strings.Contains(out, "search-form") {
		t.Error("searchform missing search-form class")
	}
	if !strings.Contains(out, `name="s"`) {
		t.Error("searchform missing search input name")
	}
}

func TestRenderContent404(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out, err := Render("template-parts/content-404.php")
	if err != nil {
		t.Fatalf("Render 404: %v", err)
	}
	if !strings.Contains(out, "error-404") {
		t.Error("404 missing error-404 class")
	}
	if !strings.Contains(out, "page-title") {
		t.Error("404 missing page-title")
	}
}

func TestRenderContentNone(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out, err := Render("template-parts/content-none.php")
	if err != nil {
		t.Fatalf("Render none: %v", err)
	}
	if !strings.Contains(out, "no-results") {
		t.Error("none missing no-results class")
	}
}

func TestRenderContentNoneSearch(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_search"] = true
	Bind(h)
	out, err := Render("template-parts/content-none.php")
	if err != nil {
		t.Fatalf("Render none search: %v", err)
	}
	if !strings.Contains(out, "nothing matched") {
		t.Error("search none missing message")
	}
}

func TestRenderContentBlog(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{{id: 1, title: "Hello", typ: "post"}}
	Bind(h)
	out, err := Render("template-parts/content-blog.php")
	if err != nil {
		t.Fatalf("Render blog: %v", err)
	}
	if !strings.Contains(out, "article") {
		t.Error("blog missing article tag")
	}
}

func TestRenderHeaderMainLayout(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out, err := Render("template-parts/header/header-main-layout.php")
	if err != nil {
		t.Fatalf("Render header layout: %v", err)
	}
	if !strings.Contains(out, "main-header-bar-wrap") {
		t.Error("header layout missing main-header-bar-wrap")
	}
	if !strings.Contains(out, "main-header-container") {
		t.Error("header layout missing main-header-container")
	}
}

func TestRenderFooterSmlLayout(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out, err := Render("template-parts/footer/footer-sml-layout.php")
	if err != nil {
		t.Fatalf("Render footer sml: %v", err)
	}
	if !strings.Contains(out, "ast-small-footer") {
		t.Error("footer sml missing ast-small-footer")
	}
}

func TestRenderFooterSmlWithSections(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map(
		"footer-sml-layout", "footer-sml-layout-1",
		"footer-sml-section-1", "Copyright Test",
		"footer-sml-section-2", "Powered by Astra",
	)
	Bind(h)
	out, err := Render("template-parts/footer/footer-sml-layout.php")
	if err != nil {
		t.Fatalf("Render footer sml sections: %v", err)
	}
	if !strings.Contains(out, "Copyright Test") {
		t.Error("footer section-1 content missing")
	}
	if !strings.Contains(out, "Powered by Astra") {
		t.Error("footer section-2 content missing")
	}
}

func TestRenderBlogLayout(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{{id: 1, title: "Test", typ: "post"}}
	Bind(h)
	out, err := Render("template-parts/blog/blog-layout.php")
	if err != nil {
		t.Fatalf("Render blog layout: %v", err)
	}
	if !strings.Contains(out, "blog-layout-1") {
		t.Error("blog layout missing class")
	}
	if !strings.Contains(out, "post-content") {
		t.Error("blog layout missing post-content")
	}
}

func TestRender404Layout(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out, err := Render("template-parts/404/404-layout.php")
	if err != nil {
		t.Fatalf("Render 404 layout: %v", err)
	}
	if !strings.Contains(out, "ast-404-layout-1") {
		t.Error("404 layout missing class")
	}
	if !strings.Contains(out, "page-sub-title") {
		t.Error("404 layout missing subtitle")
	}
}

func TestRenderScrollToTopDisabled(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out, err := Render("template-parts/scroll-to-top.php")
	if err != nil {
		t.Fatalf("Render scroll-to-top: %v", err)
	}
	if out != "" {
		t.Error("scroll-to-top should be empty when disabled")
	}
}

func TestRenderScrollToTopEnabled(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("scroll-to-top-enable", true)
	Bind(h)
	out, err := Render("template-parts/scroll-to-top.php")
	if err != nil {
		t.Fatalf("Render scroll-to-top: %v", err)
	}
	if !strings.Contains(out, "ast-scroll-top") {
		t.Error("scroll-to-top missing id")
	}
}

func TestLoopMarkupWithPosts(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{
		{id: 1, title: "First", typ: "post"},
		{id: 2, title: "Second", typ: "post"},
	}
	Bind(h)
	out := capture(loopMarkup)
	// With fakeHost.Do returning "" for all hooks, the loop fires
	// HavePosts/ThePost correctly but produces no visible output
	// since template_parts_content hooks are no-ops. Verify no crash.
	_ = out
	// Verify posts were consumed.
	if h.postIndex != 2 {
		t.Errorf("loop should consume 2 posts, consumed %d", h.postIndex)
	}
}

func TestLoopMarkupEmpty(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(loopMarkup)
	// Even with no posts, the loop fires content_top/bottom hooks and
	// the none handler; with fakeHost.Do returning "", just ensure no crash.
	_ = out
}

func TestLoopMarkupPage(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{{id: 1, title: "My Page", typ: "page"}}
	Bind(h)
	out := capture(loopMarkupPage)
	_ = out // With fakeHost.Do, hooks are no-ops; ensure no crash.
}

func TestTemplatePartCallbacks(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	// Test individual callbacks don't crash.
	templatePartsContentTop()
	templatePartsContentBottom()
	templatePartWrapOpen()
	out := capture(templatePartWrapClose)
	if !strings.Contains(out, "ast-content-wrap") {
		t.Error("wrap close missing class")
	}
}

func TestBlogCallbacks(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{{id: 1, title: "Test", typ: "post"}}
	Bind(h)
	// Featured item with no thumbnail.
	out := capture(blogPostGetFeaturedItem)
	if out != "" {
		t.Error("featured item without thumbnail should be empty")
	}
	// Featured item with thumbnail.
	h.conditionals["has_post_thumbnail"] = true
	Bind(h)
	out = capture(blogPostGetFeaturedItem)
	if !strings.Contains(out, "post-thumb") {
		t.Error("featured item missing post-thumb")
	}
}

func TestCustomExcerptLength(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	// Default: returns input.
	if customExcerptLength(55) != 55 {
		t.Error("default excerpt length should pass through")
	}
	// Custom.
	h.options["astra-settings"] = Map("blog-excerpt-count", 20)
	Bind(h)
	if customExcerptLength(55) != 20 {
		t.Error("custom excerpt should return 20")
	}
}

func TestPingbackHeader(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_singular"] = true
	h.conditionals["pings_open"] = true
	Bind(h)
	out := capture(pingbackHeader)
	if !strings.Contains(out, "pingback") {
		t.Error("missing pingback link")
	}
}

func TestPingbackHeaderNonSingular(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(pingbackHeader)
	if out != "" {
		t.Error("non-singular should not print pingback")
	}
}

func TestMastheadToggleButtons(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(mastheadToggleButtonsPrimary)
	if !strings.Contains(out, "menu-toggle") {
		t.Error("toggle buttons missing menu-toggle class")
	}
	if !strings.Contains(out, "Main Menu") {
		t.Error("toggle buttons missing Main Menu label")
	}
}

func TestHeaderCustomItemOutsideMenu(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	// Default: none, should produce nothing.
	out := capture(headerCustomItemOutsideMenu)
	if out != "" {
		t.Error("default header custom item should be empty")
	}
}

func TestHeaderCustomItemSearch(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map(
		"header-main-rt-section", "search",
		"header-display-outside-menu", true,
	)
	Bind(h)
	out := capture(headerCustomItemOutsideMenu)
	if !strings.Contains(out, "ast-search-icon") {
		t.Error("search header item missing search icon class")
	}
}

func TestAstraGetPostMeta(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	meta := List("author", "date", "category")
	out := astraGetPostMeta(meta, "/")
	if !strings.Contains(out, "posted-by") {
		t.Error("post meta missing author")
	}
	if !strings.Contains(out, "posted-on") {
		t.Error("post meta missing date")
	}
}

func TestAstraSchemaBody(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(astraSchemaBody)
	if !strings.Contains(out, "WebPage") {
		t.Error("schema body missing WebPage")
	}
}

func TestAstraSchemaBodyBlog(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_home"] = true
	Bind(h)
	out := capture(astraSchemaBody)
	if !strings.Contains(out, "Blog") {
		t.Error("schema body should be Blog for home")
	}
}

func TestAllHookCallbacks(t *testing.T) {
	// Call every registered hook callback to cover the init() registrations.
	h := newFakeHost()
	h.posts = []fakePost{{id: 1, title: "Test", typ: "post"}}
	Bind(h)
	for i, hook := range Hooks {
		site.err = nil
		var args []V
		if hook.Accepted > 0 {
			args = make([]V, hook.Accepted)
			for j := range args {
				if hook.Filter && j == 0 {
					args[j] = NewArray()
				} else {
					args[j] = S("")
				}
			}
		}
		hook.Fn(args)
		// Just verify no panic.
		_ = i
	}
}

func TestTemplatePartsCommentsPage(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_page"] = true
	h.conditionals["comments_open"] = true
	Bind(h)
	out := capture(templatePartsComments)
	_ = out
}

func TestTemplatePartsNoneNon404(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(templatePartsNone)
	// Not 404, so should render content-none.
	_ = out
}

func TestTemplatePartsDefaultNonSingleNonSearch(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(templatePartsDefault)
	// Not single or search, so should render blog template.
	_ = out
}

func TestAstraSchemaBodySearch(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_search"] = true
	Bind(h)
	out := capture(astraSchemaBody)
	if !strings.Contains(out, "SearchResultsPage") {
		t.Error("schema body should be SearchResultsPage")
	}
}
