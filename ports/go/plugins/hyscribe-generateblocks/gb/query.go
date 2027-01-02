// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"net/url"
	"strconv"
	"strings"
)

// render is WP_Block::render() of a parsed block in a context: the inner
// blocks, the render callback unless dynamic is false, then the plugin's
// render_block filters. Other blocks print their saved markup.
func (e *Env) render(b *Block, ctx *Ctx, dynamic bool) string {
	var out strings.Builder
	i := 0
	for _, chunk := range b.Content {
		if chunk != nil {
			out.WriteString(*chunk)
			continue
		}
		if i < len(b.Inner) {
			out.WriteString(e.render(b.Inner[i], ctx, true))
			i++
		}
	}
	content := out.String()
	if !strings.HasPrefix(b.Name, "generateblocks/") {
		return content
	}
	if dynamic {
		content = e.callback(content, b, ctx)
	}
	content = e.ReplaceTags(content, b, ctx)
	return e.LateFilter(content, b)
}

// pageParam is the page a query reads from $_GET[ $key ], 1 for none.
func (e *Env) pageParam(key string) int64 {
	if v := e.Host.GetParam(key); Truthy(v) {
		return v.Int()
	}
	return 1
}

// query is GenerateBlocks_Block_Query::render_block().
func (e *Env) query(b *Block, attrs V, ctx *Ctx) string {
	id := "query"
	if attrs.Isset("uniqueId") {
		id = "query-" + attrs.Get("uniqueId").String()
	}
	page := e.pageParam(id + "-page")
	pagination := attrs.Get("paginationType").String()
	instant := pagination == "instant"
	queryType := "WP_Query"
	if attrs.Isset("queryType") {
		queryType = attrs.Get("queryType").String()
	}
	data := &QueryData{ID: attrs.Get("uniqueId").String(), NoResults: true, Args: attrs.Get("query"), Type: queryType,
		Inherit: Truthy(attrs.Get("inheritQuery")), PaginationType: pagination}
	if data.Args.K == Null {
		data.Args = NewArray()
	}
	if queryType == "WP_Query" {
		if data.Inherit {
			// The main query is not served: no posts, as an empty query.
			data.Found = &Found{}
		} else {
			data.Args = e.queryArgs(data.Args, page, attrs, Map("post_id", I(ctx.PostID), "author_id", none))
			data.Found = e.Host.Query(data.Args)
			if data.Found == nil {
				data.Found = &Found{}
			}
		}
		data.NoResults = data.Found.Total == 0
	}
	if instant {
		e.enqueueLooper()
	}
	inner := &Ctx{PostID: ctx.PostID, Source: ctx.Source, Query: data}
	content := e.render(b, inner, false)
	if instant {
		p := NewTagProc(content, e.escURL)
		if tag := attrs.Get("tagName").String(); tag != "" && p.NextTag(tag, "") {
			p.SetAttr("data-gb-router-region", S(id))
			content = p.Updated()
		}
	}
	return e.MaybeAddBlockCSS("", "query", attrs, e.didHead()) + content
}

// queryArgs is GenerateBlocks_Query_Utils::get_wp_query_args().
func (e *Env) queryArgs(args V, page int64, attrs V, current V) V {
	args = args.Copy()
	if !args.Isset("paged") && page > -1 {
		args.Set("paged", I(page))
	}
	if tax := args.Get("tax_query"); tax.K == Arr && tax.Len() > 1 {
		tax.Set("relation", S("AND"))
	}
	if args.Isset("stickyPosts") {
		sticky := e.Host.Call("get_option", S("sticky_posts"))
		if sticky.K != Arr {
			sticky = NewArray()
		}
		switch args.Get("stickyPosts").String() {
		case "ignore":
			args.Set("ignore_sticky_posts", B(true))
		case "exclude":
			notIn := args.Get("post__not_in")
			if notIn.K != Arr {
				notIn = NewArray()
			}
			args.Set("post__not_in", Merge(sticky, notIn))
		case "only":
			args.Set("ignore_sticky_posts", B(true))
			args.Set("post__in", sticky)
		}
		args.Unset("stickyPosts")
	}
	if pp := args.Get("posts_per_page"); pp.K != Null && pp.IsNumeric() && pp.Int() > -1 {
		offset := int64(0)
		if o := args.Get("offset"); o.K != Null && o.IsNumeric() {
			offset = absint(o).Int()
		}
		args.Set("offset", I(pp.Int()*(page-1)+offset))
		args.Set("posts_per_page", I(pp.Int()))
	}
	status := args.Get("post_status")
	if status.K == Null {
		status = S("publish")
	}
	if !status.Is("publish") && !Truthy(e.Host.Call("current_user_can", S("read_private_posts"))) {
		args.Set("post_status", S("publish"))
	}
	if dq := args.Get("date_query"); dq.K == Arr {
		out := NewArray()
		for i, k := range dq.A.Keys {
			q := dq.A.Vals[i]
			if q.K == Arr {
				kept := NewArray()
				for j, qk := range q.A.Keys {
					if Truthy(q.A.Vals[j]) {
						kept.Set(qk, q.A.Vals[j])
					}
				}
				q = kept
			}
			out.Set(k, q)
		}
		args.Set("date_query", relations(out))
	}
	// set_query_loop_defaults() runs on the filter first.
	if !args.Isset("posts_per_page") || args.Get("posts_per_page").Is("") {
		args.Set("posts_per_page", I(10))
	}
	args = e.Host.Apply("generateblocks_query_loop_args", args, attrs, NewArray())
	return e.Host.Apply("generateblocks_query_wp_query_args", args, attrs, NewArray(), current)
}

