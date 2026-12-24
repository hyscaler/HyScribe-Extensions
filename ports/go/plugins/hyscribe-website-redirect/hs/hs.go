// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks. It follows the `hs` package of HyScribe's Go plugin
// guide (docs/extensions/go/plugins.md), cut to the calls this plugin makes.
package hs

import (
	"errors"
	"strconv"
	"strings"

	"hyscribe-website-redirect/internal/hyscribe/sdk/admin"
	"hyscribe-website-redirect/internal/hyscribe/sdk/context"
	"hyscribe-website-redirect/internal/hyscribe/sdk/guest"
	"hyscribe-website-redirect/internal/hyscribe/sdk/hooks"
	"hyscribe-website-redirect/internal/hyscribe/sdk/options"
	"hyscribe-website-redirect/internal/hyscribe/sdk/rewrite"
	"hyscribe-website-redirect/internal/hyscribe/sdk/types"

	"go.bytecodealliance.org/cm"
)

// Value is a PHP value as it crosses the boundary.
type Value = types.Value

func Null() Value         { return Value{F0: types.ValueKindNull} }
func Text(s string) Value { return Value{F0: types.ValueKindText, F3: s} }
func JSON(s string) Value { return Value{F0: types.ValueKindJSON, F3: s} }

// AsText is a value as PHP prints it: text as it is, integers written out,
// true as "1" and everything else as "".
func AsText(v Value) string {
	switch v.F0 {
	case types.ValueKindText:
		return v.F3
	case types.ValueKindInt:
		return strconv.FormatInt(v.F1, 10)
	case types.ValueKindBoolean:
		if v.F1 != 0 {
			return "1"
		}
	}
	return ""
}

// Callback is a function the host may call back, by its number.
type Callback func(args []Value) (Value, error)

// Plugin is what the component exports. Callbacks is indexed by the numbers
// the plugin passed to the add_* functions, so it must be the same in every
// instance: a fresh instance serves each request and never runs Init again.
type Plugin struct {
	Init      func() error
	Callbacks []Callback
}

var current Plugin

type done = cm.Result[string, struct{}, string]

func result(err error) done {
	if err != nil {
		return cm.Err[done](err.Error())
	}
	return cm.OK[done](struct{}{})
}

// Export wires the plugin to the component's exports. Call it from init().
func Export(p Plugin) {
	current = p
	none := func() done { return result(nil) }
	guest.Exports.Init = func() done {
		if p.Init == nil {
			return result(nil)
		}
		return result(p.Init())
	}
	guest.Exports.Activate = none
	guest.Exports.Deactivate = none
	guest.Exports.Uninstall = none
	guest.Exports.Upgrade = func(string) done { return result(nil) }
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

func check(r cm.Result[types.SdkError, struct{}, types.SdkError]) error {
	if e := r.Err(); e != nil {
		return Why(*e)
	}
	return nil
}

// AddAction is `add_action()`.
func AddAction(hook string, cb uint32, priority int32, accepted uint32) error {
	return check(hooks.Add(hook, hooks.HookKindAction, cb, priority, accepted))
}

// OptionText is `get_option()` as text, "" when the option does not exist.
func OptionText(name string) (string, error) {
	r := options.Get(name)
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	o := r.OK()
	if v := o.Some(); v != nil {
		return AsText(*v), nil
	}
	return "", nil
}

// Get answers a host function or value by its WordPress name.
func Get(name string, args ...Value) (string, error) {
	r := context.Get(name, cm.ToList(args))
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	return r.OK().F3, nil
}

// Redirect is `wp_safe_redirect( $location, $status, $by )` and `exit`.
func Redirect(location string, status int, by string) error {
	return check(rewrite.Redirect(location, uint16(status), by))
}

// Respond is `status_header()`, `header()`, the body echoed and `exit`.
func Respond(status int, headers [][2]string, body string) error {
	list := make([]rewrite.Header, len(headers))
	for i, h := range headers {
		list[i] = rewrite.Header(h)
	}
	return check(rewrite.Respond(uint16(status), cm.ToList(list), cm.ToList([]byte(body))))
}

// AddSubmenuPage is `add_submenu_page()`.
func AddSubmenuPage(parent, pageTitle, menuTitle, capability, slug string, cb uint32) error {
	return check(admin.AddPage(admin.Page{
		Parent: cm.Some(parent), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Position: cm.None[int32](),
	}))
}

// RegisterSetting is `register_setting()` with a sanitize callback.
func RegisterSetting(group, name, args string, sanitize uint32) error {
	return check(admin.RegisterSetting(group, name, args, cm.Some(sanitize)))
}

// AddSettingsSection is `add_settings_section()`; cb is the section's
// callback, or none when withCallback is false.
func AddSettingsSection(id, title string, cb uint32, withCallback bool, page string) error {
	callback := cm.None[uint32]()
	if withCallback {
		callback = cm.Some(cb)
	}
	return check(admin.AddSection(id, title, callback, page))
}

// AddSettingsField is `add_settings_field()`.
func AddSettingsField(id, title string, cb uint32, page, section, args string) error {
	return check(admin.AddField(id, title, cb, page, section, args))
}

// SettingsFields is `settings_fields( $group )`.
func SettingsFields(group string) (string, error) {
	r := admin.SettingsFields(group)
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	return string(r.OK().Slice()), nil
}

// DoSettingsSections is `do_settings_sections( $page )`: the host's markup,
// the plugin's own section and field callbacks run where PHP calls them.
func DoSettingsSections(page string) string {
	var b strings.Builder
	for _, p := range admin.Sections(page).Slice() {
		if m := p.Markup(); m != nil {
			b.Write(m.Slice())
		} else if c := p.Call(); c != nil && int(c.F0) < len(current.Callbacks) {
			if v, err := current.Callbacks[c.F0]([]Value{JSON(c.F1)}); err == nil && v.F0 == types.ValueKindText {
				b.WriteString(v.F3)
			}
		}
	}
	return b.String()
}
