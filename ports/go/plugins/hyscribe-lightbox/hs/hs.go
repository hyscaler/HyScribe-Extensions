// SPDX-License-Identifier: GPL-3.0-only

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-lightbox/internal/hyscribe/sdk/admin"
	"hyscribe-lightbox/internal/hyscribe/sdk/assets"
	"hyscribe-lightbox/internal/hyscribe/sdk/clock"
	"hyscribe-lightbox/internal/hyscribe/sdk/constants"
	"hyscribe-lightbox/internal/hyscribe/sdk/context"
	"hyscribe-lightbox/internal/hyscribe/sdk/guest"
	"hyscribe-lightbox/internal/hyscribe/sdk/hooks"
	"hyscribe-lightbox/internal/hyscribe/sdk/options"
	"hyscribe-lightbox/internal/hyscribe/sdk/types"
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

// ApplyFilters is apply_filters() of a hook the plugin fires, over the
// other extensions' callbacks on it; mine, when set, runs where the
// plugin's own callback is in the chain.
func ApplyFilters(hook string, value Value, mine func(Value) Value) Value {
	chain, err := answer(hooks.Chain(hook))
	if err != nil {
		if mine != nil {
			return mine(value)
		}
		return value
	}
	for _, link := range chain.F1.Slice() {
		if link.Mine() != nil {
			if mine != nil {
				value = mine(value)
			}
			continue
		}
		step := link.Others()
		if step == nil {
			continue
		}
		if next, err := answer(hooks.RunStep(chain.F0, *step, cm.ToList([]Value{value}))); err == nil {
			value = next
		}
	}
	return value
}

// GetOption is get_option(): ok is false when the option does not exist.
func GetOption(name string) (Value, bool) {
	o, err := answer(options.Get(name))
	if err != nil || o.Some() == nil {
		return Value{}, false
	}
	return *o.Some(), true
}

// DeleteOption is delete_option().
func DeleteOption(name string) { _, _ = answer(options.Delete(name)) }

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

// Constant is constant( $name ), ok false when it is not defined.
func Constant(name string) (Value, bool) {
	o, err := answer(constants.Get(name))
	if err != nil || o.Some() == nil {
		return Value{}, false
	}
	return *o.Some(), true
}

// Script and Style are the asset kinds.
const (
	Script = assets.AssetKindScript
	Style  = assets.AssetKindStyle
)

// Register is wp_register_script() or wp_register_style(), src a path in
// public/, version nil for WordPress's, placement in_footer ("true" or
// "false") or media.
func Register(kind assets.AssetKind, handle, src string, deps []string, version *string, placement string) error {
	v := cm.None[string]()
	if version != nil {
		v = cm.Some(*version)
	}
	return check(assets.Register(assets.Asset{Kind: kind, Handle: handle, Src: src, Deps: cm.ToList(deps),
		Version: v, Placement: placement}))
}

// Enqueue is wp_enqueue_script() or wp_enqueue_style().
func Enqueue(kind assets.AssetKind, handle string) error { return check(assets.Enqueue(kind, handle)) }

// AddInline is wp_add_inline_script() or wp_add_inline_style(), after.
func AddInline(kind assets.AssetKind, handle, data string) error {
	return check(assets.AddInline(kind, handle, data, false))
}

// AddStyleData is wp_style_add_data(), false where the host does not
// take the key.
func AddStyleData(handle, key, value string) bool {
	ok, err := answer(assets.AddData(assets.AssetKindStyle, handle, key, value))
	return err == nil && ok
}

// Localize is wp_localize_script(), l10n a JSON object.
func Localize(handle, name, l10n string) error {
	_, err := answer(assets.Localize(handle, name, l10n))
	return err
}

// AddMenuPage is add_menu_page().
func AddMenuPage(pageTitle, menuTitle, capability, slug string, cb uint32, icon string, position int32) error {
	return check(admin.AddPage(admin.Page{
		Parent: cm.None[string](), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Icon: icon, Position: cm.Some(position),
	}))
}

// RegisterSetting is register_setting(), sanitize nil for none.
func RegisterSetting(group, name string, sanitize *uint32) error {
	s := cm.None[uint32]()
	if sanitize != nil {
		s = cm.Some(*sanitize)
	}
	return check(admin.RegisterSetting(group, name, "{}", s))
}

// SettingsFields is what settings_fields( $group ) prints.
func SettingsFields(group string) string {
	out, err := answer(admin.SettingsFields(group))
	if err != nil {
		return ""
	}
	return string(out.Slice())
}

// SettingsErrors is what settings_errors() prints.
func SettingsErrors() string { return string(admin.SettingsErrors("").Slice()) }

// Time is time().
func Time() int64 {
	t, _ := answer(clock.Time())
	return t
}