// relations is sanitize_date_query_relations().
func relations(q V) V {
	if q.K != Arr {
		return q
	}
	for i, k := range q.A.Keys {
		v := q.A.Vals[i]
		switch {
		case k == "relation":
			if v.K == Str && strings.ToUpper(v.S) == "OR" {
				q.A.Vals[i] = S("OR")
			} else {
				q.A.Vals[i] = S("AND")
			}
		case v.K == Arr:
			q.A.Vals[i] = relations(v)
		}
	}
	return q
}

// LooperVersion is dist/looper.asset.php's version.
const LooperVersion = "8bb4e340fa77dd8e826b"

func (e *Env) enqueueLooper() {
	if e.looperQueued {
		return
	}
	e.looperQueued = true
	e.Host.Call("wp_enqueue_script", S("generateblocks-looper"), S("dist/looper.js"), NewArray(), S(LooperVersion), B(true))
}

// looper is GenerateBlocks_Block_Looper::render_block().
func (e *Env) looper(content string, b *Block, attrs V, ctx *Ctx) string {
	items := ""
	if ctx.Query != nil && ctx.Query.Type == "WP_Query" {
		items = e.loopItems(b, ctx)
	}
	items = e.Host.Apply("generateblocks_looper_render_loop_items", S(items), S(queryType(ctx))).String()
	if items == "" || items == "0" {
		return ""
	}
	html := e.processedAttributes(content)
	if html.Len() == 0 {
		html = backupAttributes("gb-looper", attrs)
	}
	tag := attrs.Get("tagName").String()
	out := e.MaybeAddBlockCSS("", "looper", attrs, e.didHead())
	return out + "<" + tag + " " + e.Attr("looper", html, attrs) + ">" + items + "</" + tag + ">"
}

func queryType(ctx *Ctx) string {
	if ctx.Query == nil {
		return ""
	}
	return ctx.Query.Type
}

// loopItems is render_wp_query(): the inner blocks once for each post.
func (e *Env) loopItems(b *Block, ctx *Ctx) string {
	if len(b.Inner) == 0 {
		return ""
	}
	_, page := e.pageKey(ctx)
	perPage := ctx.Query.Args.Get("posts_per_page")
	if perPage.K == Null {
		perPage = e.Host.Call("get_option", S("posts_per_page"))
	}
	offset := (page - 1) * perPage.Int()
	var out strings.Builder
	for i, p := range ctx.Query.Found.Posts {
		item := &Ctx{PostID: p.ID, Source: ctx.Source, QueryType: "WP_Query", LoopIndex: offset + int64(i) + 1}
		for _, inner := range b.Inner {
			out.WriteString(e.render(inner, item, true))
		}
	}
	return out.String()
}

