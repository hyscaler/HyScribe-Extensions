// SPDX-License-Identifier: AGPL-3.0-or-later

package sp

import "strings"

// ShortcodeAtts holds the parsed shortcode attributes.
type ShortcodeAtts struct {
	Only                        string
	DisplayTitle                bool
	DisplayCategoryTitleWording bool
	OnlyPrivate                 bool
	Sort                        string
	Order                       string
}

// ParseShortcodeAtts parses the shortcode attributes map.
func ParseShortcodeAtts(atts map[string]string) ShortcodeAtts {
	a := ShortcodeAtts{
		DisplayTitle:                true,
		DisplayCategoryTitleWording: true,
	}
	if v, ok := atts["only"]; ok {
		a.Only = v
	}
	if v, ok := atts["display_title"]; ok && v == "false" {
		a.DisplayTitle = false
	}
	if v, ok := atts["display_category_title_wording"]; ok && v == "false" {
		a.DisplayCategoryTitleWording = false
	}
	if v, ok := atts["only_private"]; ok && v == "true" {
		a.OnlyPrivate = true
	}
	if v, ok := atts["sort"]; ok {
		a.Sort = v
	}
	if v, ok := atts["order"]; ok {
		a.Order = v
	}
	return a
}

// GenerateSitemap generates the full sitemap HTML, matching PHP's
// wsp_wp_sitemap_page_func(). Returns HTML wrapped in the wsp-container div.
func GenerateSitemap(wp Wp, s *Settings, atts ShortcodeAtts) string {
	nofollow := s.AddNofollow
	displayPostOnce := !s.DisplayPostMultipleTime
	exclude := s.ExcludePages

	copyrightLink := ""
	if s.DisplayCopyright {
		copyrightLink = `<p><a href="http://wordpress.org/plugins/wp-sitemap-page/">Powered by &quot;WP Sitemap Page&quot;</a></p>`
	}

	var html string

	switch atts.Only {
	case "page":
		html = renderPages(wp, atts.DisplayTitle, atts.OnlyPrivate, nofollow, exclude, atts.Sort) + copyrightLink
	case "post":
		html = renderPosts(wp, s, atts.DisplayTitle, nofollow, displayPostOnce, atts.DisplayCategoryTitleWording, exclude, atts.Sort, atts.Order) + copyrightLink
	case "archive":
		html = renderArchives(wp, atts.DisplayTitle, nofollow) + copyrightLink
	case "author":
		html = renderAuthors(wp, atts.DisplayTitle, nofollow, atts.Sort) + copyrightLink
	case "category":
		html = renderCategories(wp, atts.DisplayTitle, nofollow, atts.Sort) + copyrightLink
	case "tag":
		html = renderTags(wp, atts.DisplayTitle, nofollow) + copyrightLink
	case "":
		html = renderFull(wp, s, atts, nofollow, displayPostOnce, exclude) + copyrightLink
	default:
		// Check if it's a CPT name
		cpts := wp.GetCustomPostTypes()
		for _, cpt := range cpts {
			if cpt.Name == atts.Only {
				html = renderCPTItems(wp, atts.DisplayTitle, nofollow, cpt, exclude, atts.Sort) + copyrightLink
				return wrapContainer(html)
			}
		}
		// Check if it's a taxonomy
		taxes := wp.GetCustomTaxonomies()
		for _, tax := range taxes {
			if tax.Name == atts.Only {
				html = renderTaxonomyItems(wp, atts.DisplayTitle, nofollow, tax) + copyrightLink
				return wrapContainer(html)
			}
		}
	}

	return wrapContainer(html)
}

func wrapContainer(html string) string {
	return `<div class="wsp-container">` + html + `</div>`
}

func nofollowAttr(nofollow bool) string {
	if nofollow {
		return ` rel="nofollow"`
	}
	return ""
}

func renderPages(wp Wp, showTitle, privateOnly, nofollow bool, exclude, sort string) string {
	listPages := wp.ListPages(exclude, sort, privateOnly)
	if listPages == "" {
		return ""
	}
	var b strings.Builder
	if showTitle {
		b.WriteString("<h2 class=\"wsp-pages-title\">Pages</h2>\n")
	}
	b.WriteString("<ul class=\"wsp-pages-list\">\n")
	if nofollow {
		listPages = addNofollowToLinks(listPages)
	}
	b.WriteString(listPages)
	b.WriteString("</ul>\n")
	return b.String()
}

func renderPosts(wp Wp, s *Settings, showTitle, nofollow, displayPostOnce, showCategoryWording bool, exclude, sort, order string) string {
	cats := wp.GetCategories(sort)
	if len(cats) == 0 {
		return ""
	}
	tree := buildCategoryTree(cats, 0)
	var b strings.Builder
	if showTitle {
		b.WriteString("<h2 class=\"wsp-posts-title\">Posts by category</h2>\n")
	}
	seen := map[int]bool{}
	b.WriteString(renderCategoryTree(wp, s, tree, true, displayPostOnce, showCategoryWording, nofollow, exclude, sort, order, seen))
	return b.String()
}

