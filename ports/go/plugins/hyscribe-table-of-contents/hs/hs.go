// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/admin"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/assets"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/clock"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/context"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/guest"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/hooks"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/meta"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/options"
	postcontent "hyscribe-table-of-contents/internal/hyscribe/sdk/post-content"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/query"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/rewrite"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/shortcodes"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/superglobals"
	"hyscribe-table-of-contents/internal/hyscribe/sdk/types"
)

// Value is a PHP value as it crosses the boundary.
type Value = types.Value

func Null() Value           { return Value{F0: types.ValueKindNull} }
func Bool(b bool) Value     { return Value{F0: types.ValueKindBoolean, F1: b2i(b)} }
func Int(n int64) Value     { return Value{F0: types.ValueKindInt, F1: n} }
func Text(s string) Value   { return Value{F0: types.ValueKindText, F3: s} }
func JSON(raw string) Value { return Value{F0: types.ValueKindJSON, F3: raw} }

// Kinds of a Value.
const (
	KindNull  = types.ValueKindNull
	KindBool  = types.ValueKindBoolean
	KindInt   = types.ValueKindInt
	KindFloat = types.ValueKindFloat
	KindText  = types.ValueKindText
	KindJSON  = types.ValueKindJSON
)

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// Callback is a function the host may call back, by its number.
type Callback func(args []Value) (Value, error)

// Plugin is what the component exports. Callbacks is indexed by the numbers
// the plugin passed to the add_* functions, so it must be the same in every
// instance: a fresh instance serves each request and never runs Init again.
type Plugin struct {
	Init, Uninstall func() error
	Callbacks       []Callback
}

type unit = cm.Result[string, struct{}, string]

func result(err error) unit {
	if err != nil {
		return cm.Err[unit](err.Error())
	}
	return cm.OK[unit](struct{}{})
}

func run(f func() error) unit {
	if f == nil {
		return result(nil)
	}
	return result(f())
}

// Export wires the plugin to the component's exports. Call it from init().
func Export(p Plugin) {
	guest.Exports.Init = func() unit { return run(p.Init) }
	guest.Exports.Activate = func() unit { return result(nil) }
	guest.Exports.Deactivate = func() unit { return result(nil) }
	guest.Exports.Uninstall = func() unit { return run(p.Uninstall) }
	guest.Exports.Upgrade = func(string) unit { return result(nil) }
	guest.Exports.Invoke = func(n uint32, args cm.List[Value]) cm.Result[guest.ValueShape, Value, string] {
		if int(n) >= len(p.Callbacks) {
			return cm.Err[cm.Result[guest.ValueShape, Value, string]]("no callback " + strconv.Itoa(int(n)))
		}
		v, err := p.Callbacks[n](args.Slice())
		if err != nil {
			return cm.Err[cm.Result[guest.ValueShape, Value, string]](err.Error())
		}
		return cm.OK[cm.Result[guest.ValueShape, Value, string]](v)
	}
}

// Why turns an SDK error into the text a callback's error carries.
func Why(e types.SdkError) error {
	if s := e.Denied(); s != nil {
		return errors.New("denied: " + *s)
	}
	if s := e.Invalid(); s != nil {
		return errors.New("invalid: " + *s)
	}
	if s := e.Failed(); s != nil {
		return errors.New("failed: " + *s)
	}
	return errors.New("unknown error")
}

func check[S, T any](r cm.Result[S, T, types.SdkError]) error {
	if e := r.Err(); e != nil {
		return Why(*e)
	}
	return nil
}

func answer[S, T any](r cm.Result[S, T, types.SdkError]) (T, error) {
	if e := r.Err(); e != nil {
		var zero T
		return zero, Why(*e)
	}
	return *r.OK(), nil
}

// AddFilter is add_filter().
func AddFilter(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindFilter, cb, priority, accepted))
}

// AddAction is add_action().
func AddAction(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindAction, cb, priority, accepted))
}

// AddShortcode is add_shortcode().
func AddShortcode(tag string, cb uint32) error { return check(shortcodes.Add(tag, cb)) }