// pageNumbers is GenerateBlocks_Block_Query_Page_Numbers::render_block().
func (e *Env) pageNumbers(content string, attrs V, ctx *Ctx) string {
	if ctx.Query == nil || ctx.Query.Inherit || ctx.Query.Found == nil {
		return ""
	}
	key, page := e.pageKey(ctx)
	args := Map("base", "%_%", "format", "?"+key+"=%#%", "current", I(max64(1, page)),
		"total", I(ctx.Query.Found.MaxPages), "prev_next", false)
	if attrs.Isset("midSize") {
		args.Set("mid_size", I(attrs.Get("midSize").Int()))
	}
	if page != 1 {
		args.Set("add_args", Map("cst", ""))
	}
	if paged := e.Host.GetParam("paged"); Truthy(paged) {
		args.Set("add_args", Map("paged", I(paged.Int())))
	}
	links := e.paginateLinks(args)
	if links == "" {
		return ""
	}
	if ctx.Query.PaginationType == "instant" {
		p := NewTagProc(links, e.escURL)
		for p.NextTag("", "page-numbers") {
			if p.Tag() == "A" {
				p.SetAttr("data-gb-router-target", S("query-"+ctx.Query.ID))
				p.SetAttr("data-gb-prefetch", B(true))
			}
		}
		links = p.Updated()
	}
	html := e.processedAttributes(content)
	if html.Len() == 0 {
		html = backupAttributes("gb-query-page-numbers", attrs)
	}
	tag := attrs.Get("tagName").String()
	out := e.MaybeAddBlockCSS("", "query-page-numbers", attrs, e.didHead())
	return out + "<" + tag + " " + e.Attr("query-page-numbers", html, attrs) + ">" + links + "</" + tag + ">"
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// paginateLinks is generateblocks_paginate_links(): paginate_links() of
// a custom base, ” when a link is not a safe request URL.
func (e *Env) paginateLinks(args V) string {
	addArgs := args.Get("add_args")
	if addArgs.K != Arr {
		addArgs = NewArray()
	}
	if query, ok := e.requestQuery(); ok {
		format := strings.Replace(args.Get("base").String(), "%_%", args.Get("format").String(), -1)
		formatArgs := parseStr(after(format, "?"))
		urlArgs := parseStr(query)
		for _, k := range formatArgs.A.Keys {
			urlArgs.Unset(k)
		}
		for i, k := range urlArgs.A.Keys {
			addArgs.Set(k, urlEncodeDeep(urlArgs.A.Vals[i]))
		}
	}
	total := args.Get("total").Int()
	if total < 2 {
		return ""
	}
	current := args.Get("current").Int()
	mid := int64(2)
	if args.Isset("mid_size") {
		mid = args.Get("mid_size").Int()
		if mid < 0 {
			mid = 2
		}
	}
	const end = 1
	safe := true
	link := func(n int64) string {
		l := args.Get("base").String()
		if n != 1 {
			l = strings.Replace(l, "%_%", args.Get("format").String(), -1)
		} else {
			l = strings.Replace(l, "%_%", "", -1)
		}
		l = strings.Replace(l, "%#%", strconv.FormatInt(n, 10), -1)
		if addArgs.Len() > 0 {
			l = addQueryArgs(addArgs, l)
		}
		escaped := e.escURL(l)
		if !e.safeRequestURL(e.escURL(l)) {
			safe = false
		}
		return escaped
	}
	var links []string
	dots := false
	for n := int64(1); n <= total; n++ {
		if n == current {
			links = append(links, `<span aria-current="page" class="page-numbers current">`+numberFormat(n)+"</span>")
			dots = true
			continue
		}
		if n <= end || current != 0 && n >= current-mid && n <= current+mid || n > total-end {
			links = append(links, `<a class="page-numbers" href="`+link(n)+`">`+numberFormat(n)+"</a>")
			dots = true
		} else if dots {
			links = append(links, `<span class="page-numbers dots">&hellip;</span>`)
			dots = false
		}
	}
	if !safe {
		return ""
	}
	return strings.Join(links, "\n")
}

func after(s, sep string) string {
	_, rest, _ := strings.Cut(s, sep)
	return rest
}

// requestQuery is the query string of get_pagenum_link(): the request's,
// paged taken out.
func (e *Env) requestQuery() (string, bool) {
	uri := DecodeEntities(e.Host.Call("REQUEST_URI").String())
	_, query, ok := strings.Cut(uri, "?")
	if !ok {
		return "", false
	}
	if i := strings.IndexByte(query, '#'); i >= 0 {
		query = query[:i]
	}
	args := parseStr(query)
	args.Unset("paged")
	if args.Len() == 0 {
		return "", false
	}
	return buildQuery(args), true
}

// parseStr is wp_parse_str(): PHP's parse_str(), brackets making arrays.
func parseStr(q string) V {
	out := NewArray()
	for _, pair := range strings.Split(q, "&") {
		if pair == "" {
			continue
		}
		k, v, _ := strings.Cut(pair, "=")
		k, v = urlDecode(k), urlDecode(v)
		if i := strings.IndexByte(k, 0); i >= 0 {
			k = k[:i]
		}
		base, path := k, []string(nil)
		if open := strings.IndexByte(k, '['); open > 0 {
			rest := k[open:]
			base = k[:open]
			for strings.HasPrefix(rest, "[") {
				end := strings.IndexByte(rest, ']')
				if end < 0 {
					if path == nil {
						base = k[:open] + "_" + rest[1:]
					}
					break
				}
				path = append(path, rest[1:end])
				rest = rest[end+1:]
			}
		}
		base = strings.NewReplacer(" ", "_", ".", "_").Replace(base)
		if base == "" {
			continue
		}
		setPath(out, append([]string{base}, path...), S(v))
	}
	return out
}

func setPath(a V, path []string, v V) {
	key := path[0]
	if len(path) == 1 {
		if key == "" {
			a.Push(v)
		} else {
			a.Set(key, v)
		}
		return
	}
	next := a.Get(key)
	if key == "" || next.K != Arr {
		next = NewArray()
		if key == "" {
			a.Push(next)
		} else {
			a.Set(key, next)
		}
	}
	setPath(next, path[1:], v)
}

// urlDecode is urldecode(): plus signs and valid percent escapes.
func urlDecode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '+':
			b.WriteByte(' ')
		case c == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]):
			n, _ := strconv.ParseUint(s[i+1:i+3], 16, 8)
			b.WriteByte(byte(n))
			i += 2
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// urlEncode is urlencode().
func urlEncode(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "~", "%7E") }

