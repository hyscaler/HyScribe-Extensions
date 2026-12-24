// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import (
	"strings"
	"testing"
)

func TestRenderIndex(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{{id: 1, title: "Hello", typ: "post"}}
	Bind(h)
	out, err := Render("index.php")
	if err != nil {
		t.Fatalf("Render index: %v", err)
	}
	if !strings.Contains(out, "<!DOCTYPE html>") {
		t.Error("index missing DOCTYPE")
	}
	if !strings.Contains(out, "</html>") {
		t.Error("index missing closing html")
	}
	if !strings.Contains(out, "primary") {
		t.Error("index missing primary div")
	}
}

func TestRenderSingle(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{{id: 1, title: "Single Post", typ: "post"}}
	h.conditionals["is_singular"] = true
	h.conditionals["is_single"] = true
	Bind(h)
	out, err := Render("single.php")
	if err != nil {
		t.Fatalf("Render single: %v", err)
	}
	if !strings.Contains(out, "<!DOCTYPE html>") {
		t.Error("single missing DOCTYPE")
	}
	if !strings.Contains(out, "primary") {
		t.Error("single missing primary div")
	}
}

func TestRenderPage(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{{id: 2, title: "About", typ: "page"}}
	h.conditionals["is_singular"] = true
	h.conditionals["is_page"] = true
	Bind(h)
	out, err := Render("page.php")
	if err != nil {
		t.Fatalf("Render page: %v", err)
	}
	if !strings.Contains(out, "<!DOCTYPE html>") {
		t.Error("page missing DOCTYPE")
	}
}

func TestRenderArchive(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{{id: 1, title: "Post", typ: "post"}}
	h.conditionals["is_archive"] = true
	Bind(h)
	out, err := Render("archive.php")
	if err != nil {
		t.Fatalf("Render archive: %v", err)
	}
	if !strings.Contains(out, "primary") {
		t.Error("archive missing primary")
	}
}

func TestRenderSearch(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_search"] = true
	Bind(h)
	out, err := Render("search.php")
	if err != nil {
		t.Fatalf("Render search: %v", err)
	}
	if !strings.Contains(out, "primary") {
		t.Error("search missing primary")
	}
}

func TestRender404Full(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_404"] = true
	Bind(h)
	out, err := Render("404.php")
	if err != nil {
		t.Fatalf("Render 404: %v", err)
	}
	if !strings.Contains(out, "primary") {
		t.Error("404 missing primary")
	}
}

func TestRenderIndexLeftSidebar(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("site-sidebar-layout", "left-sidebar")
	h.posts = []fakePost{{id: 1, title: "Post", typ: "post"}}
	h.sidebars["sidebar-1"] = true
	Bind(h)
	out, err := Render("index.php")
	if err != nil {
		t.Fatalf("Render index left: %v", err)
	}
	// Sidebar should appear before primary.
	sidebarPos := strings.Index(out, "secondary")
	primaryPos := strings.Index(out, "primary")
	if sidebarPos < 0 || primaryPos < 0 {
		t.Error("missing sidebar or primary")
	}
	if sidebarPos > primaryPos {
		t.Error("left sidebar should appear before primary")
	}
}

func TestRenderIndexRightSidebar(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("site-sidebar-layout", "right-sidebar")
	h.posts = []fakePost{{id: 1, title: "Post", typ: "post"}}
	h.sidebars["sidebar-1"] = true
	Bind(h)
	out, err := Render("index.php")
	if err != nil {
		t.Fatalf("Render index right: %v", err)
	}
	sidebarPos := strings.Index(out, "secondary")
	primaryPos := strings.Index(out, "primary")
	if sidebarPos < 0 || primaryPos < 0 {
		t.Error("missing sidebar or primary")
	}
	if sidebarPos < primaryPos {
		t.Error("right sidebar should appear after primary")
	}
}

func TestRenderContentSingle(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{{id: 1, title: "My Post", typ: "post"}}
	Bind(h)
	out, err := Render("template-parts/content-single.php")
	if err != nil {
		t.Fatalf("Render content-single: %v", err)
	}
	if !strings.Contains(out, "article") {
		t.Error("content-single missing article")
	}
}

func TestRenderContentPage(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{{id: 2, title: "My Page", typ: "page"}}
	Bind(h)
	out, err := Render("template-parts/content-page.php")
	if err != nil {
		t.Fatalf("Render content-page: %v", err)
	}
	if !strings.Contains(out, "article") {
		t.Error("content-page missing article")
	}
}

func TestRenderContent(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{{id: 1, title: "Generic", typ: "post"}}
	Bind(h)
	out, err := Render("template-parts/content.php")
	if err != nil {
		t.Fatalf("Render content: %v", err)
	}
	if !strings.Contains(out, "entry-header") {
		t.Error("content missing entry-header")
	}
	if !strings.Contains(out, "entry-content") {
		t.Error("content missing entry-content")
	}
}

