// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"slices"
	"strconv"
	"strings"
)

// label is a sitemap list's heading.
func label(level, class, text string) string {
	return "<h" + level + ` class="` + class + `">` + Htmlentities(text) + "</h" + level + ">"
}

// Sitemap is [sitemap]: the pages and the categories.
func (p *Plugin) Sitemap() string {
	o := p.Opts
	if !o.On("sitemap_show_page_listing") && !o.On("sitemap_show_category_listing") {
		return ""
	}
	html := `<div class="toc_sitemap">`
	if o.On("sitemap_show_page_listing") {
		html += label(o.Str("sitemap_heading_type"), "toc_sitemap_pages", o.Str("sitemap_pages")) +
			`<ul class="toc_sitemap_pages_list">` + p.ListPages("page", nil, nil, 0) + "</ul>"
	}
	if o.On("sitemap_show_category_listing") {
		html += label(o.Str("sitemap_heading_type"), "toc_sitemap_categories", o.Str("sitemap_categories")) +
			`<ul class="toc_sitemap_categories_list">` + p.ListCategories(nil) + "</ul>"
	}
	return html + "</div>"
}

// level is a sitemap shortcode's heading attribute: 1 to 6, else the
// option's.
func (p *Plugin) level(atts Atts) string {
	n := Int(atts.attribute("heading", p.Opts.Get("sitemap_heading_type")))
	if n < 1 || n > 6 {
		return p.Opts.Str("sitemap_heading_type")
	}
	return itoa(n)
}

// postType is a post_type attribute, the fallback for one that is not a
// type with published posts.
func (p *Plugin) postType(atts Atts, fallback string) string {
	name := Str(atts.attribute("post_type", fallback))
	if name == "post" || name == "page" || name == fallback {
		return name
	}
	if len(p.Host.Published(name, "ASC", "title")) == 0 {
		return fallback
	}
	return name
}

