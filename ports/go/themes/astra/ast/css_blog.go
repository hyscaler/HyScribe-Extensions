// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

// blogCSS generates the dynamic CSS for blog layouts (grid columns,
// spacing), as class-astra-dynamic-css.php's blog section does.
func blogCSS() string {
	var b cssBuilder

	blogLayout := astraGetOption("blog-layout", S("blog-layout-1")).String()
	blogGrid := astraGetOption("blog-grid", I(1)).Int()
	gridSpacing := astraGetOption("blog-grid-column-spacing", I(20)).Int()

	// Grid layouts (layout 1 with grid > 1, and layouts 4, 5, 6).
	if blogGrid > 1 || blogLayout == "blog-layout-4" || blogLayout == "blog-layout-5" || blogLayout == "blog-layout-6" {
		cols := blogGrid
		if cols < 1 {
			cols = 1
		}
		switch blogLayout {
		case "blog-layout-4":
			cols = 2
		case "blog-layout-5":
			cols = 3
		case "blog-layout-6":
			cols = 4
		}
		if cols > 1 {
			width := itoa(100/int64(cols)) + "%"
			b.add(".ast-separate-container .ast-article-post, .ast-separate-container .ast-article-post.remove-featured-img-padding", "width", width)
			if gridSpacing > 0 {
				spacing := itoa(int64(gridSpacing)) + "px"
				b.add(".ast-separate-container .ast-article-post", "padding-left", spacing)
				b.add(".ast-separate-container .ast-article-post", "padding-right", spacing)
			}
		}
	}

	// Blog width.
	blogWidth := astraGetOption("blog-width", S("default")).String()
	blogMaxWidth := astraGetOption("blog-max-width", I(1200)).Int()
	if blogWidth == "custom" && blogMaxWidth > 0 {
		b.add(".blog .site-content > .ast-container, .archive .site-content > .ast-container, .search .site-content > .ast-container", "max-width", itoa(blogMaxWidth)+"px")
	}

	// Single post width.
	singleWidth := astraGetOption("blog-single-width", S("default")).String()
	singleMaxWidth := astraGetOption("blog-single-max-width", I(1200)).Int()
	if singleWidth == "custom" && singleMaxWidth > 0 {
		b.add(".single-post .site-content > .ast-container", "max-width", itoa(singleMaxWidth)+"px")
	}

	return b.render("", "")
}
