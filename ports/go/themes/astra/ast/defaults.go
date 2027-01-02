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
	"breadcrumb-position":          S("none"),
	"breadcrumb-separator":         S("\\00bb"),
	"breadcrumb-disable-home-page": B(true),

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

	// Header colors.
	"header-bg-color":            S(""),
	"header-color-site-title":    S(""),
	"header-color-h-site-title":  S(""),
	"header-color-site-tagline":  S(""),
	"primary-menu-color":         S(""),
	"primary-menu-h-color":       S(""),
	"primary-menu-a-color":       S(""),
	"primary-menu-bg-color":      S(""),
	"primary-menu-h-bg-color":    S(""),
	"primary-menu-a-bg-color":    S(""),
	"primary-submenu-bg-color":   S(""),
	"primary-submenu-color":      S(""),
	"primary-submenu-h-color":    S(""),
	"primary-submenu-h-bg-color": S(""),
	"primary-submenu-a-color":    S(""),
	"primary-submenu-a-bg-color": S(""),

	// Button settings.
	"button-color":         S(""),
	"button-h-color":       S(""),
	"button-bg-color":      S(""),
	"button-bg-h-color":    S(""),
	"button-radius":        I(2),
	"theme-button-padding": Map("desktop", Map("top", 10, "right", 40, "bottom", 10, "left", 40)),
	"button-v-padding":     I(10),
	"button-h-padding":     I(40),

	// Sidebar.
	"sidebar-width": I(30),

	// Footer colors.
	"footer-bg-color":            S(""),
	"footer-color":               S(""),
	"footer-link-color":          S(""),
	"footer-link-h-color":        S(""),
	"footer-adv-bg-color":        S(""),
	"footer-adv-text-color":      S(""),
	"footer-adv-link-color":      S(""),
	"footer-adv-link-h-color":    S(""),
	"footer-adv-wgt-title-color": S(""),

	// Content background.
	"content-bg-obj-responsive": Map(),

	// Blog grid.
	"blog-grid-column-spacing": I(20),

	// Individual heading typography (h1-h6).
	"font-size-h1": Map("desktop", 36, "tablet", "", "mobile", ""),
	"font-size-h2": Map("desktop", 30, "tablet", "", "mobile", ""),
	"font-size-h3": Map("desktop", 24, "tablet", "", "mobile", ""),
	"font-size-h4": Map("desktop", 20, "tablet", "", "mobile", ""),
	"font-size-h5": Map("desktop", 16, "tablet", "", "mobile", ""),
	"font-size-h6": Map("desktop", 14, "tablet", "", "mobile", ""),

	// Body font size.
	"font-size-body": Map("desktop", 16, "tablet", "", "mobile", ""),

	// Mobile header.
	"mobile-header-toggle-target": S("icon"),
}
