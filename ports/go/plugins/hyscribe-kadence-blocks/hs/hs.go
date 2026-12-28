// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-kadence-blocks/internal/hyscribe/sdk/assets"
	"hyscribe-kadence-blocks/internal/hyscribe/sdk/auth"
	"hyscribe-kadence-blocks/internal/hyscribe/sdk/context"
	"hyscribe-kadence-blocks/internal/hyscribe/sdk/guest"
	"hyscribe-kadence-blocks/internal/hyscribe/sdk/hooks"
	"hyscribe-kadence-blocks/internal/hyscribe/sdk/options"
	"hyscribe-kadence-blocks/internal/hyscribe/sdk/query"
	"hyscribe-kadence-blocks/internal/hyscribe/sdk/types"
)

// Value is a PHP value as it crosses the boundary.
type Value = types.Value

func Null() Value           { return Value{F0: types.ValueKindNull} }
func Bool(b bool) Value     { return Value{F0: types.ValueKindBoolean, F1: b2i(b)} }
func Int(n int64) Value     { return Value{F0: types.ValueKindInt, F1: n} }
func Float(f float64) Value { return Value{F0: types.ValueKindFloat, F2: f} }
func Text(s string) Value   { return Value{F0: types.ValueKindText, F3: s} }
func JSON(raw string) Value { return Value{F0: types.ValueKindJSON, F3: raw} }

// The kinds of a Value, its F0.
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

// Callback is one of the plugin's hook callbacks.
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
	guest.Exports.Init = func() unit { return result(p.Init()) }
	guest.Exports.Activate = func() unit { return result(nil) }
	guest.Exports.Deactivate = func() unit { return result(nil) }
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

func why(e types.SdkError) error {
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
		return why(*e)
	}
	return nil
}

func answer[S, T any](r cm.Result[S, T, types.SdkError]) (T, error) {
	if e := r.Err(); e != nil {
		var zero T
		return zero, why(*e)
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

// DidAction is did_action().
func DidAction(hook string) int { return int(hooks.DidAction(hook)) }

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

// Is answers a conditional tag such as is_feed, with its arguments.
func Is(name string, args ...Value) (bool, error) {
	return answer(context.Conditional(name, cm.ToList(args)))
}

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

// CurrentUser is get_current_user_id().
func CurrentUser() uint64 { return auth.CurrentUser() }

// UserCan is current_user_can( $capability ).
func UserCan(capability string) bool { return auth.UserCan(capability, cm.List[Value]{}) }

// Post is what get_post() answers of a post the plugin may read.
type Post = query.Post

// GetPost is get_post( $id ).
func GetPost(id int64) (Post, bool) {
	if id <= 0 {
		return Post{}, false
	}
	o, err := answer(query.GetPost(uint64(id)))
	if err != nil || o.Some() == nil {
		return Post{}, false
	}
	return *o.Some(), true
}

func kind(script bool) assets.AssetKind {
	if script {
		return assets.AssetKindScript
	}
	return assets.AssetKindStyle
}

// Register is wp_register_script( $handle, $src, $deps, $version, true ) or
// wp_register_style() of a file of public/, or of a handle with no file
// when src is "".
func Register(script bool, handle, src string, deps []string, version string) error {
	placement := "all"
	if script {
		placement = "true"
	}
	ver := cm.Some(version)
	if version == "" {
		ver = cm.None[string]()
	}
	return check(assets.Register(assets.Asset{
		Kind: kind(script), Handle: handle, Src: src, Deps: cm.ToList(deps), Version: ver, Placement: placement,
	}))
}

// Enqueue is wp_enqueue_script() or wp_enqueue_style() of a registered handle.
func Enqueue(script bool, handle string) error { return check(assets.Enqueue(kind(script), handle)) }

// AddInline is wp_add_inline_style() or wp_add_inline_script().
func AddInline(script bool, handle, data string) error {
	return check(assets.AddInline(kind(script), handle, data, false))
}

// Localize is wp_localize_script(), l10n a JSON object.
func Localize(handle, object, l10n string) error {
	_, err := answer(assets.Localize(handle, object, l10n))
	return err
}
