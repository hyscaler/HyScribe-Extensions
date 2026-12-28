// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-mc4wp/internal/hyscribe/sdk/admin"
	"hyscribe-mc4wp/internal/hyscribe/sdk/assets"
	"hyscribe-mc4wp/internal/hyscribe/sdk/auth"
	"hyscribe-mc4wp/internal/hyscribe/sdk/blocks"
	"hyscribe-mc4wp/internal/hyscribe/sdk/clock"
	"hyscribe-mc4wp/internal/hyscribe/sdk/content"
	"hyscribe-mc4wp/internal/hyscribe/sdk/context"
	"hyscribe-mc4wp/internal/hyscribe/sdk/cron"
	"hyscribe-mc4wp/internal/hyscribe/sdk/dates"
	"hyscribe-mc4wp/internal/hyscribe/sdk/guest"
	"hyscribe-mc4wp/internal/hyscribe/sdk/hooks"
	"hyscribe-mc4wp/internal/hyscribe/sdk/http"
	"hyscribe-mc4wp/internal/hyscribe/sdk/meta"
	"hyscribe-mc4wp/internal/hyscribe/sdk/options"
	"hyscribe-mc4wp/internal/hyscribe/sdk/query"
	"hyscribe-mc4wp/internal/hyscribe/sdk/rest"
	"hyscribe-mc4wp/internal/hyscribe/sdk/rewrite"
	"hyscribe-mc4wp/internal/hyscribe/sdk/shortcodes"
	"hyscribe-mc4wp/internal/hyscribe/sdk/superglobals"
	"hyscribe-mc4wp/internal/hyscribe/sdk/transients"
	"hyscribe-mc4wp/internal/hyscribe/sdk/types"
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

// ApplyFilters is apply_filters() of a hook the plugin fires, over the
// other extensions' callbacks on it. DoAction is do_action().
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

func DoAction(hook string, args ...Value) {
	chain, err := answer(hooks.Chain(hook))
	if err != nil {
		return
	}
	for _, link := range chain.F1.Slice() {
		if step := link.Others(); step != nil {
			_, _ = answer(hooks.RunStep(chain.F0, *step, cm.ToList(args)))
		}
	}
}

// AddShortcode is add_shortcode().
func AddShortcode(tag string, cb uint32) error { return check(shortcodes.Add(tag, cb)) }

// RegisterBlock is register_block_type() of a folder with its block.json.
func RegisterBlock(path string, cb uint32) error { return check(blocks.Register(path, cm.Some(cb))) }

// RegisterPostType is register_post_type(), args as JSON.
func RegisterPostType(name, args string) error { return check(content.RegisterPostType(name, args)) }

// GetOption is get_option(): ok is false when the option does not exist.
func GetOption(name string) (Value, bool) {
	o, err := answer(options.Get(name))
	if err != nil || o.Some() == nil {
		return Value{}, false
	}
	return *o.Some(), true
}

// GetTransient, SetTransient and DeleteTransient are the transient API.
func GetTransient(name string) (Value, bool) {
	o, err := answer(transients.Get(name, false))
	if err != nil || o.Some() == nil {
		return Value{}, false
	}
	return *o.Some(), true
}

func SetTransient(name string, v Value, ttl int64) {
	_, _ = answer(transients.Set(name, v, ttl, false))
}

func DeleteTransient(name string) { _, _ = answer(transients.Delete(name, false)) }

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

// Posts is new WP_Query( $args ), args as JSON.
func Posts(args string) []Post {
	found, err := answer(query.Posts(args))
	if err != nil {
		return nil
	}
	return found.Posts.Slice()
}

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

// Can is current_user_can().
func Can(capability string, args ...Value) bool {
	return auth.UserCan(capability, cm.ToList(args))
}

// Time is time(); CurrentTime is current_time( $kind ).
func Time() int64 {
	t, _ := answer(clock.Time())
	return t
}

func CurrentTime(kind string) Value {
	v, err := answer(clock.CurrentTime(kind, false))
	if err != nil {
		return Text("")
	}
	return v
}