func TestRenderComments(t *testing.T) {
	h := newFakeHost()
	h.conditionals["have_comments"] = true
	Bind(h)
	out, err := Render("comments.php")
	if err != nil {
		t.Fatalf("Render comments: %v", err)
	}
	if !strings.Contains(out, "comments-area") {
		t.Error("comments missing comments-area")
	}
}

func TestRenderCommentsDisabled(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("enable-comments-area", false)
	Bind(h)
	out, err := Render("comments.php")
	if err != nil {
		t.Fatalf("Render comments disabled: %v", err)
	}
	if out != "" {
		t.Error("comments should be empty when disabled")
	}
}

func TestRenderCommentsPasswordProtected(t *testing.T) {
	h := newFakeHost()
	h.conditionals["post_password_required"] = true
	Bind(h)
	out, err := Render("comments.php")
	if err != nil {
		t.Fatalf("Render comments password: %v", err)
	}
	if out != "" {
		t.Error("comments should be empty when password required")
	}
}

func TestRenderAdvancedFooter(t *testing.T) {
	h := newFakeHost()
	h.sidebars["advanced-footer-widget-1"] = true
	Bind(h)
	out, err := Render("template-parts/footer/advanced-footer/layout-4.php")
	if err != nil {
		t.Fatalf("Render advanced footer: %v", err)
	}
	if !strings.Contains(out, "footer-adv-layout-4") {
		t.Error("advanced footer missing layout class")
	}
	if !strings.Contains(out, "footer-adv-widget-1") {
		t.Error("advanced footer missing widget-1")
	}
}

func TestRenderAdvancedFooterEmpty(t *testing.T) {
	h := newFakeHost()
	// No active sidebars, not logged in.
	Bind(h)
	out, err := Render("template-parts/footer/advanced-footer/layout-4.php")
	if err != nil {
		t.Fatalf("Render advanced footer empty: %v", err)
	}
	if out != "" {
		t.Error("advanced footer should be empty when no widgets active")
	}
}

func TestTemplatePartsPost(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_single"] = true
	Bind(h)
	out := capture(templatePartsPost)
	// Should try to render content-single template part.
	_ = out
}

func TestTemplatePartsSearch(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_search"] = true
	Bind(h)
	out := capture(templatePartsSearch)
	_ = out
}

func TestTemplatePartsDefault(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(templatePartsDefault)
	_ = out
}

func TestTemplatePartsCommentsSingle(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_single"] = true
	h.conditionals["comments_open"] = true
	Bind(h)
	out := capture(templatePartsComments)
	_ = out
}

func TestTemplatePartsNone(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(templatePartsNone)
	_ = out
}

func TestTemplateParts404(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_404"] = true
	Bind(h)
	out := capture(templateParts404)
	_ = out
}

func TestTemplatePartsPage(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(templatePartsPage)
	_ = out
}

func TestEntryContentCallbacks(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	entryContentSingleTemplate()
	entryContentSinglePageTemplate()
	entryContentBlogTemplate()
	entryContent404PageTemplate()
}

func TestFooterSmallFooterTemplate(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(footerSmallFooterTemplate)
	// Default layout is "footer-sml-layout-1", should produce output.
	if !strings.Contains(out, "ast-small-footer") {
		t.Error("footer small template missing")
	}
}

func TestFooterSmallDisabled(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("footer-sml-layout", "disabled")
	Bind(h)
	out := capture(footerSmallFooterTemplate)
	if out != "" {
		t.Error("disabled footer should be empty")
	}
}

func TestAdvancedFooterMarkup(t *testing.T) {
	h := newFakeHost()
	h.sidebars["advanced-footer-widget-1"] = true
	Bind(h)
	out := capture(advancedFooterMarkup)
	if !strings.Contains(out, "footer-adv") {
		t.Error("advanced footer markup missing")
	}
}

func TestMastheadPrimaryTemplate(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(mastheadPrimaryTemplate)
	_ = out // Calls templatePart which needs Part resolution.
}

func TestMastheadCustomPageMenuItems(t *testing.T) {
	args := Map("show_home", false)
	result := mastheadCustomPageMenuItems(args, NewArray())
	// Should return args unchanged.
	if result.Get("show_home").K == Null {
		t.Error("page menu args should pass through")
	}
}

func TestMastheadCustomNavMenuItems(t *testing.T) {
	result := mastheadCustomNavMenuItems("<li>item</li>", NewArray())
	if result != "<li>item</li>" {
		t.Errorf("nav menu items should pass through, got %q", result)
	}
}

func TestAstraPrimaryClass(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(astraPrimaryClass)
	if !strings.Contains(out, "content-area") {
		t.Error("primary class missing content-area")
	}
}

func TestAstraGetFooterWidget(t *testing.T) {
	h := newFakeHost()
	h.sidebars["test-widget"] = true
	Bind(h)
	out := capture(func() { astraGetFooterWidget("test-widget") })
	_ = out // dynamic_sidebar returns empty from fakeHost.
}

