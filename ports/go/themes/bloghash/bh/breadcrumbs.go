// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import (
	"sort"
	"strings"
)

// inc/breadcrumbs.php: Bloghash_Breadcrumb_Trail, Justin Tadlock's
// Breadcrumb Trail. Yoast SEO, SEOPress and Rank Math are plugins whose
// functions never exist here, so their trails are never taken.

func init() {
	filter("bloghash_breadcrumb_trail_items", 10, 2, func(a []V) V { return breadcrumbTrailItems(a[0]) })
	action("bloghash_main_start", 10, 0, func([]V) { breadcrumbAfterHeaderOutput() })
	action("bloghash_page_header_end", 10, 0, func([]V) { breadcrumbPageHeaderOutput() })
}

// breadcrumbTrailItems is bloghash_breadcrumb_trail_items(): the posts page
// second on a single post when the site has a static front page.
func breadcrumbTrailItems(items V) V {
	if !is("is_singular", S("post")) {
		return items
	}
	pageForPosts := optionValue("page_for_posts")
	frontPage := optionValue("page_on_front")
	if !Truthy(pageForPosts) || !Truthy(frontPage) {
		return items
	}
	link := sprintf(`<a href="%s">%s</a>`, escURLValue(get("get_permalink", pageForPosts).String()), EscHTML(get("get_the_title", pageForPosts).String()))
	// array_splice( $items, 1, 0, $link ) renumbers the keys.
	out := NewArray()
	for i, v := range items.Values() {
		if i == 1 {
			out.Push(S(link))
		}
		out.Push(v)
	}
	if items.Len() < 2 {
		out.Push(S(link))
	}
	return out
}

// breadcrumbTrail is bloghash_breadcrumb_trail( $args ): the trail printed,
// or answered when $args['echo'] is false.
func breadcrumbTrail(args V) string {
	// A plugin's trail object cannot stand in for the port's.
	applyFilters("bloghash_breadcrumb_trail_object", none, args)
	return newBreadcrumbTrail(args).trail()
}

// breadcrumb is bloghash_breadcrumb( $args ).
func breadcrumb(args V) {
	args = ParseArgs(args, Map("container_before", "", "container_after", ""))
	w(ctx("wp_kses_post", S(args.Get("container_before").String())).String())
	breadcrumbTrail(Map("show_browse", false))
	w(ctx("wp_kses_post", S(args.Get("container_after").String())).String())
}

// hasBreadcrumbs is bloghash_has_breadcrumbs( $post_id ).
func hasBreadcrumbs(postID V) bool {
	if !Truthy(postID) {
		postID = getTheID()
	}
	display := opt("breadcrumbs_enable")
	if Truthy(display) && isSectionDisabled(opt("breadcrumbs_hide_on"), postID) {
		display = B(false)
	}
	if Truthy(display) && Truthy(postID) && Truthy(postMeta(postID, "bloghash_disable_breadcrumbs")) {
		display = B(false)
	}
	return Truthy(applyFilters("bloghash_has_breadcrumbs", display, postID))
}

// pageHeaderHasBreadcrumbs is bloghash_page_header_has_breadcrumbs( $post_id ).
func pageHeaderHasBreadcrumbs(postID V) bool {
	return hasBreadcrumbs(postID) && opt("breadcrumbs_position").Is("in-page-header")
}

// breadcrumbAfterHeaderOutput is bloghash_breadcrumb_after_header_output().
func breadcrumbAfterHeaderOutput() {
	if !opt("breadcrumbs_position").Is("below-header") || !hasBreadcrumbs(I(0)) {
		return
	}
	alignment := "bloghash-text-align-" + optS("breadcrumbs_alignment")
	breadcrumb(Map(
		"container_before", `<div class="bloghash-breadcrumbs"><div class="bloghash-container `+alignment+`">`,
		"container_after", "</div></div>",
	))
}

// breadcrumbPageHeaderOutput is bloghash_breadcrumb_page_header_output().
func breadcrumbPageHeaderOutput() {
	if !pageHeaderHasBreadcrumbs(I(0)) {
		return
	}
	before := `<div class="bloghash-breadcrumbs">`
	if is("is_singular", S("post")) {
		before = `<div class="bloghash-container bloghash-breadcrumbs">`
	}
	breadcrumb(Map("container_before", before, "container_after", "</div>"))
}

