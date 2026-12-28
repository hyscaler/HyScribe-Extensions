// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: the exports, the theme's callbacks and asc.Host.
package hs

import (
	"errors"
	"strconv"

	"ascent/asc"
	"ascent/internal/hyscribe/sdk/assets"
	"ascent/internal/hyscribe/sdk/auth"
	"ascent/internal/hyscribe/sdk/context"
	"ascent/internal/hyscribe/sdk/guest"
	"ascent/internal/hyscribe/sdk/hooks"
	"ascent/internal/hyscribe/sdk/i18n"
	"ascent/internal/hyscribe/sdk/options"
	"ascent/internal/hyscribe/sdk/template"
	themeguest "ascent/internal/hyscribe/sdk/theme-guest"
	themesetup "ascent/internal/hyscribe/sdk/theme-setup"
	"ascent/internal/hyscribe/sdk/types"
	"go.bytecodealliance.org/cm"
)

type unit = cm.Result[string, struct{}, string]

func result(err error) unit {
	if err != nil {
		return cm.Err[unit](err.Error())
	}
	return cm.OK[unit](struct{}{})
}

// Export wires the theme to the component's exports: init adds every hook
// of asc.Hooks by its index and lists asc.Files. Call it from init().
func Export() {
	asc.Bind(Host{})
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
		out, err := asc.Render(file)
		if err != nil {
			return cm.Err[cm.Result[cm.List[uint8], cm.List[uint8], string]](err.Error())
		}
		return cm.OK[cm.Result[cm.List[uint8], cm.List[uint8], string]](cm.ToList([]byte(out)))
	}
}

func register() error {
	for i, h := range asc.Hooks {
		kind := hooks.HookKindAction
		if h.Filter {
			kind = hooks.HookKindFilter
		}
		if err := check(hooks.Add(h.Name, kind, uint32(i), h.Priority, h.Accepted)); err != nil {
			return errors.New(h.Name + ": " + err.Error())
		}
	}
	files := asc.Files()
	list := make([]themesetup.TemplateFile, len(files))
	for i, f := range files {
		list[i] = themesetup.TemplateFile{File: f, Name: option(asc.TemplateNames[f]), PostTypes: cm.ToList([]string{})}
	}
	return check(themesetup.Templates(cm.ToList(list)))
}

func invoke(n uint32, args []asc.V) (asc.V, error) {
	if int(n) >= len(asc.Hooks) {
		return asc.V{}, errors.New("no callback " + strconv.Itoa(int(n)))
	}
	return asc.Call(int(n), args)
}

func toWIT(v asc.V) types.Value {
	switch v.K {
	case asc.Bool:
		return types.Value{F0: types.ValueKindBoolean, F1: v.I}
	case asc.Int:
		return types.Value{F0: types.ValueKindInt, F1: v.I}
	case asc.Float:
		return types.Value{F0: types.ValueKindFloat, F2: v.F}
	case asc.Str:
		return types.Value{F0: types.ValueKindText, F3: v.S}
	case asc.Arr:
		return types.Value{F0: types.ValueKindJSON, F3: asc.EncodeJSON(v)}
	}
	return types.Value{F0: types.ValueKindNull}
}

func from(v types.Value) asc.V {
	switch v.F0 {
	case types.ValueKindBoolean:
		return asc.B(v.F1 != 0)
	case types.ValueKindInt:
		return asc.I(v.F1)
	case types.ValueKindFloat:
		return asc.F(v.F2)
	case types.ValueKindText:
		return asc.S(v.F3)
	case types.ValueKindJSON:
		d, _ := asc.DecodeJSON(v.F3)
		return d
	}
	return asc.V{}
}

func fromWIT(values []types.Value) []asc.V {
	out := make([]asc.V, len(values))
	for i, v := range values {
		out[i] = from(v)
	}
	return out
}