func TestAstraTheExcerpt(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(astraTheExcerpt)
	_ = out // Calls echo("the_excerpt").
}

func TestAstraTheExcerptFullContent(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("blog-post-content", "full-content")
	Bind(h)
	out := capture(astraTheExcerpt)
	_ = out // Calls echo("the_content").
}

func TestAstraPostLink(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(astraPostLink)
	if !strings.Contains(out, "ast-read-more-container") {
		t.Error("post link missing class")
	}
	if !strings.Contains(out, "Read More") {
		t.Error("post link missing text")
	}
}

func TestAstraGetBlogPostTitle(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(astraGetBlogPostTitle)
	if !strings.Contains(out, "entry-title") {
		t.Error("blog title missing class")
	}
}

func TestBlogPostThumbnailAndTitleOrderCustom(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("blog-post-structure", List("title", "excerpt", "read-more"))
	Bind(h)
	out := capture(astraBlogPostThumbnailAndTitleOrder)
	if !strings.Contains(out, "entry-title") {
		t.Error("custom structure missing title")
	}
}

func TestBlogBodyClasses(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_multi_author"] = true
	Bind(h)
	classes := blogBodyClasses(NewArray())
	found := false
	for _, v := range classes.Values() {
		if v.String() == "group-blog" {
			found = true
		}
	}
	if !found {
		t.Error("multi-author should add group-blog")
	}
}

func TestPostClassBlogGrid(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	classes := postClassBlogGrid(NewArray())
	found := false
	for _, v := range classes.Values() {
		if v.String() == "ast-article-post" {
			found = true
		}
	}
	if !found {
		t.Error("post class missing ast-article-post")
	}
}

func TestPrintDynamicCSS(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	out := capture(printDynamicCSS)
	if !strings.Contains(out, "<style") {
		t.Error("dynamic CSS missing style tag")
	}
	if !strings.Contains(out, "astra-theme-css-inline-css") {
		t.Error("dynamic CSS missing id")
	}
}

func TestIncludeUnknown(t *testing.T) {
	Bind(nilHost{})
	out := capture(func() { include("nonexistent-file.php") })
	if out != "" {
		t.Error("unknown file should produce empty output")
	}
}

func TestRenderUnknown(t *testing.T) {
	_, err := Render("does-not-exist.php")
	if err == nil {
		t.Error("Render unknown file should return error")
	}
}

func TestGetHeaderFooterSidebar(t *testing.T) {
	h := newFakeHost()
	h.sidebars["sidebar-1"] = true
	Bind(h)
	// These call Part() which resolves to template files.
	out := capture(getHeader)
	if !strings.Contains(out, "<!DOCTYPE html>") {
		t.Error("getHeader missing DOCTYPE")
	}
	out = capture(getFooter)
	if !strings.Contains(out, "</html>") {
		t.Error("getFooter missing closing html")
	}
	out = capture(func() { getSidebar("") })
	if !strings.Contains(out, "secondary") {
		t.Error("getSidebar missing secondary")
	}
}

func TestAstraPageLayoutSingular(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_singular"] = true
	h.posts = []fakePost{{id: 1, title: "Test", typ: "post"}}
	h.options["astra-settings"] = Map("single-post-sidebar-layout", "left-sidebar")
	Bind(h)
	layout := astraPageLayout()
	if layout != "left-sidebar" {
		t.Errorf("singular layout = %q, want left-sidebar", layout)
	}
}

func TestAstraPageLayoutSingularMeta(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_singular"] = true
	h.posts = []fakePost{{id: 42, title: "Test", typ: "post"}}
	h.meta["42:site-sidebar-layout"] = S("no-sidebar")
	Bind(h)
	layout := astraPageLayout()
	if layout != "no-sidebar" {
		t.Errorf("meta layout = %q, want no-sidebar", layout)
	}
}

func TestAstraPageLayoutSearch(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_search"] = true
	Bind(h)
	layout := astraPageLayout()
	// Default cascade: archive-post > global = right-sidebar.
	if layout != "right-sidebar" {
		t.Errorf("search layout = %q", layout)
	}
}

func TestAstraPageLayout404(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_404"] = true
	Bind(h)
	// The 404 filter is a theme hook on astra_page_layout. With fakeHost,
	// Filter() returns the input unchanged (no hook chain), so the 404
	// override doesn't fire. Test the function directly instead.
	layout := astra404PageLayout("right-sidebar")
	if layout != "no-sidebar" {
		t.Errorf("404 layout = %q, want no-sidebar", layout)
	}
}

func TestAstraGetContentLayout(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	layout := astraGetContentLayout()
	if layout == "" {
		t.Error("content layout should not be empty")
	}
}

func TestAstraGetContentLayoutSingular(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_singular"] = true
	h.posts = []fakePost{{id: 1, title: "Test", typ: "post"}}
	Bind(h)
	layout := astraGetContentLayout()
	if layout != "narrow-container" {
		t.Errorf("singular post layout = %q, want narrow-container", layout)
	}
}
