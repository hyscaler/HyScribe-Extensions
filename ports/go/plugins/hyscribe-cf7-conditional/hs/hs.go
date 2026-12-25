// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-cf7-conditional/internal/hyscribe/sdk/admin"
	"hyscribe-cf7-conditional/internal/hyscribe/sdk/assets"
	"hyscribe-cf7-conditional/internal/hyscribe/sdk/auth"
	"hyscribe-cf7-conditional/internal/hyscribe/sdk/context"
	"hyscribe-cf7-conditional/internal/hyscribe/sdk/guest"
	"hyscribe-cf7-conditional/internal/hyscribe/sdk/hooks"
	"hyscribe-cf7-conditional/internal/hyscribe/sdk/meta"
	"hyscribe-cf7-conditional/internal/hyscribe/sdk/options"
	"hyscribe-cf7-conditional/internal/hyscribe/sdk/query"
	"hyscribe-cf7-conditional/internal/hyscribe/sdk/rewrite"
	"hyscribe-cf7-conditional/internal/hyscribe/sdk/superglobals"
	"hyscribe-cf7-conditional/internal/hyscribe/sdk/types"
)

// Value is a PHP value as it crosses the boundary.
type Value = types.Value

func Null() Value           { return Value{F0: types.ValueKindNull} }
func Bool(b bool) Value     { return Value{F0: types.ValueKindBoolean, F1: b2i(b)} }
func Int(n int64) Value     { return Value{F0: types.ValueKindInt, F1: n} }
func Float(f float64) Value { return Value{F0: types.ValueKindFloat, F2: f} }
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
	Init, Activate, Deactivate func() error
	Callbacks                  []Callback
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
	guest.Exports.Activate = func() unit { return run(p.Activate) }
	guest.Exports.Deactivate = func() unit { return run(p.Deactivate) }
	guest.Exports.Uninstall = func() unit { return result(nil) }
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

// PostMeta is get_post_meta( $id, $key ): every value.
func PostMeta(id int64, key string) []Value {
	list, err := answer(meta.Get(types.ObjectKindPost, uint64(id), key))
	if err != nil {
		return nil
	}
	return list.Slice()
}

// UpdatePostMeta is update_post_meta( $id, $key, $value ), which unslashes
// the value as PHP does.
func UpdatePostMeta(id int64, key string, value Value) error {
	_, err := answer(meta.Update(types.ObjectKindPost, uint64(id), key, value, cm.None[Value]()))
	return err
}

// Post is what get_post() and WP_Query answer of a post.
type Post = query.Post

// GetPost is get_post( $id ): ok is false where there is none.
func GetPost(id int64) (Post, bool) {
	o, err := answer(query.GetPost(uint64(id)))
	if err != nil || o.Some() == nil {
		return Post{}, false
	}
	return *o.Some(), true
}

// Posts is new WP_Query( $args )'s posts, args as JSON.
func Posts(args string) []Post {
	found, err := answer(query.Posts(args))
	if err != nil {
		return nil
	}
	return found.Posts.Slice()
}

// Can is current_user_can( $capability, ...$args ).
func Can(capability string, args ...Value) bool {
	return auth.UserCan(capability, cm.ToList(args))
}

// WPDie is wp_die( $message, $title, array( 'response' => $status ) ) in a
// load- action of one of the plugin's pages.
func WPDie(message, title string, status uint16) error {
	return check(admin.WpDie(message, title, status))
}

// Redirect is wp_safe_redirect( $location ) and exit, from a load- action.
func Redirect(location string) error {
	return check(rewrite.Redirect(location, 302, "WordPress"))
}

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

// GetJSON is $_GET as JSON.
func GetJSON() string {
	raw, _ := answer(superglobals.Get())
	return raw
}

// PostJSON is $_POST as JSON, unslashed.
func PostJSON() string {
	raw, _ := answer(superglobals.Post())
	return raw
}

// Conditional is a conditional tag by its name: is_admin, wp_doing_ajax.
func Conditional(name string) bool {
	is, err := answer(context.Conditional(name, cm.ToList([]Value(nil))))
	return err == nil && is
}

// ApplyFilters is apply_filters( $hook, $value, ...$args ) of a hook the
// plugin fires and adds nothing to: every step is another extension's.
func ApplyFilters(hook string, value Value, args ...Value) Value {
	chain, err := answer(hooks.Chain(hook))
	if err != nil {
		return value
	}
	for _, link := range chain.F1.Slice() {
		if step := link.Others(); step != nil {
			all := append([]Value{value}, args...)
			if v, err := answer(hooks.RunStep(chain.F0, *step, cm.ToList(all))); err == nil {
				value = v
			}
		}
	}
	return value
}

// Option is get_option( $name ): ok is false where it is not set.
func Option(name string) (Value, bool) {
	o, err := answer(options.Get(name))
	if err != nil || o.Some() == nil {
		return Null(), false
	}
	return *o.Some(), true
}

// UpdateOption is update_option( $name, $value ).
func UpdateOption(name string, value Value) error {
	_, err := answer(options.Update(name, value, cm.None[bool]()))
	return err
}

// CreateNonce is wp_create_nonce( $action ) of the current user.
func CreateNonce(action string) string { return auth.CreateNonce(action) }

// VerifyNonce is wp_verify_nonce( $nonce, $action ): false for a bad one.
func VerifyNonce(nonce, action string) bool { return auth.VerifyNonce(nonce, action) > 0 }

// RegisterSetting is register_setting( $group, $option ) with no
// arguments or sanitize callback.
func RegisterSetting(group, name string) error {
	return check(admin.RegisterSetting(group, name, "{}", cm.None[uint32]()))
}

// SettingsFields is settings_fields( $group )'s markup.
func SettingsFields(group string) string {
	b, err := answer(admin.SettingsFields(group))
	if err != nil {
		return ""
	}
	return string(b.Slice())
}

// SendJSON is wp_send_json( $response ), which ends the request.
func SendJSON(body string) error {
	headers := []rewrite.Header{{"Content-Type", "application/json; charset=UTF-8"}}
	return check(rewrite.Respond(200, cm.ToList(headers), cm.ToList([]byte(body))))
}

// Script and Style are the asset kinds.
const (
	Script = assets.AssetKindScript
	Style  = assets.AssetKindStyle
)

// Register is wp_register_script() or wp_register_style(), src a path in
// public/, placement in_footer ("true") or media.
func Register(kind assets.AssetKind, handle, src string, deps []string, version, placement string) error {
	return check(assets.Register(assets.Asset{Kind: kind, Handle: handle, Src: src, Deps: cm.ToList(deps),
		Version: cm.Some(version), Placement: placement}))
}

// Enqueue is wp_enqueue_script() or wp_enqueue_style().
func Enqueue(kind assets.AssetKind, handle string) error { return check(assets.Enqueue(kind, handle)) }

// Localize is wp_localize_script(), l10n a JSON object.
func Localize(handle, name, l10n string) error { return check(assets.Localize(handle, name, l10n)) }

// AddSubmenuPage is add_submenu_page().
func AddSubmenuPage(parent, pageTitle, menuTitle, capability, slug string, cb uint32) error {
	return check(admin.AddPage(admin.Page{Parent: cm.Some(parent), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Position: cm.None[int32]()}))
}
