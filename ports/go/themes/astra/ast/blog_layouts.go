// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

// blogLayoutClasses returns the CSS classes for the blog layout wrapper,
// as astra_get_blog_layout_class() does. Layouts 4-6 add grid classes.
func blogLayoutClasses(layout string) string {
	switch layout {
	case "blog-layout-1":
		return "blog-layout-1"
	case "blog-layout-2":
		return "blog-layout-2"
	case "blog-layout-3":
		return "blog-layout-3"
	case "blog-layout-4":
		return "blog-layout-4 ast-grid-2"
	case "blog-layout-5":
		return "blog-layout-5 ast-grid-3"
	case "blog-layout-6":
		return "blog-layout-6 ast-grid-4"
	}
	return layout
}

// isGridLayout returns true when the blog layout uses a grid (2+ columns).
func isGridLayout(layout string) bool {
	switch layout {
	case "blog-layout-4", "blog-layout-5", "blog-layout-6":
		return true
	}
	grid := astraGetOption("blog-grid", I(1)).Int()
	return grid > 1
}

// blogGridBodyClasses adds grid-related body classes when a grid layout is active.
func blogGridBodyClasses(classes V) V {
	if !is("is_home") && !is("is_archive") && !is("is_search") {
		return classes
	}
	layout := astraGetOption("blog-layout", S("blog-layout-1")).String()
	if isGridLayout(layout) {
		classes = classes.Copy()
		classes.Push(S("ast-blog-grid-layout"))
	}
	return classes
}

// postClassBlogGridLayout adds the grid column class to each post in grid layouts.
func postClassBlogGridLayout(classes V) V {
	if !is("is_home") && !is("is_archive") && !is("is_search") {
		return classes
	}
	layout := astraGetOption("blog-layout", S("blog-layout-1")).String()
	if isGridLayout(layout) {
		classes = classes.Copy()
		classes.Push(S("ast-col-sm-12"))
		switch layout {
		case "blog-layout-4":
			classes.Push(S("ast-col-md-6"))
		case "blog-layout-5":
			classes.Push(S("ast-col-md-4"))
		case "blog-layout-6":
			classes.Push(S("ast-col-md-3"))
		default:
			grid := astraGetOption("blog-grid", I(1)).Int()
			switch grid {
			case 2:
				classes.Push(S("ast-col-md-6"))
			case 3:
				classes.Push(S("ast-col-md-4"))
			case 4:
				classes.Push(S("ast-col-md-3"))
			}
		}
	}
	return classes
}
