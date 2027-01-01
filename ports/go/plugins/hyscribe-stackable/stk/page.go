// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"regexp"
	"strconv"
	"strings"
)

// Version is STACKABLE_VERSION.
const Version = "3.20.5"

// Effect is a call the host makes for the page: Op is "style" or "script"
// (wp_enqueue_*), "inline" (wp_add_inline_style), "localize" or "dequeue".
type Effect struct {
	Op, Handle, Data, Name string
}

// Page is one front end request as Stackable's front end sees it.
type Page struct {
	Opts  Options
	Theme Theme
	// UA is the visitor's user agent. Agent, when set, reads it the first
	// time a polyfill check needs it, so a page with no such check never
	// reads the request's headers and may be served from the page cache.
	UA     string
	Agent  func() string
	Locale string
	// The conditionals of the page, set on template_redirect.
	Singular, Preview, Attachment bool
	// Filter fires another plugin's callbacks on one of Stackable's
	// filters; Action on its actions. Nil runs none.
	Filter func(hook string, v Value, args ...Value) Value
	Action func(hook string, args ...Value)

	Effects []Effect

	mainLoaded    bool
	scriptsLoaded map[string]bool
	lightboxDone  bool
	anim          bool
	animChecked   bool
	uniqueIDs     map[string]bool
	agentRead     bool
	OptimizedCSS  string
	CSSRaw        *Array
	typography    *Typography
	fonts         []string
	fontsDone     map[string]bool
	bodyClasses   []string
	breakpoints   *[2]string
	faq           []string
	videos        []string
	nativeColors  bool
	Random        func(n int) int
}

// Theme is what Stackable reads from a theme, recorded from PHP per theme.
type Theme struct {
	Inheritance  string
	Presets      ThemePresets
	ContentWidth int64
	Fonts        []string
	BodyClass    string
}

func (p *Page) filter(hook string, v Value, args ...Value) Value {
	if p.Filter == nil {
		return v
	}
	return p.Filter(hook, v, args...)
}

func (p *Page) action(hook string, args ...Value) {
	if p.Action != nil {
		p.Action(hook, args...)
	}
}

func (p *Page) effect(op, handle string) {
	p.Effects = append(p.Effects, Effect{Op: op, Handle: handle})
}

// TakeEffects answers the effects so far and forgets them.
func (p *Page) TakeEffects() []Effect {
	e := p.Effects
	p.Effects = nil
	return e
}

// Breakpoints is get_dynamic_breakpoints(): the tablet and mobile widths,
// "" for the default.
func (p *Page) Breakpoints() (string, string) {
	if p.breakpoints == nil {
		b := NewArray()
		b.Set("tablet", Str(""))
		b.Set("mobile", Str(""))
		v := p.filter("stackable_responsive_breakpoints", ArrV(b))
		tablet, mobile := Str(""), Str("")
		if v.K == Arr {
			tablet, _ = v.A.Get("tablet")
			mobile, _ = v.A.Get("mobile")
		}
		saved := p.Opts.Get("stackable_dynamic_breakpoints")
		if saved.Truthy() && saved.K == Arr {
			if t, ok := saved.A.Get("tablet"); ok && t.Truthy() {
				tablet = t
			}
			if m, ok := saved.A.Get("mobile"); ok && m.Truthy() {
				mobile = m
			}
		}
		p.breakpoints = &[2]string{tablet.String(), mobile.String()}
		if !tablet.Truthy() {
			p.breakpoints[0] = ""
		}
		if !mobile.Truthy() {
			p.breakpoints[1] = ""
		}
	}
	return p.breakpoints[0], p.breakpoints[1]
}

func (p *Page) customBreakpoints() bool {
	t, m := p.Breakpoints()
	return t != "" || m != ""
}

var mediaWidth = map[string]*regexp.Regexp{}

func widthPattern(w string) *regexp.Regexp {
	if r, ok := mediaWidth[w]; ok {
		return r
	}
	r := regexp.MustCompile(`(@media[^{]+)width:\s*` + w + `px`)
	mediaWidth[w] = r
	return r
}

