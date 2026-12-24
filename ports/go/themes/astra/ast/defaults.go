// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

// defaults are the theme's option defaults, as Astra_Theme_Options::defaults()
// returns them. A key not stored in the astra-settings option reads its default.
var defaults = map[string]V{
	// Layout.
	"site-content-width":         I(1200),
	"narrow-container-max-width": I(750),
	"site-layout":                S("ast-full-width-layout"),
	"site-content-style":         S("default"),
	"site-sidebar-style":         S("default"),
	"site-sidebar-layout":        S("right-sidebar"),

	// Header.
	"disable-primary-nav":            B(false),
	"header-main-layout-width":       S("content"),
	"header-main-rt-section":         S("none"),
	"header-display-outside-menu":    B(false),
	"header-main-rt-section-html":    S(""),
	"header-main-menu-label":         S(""),
	"header-main-menu-align":         S("inline"),
	"mobile-header-toggle-btn-style": S("minimal"),

	// Logo.
	"header-logo-width":                S(""),
	"ast-header-responsive-logo-width": Map(),

	// Blog.
	"blog-width":                  S("default"),
	"blog-max-width":              I(1200),
	"blog-layout":                 S("blog-layout-1"),
	"blog-grid":                   I(1),
	"blog-post-content":           S("excerpt"),
	"blog-meta":                   List("comments", "category", "author"),
	"blog-meta-separator":         S("/"),
	"blog-post-meta-divider-type": S(""),
	"blog-pagination":             S("number"),

	// Single.
	"blog-single-width":     S("default"),
	"blog-single-max-width": I(1200),
	"blog-single-meta":      List("comments", "category", "author"),

	// Sidebar.
	"single-page-sidebar-layout":  S("default"),
	"single-post-sidebar-layout":  S("default"),
	"archive-post-sidebar-layout": S("default"),

	// Colors.
	"text-color":         S(""),
	"theme-color":        S(""),
	"link-color":         S(""),
	"link-h-color":       S(""),
	"heading-base-color": S(""),

	// Typography.
	"body-font-family":     S("inherit"),
	"headings-font-family": S("inherit"),
	"headings-font-weight": S("inherit"),

	// Footer.
	"footer-sml-layout":        S("footer-sml-layout-1"),
	"footer-sml-section-1":     S(""),
	"footer-sml-section-2":     S(""),
	"footer-sml-divider":       I(1),
	"footer-sml-divider-color": S("#7a7a7a"),

	// Comments.
	"enable-comments-area":         B(true),
	"comment-form-position":        S("below"),
	"comments-box-placement":       S(""),
	"comments-box-container-width": S(""),

	// Scroll to top.
	"scroll-to-top-enable": B(false),

	// 404.
	"ast-404-layout": S("layout-1"),

	// Breadcrumbs.
	"breadcrumb-position": S("none"),

	// Search.
	"live-search": B(false),

	// Display.
	"display-site-title-responsive":   Map("desktop", true, "tablet", true, "mobile", true),
	"display-site-tagline-responsive": Map("desktop", false, "tablet", false, "mobile", false),

	// Blog post structure.
	"blog-post-structure": List("image", "title-meta"),

	// Single post structure.
	"single-post-structure": List("image", "title-meta"),

	// Sticky sidebar.
	"site-sticky-sidebar": B(false),

	// Blog single content.
	"blog-single-meta-separator": S("/"),

	// Blog excerpt count.
	"blog-excerpt-count": I(55),

	// Search sidebar.
	"ast-search-sidebar-layout": S("default"),

	// Single post banner.
	"ast-dynamic-single-post-layout": S("layout-1"),
}
