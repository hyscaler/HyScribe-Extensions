// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/admin"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/assets"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/auth"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/clock"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/content"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/context"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/db"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/guest"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/hooks"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/meta"
	postwrites "hyscribe-cf7-redirect/internal/hyscribe/sdk/post-writes"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/posts"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/query"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/random"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/rewrite"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/shortcodes"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/superglobals"
	"hyscribe-cf7-redirect/internal/hyscribe/sdk/types"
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

// AddShortcode is add_shortcode().
func AddShortcode(tag string, cb uint32) error { return check(shortcodes.Add(tag, cb)) }

// RegisterPostType is register_post_type(), args as JSON.
func RegisterPostType(name, args string) error { return check(content.RegisterPostType(name, args)) }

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

// GMDate is gmdate( $format ) at time(), through current_time( $format,
// true ), which reads "mysql" and "timestamp" as names of its own: those
// two go with a literal character before them, taken off after.
func GMDate(format string) string {
	named := format == "mysql" || format == "timestamp"
	if named {
		format = `\H` + format
	}
	v, err := answer(clock.CurrentTime(format, true))
	if err != nil {
		return ""
	}
	s := v.F3
	if v.F0 == KindInt {
		s = strconv.FormatInt(v.F1, 10)
	}
	if named && s != "" {
		s = s[1:]
	}
	return s
}

// ScriptIs is wp_script_is( $handle, $status ), false where the host
// does not answer it.
func ScriptIs(handle, status string) bool {
	is, err := answer(assets.Is(assets.AssetKindScript, handle, status))
	return err == nil && is
}

func GetJSON() string {
	raw, _ := answer(superglobals.Get())
	return raw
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

// AddMenuPage is add_menu_page() with no parent, add_submenu_page() with one.
func AddMenuPage(parent, pageTitle, menuTitle, capability, slug string, cb uint32, icon string) error {
	p := cm.None[string]()
	if parent != "" {
		p = cm.Some(parent)
	}
	return check(admin.AddPage(admin.Page{Parent: p, PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Icon: icon, Position: cm.None[int32]()}))
}

// UpdatePostMeta is update_post_meta( $id, $key, $value ), which unslashes
// the value as PHP does.
func UpdatePostMeta(id int64, key string, value Value) error {
	_, err := answer(meta.Update(types.ObjectKindPost, uint64(id), key, value, cm.None[Value]()))
	return err
}

// DeletePostMeta is delete_post_meta( $id, $key ).
func DeletePostMeta(id int64, key string) error {
	_, err := answer(meta.Delete(types.ObjectKindPost, uint64(id), key, cm.None[Value]()))
	return err
}

// Can is current_user_can( $capability, ...$args ).
func Can(capability string, args ...Value) bool {
	return auth.UserCan(capability, cm.ToList(args))
}

// CreateNonce is wp_create_nonce( $action ) of the current user.
func CreateNonce(action string) string { return auth.CreateNonce(action) }

// VerifyNonce is wp_verify_nonce( $nonce, $action ): false for a bad one.
func VerifyNonce(nonce, action string) bool { return auth.VerifyNonce(nonce, action) > 0 }

// PostJSON is $_POST as JSON, unslashed.
func PostJSON() string {
	raw, _ := answer(superglobals.Post())
	return raw
}

// Server is $_SERVER[ $name ], "" where it is not set.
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

// Insert is wp_insert_post( $postarr ), $postarr as JSON and slashed: the
// new post's ID.
func Insert(postarr string) (int64, error) {
	id, err := answer(posts.Insert(postarr))
	return int64(id), err
}

// UpdatePost is wp_update_post( $postarr ), $postarr as JSON and slashed.
func UpdatePost(postarr string) error {
	_, err := answer(postwrites.Update(postarr))
	return err
}

// Trash is wp_trash_post( $id ): whether it trashed the post.
func Trash(id int64) bool {
	done, err := answer(postwrites.Trash(uint64(id)))
	return err == nil && done
}

// Rand is a random number from min to max, from the host's source.
func Rand(min, max int64) int64 {
	n, err := answer(random.WpRand(min, max))
	if err != nil {
		return min
	}
	return n
}

// Prefix is $wpdb->prefix.
func Prefix() string {
	p, _ := answer(db.Prefix())
	return p
}

// Query is $wpdb->query() of a statement prepared with its values: the
// rows, each value its text.
func Query(statement string, args ...Value) ([][]string, error) {
	values := cm.None[cm.List[Value]]()
	if len(args) > 0 {
		values = cm.Some(cm.ToList(args))
	}
	pieces := []db.Piece{{F0: statement, F1: values}}
	a, err := answer(db.Query(cm.ToList(pieces)))
	if err != nil {
		return nil, err
	}
	if why := a.F5.Some(); why != nil {
		return nil, errors.New(*why)
	}
	var rows [][]string
	for _, r := range a.F2.Slice() {
		var cells []string
		for _, cell := range r.Slice() {
			if v := cell.Some(); v != nil {
				cells = append(cells, string(v.Slice()))
			} else {
				cells = append(cells, "")
			}
		}
		rows = append(rows, cells)
	}
	return rows, nil
}

// Respond is status_header( $status ), each header, the body and exit.
func Respond(status uint16, contentType, body string) error {
	headers := []rewrite.Header{{"Content-Type", contentType}}
	return check(rewrite.Respond(status, cm.ToList(headers), cm.ToList([]byte(body))))
}

// NotHandled is HyScribe's answer to a request the port leaves to PHP:
// its 501 page, never cached.
func NotHandled() error {
	page, err := Get("not_handled_page")
	if err != nil {
		return err
	}
	headers := []rewrite.Header{{"Content-Type", "text/html; charset=UTF-8"},
		{"Expires", "Wed, 11 Jan 1984 05:00:00 GMT"},
		{"Cache-Control", "no-cache, must-revalidate, max-age=0, no-store, private"}}
	return check(rewrite.Respond(501, cm.ToList(headers), cm.ToList([]byte(page.F3))))
}
