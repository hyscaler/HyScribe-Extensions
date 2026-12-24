// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Click to Chat: Click to Chat 4.49's floating WhatsApp button with
// its styles and greetings, the group and share buttons, the shortcodes,
// the settings page and its REST routes. The plugin's own logic is in
// package ctc; this file wires it to the host.
package main

import (
	"strconv"

	"hyscribe-click-to-chat/ctc"
	"hyscribe-click-to-chat/hs"
)

// The callback numbers, the same in every instance.
const (
	cbEnqueue uint32 = iota
	cbFooter
	cbGetFooter
	cbHead
	cbGroup
	cbShare
	cbChatShortcode
	cbGroupShortcode
	cbShareShortcode
	cbLegacyShortcode
	cbSave
	cbFields
	cbAdmin
	cbPage
	cbAdminEnqueue
	cbAdminHead
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:       register,
		Activate:   activate,
		Deactivate: func() error { return nil },
		Uninstall:  uninstall,
		Callbacks: []hs.Callback{
			cbEnqueue:         enqueue,
			cbFooter:          chatOn("wp_footer"),
			cbGetFooter:       chatOn("get_footer"),
			cbHead:            chatOn("wp_head"),
			cbGroup:           group,
			cbShare:           share,
			cbChatShortcode:   chatShortcode,
			cbGroupShortcode:  groupShortcode,
			cbShareShortcode:  shareShortcode,
			cbLegacyShortcode: legacyShortcode,
			cbSave:            save,
			cbFields:          fields,
			cbAdmin:           admin,
			cbPage:            page,
			cbAdminEnqueue:    adminEnqueue,
			cbAdminHead:       adminHead,
		},
	})
}

