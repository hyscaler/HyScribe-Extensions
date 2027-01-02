// SPDX-License-Identifier: GPL-3.0-only

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-stackable/internal/hyscribe/sdk/assets"
	"hyscribe-stackable/internal/hyscribe/sdk/attachments"
	"hyscribe-stackable/internal/hyscribe/sdk/auth"
	"hyscribe-stackable/internal/hyscribe/sdk/blocks"
	"hyscribe-stackable/internal/hyscribe/sdk/context"
	"hyscribe-stackable/internal/hyscribe/sdk/dates"
	"hyscribe-stackable/internal/hyscribe/sdk/guest"
	"hyscribe-stackable/internal/hyscribe/sdk/hooks"
	"hyscribe-stackable/internal/hyscribe/sdk/meta"
	"hyscribe-stackable/internal/hyscribe/sdk/options"
	"hyscribe-stackable/internal/hyscribe/sdk/query"
	"hyscribe-stackable/internal/hyscribe/sdk/rest"
	"hyscribe-stackable/internal/hyscribe/sdk/superglobals"
	"hyscribe-stackable/internal/hyscribe/sdk/types"
)

// Value is a PHP value as it crosses the boundary.
type Value = types.Value

func Null() Value           { return Value{F0: types.ValueKindNull} }
func Int(n int64) Value     { return Value{F0: types.ValueKindInt, F1: n} }
func Text(s string) Value   { return Value{F0: types.ValueKindText, F3: s} }
func JSON(raw string) Value { return Value{F0: types.ValueKindJSON, F3: raw} }

// Kinds of a Value.
const (
	KindBool  = types.ValueKindBoolean
	KindInt   = types.ValueKindInt
	KindFloat = types.ValueKindFloat
	KindText  = types.ValueKindText
	KindJSON  = types.ValueKindJSON
)

// Callback is a function the host may call back, by its number.
type Callback func(args []Value) (Value, error)

// Plugin is what the component exports. Callbacks is indexed by the numbers
// the plugin passed to the add_* functions, so it must be the same in every
// instance: a fresh instance serves each request and never runs Init again.
type Plugin struct {
	Init      func() error
	Callbacks []Callback
}

type unit = cm.Result[string, struct{}, string]

func result(err error) unit {
	if err != nil {
		return cm.Err[unit](err.Error())
	}
	return cm.OK[unit](struct{}{})
}

