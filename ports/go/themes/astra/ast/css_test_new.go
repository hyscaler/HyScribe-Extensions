// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import (
	"strings"
	"testing"
)

func TestHeaderCSS(t *testing.T) {
	Bind(newTestHost(Map(
		"header-bg-color", "#ff0000",
		"header-color-site-title", "#00ff00",
		"primary-menu-color", "#0000ff",
	)))
	css := headerCSS()
	if !strings.Contains(css, "background-color:#ff0000") {
		t.Error("header background color not found")
	}
	if !strings.Contains(css, "color:#00ff00") {
		t.Error("site title color not found")
	}
	if !strings.Contains(css, "color:#0000ff") {
		t.Error("menu color not found")
	}
}

func TestHeaderCSSEmpty(t *testing.T) {
	Bind(newTestHost(Map()))
	css := headerCSS()
	if css != "" {
		t.Errorf("expected empty CSS for default settings, got %q", css)
	}
}

func TestButtonCSS(t *testing.T) {
	Bind(newTestHost(Map(
		"button-color", "#fff",
		"button-bg-color", "#333",
		"button-radius", 5,
	)))
	css := buttonCSS()
	if !strings.Contains(css, "color:#fff") {
		t.Error("button color not found")
	}
	if !strings.Contains(css, "background-color:#333") {
		t.Error("button background not found")
	}
	if !strings.Contains(css, "border-radius:5px") {
		t.Error("button radius not found")
	}
}

func TestSidebarCSS(t *testing.T) {
	Bind(newTestHost(Map("sidebar-width", 25)))
	css := sidebarCSS()
	if !strings.Contains(css, "width:75%") {
		t.Error("primary width not found")
	}
	if !strings.Contains(css, "width:25%") {
		t.Error("sidebar width not found")
	}
}

func TestSidebarCSSDefault(t *testing.T) {
	Bind(newTestHost(Map()))
	css := sidebarCSS()
	if css != "" {
		t.Errorf("expected empty CSS for default sidebar width, got %q", css)
	}
}

func TestFooterColorCSS(t *testing.T) {
	Bind(newTestHost(Map(
		"footer-bg-color", "#000",
		"footer-color", "#ccc",
		"footer-adv-bg-color", "#111",
	)))
	css := footerColorCSS()
	if !strings.Contains(css, "background-color:#000") {
		t.Error("footer background not found")
	}
	if !strings.Contains(css, "color:#ccc") {
		t.Error("footer text color not found")
	}
	if !strings.Contains(css, "background-color:#111") {
		t.Error("footer advanced background not found")
	}
}

func TestBlogCSS(t *testing.T) {
	Bind(newTestHost(Map(
		"blog-layout", "blog-layout-5",
		"blog-grid-column-spacing", 15,
	)))
	css := blogCSS()
	// Layout 5 is 3-column grid.
	if !strings.Contains(css, "33%") {
		t.Error("3-column grid width not found")
	}
	if !strings.Contains(css, "15px") {
		t.Error("grid spacing not found")
	}
}

func TestBlogCSSCustomWidth(t *testing.T) {
	Bind(newTestHost(Map(
		"blog-width", "custom",
		"blog-max-width", 960,
	)))
	css := blogCSS()
	if !strings.Contains(css, "960px") {
		t.Error("custom blog width not found")
	}
}

func TestResponsiveFontSize(t *testing.T) {
	css := responsiveFontSize("h1", Map("desktop", 40, "tablet", 32, "mobile", 24))
	if !strings.Contains(css, "font-size:40px") {
		t.Error("desktop font size not found")
	}
	if !strings.Contains(css, "font-size:32px") {
		t.Error("tablet font size not found")
	}
	if !strings.Contains(css, "font-size:24px") {
		t.Error("mobile font size not found")
	}
}

func TestBlogLayoutClasses(t *testing.T) {
	cases := []struct {
		layout string
		want   string
	}{
		{"blog-layout-1", "blog-layout-1"},
		{"blog-layout-4", "blog-layout-4 ast-grid-2"},
		{"blog-layout-5", "blog-layout-5 ast-grid-3"},
		{"blog-layout-6", "blog-layout-6 ast-grid-4"},
	}
	for _, c := range cases {
		got := blogLayoutClasses(c.layout)
		if got != c.want {
			t.Errorf("blogLayoutClasses(%q) = %q, want %q", c.layout, got, c.want)
		}
	}
}

