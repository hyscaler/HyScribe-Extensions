// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"regexp"
	"strconv"
	"strings"
)

// page is what the chat, its greetings and the share button say of the
// page they are on: {url}, {title} and the post whose settings apply.
type page struct {
	id    int64
	url   string
	title string
	// own is false where the page has no settings of its own: archives,
	// and a front page of latest posts.
	own bool
}

// pageOf is the page's URL and title as the chat works them out; escape
// is get_pagenum_link()'s, true for the greetings.
func (p *Plugin) pageOf(escape bool) page {
	pg := page{id: Intval(p.H.Call("get_the_ID")), own: true}
	if pg.id > 0 {
		pg.url = p.H.Call("get_permalink", IntV(pg.id)).String()
	}
	pg.title = p.postTitle(pg.id)
	switch {
	case p.is("is_home") || p.is("is_front_page"):
		pg.url = p.text("home_url", "/")
		pg.title = p.blogName()
		if p.is("is_page") {
			pg.title = p.postTitle(pg.id)
		}
		if !p.is("is_singular") {
			pg.own = false
		}
	case p.is("is_singular"):
	case p.is("is_archive"):
		pg.own = false
		pg.url = p.pagenumLink(escape)
		pg.title = p.archiveTitle()
	}
	return pg
}

// postTitle is esc_html( get_the_title( $id ) ). The host serves the
// title only as the_title_attribute(), which also strips its tags.
func (p *Plugin) postTitle(id int64) string {
	if id <= 0 {
		return ""
	}
	return p.H.Call("the_title_attribute", IntV(id)).String()
}

// archiveTitle is the title an archive gives {title}.
func (p *Plugin) archiveTitle() string {
	object := castArray(p.H.Call("get_queried_object"))
	switch {
	case p.is("is_category") || p.is("is_tag") || p.is("is_tax"):
		term := castArray(p.H.Call("get_term", IntV(Intval(valueOf(object, "term_id"))), Str(get(object, "taxonomy"))))
		return EscHTML(EscHTML(get(term, "name")))
	case p.is("is_author"):
		return EscHTML(p.H.Call("get_the_author_meta", Str("display_name"), IntV(Intval(valueOf(object, "ID")))).String())
	}
	// get_the_archive_title() of a date or post type archive is not served:
	// its fallback.
	return "Archives"
}

func valueOf(a *Array, key string) Value {
	v, _ := a.Get(key)
	return v
}

var (
	pagedPath = regexp.MustCompile(`page/(\d+)/?$`)
	pagedArg  = regexp.MustCompile(`(?:^|[?&])paged=(\d+)`)
)

// pagenumLink is get_pagenum_link( max( 1, (int) get_query_var( 'paged' ) ) )
// of the request, the page number read from its path or query.
func (p *Plugin) pagenumLink(escape bool) string {
	uri := p.text("server", "REQUEST_URI")
	path, query, _ := strings.Cut(uri, "?")
	paged := int64(1)
	if m := pagedPath.FindStringSubmatch(path); m != nil {
		paged = max(paged, stringToInt(m[1]))
	} else if m := pagedArg.FindStringSubmatch("?" + query); m != nil {
		paged = max(paged, stringToInt(m[1]))
	}
	request := removeArg(uri, "paged")
	home := p.text("home_url")
	root := ""
	if i := strings.Index(home, "//"); i >= 0 {
		if j := strings.IndexByte(home[i+2:], '/'); j >= 0 {
			root = home[i+2+j:]
		}
	}
	if root != "" && len(request) >= len(root) && strings.EqualFold(request[:len(root)], root) {
		request = request[len(root):]
	}
	request = strings.TrimLeft(request, "/")
	structure := p.option("permalink_structure").String()
	var result string
	if structure == "" {
		result = strings.TrimRight(home, "/\\") + "/" + request
		if paged > 1 {
			result = addArg(result, "paged", strconv.FormatInt(paged, 10))
		}
	} else {
		queryString := ""
		if i := strings.IndexByte(request, '?'); i >= 0 {
			request, queryString = request[:i], request[i:]
		}
		request = pagedPath.ReplaceAllString(request, "")
		if len(request) >= 9 && strings.EqualFold(request[:9], "index.php") {
			request = request[9:]
		}
		request = strings.TrimLeft(request, "/")
		var parts []string
		for _, part := range []string{strings.TrimRight(home, "/\\"), indexPart(structure, paged, request),
			strings.TrimRight(request, "/\\")} {
			if part != "" && part != "0" {
				parts = append(parts, part)
			}
		}
		if paged > 1 {
			parts = append(parts, "page", strconv.FormatInt(paged, 10))
		}
		result = strings.Join(parts, "/")
		if strings.HasSuffix(structure, "/") {
			result = strings.TrimRight(result, "/\\") + "/"
		} else {
			result = strings.TrimRight(result, "/\\")
		}
		result += queryString
	}
	result = p.H.Filter("get_pagenum_link", Str(result), IntV(paged)).String()
	if escape {
		return p.text("esc_url", result)
	}
	return p.escURLRaw(result)
}

// indexPart is index.php for PATHINFO permalinks where the link has more
// than the home page.
func indexPart(structure string, paged int64, request string) string {
	if strings.HasPrefix(structure, "/index.php") && (paged > 1 || request != "") {
		return "index.php"
	}
	return ""
}

// escURLRaw is esc_url_raw(), which the host does not serve: esc_url()
// without the escaping of ampersands and single quotes for display.
func (p *Plugin) escURLRaw(url string) string {
	return strReplace(p.text("esc_url", url), "&#038;", "&", "&#039;", "'")
}

// removeArg is remove_query_arg( $key, $uri ).
func removeArg(uri, key string) string {
	base, query, ok := strings.Cut(uri, "?")
	if !ok {
		return uri
	}
	fragment := ""
	if i := strings.IndexByte(query, '#'); i >= 0 {
		query, fragment = query[:i], query[i:]
	}
	var kept []string
	for _, pair := range strings.Split(query, "&") {
		name, _, _ := strings.Cut(pair, "=")
		if name != key && pair != "" {
			kept = append(kept, pair)
		}
	}
	if len(kept) == 0 {
		return base + fragment
	}
	return base + "?" + strings.Join(kept, "&") + fragment
}

// addArg is add_query_arg( $key, $value, $url ).
func addArg(url, key, value string) string {
	sep := "?"
	if strings.Contains(url, "?") {
		sep = "&"
	}
	return url + sep + key + "=" + value
}