// breadcrumbTrailObject is a Bloghash_Breadcrumb_Trail.
type breadcrumbTrailObject struct {
	items        V
	args         V
	labels       V
	postTaxonomy V
}

func newBreadcrumbTrail(args V) *breadcrumbTrailObject {
	defaults := Map(
		"container", "nav",
		"before", "",
		"after", "",
		"browse_tag", "h2",
		"list_tag", "ul",
		"item_tag", "li",
		"show_on_front", true,
		"network", false,
		"show_title", true,
		"show_browse", true,
		"labels", NewArray(),
		"post_taxonomy", NewArray(),
		"echo", true,
	)
	t := &breadcrumbTrailObject{items: NewArray()}
	t.args = applyFilters("bloghash_breadcrumb_trail_args", ParseArgs(args, defaults))
	t.setLabels()
	t.setPostTaxonomy()
	t.addItems()
	return t
}

func (t *breadcrumbTrailObject) arg(key string, want V) bool { return Same(t.args.Get(key), want) }

func (t *breadcrumbTrailObject) showTitle() bool { return t.arg("show_title", B(true)) }

func (t *breadcrumbTrailObject) push(item string) { t.items.Push(S(item)) }

func (t *breadcrumbTrailObject) label(key string) string { return t.labels.Get(key).String() }

func bcLink(url, text string) string {
	return sprintf(`<a href="%s">%s</a>`, escURLValue(url), text)
}

// trail is trail(): what it prints, or answers when echo is false.
func (t *breadcrumbTrailObject) trail() string {
	out := ""
	count := t.items.Len()
	if count > 0 {
		var b strings.Builder
		if t.arg("show_browse", B(true)) {
			b.WriteString(sprintf(`<%1$s class="trail-browse">%2$s</%1$s>`, bcTagEscape(t.args.Get("browse_tag").String()), t.label("browse")))
		}
		list := bcTagEscape(t.args.Get("list_tag").String())
		itemTag := bcTagEscape(t.args.Get("item_tag").String())
		b.WriteString(sprintf(`<%s class="trail-items" itemscope itemtype="http://schema.org/BreadcrumbList">`, list))
		b.WriteString(`<meta name="numberOfItems" content="` + itoa(int64(count)) + `" />`)
		b.WriteString(`<meta name="itemListOrder" content="Ascending" />`)
		for pos, v := range t.items.Values() {
			pos++
			item := v.String()
			m1, m2, m3, ok := bcMatchLink(item)
			if ok {
				item = bcItemprop(m1 + `<span itemprop="name">` + m2 + `</span>` + m3)
			} else {
				item = `<span><span itemprop="name">` + item + `</span></span>`
			}
			class := "trail-item"
			if pos == 1 && count > 1 {
				class += " trail-begin"
			} else if pos == count {
				class += " trail-end"
			}
			attributes := `itemprop="itemListElement" itemscope itemtype="http://schema.org/ListItem" class="` + class + `"`
			meta := `<meta itemprop="position" content="` + itoa(int64(pos)) + `" />`
			b.WriteString(sprintf(`<%1$s %2$s>%3$s%4$s</%1$s>`, itemTag, attributes, item, meta))
		}
		b.WriteString("</" + list + ">")
		out = sprintf(`<%1$s role="navigation" aria-label="%2$s" class="breadcrumb-trail breadcrumbs" itemprop="breadcrumb">%3$s%4$s%5$s</%1$s>`,
			bcTagEscape(t.args.Get("container").String()), escAttr(t.label("aria_label")),
			t.args.Get("before").String(), b.String(), t.args.Get("after").String())
	}
	out = applyFilters("bloghash_breadcrumb_trail", S(out), t.args).String()
	if t.arg("echo", B(false)) {
		return out
	}
	w(out)
	return ""
}