// Export wires the plugin to the component's exports. Call it from init().
func Export(p Plugin) {
	// Every export runs between enter and leave, so that what the host's
	// functions answer it lands on the heap (realloc.go).
	guest.Exports.Init = func() unit { enter(); defer leave(); return result(p.Init()) }
	guest.Exports.Activate = func() unit { return result(nil) }
	guest.Exports.Deactivate = func() unit { return result(nil) }
	guest.Exports.Uninstall = func() unit { return result(nil) }
	guest.Exports.Upgrade = func(string) unit { return result(nil) }
	guest.Exports.Invoke = func(n uint32, args cm.List[Value]) cm.Result[guest.ValueShape, Value, string] {
		enter()
		defer leave()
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

// ApplyFilters is apply_filters() of a hook the plugin fires, over the
// other extensions' callbacks on it. The plugin's own callbacks are never
// on its own hooks.
// Hooked is whether another extension has a callback on hook, so that a
// value it would be handed is only made for one.
func Hooked(hook string) bool {
	chain, err := answer(hooks.Chain(hook))
	if err != nil {
		return false
	}
	for _, link := range chain.F1.Slice() {
		if link.Others() != nil {
			return true
		}
	}
	return false
}

func ApplyFilters(hook string, value Value, args ...Value) Value {
	chain, err := answer(hooks.Chain(hook))
	if err != nil {
		return value
	}
	for _, link := range chain.F1.Slice() {
		step := link.Others()
		if step == nil {
			continue
		}
		next, err := answer(hooks.RunStep(chain.F0, *step, cm.ToList(append([]Value{value}, args...))))
		if err == nil {
			value = next
		}
	}
	return value
}

// DoAction is do_action() of a hook the plugin fires.
func DoAction(hook string, args ...Value) {
	chain, err := answer(hooks.Chain(hook))
	if err != nil {
		return
	}
	for _, link := range chain.F1.Slice() {
		if step := link.Others(); step != nil {
			hooks.RunStep(chain.F0, *step, cm.ToList(args))
		}
	}
}

// RegisterBlock is register_block_type() of a folder of the package with
// its block.json, rendered by cb.
func RegisterBlock(path string, cb uint32) error { return check(blocks.Register(path, cm.Some(cb))) }

// GetOption is get_option(): ok is false when the option does not exist.
func GetOption(name string) (v Value, ok bool) {
	o, err := answer(options.Get(name))
	if err != nil {
		return v, false
	}
	if some := o.Some(); some != nil {
		return *some, true
	}
	return v, false
}

// UpdateOption is update_option( $name, $value ).
func UpdateOption(name string, v Value) error {
	return check(options.Update(name, v, cm.None[bool]()))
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

// Server is $_SERVER[ $name ], "" when it is not set.
func Server(name string) string {
	o, err := answer(superglobals.Server(name))
	if err != nil || o.Some() == nil {
		return ""
	}
	return string(o.Some().Slice())
}

// PostMeta is get_post_meta( $id, $key, true ): ok false for none.
func PostMeta(id uint64, key string) (Value, bool) {
	list, err := answer(meta.Get(types.ObjectKindPost, id, key))
	if err != nil || list.Len() == 0 {
		return Value{}, false
	}
	return list.Slice()[0], true
}

// UpdatePostMeta is update_post_meta().
func UpdatePostMeta(id uint64, key string, v Value) error {
	return check(meta.Update(types.ObjectKindPost, id, key, v, cm.None[Value]()))
}

// Post is what get_post() answers of a post the plugin may read.
type Post = query.Post

// GetPost is get_post( $id ).
func GetPost(id uint64) (Post, bool) {
	o, err := answer(query.GetPost(id))
	if err != nil || o.Some() == nil {
		return Post{}, false
	}
	return *o.Some(), true
}

// Posts is new WP_Query( $args ), args as JSON.
func Posts(args string) []Post {
	found, err := answer(query.Posts(args))
	if err != nil {
		return nil
	}
	return found.Posts.Slice()
}

// DateFromGMT is get_date_from_gmt( $date, $format ).
func DateFromGMT(date, format string) string {
	local, err := answer(dates.DateFromGmt(date, format))
	if err != nil {
		return ""
	}
	return local
}

// ThumbnailID is get_post_thumbnail_id( $post ).
func ThumbnailID(post uint64) uint64 {
	id, _ := answer(attachments.ThumbnailID(post))
	return id
}

// Image is wp_get_attachment_image( $id, $size, false, $attr ), attr a JSON object.
func Image(id uint64, size, attr string) string {
	html, _ := answer(attachments.Image(id, Text(size), attr))
	return html
}

// Register is wp_register_script() (footer true for in_footer) or
// wp_register_style() of a file of public/, src "" for none.
func Register(style bool, handle, src string, footer bool) error {
	kind, placement := assets.AssetKindScript, "false"
	if footer {
		placement = "true"
	}
	if style {
		kind, placement = assets.AssetKindStyle, "all"
	}
	version := cm.Some("3.20.5")
	if src == "" && style {
		version = cm.None[string]()
	}
	return check(assets.Register(assets.Asset{
		Kind: kind, Handle: handle, Src: src, Deps: cm.ToList([]string{}), Version: version, Placement: placement,
	}))
}

func kind(style bool) assets.AssetKind {
	if style {
		return assets.AssetKindStyle
	}
	return assets.AssetKindScript
}

// Enqueue is wp_enqueue_style() or wp_enqueue_script().
func Enqueue(style bool, handle string) error { return check(assets.Enqueue(kind(style), handle)) }

// Dequeue is wp_dequeue_style() or wp_dequeue_script().
func Dequeue(style bool, handle string) error { return check(assets.Dequeue(kind(style), handle)) }

// AddInlineStyle is wp_add_inline_style().
func AddInlineStyle(handle, css string) error {
	return check(assets.AddInline(assets.AssetKindStyle, handle, css, false))
}

// Localize is wp_localize_script(), l10n a JSON object.
func Localize(handle, name, l10n string) error { return check(assets.Localize(handle, name, l10n)) }

// RegisterDeps is wp_register_script() of a file of public/ with its
// dependencies, version and in_footer false.
func RegisterDeps(handle, src string, deps []string, version string) error {
	if deps == nil {
		deps = []string{}
	}
	return check(assets.Register(assets.Asset{
		Kind: assets.AssetKindScript, Handle: handle, Src: src, Deps: cm.ToList(deps), Version: cm.Some(version), Placement: "false",
	}))
}

// AddInlineScript is wp_add_inline_script( $handle, $data ).
func AddInlineScript(handle, data string) error {
	return check(assets.AddInline(assets.AssetKindScript, handle, data, false))
}

// SetScriptTranslations is wp_set_script_translations( $handle, $domain );
// its answer is not read, as Stackable does not read it.
func SetScriptTranslations(handle, domain string) {
	assets.SetScriptTranslations(handle, domain, cm.None[string]())
}

// Can is current_user_can( $capability ).
func Can(capability string) bool { return auth.UserCan(capability, cm.ToList([]Value{})) }

// CreateNonce is wp_create_nonce( $action ).
func CreateNonce(action string) string { return auth.CreateNonce(action) }

// Route is register_rest_route() of a route with no arguments.
func Route(namespace, path string, methods []string, callback, permission uint32) error {
	return check(rest.Register(rest.Route{
		Namespace: namespace, Path: path, Methods: cm.ToList(methods), Callback: callback, Permission: permission, Args: "{}",
	}))
}
