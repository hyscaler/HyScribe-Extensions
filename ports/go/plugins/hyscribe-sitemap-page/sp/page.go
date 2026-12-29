// SPDX-License-Identifier: AGPL-3.0-or-later

package sp

import "strings"

// RenderPage renders the settings page HTML, matching PHP's settings.php.
func RenderPage(s *Settings, saved, nonceField string, tab string, cpts []PostTypeInfo, taxes []TaxonomyInfo) string {
	var b strings.Builder

	if saved != "" {
		b.WriteString(`<div class="updated"><p><strong>Settings saved.</strong></p></div>`)
	}

	b.WriteString(`<div class="wrap">`)
	b.WriteString(`<form method="post">`)
	b.WriteString(`<input type="hidden" name="wsp_save" value="1">`)
	b.WriteString(nonceField)

	b.WriteString(`<div id="icon-options-general" class="icon32"></div>`)
	b.WriteString(`<h2>WP Sitemap Page</h2>`)

	// Tabs
	renderTabs(&b, tab)

	b.WriteString(`<div id="poststuff"><div id="post-body" class="metabox-holder columns-2">`)
	b.WriteString(`<div id="post-body-content"><div class="meta-box-sortables ui-sortable">`)

	switch tab {
	case "about":
		renderAboutTab(&b, cpts, taxes)
	default:
		renderMainTab(&b, s, cpts, taxes)
	}

	b.WriteString(`</div></div>`) // meta-box-sortables, post-body-content

	// Sidebar
	renderSidebar(&b)

	b.WriteString(`</div>`) // post-body

	if tab != "about" {
		b.WriteString(`<div><input type="submit" name="submit" class="button button-primary" value="Save Changes" /></div>`)
	}

	b.WriteString(`</div>`)        // poststuff
	b.WriteString(`</form></div>`) // wrap

	return b.String()
}

func renderTabs(b *strings.Builder, activeTab string) {
	tabs := []struct{ key, label string }{
		{"main", "Settings"},
		{"about", "How to use"},
	}
	b.WriteString(`<h2 class="nav-tab-wrapper">`)
	for _, t := range tabs {
		active := ""
		if t.key == activeTab {
			active = " nav-tab-active"
		}
		b.WriteString(`<a class="nav-tab`)
		b.WriteString(active)
		b.WriteString(`" href="?page=`)
		b.WriteString(PageSlug)
		b.WriteString(`&amp;tab=`)
		b.WriteString(t.key)
		b.WriteString(`">`)
		b.WriteString(t.label)
		b.WriteString(`</a>`)
	}
	b.WriteString(`</h2>`)
}

