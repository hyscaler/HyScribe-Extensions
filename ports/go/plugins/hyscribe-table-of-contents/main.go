// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Table of Contents: Easy Table of Contents 2.0.91's table of
// contents in posts and pages, its shortcodes, sticky toggle and sticky
// widget, its navigation schema and its settings page. The plugin's own
// logic is in package toc; this file wires it to the host.
package main

import (
	"encoding/json"
	"strconv"

	"hyscribe-table-of-contents/hs"
	"hyscribe-table-of-contents/toc"
)

const menuSlug = "table-of-contents"

// The callback numbers, the same in every instance.
const (
	cbCapture uint32 = iota
	cbContent
	cbShortcode
	cbSticky
	cbNoTOC
	cbEnqueue
	cbHead
	cbFooter
	cbListing
	cbTerm
	cbAdminInit
	cbPage
	cbSanitize
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:      register,
		Uninstall: uninstall,
		Callbacks: []hs.Callback{
			cbCapture:   filter(func(s string) string { return current().Capture(s) }),
			cbContent:   filter(func(s string) string { return current().TheContent(s) }),
			cbShortcode: shortcode,
			cbSticky: func(args []hs.Value) (hs.Value, error) {
				return hs.Text(current().StickyWidget(atts(arg(args, 0)))), nil
			},
			cbNoTOC: func(args []hs.Value) (hs.Value, error) {
				return hs.Text(current().NoTOC(toc.Str(fromHost(arg(args, 1))))), nil
			},
			cbEnqueue:   action(func() string { current().Enqueue(); return "" }),
			cbHead:      action(func() string { return current().Schema() }),
			cbFooter:    action(func() string { return current().Footer() }),
			cbListing:   action(func() string { current().CaptureListing(); return "" }),
			cbTerm:      filter(func(s string) string { return current().TermDescription(s) }),
			cbAdminInit: action(adminInit),
			cbPage:      action(page),
			cbSanitize:  sanitize,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddAction("template_redirect", cbListing, 0, 0) },
		func() error { return hs.AddFilter("the_content", cbCapture, 10, 1) },
		func() error { return hs.AddFilter("the_content", cbContent, 100, 1) },
		func() error { return hs.AddFilter("term_description", cbTerm, 99, 1) },
		func() error { return hs.AddShortcode("ez-toc", cbShortcode) },
		func() error { return hs.AddShortcode("toc", cbShortcode) },
		func() error { return hs.AddShortcode("ez-toc-widget-sticky", cbSticky) },
		func() error { return hs.AddShortcode("no-ez-toc", cbNoTOC) },
		func() error { return hs.AddShortcode("no-toc", cbNoTOC) },
		func() error { return hs.AddAction("wp_enqueue_scripts", cbEnqueue, 10, 0) },
		func() error { return hs.AddAction("wp_head", cbHead, 10, 0) },
		func() error { return hs.AddAction("wp_footer", cbFooter, 10, 0) },
		func() error { return hs.AddAction("admin_init", cbAdminInit, 10, 0) },
		func() error {
			return hs.AddMenuPage("Table of Contents", "Table of Contents", "manage_options", menuSlug, cbPage, "dashicons-editor-ol", 81)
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

// uninstall is uninstall.php: the plugin's options go when its settings
// say so.
func uninstall() error {
	if !options().Has("delete-data-on-uninstall") {
		return nil
	}
	for _, name := range []string{toc.OptionName, "ez-toc-post-meta-content", "ez_toc_do_activation_redirect"} {
		if err := hs.DeleteOption(name); err != nil {
			return err
		}
	}
	return nil
}

// adminInit is ezTOC_Option::register(): the defaults saved when there are
// no settings yet.
func adminInit() string {
	if _, ok := hs.GetOption(toc.OptionName); !ok {
		hs.AddOption(toc.OptionName, hs.JSON(toc.EncodeJSON(toc.Defaults())))
	}
	return ""
}

func page() string {
	action, _ := hs.Get("admin_url", hs.Text("options.php"))
	return toc.Page(options(), hs.SettingsFields(toc.OptionName), toc.Str(fromHost(action)))
}

func sanitize(args []hs.Value) (hs.Value, error) {
	posted := false
	if p, ok := toc.DecodeJSON(hs.PostJSON()).(*toc.Map); ok {
		ref, _ := p.Get("_wp_http_referer")
		posted = toc.Truthy(ref)
	}
	return hs.JSON(toc.EncodeJSON(toc.Sanitize(fromHost(arg(args, 0)), options(), posted))), nil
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
		return toc.NewOptions("", false)
	}
	return toc.NewOptions(toc.EncodeJSON(fromHost(v)), true)
}

func arg(args []hs.Value, i int) hs.Value {
	if i < len(args) {
		return args[i]
	}
	return hs.Null()
}

func filter(f func(string) string) hs.Callback {
	return func(args []hs.Value) (hs.Value, error) {
		return hs.Text(f(toc.Str(fromHost(arg(args, 0))))), nil
	}
}

func action(f func() string) hs.Callback {
	return func([]hs.Value) (hs.Value, error) {
		if out := f(); out != "" {
			return hs.Text(out), nil
		}
		return hs.Null(), nil
	}
}

func shortcode(args []hs.Value) (hs.Value, error) {
	return hs.Text(current().Shortcode(atts(arg(args, 0)), toc.Str(fromHost(arg(args, 1))))), nil
}

// atts are a shortcode's attributes as strings, as the parser gives them.
func atts(v hs.Value) toc.Atts {
	out := toc.Atts{}
	if m, ok := fromHost(v).(*toc.Map); ok {
		for _, k := range m.Keys() {
			x, _ := m.Get(k)
			out[k] = toc.Str(x)
		}
	}
	return out
}

// fromHost is a host value as package toc reads it.
func fromHost(v hs.Value) any {
	switch v.F0 {
	case hs.KindBool:
		return v.F1 != 0
	case hs.KindInt:
		return json.Number(strconv.FormatInt(v.F1, 10))
	case hs.KindFloat:
		return json.Number(strconv.FormatFloat(v.F2, 'g', -1, 64))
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
