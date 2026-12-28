// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import (
	"sort"
	"strings"
)

// inc/breadcrumbs.php: OceanWP_Breadcrumb_Trail. Yoast SEO, SEOPress and
// Rank Math are plugins, so their sources are never taken; the WooCommerce
// branches are left out.

// fRegisterBreadcrumbs adds the callbacks of inc/breadcrumbs.php, which
// OCEANWP_Theme_Class::classes() includes on after_setup_theme at 4.
func fRegisterBreadcrumbs() {
	// inc/breadcrumbs.php:57; no source plugin is active.
	filter("oceanwp_breadcrumbs_source_list", 10, 1, func(a []V) V { return arg(a, 0) })
	// inc/breadcrumbs.php:135
	action("seopress_breadcrumbs_before_html", 10, 1, func([]V) {
		w(`<div class="` + escAttr(fBreadcrumbsClasses()) + `">`)
	})
	// inc/breadcrumbs.php:143
	action("seopress_breadcrumbs_after_html", 10, 1, func([]V) { w("</div>") })
	// inc/breadcrumbs.php:159, added with add_action.
	filter("rank_math/frontend/breadcrumb/args", 10, 1, func(a []V) V {
		args := arg(a, 0).Copy()
		args.Set("wrap_before", S(`<div class="`+fBreadcrumbsClasses()+`">`))
		args.Set("wrap_after", S("</div>"))
		return args
	})
}

// fBreadcrumbsClasses are the classes sp_breadcrumbs_before() and rm_breadcrumbs() give.
func fBreadcrumbsClasses() string {
	classes := "site-breadcrumbs clr"
	if p := mod("ocean_breadcrumbs_position", false); Truthy(p) {
		classes += " position-" + p.String()
	}
	return classes
}

// oceanwpBreadcrumbTrail is oceanwp_breadcrumb_trail(); its $args are not read.
func oceanwpBreadcrumbTrail(V) {
	if !oceanwpHasBreadcrumbs() || is("is_front_page") {
		return
	}
	args := applyFilters("oceanwp_breadcrumb_trail_args", Map("schema", mod("ocean_breadcrumb_schema", true)))
	// A plugin's trail object cannot stand in for the port's.
	applyFilters("oceanwp_breadcrumb_trail_object", none, args)
	w(newFTrail(args).getTrail())
}

// fTrail is an OceanWP_Breadcrumb_Trail.
type fTrail struct {
	items        V
	args         V
	labels       V
	postTaxonomy V
}

func newFTrail(args V) *fTrail {
	defaults := Map(
		"container", "nav",
		"before", "",
		"after", "",
		"show_on_front", false,
		"network", false,
		"show_title", true,
		"labels", NewArray(),
		"post_taxonomy", NewArray(),
		"echo", true,
		"schema", true,
	)
	t := &fTrail{items: NewArray()}
	t.args = applyFilters("oceanwp_breadcrumb_trail_args", ParseArgs(args, defaults))
	t.setLabels()
	t.setPostTaxonomy()
	t.addItems()
	return t
}

func (t *fTrail) showTitle() bool { return Same(t.args.Get("show_title"), B(true)) }

func (t *fTrail) push(item string) { t.items.Push(S(item)) }

func fLink(url, text string) string { return `<a href="` + url + `">` + text + `</a>` }

// schema is breadcrumb_schema(): null for fewer than two items or no schema.
func (t *fTrail) schema(key string) string {
	if t.items.Len() < 2 || Same(t.args.Get("schema"), B(false)) {
		return ""
	}
	strs := applyFilters("oceanwp_theme_strings", Map(
		"breadcrumbList", `itemscope itemtype="http://schema.org/BreadcrumbList"`,
		"itempropName", `itemprop="name"`,
		"itempropThing", `itemtype="https://schema.org/Thing"`,
		"ItempropList", `itemprop="itemListElement" itemscope itemtype="https://schema.org/ListItem"`,
	))
	return strs.Get(key).String()
}