// register adds every hook once: the instance's init runs before any
// request, so what the settings choose is decided when a hook runs.
func register() error {
	steps := []func() error{
		func() error { return hs.AddAction("wp_enqueue_scripts", cbEnqueue, 1, 0) },
		func() error { return hs.AddAction("wp_footer", cbFooter, 10, 0) },
		func() error { return hs.AddAction("get_footer", cbGetFooter, 10, 0) },
		func() error { return hs.AddAction("wp_head", cbHead, 10, 0) },
		func() error { return hs.AddAction("wp_footer", cbGroup, 10, 0) },
		func() error { return hs.AddAction("wp_footer", cbShare, 10, 0) },
		func() error { return hs.AddShortcode("ht-ctc-chat", cbChatShortcode) },
		func() error { return hs.AddShortcode("ht-ctc-group", cbGroupShortcode) },
		func() error { return hs.AddShortcode("ht-ctc-share", cbShareShortcode) },
		func() error { return hs.AddShortcode("chat", cbLegacyShortcode) },
		func() error {
			return hs.RegisterRoute(ctc.Namespace, "/save-settings", []string{"POST"}, cbSave, cbAdmin, `{"patch":{"required":true}}`)
		},
		func() error {
			return hs.RegisterRoute(ctc.Namespace, "/get-fields", []string{"GET"}, cbFields, cbAdmin, `{}`)
		},
		func() error {
			return hs.AddMenuPage("", "Click to Chat ", "Click to Chat", "manage_options", "click-to-chat", cbPage, ctc.MenuIcon)
		},
		func() error { return hs.AddAction("admin_enqueue_scripts", cbAdminEnqueue, 10, 1) },
		func() error { return hs.AddAction("admin_head", cbAdminHead, 10, 0) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// plugin is the request's Click to Chat: a fresh instance serves each request.
var plugin *ctc.Plugin

func current() *ctc.Plugin {
	if plugin == nil {
		plugin = ctc.New(host{})
	}
	return plugin
}

func activate() error {
	current().Activate(hs.Time())
	return nil
}

func uninstall() error {
	for _, name := range current().Uninstall() {
		hs.DeleteOption(name)
	}
	return nil
}

func arg(args []hs.Value, i int) hs.Value {
	if i < len(args) {
		return args[i]
	}
	return hs.Null()
}

func castArray(v ctc.Value) *ctc.Array {
	if v.K == ctc.Arr {
		return v.A
	}
	return ctc.NewArray()
}

func text(s string) (hs.Value, error) {
	if s == "" {
		return hs.Null(), nil
	}
	return hs.Text(s), nil
}

// enqueue is HT_CTC_Scripts::register_scripts().
func enqueue([]hs.Value) (hs.Value, error) {
	if hs.Is("is_admin") {
		return hs.Null(), nil
	}
	a := current().Scripts()
	for _, f := range a.Files {
		if f.Style {
			if hs.Register(hs.Style, f.Handle, f.Src, f.Deps, ctc.Version, "all") == nil {
				_ = hs.Enqueue(hs.Style, f.Handle)
			}
			continue
		}
		if hs.Register(hs.Script, f.Handle, f.Src, f.Deps, ctc.Version, "true") == nil {
			_ = hs.AddData(f.Handle, "strategy", f.Strategy)
			_ = hs.Enqueue(hs.Script, f.Handle)
		}
	}
	for _, css := range a.Inline {
		_ = hs.AddInline(hs.Style, "ht_ctc_main_css", css, false)
	}
	return hs.Null(), nil
}

// chatOn is HT_CTC_Chat::chat() on the hook the settings load it on.
func chatOn(hook string) hs.Callback {
	return func([]hs.Value) (hs.Value, error) {
		p := current()
		if hs.Is("is_admin") || p.LoadHook() != hook {
			return hs.Null(), nil
		}
		return text(p.Chat())
	}
}

func group([]hs.Value) (hs.Value, error) {
	p := current()
	if hs.Is("is_admin") || !p.Enabled("enable_group") {
		return hs.Null(), nil
	}
	return text(p.Group())
}

func share([]hs.Value) (hs.Value, error) {
	p := current()
	if hs.Is("is_admin") || !p.Enabled("enable_share") {
		return hs.Null(), nil
	}
	return text(p.Share())
}

func atts(args []hs.Value) *ctc.Array { return castArray(fromHost(arg(args, 0))) }

func chatShortcode(args []hs.Value) (hs.Value, error) {
	return hs.Text(current().ChatShortcode(atts(args), "ht-ctc-chat")), nil
}

func groupShortcode(args []hs.Value) (hs.Value, error) {
	p := current()
	if !p.Enabled("enable_group") {
		return hs.Text(""), nil
	}
	return hs.Text(p.GroupShortcode(atts(args), "ht-ctc-group")), nil
}

func shareShortcode(args []hs.Value) (hs.Value, error) {
	p := current()
	if !p.Enabled("enable_share") {
		return hs.Text(""), nil
	}
	return hs.Text(p.ShareShortcode(atts(args), "ht-ctc-share")), nil
}

// legacyShortcode is the earlier version's [chat] on a site migrated from
// it under that name.
func legacyShortcode(args []hs.Value) (hs.Value, error) {
	p := current()
	if p.LegacyName() != "chat" {
		return hs.Text(""), nil
	}
	return hs.Text(p.LegacyShortcode(atts(args))), nil
}

// params is the REST request's parameters.
func params(args []hs.Value) *ctc.Array {
	v, _ := castArray(fromHost(arg(args, 0))).Get("params")
	return castArray(v)
}

// answer is a route's answer: a WP_Error's JSON as it is, else a response.
func answer(status int, body string) (hs.Value, error) {
	if status >= 400 {
		return hs.JSON(body), nil
	}
	return hs.JSON(`{"status":` + strconv.Itoa(status) + `,"headers":{},"data":` + body + `}`), nil
}

func save(args []hs.Value) (hs.Value, error) {
	in := params(args)
	if ok, status, body := ctc.ValidateSaveParams(in); !ok {
		return answer(status, body)
	}
	return answer(current().SaveSettings(in))
}

func fields(args []hs.Value) (hs.Value, error) {
	p := current()
	return answer(p.GetFields(p.FieldsParams(params(args)), p.Fields))
}

// admin is check_admin_settings_access(), its WP_Error included; the
// wp_rest nonce of a cookie's request is checked by the host before any
// route.
func admin([]hs.Value) (hs.Value, error) {
	if ok, _, body := current().CheckAccess(ctc.HostNonce); !ok {
		return hs.JSON(body), nil
	}
	return hs.Bool(true), nil
}

func page([]hs.Value) (hs.Value, error) {
	return hs.Text(current().AdminPage()), nil
}

// adminEnqueue is HT_CTC_Admin_Page_Scripts::enqueue_scripts() on the
// settings page: the stylesheets, the localized data and the settings
// app, as a footer script where SDK 0.8 has no script modules.
func adminEnqueue(args []hs.Value) (hs.Value, error) {
	if fromHost(arg(args, 0)).String() != ctc.SPAHook {
		return hs.Null(), nil
	}
	p := current()
	data := ctc.AdminData(p.AdminVar(hs.CreateNonce("wp_rest"), hs.CreateNonce("ht_ctc_admin_nonce")))
	if hs.Register(hs.Style, "ctc_admin_intl_css", "new/tools/phone-field/intl-tel-input/css/intlTelInput.min.css", nil, ctc.Version, "all") == nil {
		_ = hs.Enqueue(hs.Style, "ctc_admin_intl_css")
	}
	if hs.Register(hs.Style, "ctc_admin_css", "new/admin2/assets/min/css/admin.css", nil, ctc.Version, "all") == nil {
		_ = hs.Enqueue(hs.Style, "ctc_admin_css")
	}
	if hs.Register(hs.Script, "ctc_admin_js", "new/admin2/assets/min/js/admin.js", nil, ctc.Version, "true") == nil {
		_ = hs.AddInline(hs.Script, "ctc_admin_js", data, true)
		_ = hs.Enqueue(hs.Script, "ctc_admin_js")
	}
	onPage = true
	return hs.Null(), nil
}

// onPage is set on the settings page, whose admin_head prints the theme.
var onPage bool

func adminHead([]hs.Value) (hs.Value, error) {
	if !onPage {
		return hs.Null(), nil
	}
	return text(current().ThemeScript())
}

// fromHost is a value the host handed over as package ctc reads PHP's.
func fromHost(v hs.Value) ctc.Value {
	switch v.F0 {
	case hs.KindBool:
		return ctc.Value{K: ctc.Bool, B: v.F1 != 0}
	case hs.KindInt:
		return ctc.IntV(v.F1)
	case hs.KindFloat:
		return ctc.Value{K: ctc.Float, F: v.F2}
	case hs.KindText:
		return ctc.Str(v.F3)
	case hs.KindJSON:
		x, _ := ctc.DecodeJSON(v.F3, true)
		return x
	}
	return ctc.Value{}
}

// toHost is a value of package ctc as the host takes it.
func toHost(v ctc.Value) hs.Value {
	switch v.K {
	case ctc.Bool:
		return hs.Bool(v.B)
	case ctc.Int:
		return hs.Int(v.I)
	case ctc.Float:
		return hs.Float(v.F)
	case ctc.String:
		return hs.Text(v.S)
	case ctc.Arr:
		if raw, ok := ctc.EncodeJSON(v); ok {
			return hs.JSON(raw)
		}
	}
	return hs.Null()
}

// host answers package ctc through the SDK.
type host struct{}

func (host) Call(name string, args ...ctc.Value) ctc.Value {
	str := func(i int) string {
		if i < len(args) {
			return args[i].String()
		}
		return ""
	}
	switch name {
	case "get_option":
		if v, ok := hs.GetOption(str(0)); ok {
			return fromHost(v)
		}
		if len(args) > 1 {
			return args[1]
		}
		return ctc.Value{K: ctc.Bool}
	case "update_option":
		return ctc.Value{K: ctc.Bool, B: hs.UpdateOption(str(0), toHost(args[1]))}
	case "current_user_can":
		return ctc.Value{K: ctc.Bool, B: hs.Can(str(0))}
	case "server":
		return ctc.Str(hs.Server(str(0)))
	case "get":
		v, _ := ctc.DecodeJSON(hs.GetJSON(), true)
		return v
	case "localize":
		if raw, ok := ctc.EncodeJSON(args[2]); ok {
			_ = hs.Localize(str(0), str(1), raw)
		}
		return ctc.Value{}
	case "get_post_meta":
		values := hs.PostMeta(ctc.Intval(args[0]), str(1))
		if len(values) == 0 {
			return ctc.Str("")
		}
		return fromHost(values[0])
	case "get_user_locale":
		// v0.2.8 serves get_locale() only.
		if v, err := hs.Get(name); err == nil {
			return fromHost(v)
		}
		v, _ := hs.Get("get_locale")
		return fromHost(v)
	}
	if len(name) > 3 && name[:3] == "is_" {
		in := make([]hs.Value, len(args))
		for i, a := range args {
			in[i] = toHost(a)
		}
		return ctc.Value{K: ctc.Bool, B: hs.Is(name, in...)}
	}
	in := make([]hs.Value, len(args))
	for i, a := range args {
		in[i] = toHost(a)
	}
	v, err := hs.Get(name, in...)
	if err != nil {
		return ctc.Value{}
	}
	return fromHost(v)
}

func (host) Filter(hook string, v ctc.Value, args ...ctc.Value) ctc.Value {
	in := make([]hs.Value, len(args))
	for i, a := range args {
		in[i] = toHost(a)
	}
	return fromHost(hs.ApplyFilters(hook, toHost(v), in...))
}

func (host) Action(hook string, args ...ctc.Value) string {
	in := make([]hs.Value, len(args))
	for i, a := range args {
		in[i] = toHost(a)
	}
	return hs.DoAction(hook, in...)
}
