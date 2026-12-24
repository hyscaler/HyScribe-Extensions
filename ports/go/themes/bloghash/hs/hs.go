// SPDX-License-Identifier: AGPL-3.0-or-later

// Package hs is a thin layer over the bindings wit-bindgen-go generates from
// the HyScribe SDK: the exports, the theme's callbacks and bh.Host.
package hs

import (
	"errors"
	"strconv"

	"bloghash/bh"
	"bloghash/internal/hyscribe/sdk/assets"
	"bloghash/internal/hyscribe/sdk/attachments"
	"bloghash/internal/hyscribe/sdk/auth"
	"bloghash/internal/hyscribe/sdk/clock"
	"bloghash/internal/hyscribe/sdk/context"
	"bloghash/internal/hyscribe/sdk/dates"
	"bloghash/internal/hyscribe/sdk/guest"
	"bloghash/internal/hyscribe/sdk/hooks"
	"bloghash/internal/hyscribe/sdk/i18n"
	"bloghash/internal/hyscribe/sdk/meta"
	"bloghash/internal/hyscribe/sdk/options"
	postcontent "bloghash/internal/hyscribe/sdk/post-content"
	"bloghash/internal/hyscribe/sdk/query"
	"bloghash/internal/hyscribe/sdk/template"
	themeguest "bloghash/internal/hyscribe/sdk/theme-guest"
	themesetup "bloghash/internal/hyscribe/sdk/theme-setup"
	"bloghash/internal/hyscribe/sdk/types"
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
// of bh.Hooks by its index and lists bh.Files. Call it from init().
func Export() {
	bh.Bind(Host{})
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
		out, err := bh.Render(file)
		if err != nil {
			return cm.Err[cm.Result[cm.List[uint8], cm.List[uint8], string]](err.Error())
		}
		return cm.OK[cm.Result[cm.List[uint8], cm.List[uint8], string]](cm.ToList([]byte(out)))
	}
}

func register() error {
	for i, h := range bh.Hooks {
		kind := hooks.HookKindAction
		if h.Filter {
			kind = hooks.HookKindFilter
		}
		if err := check(hooks.Add(h.Name, kind, uint32(i), h.Priority, h.Accepted)); err != nil {
			return errors.New(h.Name + ": " + err.Error())
		}
	}
	files := bh.Files()
	list := make([]themesetup.TemplateFile, len(files))
	for i, f := range files {
		list[i] = themesetup.TemplateFile{File: f, Name: option(bh.TemplateNames[f]), PostTypes: cm.ToList([]string{})}
	}
	return check(themesetup.Templates(cm.ToList(list)))
}

func invoke(n uint32, args []bh.V) (bh.V, error) {
	if int(n) >= len(bh.Hooks) {
		return bh.V{}, errors.New("no callback " + strconv.Itoa(int(n)))
	}
	return bh.Call(int(n), args)
}

func toWIT(v bh.V) types.Value {
	switch v.K {
	case bh.Bool:
		return types.Value{F0: types.ValueKindBoolean, F1: v.I}
	case bh.Int:
		return types.Value{F0: types.ValueKindInt, F1: v.I}
	case bh.Float:
		return types.Value{F0: types.ValueKindFloat, F2: v.F}
	case bh.Str:
		return types.Value{F0: types.ValueKindText, F3: v.S}
	case bh.Arr:
		return types.Value{F0: types.ValueKindJSON, F3: bh.EncodeJSON(v)}
	}
	return types.Value{F0: types.ValueKindNull}
}

func from(v types.Value) bh.V {
	switch v.F0 {
	case types.ValueKindBoolean:
		return bh.B(v.F1 != 0)
	case types.ValueKindInt:
		return bh.I(v.F1)
	case types.ValueKindFloat:
		return bh.F(v.F2)
	case types.ValueKindText:
		return bh.S(v.F3)
	case types.ValueKindJSON:
		d, _ := bh.DecodeJSON(v.F3)
		return d
	}
	return bh.V{}
}

func fromWIT(values []types.Value) []bh.V {
	out := make([]bh.V, len(values))
	for i, v := range values {
		out[i] = from(v)
	}
	return out
}