// getTrail is get_trail().
func (t *fTrail) getTrail() string {
	var b strings.Builder
	separator := `<span class="breadcrumb-sep">` + applyFilters("oceanwp_breadcrumb_separator", mod("ocean_breadcrumb_separator", ">")).String() + `</span>`
	count := t.items.Len()
	meta := ""
	out := ""
	if count > 0 {
		b.WriteString(`<ol class="trail-items" ` + t.schema("breadcrumbList") + `>`)
		schemaOn := Truthy(t.args.Get("schema"))
		if schemaOn {
			b.WriteString(`<meta name="numberOfItems" content="` + itoa(int64(count)) + `" />`)
			b.WriteString(`<meta name="itemListOrder" content="Ascending" />`)
		}
		pos := 0
		for _, v := range t.items.Values() {
			pos++
			item := v.String()
			m1, m2, m3, ok := fMatchLink(item)
			if ok {
				item = m1 + `<span ` + t.schema("itempropName") + `>` + m2 + `</span>` + m3
			} else {
				item = `<span>` + item + `</span>`
			}
			if ok && schemaOn {
				item = fItemprop(item)
			} else {
				item = `<a span href="#">` + item + `</span></a>`
			}
			class := "trail-item"
			if pos == 1 && count > 1 {
				class += " trail-begin"
			} else if pos == count {
				class += " trail-end"
			}
			attributes := `class="` + class + `" ` + t.schema("ItempropList")
			if schemaOn {
				meta = `<meta itemprop="position" content="` + itoa(int64(pos)) + `" />`
			}
			sep := separator
			if last := t.items.Get(itoa(int64(count - 1))); pos == count && last.K != Null {
				sep = ""
				item = `<span itemprop="name">` + last.String() + `</span>`
			}
			b.WriteString(`<li ` + attributes + `>` + item + sep + meta + `</li>`)
		}
		b.WriteString("</ol>")
		pClass := ""
		if p := mod("ocean_breadcrumbs_position", false); !p.Is("") {
			pClass = " position-" + p.String()
		}
		format := `<%1$s role="navigation" aria-label="%2$s" class="site-breadcrumbs clr` + pClass + `">%3$s%4$s%5$s</%1$s>`
		out = sprintf(format, fTagEscape(t.args.Get("container").String()), escAttr(t.label("aria_label")),
			t.args.Get("before").String(), b.String(), t.args.Get("after").String())
	}
	return applyFilters("breadcrumb_trail", S(out), t.args).String()
}