func renderCategories(wp Wp, showTitle, nofollow bool, sort string) string {
	cats := wp.GetCategories(sort)
	if len(cats) == 0 {
		return ""
	}
	nf := nofollowAttr(nofollow)
	var b strings.Builder
	if showTitle {
		b.WriteString("<h2 class=\"wsp-categories-title\">Categories</h2>\n")
	}
	b.WriteString("<ul class=\"wsp-categories-list\">\n")
	for _, cat := range cats {
		b.WriteString("\t<li><a href=\"")
		b.WriteString(wp.GetCategoryLink(cat.CatID))
		b.WriteString("\"")
		b.WriteString(nf)
		b.WriteString(">")
		b.WriteString(EscHTML(cat.Name))
		b.WriteString("</a></li>\n")
	}
	b.WriteString("</ul>\n")
	return b.String()
}

func renderTags(wp Wp, showTitle, nofollow bool) string {
	tags := wp.GetTags()
	if len(tags) == 0 {
		return ""
	}
	nf := nofollowAttr(nofollow)
	var b strings.Builder
	if showTitle {
		b.WriteString("<h2 class=\"wsp-tags-title\">Tags</h2>\n")
	}
	b.WriteString("<ul class=\"wsp-tags-list\">\n")
	for _, tag := range tags {
		b.WriteString("\t<li><a href=\"")
		b.WriteString(wp.GetTagLink(tag.TermID))
		b.WriteString("\"")
		b.WriteString(nf)
		b.WriteString(">")
		b.WriteString(EscHTML(tag.Name))
		b.WriteString("</a></li>\n")
	}
	b.WriteString("</ul>\n")
	return b.String()
}

func renderArchives(wp Wp, showTitle, nofollow bool) string {
	archives := wp.GetArchives()
	if archives == "" {
		return ""
	}
	var b strings.Builder
	if showTitle {
		b.WriteString("<h2 class=\"wsp-archives-title\">Archives</h2>\n")
	}
	b.WriteString("<ul class=\"wsp-archives-list\">\n")
	b.WriteString(archives)
	b.WriteString("</ul>\n")
	return b.String()
}

func renderAuthors(wp Wp, showTitle, nofollow bool, sort string) string {
	authors := wp.GetAuthors(sort)
	if authors == "" {
		return ""
	}
	var b strings.Builder
	if showTitle {
		b.WriteString("<h2 class=\"wsp-authors-title\">Authors</h2>\n")
	}
	b.WriteString("<ul class=\"wsp-authors-list\">\n")
	b.WriteString(authors)
	b.WriteString("</ul>\n")
	return b.String()
}

func renderCPTItems(wp Wp, showTitle, nofollow bool, cpt PostTypeInfo, exclude, sort string) string {
	posts := wp.GetPostsByType(cpt.Name, exclude, sort)
	if len(posts) == 0 {
		return ""
	}
	nf := nofollowAttr(nofollow)
	var b strings.Builder
	if showTitle {
		b.WriteString("<h2 class=\"wsp-")
		b.WriteString(EscAttr(cpt.Name))
		b.WriteString("s-title\">")
		b.WriteString(cpt.Label)
		b.WriteString("</h2>\n")
	}
	b.WriteString("<ul class=\"wsp-")
	b.WriteString(EscAttr(cpt.Name))
	b.WriteString("s-list\">\n")
	for _, p := range posts {
		b.WriteString("<li><a href=\"")
		b.WriteString(wp.GetPermalink(p.ID))
		b.WriteString("\"")
		b.WriteString(nf)
		b.WriteString(">")
		b.WriteString(EscHTML(p.Title))
		b.WriteString("</a></li>\n")
	}
	b.WriteString("</ul>\n")
	return b.String()
}

func renderTaxonomyItems(wp Wp, showTitle, nofollow bool, tax TaxonomyInfo) string {
	terms := wp.GetTerms(tax.Name)
	if len(terms) == 0 {
		return ""
	}
	nf := nofollowAttr(nofollow)
	var b strings.Builder
	if showTitle {
		b.WriteString("<h2 class=\"wsp-")
		b.WriteString(EscAttr(tax.Name))
		b.WriteString("s-title\">")
		b.WriteString(tax.Label)
		b.WriteString("</h2>\n")
	}
	b.WriteString("<ul class=\"wsp-")
	b.WriteString(EscAttr(tax.Name))
	b.WriteString("s-list\">\n")
	for _, t := range terms {
		b.WriteString("<li><a href=\"")
		b.WriteString(wp.GetTermLink(t.TermID, tax.Name))
		b.WriteString("\"")
		b.WriteString(nf)
		b.WriteString(">")
		b.WriteString(EscHTML(t.Name))
		b.WriteString("</a></li>\n")
	}
	b.WriteString("</ul>\n")
	return b.String()
}

