// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"errors"
	"net/url"
	"strconv"
	"strings"

	"hyscribe-stackable/hs"
	"hyscribe-stackable/stk"
)

// The block editor's assets and the REST routes its scripts read.

// editorPage is the page with the options the editor reads too.
func editorPage() *stk.Page {
	p := current()
	for _, name := range stk.SettingNames() {
		if _, ok := p.Opts[name]; ok {
			continue
		}
		if v, ok := hs.GetOption(name); ok {
			p.Opts[name] = fromHost(v)
		}
	}
	return p
}

// screenPostType is the post type of the editor's screen:
// post-new.php's post_type (post by default) or the edited post's.
func screenPostType() string {
	path, query, _ := strings.Cut(hs.Server("REQUEST_URI"), "?")
	args, _ := url.ParseQuery(query)
	switch strings.TrimSuffix(path[strings.LastIndexByte(path, '/')+1:], ".php") {
	case "post-new":
		if t := args.Get("post_type"); t != "" {
			return t
		}
		return "post"
	case "post":
		id, _ := strconv.ParseUint(args.Get("post"), 10, 64)
		if post, ok := hs.GetPost(id); ok {
			return post.PostType
		}
	}
	return ""
}

func optionText(name string) string {
	v, _ := hs.GetOption(name)
	return fromHost(v).String()
}

// editorAssets is what Stackable does on enqueue_block_editor_assets, and
// on enqueue_block_assets, which hs-admin does not fire to extensions on
// HyScribe 0.2.15 (README).
func editorAssets([]hs.Value) (hs.Value, error) {
	p := editorPage()
	calls := p.EditorAssets(stk.EditorSite{
		PluginURL: text("plugin_dir_url"),
		HomeURL:   text("home_url"),
		AdminURL:  text("admin_url"),
		SiteURL:   text("site_url"),
		Template:  optionText("template"),
		Locale:    text("get_locale"),
		WPVersion: text("get_bloginfo", hs.Text("version")),
		PostType:  screenPostType(),
		Nonce:     hs.CreateNonce("stackable"),
	})
	return hs.Null(), replay(calls)
}

// replay makes the calls through the host. hs-admin refuses a style
// registered with dependencies on HyScribe 0.2.15, so a style is registered
// without them, and the one of the plugin's own another needs is already
// enqueued before it. The first refusal is answered once every call is
// made.
func replay(calls []stk.AssetCall) error {
	var first error
	for _, c := range calls {
		var err error
		switch c.Op {
		case stk.OpRegister:
			if c.Style {
				err = hs.Register(true, c.Handle, c.Src, false)
			} else {
				err = hs.RegisterDeps(c.Handle, c.Src, c.Deps, c.Version)
			}
		case stk.OpEnqueue:
			err = hs.Enqueue(c.Style, c.Handle)
		case stk.OpInline:
			if c.Style {
				err = hs.AddInlineStyle(c.Handle, c.Data)
			} else {
				err = hs.AddInlineScript(c.Handle, c.Data)
			}
		case stk.OpLocalize:
			err = hs.Localize(c.Handle, c.Object, c.Data)
		case stk.OpTranslations:
			hs.SetScriptTranslations(c.Handle, stk.I18N)
		}
		if err != nil && first == nil {
			first = errors.New(c.Handle + ": " + err.Error())
		}
	}
	return first
}

// canEditPosts is the routes' permission callback.
func canEditPosts([]hs.Value) (hs.Value, error) {
	return toHost(stk.Value{K: stk.Bool, B: hs.Can("edit_posts")}), nil
}

// answer is a WP_REST_Response of 200 with the data.
func answer(data stk.Value) hs.Value {
	a := stk.NewArray()
	a.Set("status", stk.IntV(200))
	a.Set("headers", stk.ArrV(stk.NewArray()))
	a.Set("data", data)
	out, _ := stk.EncodeJSON(stk.ArrV(a))
	return hs.JSON(out)
}

// settingsRoute is GET stackable/v3/settings.
func settingsRoute([]hs.Value) (hs.Value, error) {
	return answer(editorPage().SettingsAnswer()), nil
}

// themeFontsRoute is GET stackable/v3/get_theme_fonts.
func themeFontsRoute([]hs.Value) (hs.Value, error) {
	return answer(current().ThemeFonts()), nil
}