// fMatchLink is preg_match( '/(<a.*?>)(.*?)(<\/a>)/i', $item ).
func fMatchLink(s string) (string, string, string, bool) {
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

// fItemprop is preg_replace( '/(<a.*?)([\'"])>/i', '$1$2 itemprop=$2item$2>', $item ).
func fItemprop(s string) string {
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

// fTagEscape is tag_escape().
func fTagEscape(tag string) string {
	var b strings.Builder
	for i := 0; i < len(tag); i++ {
		c := tag[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == ':' {
			b.WriteByte(c)
		}
	}
	return applyFilters("tag_escape", S(strings.ToLower(b.String())), S(tag)).String()
}

func (t *fTrail) setLabels() {
	defaults := Map(
		"aria_label", EscHTML(x("Breadcrumbs", "breadcrumbs aria label")),
		"home", mod("ocean_breadcrumb_translation_home", escHTML__("Home")),
		"error_404", mod("ocean_breadcrumb_translation_error", escHTML__("404 Not Found")),
		"archives", escHTML__("Archives"),
		"search", mod("ocean_breadcrumb_translation_search", escHTML__("Search results for")),
		"paged", escHTML__("Page %s"),
		"archive_minute", escHTML__("Minute %s"),
		"archive_week", escHTML__("Week %s"),
		"archive_minute_hour", "%s",
		"archive_hour", "%s",
		"archive_day", "%s",
		"archive_month", "%s",
		"archive_year", "%s",
	)
	t.labels = applyFilters("breadcrumb_trail_labels", ParseArgs(t.args.Get("labels"), defaults))
}

func (t *fTrail) label(key string) string { return t.labels.Get(key).String() }

func (t *fTrail) setPostTaxonomy() {
	defaults := NewArray()
	if strings.Trim(getOption("permalink_structure", B(false)).String(), "/") == "%postname%" {
		defaults.Set("post", S("category"))
	}
	t.postTaxonomy = applyFilters("oceanwp_breadcrumb_trail_post_taxonomy", ParseArgs(t.args.Get("post_taxonomy"), defaults))
}

func (t *fTrail) addItems() {
	// add_front_page_items() is left out: oceanwp_breadcrumb_trail() prints
	// no trail on the front page.
	t.addNetworkHomeLink()
	t.addSiteHomeLink()
	switch {
	case is("is_home"):
		t.addHomeItems()
	case is("is_singular"):
		t.addSingularItems()
	case is("is_archive"):
		t.addArchiveItems()
	case is("is_search"):
		t.addSearchItems()
	case is("is_404"):
		t.add404Items()
	}
	t.addPagedItems()
	t.items = fArrayUnique(applyFilters("oceanwp_breadcrumb_trail_items", t.items, t.args))
}

func (t *fTrail) addArchiveItems() {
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

// fArrayUnique is array_unique(): the first of equal strings kept, with its key.
func fArrayUnique(a V) V {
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

// fRewriteFront is $wp_rewrite->front: the permalink structure up to its first tag.
func fRewriteFront() string {
	ps := getOption("permalink_structure", B(false)).String()
	if i := strings.IndexByte(ps, '%'); i >= 0 {
		return ps[:i]
	}
	return ""
}

func (t *fTrail) addRewriteFrontItems() {
	if front := fRewriteFront(); front != "" && front != "0" {
		t.addPathParents(front)
	}
}

// fPage is number_format_i18n( absint( get_query_var( $name ) ) ).
func fPage(name string) string {
	return get("number_format_i18n", I(absint(get("get_query_var", S(name))))).String()
}

func (t *fTrail) addPagedItems() {
	if is("is_singular") && fCmp(I(1), get("get_query_var", S("page"))) < 0 && t.showTitle() {
		t.push(sprintf(t.label("paged"), fPage("page")))
	} else if is("is_singular") && Truthy(getOption("page_comments", B(false))) && fCmp(I(1), get("get_query_var", S("cpage"))) < 0 {
		if l := t.labels.Get("paged_comments"); Truthy(l) {
			t.push(sprintf(l.String(), fPage("cpage")))
		}
	} else if is("is_paged") && t.showTitle() {
		t.push(sprintf(t.label("paged"), fPage("paged")))
	}
}

// homeParts are the icon and text add_network_home_link() and add_site_home_link() build.
func (t *fTrail) homeParts() (string, string) {
	setting := mod("ocean_breadcrumb_home_item", "icon")
	icon, textClass := "", ""
	if Loose(S("icon"), setting) {
		icon = oceanwpIcon("home", "", "", "", true, false)
		textClass = " has-icon"
	}
	return icon, `<span class="breadcrumb-home` + textClass + `">` + EscHTML(t.label("home")) + `</span>`
}

// network is is_multisite() && ! is_main_site() && true === network, the
// argument read first: it is false unless a filter sets it.
func (t *fTrail) network() bool {
	return Same(t.args.Get("network"), B(true)) && is("is_multisite") && !is("is_main_site")
}

func (t *fTrail) addNetworkHomeLink() {
	if !t.network() {
		return
	}
	icon, text := t.homeParts()
	t.push(sprintf(`<a href="%s" rel="home" aria-label="`+escAttr(t.label("home"))+`">%s</a>`, escURL(get("network_home_url").String()), icon, text))
}

func (t *fTrail) addSiteHomeLink() {
	icon, text := t.homeParts()
	label, rel := text, ` rel="home"`
	if t.network() {
		label, rel = get("get_bloginfo", S("name")).String(), ""
	}
	t.push(sprintf(`<a href="%s"%s aria-label="`+escAttr(t.label("home"))+`">%s%s</a>`, escURL(get("home_url").String()), rel, icon, label))
}

func (t *fTrail) addHomeItems() {
	postID := getOption("page_for_posts", B(false))
	title := get("get_the_title", postID)
	if t.showTitle() {
		t.push(fLink(escURL(get("get_permalink", postID).String()), title.String()))
	}
}

// fArchiveLabel is a post type's archive_title label, else its name, through post_type_archive_title.
func fArchiveLabel(pto V) V {
	labels := pto.Get("labels")
	label := labels.Get("name")
	if l := labels.Get("archive_title"); Truthy(l) {
		label = l
	}
	return applyFilters("post_type_archive_title", label, pto.Get("name"))
}

func (t *fTrail) addSingularItems() {
	post := get("get_queried_object")
	postID := get("get_queried_object_id")
	postsTax := mod("ocean_breadcrumb_posts_taxonomy", "category")
	postType := post.Get("post_type")
	if !Loose(S("product"), postType) {
		if fCmp(I(0), post.Get("post_parent")) < 0 {
			t.addPostParents(post.Get("post_parent"))
		} else {
			t.addPostHierarchy(postID)
		}
	}
	switch {
	case postType.Is("post") && !Loose(S("none"), postsTax):
		if Loose(S("blog"), postsTax) && !getOption("show_on_front", B(false)).Is("posts") && fCmp(I(0), postID) < 0 {
			pageID := getOption("page_for_posts", B(false))
			t.push(fLink(escURL(get("get_permalink", pageID).String()), get("get_the_title", pageID).String()))
		} else {
			t.addPostTerms(postID, postsTax)
		}
	case postType.Is("product"):
		// WooCommerce.
	default:
		if tax := t.postTaxonomy.Get(postType.String()); Truthy(tax) {
			t.addPostTerms(postID, tax)
		}
	}
	if Loose(B(true), mod("ocean_breadcrumb_show_title", true)) {
		if title := get("single_post_title", S(""), B(false)); Truthy(title) {
			if fCmp(I(1), get("get_query_var", S("page"))) < 0 || is("is_paged") || t.showTitle() {
				t.push(fLink(escURL(get("get_permalink", postID).String()), title.String()))
			}
		}
	}
}

func (t *fTrail) addTermArchiveItems() {
	term := get("get_queried_object")
	tax := term.Get("taxonomy")
	taxonomy := get("get_taxonomy", tax)
	donePostType := false
	if rewrite := taxonomy.Get("rewrite"); rewrite.IsArray() {
		if Truthy(rewrite.Get("with_front")) && fRewriteFront() != "" {
			t.addRewriteFrontItems()
		}
		t.addPathParents(rewrite.Get("slug").String())
		if Truthy(rewrite.Get("slug")) {
			matches := strings.Split(strings.Trim(rewrite.Get("slug").String(), "/"), "/")
			for i := len(matches) - 1; i >= 0; i-- {
				if types := fPostTypesBySlug(matches[i]); len(types) > 0 {
					pto := types[0]
					t.push(fLink(escURL(get("get_post_type_archive_link", pto.Get("name")).String()), fArchiveLabel(pto).String()))
					donePostType = true
					break
				}
			}
		}
	}
	if term.Isset("taxonomy") {
		taxonomy = get("get_taxonomy", tax)
		objectType := taxonomy.Get("object_type")
		if Truthy(taxonomy) && !donePostType && objectType.IsArray() && objectType.Len() == 1 &&
			is("post_type_exists", objectType.Get("0")) {
			if objectType.Get("0").Is("post") {
				postID := getOption("page_for_posts", B(false))
				if !getOption("show_on_front", B(false)).Is("posts") && fCmp(I(0), postID) < 0 {
					if link := get("get_permalink", postID); !link.IsArray() {
						t.push(fLink(escURL(link.String()), get("get_the_title", postID).String()))
					}
				}
			} else {
				pto := get("get_post_type_object", objectType.Get("0"))
				label := fArchiveLabel(pto)
				url := applyFilters("post_type_archive_url", get("get_post_type_archive_link", pto.Get("name")))
				t.push(fLink(escURL(url.String()), label.String()))
			}
		}
	}
	// is_taxonomy_hierarchical(): the taxonomy exists and is hierarchical.
	if Truthy(taxonomy) && Truthy(taxonomy.Get("hierarchical")) && Truthy(term.Get("parent")) {
		t.addTermParents(term.Get("parent"), tax)
	}
	link := get("get_term_link", term.Get("term_id"), tax)
	if link.K == Str && (is("is_paged") || t.showTitle()) {
		t.push(fLink(escURL(link.S), EscHTML(get("single_term_title", S(""), B(false)).String())))
	}
}

func (t *fTrail) addPostTypeArchiveItems() {
	pto := get("get_post_type_object", get("get_query_var", S("post_type")))
	if rewrite := pto.Get("rewrite"); rewrite.IsArray() {
		if Truthy(rewrite.Get("with_front")) {
			t.addRewriteFrontItems()
		}
		if Truthy(rewrite.Get("slug")) {
			t.addPathParents(rewrite.Get("slug").String())
		}
	}
	if is("is_paged") || t.showTitle() {
		t.push(fLink(escURL(get("get_post_type_archive_link", pto.Get("name")).String()), get("post_type_archive_title", S(""), B(false)).String()))
	}
}

func (t *fTrail) addUserArchiveItems() {
	t.addRewriteFrontItems()
	// get_author_posts_url() and get_the_author_meta() read the ID as an integer.
	userID := I(get("get_query_var", S("author")).Int())
	// $wp_rewrite->author_base is 'author' unless a plugin changes it.
	if !is("is_post_type_archive") {
		t.addPathParents("author")
	}
	if is("is_paged") || t.showTitle() {
		t.push(fLink(escURL(get("get_author_posts_url", userID).String()), get("get_the_author_meta", S("display_name"), userID).String()))
	}
}

// fTime is get_the_time() of a format translated with esc_html_x().
func fTime(format, context string) string {
	return get("get_the_time", S(EscHTML(x(format, context)))).String()
}

// addTimeItems is add_minute_hour_archive_items(), add_minute_archive_items() and add_hour_archive_items().
func (t *fTrail) addTimeItems(label, format, context string) {
	t.addRewriteFrontItems()
	if t.showTitle() {
		t.push(sprintf(t.label(label), fTime(format, context)))
	}
}

func (t *fTrail) addDayArchiveItems() {
	t.addRewriteFrontItems()
	year := sprintf(t.label("archive_year"), fTime("Y", "yearly archives date format"))
	month := sprintf(t.label("archive_month"), fTime("F", "monthly archives date format"))
	day := sprintf(t.label("archive_day"), fTime("j", "daily archives date format"))
	t.push(fLink(escURL(get("get_year_link", get("get_the_time", S("Y"))).String()), year))
	t.push(fLink(escURL(get("get_month_link", get("get_the_time", S("Y")), get("get_the_time", S("m"))).String()), month))
	y, m, d := get("get_the_time", S("Y")), get("get_the_time", S("m")), get("get_the_time", S("d"))
	if is("is_paged") || t.showTitle() {
		t.push(fLink(escURL(get("get_day_link", y, m, d).String()), day))
	}
}

func (t *fTrail) addWeekArchiveItems() {
	t.addRewriteFrontItems()
	year := sprintf(t.label("archive_year"), fTime("Y", "yearly archives date format"))
	week := sprintf(t.label("archive_week"), fTime("W", "weekly archives date format"))
	t.push(fLink(escURL(get("get_year_link", get("get_the_time", S("Y"))).String()), year))
	if is("is_paged") || t.showTitle() {
		url := get("add_query_arg", Map("m", get("get_the_time", S("Y")), "w", get("get_the_time", S("W"))), get("home_url"))
		t.push(escURL(get("get_archives_link", url, S(week), B(false)).String()))
	}
}

func (t *fTrail) addMonthArchiveItems() {
	t.addRewriteFrontItems()
	year := sprintf(t.label("archive_year"), fTime("Y", "yearly archives date format"))
	month := sprintf(t.label("archive_month"), fTime("F", "monthly archives date format"))
	t.push(fLink(escURL(get("get_year_link", get("get_the_time", S("Y"))).String()), year))
	if is("is_paged") || t.showTitle() {
		t.push(fLink(escURL(get("get_month_link", get("get_the_time", S("Y")), get("get_the_time", S("m"))).String()), month))
	}
}

func (t *fTrail) addYearArchiveItems() {
	t.addRewriteFrontItems()
	year := sprintf(t.label("archive_year"), fTime("Y", "yearly archives date format"))
	if is("is_paged") || t.showTitle() {
		t.push(fLink(escURL(get("get_year_link", get("get_the_time", S("Y"))).String()), year))
	}
}

func (t *fTrail) addDefaultArchiveItems() {
	if is("is_date") || is("is_time") {
		t.addRewriteFrontItems()
	}
	if t.showTitle() {
		t.push(t.label("archives"))
	}
}

func (t *fTrail) addSearchItems() {
	if is("is_paged") || t.showTitle() {
		t.push(`<a href="` + escURL(get("get_search_link").String()) + `"><span class="breadcrumb-search">` + EscHTML(t.label("search")) + `</span> &#8220;` + get("get_search_query").String() + `&#8221;</a>`)
	}
}

func (t *fTrail) add404Items() {
	if t.showTitle() {
		t.push(`<span class="breadcrumb-error">` + EscHTML(t.label("error_404")) + `</span>`)
	}
}

func (t *fTrail) addPostParents(postID V) {
	var parents []string
	var post V
	for Truthy(postID) {
		post = get("get_post", postID)
		if Loose(S("page"), post.Get("post_type")) && Loose(S("page"), getOption("show_on_front", B(false))) &&
			Loose(postID, getOption("page_on_front", B(false))) {
			break
		}
		parents = append(parents, fLink(escURL(get("get_permalink", postID).String()), get("get_the_title", postID).String()))
		if fCmp(I(0), post.Get("post_parent")) >= 0 {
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

func (t *fTrail) addPostHierarchy(postID V) {
	postType := get("get_post_type", postID)
	pto := get("get_post_type_object", postType)
	rewrite := pto.Get("rewrite")
	if postType.Is("post") {
		t.addRewriteFrontItems()
		t.mapRewriteTags(postID, getOption("permalink_structure", B(false)).String())
	} else if rewrite.IsArray() {
		if Truthy(rewrite.Get("with_front")) {
			t.addRewriteFrontItems()
		}
		if Truthy(rewrite.Get("slug")) {
			t.addPathParents(rewrite.Get("slug").String())
		}
	}
	if Truthy(pto.Get("has_archive")) {
		label := fArchiveLabel(pto)
		t.push(fLink(escURL(get("get_post_type_archive_link", postType).String()), label.String()))
	}
	if slug := rewrite.Get("slug"); !postType.Is("post") && Truthy(slug) && strings.Contains(slug.String(), "%") {
		t.mapRewriteTags(postID, slug.String())
	}
}

// fPostTypesBySlug is get_post_types_by_slug().
func fPostTypesBySlug(slug string) []V {
	var out []V
	for _, pt := range get("get_post_types", NewArray(), S("objects")).Values() {
		hasArchive := pt.Get("has_archive")
		rewrite := pt.Get("rewrite")
		if Same(S(slug), hasArchive) || (Truthy(hasArchive) && rewrite.IsArray() && Same(S(slug), rewrite.Get("slug"))) {
			out = append(out, pt)
		}
	}
	return out
}

func (t *fTrail) addPostTerms(postID, taxonomy V) {
	terms := get("get_the_terms", postID, taxonomy)
	if !Truthy(terms) || !terms.IsArray() || terms.Exists("errors") {
		return
	}
	list := append([]V(nil), terms.Values()...)
	sort.SliceStable(list, func(i, j int) bool { return fCmp(list[i].Get("term_id"), list[j].Get("term_id")) < 0 })
	term := list[0]
	if fCmp(I(0), term.Get("parent")) < 0 {
		t.addTermParents(term.Get("parent"), taxonomy)
	}
	t.push(fLink(escURL(get("get_term_link", term.Get("term_id"), taxonomy).String()), EscHTML(term.Get("name").String())))
}

func (t *fTrail) addPathParents(path string) {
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
	// preg_match_all( "/\/.*?\z/", $path ): from the first slash with no newline after it to the end.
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
	if Truthy(post) && fCmp(I(0), post.Get("ID")) < 0 {
		t.addPostParents(post.Get("ID"))
	}
}

func (t *fTrail) addTermParents(termID, taxonomy V) {
	var parents []string
	for Truthy(termID) {
		term := get("get_term", termID, taxonomy)
		parents = append(parents, fLink(escURL(get("get_term_link", term.Get("term_id"), taxonomy).String()), EscHTML(term.Get("name").String())))
		termID = term.Get("parent")
	}
	for i := len(parents) - 1; i >= 0; i-- {
		t.push(parents[i])
	}
}

func (t *fTrail) mapRewriteTags(postID V, path string) {
	var post V
	load := func() V {
		if post.K == Null {
			post = get("get_post", postID)
		}
		return post
	}
	for _, match := range strings.Split(strings.Trim(path, "/"), "/") {
		tag := strings.Trim(match, "/")
		switch tag {
		case "%year%":
			t.push(fLink(escURL(get("get_year_link", get("get_the_time", S("Y"), postID)).String()), sprintf(t.label("archive_year"), fTime("Y", "yearly archives date format"))))
		case "%monthnum%":
			t.push(fLink(escURL(get("get_month_link", get("get_the_time", S("Y"), postID), get("get_the_time", S("m"), postID)).String()), sprintf(t.label("archive_month"), fTime("F", "monthly archives date format"))))
		case "%day%":
			t.push(fLink(escURL(get("get_day_link", get("get_the_time", S("Y"), postID), get("get_the_time", S("m"), postID), get("get_the_time", S("d"), postID)).String()), sprintf(t.label("archive_day"), fTime("j", "daily archives date format"))))
		case "%author%":
			author := load().Get("post_author")
			t.push(fLink(escURL(get("get_author_posts_url", author).String()), get("get_the_author_meta", S("display_name"), author).String()))
		default:
			// taxonomy_exists( '' ) is false.
			name := strings.Trim(tag, "%")
			if name == "" || !is("taxonomy_exists", S(name)) {
				continue
			}
			t.postTaxonomy.Set(load().Get("post_type").String(), B(false))
			t.addPostTerms(postID, S(name))
		}
	}
}
