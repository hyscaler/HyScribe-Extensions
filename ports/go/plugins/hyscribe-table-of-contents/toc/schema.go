// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

// Schema is ez_toc_schema_sitenav_creator(), on wp_head: the headings as
// SiteNavigationElement items in JSON-LD, the post processed without
// the_content.
func (pl *Plugin) Schema() string {
	o := pl.Opts
	if !LooseEqual(o.Get("schema_sitenav_checkbox", false), true) || o.Has("schema_sitenav_yoast_compat") {
		return ""
	}
	if !pl.ScriptsEligible() && !pl.StickyEligible() {
		return ""
	}
	post := pl.Get(pl.Host.TheID(), "", true)
	if post == nil {
		return ""
	}
	items := post.TitleIDs()
	if len(items) == 0 {
		return ""
	}
	permalink := pl.Host.Permalink(pl.Host.TheID())
	graph := make([]any, 0, len(items))
	for _, item := range items {
		m := NewMap()
		m.Set("@context", "https://schema.org")
		m.Set("@type", "SiteNavigationElement")
		m.Set("@id", "#ez-toc")
		m.Set("name", StripAllTags(item.Title))
		m.Set("url", permalink+"#"+item.ID)
		graph = append(graph, m)
	}
	schema := NewMap()
	schema.Set("@context", "https://schema.org")
	schema.Set("@graph", graph)
	return `<script type="application/ld+json" class="ez-toc-schema-markup-output">` + EncodeJSON(schema) + `</script>`
}
