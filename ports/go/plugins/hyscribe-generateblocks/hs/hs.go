// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: WordPress's function names, Go types for values, and one
// table of callbacks.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"hyscribe-generateblocks/internal/hyscribe/sdk/admin"
	"hyscribe-generateblocks/internal/hyscribe/sdk/assets"
	"hyscribe-generateblocks/internal/hyscribe/sdk/attachments"
	"hyscribe-generateblocks/internal/hyscribe/sdk/auth"
	"hyscribe-generateblocks/internal/hyscribe/sdk/context"
	"hyscribe-generateblocks/internal/hyscribe/sdk/dates"
	"hyscribe-generateblocks/internal/hyscribe/sdk/guest"
	"hyscribe-generateblocks/internal/hyscribe/sdk/hooks"
	"hyscribe-generateblocks/internal/hyscribe/sdk/meta"
	"hyscribe-generateblocks/internal/hyscribe/sdk/options"
	"hyscribe-generateblocks/internal/hyscribe/sdk/query"
	"hyscribe-generateblocks/internal/hyscribe/sdk/rest"
	"hyscribe-generateblocks/internal/hyscribe/sdk/superglobals"
	"hyscribe-generateblocks/internal/hyscribe/sdk/types"
)

// Value is a PHP value as it crosses the boundary.
type Value = types.Value