// FrontendCSS is apply_filters( 'stackable_frontend_css', $css ): the
// shortcut media queries (9), custom breakpoints (10), other plugins'
// callbacks, then the animation check (999).
func (p *Page) FrontendCSS(css string) string {
	css = strings.ReplaceAll(css, "@media tablet", "@media only screen and (max-width: 1024px)")
	css = strings.ReplaceAll(css, "@media mobile", "@media only screen and (max-width: 768px)")
	css = p.adjustBreakpoints(css)
	css = p.filter("stackable_frontend_css", Str(css)).String()
	if HasHoverOrAnimation(css) {
		p.anim = true
	}
	return css
}

func (p *Page) adjustBreakpoints(css string) string {
	tablet, mobile := p.Breakpoints()
	if tablet == "" && mobile == "" || tablet == "1024" && mobile == "768" {
		return css
	}
	swap := func(css, old, next string) string {
		if !strings.Contains(css, "width: "+old+"px)") && !strings.Contains(css, "width:"+old+"px)") {
			return css
		}
		return widthPattern(old).ReplaceAllString(css, "${1}width:"+next+"px")
	}
	minus := func(s string) string {
		f, _ := numeric(s)
		if n, err := strconv.ParseInt(phpTrim(s), 10, 64); err == nil {
			return strconv.FormatInt(n-1, 10)
		}
		return floatString(f-1, 'G', 14)
	}
	if tablet != "" {
		css = swap(css, "1024", tablet)
		css = swap(css, "1023", minus(tablet))
	}
	if mobile != "" {
		css = swap(css, "768", mobile)
		css = swap(css, "767", minus(mobile))
	}
	return css
}

// HasHoverOrAnimation is stackable_css_has_hover_effects_or_animation().
func HasHoverOrAnimation(css string) bool {
	for _, s := range []string{":hover", "--entrance-", "stk-anim", "--stk-tran", "stk-entrance", "-hover"} {
		if strings.Contains(css, s) {
			return true
		}
	}
	return false
}

// Typography is the global typography, made once.
func (p *Page) Typography() *Typography {
	if p.typography == nil {
		selectors := func(s []string, tag string) []string {
			s = PostsBlockColumnsFix(s, tag)
			s = V2Selectors(s, tag)
			v := p.filter("stackable_global_typography_selectors", ArrV(List(s...)), Str(tag))
			if v.K != Arr {
				return s
			}
			out := make([]string, 0, v.A.Len())
			for _, x := range v.A.Values() {
				out = append(out, x.String())
			}
			return out
		}
		p.typography = NewTypography(p.Opts, selectors, p.FrontendCSS)
		for _, f := range p.typography.Fonts {
			p.registerFont(f)
		}
	}
	return p.typography
}

// InlineStyles is apply_filters( 'stackable_inline_styles', ” ).
func (p *Page) InlineStyles() string {
	css := BlockWidthsCSS(p.Opts, p.Theme.ContentWidth)
	return p.filter("stackable_inline_styles", Str(css)).String()
}

// InlineStylesNodep is apply_filters( 'stackable_inline_styles_nodep', ” )
// with Stackable's callbacks in their order; the body classes they add
// are kept for body_class.
func (p *Page) InlineStylesNodep() string {
	css := ColorsCSS("", p.Opts.Get("stackable_global_colors"))
	css = p.filter("stackable_global_colors_frontend_css", Str(css), p.Opts.Get("stackable_global_colors")).String()
	if HasGlobalTypography(p.Opts) {
		css += p.Typography().CSS
	}
	for _, g := range []struct{ option, name, class string }{
		{"stackable_global_spacing_and_borders", "Global Spacing and Borders", "stk-has-design-system-spacing-and-borders"},
		{"stackable_global_buttons_and_icons", "Global Buttons and Icons", "stk-has-design-system-buttons-and-icons"},
	} {
		generated := BlockLayoutsCSS(p.Opts.Get(g.option), g.name)
		if generated == "" {
			continue
		}
		p.bodyClasses = append(p.bodyClasses, g.class)
		css = p.FrontendCSS(css + generated)
	}
	if presets := PresetsCSS(p.Theme.Presets, p.Opts.Get("stackable_global_custom_preset_controls")); presets != "" {
		css = p.FrontendCSS(css + presets)
	}
	css += BlockStylesCSS(p.Opts.Get("stackable_global_block_styles"))
	return p.filter("stackable_inline_styles_nodep", Str(css)).String()
}