// idList is wp_parse_id_list(): the absolute integers of a list separated
// by commas and white space, each once.
func idList(s string) []int64 {
	var out []int64
	for _, part := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r < 0x80 && isSpace(byte(r)) }) {
		n := Int(part)
		n = max(n, -n)
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// SitemapPages is [sitemap_pages].
func (p *Plugin) SitemapPages(atts Atts) string {
	level := p.level(atts)
	postType := p.postType(atts, "page")
	var childOf int64
	switch v := atts.attribute("child_of", Number(0)); {
	case strings.ToLower(Str(v)) == "current":
		childOf = p.Host.TheID()
	default:
		if _, ok := number(v); ok {
			childOf = Int(v)
		}
	}
	html := `<div class="toc_sitemap">`
	if !Truthy(atts.attribute("no_label", false)) {
		html += label(level, "toc_sitemap_pages", Str(atts.attribute("label", p.Opts.Get("sitemap_pages"))))
	}
	exclude := idList(Str(atts.attribute("exclude", "")))
	tree := idList(Str(atts.attribute("exclude_tree", "")))
	return html + `<ul class="toc_sitemap_pages_list">` + p.ListPages(postType, exclude, tree, childOf) + "</ul></div>"
}

// SitemapCategories is [sitemap_categories].
func (p *Plugin) SitemapCategories(atts Atts) string {
	level := p.level(atts)
	html := `<div class="toc_sitemap">`
	if !Truthy(atts.attribute("no_label", false)) {
		html += label(level, "toc_sitemap_categories", Str(atts.attribute("label", p.Opts.Get("sitemap_categories"))))
	}
	tree := append(idList(Str(atts.attribute("exclude_tree", ""))), idList(Str(atts.attribute("exclude", "")))...)
	return html + `<ul class="toc_sitemap_categories_list">` + p.ListCategories(tree) + "</ul></div>"
}

// SitemapPosts is [sitemap_posts].
func (p *Plugin) SitemapPosts(atts Atts) string {
	postType := p.postType(atts, "post")
	separate := true
	if v, ok := atts["separate"]; ok {
		v = strings.ToLower(v)
		separate = v != "false" && v != "no" && Truthy(v)
	}
	posts := p.Host.Published(postType, Str(atts.attribute("order", "ASC")), Str(atts.attribute("orderby", "title")))
	var b strings.Builder
	letter := ""
	for _, post := range posts {
		title := StripAllTags(p.Title(post))
		if separate {
			// PHP takes the title's first byte.
			first := ""
			if title != "" {
				first = strings.ToLower(title[:1])
				if title[0] >= 0x80 {
					first = title[:1]
				}
			}
			if first != letter {
				if Truthy(letter) {
					b.WriteString("</ul></div>")
				}
				// A byte of a longer character is not text: the browser
				// shows the replacement character for PHP's byte.
				b.WriteString(`<div class="toc_sitemap_posts_section"><p class="toc_sitemap_posts_letter">` +
					strings.ToValidUTF8(first, "\uFFFD") + `</p><ul class="toc_sitemap_posts_list">`)
				letter = first
			}
		}
		b.WriteString(`<li><a href="` + p.Host.Permalink(post.ID) + `">` + title + `</a></li>`)
	}
	html := b.String()
	if html == "" {
		return ""
	}
	if separate {
		return html + "</div>"
	}
	return `<div class="toc_sitemap_posts_section"><ul class="toc_sitemap_posts_list">` + html + "</ul></div>"
}

// node is a row of a tree a WordPress walker prints.
type node struct{ id, parent int64 }

// walk is Walker::walk() with no depth limit: the roots with their
// descendants, then the rows whose parent is not listed, flat.
func walk(rows []node, start func(i, depth int), open, close_ func(depth int), end func()) {
	if len(rows) == 0 {
		return
	}
	root := int64(0)
	if !slices.ContainsFunc(rows, func(n node) bool { return n.parent == 0 }) {
		root = rows[0].parent
	}
	var top []int
	var order []int64
	children := map[int64][]int{}
	for i, n := range rows {
		if n.parent == root {
			top = append(top, i)
			continue
		}
		if _, seen := children[n.parent]; !seen {
			order = append(order, n.parent)
		}
		children[n.parent] = append(children[n.parent], i)
	}
	var show func(i, depth int)
	show = func(i, depth int) {
		start(i, depth)
		id := rows[i].id
		if list, ok := children[id]; ok {
			delete(children, id)
			open(depth)
			for _, c := range list {
				show(c, depth+1)
			}
			close_(depth)
		}
		end()
	}
	for _, i := range top {
		show(i, 0)
	}
	for _, parent := range order {
		for _, i := range children[parent] {
			start(i, 0)
			end()
		}
	}
}

// descendants is get_page_children(): the rows below id, depth first in
// their order.
func descendants(id int64, pages []Post) []Post {
	children := map[int64][]Post{}
	for _, page := range pages {
		children[page.Parent] = append(children[page.Parent], page)
	}
	var out []Post
	seen := map[int64]bool{}
	var down func(int64)
	down = func(id int64) {
		for _, c := range children[id] {
			if !seen[c.ID] {
				seen[c.ID] = true
				out = append(out, c)
				down(c.ID)
			}
		}
	}
	down(id)
	return out
}

// hierarchical reports whether get_pages() lists a type. The host does not
// say which custom types are hierarchical: one with a child post is.
func hierarchical(postType string, pages []Post) bool {
	if postType == "page" {
		return true
	}
	return slices.ContainsFunc(pages, func(p Post) bool { return p.Parent > 0 })
}

// currentPage is the page wp_list_pages() marks, 0 for none.
func (p *Plugin) currentPage() int64 {
	h := p.Host
	switch {
	case h.Is("is_page") || h.Is("is_attachment") || h.Is("is_home") && !h.Is("is_front_page"):
		return h.QueriedID()
	case h.Is("is_singular"):
		if post, ok := h.Post(h.QueriedID()); ok && post.Type != "post" && post.Parent > 0 {
			return post.ID
		}
	}
	return 0
}

// ancestors are a post's parents, nearest first.
func (p *Plugin) ancestors(post Post) []int64 {
	var out []int64
	for post.Parent > 0 && post.Parent != post.ID && !slices.Contains(out, post.Parent) {
		out = append(out, post.Parent)
		next, ok := p.Host.Post(post.Parent)
		if !ok {
			break
		}
		post = next
	}
	return out
}

// ListPages is wp_list_pages( 'title_li=' ) with the exclusions and the
// parent the sitemap shortcodes pass.
func (p *Plugin) ListPages(postType string, exclude, excludeTree []int64, childOf int64) string {
	// get_pages() lists nothing of a type that is not hierarchical.
	if postType == "post" || postType == "attachment" {
		return ""
	}
	all := p.Host.Published(postType, "ASC", menuOrder())
	if !hierarchical(postType, all) {
		return ""
	}
	var pages []Post
	for _, page := range all {
		if !slices.Contains(exclude, page.ID) {
			pages = append(pages, page)
		}
	}
	if childOf != 0 {
		pages = descendants(childOf, pages)
	}
	if len(excludeTree) > 0 {
		drop := slices.Clone(excludeTree)
		for _, id := range excludeTree {
			for _, c := range descendants(id, pages) {
				drop = append(drop, c.ID)
			}
		}
		pages = slices.DeleteFunc(slices.Clone(pages), func(page Post) bool { return slices.Contains(drop, page.ID) })
	}
	if len(pages) == 0 {
		return ""
	}
	current := p.currentPage()
	var mine Post
	var above []int64
	if current != 0 {
		if post, ok := p.Host.Post(current); ok {
			mine, above = post, p.ancestors(post)
		}
	}
	rows := make([]node, len(pages))
	parents := map[int64]bool{}
	for i, page := range pages {
		rows[i] = node{page.ID, page.Parent}
		if page.Parent > 0 {
			parents[page.Parent] = true
		}
	}
	var b strings.Builder
	walk(rows, func(i, depth int) {
		page := pages[i]
		classes := "page_item page-item-" + itoa(page.ID)
		if parents[page.ID] {
			classes += " page_item_has_children"
		}
		if current != 0 {
			if slices.Contains(above, page.ID) {
				classes += " current_page_ancestor"
			}
			if page.ID == current {
				classes += " current_page_item"
			} else if page.ID == mine.Parent {
				classes += " current_page_parent"
			}
		} else if p.Host.PageForPosts() == page.ID {
			classes += " current_page_parent"
		}
		title := page.Title
		if title == "" {
			title = "#" + itoa(page.ID) + " (no title)"
		}
		attributes := ""
		if href := p.Host.Permalink(page.ID); href != "" {
			attributes = ` href="` + p.Host.EscURL(href) + `"`
		}
		if page.ID == current {
			attributes += ` aria-current="page"`
		}
		b.WriteString(strings.Repeat("\t", depth) + `<li class="` + EscAttr(classes) + `"><a` + attributes + ">" + TheTitle(title) + "</a>")
	}, func(depth int) {
		b.WriteString("\n" + strings.Repeat("\t", depth) + "<ul class='children'>\n")
	}, func(depth int) {
		b.WriteString(strings.Repeat("\t", depth) + "</ul>\n")
	}, func() { b.WriteString("</li>\n") })
	return b.String()
}

// menuOrder is get_pages()'s sort_column, 'menu_order, post_title'.
func menuOrder() *Map {
	m := NewMap()
	m.Set("menu_order", "ASC")
	m.Set("title", "ASC")
	return m
}

// ListCategories is wp_list_categories( 'title_li=' ), the categories of
// tree and those below them left out.
func (p *Plugin) ListCategories(tree []int64) string {
	all := p.Host.Categories()
	parent := map[int64]int64{}
	for _, t := range all {
		parent[t.ID] = t.Parent
	}
	left := func(id int64) bool {
		for seen := 0; id != 0 && seen <= len(all); seen++ {
			if slices.Contains(tree, id) {
				return true
			}
			id = parent[id]
		}
		return false
	}
	var terms []Term
	for _, t := range all {
		if !left(t.ID) {
			terms = append(terms, t)
		}
	}
	if len(terms) == 0 {
		return `<li class="cat-item-none">No categories</li>`
	}
	h := p.Host
	var current Term
	var above []int64
	if h.Is("is_category") && h.QueriedTaxonomy() == "category" {
		if t, ok := h.Term(h.QueriedID()); ok {
			current = t
			for id := t.Parent; id != 0 && !slices.Contains(above, id); {
				above = append(above, id)
				next, ok := h.Term(id)
				if !ok {
					break
				}
				id = next.Parent
			}
		}
	}
	rows := make([]node, len(terms))
	for i, t := range terms {
		rows[i] = node{t.ID, t.Parent}
	}
	var b strings.Builder
	walk(rows, func(i, _ int) {
		t := terms[i]
		name := texturize(EscAttr(t.Name))
		classes := "cat-item cat-item-" + strconv.FormatInt(t.ID, 10)
		attributes := ""
		if href := h.TermLink(t.ID); href != "" {
			attributes = ` href="` + h.EscURL(href) + `"`
		}
		if current.ID != 0 {
			if t.ID == current.ID {
				classes += " current-cat"
				attributes = ` aria-current="page"` + attributes
			} else if t.ID == current.Parent {
				classes += " current-cat-parent"
			}
			if slices.Contains(above, t.ID) {
				classes += " current-cat-ancestor"
			}
		}
		b.WriteString("\t<li class=\"" + EscAttr(classes) + "\"><a" + attributes + ">" + name + "</a>\n")
	}, func(depth int) {
		b.WriteString(strings.Repeat("\t", depth) + "<ul class='children'>\n")
	}, func(depth int) {
		b.WriteString(strings.Repeat("\t", depth) + "</ul>\n")
	}, func() { b.WriteString("</li>\n") })
	return b.String()
}