// DateI18n is date_i18n( $format, $timestamp ).
func DateI18n(format string, ts int64) Value {
	v, err := answer(dates.DateI18n(format, cm.Some(ts), false))
	if err != nil {
		return Text("")
	}
	return v
}

// Server is $_SERVER[ $name ], "" when it is not set or not granted.
func Server(name string) string {
	o, err := answer(superglobals.Server(name))
	if err != nil || o.Some() == nil {
		return ""
	}
	return string(o.Some().Slice())
}

// Cookie is $_COOKIE[ $name ] of a granted cookie.
func Cookie(name string) (string, bool) {
	o, err := answer(superglobals.Cookie(name))
	if err != nil || o.Some() == nil {
		return "", false
	}
	return string(o.Some().Slice()), true
}

// PostJSON and GetJSON are wp_unslash( $_POST ) and $_GET as JSON.
func PostJSON() string {
	raw, _ := answer(superglobals.Post())
	return raw
}

func GetJSON() string {
	raw, _ := answer(superglobals.Get())
	return raw
}

// Response is an outbound request's answer.
type Response struct {
	Status uint16
	Body   string
}

// Send is wp_safe_remote_request() to a granted host.
func Send(method, url string, headers [][2]string, body string, timeout uint32) (Response, error) {
	hs := make([]http.Header, len(headers))
	for i, h := range headers {
		hs[i] = http.Header(h)
	}
	r, err := answer(http.Send(method, url, cm.ToList(hs), cm.ToList([]byte(body)), timeout))
	if err != nil {
		return Response{}, err
	}
	return Response{Status: r.F0, Body: string(r.F2.Slice())}, nil
}

// Schedule is wp_schedule_event(), or wp_schedule_single_event() with no
// recurrence; Unschedule is wp_clear_scheduled_hook().
func Schedule(ts int64, recurrence, hook string, args ...Value) error {
	r := cm.None[string]()
	if recurrence != "" {
		r = cm.Some(recurrence)
	}
	return check(cron.Schedule(ts, r, hook, cm.ToList(args)))
}

func Unschedule(hook string, args ...Value) { _, _ = answer(cron.Unschedule(hook, cm.ToList(args))) }

// Redirect is wp_safe_redirect() and exit.
func Redirect(location string, status uint16) error {
	return check(rewrite.Redirect(location, status, "WordPress"))
}

// Respond answers the request with a status, headers and body, and exits.
func Respond(status uint16, headers [][2]string, body string) error {
	hs := make([]rewrite.Header, len(headers))
	for i, h := range headers {
		hs[i] = rewrite.Header(h)
	}
	return check(rewrite.Respond(status, cm.ToList(hs), cm.ToList([]byte(body))))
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

// AddInline is wp_add_inline_script() or wp_add_inline_style().
func AddInline(kind assets.AssetKind, handle, data string, before bool) error {
	return check(assets.AddInline(kind, handle, data, before))
}

// AddData is wp_script_add_data().
func AddData(handle, key, value string) error {
	return check(assets.AddData(assets.AssetKindScript, handle, key, value))
}

// Localize is wp_localize_script(), l10n a JSON object.
func Localize(handle, name, l10n string) error { return check(assets.Localize(handle, name, l10n)) }

// AddMenuPage is add_menu_page() with no parent, add_submenu_page() with one.
func AddMenuPage(parent, pageTitle, menuTitle, capability, slug string, cb uint32, icon string) error {
	p := cm.None[string]()
	if parent != "" {
		p = cm.Some(parent)
	}
	return check(admin.AddPage(admin.Page{Parent: p, PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Icon: icon, Position: cm.None[int32]()}))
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

// RegisterRoute is register_rest_route() of one route.
func RegisterRoute(namespace, path string, methods []string, cb, permission uint32, args string) error {
	return check(rest.Register(rest.Route{Namespace: namespace, Path: path, Methods: cm.ToList(methods),
		Callback: cb, Permission: permission, Args: args}))
}