func list(values []asc.V) cm.List[types.Value] {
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

// Host is asc.Host over the SDK.
type Host struct{}

// run is the chain of a hook: the theme's own callbacks here, every other
// run by the host. A filter answers the value, an action what it printed.
func run(hook string, args []asc.V, filter bool) (asc.V, string) {
	r := hooks.Chain(hook)
	ok := r.OK()
	if ok == nil {
		if len(args) > 0 {
			return args[0], ""
		}
		return asc.V{}, ""
	}
	token := ok.F0
	var printed string
	for _, link := range ok.F1.Slice() {
		var answer *asc.V
		if mine := link.Mine(); mine != nil {
			if int(*mine) < len(asc.Hooks) {
				h := asc.Hooks[*mine]
				given := args
				if int(h.Accepted) < len(given) {
					given = given[:h.Accepted]
				}
				v := h.Fn(append([]asc.V(nil), given...))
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
		} else if !filter && answer.K == asc.Str {
			printed += answer.S
		}
	}
	if len(args) > 0 {
		return args[0], printed
	}
	return asc.V{}, printed
}

func (Host) Filter(hook string, value asc.V, args ...asc.V) asc.V {
	v, _ := run(hook, append([]asc.V{value}, args...), true)
	return v
}

func (Host) Do(hook string, args ...asc.V) string {
	_, out := run(hook, args, false)
	return out
}

func (Host) Is(name string, args ...asc.V) (bool, error) {
	r := template.Conditional(name, list(args))
	if e := r.Err(); e != nil {
		if unserved(*e) {
			if v, ok, err := elsewhere(name, args); ok {
				return asc.Truthy(v), err
			}
		}
		return false, Why(*e)
	}
	return *r.OK(), nil
}

func (Host) Print(name string, args ...asc.V) (string, error) {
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

func (Host) Get(name string, args ...asc.V) (asc.V, error) {
	r := template.Get(name, list(args))
	if e := r.Err(); e != nil {
		if unserved(*e) {
			if v, ok, err := elsewhere(name, args); ok {
				return v, err
			}
		}
		return asc.V{}, Why(*e)
	}
	return from(*r.OK()), nil
}

func (Host) Context(name string, args ...asc.V) (asc.V, error) {
	r := context.Get(name, list(args))
	if e := r.Err(); e != nil {
		if unserved(*e) {
			if v, ok, err := elsewhere(name, args); ok {
				return v, err
			}
		}
		return asc.V{}, Why(*e)
	}
	return from(*r.OK()), nil
}

func (Host) HavePosts() bool { return template.HavePosts() }
func (Host) ThePost()        { template.ThePost() }
func (Host) RewindPosts()    { template.RewindPosts() }
func (Host) ResetPostdata()  { template.ResetPostdata() }

func (Host) Part(kind asc.Part, slug, name string, args asc.V) string {
	wit := template.PartKindTemplatePart
	switch kind {
	case asc.Header:
		wit = template.PartKindHeader
	case asc.Footer:
		wit = template.PartKindFooter
	case asc.Sidebar:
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

func (Host) Option(name string) (asc.V, bool, error) {
	r := options.Get(name)
	if e := r.Err(); e != nil {
		return asc.V{}, false, Why(*e)
	}
	if some := r.OK().Some(); some != nil {
		return from(*some), true, nil
	}
	return asc.V{}, false, nil
}

func (Host) Can(capability string) bool { return auth.UserCan(capability, cm.ToList([]types.Value{})) }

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

func (Host) AddSupport(feature string, args ...asc.V) error {
	return check(themesetup.AddSupport(feature, list(args)))
}

func (Host) RegisterNavMenus(locations [][2]string) error {
	return check(themesetup.RegisterNavMenus(cm.ToList(locations)))
}

func (Host) RegisterSidebar(args asc.V) (string, error) {
	r := themesetup.RegisterSidebar(asc.EncodeJSON(args))
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	return *r.OK(), nil
}

func (Host) AddImageSize(name string, width, height uint32, crop asc.V) error {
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

func (Host) Register(a asc.Asset) error {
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

func (Host) AddInline(script bool, handle, data string, before bool) error {
	return check(assets.AddInline(kind(script), handle, data, before))
}