// InheritanceCSS is apply_filters( 'stackable_block_style_inheritance_inline_styles_nodep', ” ).
func (p *Page) InheritanceCSS() string {
	css := ""
	if !p.Opts.Get("stackable_disable_block_style_inheritance").Truthy() && p.Theme.Inheritance != "" {
		css = p.FrontendCSS(p.Theme.Inheritance)
	}
	return p.filter("stackable_block_style_inheritance_inline_styles_nodep", Str(css)).String()
}

// BodyClasses is what Stackable adds to body_class: the theme's
// compatibility, the block style inheritance and the design system's.
func (p *Page) BodyClasses() []string {
	var out []string
	if p.Theme.BodyClass != "" {
		out = append(out, p.Theme.BodyClass)
	}
	if !p.Opts.Get("stackable_disable_block_style_inheritance").Truthy() {
		out = append(out, "stk-has-block-style-inheritance")
	}
	return append(out, p.bodyClasses...)
}

// EnqueueMain is block_enqueue_frontend_assets().
func (p *Page) EnqueueMain() {
	if inline := p.InlineStyles(); inline != "" {
		p.Effects = append(p.Effects, Effect{Op: "inline", Handle: "ugb-style-css", Data: inline})
	}
	nodep := p.InlineStylesNodep()
	if nodep != "" {
		p.Effects = append(p.Effects, Effect{Op: "inline", Handle: "ugb-style-css-nodep", Data: phpTrim(nodep)})
	}
	inheritance := p.InheritanceCSS()
	if inheritance != "" {
		p.Effects = append(p.Effects, Effect{Op: "inline", Handle: "ugb-block-style-inheritance-nodep", Data: inheritance})
	}
	p.effect("style", "ugb-style-css")
	p.effect("style", "ugb-style-css-responsive")
	p.effect("style", "ugb-block-style-inheritance-nodep")
	p.effect("style", "ugb-style-css-nodep")
	p.effect("script", "ugb-block-frontend-js")
	p.action("stackable_block_enqueue_frontend_assets")
	if p.customBreakpoints() {
		p.Effects = append(p.Effects, Effect{Op: "inline", Handle: "ugb-style-css", Data: p.FrontendCSS(responsiveCSS)})
		p.effect("dequeue", "ugb-style-css-responsive")
	}
	p.mainLoaded = true
}

// HeadCheck is load_frontend_scripts_conditionally_head() on
// template_redirect, with the singular post's content.
func (p *Page) HeadCheck(postID int64, content string) {
	if p.mainLoaded || !p.Singular || postID == 0 || content == "" {
		return
	}
	lower := strings.ToLower(content)
	if strings.Contains(lower, "<!-- wp:stackable/") || strings.Contains(lower, "stk-highlight") {
		p.EnqueueMain()
	}
}

// ForceCSS is maybe_force_css_load() on wp_enqueue_scripts.
func (p *Page) ForceCSS() {
	if !p.mainLoaded && p.filter("stackable_force_css_load", Value{K: Bool}).Truthy() {
		p.EnqueueMain()
	}
}

// LoadCachedCSS is load_cached_css_for_post() on wp: whether the head gets
// the post's optimized CSS.
func (p *Page) OptimizeOn() bool {
	return p.Opts.Get("stackable_optimize_inline_css") != Str("")
}

// UseCachedCSS is the condition of load_cached_css_for_post().
func (p *Page) UseCachedCSS() bool {
	on := p.Singular && !p.Preview && !p.Attachment
	return p.filter("stackable/load_cached_css_for_post", Value{K: Bool, B: on}).Truthy()
}

// OptimizedStyles is print_optimized_styles().
func (p *Page) OptimizedStyles() string {
	if p.OptimizedCSS == "" {
		return ""
	}
	return "\n" + `<style class="stk-block-styles">` + p.FrontendCSS(p.OptimizedCSS) + "</style>"
}

// userAgent is UA, read through Agent the first time it is asked for.
func (p *Page) userAgent() string {
	if !p.agentRead {
		p.agentRead = true
		if p.Agent != nil {
			p.UA = p.Agent()
		}
	}
	return p.UA
}