// bcMatchLink is preg_match( '/(<a.*?>)(.*?)(<\/a>)/i', $item ).
func bcMatchLink(s string) (string, string, string, bool) {
	low := strings.ToLower(s)
	for start := 0; start < len(s); {
		i := strings.Index(low[start:], "<a")
		if i < 0 {
			break
		}
		i += start
		line := len(s)
		if nl := strings.IndexByte(s[i:], '\n'); nl >= 0 {
			line = i + nl
		}
		if j := strings.IndexByte(s[i+2:line], '>'); j >= 0 {
			j += i + 2
			if k := strings.Index(low[j+1:line], "</a>"); k >= 0 {
				k += j + 1
				return s[i : j+1], s[j+1 : k], s[k : k+4], true
			}
		}
		start = i + 1
	}
	return "", "", "", false
}

// bcItemprop is preg_replace( '/(<a.*?)([\'"])>/i', '$1$2 itemprop=$2item$2>', $item ).
func bcItemprop(s string) string {
	low := strings.ToLower(s)
	var b strings.Builder
	at := 0
	for from := 0; from < len(s); {
		i := strings.Index(low[from:], "<a")
		if i < 0 {
			break
		}
		i += from
		found := -1
		for k := i + 2; k+1 < len(s) && s[k] != '\n'; k++ {
			if (s[k] == '"' || s[k] == '\'') && s[k+1] == '>' {
				found = k
				break
			}
		}
		if found < 0 {
			from = i + 1
			continue
		}
		q := string(s[found])
		b.WriteString(s[at : found+1])
		b.WriteString(" itemprop=" + q + "item" + q + ">")
		at = found + 2
		from = at
	}
	b.WriteString(s[at:])
	return b.String()
}

