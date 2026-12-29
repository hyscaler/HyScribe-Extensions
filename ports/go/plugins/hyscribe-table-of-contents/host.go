// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"strconv"

	"hyscribe-table-of-contents/hs"
	"hyscribe-table-of-contents/toc"
)

// host is the request's WordPress as package toc reads it.
type host struct {
	queried *int64
	uniqid  int64
}

func (h *host) Is(tag string) bool {
	// The host answers in_the_loop only; the loop it answers is the main
	// query's.
	if tag == "is_main_query" {
		return true
	}
	return hs.Is(tag)
}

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

func (h *host) Post(id int64) (toc.Post, bool) {
	p, ok := hs.GetPost(id)
	if !ok {
		return toc.Post{}, false
	}
	return toc.Post{ID: int64(p.ID), Type: p.PostType, Title: p.Title, Content: p.Content}, true
}

func (h *host) Meta(id int64, key string) any {
	if id == 0 {
		return ""
	}
	values := hs.PostMeta(id, key)
	if len(values) == 0 {
		return ""
	}
	return fromHost(values[0])
}

func (h *host) Permalink(id int64) string {
	return toc.Str(get("get_permalink", hs.Int(id)))
}

func (h *host) EscURL(url string) string { return toc.Str(get("esc_url", hs.Text(url))) }

func (h *host) Server(name string) string { return hs.Server(name) }

func (h *host) PageVar() string {
	v, _ := hs.QueryVar("page")
	return v
}

func (h *host) PluginActive(file string) bool {
	return toc.Truthy(get("is_plugin_active", hs.Text(file)))
}

func (h *host) ThemeName() string {
	if m, ok := get("wp_get_theme").(*toc.Map); ok {
		name, _ := m.Get("Name")
		return toc.Str(name)
	}
	return ""
}

func (h *host) Title() string {
	p, ok := h.Post(h.TheID())
	if !ok {
		return ""
	}
	return toc.TheTitle(p.Title)
}

func (h *host) Render(id int64) (string, bool) { return hs.TheContent(id) }

// TermDescription is the queried term's description, as is_category()
// and is_tax() pages show it.
func (h *host) TermDescription() string {
	q, ok := get("get_queried_object").(*toc.Map)
	if !ok {
		return ""
	}
	id, _ := q.Get("term_id")
	tax, _ := q.Get("taxonomy")
	if term, ok := get("get_term", hs.Int(toc.Int(id)), hs.Text(toc.Str(tax))).(*toc.Map); ok {
		d, _ := term.Get("description")
		return toc.Str(d)
	}
	return ""
}

// Uniqid is uniqid(): the time in hexadecimal and five more digits, here a
// count where PHP has the microseconds.
func (h *host) Uniqid() string {
	h.uniqid++
	return strconv.FormatInt(hs.Time(), 16) + leftPad(strconv.FormatInt(h.uniqid, 16), 5)
}

func leftPad(s string, n int) string {
	for len(s) < n {
		s = "0" + s
	}
	return s
}

func (h *host) Option(name string) any {
	v, ok := hs.GetOption(name)
	if !ok {
		return nil
	}
	return fromHost(v)
}

func (h *host) RegisterScript(handle, src string, deps []string, version string, footer bool) {
	_ = hs.Register(hs.Script, handle, src, deps, version, strconv.FormatBool(footer))
}

func (h *host) RegisterStyle(handle, src string, deps []string, version string) {
	_ = hs.Register(hs.Style, handle, src, deps, version, "all")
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