func renderFull(wp Wp, s *Settings, atts ShortcodeAtts, nofollow, displayPostOnce bool, exclude string) string {
	var b strings.Builder
	if !s.ExcludeCPTPage {
		b.WriteString(renderPages(wp, atts.DisplayTitle, atts.OnlyPrivate, nofollow, exclude, atts.Sort))
	}
	if !s.ExcludeCPTPost {
		b.WriteString(renderPosts(wp, s, atts.DisplayTitle, nofollow, displayPostOnce, atts.DisplayCategoryTitleWording, exclude, atts.Sort, atts.Order))
	}
	// Custom post types
	cpts := wp.GetCustomPostTypes()
	for _, cpt := range cpts {
		if wp.GetOption("wsp_exclude_cpt_"+cpt.Name) != "1" {
			b.WriteString(renderCPTItems(wp, atts.DisplayTitle, nofollow, cpt, exclude, ""))
		}
	}
	// Custom taxonomies
	taxes := wp.GetCustomTaxonomies()
	for _, tax := range taxes {
		if wp.GetOption("wsp_exclude_taxonomy_"+tax.Name) != "1" {
			b.WriteString(renderTaxonomyItems(wp, atts.DisplayTitle, nofollow, tax))
		}
	}
	if !s.ExcludeCPTArchive {
		b.WriteString(renderArchives(wp, atts.DisplayTitle, nofollow))
	}
	if !s.ExcludeCPTAuthor {
		b.WriteString(renderAuthors(wp, atts.DisplayTitle, nofollow, atts.Sort))
	}
	return b.String()
}

// categoryNode is a category with its children for hierarchical display.
type categoryNode struct {
	Category
	Children []categoryNode
}

func buildCategoryTree(cats []Category, parent int) []categoryNode {
	var nodes []categoryNode
	for _, c := range cats {
		if c.Parent == parent {
			node := categoryNode{Category: c}
			node.Children = buildCategoryTree(cats, c.CatID)
			nodes = append(nodes, node)
		}
	}
	return nodes
}

func renderCategoryTree(wp Wp, s *Settings, nodes []categoryNode, useUL, displayPostOnce, showCategoryWording, nofollow bool, exclude, sort, order string, seen map[int]bool) string {
	if len(nodes) == 0 {
		return ""
	}
	nf := nofollowAttr(nofollow)
	var b strings.Builder
	if useUL {
		b.WriteString("<ul class=\"wsp-posts-list\">\n")
	}
	for _, node := range nodes {
		catLink := `<a href="` + wp.GetCategoryLink(node.CatID) + `"` + nf + `>` + EscHTML(node.Name) + `</a>`
		catDisplay := catLink
		if showCategoryWording {
			catDisplay = "Category: " + catLink
		}
		b.WriteString("\t<li><strong class=\"wsp-category-title\">")
		b.WriteString(catDisplay)
		b.WriteString("</strong>\n")

		postHTML := renderPostsByCategory(wp, s, node.CatID, displayPostOnce, nofollow, exclude, sort, order, seen)
		childHTML := renderCategoryTree(wp, s, node.Children, false, displayPostOnce, showCategoryWording, nofollow, exclude, sort, order, seen)

		if postHTML != "" || childHTML != "" {
			b.WriteString("<ul class=\"wsp-posts-list\">")
			b.WriteString(postHTML)
			b.WriteString(childHTML)
			b.WriteString("</ul>")
		}
		b.WriteString("</li>\n")
	}
	if useUL {
		b.WriteString("</ul>\n")
	}
	return b.String()
}

func renderPostsByCategory(wp Wp, s *Settings, catID int, displayPostOnce, nofollow bool, exclude, sort, order string, seen map[int]bool) string {
	posts := wp.GetPostsByCategory(catID, exclude, sort, order)
	if len(posts) == 0 {
		return ""
	}
	template := s.PostsByCategory
	var b strings.Builder
	for _, p := range posts {
		if s.ExcludePasswordProtected && p.Password != "" {
			continue
		}
		if displayPostOnce && seen[p.ID] {
			continue
		}
		if seen != nil {
			seen[p.ID] = true
		}
		expanded := ExpandTemplate(template, wp, p.ID)
		b.WriteString("\t\t<li class=\"wsp-post\">")
		b.WriteString(expanded)
		b.WriteString("</li>\n")
	}
	return b.String()
}

func addNofollowToLinks(html string) string {
	return strings.ReplaceAll(html, "<a href=", `<a rel="nofollow" href=`)
}
