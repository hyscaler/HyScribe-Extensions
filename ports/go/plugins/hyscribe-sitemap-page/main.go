// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Sitemap Page: WP Sitemap Page 1.9.6's HTML sitemap shortcode and
// its settings page. The plugin's own logic is in package sp; this file wires
// it to the host.
//
// SDK 0.8 wires: activation (defaults), the settings page under
// Settings > WP Sitemap Page, the plugin row meta links, and the
// [wp_sitemap_page] shortcode. The shortcode's data calls (wp_list_pages,
// get_categories, get_posts, get_tags, wp_get_archives, wp_list_authors,
// get_post_types, get_taxonomies, get_terms) are not served by the host
// to plugins, so the sitemap renders empty until the SDK adds them.
package main

import (
	"hyscribe-sitemap-page/hs"
	"hyscribe-sitemap-page/sp"
)

const (
	pluginFile = "wp-sitemap-page/wp-sitemap-page.php"
	pageHook   = "settings_page_" + sp.PageSlug
)

const (
	cbShortcode uint32 = iota
	cbPluginMeta
	cbPage
	cbLoad
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:     register,
		Activate: activate,
		Callbacks: []hs.Callback{
			cbShortcode:  shortcode,
			cbPluginMeta: pluginMeta,
			cbPage:       page,
			cbLoad:       load,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddShortcode("wp_sitemap_page", cbShortcode) },
		func() error { return hs.AddFilter("plugin_row_meta", cbPluginMeta, 10, 2) },
		func() error {
			return hs.AddOptionsPage(
				"WP Sitemap Page", "WP Sitemap Page",
				"administrator", sp.PageSlug, cbPage,
			)
		},
		func() error { return hs.AddAction("load-"+pageHook, cbLoad, 10, 0) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// hostWp implements sp.Wp through SDK host calls.
type hostWp struct{}

func (h hostWp) fromHost(v hs.Value) string {
	switch v.F0 {
	case hs.KindText:
		return v.F3
	case hs.KindJSON:
		return v.F3
	case hs.KindInt:
		return intStr64(v.F1)
	case hs.KindBool:
		if v.F1 != 0 {
			return "1"
		}
		return ""
	case hs.KindFloat:
		return intStr64(int64(v.F2))
	}
	return ""
}

func (h hostWp) text(name string, args ...hs.Value) string {
	v, err := hs.Get(name, args...)
	if err != nil {
		return ""
	}
	return h.fromHost(v)
}

func (h hostWp) ListPages(exclude, sort string, privateOnly bool) string {
	args := `{"title_li":"","echo":"0"`
	if exclude != "" {
		args += `,"exclude":` + sp.JSONString(exclude)
	}
	if sort != "" {
		args += `,"sort_column":` + sp.JSONString(sort)
	}
	if privateOnly {
		args += `,"post_status":"private"`
	}
	args += `}`
	return h.text("wp_list_pages", hs.JSON(args))
}

func (h hostWp) GetCategories(orderby string) []sp.Category {
	args := `{}`
	if orderby != "" {
		args = `{"orderby":` + sp.JSONString(orderby) + `}`
	}
	raw := h.text("get_categories", hs.JSON(args))
	return parseCategoriesJSON(raw)
}

func (h hostWp) GetPostsByCategory(catID int, exclude, sort, order string) []sp.Post {
	args := `{"numberposts":999999,"cat":` + intStr(catID)
	if exclude != "" {
		args += `,"exclude":` + sp.JSONString(exclude)
	}
	if sort != "" {
		args += `,"orderby":` + sp.JSONString(sort)
	}
	if order != "" {
		args += `,"order":` + sp.JSONString(order)
	}
	args += `}`
	raw := h.text("get_posts", hs.JSON(args))
	return parsePostsJSON(raw)
}

func (h hostWp) GetPermalink(postID int) string {
	return h.text("get_permalink", hs.Int(int64(postID)))
}

func (h hostWp) GetTitle(postID int) string {
	return h.text("get_the_title", hs.Int(int64(postID)))
}

func (h hostWp) GetTime(format string, postID int) string {
	return h.text("get_the_time", hs.Text(format), hs.Int(int64(postID)))
}

func (h hostWp) GetPostCategory(postID int) string {
	raw := h.text("get_the_category", hs.Int(int64(postID)))
	// Returns a JSON array of category objects; get the first one's name.
	cats := parseCategoriesJSON(raw)
	if len(cats) > 0 {
		return cats[0].Name
	}
	return ""
}

func (h hostWp) GetCategoryLink(catID int) string {
	return h.text("get_category_link", hs.Int(int64(catID)))
}

func (h hostWp) GetArchives() string {
	return h.text("wp_get_archives", hs.JSON(`{"echo":0}`))
}

func (h hostWp) GetAuthors(sort string) string {
	args := `{"echo":0`
	if sort != "" {
		args += `,"orderby":` + sp.JSONString(sort)
	}
	args += `}`
	return h.text("wp_list_authors", hs.JSON(args))
}

func (h hostWp) GetTags() []sp.Tag {
	raw := h.text("get_tags", hs.JSON(`{}`))
	return parseTagsJSON(raw)
}

func (h hostWp) GetTagLink(tagID int) string {
	return h.text("get_tag_link", hs.Int(int64(tagID)))
}

func (h hostWp) GetCustomPostTypes() []sp.PostTypeInfo {
	raw := h.text("get_post_types", hs.JSON(`{"public":true,"_builtin":false}`), hs.Text("objects"))
	return parsePostTypesJSON(raw)
}

func (h hostWp) GetPostsByType(postType, exclude, sort string) []sp.Post {
	args := `{"post_type":` + sp.JSONString(postType) + `,"posts_per_page":999999,"suppress_filters":0`
	if exclude != "" {
		args += `,"exclude":` + sp.JSONString(exclude)
	}
	if sort != "" {
		args += `,"orderby":` + sp.JSONString(sort)
	}
	args += `}`
	raw := h.text("get_posts", hs.JSON(args))
	return parsePostsJSON(raw)
}

func (h hostWp) GetCustomTaxonomies() []sp.TaxonomyInfo {
	raw := h.text("get_taxonomies", hs.JSON(`{"public":true,"_builtin":false}`))
	return parseTaxonomiesJSON(raw)
}

func (h hostWp) GetTerms(taxonomy string) []sp.Term {
	raw := h.text("get_terms", hs.JSON(`[`+sp.JSONString(taxonomy)+`]`), hs.JSON(`{}`))
	return parseTermsJSON(raw)
}

func (h hostWp) GetTermLink(termID int, taxonomy string) string {
	return h.text("get_term_link", hs.Int(int64(termID)), hs.Text(taxonomy))
}

func (h hostWp) GetOption(name string) string {
	if v, ok := hs.GetOption(name); ok {
		return h.fromHost(v)
	}
	return ""
}

// shortcode handles [wp_sitemap_page].
func shortcode(args []hs.Value) (hs.Value, error) {
	wp := hostWp{}
	s := sp.ReadSettings(wp)

	atts := map[string]string{}
	if len(args) > 0 {
		atts = sp.ParsePostData(wp.fromHost(args[0]))
	}
	parsed := sp.ParseShortcodeAtts(atts)
	html := sp.GenerateSitemap(wp, &s, parsed)
	return hs.Text(html), nil
}

// pluginMeta adds Settings and Donate links to the plugin row.
func pluginMeta(args []hs.Value) (hs.Value, error) {
	raw := ""
	if len(args) > 0 {
		raw = hostWp{}.fromHost(args[0])
	}
	file := ""
	if len(args) > 1 {
		file = hostWp{}.fromHost(args[1])
	}
	if file != pluginFile {
		if raw == "" {
			return hs.JSON("[]"), nil
		}
		return hs.JSON(raw), nil
	}
	link := jsonEsc(sp.SettingsLink())
	if raw == "" || raw == "{}" || raw == "[]" {
		return hs.JSON(`{"settings":"` + link + `"}`), nil
	}
	// Prepend: the original uses array_unshift, so Settings comes first.
	if len(raw) > 1 && raw[len(raw)-1] == '}' {
		return hs.JSON(`{"settings":"` + link + `",` + raw[1:]), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == ']' {
		return hs.JSON(`["` + link + `",` + raw[1:]), nil
	}
	return hs.JSON(`{"settings":"` + link + `"}`), nil
}

func jsonEsc(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			out = append(out, '\\', '"')
		case '\\':
			out = append(out, '\\', '\\')
		case '\n':
			out = append(out, '\\', 'n')
		default:
			out = append(out, s[i])
		}
	}
	return string(out)
}

var saved string

func load([]hs.Value) (hs.Value, error) {
	if !hs.Can("administrator") {
		return hs.Null(), nil
	}
	raw := hs.PostJSON()
	if raw == "" || raw == "{}" {
		return hs.Null(), nil
	}
	// Verify nonce: abort the save when the check fails.
	wp := hostWp{}
	nonceVal, _ := hs.Get("check_admin_referer", hs.Text(sp.NonceName), hs.Text("_wpnonce"))
	if wp.fromHost(nonceVal) == "" {
		return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
	}
	post := sp.ParsePostData(raw)
	opts := sp.SaveSettings(post)
	if opts == nil {
		return hs.Null(), nil
	}
	for name, val := range opts {
		if err := hs.UpdateOption(name, hs.Text(val)); err != nil {
			return hs.Null(), err
		}
	}
	saved = "saved"
	return hs.Null(), nil
}

func page([]hs.Value) (hs.Value, error) {
	wp := hostWp{}
	s := sp.ReadSettings(wp)

	tab := "main"
	getParams := sp.ParsePostData(hs.GetJSON())
	if t, ok := getParams["tab"]; ok && t != "" {
		tab = t
	}

	cpts := wp.GetCustomPostTypes()
	taxes := wp.GetCustomTaxonomies()
	nonceField := hs.NonceField(sp.NonceName)
	html := sp.RenderPage(&s, saved, nonceField, tab, cpts, taxes)
	saved = ""
	return hs.Text(html), nil
}

func activate() error {
	if _, ok := hs.GetOption(sp.OptPostsByCategory); ok {
		return nil
	}
	d := sp.DefaultSettings()
	if err := hs.AddOption(sp.OptPostsByCategory, hs.Text(d.PostsByCategory)); err != nil {
		return err
	}
	if err := hs.AddOption(sp.OptExcludeCPTArchive, hs.Text("1")); err != nil {
		return err
	}
	return hs.AddOption(sp.OptExcludeCPTAuthor, hs.Text("1"))
}

// JSON parsing helpers for host responses.

func parseCategoriesJSON(raw string) []sp.Category {
	// Expects JSON array of objects with cat_ID/term_id, name, parent
	var cats []sp.Category
	raw = trimBrackets(raw)
	if raw == "" {
		return nil
	}
	for _, obj := range splitJSONArray(raw) {
		m := sp.ParsePostData(obj)
		catID := 0
		if v, ok := m["cat_ID"]; ok {
			catID = parseInt(v)
		} else if v, ok := m["term_id"]; ok {
			catID = parseInt(v)
		}
		name := m["name"]
		parent := parseInt(m["parent"])
		if catID > 0 && name != "" {
			cats = append(cats, sp.Category{CatID: catID, Name: name, Parent: parent})
		}
	}
	return cats
}

func parsePostsJSON(raw string) []sp.Post {
	var posts []sp.Post
	raw = trimBrackets(raw)
	if raw == "" {
		return nil
	}
	for _, obj := range splitJSONArray(raw) {
		m := sp.ParsePostData(obj)
		id := parseInt(m["ID"])
		title := m["post_title"]
		if id > 0 {
			posts = append(posts, sp.Post{ID: id, Title: title})
		}
	}
	return posts
}

func parseTagsJSON(raw string) []sp.Tag {
	var tags []sp.Tag
	raw = trimBrackets(raw)
	if raw == "" {
		return nil
	}
	for _, obj := range splitJSONArray(raw) {
		m := sp.ParsePostData(obj)
		id := parseInt(m["term_id"])
		name := m["name"]
		if id > 0 && name != "" {
			tags = append(tags, sp.Tag{TermID: id, Name: name})
		}
	}
	return tags
}

func parsePostTypesJSON(raw string) []sp.PostTypeInfo {
	// Could be JSON object keyed by name or JSON array
	var pts []sp.PostTypeInfo
	m := sp.ParsePostData(raw)
	for name, val := range m {
		inner := sp.ParsePostData(val)
		label := inner["label"]
		if label == "" {
			label = name
		}
		pts = append(pts, sp.PostTypeInfo{Name: name, Label: label})
	}
	return pts
}

func parseTaxonomiesJSON(raw string) []sp.TaxonomyInfo {
	var taxes []sp.TaxonomyInfo
	m := sp.ParsePostData(raw)
	for name, val := range m {
		inner := sp.ParsePostData(val)
		label := inner["label"]
		if label == "" {
			label = val
		}
		taxes = append(taxes, sp.TaxonomyInfo{Name: name, Label: label})
	}
	return taxes
}

func parseTermsJSON(raw string) []sp.Term {
	var terms []sp.Term
	raw = trimBrackets(raw)
	if raw == "" {
		return nil
	}
	for _, obj := range splitJSONArray(raw) {
		m := sp.ParsePostData(obj)
		id := parseInt(m["term_id"])
		name := m["name"]
		if id > 0 && name != "" {
			terms = append(terms, sp.Term{TermID: id, Name: name})
		}
	}
	return terms
}

func trimBrackets(s string) string {
	s = trimWS(s)
	if len(s) >= 2 && s[0] == '[' && s[len(s)-1] == ']' {
		return s[1 : len(s)-1]
	}
	return ""
}

func trimWS(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\n' || s[0] == '\r' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\n' || s[len(s)-1] == '\r' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}

func splitJSONArray(s string) []string {
	var items []string
	depth := 0
	start := 0
	inStr := false
	for i := 0; i < len(s); i++ {
		if inStr {
			if s[i] == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if s[i] == '"' {
				inStr = false
			}
			continue
		}
		switch s[i] {
		case '"':
			inStr = true
		case '{', '[':
			if depth == 0 {
				start = i
			}
			depth++
		case '}', ']':
			depth--
			if depth == 0 {
				items = append(items, s[start:i+1])
			}
		}
	}
	return items
}

func parseInt(s string) int {
	n := 0
	for _, c := range s {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	return n
}

func intStr(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

func intStr64(n int64) string {
	if n == 0 {
		return "0"
	}
	s := ""
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}