func list(values []bh.V) cm.List[types.Value] {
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

// Host is bh.Host over the SDK.
type Host struct{}

// run is the chain of a hook: the theme's own callbacks here, every other
// run by the host. A filter answers the value, an action what it printed.
func run(hook string, args []bh.V, filter bool) (bh.V, string) {
	r := hooks.Chain(hook)
	ok := r.OK()
	if ok == nil {
		if len(args) > 0 {
			return args[0], ""
		}
		return bh.V{}, ""
	}
	token := ok.F0
	var printed string
	for _, link := range ok.F1.Slice() {
		var answer *bh.V
		if mine := link.Mine(); mine != nil {
			if int(*mine) < len(bh.Hooks) {
				h := bh.Hooks[*mine]
				given := args
				if int(h.Accepted) < len(given) {
					given = given[:h.Accepted]
				}
				v := h.Fn(append([]bh.V(nil), given...))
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
		} else if !filter && answer.K == bh.Str {
			printed += answer.S
		}
	}
	if len(args) > 0 {
		return args[0], printed
	}
	return bh.V{}, printed
}

func (Host) Filter(hook string, value bh.V, args ...bh.V) bh.V {
	v, _ := run(hook, append([]bh.V{value}, args...), true)
	return v
}

func (Host) Do(hook string, args ...bh.V) string {
	_, out := run(hook, args, false)
	return out
}

func (Host) Is(name string, args ...bh.V) (bool, error) {
	r := template.Conditional(name, list(args))
	if e := r.Err(); e != nil {
		return false, Why(*e)
	}
	return *r.OK(), nil
}

func (Host) Print(name string, args ...bh.V) (string, error) {
	r := template.Print(name, list(args))
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	return string(r.OK().Slice()), nil
}

func (Host) Get(name string, args ...bh.V) (bh.V, error) {
	if typed, ok := typedGets[name]; ok {
		return typed(args)
	}
	r := template.Get(name, list(args))
	if e := r.Err(); e != nil {
		return bh.V{}, Why(*e)
	}
	return from(*r.OK()), nil
}

func (Host) Context(name string, args ...bh.V) (bh.V, error) {
	r := context.Get(name, list(args))
	if e := r.Err(); e != nil {
		return bh.V{}, Why(*e)
	}
	return from(*r.OK()), nil
}

func (Host) HavePosts() bool { return template.HavePosts() }
func (Host) ThePost()        { template.ThePost() }
func (Host) RewindPosts()    { template.RewindPosts() }
func (Host) ResetPostdata()  { template.ResetPostdata() }

func (Host) Part(kind bh.Part, slug, name string, args bh.V) string {
	wit := template.PartKindTemplatePart
	switch kind {
	case bh.Header:
		wit = template.PartKindHeader
	case bh.Footer:
		wit = template.PartKindFooter
	case bh.Sidebar:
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

func (Host) Option(name string) (bh.V, bool, error) {
	r := options.Get(name)
	if e := r.Err(); e != nil {
		return bh.V{}, false, Why(*e)
	}
	if some := r.OK().Some(); some != nil {
		return from(*some), true, nil
	}
	return bh.V{}, false, nil
}

func (Host) Meta(id int64, key string) (bh.V, error) {
	if id <= 0 {
		return bh.S(""), nil
	}
	r := meta.Get(types.ObjectKindPost, uint64(id), key)
	if e := r.Err(); e != nil {
		return bh.V{}, Why(*e)
	}
	values := r.OK().Slice()
	if len(values) == 0 {
		return bh.S(""), nil
	}
	return from(values[0]), nil
}

func (Host) Can(capability string) bool { return auth.UserCan(capability, cm.ToList([]types.Value{})) }

func (Host) Time() int64 {
	r := clock.Time()
	if t := r.OK(); t != nil {
		return *t
	}
	return 0
}

func option(s string) cm.Option[string] {
	if s == "" {
		return cm.None[string]()
	}
	return cm.Some(s)
}

func (Host) Translate(text, ctx string) string { return i18n.Translate(text, option(ctx)) }

func (Host) AddSupport(feature string, args ...bh.V) error {
	return check(themesetup.AddSupport(feature, list(args)))
}

func (Host) RemoveSupport(feature string) { themesetup.RemoveSupport(feature) }

func (Host) RegisterNavMenus(locations [][2]string) error {
	return check(themesetup.RegisterNavMenus(cm.ToList(locations)))
}

func (Host) RegisterSidebar(args bh.V) (string, error) {
	r := themesetup.RegisterSidebar(bh.EncodeJSON(args))
	if e := r.Err(); e != nil {
		return "", Why(*e)
	}
	return *r.OK(), nil
}

func (Host) AddImageSize(name string, width, height uint32, crop bh.V) error {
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

func (Host) Register(a bh.Asset) error {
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

func (Host) AddData(script bool, handle, key, value string) error {
	return check(assets.AddData(kind(script), handle, key, value))
}

func (Host) Localize(handle, object string, l10n bh.V) error {
	return check(assets.Localize(handle, object, bh.EncodeJSON(l10n)))
}

func (Host) Plural(single, plural string, n int64, ctx string) string {
	return i18n.TranslatePlural(single, plural, uint64(max(n, 0)), option(ctx))
}

func (Host) Posts(args bh.V) ([]int64, error) {
	r := query.Posts(bh.EncodeJSON(queryArgs(args)))
	if e := r.Err(); e != nil {
		return nil, Why(*e)
	}
	var ids []int64
	for _, p := range r.OK().Posts.Slice() {
		ids = append(ids, int64(p.ID))
	}
	return ids, nil
}

// queryArgs puts WP_Query's category arguments the host does not read as
// cat, which it does: category__in and a tax_query of category term IDs.
func queryArgs(args bh.V) bh.V {
	args = args.Copy()
	var ids []string
	if in := args.Get("category__in"); in.K == bh.Arr {
		for _, id := range in.Values() {
			ids = append(ids, id.String())
		}
		args.Unset("category__in")
	}
	if tax := args.Get("tax_query"); tax.K == bh.Arr {
		for _, q := range tax.Values() {
			if q.Get("taxonomy").Is("category") && q.Get("field").Is("term_id") {
				for _, id := range q.Get("terms").Values() {
					ids = append(ids, id.String())
				}
			}
		}
		args.Unset("tax_query")
	}
	if ids != nil {
		cat := ids[0]
		for _, id := range ids[1:] {
			cat += "," + id
		}
		args.Set("cat", bh.S(cat))
	}
	return args
}

func arg(args []bh.V, i int) bh.V {
	if i < len(args) {
		return args[i]
	}
	return bh.V{}
}

func id(v bh.V) uint64 { return uint64(max(v.Int(), 0)) }

// typedGets are the functions the SDK has an interface of its own for.
var typedGets = map[string]func([]bh.V) (bh.V, error){
	"date_i18n": func(a []bh.V) (bh.V, error) {
		ts := cm.None[int64]()
		if t := arg(a, 1); t.K != bh.Null && bh.Truthy(t) {
			ts = cm.Some(t.Int())
		}
		r := dates.DateI18n(arg(a, 0).String(), ts, bh.Truthy(arg(a, 2)))
		if e := r.Err(); e != nil {
			return bh.V{}, Why(*e)
		}
		return from(*r.OK()), nil
	},
	"current_time": func(a []bh.V) (bh.V, error) {
		r := clock.CurrentTime(arg(a, 0).String(), bh.Truthy(arg(a, 1)))
		if e := r.Err(); e != nil {
			return bh.V{}, Why(*e)
		}
		return from(*r.OK()), nil
	},
	"wp_create_nonce": func(a []bh.V) (bh.V, error) {
		return bh.S(auth.CreateNonce(arg(a, 0).String())), nil
	},
	// do_shortcode( apply_filters( 'the_content', $post->post_content ) ).
	"bh_post_content": func(a []bh.V) (bh.V, error) {
		r := postcontent.TheContent(id(arg(a, 0)))
		if e := r.Err(); e != nil {
			if e.Denied() != nil {
				// A post with a password, or not published: the host renders
				// none of it, so the theme prints no content.
				return bh.S(""), nil
			}
			return bh.V{}, Why(*e)
		}
		if some := r.OK().Some(); some != nil {
			return bh.S(string(some.Slice())), nil
		}
		return bh.S(""), nil
	},
	"wp_get_attachment_url": func(a []bh.V) (bh.V, error) {
		r := attachments.URL(id(arg(a, 0)))
		if e := r.Err(); e != nil {
			return bh.V{}, Why(*e)
		}
		if some := r.OK().Some(); some != nil {
			return bh.S(*some), nil
		}
		return bh.B(false), nil
	},
	"wp_get_attachment_image_src": func(a []bh.V) (bh.V, error) {
		size := arg(a, 1)
		if size.K == bh.Null {
			size = bh.S("thumbnail")
		}
		r := attachments.ImageSrc(id(arg(a, 0)), toWIT(size))
		if e := r.Err(); e != nil {
			return bh.V{}, Why(*e)
		}
		some := r.OK().Some()
		if some == nil {
			return bh.B(false), nil
		}
		out := bh.NewArray()
		out.Push(bh.S(some.F0))
		out.Push(bh.I(int64(some.F1)))
		out.Push(bh.I(int64(some.F2)))
		out.Push(bh.B(some.F3))
		return out, nil
	},
	"wp_get_attachment_metadata": func(a []bh.V) (bh.V, error) {
		r := attachments.Metadata(id(arg(a, 0)))
		if e := r.Err(); e != nil {
			return bh.V{}, Why(*e)
		}
		if some := r.OK().Some(); some != nil {
			d, _ := bh.DecodeJSON(*some)
			return d, nil
		}
		return bh.B(false), nil
	},
	"attachment_url_to_postid": func(a []bh.V) (bh.V, error) {
		r := attachments.URLToPostid(arg(a, 0).String())
		if e := r.Err(); e != nil {
			return bh.V{}, Why(*e)
		}
		return bh.I(int64(*r.OK())), nil
	},
}

func (Host) Queued(script bool, handle string) bool {
	r := assets.Is(kind(script), handle, "enqueued")
	return r.OK() != nil && *r.OK()
}
