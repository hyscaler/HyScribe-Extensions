// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks. It follows the `hs` package of HyScribe's Go plugin
// guide (docs/extensions/go/plugins.md), cut to the calls this plugin makes.
package hs

import (
	"errors"
	"strconv"

	"hyscribe-taxonomy-switcher/internal/hyscribe/sdk/admin"
	"hyscribe-taxonomy-switcher/internal/hyscribe/sdk/auth"
	"hyscribe-taxonomy-switcher/internal/hyscribe/sdk/context"
	"hyscribe-taxonomy-switcher/internal/hyscribe/sdk/db"
	"hyscribe-taxonomy-switcher/internal/hyscribe/sdk/guest"
	"hyscribe-taxonomy-switcher/internal/hyscribe/sdk/hooks"
	"hyscribe-taxonomy-switcher/internal/hyscribe/sdk/meta"
	"hyscribe-taxonomy-switcher/internal/hyscribe/sdk/rest"
	"hyscribe-taxonomy-switcher/internal/hyscribe/sdk/types"

	"go.bytecodealliance.org/cm"
)

// Value is a PHP value as it crosses the boundary.
type Value = types.Value

func Null() Value         { return Value{F0: types.ValueKindNull} }
func Int(n int64) Value   { return Value{F0: types.ValueKindInt, F1: n} }
func Text(s string) Value { return Value{F0: types.ValueKindText, F3: s} }
func JSON(s string) Value { return Value{F0: types.ValueKindJSON, F3: s} }

func Bool(b bool) Value {
	v := Value{F0: types.ValueKindBoolean}
	if b {
		v.F1 = 1
	}
	return v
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

type done = cm.Result[string, struct{}, string]

func result(err error) done {
	if err != nil {
		return cm.Err[done](err.Error())
	}
	return cm.OK[done](struct{}{})
}

// Export wires the plugin to the component's exports. Call it from init().
func Export(p Plugin) {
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

// AddManagementPage is `add_management_page()`, a page under Tools.
func AddManagementPage(pageTitle, menuTitle, capability, slug string, cb uint32) error {
	return check(admin.AddPage(admin.Page{
		Parent: cm.Some("tools.php"), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Position: cm.None[int32](),
	}))
}

// RegisterRoute is `register_rest_route()`: the permission callback runs
// first, args is each argument's schema as JSON.
func RegisterRoute(ns, path string, methods []string, cb, permission uint32, args string) error {
	return check(rest.Register(rest.Route{
		Namespace: ns, Path: path, Methods: cm.ToList(methods),
		Callback: cb, Permission: permission, Args: args,
	}))
}

// Response is `new WP_REST_Response( $data, $status )`; data is JSON.
func Response(status int, data string) Value {
	return JSON(`{"status":` + strconv.Itoa(status) + `,"headers":{},"data":` + data + `}`)
}

// RestURL is `get_rest_url( null, $path )`.
func RestURL(path string) (string, error) {
	r := context.Get("get_rest_url", cm.ToList([]Value{Null(), Text(path)}))
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	return r.OK().F3, nil
}

// Can is `current_user_can()`.
func Can(capability string) bool {
	return auth.UserCan(capability, cm.ToList([]Value{}))
}

// CreateNonce is `wp_create_nonce()`.
func CreateNonce(action string) string { return auth.CreateNonce(action) }

// Site answers the switcher's reads and writes from the host.
type Site struct{}

// Table is `$wpdb->prefix` and the name.
func (Site) Table(name string) (string, error) {
	r := db.Prefix()
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	return *r.OK() + name, nil
}

// Query is `$wpdb->prepare()` and `$wpdb->query()` of one statement: its
// rows, each value its text ("" for NULL); ok is false when it failed.
func (Site) Query(sql string, args ...any) ([][]string, bool) {
	values := cm.None[cm.List[Value]]()
	if len(args) > 0 {
		list := make([]Value, len(args))
		for i, a := range args {
			switch a := a.(type) {
			case int64:
				list[i] = Int(a)
			case string:
				list[i] = Text(a)
			default:
				return nil, false
			}
		}
		values = cm.Some(cm.ToList(list))
	}
	r := db.Query(cm.ToList([]db.Piece{{F0: sql, F1: values}}))
	if r.Err() != nil {
		return nil, false
	}
	a := r.OK()
	if a.F5.Some() != nil {
		return nil, false
	}
	var rows [][]string
	for _, raw := range a.F2.Slice() {
		cells := raw.Slice()
		row := make([]string, len(cells))
		for i, cell := range cells {
			if v := cell.Some(); v != nil {
				row[i] = string(v.Slice())
			}
		}
		rows = append(rows, row)
	}
	return rows, true
}

// MetaText is the first value of a post's meta key, as text.
func (Site) MetaText(post uint64, key string) (string, error) {
	r := meta.Get(types.ObjectKindPost, post, key)
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	list := r.OK().Slice()
	if len(list) > 0 && list[0].F0 == types.ValueKindText {
		return list[0].F3, nil
	}
	return "", nil
}

// UpdateMeta is `update_post_meta( $post, $key, $value, $previous )`.
func (Site) UpdateMeta(post uint64, key, value, previous string) error {
	r := meta.Update(types.ObjectKindPost, post, key, Text(value), cm.Some(Text(previous)))
	if e := r.Err(); e != nil {
		return Why(*e)
	}
	return nil
}