func renderMainTab(b *strings.Builder, s *Settings, cpts []PostTypeInfo, taxes []TaxonomyInfo) {
	// General settings
	b.WriteString(`<div class="postbox"><h3 class="hndle"><span>General settings</span></h3><div class="inside">`)
	b.WriteString(`<label for="wsp_add_nofollow"><input type="checkbox" name="wsp_add_nofollow" id="wsp_add_nofollow" value="1"`)
	if s.AddNofollow {
		b.WriteString(` checked="checked"`)
	}
	b.WriteString(` /> Add a nofollow attribute to the links.</label>`)
	b.WriteString(`<p class="description">Please be advice to avoid this feature as it may hurt your SEO (Search Engine Optimization), if you don't know what it is.</p>`)
	b.WriteString(`</div></div>`)

	// Customize posts display
	b.WriteString(`<div class="postbox"><h3 class="hndle"><span>Customize the way to display the posts</span></h3><div class="inside">`)
	b.WriteString(`<p>Please choose how you want to display the posts on the sitemap.</p>`)
	b.WriteString(`<ul>`)
	b.WriteString(`<li>{title}: title of the post.</li>`)
	b.WriteString(`<li>{permalink}: URL of the post.</li>`)
	b.WriteString(`<li>{year}: The year of the post, four digits, for example 2004.</li>`)
	b.WriteString(`<li>{monthnum}: Month of the year, for example 05.</li>`)
	b.WriteString(`<li>{day}: Day of the month, for example 28.</li>`)
	b.WriteString(`<li>{hour}: Hour of the day, for example 15.</li>`)
	b.WriteString(`<li>{minute}: Minute of the hour, for example 43.</li>`)
	b.WriteString(`<li>{second}: Second of the minute, for example 33.</li>`)
	b.WriteString(`<li>{post_id}: The unique ID # of the post, for example 423.</li>`)
	b.WriteString(`<li>{category}: Category name.</li>`)
	b.WriteString(`</ul>`)
	b.WriteString(`<table class="form-table"><tbody><tr valign="top">`)
	b.WriteString(`<th scope="row"><label for="wsp_posts_by_category">How to display the posts</label></th>`)
	b.WriteString(`<td><textarea name="wsp_posts_by_category" id="wsp_posts_by_category" rows="2" cols="50" class="large-text code">`)
	b.WriteString(EscHTML(s.PostsByCategory))
	b.WriteString(`</textarea></td></tr>`)
	// Display multiple times
	b.WriteString(`<tr><th scope="row">Displayed multiple times</th><td>`)
	b.WriteString(`<label for="wsp_is_display_post_multiple_time"><input type="checkbox" name="wsp_is_display_post_multiple_time" id="wsp_is_display_post_multiple_time" value="1"`)
	if s.DisplayPostMultipleTime {
		b.WriteString(` checked="checked"`)
	}
	b.WriteString(` /> Displayed in each category if posts are in multiples categories.</label>`)
	b.WriteString(`</td></tr></tbody></table></div></div>`)

	// Exclude section
	b.WriteString(`<div class="postbox"><h3 class="hndle"><span>Exclude from traditional sitemap</span></h3><div class="inside">`)
	b.WriteString(`<table class="form-table"><tbody>`)
	// Exclude pages by ID
	b.WriteString(`<tr><th scope="row"><label for="wsp_exclude_pages">Exclude pages</label></th>`)
	b.WriteString(`<td><input type="text" class="large-text code" name="wsp_exclude_pages" id="wsp_exclude_pages" value="`)
	b.WriteString(EscAttr(s.ExcludePages))
	b.WriteString(`" /><p class="description">Just add the IDs, separated by a comma, of the pages you want to exclude.</p></td></tr>`)
	// Exclude CPTs
	b.WriteString(`<tr><th scope="row">Exclude Custom Post Type</th><td>`)
	renderCheckbox(b, "wsp_exclude_cpt_page", "Page", s.ExcludeCPTPage)
	renderCheckbox(b, "wsp_exclude_cpt_post", "Post", s.ExcludeCPTPost)
	renderCheckbox(b, "wsp_exclude_cpt_archive", "Archive", s.ExcludeCPTArchive)
	renderCheckbox(b, "wsp_exclude_cpt_author", "Author", s.ExcludeCPTAuthor)
	for _, cpt := range cpts {
		renderCheckbox(b, "wsp_exclude_cpt_"+cpt.Name, cpt.Label, s.ExcludedCPTs[cpt.Name])
	}
	b.WriteString(`</td></tr>`)
	// Exclude taxonomies
	if len(taxes) > 0 {
		b.WriteString(`<tr><th scope="row">Exclude taxonomies</th><td>`)
		for _, tax := range taxes {
			renderCheckbox(b, "wsp_exclude_taxonomy_"+tax.Name, tax.Label, s.ExcludedTaxonomies[tax.Name])
		}
		b.WriteString(`</td></tr>`)
	}
	// Password protected
	b.WriteString(`<tr><th scope="row">Password protected</th><td>`)
	renderCheckbox(b, "wsp_is_exclude_password_protected", "Exclude content protected by password", s.ExcludePasswordProtected)
	b.WriteString(`</td></tr>`)
	b.WriteString(`</tbody></table></div></div>`)

	// Copyright
	b.WriteString(`<div class="postbox"><h3 class="hndle"><span>Display the plugin link</span></h3><div class="inside">`)
	b.WriteString(`<label for="wsp_is_display_copyright"><input type="checkbox" name="wsp_is_display_copyright" id="wsp_is_display_copyright" value="1"`)
	if s.DisplayCopyright {
		b.WriteString(` checked="checked"`)
	}
	b.WriteString(` /> Display the plugin name with a link at the bottom of the sitemap.</label>`)
	b.WriteString(`</div></div>`)
}

