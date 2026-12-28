// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: the exports, the theme's callbacks and owp.Host.
package hs

import (
	"errors"
	"strconv"

	"go.bytecodealliance.org/cm"
	"oceanwp/internal/hyscribe/sdk/assets"
	"oceanwp/internal/hyscribe/sdk/auth"
	"oceanwp/internal/hyscribe/sdk/context"
	"oceanwp/internal/hyscribe/sdk/guest"
	"oceanwp/internal/hyscribe/sdk/hooks"
	"oceanwp/internal/hyscribe/sdk/i18n"
	"oceanwp/internal/hyscribe/sdk/meta"
	"oceanwp/internal/hyscribe/sdk/options"
	"oceanwp/internal/hyscribe/sdk/template"
	themeguest "oceanwp/internal/hyscribe/sdk/theme-guest"
	themesetup "oceanwp/internal/hyscribe/sdk/theme-setup"
	"oceanwp/internal/hyscribe/sdk/types"
	"oceanwp/owp"
)

type unit = cm.Result[string, struct{}, string]

func result(err error) unit {
	if err != nil {
		return cm.Err[unit](err.Error())
	}
	return cm.OK[unit](struct{}{})
}

// Export wires the theme to the component's exports: init adds every hook
// of owp.Hooks by its index and lists owp.Files. Call it from init().
func Export() {
	owp.Bind(Host{})
	guest.Exports.Init = func() unit { return result(register()) }
	guest.Exports.Activate = func() unit { return result(nil) }
	guest.Exports.Deactivate = func() unit { return result(nil) }
	guest.Exports.Uninstall = func() unit { return result(nil) }
	guest.Exports.Upgrade = func(string) unit { return result(nil) }
	guest.Exports.Invoke = func(n uint32, args cm.List[types.Value]) cm.Result[guest.ValueShape, types.Value, string] {
		v, err := invoke(n, fromWIT(args.Slice()))
		if err != nil {
			return cm.Err[cm.Result[guest.ValueShape, types.Value, string]](err.Error())
		}
		return cm.OK[cm.Result[guest.ValueShape, types.Value, string]](toWIT(v))
	}
	themeguest.Exports.Render = func(file string) cm.Result[cm.List[uint8], cm.List[uint8], string] {
		out, err := owp.Render(file)
		if err != nil {
			return cm.Err[cm.Result[cm.List[uint8], cm.List[uint8], string]](err.Error())
		}
		return cm.OK[cm.Result[cm.List[uint8], cm.List[uint8], string]](cm.ToList([]byte(out)))
	}
}

func register() error {
	for i, h := range owp.Hooks {
		kind := hooks.HookKindAction
		if h.Filter {
			kind = hooks.HookKindFilter
		}
		if err := check(hooks.Add(h.Name, kind, uint32(i), h.Priority, h.Accepted)); err != nil {
			return errors.New(h.Name + ": " + err.Error())
		}
	}
	files := owp.Files()
	list := make([]themesetup.TemplateFile, len(files))
	for i, f := range files {
		list[i] = themesetup.TemplateFile{File: f, Name: cm.None[string](), PostTypes: cm.ToList([]string{})}
	}
	return check(themesetup.Templates(cm.ToList(list)))
}

func invoke(n uint32, args []owp.V) (owp.V, error) {
	if int(n) >= len(owp.Hooks) {
		return owp.V{}, errors.New("no callback " + strconv.Itoa(int(n)))
	}
	return owp.Call(int(n), args)
}

func toWIT(v owp.V) types.Value {
	switch v.K {
	case owp.Bool:
		return types.Value{F0: types.ValueKindBoolean, F1: v.I}
	case owp.Int:
		return types.Value{F0: types.ValueKindInt, F1: v.I}
	case owp.Float:
		return types.Value{F0: types.ValueKindFloat, F2: v.F}
	case owp.Str:
		return types.Value{F0: types.ValueKindText, F3: v.S}
	case owp.Arr:
		return types.Value{F0: types.ValueKindJSON, F3: owp.EncodeJSON(v)}
	}
	return types.Value{F0: types.ValueKindNull}
}