// urlEncodeDeep is urlencode_deep().
func urlEncodeDeep(v V) V {
	if v.K != Arr {
		return S(urlEncode(v.String()))
	}
	out := NewArray()
	for i, k := range v.A.Keys {
		out.Set(k, urlEncodeDeep(v.A.Vals[i]))
	}
	return out
}

// buildQuery is build_query(): pairs joined without encoding, nested keys
// as key%5Bsub%5D.
func buildQuery(args V) string {
	return strings.Join(queryParts(args, ""), "&")
}

func queryParts(args V, prefix string) []string {
	var parts []string
	for i, k := range args.A.Keys {
		v := args.A.Vals[i]
		if prefix != "" {
			k = prefix + "%5B" + k + "%5D"
		}
		switch {
		case v.K == Null:
		case v.K == Arr:
			parts = append(parts, queryParts(v, k)...)
		case v.K == Bool && !Truthy(v):
			parts = append(parts, k+"=0")
		default:
			parts = append(parts, k+"="+v.String())
		}
	}
	return parts
}

// addQueryArgs is add_query_arg( $args, $uri ) for a relative URI.
func addQueryArgs(args V, uri string) string {
	frag := ""
	if i := strings.IndexByte(uri, '#'); i >= 0 {
		uri, frag = uri[:i], uri[i:]
	}
	base, query := uri+"?", ""
	if b, q, ok := strings.Cut(uri, "?"); ok {
		base, query = b+"?", q
	} else if strings.Contains(uri, "=") {
		base, query = "", uri
	}
	qs := urlEncodeDeep(parseStr(query))
	for i, k := range args.A.Keys {
		qs.Set(k, args.A.Vals[i])
	}
	for i := len(qs.A.Keys) - 1; i >= 0; i-- {
		if v := qs.A.Vals[i]; v.K == Bool && !Truthy(v) {
			qs.Unset(qs.A.Keys[i])
		}
	}
	ret := strings.Trim(buildQuery(qs), "?")
	ret = trailingEquals(ret)
	ret = strings.TrimRight(base+ret+frag, "?")
	return strings.Replace(ret, "?#", "#", 1)
}

// trailingEquals is preg_replace( '#=(&|$)#', '$1', $ret ).
func trailingEquals(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '=' && (i+1 == len(s) || s[i+1] == '&') {
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// addQueryArg is add_query_arg( $key, $value ) on the request URI.
func (e *Env) addQueryArg(key, value string) string {
	return addQueryArgs(Map(key, value), e.Host.Call("REQUEST_URI").String())
}

// safeRequestURL is generateblocks_is_safe_request_url().
func (e *Env) safeRequestURL(u string) bool {
	if u == "" {
		return true
	}
	site := strings.TrimRight(e.Host.Call("home_url").String(), "/\\")
	if site != "" && strings.HasPrefix(u, site) {
		u = u[len(site):]
	}
	if strings.HasPrefix(u, "/") {
		u = u[cspan(u, "[]&?#", 0):]
	}
	u = strings.NewReplacer("&#038;", "", "&#039;", "").Replace(u)
	return !strings.ContainsAny(u, "[];")
}