// GetOption is get_option(): ok is false when the option does not exist.
func GetOption(name string) (Value, bool) {
	o, err := answer(options.Get(name))
	if err != nil || o.Some() == nil {
		return Value{}, false
	}
	return *o.Some(), true
}

// AddOption is add_option() with autoload left to WordPress, which leaves
// an option that exists as it is.
func AddOption(name string, v Value) bool {
	added, err := answer(options.Add(name, v, cm.None[bool]()))
	return err == nil && added
}

// DeleteOption is delete_option().
func DeleteOption(name string) error { return check(options.Delete(name)) }

// PostMeta is get_post_meta( $id, $key ): every value.
func PostMeta(id int64, key string) []Value {
	list, err := answer(meta.Get(types.ObjectKindPost, uint64(id), key))
	if err != nil {
		return nil
	}
	return list.Slice()
}

// Post is what get_post() answers.
type Post = query.Post

// GetPost is get_post( $id ).
func GetPost(id int64) (Post, bool) {
	o, err := answer(query.GetPost(uint64(id)))
	if err != nil || o.Some() == nil {
		return Post{}, false
	}
	return *o.Some(), true
}

// TheContent is apply_filters( 'the_content', $post->post_content ) of a
// post, as a visitor sees it; ok is false where the host does not render.
func TheContent(id int64) (string, bool) {
	o, err := answer(postcontent.TheContent(uint64(id)))
	if err != nil || o.Some() == nil {
		return "", false
	}
	return string(o.Some().Slice()), true
}

// Is answers a conditional tag such as is_singular.
func Is(name string) bool {
	ok, err := answer(context.Conditional(name, cm.ToList([]Value{})))
	return err == nil && ok
}

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

// QueryVar is get_query_var() of the request's query string.
func QueryVar(name string) (string, bool) {
	o := rewrite.QueryVar(name)
	if some := o.Some(); some != nil {
		return *some, true
	}
	return "", false
}

// Time is time().
func Time() int64 {
	t, _ := answer(clock.Time())
	return t
}

// Server is $_SERVER[ $name ], "" when it is not set or not granted.
func Server(name string) string {
	o, err := answer(superglobals.Server(name))
	if err != nil || o.Some() == nil {
		return ""
	}
	return string(o.Some().Slice())
}

// PostJSON is wp_unslash( $_POST ) as JSON.
func PostJSON() string {
	raw, _ := answer(superglobals.Post())
	return raw
}

// Script and Style are the asset kinds.
const (
	Script = assets.AssetKindScript
	Style  = assets.AssetKindStyle
)

// Register is wp_register_script() or wp_register_style(), src a path in
// public/ or "" for none, placement in_footer ("true" or "false") or media.
func Register(kind assets.AssetKind, handle, src string, deps []string, version, placement string) error {
	return check(assets.Register(assets.Asset{Kind: kind, Handle: handle, Src: src, Deps: cm.ToList(deps),
		Version: cm.Some(version), Placement: placement}))
}

// Enqueue is wp_enqueue_script() or wp_enqueue_style().
func Enqueue(kind assets.AssetKind, handle string) error { return check(assets.Enqueue(kind, handle)) }

// AddInline is wp_add_inline_style() or wp_add_inline_script(), after.
func AddInline(kind assets.AssetKind, handle, data string) error {
	return check(assets.AddInline(kind, handle, data, false))
}

// Localize is wp_localize_script(), l10n a JSON object.
func Localize(handle, name, l10n string) error { return check(assets.Localize(handle, name, l10n)) }

// AddMenuPage is add_menu_page().
func AddMenuPage(pageTitle, menuTitle, capability, slug string, cb uint32, icon string, position int32) error {
	return check(admin.AddPage(admin.Page{Parent: cm.None[string](), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Icon: icon, Position: cm.Some(position)}))
}

// RegisterSetting is register_setting() with a sanitize callback.
func RegisterSetting(group, name string, sanitize uint32) error {
	return check(admin.RegisterSetting(group, name, "{}", cm.Some(sanitize)))
}

// SettingsFields is what settings_fields( $group ) prints.
func SettingsFields(group string) string {
	out, err := answer(admin.SettingsFields(group))
	if err != nil {
		return ""
	}
	return string(out.Slice())
}