func renderCheckbox(b *strings.Builder, name, label string, checked bool) {
	b.WriteString(`<div><label for="`)
	b.WriteString(EscAttr(name))
	b.WriteString(`"><input type="checkbox" name="`)
	b.WriteString(EscAttr(name))
	b.WriteString(`" id="`)
	b.WriteString(EscAttr(name))
	b.WriteString(`" value="1"`)
	if checked {
		b.WriteString(` checked="checked"`)
	}
	b.WriteString(` /> `)
	b.WriteString(EscHTML(label))
	b.WriteString(`</label></div>`)
}

func renderAboutTab(b *strings.Builder, cpts []PostTypeInfo, taxes []TaxonomyInfo) {
	b.WriteString(`<div class="postbox"><h3 class="hndle"><span>How to use</span></h3><div class="inside">`)
	b.WriteString(`<p>You can use any of the following shortcodes in the content of your pages (or posts) to display a dynamic sitemap.</p>`)
	b.WriteString(`<ul>`)
	b.WriteString(`<li><strong>[wp_sitemap_page]</strong> To display a traditionnal sitemap</li>`)
	b.WriteString(`<li><strong>[wp_sitemap_page only="page"]</strong> To display the pages</li>`)
	b.WriteString(`<li><strong>[wp_sitemap_page only="page" sort="menu_order"]</strong> To display the pages sorted by menu order</li>`)
	b.WriteString(`<li><strong>[wp_sitemap_page only="post"]</strong> To display the posts by category</li>`)
	b.WriteString(`<li><strong>[wp_sitemap_page only="category"]</strong> To display the categories</li>`)
	b.WriteString(`<li><strong>[wp_sitemap_page only="tag"]</strong> To display the tags</li>`)
	b.WriteString(`<li><strong>[wp_sitemap_page only="archive"]</strong> To display the archives</li>`)
	b.WriteString(`<li><strong>[wp_sitemap_page only="author"]</strong> To display the authors</li>`)
	for _, cpt := range cpts {
		b.WriteString(`<li><strong>[wp_sitemap_page only="`)
		b.WriteString(EscHTML(cpt.Name))
		b.WriteString(`"]</strong> To display the `)
		b.WriteString(EscHTML(cpt.Label))
		b.WriteString(`</li>`)
	}
	for _, tax := range taxes {
		b.WriteString(`<li><strong>[wp_sitemap_page only="`)
		b.WriteString(EscHTML(tax.Name))
		b.WriteString(`"]</strong> To display the `)
		b.WriteString(EscHTML(tax.Label))
		b.WriteString(`</li>`)
	}
	b.WriteString(`<li><strong>[wp_sitemap_page display_title="false"]</strong> To display a sitemap without the title</li>`)
	b.WriteString(`<li><strong>[wp_sitemap_page only_private="true"]</strong> Display only the private pages</li>`)
	b.WriteString(`</ul></div></div>`)
}

func renderSidebar(b *strings.Builder) {
	b.WriteString(`<div id="postbox-container-1" class="postbox-container"><div class="meta-box-sortables">`)
	b.WriteString(`<div class="postbox"><h3 class="hndle"><span>About</span></h3>`)
	b.WriteString(`<div style="padding:0 5px;"><p>WP Sitemap Page plugin for HyScribe.</p></div>`)
	b.WriteString(`</div></div></div>`)
}
