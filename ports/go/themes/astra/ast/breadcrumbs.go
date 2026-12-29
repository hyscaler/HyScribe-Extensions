// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import "strings"

// astraBreadcrumb prints the breadcrumb trail, as
// class-astra-breadcrumbs.php does.
func astraBreadcrumb() {
	position := astraGetOption("breadcrumb-position", S("none")).String()
	if position == "none" || position == "" {
		return
	}
	if is("is_front_page") {
		if Truthy(astraGetOption("breadcrumb-disable-home-page", B(true))) {
			return
		}
	}

	separator := astraGetOption("breadcrumb-separator", S("\\00bb")).String()
	trail := buildBreadcrumbTrail(separator)
	if trail == "" {
		return
	}

	w(`<div class="ast-breadcrumbs-wrapper">`)
	w(`<div class="ast-breadcrumbs-inner">`)
	w(`<nav aria-label="` + escAttr(__("Breadcrumbs")) + `" class="ast-breadcrumbs">`)
	w(trail)
	w(`</nav>`)
	w(`</div>`)
	w(`</div>`)
}

// buildBreadcrumbTrail builds the breadcrumb HTML from the current page context.
func buildBreadcrumbTrail(separator string) string {
	var items []breadcrumbItem

	// Home link.
	homeURL := get("home_url", S("/")).String()
	items = append(items, breadcrumbItem{
		text: __("Home"),
		url:  homeURL,
	})

	switch {
	case is("is_home"):
		// Blog page (not front page).
		if !is("is_front_page") {
			pageID := getOption("page_for_posts", B(false))
			if Truthy(pageID) {
				title := get("get_the_title", pageID).String()
				items = append(items, breadcrumbItem{text: title})
			}
		}

	case is("is_singular"):
		postType := get("get_post_type").String()
		postID := get("get_the_ID")

		// Post: add category.
		if postType == "post" {
			cats := get("get_the_category").String()
			if cats != "" {
				// Use the first category.
				catList := tag("get_the_category_list", S("|"))
				if catList != "" {
					parts := strings.SplitN(catList, "|", 2)
					items = append(items, breadcrumbItem{html: parts[0]})
				}
			}
		} else if postType == "page" {
			// Page: add parent pages.
			parentItems := pageParentBreadcrumbs(postID)
			items = append(items, parentItems...)
		}

		// Current page title.
		title := get("get_the_title", postID).String()
		items = append(items, breadcrumbItem{text: title})

	case is("is_category"):
		title := tag("single_cat_title", S(""), B(false))
		items = append(items, breadcrumbItem{text: title})

	case is("is_tag"):
		title := tag("single_tag_title", S(""), B(false))
		items = append(items, breadcrumbItem{text: title})

	case is("is_author"):
		authorName := get("get_the_author").String()
		items = append(items, breadcrumbItem{text: authorName})

	case is("is_year"):
		items = append(items, breadcrumbItem{text: get("get_the_date", S("Y")).String()})

	case is("is_month"):
		yearURL := get("get_year_link", get("get_the_date", S("Y"))).String()
		items = append(items, breadcrumbItem{text: get("get_the_date", S("Y")).String(), url: yearURL})
		items = append(items, breadcrumbItem{text: get("get_the_date", S("F")).String()})

	case is("is_day"):
		yearURL := get("get_year_link", get("get_the_date", S("Y"))).String()
		monthURL := get("get_month_link", get("get_the_date", S("Y")), get("get_the_date", S("m"))).String()
		items = append(items, breadcrumbItem{text: get("get_the_date", S("Y")).String(), url: yearURL})
		items = append(items, breadcrumbItem{text: get("get_the_date", S("F")).String(), url: monthURL})
		items = append(items, breadcrumbItem{text: get("get_the_date", S("d")).String()})

	case is("is_post_type_archive"):
		title := tag("post_type_archive_title", S(""), B(false))
		items = append(items, breadcrumbItem{text: title})

	case is("is_tax"):
		title := tag("single_term_title", S(""), B(false))
		items = append(items, breadcrumbItem{text: title})

	case is("is_search"):
		items = append(items, breadcrumbItem{text: __("Search Results for") + `: "` + get("get_search_query").String() + `"`})

	case is("is_404"):
		items = append(items, breadcrumbItem{text: __("Page Not Found")})

	case is("is_archive"):
		title := tag("the_archive_title")
		items = append(items, breadcrumbItem{text: title})
	}

	if len(items) == 0 {
		return ""
	}

	return renderBreadcrumbs(items, separator)
}

// breadcrumbItem is one item in the trail.
type breadcrumbItem struct {
	text string
	url  string
	html string // raw HTML (for category links)
}

// renderBreadcrumbs renders the trail items as HTML.
func renderBreadcrumbs(items []breadcrumbItem, separator string) string {
	sep := ` <span class="ast-breadcrumb-separator">` + separator + `</span> `
	var b strings.Builder
	b.WriteString(`<span class="trail-items">`)
	for i, item := range items {
		if i > 0 {
			b.WriteString(sep)
		}
		isLast := i == len(items)-1
		if item.html != "" {
			b.WriteString(`<span class="trail-item">`)
			b.WriteString(item.html)
			b.WriteString(`</span>`)
		} else if item.url != "" && !isLast {
			b.WriteString(`<span class="trail-item"><a href="`)
			b.WriteString(escURL(item.url))
			b.WriteString(`">`)
			b.WriteString(EscHTML(item.text))
			b.WriteString(`</a></span>`)
		} else {
			b.WriteString(`<span class="trail-item trail-end">`)
			b.WriteString(EscHTML(item.text))
			b.WriteString(`</span>`)
		}
	}
	b.WriteString(`</span>`)
	return b.String()
}

// pageParentBreadcrumbs builds breadcrumb items for a page's parent chain.
func pageParentBreadcrumbs(postID V) []breadcrumbItem {
	var parents []breadcrumbItem
	id := postID
	for {
		post := get("get_post", id)
		parentID := post.Get("post_parent")
		if parentID.K == Null || parentID.Int() <= 0 {
			break
		}
		title := get("get_the_title", parentID).String()
		url := get("get_permalink", parentID).String()
		parents = append([]breadcrumbItem{{text: title, url: url}}, parents...)
		id = parentID
	}
	return parents
}
