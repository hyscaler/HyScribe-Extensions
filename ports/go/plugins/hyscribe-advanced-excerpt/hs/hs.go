// SPDX-License-Identifier: AGPL-3.0-or-later

package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-advanced-excerpt/internal/hyscribe/sdk/admin"
	"hyscribe-advanced-excerpt/internal/hyscribe/sdk/auth"
	"hyscribe-advanced-excerpt/internal/hyscribe/sdk/context"
	"hyscribe-advanced-excerpt/internal/hyscribe/sdk/guest"
	"hyscribe-advanced-excerpt/internal/hyscribe/sdk/hooks"
	"hyscribe-advanced-excerpt/internal/hyscribe/sdk/options"
	"hyscribe-advanced-excerpt/internal/hyscribe/sdk/shortcodes"
	"hyscribe-advanced-excerpt/internal/hyscribe/sdk/superglobals"
	"hyscribe-advanced-excerpt/internal/hyscribe/sdk/types"
)

type Value = types.Value

func Null() Value           { return Value{F0: types.ValueKindNull} }
func Bool(b bool) Value     { return Value{F0: types.ValueKindBoolean, F1: b2i(b)} }
func Int(n int64) Value     { return Value{F0: types.ValueKindInt, F1: n} }
func Float(f float64) Value { return Value{F0: types.ValueKindFloat, F2: f} }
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

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

type Callback func(args []Value) (Value, error)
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

func AddFilter(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindFilter, cb, priority, accepted))
}
func AddAction(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindAction, cb, priority, accepted))
}
func AddShortcode(tag string, cb uint32) error { return check(shortcodes.Add(tag, cb)) }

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
func AddOption(name string, v Value) error {
	_, err := answer(options.Add(name, v, cm.None[bool]()))
	return err
}
func UpdateOption(name string, v Value) error {
	_, err := answer(options.Update(name, v, cm.None[bool]()))
	return err
}

func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

func PostJSON() string { raw, _ := answer(superglobals.Post()); return raw }
func GetJSON() string  { raw, _ := answer(superglobals.Get()); return raw }

func CreateNonce(action string) string { return auth.CreateNonce(action) }
func AddOptionsPage(pageTitle, menuTitle, capability, slug string, cb uint32) error {
	return check(admin.AddPage(admin.Page{
		Parent: cm.Some("options-general.php"), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Position: cm.None[int32](),
	}))
}
func NonceField(action string) string {
	nonce := CreateNonce(action)
	return `<input type="hidden" id="_wpnonce" name="_wpnonce" value="` + nonce + `" />`
}
func Can(capability string) bool {
	return auth.UserCan(capability, cm.ToList([]Value{}))
}

// Is answers a conditional tag such as is_singular. Returns false on error.
func Is(name string) bool {
	ok, err := answer(context.Conditional(name, cm.ToList([]Value{})))
	return err == nil && ok
}

// IsErr answers a conditional tag, returning the error if the host refuses.
func IsErr(name string) (bool, error) {
	return answer(context.Conditional(name, cm.ToList([]Value{})))
}

// WPDie is wp_die() in a load- action of one of the plugin's pages.
func WPDie(message, title string, status uint16) error {
	return check(admin.WpDie(message, title, status))
}
