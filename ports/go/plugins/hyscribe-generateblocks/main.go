// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe GenerateBlocks: GenerateBlocks 2.5.2's front end, its blocks'
// markup and CSS, its queries and dynamic tags. The plugin's own logic is
// in package gb; this file wires it to the host.
package main

import (
	"hyscribe-generateblocks/gb"
	"hyscribe-generateblocks/hs"
)

// optionName is the option the settings are kept in, and their group.
const optionName = "generateblocks"

// The callback numbers, the same in every instance.
const (
	cbPrint uint32 = iota
	cbRender
	cbLate
	cbExcerptWrappers
	cbExcerptBlocks
	cbPage
	cbSanitize
	cbEditorPermissions
	cbEditorAssets
	cbCanManage
	cbCanEdit
	cbSettingsRoute
	cbOnboardingRoute
	cbAttachmentRoute
	cbTagsRoute
	cbQueryRoute
)

// namespace is the plugin's REST namespace.
const namespace = "generateblocks/v1"

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init: register,
		Callbacks: []hs.Callback{
			cbPrint:  printCSS,
			cbRender: func(a []hs.Value) (hs.Value, error) { return renderBlock(a, false) },
			cbLate:   func(a []hs.Value) (hs.Value, error) { return renderBlock(a, true) },

			cbExcerptWrappers: excerptBlocks(gb.ExcerptWrapperBlocks),
			cbExcerptBlocks:   excerptBlocks(gb.ExcerptBlocks),

			cbPage:     settingsPage,
			cbSanitize: sanitize,

			cbEditorPermissions: editorPermissions,
			cbEditorAssets:      editorAssets,
			cbCanManage:         can("manage_options"),
			cbCanEdit:           can("edit_posts"),
			cbSettingsRoute:     settingsRoute,
			cbOnboardingRoute:   onboardingRoute,
			cbAttachmentRoute:   attachmentRoute,
			cbTagsRoute:         tagsRoute,
			cbQueryRoute:        queryRoute,
		},
	})
}