// bcTagEscape is tag_escape().
func bcTagEscape(tag string) string {
	var b strings.Builder
	for i := 0; i < len(tag); i++ {
		c := tag[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == ':' {
			b.WriteByte(c)
		}
	}
	return applyFilters("tag_escape", S(strings.ToLower(b.String())), S(tag)).String()
}

// bcCmp is PHP 8's <=> between two scalars.
func bcCmp(a, b V) int {
	num := func(v V) (float64, bool) {
		switch v.K {
		case Int, Float:
			return v.Float(), true
		case Str:
			return numericString(v.S)
		}
		return 0, false
	}
	if a.K == Null && b.K == Str {
		return strings.Compare("", b.S)
	}
	if b.K == Null && a.K == Str {
		return strings.Compare(a.S, "")
	}
	if a.K == Bool || b.K == Bool || a.K == Null || b.K == Null {
		x, y := 0, 0
		if Truthy(a) {
			x = 1
		}
		if Truthy(b) {
			y = 1
		}
		return x - y
	}
	fa, oka := num(a)
	fb, okb := num(b)
	if oka && okb {
		switch {
		case fa < fb:
			return -1
		case fa > fb:
			return 1
		}
		return 0
	}
	return strings.Compare(a.String(), b.String())
}

func (t *breadcrumbTrailObject) setLabels() {
	defaults := Map(
		"browse", EscHTML(__("Browse:")),
		"aria_label", EscHTML(x("Breadcrumbs", "breadcrumbs aria label")),
		"home", EscHTML(__("Home")),
		"error_404", EscHTML(__("404 Not Found")),
		"archives", EscHTML(__("Archives")),
		"search", EscHTML(__("Search results for: %s")),
		"paged", EscHTML(__("Page %s")),
		"paged_comments", EscHTML(__("Comment Page %s")),
		"archive_minute", EscHTML(__("Minute %s")),
		"archive_week", EscHTML(__("Week %s")),
		"archive_minute_hour", "%s",
		"archive_hour", "%s",
		"archive_day", "%s",
		"archive_month", "%s",
		"archive_year", "%s",
	)
	t.labels = applyFilters("bloghash_breadcrumb_trail_labels", ParseArgs(t.args.Get("labels"), defaults))
}

func (t *breadcrumbTrailObject) setPostTaxonomy() {
	defaults := NewArray()
	if strings.Trim(optionValue("permalink_structure").String(), "/") == "%postname%" {
		defaults.Set("post", S("category"))
	}
	t.postTaxonomy = applyFilters("bloghash_breadcrumb_trail_post_taxonomy", ParseArgs(t.args.Get("post_taxonomy"), defaults))
}

func (t *breadcrumbTrailObject) addItems() {
	if is("is_front_page") {
		t.addFrontPageItems()
	} else {
		t.addNetworkHomeLink()
		t.addSiteHomeLink()
		switch {
		case is("is_home"):
			t.addBlogItems()
		case is("is_singular"):
			t.addSingularItems()
		case is("is_archive"):
			t.addArchiveItems()
		case is("is_search"):
			t.addSearchItems()
		case is("is_404"):
			t.add404Items()
		}
	}
	t.addPagedItems()
	t.items = bcArrayUnique(applyFilters("bloghash_breadcrumb_trail_items", t.items, t.args))
}

func (t *breadcrumbTrailObject) addArchiveItems() {
	switch {
	case is("is_post_type_archive"):
		t.addPostTypeArchiveItems()
		return
	case is("is_category") || is("is_tag") || is("is_tax"):
		t.addTermArchiveItems()
		return
	case is("is_author"):
		t.addUserArchiveItems()
		return
	}
	minute := get("get_query_var", S("minute"))
	switch {
	case Truthy(minute) && Truthy(get("get_query_var", S("hour"))):
		t.addTimeItems("archive_minute_hour", "g:i a", "minute and hour archives time format")
	case Truthy(minute):
		t.addTimeItems("archive_minute", "i", "minute archives time format")
	case Truthy(get("get_query_var", S("hour"))):
		t.addTimeItems("archive_hour", "g a", "hour archives time format")
	case is("is_day"):
		t.addDayArchiveItems()
	case Truthy(get("get_query_var", S("w"))):
		t.addWeekArchiveItems()
	case is("is_month"):
		t.addMonthArchiveItems()
	case is("is_year"):
		t.addYearArchiveItems()
	default:
		t.addDefaultArchiveItems()
	}
}

// bcArrayUnique is array_unique(): the first of equal strings kept, with its key.
func bcArrayUnique(a V) V {
	if !a.IsArray() {
		return a
	}
	out := NewArray()
	seen := map[string]bool{}
	for i, k := range a.A.Keys {
		s := a.A.Vals[i].String()
		if seen[s] {
			continue
		}
		seen[s] = true
		out.Set(k, a.A.Vals[i])
	}
	return out
}

// bcRewriteFront is $wp_rewrite->front: the permalink structure up to its first tag.
func bcRewriteFront() string {
	ps := optionValue("permalink_structure").String()
	if i := strings.IndexByte(ps, '%'); i >= 0 {
		return ps[:i]
	}
	return ""
}

func (t *breadcrumbTrailObject) addRewriteFrontItems() {
	if front := bcRewriteFront(); front != "" && front != "0" {
		t.addPathParents(front)
	}
}

// bcPage is number_format_i18n( absint( get_query_var( $name ) ) ).
func bcPage(name string) string {
	return get("number_format_i18n", I(absint(get("get_query_var", S(name))))).String()
}

func (t *breadcrumbTrailObject) addPagedItems() {
	if is("is_singular") && bcCmp(I(1), get("get_query_var", S("page"))) < 0 && t.showTitle() {
		t.push(sprintf(t.label("paged"), bcPage("page")))
	} else if is("is_singular") && Truthy(optionValue("page_comments")) && bcCmp(I(1), get("get_query_var", S("cpage"))) < 0 {
		t.push(sprintf(t.label("paged_comments"), bcPage("cpage")))
	} else if is("is_paged") && t.showTitle() {
		t.push(sprintf(t.label("paged"), bcPage("paged")))
	}
}

// network is is_multisite() && ! is_main_site() && true === network.
func (t *breadcrumbTrailObject) network() bool {
	return is("is_multisite") && !is("is_main_site") && t.arg("network", B(true))
}

func (t *breadcrumbTrailObject) addNetworkHomeLink() {
	if t.network() {
		t.push(sprintf(`<a href="%s" rel="home">%s</a>`, escURLValue(get("network_home_url").String()), t.label("home")))
	}
}

// bcUserTrailingslashit is user_trailingslashit(): a slash at the end as
// the permalink structure ends, through its filter.
func bcUserTrailingslashit(s string) string {
	s = strings.TrimRight(s, `/\`)
	if strings.HasSuffix(optionValue("permalink_structure").String(), "/") {
		s += "/"
	}
	return applyFilters("user_trailingslashit", S(s), S("")).String()
}

func (t *breadcrumbTrailObject) addSiteHomeLink() {
	network := t.network()
	label, rel := t.label("home"), ` rel="home"`
	if network {
		label, rel = get("get_bloginfo", S("name")).String(), ""
	}
	t.push(sprintf(`<a href="%s"%s>%s</a>`, escURLValue(bcUserTrailingslashit(get("home_url").String())), rel, label))
}

func (t *breadcrumbTrailObject) addFrontPageItems() {
	if !t.arg("show_on_front", B(true)) && !is("is_paged") && !(is("is_singular") && bcCmp(I(1), get("get_query_var", S("page"))) < 0) {
		return
	}
	t.addNetworkHomeLink()
	if is("is_paged") {
		t.addSiteHomeLink()
	} else if t.showTitle() {
		if is("is_multisite") && t.arg("network", B(true)) {
			t.push(get("get_bloginfo", S("name")).String())
		} else {
			t.push(t.label("home"))
		}
	}
}

func (t *breadcrumbTrailObject) addBlogItems() {
	postID := get("get_queried_object_id")
	post := get("get_post", postID)
	if bcCmp(I(0), post.Get("post_parent")) < 0 {
		t.addPostParents(post.Get("post_parent"))
	}
	title := get("get_the_title", postID).String()
	if is("is_paged") {
		t.push(bcLink(get("get_permalink", postID).String(), title))
	} else if Truthy(S(title)) && t.showTitle() {
		t.push(title)
	}
}

// bcArchiveLabel is a post type's archive_title label, else its name,
// through bloghash_post_type_archive_title.
func bcArchiveLabel(pto V) string {
	labels := pto.Get("labels")
	label := labels.Get("name")
	if l := labels.Get("archive_title"); Truthy(l) {
		label = l
	}
	return applyFilters("bloghash_post_type_archive_title", label, pto.Get("name")).String()
}

func (t *breadcrumbTrailObject) addSingularItems() {
	post := get("get_queried_object")
	postID := get("get_queried_object_id")
	if bcCmp(I(0), post.Get("post_parent")) < 0 {
		t.addPostParents(post.Get("post_parent"))
	} else {
		t.addPostHierarchy(postID)
	}
	if tax := t.postTaxonomy.Get(post.Get("post_type").String()); Truthy(tax) {
		t.addPostTerms(postID, tax)
	}
	title := get("single_post_title", S(""), B(false))
	if !Truthy(title) {
		return
	}
	if bcCmp(I(1), get("get_query_var", S("page"))) < 0 || is("is_paged") ||
		(Truthy(optionValue("page_comments")) && absint(get("get_query_var", S("cpage"))) > 1) {
		t.push(bcLink(get("get_permalink", postID).String(), title.String()))
	} else if t.showTitle() {
		t.push(title.String())
	}
}

func (t *breadcrumbTrailObject) addTermArchiveItems() {
	term := get("get_queried_object")
	tax := term.Get("taxonomy")
	taxonomy := get("get_taxonomy", tax)
	donePostType := false
	if rewrite := taxonomy.Get("rewrite"); rewrite.IsArray() {
		if Truthy(rewrite.Get("with_front")) && bcRewriteFront() != "" {
			t.addRewriteFrontItems()
		}
		t.addPathParents(rewrite.Get("slug").String())
		if Truthy(rewrite.Get("slug")) {
			matches := strings.Split(strings.Trim(rewrite.Get("slug").String(), "/"), "/")
			for i := len(matches) - 1; i >= 0; i-- {
				if types := bcPostTypesBySlug(matches[i]); len(types) > 0 {
					pto := types[0]
					t.push(bcLink(get("get_post_type_archive_link", pto.Get("name")).String(), bcArchiveLabel(pto)))
					donePostType = true
					break
				}
			}
		}
	}
	objectType := taxonomy.Get("object_type")
	if !donePostType && objectType.Len() == 1 && is("post_type_exists", objectType.Get("0")) {
		if objectType.Get("0").Is("post") {
			postID := optionValue("page_for_posts")
			if !optionValue("show_on_front").Is("posts") && bcCmp(I(0), postID) < 0 {
				t.push(bcLink(get("get_permalink", postID).String(), get("get_the_title", postID).String()))
			}
		} else {
			pto := get("get_post_type_object", objectType.Get("0"))
			t.push(bcLink(get("get_post_type_archive_link", pto.Get("name")).String(), bcArchiveLabel(pto)))
		}
	}
	if is("is_taxonomy_hierarchical", tax) && Truthy(term.Get("parent")) {
		t.addTermParents(term.Get("parent"), tax)
	}
	if is("is_paged") {
		t.push(bcLink(get("get_term_link", term.Get("term_id"), tax).String(), get("single_term_title", S(""), B(false)).String()))
	} else if t.showTitle() {
		t.push(get("single_term_title", S(""), B(false)).String())
	}
}

func (t *breadcrumbTrailObject) addPostTypeArchiveItems() {
	pto := get("get_post_type_object", get("get_query_var", S("post_type")))
	if rewrite := pto.Get("rewrite"); rewrite.IsArray() {
		if Truthy(rewrite.Get("with_front")) {
			t.addRewriteFrontItems()
		}
		if Truthy(rewrite.Get("slug")) {
			t.addPathParents(rewrite.Get("slug").String())
		}
	}
	title := get("post_type_archive_title", S(""), B(false)).String()
	if is("is_paged") || is("is_author") {
		t.push(bcLink(get("get_post_type_archive_link", pto.Get("name")).String(), title))
	} else if t.showTitle() {
		t.push(title)
	}
	if is("is_author") {
		t.addUserArchiveItems()
	}
}

func (t *breadcrumbTrailObject) addUserArchiveItems() {
	t.addRewriteFrontItems()
	// get_author_posts_url() and get_the_author_meta() read the ID as an integer.
	userID := I(get("get_query_var", S("author")).Int())
	// $wp_rewrite->author_base is 'author' unless a plugin changes it.
	if !is("is_post_type_archive") {
		t.addPathParents("author")
	}
	name := get("get_the_author_meta", S("display_name"), userID).String()
	if is("is_paged") {
		t.push(bcLink(get("get_author_posts_url", userID).String(), name))
	} else if t.showTitle() {
		t.push(name)
	}
}

// bcTime is get_the_time() of a format translated with esc_html_x().
func bcTime(format, context string) string {
	return get("get_the_time", S(EscHTML(x(format, context)))).String()
}

func bcYearLink() string { return get("get_year_link", get("get_the_time", S("Y"))).String() }

func bcMonthLink() string {
	return get("get_month_link", get("get_the_time", S("Y")), get("get_the_time", S("m"))).String()
}

// addTimeItems is add_minute_hour_archive_items(), add_minute_archive_items() and add_hour_archive_items().
func (t *breadcrumbTrailObject) addTimeItems(label, format, context string) {
	t.addRewriteFrontItems()
	if t.showTitle() {
		t.push(sprintf(t.label(label), bcTime(format, context)))
	}
}

func (t *breadcrumbTrailObject) yearLabel() string {
	return sprintf(t.label("archive_year"), bcTime("Y", "yearly archives date format"))
}

func (t *breadcrumbTrailObject) monthLabel() string {
	return sprintf(t.label("archive_month"), bcTime("F", "monthly archives date format"))
}

func (t *breadcrumbTrailObject) addDayArchiveItems() {
	t.addRewriteFrontItems()
	year, month := t.yearLabel(), t.monthLabel()
	day := sprintf(t.label("archive_day"), bcTime("j", "daily archives date format"))
	t.push(bcLink(bcYearLink(), year))
	t.push(bcLink(bcMonthLink(), month))
	if is("is_paged") {
		// The theme passes the month and day to esc_url(), not to
		// get_day_link(), which PHP 8 stops on with an ArgumentCountError:
		// the page ends there. The port asks the host the same call.
		t.push(bcLink(get("get_day_link", get("get_the_time", S("Y"))).String(), day))
	} else if t.showTitle() {
		t.push(day)
	}
}

func (t *breadcrumbTrailObject) addWeekArchiveItems() {
	t.addRewriteFrontItems()
	year := t.yearLabel()
	week := sprintf(t.label("archive_week"), bcTime("W", "weekly archives date format"))
	t.push(bcLink(bcYearLink(), year))
	if is("is_paged") {
		url := get("add_query_arg", Map("m", get("get_the_time", S("Y")), "w", get("get_the_time", S("W"))), get("home_url"))
		t.push(escURLValue(get("get_archives_link", url, S(week), B(false)).String()))
	} else if t.showTitle() {
		t.push(week)
	}
}

func (t *breadcrumbTrailObject) addMonthArchiveItems() {
	t.addRewriteFrontItems()
	year, month := t.yearLabel(), t.monthLabel()
	t.push(bcLink(bcYearLink(), year))
	if is("is_paged") {
		t.push(bcLink(bcMonthLink(), month))
	} else if t.showTitle() {
		t.push(month)
	}
}

func (t *breadcrumbTrailObject) addYearArchiveItems() {
	t.addRewriteFrontItems()
	year := t.yearLabel()
	if is("is_paged") {
		t.push(bcLink(bcYearLink(), year))
	} else if t.showTitle() {
		t.push(year)
	}
}

func (t *breadcrumbTrailObject) addDefaultArchiveItems() {
	if is("is_date") || is("is_time") {
		t.addRewriteFrontItems()
	}
	if t.showTitle() {
		t.push(t.label("archives"))
	}
}

func (t *breadcrumbTrailObject) addSearchItems() {
	text := sprintf(t.label("search"), get("get_search_query").String())
	if is("is_paged") {
		t.push(bcLink(get("get_search_link").String(), text))
	} else if t.showTitle() {
		t.push(text)
	}
}

func (t *breadcrumbTrailObject) add404Items() {
	if t.showTitle() {
		t.push(t.label("error_404"))
	}
}

func (t *breadcrumbTrailObject) addPostParents(postID V) {
	var parents []string
	var post V
	for Truthy(postID) {
		post = get("get_post", postID)
		// get_option() answers a string, so a post ID of the loop never matches it.
		if post.Get("post_type").Is("page") && optionValue("show_on_front").Is("page") && Same(optionValue("page_on_front"), postID) {
			break
		}
		parents = append(parents, bcLink(get("get_permalink", postID).String(), get("get_the_title", postID).String()))
		if bcCmp(I(0), post.Get("post_parent")) >= 0 {
			break
		}
		postID = post.Get("post_parent")
	}
	t.addPostHierarchy(postID)
	if tax := t.postTaxonomy.Get(post.Get("post_type").String()); Truthy(tax) {
		t.addPostTerms(postID, tax)
	}
	for i := len(parents) - 1; i >= 0; i-- {
		t.push(parents[i])
	}
}

func (t *breadcrumbTrailObject) addPostHierarchy(postID V) {
	postType := get("get_post_type", postID)
	pto := get("get_post_type_object", postType)
	rewrite := pto.Get("rewrite")
	if postType.Is("post") {
		t.addRewriteFrontItems()
		t.mapRewriteTags(postID, optionValue("permalink_structure").String())
	} else if rewrite.IsArray() {
		if Truthy(rewrite.Get("with_front")) {
			t.addRewriteFrontItems()
		}
		if Truthy(rewrite.Get("slug")) {
			t.addPathParents(rewrite.Get("slug").String())
		}
	}
	if Truthy(pto.Get("has_archive")) {
		t.push(bcLink(get("get_post_type_archive_link", postType).String(), bcArchiveLabel(pto)))
	}
	if slug := rewrite.Get("slug"); !postType.Is("post") && Truthy(slug) && strings.Contains(slug.String(), "%") {
		t.mapRewriteTags(postID, slug.String())
	}
}

// bcPostTypesBySlug is get_post_types_by_slug().
func bcPostTypesBySlug(slug string) []V {
	var out []V
	for _, pt := range get("get_post_types", NewArray(), S("objects")).Values() {
		hasArchive := pt.Get("has_archive")
		if Same(S(slug), hasArchive) || (Same(B(true), hasArchive) && Same(S(slug), pt.Get("rewrite").Get("slug"))) {
			out = append(out, pt)
		}
	}
	return out
}

func (t *breadcrumbTrailObject) addPostTerms(postID, taxonomy V) {
	terms := get("get_the_terms", postID, taxonomy)
	if !Truthy(terms) || !terms.IsArray() || terms.Exists("errors") {
		return
	}
	list := append([]V(nil), terms.Values()...)
	sort.SliceStable(list, func(i, j int) bool { return bcCmp(list[i].Get("term_id"), list[j].Get("term_id")) < 0 })
	term := list[0]
	if !term.IsArray() {
		return
	}
	if bcCmp(I(0), term.Get("parent")) < 0 {
		t.addTermParents(term.Get("parent"), taxonomy)
	}
	t.push(bcLink(get("get_term_link", term.Get("term_id"), taxonomy).String(), term.Get("name").String()))
}

func (t *breadcrumbTrailObject) addPathParents(path string) {
	path = strings.Trim(path, "/")
	if path == "" || path == "0" {
		return
	}
	post := get("get_page_by_path", S(path))
	if Truthy(post) {
		t.addPostParents(post.Get("ID"))
		return
	}
	if post.K != Null {
		return
	}
	// preg_match_all( '/\/.*?\z/', $path ): from the first slash with no newline after it to the end.
	match := ""
	for i := 0; i < len(path); i++ {
		if path[i] == '/' && !strings.Contains(path[i:], "\n") {
			match = path[i:]
			break
		}
	}
	if match == "" {
		return
	}
	path = strings.ReplaceAll(path, match, "")
	post = get("get_page_by_path", S(strings.Trim(path, "/")))
	if Truthy(post) && bcCmp(I(0), post.Get("ID")) < 0 {
		t.addPostParents(post.Get("ID"))
	}
}

func (t *breadcrumbTrailObject) addTermParents(termID, taxonomy V) {
	var parents []string
	for Truthy(termID) {
		term := get("get_term", termID, taxonomy)
		if !term.IsArray() || term.Exists("errors") {
			break
		}
		parents = append(parents, bcLink(get("get_term_link", term.Get("term_id"), taxonomy).String(), term.Get("name").String()))
		termID = term.Get("parent")
	}
	for i := len(parents) - 1; i >= 0; i-- {
		t.push(parents[i])
	}
}

func (t *breadcrumbTrailObject) mapRewriteTags(postID V, path string) {
	post := get("get_post", postID)
	for _, match := range strings.Split(strings.Trim(path, "/"), "/") {
		tag := strings.Trim(match, "/")
		switch tag {
		case "%year%":
			t.push(bcLink(get("get_year_link", get("get_the_time", S("Y"), postID)).String(), t.yearLabel()))
		case "%monthnum%":
			t.push(bcLink(get("get_month_link", get("get_the_time", S("Y"), postID), get("get_the_time", S("m"), postID)).String(), t.monthLabel()))
		case "%day%":
			day := sprintf(t.label("archive_day"), bcTime("j", "daily archives date format"))
			t.push(bcLink(get("get_day_link", get("get_the_time", S("Y"), postID), get("get_the_time", S("m"), postID), get("get_the_time", S("d"), postID)).String(), day))
		case "%author%":
			author := post.Get("post_author")
			t.push(bcLink(get("get_author_posts_url", author).String(), get("get_the_author_meta", S("display_name"), author).String()))
		default:
			// taxonomy_exists( '' ) is false.
			name := strings.Trim(tag, "%")
			if name == "" || !is("taxonomy_exists", S(name)) {
				continue
			}
			t.postTaxonomy.Set(post.Get("post_type").String(), B(false))
			t.addPostTerms(postID, S(name))
		}
	}
}