func Null() Value           { return Value{F0: types.ValueKindNull} }
func Bool(b bool) Value     { return Value{F0: types.ValueKindBoolean, F1: b2i(b)} }
func Int(n int64) Value     { return Value{F0: types.ValueKindInt, F1: n} }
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
	// Every export runs between enter and leave, so that what the host's
	// functions answer lands on the heap (realloc.go).
	guest.Exports.Init = func() unit { enter(); defer leave(); return result(p.Init()) }
	guest.Exports.Activate = func() unit { return result(nil) }
	guest.Exports.Deactivate = func() unit { return result(nil) }
	guest.Exports.Uninstall = func() unit { return result(nil) }
	guest.Exports.Upgrade = func(string) unit { return result(nil) }
	guest.Exports.Invoke = func(n uint32, args cm.List[Value]) cm.Result[guest.ValueShape, Value, string] {
		enter()
		defer leave()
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
// other extensions' callbacks on it. The plugin's own callbacks are never
// on its own hooks.
// Hooked is whether another extension has a callback on hook, so that a
// value it would be handed is only made for one.
func Hooked(hook string) bool {
	chain, err := answer(hooks.Chain(hook))
	if err != nil {
		return false
	}
	for _, link := range chain.F1.Slice() {
		if link.Others() != nil {
			return true
		}
	}
	return false
}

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

// Current is current_filter().
func Current() (string, bool) {
	o := hooks.Current()
	if s := o.Some(); s != nil {
		return *s, true
	}
	return "", false
}

// DidAction is did_action().
func DidAction(hook string) int64 { return int64(hooks.DidAction(hook)) }

// GetOption is get_option(): ok is false when the option does not exist.
func GetOption(name string) (Value, bool) {
	o, err := answer(options.Get(name))
	if err != nil || o.Some() == nil {
		return Value{}, false
	}
	return *o.Some(), true
}

// Is answers a conditional tag such as is_home.
func Is(name string) bool {
	ok, err := answer(context.Conditional(name, cm.ToList([]Value{})))
	return err == nil && ok
}

// Get answers a host function by its WordPress name.
func Get(name string, args ...Value) (Value, error) {
	return answer(context.Get(name, cm.ToList(args)))
}

// DateFromGMT is get_date_from_gmt( $date, 'Y-m-d H:i:s' ).
func DateFromGMT(date string) string {
	local, err := answer(dates.DateFromGmt(date, "Y-m-d H:i:s"))
	if err != nil {
		return ""
	}
	return local
}

// Mysql2Date is mysql2date( $format, $date ), translated.
func Mysql2Date(format, date string) (Value, bool) {
	o, err := answer(dates.Mysql2date(format, date, true))
	if err != nil || o.Some() == nil {
		return Value{}, false
	}
	return *o.Some(), true
}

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

// Found is what a query found.
type Found = query.Found

// Posts is new WP_Query( $args ), args as JSON.
func Posts(args string) (Found, bool) {
	found, err := answer(query.Posts(args))
	return found, err == nil
}

// Server is $_SERVER[ $name ], "" when it is not set.
func Server(name string) string {
	o, err := answer(superglobals.Server(name))
	if err != nil || o.Some() == nil {
		return ""
	}
	return string(o.Some().Slice())
}

// GetJSON is $_GET as JSON.
func GetJSON() string {
	raw, _ := answer(superglobals.Get())
	return raw
}

// Can is current_user_can().
func Can(capability string) bool { return auth.UserCan(capability, cm.ToList([]Value{})) }

// CanFor is current_user_can( $capability, ...$args ), as of a post.
func CanFor(capability string, args ...Value) bool { return auth.UserCan(capability, cm.ToList(args)) }

// PostMeta is get_post_meta( $id, $key, true ) of a key the manifest grants.
func PostMeta(id int64, key string) (Value, bool) {
	if id <= 0 {
		return Value{}, false
	}
	list, err := answer(meta.Get(types.ObjectKindPost, uint64(id), key))
	if err != nil || len(list.Slice()) == 0 {
		return Value{}, false
	}
	return list.Slice()[0], true
}

// ThumbnailID is get_post_thumbnail_id().
func ThumbnailID(id int64) int64 {
	if id <= 0 {
		return 0
	}
	n, _ := answer(attachments.ThumbnailID(uint64(id)))
	return int64(n)
}

// AttachmentURL is wp_get_attachment_url(), "" for false.
func AttachmentURL(id int64) (string, bool) {
	if id <= 0 {
		return "", false
	}
	o, err := answer(attachments.URL(uint64(id)))
	if err != nil || o.Some() == nil {
		return "", false
	}
	return *o.Some(), true
}

// ImageSrc is wp_get_attachment_image_src(): url, width and height.
func ImageSrc(id int64, size Value) (string, uint32, uint32, bool) {
	if id <= 0 {
		return "", 0, 0, false
	}
	o, err := answer(attachments.ImageSrc(uint64(id), size))
	if err != nil || o.Some() == nil {
		return "", 0, 0, false
	}
	s := o.Some()
	return s.F0, s.F1, s.F2, true
}

// Asset kinds.
const (
	Script = assets.AssetKindScript
	Style  = assets.AssetKindStyle
)

// Register is wp_register_script() or wp_register_style(); an empty src
// registers an alias, a script's placement "true" prints it in the footer.
func Register(kind assets.AssetKind, handle, src, version, placement string) error {
	return RegisterDeps(kind, handle, src, nil, version, placement)
}

// RegisterDeps is Register with the handles the asset needs.
func RegisterDeps(kind assets.AssetKind, handle, src string, deps []string, version, placement string) error {
	v := cm.None[string]()
	if version != "" {
		v = cm.Some(version)
	}
	if deps == nil {
		deps = []string{}
	}
	return check(assets.Register(assets.Asset{
		Kind: kind, Handle: handle, Src: src, Deps: cm.ToList(deps), Version: v, Placement: placement,
	}))
}

// AddInline is wp_add_inline_script() or wp_add_inline_style().
func AddInline(kind assets.AssetKind, handle, data string, before bool) error {
	return check(assets.AddInline(kind, handle, data, before))
}

// Localize is wp_localize_script() of a JSON object.
func Localize(handle, object, l10n string) error {
	_, err := answer(assets.Localize(handle, object, l10n))
	return err
}

// SetScriptTranslations is wp_set_script_translations() in the plugin's
// text domain. Its answer is not read, as PHP's callers do not read it.
func SetScriptTranslations(handle, domain string) {
	assets.SetScriptTranslations(handle, domain, cm.None[string]())
}

// Enqueue is wp_enqueue_script() or wp_enqueue_style() of a handle.
func Enqueue(kind assets.AssetKind, handle string) error { return check(assets.Enqueue(kind, handle)) }

// AddInlineStyle is wp_add_inline_style().
func AddInlineStyle(handle, data string) error {
	return AddInline(assets.AssetKindStyle, handle, data, false)
}

// IsEnqueued is wp_script_is( $handle, 'enqueued' ).
func IsEnqueued(handle string) bool {
	ok, err := answer(assets.Is(assets.AssetKindScript, handle, "enqueued"))
	return err == nil && ok
}

// AddMenuPage is add_menu_page() without an icon or a position.
func AddMenuPage(pageTitle, menuTitle, capability, slug string, cb uint32) error {
	return check(admin.AddPage(admin.Page{
		Parent: cm.None[string](), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Position: cm.None[int32](),
	}))
}

// AddSubmenuPage is add_submenu_page().
func AddSubmenuPage(parent, pageTitle, menuTitle, capability, slug string, cb uint32, position int32) error {
	return check(admin.AddPage(admin.Page{
		Parent: cm.Some(parent), PageTitle: pageTitle, MenuTitle: menuTitle,
		Capability: capability, Slug: slug, Callback: cb, Position: cm.Some(position),
	}))
}

// RegisterSetting is register_setting() with a sanitize callback.
func RegisterSetting(group, name string, sanitize uint32) error {
	return check(admin.RegisterSetting(group, name, "{}", cm.Some(sanitize)))
}

// SettingsFields is what settings_fields( $group ) prints.
func SettingsFields(group string) (string, error) {
	out, err := answer(admin.SettingsFields(group))
	if err != nil {
		return "", err
	}
	return string(out.Slice()), nil
}

// PostJSON is wp_unslash( $_POST ) as JSON.
func PostJSON() (string, error) { return answer(superglobals.Post()) }

// CurrentUser is get_current_user_id().
func CurrentUser() int64 { return int64(auth.CurrentUser()) }

// UserMeta is get_user_meta( $id, $key, true ) of a key the manifest grants.
func UserMeta(id int64, key string) (Value, bool) {
	if id <= 0 {
		return Value{}, false
	}
	list, err := answer(meta.Get(types.ObjectKindUser, uint64(id), key))
	if err != nil || len(list.Slice()) == 0 {
		return Value{}, false
	}
	return list.Slice()[0], true
}

// UpdateUserMeta is update_user_meta( $id, $key, $value ).
func UpdateUserMeta(id int64, key string, value Value) error {
	_, err := answer(meta.Update(types.ObjectKindUser, uint64(id), key, value, cm.None[Value]()))
	return err
}

// Route is register_rest_route(), its args as JSON.
func Route(namespace, path string, methods []string, callback, permission uint32, args string) error {
	return check(rest.Register(rest.Route{
		Namespace: namespace, Path: path, Methods: cm.ToList(methods),
		Callback: callback, Permission: permission, Args: args,
	}))
}

// SetOption is update_option( $name, $value ).
func SetOption(name string, value Value) error {
	_, err := answer(options.Update(name, value, cm.None[bool]()))
	return err
}

// AttachmentID is attachment_url_to_postid(), 0 for none.
func AttachmentID(url string) int64 {
	id, err := answer(attachments.URLToPostid(url))
	if err != nil {
		return 0
	}
	return int64(id)
}

// AttachmentMetadata is wp_get_attachment_metadata() as JSON, "" for false.
func AttachmentMetadata(id int64) string {
	o, err := answer(attachments.Metadata(uint64(id)))
	if err != nil || o.Some() == nil {
		return ""
	}
	return *o.Some()
}
