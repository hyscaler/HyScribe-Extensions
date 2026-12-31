// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe TOC Plus: Table of Contents Plus 202609.1's table of contents in
// posts and pages, its [toc] and sitemap shortcodes, its widget and its
// settings. The plugin's own logic is in package toc; this file wires it to
// the host.
package main

import (
	"encoding/json"
	"strconv"

	"hyscribe-toc-plus/hs"
	"hyscribe-toc-plus/toc"
)

const (
	menuSlug   = "toc"
	widgetBase = "toc-widget"
)

// The callback numbers, the same in every instance.
const (
	cbContent uint32 = iota
	cbExcerpt
	cbTOC
	cbNoTOC
	cbSitemap
	cbSitemapPages
	cbSitemapCategories
	cbSitemapPosts
	cbEnqueue
	cbWidget
	cbPage
	cbSanitize
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init: register,
		Callbacks: []hs.Callback{
			cbContent:           content,
			cbExcerpt:           excerpt,
			cbTOC:               shortcode(func(a toc.Atts) string { return current().TOC(a) }),
			cbNoTOC:             shortcode(func(toc.Atts) string { return current().NoTOC() }),
			cbSitemap:           shortcode(func(toc.Atts) string { return current().Sitemap() }),
			cbSitemapPages:      shortcode(func(a toc.Atts) string { return current().SitemapPages(a) }),
			cbSitemapCategories: shortcode(func(a toc.Atts) string { return current().SitemapCategories(a) }),
			cbSitemapPosts:      shortcode(func(a toc.Atts) string { return current().SitemapPosts(a) }),
			cbEnqueue: func([]hs.Value) (hs.Value, error) {
				current().Enqueue()
				return hs.Null(), nil
			},
			cbWidget: func(args []hs.Value) (hs.Value, error) {
				return hs.Text(current().Widget(object(arg(args, 0)), object(arg(args, 1)))), nil
			},
			cbPage: func([]hs.Value) (hs.Value, error) {
				action, _ := hs.Get("admin_url", hs.Text("options.php"))
				return hs.Text(toc.Page(options(), hs.SettingsFields(toc.OptionName), toc.Str(fromHost(action)))), nil
			},
			cbSanitize: sanitize,
		},
	})
}

func register() error {
	shortcodes := []struct {
		tag string
		cb  uint32
	}{{"toc", cbTOC}, {"no_toc", cbNoTOC}, {"sitemap", cbSitemap}, {"sitemap_pages", cbSitemapPages},
		{"sitemap_categories", cbSitemapCategories}, {"sitemap_posts", cbSitemapPosts}}
	for _, s := range shortcodes {
		if err := hs.AddShortcode(s.tag, s.cb); err != nil {
			return err
		}
	}
	steps := []func() error{
		func() error { return hs.AddFilter("the_content", cbContent, 100, 1) },
		func() error { return hs.AddFilter("excerpt_allowed_blocks", cbExcerpt, 10, 1) },
		func() error { return hs.AddAction("wp_enqueue_scripts", cbEnqueue, 10, 0) },
		func() error {
			return hs.RegisterWidget(widgetBase, "TOC+", "toc_widget", "Display the table of contents in the sidebar with this widget", cbWidget)
		},
		func() error {
			return hs.AddOptionsPage("Table of Contents Plus", "ToC+", "manage_options", menuSlug, cbPage)
		},
		func() error { return hs.RegisterSetting(toc.OptionName, toc.OptionName, cbSanitize) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// excerpting is set between excerpt_remove_blocks() and the the_content
// that wp_trim_excerpt() runs next: the host has no get_the_excerpt for
// doing_filter() to see.
var excerpting bool

func excerpt(args []hs.Value) (hs.Value, error) {
	excerpting = true
	return arg(args, 0), nil
}

func content(args []hs.Value) (hs.Value, error) {
	if excerpting {
		excerpting = false
		return arg(args, 0), nil
	}
	return hs.Text(current().TheContent(toc.Str(fromHost(arg(args, 0))))), nil
}

func sanitize(args []hs.Value) (hs.Value, error) {
	posted, ok := toc.DecodeJSON(hs.PostJSON()).(*toc.Map)
	if ok {
		if page, _ := posted.Get("option_page"); page == toc.OptionName {
			return hs.JSON(toc.EncodeJSON(toc.Sanitize(fromHost(arg(args, 0)), options()))), nil
		}
	}
	return arg(args, 0), nil
}

// plugin is the request's plugin: a fresh instance serves each request.
var plugin *toc.Plugin

func current() *toc.Plugin {
	if plugin == nil {
		plugin = toc.New(&host{}, options())
	}
	return plugin
}

func options() toc.Options {
	v, ok := hs.GetOption(toc.OptionName)
	if !ok {
		return toc.NewOptions("")
	}
	return toc.NewOptions(toc.EncodeJSON(fromHost(v)))
}

func arg(args []hs.Value, i int) hs.Value {
	if i < len(args) {
		return args[i]
	}
	return hs.Null()
}

// object is an argument that is an array.
func object(v hs.Value) *toc.Map {
	if m, ok := fromHost(v).(*toc.Map); ok {
		return m
	}
	return toc.NewMap()
}

// shortcode is a shortcode's callback, its attributes as strings.
func shortcode(f func(toc.Atts) string) hs.Callback {
	return func(args []hs.Value) (hs.Value, error) {
		atts := toc.Atts{}
		m := object(arg(args, 0))
		for _, k := range m.Keys() {
			x, _ := m.Get(k)
			atts[k] = toc.Str(x)
		}
		return hs.Text(f(atts)), nil
	}
}

// fromHost is a host value as package toc reads it.
func fromHost(v hs.Value) any {
	switch v.F0 {
	case hs.KindBool:
		return v.F1 != 0
	case hs.KindInt:
		return json.Number(strconv.FormatInt(v.F1, 10))
	case hs.KindFloat:
		return v.F2
	case hs.KindText:
		return v.F3
	case hs.KindJSON:
		return toc.DecodeJSON(v.F3)
	}
	return nil
}

func get(name string, args ...hs.Value) any {
	v, err := hs.Get(name, args...)
	if err != nil {
		return nil
	}
	return fromHost(v)
}