func TestCSSBuilderRender(t *testing.T) {
	var b cssBuilder
	b.add("body", "color", "#333")
	b.add("body", "background", "#fff")
	b.add("a", "color", "#00f")
	css := b.renderRaw()
	if !strings.Contains(css, "body{color:#333;background:#fff;}") {
		t.Errorf("unexpected CSS: %q", css)
	}
	if !strings.Contains(css, "a{color:#00f;}") {
		t.Errorf("missing link CSS: %q", css)
	}
}

func TestCSSBuilderEmpty(t *testing.T) {
	var b cssBuilder
	if css := b.renderRaw(); css != "" {
		t.Errorf("expected empty CSS, got %q", css)
	}
}

func TestHasCSSUnit(t *testing.T) {
	if !hasCSSUnit("16px") {
		t.Error("16px should have unit")
	}
	if !hasCSSUnit("1.5em") {
		t.Error("1.5em should have unit")
	}
	if hasCSSUnit("42") {
		t.Error("42 should not have unit")
	}
}

// newTestHost creates a minimal host for CSS tests with the given settings.
func newTestHost(settings V) *testCSSHost {
	return &testCSSHost{settings: settings}
}

type testCSSHost struct {
	settings V
}

func (h *testCSSHost) Filter(hook string, value V, args ...V) V { return value }
func (h *testCSSHost) Do(hook string, args ...V) string         { return "" }
func (h *testCSSHost) Is(name string, args ...V) (bool, error)  { return false, nil }
func (h *testCSSHost) Print(name string, args ...V) (string, error) {
	return "", nil
}
func (h *testCSSHost) Get(name string, args ...V) (V, error) { return none, nil }
func (h *testCSSHost) Context(name string, args ...V) (V, error) {
	return none, nil
}
func (h *testCSSHost) HavePosts() bool                                  { return false }
func (h *testCSSHost) ThePost()                                         {}
func (h *testCSSHost) RewindPosts()                                     {}
func (h *testCSSHost) ResetPostdata()                                   {}
func (h *testCSSHost) Part(kind Part, slug, name string, args V) string { return "" }
func (h *testCSSHost) Option(name string) (V, bool, error) {
	if name == SettingsOption {
		return h.settings, true, nil
	}
	return none, false, nil
}
func (h *testCSSHost) Meta(id int64, key string) (V, error)           { return none, nil }
func (h *testCSSHost) Can(capability string) bool                     { return false }
func (h *testCSSHost) Nonce(action string) string                     { return "" }
func (h *testCSSHost) Translate(text, ctx string) string              { return text }
func (h *testCSSHost) Plural(s, p string, n int64, ctx string) string { return s }
func (h *testCSSHost) AddSupport(feature string, args ...V) error     { return nil }
func (h *testCSSHost) RegisterNavMenus(locations [][2]string) error   { return nil }
func (h *testCSSHost) RegisterSidebar(args V) (string, error)         { return "", nil }
func (h *testCSSHost) AddImageSize(name string, w, ht uint32, crop V) error {
	return nil
}
func (h *testCSSHost) AddEditorStyle(files ...string) error                          { return nil }
func (h *testCSSHost) SetContentWidth(width uint32) error                            { return nil }
func (h *testCSSHost) Register(a Asset) error                                        { return nil }
func (h *testCSSHost) Enqueue(script bool, handle string) error                      { return nil }
func (h *testCSSHost) Deregister(script bool, handle string) error                   { return nil }
func (h *testCSSHost) AddInline(script bool, handle, data string, before bool) error { return nil }
func (h *testCSSHost) Localize(handle, name string, l10n V) error                    { return nil }
func (h *testCSSHost) RemoveCore(hook, function string, priority int32) error        { return nil }
func (h *testCSSHost) UpdateOption(name string, v V) error                           { return nil }
