// SPDX-License-Identifier: GPL-3.0-only

// HyScribe Lightbox: Firelight Lightbox 2.3.27's lightboxes on the front
// end (FancyBox Legacy, Classic Reloaded and V2), its settings screen and
// its panel in the block editor. The plugin's own logic is in package lbx;
// this file wires it to the host.
package main

import (
	"hyscribe-lightbox/hs"
	"hyscribe-lightbox/lbx"
)

// pluginFile is the extension's plugin file, as the Plugins screen names it.
const pluginFile = "hyscribe-lightbox/hyscribe-lightbox.php"

// The callback numbers, the same in every instance.
const (
	cbEnqueue uint32 = iota
	cbHead
	cbFooter
	cbOnready
	cbAdminEnqueue
	cbEditor
	cbLinks
	cbPage
	cbValidateBoolean
	cbIntval
	cbTextField
	cbHexColor
	cbNumber
	cbColorVal
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:      register,
		Uninstall: uninstall,
		Callbacks: []hs.Callback{
			cbEnqueue:         enqueue,
			cbHead:            prints(false),
			cbFooter:          prints(true),
			cbOnready:         func(args []hs.Value) (hs.Value, error) { return arg(args, 0), nil },
			cbAdminEnqueue:    adminEnqueue,
			cbEditor:          editor,
			cbLinks:           links,
			cbPage:            page,
			cbValidateBoolean: sanitizer(lbx.ValidateBoolean),
			cbIntval:          sanitizer(lbx.IntvalS),
			cbTextField:       sanitizer(lbx.TextField),
			cbHexColor:        sanitizer(lbx.HexColor),
			cbNumber:          sanitizer(lbx.Number),
			cbColorVal:        sanitizer(lbx.ColorVal),
		},
	})
}

var sanitizeCallbacks = map[lbx.Sanitizer]uint32{
	lbx.ValidateBoolean: cbValidateBoolean,
	lbx.IntvalS:         cbIntval,
	lbx.TextField:       cbTextField,
	lbx.HexColor:        cbHexColor,
	lbx.Number:          cbNumber,
	lbx.ColorVal:        cbColorVal,
}

// register adds every hook once: priorities cannot follow
// fancybox_scriptPriority, as init runs once for every request.
func register() error {
	steps := []func() error{
		func() error { return hs.AddAction("wp_enqueue_scripts", cbEnqueue, 10, 0) },
		func() error { return hs.AddAction("wp_head", cbHead, 10, 0) },
		func() error { return hs.AddAction("wp_footer", cbFooter, 10, 0) },
		func() error { return hs.AddFilter("easy_fancybox_inline_script", cbOnready, 10, 1) },
		func() error { return hs.AddAction("admin_enqueue_scripts", cbAdminEnqueue, 10, 1) },
		func() error { return hs.AddAction("enqueue_block_editor_assets", cbEditor, 10, 0) },
		func() error { return hs.AddFilter("plugin_action_links_"+pluginFile, cbLinks, 10, 1) },
		func() error {
			return hs.AddMenuPage("Lightbox Settings - Firelight", "Lightbox", "manage_options", lbx.PageSlug, cbPage, "dashicons-format-image", 85)
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	for _, s := range lbx.Settings() {
		var cb *uint32
		if n, ok := sanitizeCallbacks[s.Sanitize]; ok {
			cb = &n
		}
		if err := hs.RegisterSetting(lbx.Group, s.Name, cb); err != nil {
			return err
		}
	}
	return nil
}

func uninstall() error {
	for _, name := range lbx.Uninstalled() {
		hs.DeleteOption(name)
	}
	return nil
}

// plan is the request's front end, made once: a fresh instance serves
// each request.
var plan *lbx.Plan

func current() *lbx.Plan {
	if plan == nil {
		debug, _ := hs.Constant("WP_DEBUG")
		p := lbx.Front(&lbx.Site{
			Opts:      options,
			PluginURL: text("plugin_dir_url"),
			Debug:     fromHost(debug).Truthy(),
			Time:      hs.Time(),
			Filters:   filters{},
		})
		plan = &p
	}
	return plan
}

func enqueue([]hs.Value) (hs.Value, error) {
	put(current().Assets)
	return hs.Null(), nil
}

// put registers, fills and queues a plan's assets.
func put(assets []*lbx.Asset) {
	for _, a := range assets {
		kind, placement := hs.Script, "false"
		if a.Footer {
			placement = "true"
		}
		if a.Style {
			kind, placement = hs.Style, a.Media
		}
		if a.Conditional != "" {
			// An old IE stylesheet: left out where the host keeps no
			// conditional comment for it, as browsers since IE 10 skip it.
			if hs.Register(kind, a.Handle, a.Src, a.Deps, a.Ver, placement) != nil || !hs.AddStyleData(a.Handle, "conditional", a.Conditional) {
				continue
			}
		} else if hs.Register(kind, a.Handle, a.Src, a.Deps, a.Ver, placement) != nil {
			continue
		}
		for _, data := range a.After {
			_ = hs.AddInline(kind, a.Handle, data)
		}
		if a.L10nName != "" {
			_ = hs.Localize(a.Handle, a.L10nName, a.L10n)
		}
		if a.Queued {
			_ = hs.Enqueue(kind, a.Handle)
		}
	}
}

// prints is the plugin's own wp_head or wp_footer callbacks of
// fancybox_pre45Compat.
func prints(footer bool) hs.Callback {
	return func([]hs.Value) (hs.Value, error) {
		out := ""
		for _, p := range current().Prints {
			if p.Footer == footer {
				out += p.HTML
			}
		}
		return hs.Text(out), nil
	}
}

func adminEnqueue(args []hs.Value) (hs.Value, error) {
	if fromHost(arg(args, 0)).String() == lbx.ScreenID {
		put(lbx.ScreenAssets(hs.Time(), text("admin_url", hs.Text("admin.php?page=firelight-pro"))))
	}
	return hs.Null(), nil
}

func editor([]hs.Value) (hs.Value, error) {
	settings := text("esc_url", hs.Text(text("admin_url", hs.Text("admin.php?page="+lbx.PageSlug))))
	put(lbx.EditorAssets(options, hs.Time(), settings))
	return hs.Null(), nil
}

// links is add_action_link(): the settings link first, as array_unshift()
// puts it, numbered keys counted again.
func links(args []hs.Value) (hs.Value, error) {
	given := fromHost(arg(args, 0))
	if given.K != lbx.Arr {
		return arg(args, 0), nil
	}
	out := lbx.NewArray()
	out.Append(lbx.Str(lbx.ActionLink(text("admin_url", hs.Text("admin.php?page="+lbx.PageSlug)))))
	for i := 0; i < given.A.Len(); i++ {
		k, v := given.A.At(i)
		if k.IsInt {
			out.Append(v)
		} else {
			out.SetKey(k, v)
		}
	}
	return toHost(lbx.ArrV(out)), nil
}

func page([]hs.Value) (hs.Value, error) {
	dir := text("esc_url", hs.Text(text("plugin_dir_url")))
	return hs.Text(lbx.Page(options, dir, hs.SettingsErrors(), hs.SettingsFields(lbx.Group))), nil
}

func sanitizer(s lbx.Sanitizer) hs.Callback {
	return func(args []hs.Value) (hs.Value, error) {
		v := fromHost(arg(args, 0))
		// Where PHP stops on a TypeError (an array posted to a colour
		// field), the port stores an empty text.
		out, _ := lbx.Sanitize(s, v)
		return hs.Text(out), nil
	}
}
