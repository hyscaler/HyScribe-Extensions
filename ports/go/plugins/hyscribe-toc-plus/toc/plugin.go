// SPDX-License-Identifier: AGPL-3.0-or-later

// Package toc is Table of Contents Plus 202609.1's front end: the table of
// contents, its shortcodes and sitemaps, its widget, its assets and its
// settings. It reads WordPress through Host and imports no bindings, so it
// tests natively.
package toc

import (
	"strings"
)

// Plugin is a request's Frontend object: the options its shortcodes change,
// whether [no_toc] ran, and the anchors used so far.
type Plugin struct {
	Host Host
	Opts Options

	hidden  bool
	anchors map[string]int
}

// New is the plugin of a request.
func New(h Host, opts Options) *Plugin { return &Plugin{Host: h, Opts: opts} }

// globalPost is the global $post.
func (p *Plugin) globalPost() (Post, bool) {
	id := p.Host.TheID()
	if id <= 0 {
		return Post{}, false
	}
	return p.Host.Post(id)
}

// Title is get_the_title() of a post.
func (p *Plugin) Title(post Post) string {
	title := post.Title
	switch {
	case p.Host.Protected(post):
		title = "Protected: " + title
	case post.Status == "private":
		title = "Private: " + title
	}
	return TheTitle(title)
}

func (p *Plugin) currentTitle() string {
	post, ok := p.globalPost()
	if !ok {
		return ""
	}
	return p.Title(post)
}

// pageTitle replaces the title placeholders.
func (p *Plugin) pageTitle(text string) string {
	for _, placeholder := range []string{"%PAGE_TITLE%", "%PAGE_NAME%"} {
		if strings.Contains(text, placeholder) {
			text = strings.ReplaceAll(text, placeholder, p.currentTitle())
		}
	}
	return text
}

// isREST reports a REST API request, as REST_REQUEST is defined there.
func (p *Plugin) isREST() bool {
	uri := p.Host.Server("REQUEST_URI")
	path, query, _ := strings.Cut(uri, "?")
	if rest := p.Host.RestPath(); rest != "" && rest != "/" && strings.HasPrefix(path, rest) {
		return true
	}
	for _, pair := range strings.Split(query, "&") {
		if name, value, _ := strings.Cut(pair, "="); name == "rest_route" && value != "" {
			return true
		}
	}
	return false
}
