// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-post-cloner/internal/hyscribe/sdk/admin"
	"hyscribe-post-cloner/internal/hyscribe/sdk/auth"
	"hyscribe-post-cloner/internal/hyscribe/sdk/context"
	"hyscribe-post-cloner/internal/hyscribe/sdk/guest"
	"hyscribe-post-cloner/internal/hyscribe/sdk/hooks"
	"hyscribe-post-cloner/internal/hyscribe/sdk/options"
	"hyscribe-post-cloner/internal/hyscribe/sdk/roles"
	"hyscribe-post-cloner/internal/hyscribe/sdk/superglobals"
	"hyscribe-post-cloner/internal/hyscribe/sdk/types"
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
	Init, Activate func() error
	Callbacks      []Callback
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

// AddOption is add_option(), which leaves an option that exists as it is.
func AddOption(name string, v Value) error {
	_, err := answer(options.Add(name, v, cm.None[bool]()))
	return err
}

// UpdateOption is update_option().
func UpdateOption(name string, v Value) error {
	_, err := answer(options.Update(name, v, cm.None[bool]()))
	return err
}

// AddCap is get_role( $role )->add_cap( $cap ) when the role lacks it.
func AddCap(role, capability string) error {
	caps, err := answer(roles.Get(role))
	if err != nil {
		return err
	}
	if list := caps.Some(); list != nil {
		for _, c := range list.Slice() {
			if c.F0 == capability {
				return nil
			}
		}
		return check(roles.AddCap(role, capability, true))
	}
	return nil
}

// Can is current_user_can().
func Can(capability string) bool {
	return auth.UserCan(capability, cm.ToList([]Value{}))
}

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

// PostJSON is wp_unslash( $_POST ) as JSON.
func PostJSON() string {
	raw, _ := answer(superglobals.Post())
	return raw
}

// GetJSON is $_GET as JSON.
func GetJSON() string {
	raw, _ := answer(superglobals.Get())
	return raw
}

// CreateNonce is wp_create_nonce().
func CreateNonce(action string) string { return auth.CreateNonce(action) }

// AddOptionsPage is add_options_page().
func AddOptionsPage(pageTitle, menuTitle, capability, slug string, cb uint32) error {
	return check(admin.AddPage(admin.Page{
		Parent: cm.Some("options-general.php"), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Position: cm.None[int32](),
	}))
}

// WPDie is wp_die() in a load- action of one of the plugin's pages.
func WPDie(message, title string, status uint16) error {
	return check(admin.WpDie(message, title, status))
}

// NonceField returns wp_nonce_field() HTML for the given action.
func NonceField(action string) string {
	nonce := CreateNonce(action)
	return `<input type="hidden" id="_wpnonce" name="_wpnonce" value="` + nonce + `" />`
}
