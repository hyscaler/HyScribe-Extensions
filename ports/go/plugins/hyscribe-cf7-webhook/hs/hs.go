// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the SDK's wit-bindgen-go bindings, with
// WordPress's function names, Go types for values and one callback table.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/assets"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/auth"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/context"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/cron"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/guest"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/hooks"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/http"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/mail"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/meta"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/options"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/query"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/rewrite"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/superglobals"
	"hyscribe-cf7-webhook/internal/hyscribe/sdk/types"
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

// Plugin is what the component exports. Callbacks is indexed by the add_*
// numbers, so it must match in every instance, which never runs Init again.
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

// Can is current_user_can( $capability, ...$args ).
func Can(capability string, args ...Value) bool {
	return auth.UserCan(capability, cm.ToList(args))
}

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

// PostJSON is $_POST as JSON, unslashed; GetJSON and RequestJSON are
// $_GET and $_REQUEST.
func PostJSON() (string, error) { return answer(superglobals.Post()) }

func GetJSON() string {
	raw, _ := answer(superglobals.Get())
	return raw
}

func RequestJSON() string {
	raw, _ := answer(superglobals.Request())
	return raw
}

// Server is $_SERVER[ $name ], "" when it is not set.
func Server(name string) string {
	o, err := answer(superglobals.Server(name))
	if err != nil || o.Some() == nil {
		return ""
	}
	return string(o.Some().Slice())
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

// CreateNonce is wp_create_nonce( $action ) of the current user.
func CreateNonce(action string) string { return auth.CreateNonce(action) }

// VerifyNonce is wp_verify_nonce( $nonce, $action ): false for a bad one.
func VerifyNonce(nonce, action string) bool { return auth.VerifyNonce(nonce, action) > 0 }

// SendJSON is wp_send_json( $response, $status ), which ends the request.
func SendJSON(status uint16, body string) error {
	headers := []rewrite.Header{{"Content-Type", "application/json; charset=UTF-8"}}
	return check(rewrite.Respond(status, cm.ToList(headers), cm.ToList([]byte(body))))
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

// Option is get_option( $name ), null where it is not set.
func Option(name string) Value {
	o, err := answer(options.Get(name))
	if err != nil || o.Some() == nil {
		return Null()
	}
	return *o.Some()
}

// DoAction is do_action( $hook, ...$args ) of a hook only other extensions
// add to.
func DoAction(hook string, args ...Value) {
	if len(args) == 0 {
		args = []Value{Null()}
	}
	ApplyFilters(hook, args[0], args[1:]...)
}

// AddInline is wp_add_inline_script().
func AddInline(handle, data string, before bool) error {
	return check(assets.AddInline(assets.AssetKindScript, handle, data, before))
}

// Response is an outbound request's answer: its status, its headers (names
// in lower case) and its body.
type Response struct {
	Status  uint16
	Headers [][2]string
	Body    string
}

// Send is wp_safe_remote_request() through the host's client.
func Send(method, url string, headers [][2]string, body string, timeout uint32) (Response, error) {
	list := make([]http.Header, len(headers))
	for i, h := range headers {
		list[i] = http.Header(h)
	}
	r, err := answer(http.Send(method, url, cm.ToList(list), cm.ToList([]byte(body)), timeout))
	if err != nil {
		return Response{}, err
	}
	got := Response{Status: r.F0, Body: string(r.F2.Slice())}
	for _, h := range r.F1.Slice() {
		got.Headers = append(got.Headers, [2]string{h.F0, string(h.F1.Slice())})
	}
	return got, nil
}

// HostPending is the host of url while it awaits the owner's approval.
func HostPending(url string) (string, bool) {
	o := http.HostPending(url)
	if o.Some() == nil {
		return "", false
	}
	return *o.Some(), true
}

// Mail is wp_mail( $to, $subject, $message ).
func Mail(to []string, subject, body string) (bool, error) {
	return answer(mail.Send(mail.Message{To: cm.ToList(to), Subject: subject, Body: body}))
}

// Unschedule is wp_clear_scheduled_hook( $hook ).
func Unschedule(hook string) { _, _ = answer(cron.Unschedule(hook, cm.ToList([]Value(nil)))) }
