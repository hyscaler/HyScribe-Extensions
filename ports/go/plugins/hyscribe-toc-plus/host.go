// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"net/url"
	"strconv"

	"hyscribe-toc-plus/hs"
	"hyscribe-toc-plus/toc"
)

// host is the request's WordPress as package toc reads it.
type host struct {
	queried    *int64
	published  map[string][]toc.Post
	protected  map[string]map[int64]bool
	categories []toc.Term
}

func (h *host) Is(tag string) bool { return hs.Is(tag) }

func (h *host) TheID() int64 {
	var id int64
	if v, err := hs.Get("get_the_ID"); err == nil {
		id = toc.Int(fromHost(v))
	}
	if id < 1 && hs.Is("is_singular") {
		// Outside the loop of a block template the global post is the
		// page's own.
		id = h.QueriedID()
	}
	return id
}

func (h *host) QueriedID() int64 {
	if h.queried == nil {
		id := toc.Int(get("get_queried_object_id"))
		h.queried = &id
	}
	return *h.queried
}

func asPost(p hs.Post) toc.Post {
	return toc.Post{ID: int64(p.ID), Type: p.PostType, Status: p.Status, Parent: int64(p.Parent), Title: p.Title, Content: p.Content}
}

func (h *host) Post(id int64) (toc.Post, bool) {
	p, ok := hs.GetPost(id)
	if !ok {
		return toc.Post{}, false
	}
	return asPost(p), true
}

// Protected asks for the posts of the type with a password and this title:
// a post record does not say.
func (h *host) Protected(post toc.Post) bool {
	key := post.Type + "\x00" + post.Title
	ids, ok := h.protected[key]
	if !ok {
		ids = map[int64]bool{}
		for _, p := range h.query(map[string]any{"post_type": post.Type, "post_status": post.Status, "title": post.Title,
			"has_password": true, "posts_per_page": -1, "ignore_sticky_posts": true}) {
			ids[p.ID] = true
		}
		if h.protected == nil {
			h.protected = map[string]map[int64]bool{}
		}
		h.protected[key] = ids
	}
	return ids[post.ID]
}

// query is a WP_Query's posts, none when the host does not serve it.
func (h *host) query(args map[string]any) []toc.Post {
	m := toc.NewMap()
	for _, k := range []string{"post_type", "post_status", "title", "has_password", "posts_per_page", "order", "orderby", "ignore_sticky_posts"} {
		switch v := args[k].(type) {
		case nil:
		case int:
			m.Set(k, toc.Number(int64(v)))
		default:
			m.Set(k, v)
		}
	}
	posts, ok := hs.Posts(toc.EncodeJSON(m))
	if !ok {
		return nil
	}
	out := make([]toc.Post, len(posts))
	for i, p := range posts {
		out[i] = asPost(p)
	}
	return out
}

func (h *host) Published(postType, order string, orderby any) []toc.Post {
	key := postType + "\x00" + order + "\x00" + toc.EncodeJSON(orderby)
	if posts, ok := h.published[key]; ok {
		return posts
	}
	args := map[string]any{"post_type": postType, "post_status": "publish", "posts_per_page": -1, "order": order, "orderby": orderby}
	// Sticky posts lead a list of posts, which the other types have none of.
	if postType != "post" {
		args["ignore_sticky_posts"] = true
	}
	posts := h.query(args)
	if h.published == nil {
		h.published = map[string][]toc.Post{}
	}
	h.published[key] = posts
	return posts
}

func (h *host) Permalink(id int64) string {
	return toc.Str(get("get_permalink", hs.Int(id)))
}

func (h *host) EscURL(u string) string { return toc.Str(get("esc_url", hs.Text(u))) }

func (h *host) KsesPost(html string) string { return toc.Str(get("wp_kses_post", hs.Text(html))) }

func (h *host) Server(name string) string { return hs.Server(name) }

func (h *host) HomeURL() string { return toc.Str(get("home_url", hs.Text("/"))) }

func (h *host) RestPath() string {
	u, err := url.Parse(toc.Str(get("rest_url")))
	// With plain permalinks rest_url() is index.php with a rest_route
	// query, which the request's query shows.
	if err != nil || u.RawQuery != "" {
		return ""
	}
	return u.EscapedPath()
}

func (h *host) PageForPosts() int64 {
	v, ok := hs.GetOption("page_for_posts")
	if !ok {
		return 0
	}
	return toc.Int(fromHost(v))
}

func term(v any) (toc.Term, bool) {
	m, ok := v.(*toc.Map)
	if !ok {
		return toc.Term{}, false
	}
	get := func(key string) any { x, _ := m.Get(key); return x }
	return toc.Term{ID: toc.Int(get("term_id")), Name: toc.Str(get("name")), Parent: toc.Int(get("parent"))}, true
}

func (h *host) Categories() []toc.Term {
	if h.categories == nil {
		args := `{"taxonomy":"category","hide_empty":true,"orderby":"name","order":"ASC","number":1000}`
		h.categories = []toc.Term{}
		for _, v := range toc.Values(get("get_terms", hs.JSON(args))) {
			if t, ok := term(v); ok {
				h.categories = append(h.categories, t)
			}
		}
	}
	return h.categories
}

func (h *host) Term(id int64) (toc.Term, bool) {
	return term(get("get_term", hs.Int(id), hs.Text("category")))
}

func (h *host) TermLink(id int64) string {
	return toc.Str(get("get_term_link", hs.Int(id), hs.Text("category")))
}

func (h *host) QueriedTaxonomy() string {
	m, ok := get("get_queried_object").(*toc.Map)
	if !ok {
		return ""
	}
	v, _ := m.Get("taxonomy")
	return toc.Str(v)
}

func (h *host) RegisterScript(handle, src string, deps []string, version string, footer bool) {
	_ = hs.Register(hs.Script, handle, src, deps, version, strconv.FormatBool(footer))
}

func (h *host) DeregisterScript(handle string) { _ = hs.Deregister(hs.Script, handle) }

func (h *host) RegisterStyle(handle, src, version string) {
	_ = hs.Register(hs.Style, handle, src, nil, version, "all")
}

func (h *host) Enqueue(script bool, handle string) {
	kind := hs.Style
	if script {
		kind = hs.Script
	}
	_ = hs.Enqueue(kind, handle)
}

func (h *host) InlineStyle(handle, css string) { _ = hs.AddInline(hs.Style, handle, css) }

func (h *host) Localize(handle, name string, vars *toc.Map) {
	_ = hs.Localize(handle, name, toc.EncodeJSON(vars))
}
