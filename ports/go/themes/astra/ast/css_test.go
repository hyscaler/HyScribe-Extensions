// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import (
	"strings"
	"testing"
)

func TestDynamicCSS(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	css := dynamicCSS()
	if css == "" {
		t.Fatal("dynamicCSS returned empty")
	}
	// Should have global palette.
	if !strings.Contains(css, "--ast-global-color-0") {
		t.Error("missing global palette variable")
	}
	// Should have container width.
	if !strings.Contains(css, "ast-container") {
		t.Error("missing container width")
	}
	// Should have narrow container.
	if !strings.Contains(css, "ast-narrow-container") || !strings.Contains(css, "750px") {
		t.Error("missing narrow container")
	}
	// Should have typography.
	if !strings.Contains(css, "font-family") {
		t.Error("missing typography font-family")
	}
	// Should have pagination.
	if !strings.Contains(css, "ast-pagination") {
		t.Error("missing pagination CSS")
	}
	// Should have navigation.
	if !strings.Contains(css, "post-navigation") {
		t.Error("missing navigation CSS")
	}
	// Should have comments.
	if !strings.Contains(css, "comments-area") {
		t.Error("missing comments CSS")
	}
	// Should have container layout.
	if !strings.Contains(css, "ast-single-post-featured-section") {
		t.Error("missing container layout CSS")
	}
}

func TestDynamicCSSWithColors(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map(
		"text-color", "#333",
		"link-color", "#0274be",
		"link-h-color", "#3a3a3a",
		"heading-base-color", "#1e73be",
		"theme-color", "#0274be",
	)
	Bind(h)
	css := dynamicCSS()
	if !strings.Contains(css, "#333") {
		t.Error("missing text color")
	}
	if !strings.Contains(css, "#0274be") {
		t.Error("missing link/theme color")
	}
	if !strings.Contains(css, "#1e73be") {
		t.Error("missing heading color")
	}
}

func TestDynamicCSSBoxLayout(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("site-layout", "ast-box-layout")
	Bind(h)
	css := dynamicCSS()
	if !strings.Contains(css, "ast-box-layout") {
		t.Error("missing box layout CSS")
	}
}

func TestDynamicCSSCustomWidth(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("site-content-width", 960)
	Bind(h)
	css := dynamicCSS()
	if !strings.Contains(css, "960px") {
		t.Error("missing custom width")
	}
}

func TestDynamicCSSSinglePost(t *testing.T) {
	h := newFakeHost()
	h.conditionals["is_single"] = true
	Bind(h)
	css := dynamicCSS()
	if !strings.Contains(css, "ast-single-post-border") {
		t.Error("missing single post CSS")
	}
}

func TestDynamicCSSFooterDivider(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map(
		"footer-sml-divider", 2,
		"footer-sml-divider-color", "#ff0000",
	)
	Bind(h)
	css := dynamicCSS()
	if !strings.Contains(css, "#ff0000") {
		t.Error("missing footer divider color")
	}
	if !strings.Contains(css, "2px") {
		t.Error("missing footer divider width")
	}
}

func TestDynamicCSSCustomTypography(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map(
		"body-font-family", "Roboto",
		"headings-font-family", "Montserrat",
		"headings-font-weight", "700",
	)
	Bind(h)
	css := dynamicCSS()
	if !strings.Contains(css, "Roboto") {
		t.Error("missing body font")
	}
	if !strings.Contains(css, "Montserrat") {
		t.Error("missing heading font")
	}
	if !strings.Contains(css, "700") {
		t.Error("missing heading weight")
	}
}

func TestDynamicCSSFullWidthHeader(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("header-main-layout-width", "full")
	Bind(h)
	css := dynamicCSS()
	if !strings.Contains(css, "masthead") {
		t.Error("missing full width header CSS")
	}
}

func TestDynamicCSSGlobalPaletteCustom(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("global-color-palette", Map(
		"palette", Map("0", "#ff0000", "1", "#00ff00"),
	))
	Bind(h)
	css := globalPaletteCSS()
	if !strings.Contains(css, "#ff0000") {
		t.Error("missing custom palette color 0")
	}
	if !strings.Contains(css, "#00ff00") {
		t.Error("missing custom palette color 1")
	}
}

func TestParseCSSEmpty(t *testing.T) {
	css := parseCSS(NewArray(), "", "")
	if css != "" {
		t.Errorf("empty rules should produce empty CSS, got %q", css)
	}
}

func TestParseCSSSkipsEmptyValues(t *testing.T) {
	rules := Map(".test", Map("color", "", "font-size", "16px"))
	css := parseCSS(rules, "", "")
	if strings.Contains(css, "color:;") {
		t.Error("should skip empty values")
	}
	if !strings.Contains(css, "font-size:16px") {
		t.Error("should include non-empty values")
	}
}

func TestParseCSSMinMax(t *testing.T) {
	rules := Map(".x", Map("display", "none"))
	css := parseCSS(rules, "768px", "1024px")
	if !strings.Contains(css, "(min-width:768px)") {
		t.Error("missing min-width")
	}
	if !strings.Contains(css, "(max-width:1024px)") {
		t.Error("missing max-width")
	}
}

func TestResolveColor(t *testing.T) {
	if resolveColor(S("#333")) != "#333" {
		t.Error("string color failed")
	}
	if resolveColor(S("")) != "" {
		t.Error("empty string should return empty")
	}
	if resolveColor(B(false)) != "" {
		t.Error("false should return empty")
	}
	if resolveColor(none) != "" {
		t.Error("null should return empty")
	}
}