func register() error {
	priority := fromHost(hs.ApplyFilters("generateblocks_dynamic_css_priority", hs.Int(25))).Int()
	steps := []func() error{
		func() error { return hs.AddAction("wp_enqueue_scripts", cbPrint, int32(priority), 0) },
		func() error { return hs.AddFilter("render_block", cbRender, 10, 2) },
		func() error { return hs.AddFilter("render_block", cbLate, 20, 2) },
		func() error { return hs.AddFilter("excerpt_allowed_wrapper_blocks", cbExcerptWrappers, 10, 1) },
		func() error { return hs.AddFilter("excerpt_allowed_blocks", cbExcerptBlocks, 10, 1) },
		// PHP's top level page is a dashboard of links, which is not
		// ported: it shows the settings, and Settings goes first so that
		// the menu leads there.
		func() error {
			return hs.AddMenuPage("GenerateBlocks", "GenerateBlocks", "manage_options", "generateblocks", cbPage)
		},
		func() error {
			return hs.AddSubmenuPage("generateblocks", "Settings", "Settings", "manage_options", "generateblocks-settings", cbPage, 0)
		},
		func() error { return hs.RegisterSetting(optionName, optionName, cbSanitize) },
		func() error { return hs.AddAction("enqueue_block_editor_assets", cbEditorPermissions, 0, 0) },
		func() error { return hs.AddAction("enqueue_block_editor_assets", cbEditorAssets, 10, 0) },
		func() error {
			return hs.Route(namespace, "/settings", editable, cbSettingsRoute, cbCanManage, "{}")
		},
		func() error {
			return hs.Route(namespace, "/onboarding", editable, cbOnboardingRoute, cbCanEdit, "{}")
		},
		func() error {
			return hs.Route(namespace, "/get-attachment-by-url", []string{"GET"}, cbAttachmentRoute, cbCanEdit, "{}")
		},
		func() error {
			return hs.Route(namespace, "/dynamic-tag-replacements", []string{"POST"}, cbTagsRoute, cbCanEdit, "{}")
		},
		func() error {
			return hs.Route(namespace, "/get-wp-query", []string{"POST"}, cbQueryRoute, cbCanEdit, "{}")
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// env is the request's state: a fresh instance serves each request.
var env *gb.Env

func state() *gb.Env {
	if env == nil {
		options, _ := hs.GetOption(optionName)
		env = gb.NewEnv(fromHost(options), hs.Is("is_rtl"), host{})
	}
	return env
}

// printCSS is print_inline_css() on wp_enqueue_scripts.
func printCSS([]hs.Value) (hs.Value, error) {
	e := state()
	e.Start()
	post := ""
	if p, ok := hs.GetPost(host{}.Call("get_the_ID").Int()); ok {
		post = p.Content
	}
	widgets, _ := hs.GetOption("widget_block")
	e.DynamicCSS(gb.ParseBlocks(e.ContentForCSS(post, fromHost(widgets))))
	css := e.InlineCSS()
	if css == "" {
		return hs.Null(), nil
	}
	if err := hs.Register(hs.Style, "generateblocks", "", "", "all"); err != nil {
		return hs.Null(), err
	}
	if err := hs.Enqueue(hs.Style, "generateblocks"); err != nil {
		return hs.Null(), err
	}
	return hs.Null(), hs.AddInlineStyle("generateblocks", css)
}

// renderBlock is the render callbacks and render_block filters of the
// plugin's blocks.
func renderBlock(args []hs.Value, late bool) (hs.Value, error) {
	if len(args) < 2 {
		return hs.Null(), nil
	}
	content := fromHost(args[0]).String()
	// Most blocks of a page are not the plugin's: their name is read
	// without decoding the block at all, and the plugin's own without the
	// inner blocks it does not read.
	if args[1].F0 != hs.KindJSON {
		return hs.Text(content), nil
	}
	b, ok := gb.Handed(args[1].F3, late)
	if !ok {
		return hs.Text(content), nil
	}
	e := state()
	if late {
		return hs.Text(e.LateFilter(content, b)), nil
	}
	id := host{}.Call("get_the_ID").Int()
	return hs.Text(e.RenderBlock(content, b, &gb.Ctx{PostID: id, Source: id})), nil
}

func excerptBlocks(names []string) hs.Callback {
	return func(args []hs.Value) (hs.Value, error) {
		if len(args) == 0 {
			return hs.Null(), nil
		}
		return toHost(gb.AddExcerptBlocks(fromHost(args[0]), names)), nil
	}
}

// settingsPage is the Settings screen.
func settingsPage([]hs.Value) (hs.Value, error) {
	fields, err := hs.SettingsFields(optionName)
	if err != nil {
		return hs.Null(), err
	}
	action, err := hs.Get("admin_url", hs.Text("options.php"))
	if err != nil {
		return hs.Null(), err
	}
	return hs.Text(state().SettingsPage(fromHost(action).String(), fields)), nil
}

// sanitize is the setting's sanitize callback. It runs for every write of
// the option, and checks only a save of the Settings screen's form.
func sanitize(args []hs.Value) (hs.Value, error) {
	if len(args) == 0 {
		return hs.Null(), nil
	}
	post, err := hs.PostJSON()
	if err != nil {
		return hs.Null(), err
	}
	if form, _ := gb.DecodeJSON(post); !form.Get("option_page").Is(optionName) {
		return args[0], nil
	}
	stored, _ := hs.GetOption(optionName)
	return toHost(gb.SanitizeSettings(fromHost(args[0]), fromHost(stored))), nil
}

// fromHost is a value the host handed over as gb reads PHP's.
func fromHost(v hs.Value) gb.V {
	switch v.F0 {
	case hs.KindBool:
		return gb.B(v.F1 != 0)
	case hs.KindInt:
		return gb.I(v.F1)
	case hs.KindFloat:
		return gb.F(v.F2)
	case hs.KindText:
		return gb.S(v.F3)
	case hs.KindJSON:
		decoded, _ := gb.DecodeJSON(v.F3)
		return decoded
	}
	return gb.V{}
}

func toHost(v gb.V) hs.Value {
	switch v.K {
	case gb.Null:
		return hs.Null()
	case gb.Bool:
		return hs.Bool(gb.Truthy(v))
	case gb.Int:
		return hs.Int(v.I)
	case gb.Float:
		return hs.Value{F0: hs.KindFloat, F2: v.F}
	case gb.Str:
		return hs.Text(v.S)
	}
	return hs.JSON(gb.EncodeJSON(v))
}

func toHostAll(args []gb.V) []hs.Value {
	out := make([]hs.Value, len(args))
	for i, a := range args {
		out[i] = toHost(a)
	}
	return out
}

// host answers gb's questions through the SDK.
type host struct{}

// Apply hands the value over only where another extension has a callback
// on the hook: with none, PHP's apply_filters() answers the value as it is.
func (host) Apply(hook string, value gb.V, args ...gb.V) gb.V {
	if !hs.Hooked(hook) {
		return value
	}
	return fromHost(hs.ApplyFilters(hook, toHost(value), toHostAll(args)...))
}

func (host) Hooked(hook string) bool { return hs.Hooked(hook) }

func (host) Do(hook string, args ...gb.V) {
	if !hs.Hooked(hook) {
		return
	}
	if len(args) == 0 {
		args = []gb.V{{}}
	}
	hs.ApplyFilters(hook, toHost(args[0]), toHostAll(args[1:])...)
}

func (host) Current() gb.V {
	if s, ok := hs.Current(); ok {
		return gb.S(s)
	}
	return gb.B(false)
}

func (host) DidAction(hook string) int64 { return hs.DidAction(hook) }

// get is $_GET, read once a request.
var get *gb.V

func (host) GetParam(name string) gb.V {
	if get == nil {
		v, _ := gb.DecodeJSON(hs.GetJSON())
		get = &v
	}
	return get.Get(name)
}

func (host) Post(id int64) (gb.Post, bool) {
	p, ok := hs.GetPost(id)
	if !ok {
		return gb.Post{}, false
	}
	return post(p), true
}

func post(p hs.Post) gb.Post {
	return gb.Post{ID: int64(p.ID), Type: p.PostType, Status: p.Status, Name: p.Name, Title: p.Title,
		Content: p.Content, Excerpt: p.Excerpt, DateGMT: p.DateGmt, ModifiedGMT: p.ModifiedGmt,
		Author: int64(p.Author), Parent: int64(p.Parent), MenuOrder: int64(p.MenuOrder)}
}

func (host) Query(args gb.V) *gb.Found {
	found, ok := hs.Posts(gb.EncodeJSON(args))
	if !ok {
		return nil
	}
	out := &gb.Found{Total: int64(found.Total), MaxPages: int64(found.MaxPages)}
	for _, p := range found.Posts.Slice() {
		out.Posts = append(out.Posts, post(p))
	}
	return out
}

// served are the functions the host answers by name through context.get.
var served = map[string]bool{
	"get_the_ID": true, "esc_url": true, "esc_js": true, "get_permalink": true, "get_post_field": true,
	"the_title_attribute": true, "get_term_link": true, "get_author_posts_url": true, "get_the_terms": true,
	"get_the_author_meta": true, "get_avatar_url": true, "get_the_excerpt": true, "wp_kses_post": true,
	"get_bloginfo": true, "sanitize_text_field": true, "is_plugin_active": true,
}

func (h host) Call(name string, args ...gb.V) gb.V {
	switch {
	case served[name]:
		v, err := hs.Get(name, toHostAll(args)...)
		if err != nil {
			return gb.V{}
		}
		return fromHost(v)
	case name == "home_url":
		return h.Call("get_bloginfo", gb.S("url"))
	case name == "REQUEST_URI":
		return gb.S(hs.Server("REQUEST_URI"))
	case name == "get_option":
		v, ok := hs.GetOption(args[0].String())
		if !ok {
			return gb.B(false)
		}
		return fromHost(v)
	case name == "is_home" || name == "is_paged":
		return gb.B(hs.Is(name))
	case name == "current_user_can":
		if len(args) > 1 {
			return gb.B(hs.CanFor(args[0].String(), toHost(args[1])))
		}
		return gb.B(hs.Can(args[0].String()))
	case name == "get_post_meta":
		v, ok := hs.PostMeta(args[0].Int(), args[1].String())
		if !ok {
			return gb.S("")
		}
		return fromHost(v)
	case name == "get_post_thumbnail_id":
		return gb.I(hs.ThumbnailID(args[0].Int()))
	case name == "wp_get_attachment_url":
		if u, ok := hs.AttachmentURL(args[0].Int()); ok {
			return gb.S(u)
		}
		return gb.B(false)
	case name == "wp_get_attachment_image_src":
		u, w, ht, ok := hs.ImageSrc(args[0].Int(), toHost(args[1]))
		if !ok {
			return gb.B(false)
		}
		return gb.Map("0", u, "1", int(w), "2", int(ht))
	case name == "get_date_from_gmt":
		return gb.S(hs.DateFromGMT(args[0].String()))
	case name == "mysql2date":
		if v, ok := hs.Mysql2Date(args[0].String(), args[1].String()); ok {
			return fromHost(v)
		}
		return gb.B(false)
	case name == "wp_enqueue_script":
		handle := args[0].String()
		if !hs.IsEnqueued(handle) && hs.Register(hs.Script, handle, args[1].String(), args[3].String(), "true") == nil {
			_ = hs.Enqueue(hs.Script, handle)
		}
	}
	return gb.V{}
}
