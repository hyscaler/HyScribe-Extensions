// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Kadence Blocks: the front end of Kadence Blocks 3.9.5, its
// blocks' CSS, markup, icons, stylesheets and scripts, Google Fonts and FAQ
// schema. The plugin's own logic is in package kb; this file wires it to
// the host.
package main

import (
	"strconv"
	"strings"

	"hyscribe-kadence-blocks/hs"
	"hyscribe-kadence-blocks/kb"
)

// The callback numbers, the same in every instance.
const (
	cbWalk uint32 = iota
	cbGlobals
	cbBlockCSS
	cbPalette
	cbHeadFonts
	cbFAQ
	cbFooterFonts
	cbRenderBlock
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init: register,
		Callbacks: []hs.Callback{
			cbWalk:        walk,
			cbGlobals:     globals,
			cbBlockCSS:    blockCSS,
			cbPalette:     palette,
			cbHeadFonts:   headFonts,
			cbFAQ:         faq,
			cbFooterFonts: footerFonts,
			cbRenderBlock: renderBlock,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddAction("wp_enqueue_scripts", cbWalk, 20, 0) },
		func() error { return hs.AddAction("wp_enqueue_scripts", cbGlobals, 90, 0) },
		func() error { return hs.AddAction("wp_enqueue_scripts", cbBlockCSS, 180, 0) },
		func() error { return hs.AddAction("wp_head", cbPalette, 8, 0) },
		func() error { return hs.AddAction("wp_head", cbHeadFonts, 90, 0) },
		func() error { return hs.AddAction("wp_head", cbFAQ, 91, 0) },
		func() error { return hs.AddAction("wp_footer", cbFooterFonts, 90, 0) },
		func() error { return hs.AddFilter("render_block", cbRenderBlock, 10, 2) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// page is the request's state, PHP's statics.
var page *kb.Page

func current() *kb.Page {
	if page == nil {
		page = kb.NewPage(&host{registered: map[string]bool{}})
	}
	return page
}

// walk is frontend_inline_css(): the head walk of the global post's blocks.
func walk([]hs.Value) (hs.Value, error) {
	id, err := hs.Get("get_the_ID")
	if err != nil {
		return hs.Null(), nil
	}
	post, ok := hs.GetPost(fromHost(id).Int())
	if !ok {
		return hs.Null(), nil
	}
	p := current()
	content := p.Host.Filter("as3cf_filter_post_local_to_provider", kb.S(post.Content)).String()
	p.Walk(content)
	return hs.Null(), nil
}

// globals is kadence_blocks_add_global_gutenberg_styles_frontend() and the
// design token projectors after it, recorded from PHP.
func globals([]hs.Value) (hs.Value, error) {
	const handle = "kadence-blocks-global-variables"
	h := current().Host.(*host)
	if err := hs.Register(false, handle, "", nil, ""); err != nil {
		return hs.Null(), err
	}
	if err := hs.Enqueue(false, handle); err != nil {
		return hs.Null(), err
	}
	for _, chunk := range kb.GlobalCSS(h) {
		if err := hs.AddInline(false, handle, chunk); err != nil {
			return hs.Null(), err
		}
	}
	return hs.Null(), nil
}

// blockCSS is frontend_block_css(): the CSS of the blocks built so far.
func blockCSS([]hs.Value) (hs.Value, error) {
	css, custom := current().BlockCSS()
	for _, s := range []struct{ handle, css string }{{"kadence_blocks_css", css}, {"kadence_blocks_custom_css", custom}} {
		if !kb.Truthy(kb.S(s.css)) {
			continue
		}
		current().Host.Enqueue(kb.Asset{Handle: s.handle, Inline: s.css})
	}
	return hs.Null(), nil
}

// palette is print_color_palette_css() of a stored palette.
func palette([]hs.Value) (hs.Value, error) {
	stored, ok := hs.GetOption("kadence_blocks_colors")
	if !ok {
		return hs.Null(), nil
	}
	return hs.Text(kb.PaletteCSS(fromHost(stored).String())), nil
}

func headFonts([]hs.Value) (hs.Value, error) {
	return hs.Text(current().HeadFonts()), nil
}

func footerFonts([]hs.Value) (hs.Value, error) {
	p := current()
	for _, style := range p.Footer {
		p.Host.Enqueue(style)
	}
	p.Footer = nil
	return hs.Text(p.FooterFontsLink()), nil
}

func faq([]hs.Value) (hs.Value, error) {
	return hs.Text(current().FAQSchema()), nil
}

// renderBlock is each block's render callback and the icons on
// render_block: the host renders Kadence's blocks from their saved markup.
func renderBlock(args []hs.Value) (hs.Value, error) {
	if len(args) < 2 {
		return hs.Null(), nil
	}
	content := fromHost(args[0]).String()
	block := fromHost(args[1])
	name := block.Get("blockName")
	if name.K != kb.Str {
		return hs.Text(current().RenderIconsDynamically(content, false)), nil
	}
	return hs.Text(current().RenderBlock(name.S, block.Get("attrs"), content)), nil
}

// host is kb.Host over the SDK.
type host struct {
	registered map[string]bool
	block      *bool
	kadence    *bool
}

func (h *host) Filter(hook string, v kb.V, args ...kb.V) kb.V {
	in := make([]hs.Value, len(args))
	for i, a := range args {
		in[i] = toHost(a)
	}
	return fromHost(hs.ApplyFilters(hook, toHost(v), in...))
}

func (h *host) DidAction(hook string) int { return hs.DidAction(hook) }

func (h *host) GetPost(id int64) (kb.Post, bool) {
	p, ok := hs.GetPost(id)
	if !ok {
		return kb.Post{}, false
	}
	return kb.Post{ID: int64(p.ID), Type: p.PostType, Status: p.Status, Content: p.Content}, true
}

func is(name string, args ...hs.Value) bool {
	yes, err := hs.Is(name, args...)
	return err == nil && yes
}

// BlockTheme is wp_is_block_theme(): a block theme supports block templates.
// The host refuses the question in an action and under a classic theme, so
// only an answer is kept: a block theme renders its template's blocks,
// through the render_block filter, before its head.
func (h *host) BlockTheme() bool {
	if h.block == nil {
		yes, err := hs.Is("current_theme_supports", hs.Text("block-templates"))
		if err != nil {
			return false
		}
		h.block = &yes
	}
	return *h.block
}

func (h *host) Feed() bool { return is("is_feed") }
func (h *host) RTL() bool  { return is("is_rtl") }

// KadenceTheme is class_exists( 'Kadence\Theme' ): the Kadence theme or a
// child of it is active. The template option says so; wp_get_theme() is
// refused under a classic theme package.
func (h *host) KadenceTheme() bool {
	if h.kadence == nil {
		template, ok := hs.GetOption("template")
		yes := ok && fromHost(template).Is("kadence")
		h.kadence = &yes
	}
	return *h.kadence
}

func (h *host) LoggedIn() bool          { return hs.CurrentUser() != 0 }
func (h *host) UserCan(cap string) bool { return hs.UserCan(cap) }

// Shortcodes is do_shortcode(), the text as it is where the host does not
// answer it.
func (h *host) Shortcodes(s string) string {
	if out, err := hs.Get("do_shortcode", hs.Text(s)); err == nil {
		return fromHost(out).String()
	}
	return s
}

// Enqueue registers a style or script with its dependencies, enqueues it
// and adds its inline CSS.
// The host does not enqueue a style that needs others, so a style is
// registered without its dependencies and they are enqueued before it,
// which prints them in the order WordPress does.
func (h *host) Enqueue(a kb.Asset) {
	deps := kb.Dependencies(a)
	for _, dep := range append(deps, a) {
		if !h.register(dep) {
			return
		}
	}
	if !a.Script {
		for _, dep := range deps {
			_ = hs.Enqueue(false, dep.Handle)
		}
	}
	if a.Inline != "" && hs.AddInline(a.Script, a.Handle, a.Inline) != nil {
		return
	}
	_ = hs.Enqueue(a.Script, a.Handle)
}

func (h *host) register(a kb.Asset) bool {
	key := strconv.FormatBool(a.Script) + a.Handle
	if h.registered[key] {
		return true
	}
	deps := a.Deps
	if !a.Script {
		deps = nil
	}
	if hs.Register(a.Script, a.Handle, a.Src, deps, assetVersion(a)) != nil {
		return false
	}
	h.registered[key] = true
	if object, l10n, ok := current().Localized(a.Handle); ok && a.Script {
		h.Localize(a.Handle, object, l10n)
	}
	return true
}

func (h *host) Localize(handle, object string, l10n kb.V) {
	_ = hs.Localize(handle, object, kb.EncodeJSON(l10n))
}

// URL is the URL the host serves a file of the package's public/ at.
func (h *host) URL(path string) string {
	siteurl, _ := hs.GetOption("siteurl")
	return strings.TrimRight(fromHost(siteurl).String(), "/") + "/wp-content/plugins/hyscribe-kadence-blocks/" + path
}

// assetVersion is KADENCE_BLOCKS_VERSION for a file, none for inline CSS.
func assetVersion(a kb.Asset) string {
	if a.Src == "" {
		return ""
	}
	return kb.Version
}

// fromHost is a value the host handed over as package kb reads PHP's.
func fromHost(v hs.Value) kb.V {
	switch v.F0 {
	case hs.KindBool:
		return kb.B(v.F1 != 0)
	case hs.KindInt:
		return kb.I(v.F1)
	case hs.KindFloat:
		return kb.F(v.F2)
	case hs.KindText:
		return kb.S(v.F3)
	case hs.KindJSON:
		out, _ := kb.DecodeJSON(v.F3)
		return out
	}
	return kb.V{}
}

// toHost is a value of package kb as the host takes it.
func toHost(v kb.V) hs.Value {
	switch v.K {
	case kb.Bool:
		return hs.Bool(v.I != 0)
	case kb.Int:
		return hs.Int(v.I)
	case kb.Float:
		return hs.Float(v.F)
	case kb.Str:
		return hs.Text(v.S)
	case kb.Arr:
		return hs.JSON(kb.EncodeJSON(v))
	}
	return hs.Null()
}