func from(v types.Value) owp.V {
	switch v.F0 {
	case types.ValueKindBoolean:
		return owp.B(v.F1 != 0)
	case types.ValueKindInt:
		return owp.I(v.F1)
	case types.ValueKindFloat:
		return owp.F(v.F2)
	case types.ValueKindText:
		return owp.S(v.F3)
	case types.ValueKindJSON:
		d, _ := owp.DecodeJSON(v.F3)
		return d
	}
	return owp.V{}
}

func fromWIT(values []types.Value) []owp.V {
	out := make([]owp.V, len(values))
	for i, v := range values {
		out[i] = from(v)
	}
	return out
}

func list(values []owp.V) cm.List[types.Value] {
	out := make([]types.Value, len(values))
	for i, v := range values {
		out[i] = toWIT(v)
	}
	return cm.ToList(out)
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

// Host is owp.Host over the SDK.
type Host struct{}

// run is the chain of a hook: the theme's own callbacks here, every other
// run by the host. A filter answers the value, an action what it printed.
func run(hook string, args []owp.V, filter bool) (owp.V, string) {
	r := hooks.Chain(hook)
	ok := r.OK()
	if ok == nil {
		if len(args) > 0 {
			return args[0], ""
		}
		return owp.V{}, ""
	}
	token := ok.F0
	var printed string
	for _, link := range ok.F1.Slice() {
		var answer *owp.V
		if mine := link.Mine(); mine != nil {
			if int(*mine) < len(owp.Hooks) {
				h := owp.Hooks[*mine]
				given := args
				if int(h.Accepted) < len(given) {
					given = given[:h.Accepted]
				}
				v := h.Fn(append([]owp.V(nil), given...))
				answer = &v
			}
		} else if step := link.Others(); step != nil {
			r := hooks.RunStep(token, *step, list(args))
			if v := r.OK(); v != nil {
				x := from(*v)
				answer = &x
			}
		}
		if answer == nil {
			continue
		}
		if filter && len(args) > 0 {
			args[0] = *answer
		} else if !filter && answer.K == owp.Str {
			printed += answer.S
		}
	}
	if len(args) > 0 {
		return args[0], printed
	}
	return owp.V{}, printed
}

func (Host) Filter(hook string, value owp.V, args ...owp.V) owp.V {
	v, _ := run(hook, append([]owp.V{value}, args...), true)
	return v
}

func (Host) Do(hook string, args ...owp.V) string {
	_, out := run(hook, args, false)
	return out
}

func (Host) Is(name string, args ...owp.V) (bool, error) {
	r := template.Conditional(name, list(args))
	if e := r.Err(); e != nil {
		if unserved(*e) {
			if v, ok, err := elsewhere(name, args); ok {
				return owp.Truthy(v), err
			}
		}
		return false, Why(*e)
	}
	return *r.OK(), nil
}

func (Host) Print(name string, args ...owp.V) (string, error) {
	r := template.Print(name, list(args))
	if e := r.Err(); e != nil {
		if unserved(*e) {
			if v, ok, err := elsewhere(name, args); ok {
				return v.String(), err
			}
		}
		return "", Why(*e)
	}
	return string(r.OK().Slice()), nil
}

func (Host) Get(name string, args ...owp.V) (owp.V, error) {
	r := template.Get(name, list(args))
	if e := r.Err(); e != nil {
		if unserved(*e) {
			if v, ok, err := elsewhere(name, args); ok {
				return v, err
			}
		}
		return owp.V{}, Why(*e)
	}
	return from(*r.OK()), nil
}

func (Host) Context(name string, args ...owp.V) (owp.V, error) {
	r := context.Get(name, list(args))
	if e := r.Err(); e != nil {
		if unserved(*e) {
			if v, ok, err := elsewhere(name, args); ok {
				return v, err
			}
		}
		return owp.V{}, Why(*e)
	}
	return from(*r.OK()), nil
}

func (Host) HavePosts() bool { return template.HavePosts() }
func (Host) ThePost()        { template.ThePost() }
func (Host) RewindPosts()    { template.RewindPosts() }
func (Host) ResetPostdata()  { template.ResetPostdata() }

func (Host) Part(kind owp.Part, slug, name string, args owp.V) string {
	wit := template.PartKindTemplatePart
	switch kind {
	case owp.Header:
		wit = template.PartKindHeader
	case owp.Footer:
		wit = template.PartKindFooter
	case owp.Sidebar:
		wit = template.PartKindSidebar
	}
	given := []types.Value{}
	if args.Len() > 0 {
		given = append(given, toWIT(args))
	}
	found := template.Part(wit, slug, option(name), cm.ToList(given))
	if s := found.Some(); s != nil {
		return *s
	}
	return ""
}

func (Host) Option(name string) (owp.V, bool, error) {
	r := options.Get(name)
	if e := r.Err(); e != nil {
		return owp.V{}, false, Why(*e)
	}
	if some := r.OK().Some(); some != nil {
		return from(*some), true, nil
	}
	return owp.V{}, false, nil
}

func (Host) Meta(id int64, key string) (owp.V, error) {
	if id <= 0 {
		return owp.S(""), nil
	}
	r := meta.Get(types.ObjectKindPost, uint64(id), key)
	if e := r.Err(); e != nil {
		return owp.V{}, Why(*e)
	}
	values := r.OK().Slice()
	if len(values) == 0 {
		return owp.S(""), nil
	}
	return from(values[0]), nil
}

func (Host) UpdateOption(name string, v owp.V) error {
	return check(options.Update(name, toWIT(v), cm.None[bool]()))
}

func (Host) Can(capability string) bool { return auth.UserCan(capability, cm.ToList([]types.Value{})) }

func (Host) Nonce(action string) string { return auth.CreateNonce(action) }

func option(s string) cm.Option[string] {
	if s == "" {
		return cm.None[string]()
	}
	return cm.Some(s)
}

func (Host) Translate(text, ctx string) string { return i18n.Translate(text, option(ctx)) }

func (Host) Plural(single, plural string, n int64, ctx string) string {
	return i18n.TranslatePlural(single, plural, uint64(max(n, 0)), option(ctx))
}

func (Host) AddSupport(feature string, args ...owp.V) error {
	return check(themesetup.AddSupport(feature, list(args)))
}

func (Host) RegisterNavMenus(locations [][2]string) error {
	return check(themesetup.RegisterNavMenus(cm.ToList(locations)))
}

func (Host) RegisterSidebar(args owp.V) (string, error) {
	r := themesetup.RegisterSidebar(owp.EncodeJSON(args))
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	return *r.OK(), nil
}

func (Host) AddImageSize(name string, width, height uint32, crop owp.V) error {
	return check(themesetup.AddImageSize(name, width, height, toWIT(crop)))
}

func (Host) AddEditorStyle(files ...string) error {
	return check(themesetup.AddEditorStyle(cm.ToList(files)))
}

func (Host) SetContentWidth(width uint32) error { return check(themesetup.SetContentWidth(width)) }

func kind(script bool) assets.AssetKind {
	if script {
		return assets.AssetKindScript
	}
	return assets.AssetKindStyle
}

func (Host) Register(a owp.Asset) error {
	deps := a.Deps
	if deps == nil {
		deps = []string{}
	}
	return check(assets.Register(assets.Asset{
		Kind: kind(a.Script), Handle: a.Handle, Src: a.Src, Deps: cm.ToList(deps),
		Version: option(a.Version), Placement: a.Placement,
	}))
}

func (Host) Enqueue(script bool, handle string) error {
	return check(assets.Enqueue(kind(script), handle))
}

func (Host) Deregister(script bool, handle string) error {
	return check(assets.Deregister(kind(script), handle))
}

func (Host) AddInline(script bool, handle, data string, before bool) error {
	return check(assets.AddInline(kind(script), handle, data, before))
}

func (Host) Localize(handle, name string, l10n owp.V) error {
	return check(assets.Localize(handle, name, owp.EncodeJSON(l10n)))
}

func (Host) RemoveCore(hook, function string, priority int32) error {
	return check(hooks.RemoveCore(hook, function, priority))
}
