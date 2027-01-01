// SPDX-License-Identifier: GPL-3.0-only

// HyScribe Stackable: Stackable 3.20.5's front end, its blocks' styles and
// scripts, the global settings' CSS, the optimized CSS of each post, its
// schemas and the Posts block, and its blocks in the block editor. The plugin's own logic is in package stk;
// this file wires it to the host.
package main

import (
	"hyscribe-stackable/hs"
	"hyscribe-stackable/stk"
)

// The callback numbers, the same in every instance.
const (
	cbAnimation uint32 = iota
	cbUniqueID
	cbRender
	cbBreakpoints
	cbNamed
	cbNamedLate
	cbVideo
	cbTemplateRedirect
	cbEnqueue
	cbHead
	cbFooter
	cbFonts
	cbBodyClass
	cbSavePost
	cbPosts
	cbExcerptWrappers
	cbExcerptBlocks
	cbEditorAssets
	cbSettingsRoute
	cbFontsRoute
	cbEditPosts
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init: register,
		Callbacks: []hs.Callback{
			cbAnimation:        renderAt(1),
			cbUniqueID:         renderAt(9),
			cbRender:           renderAt(10),
			cbBreakpoints:      renderAt(11),
			cbNamed:            namedAt(10),
			cbNamedLate:        namedAt(99),
			cbVideo:            video,
			cbTemplateRedirect: templateRedirect,
			cbEnqueue:          enqueue,
			cbHead:             head,
			cbFooter:           footer,
			cbFonts:            fonts,
			cbBodyClass:        bodyClass,
			cbSavePost:         savePost,
			cbPosts:            posts,
			cbExcerptWrappers:  excerptBlocks(stk.ExcerptWrapperBlocks),
			cbExcerptBlocks:    excerptBlocks(stk.ExcerptBlocks),
			cbEditorAssets:     editorAssets,
			cbSettingsRoute:    settingsRoute,
			cbFontsRoute:       themeFontsRoute,
			cbEditPosts:        canEditPosts,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddFilter("render_block", cbAnimation, 1, 2) },
		func() error { return hs.AddFilter("render_block", cbUniqueID, 9, 2) },
		func() error { return hs.AddFilter("render_block", cbRender, 10, 2) },
		func() error { return hs.AddFilter("render_block", cbBreakpoints, 11, 2) },
		func() error { return hs.AddFilter("render_block_stackable/accordion", cbNamed, 10, 2) },
		func() error { return hs.AddFilter("render_block_stackable/video-popup", cbVideo, 10, 2) },
		func() error { return hs.AddFilter("render_block_stackable/columns", cbNamed, 10, 2) },
		func() error { return hs.AddFilter("render_block_stackable/timeline", cbNamed, 10, 2) },
		func() error { return hs.AddFilter("render_block_stackable/icon-label", cbNamed, 10, 2) },
		func() error { return hs.AddFilter("render_block_stackable/progress-bar", cbNamedLate, 99, 2) },
		func() error { return hs.AddFilter("render_block_stackable/progress-circle", cbNamedLate, 99, 2) },
		func() error { return hs.AddAction("template_redirect", cbTemplateRedirect, 10, 0) },
		func() error { return hs.AddAction("wp_enqueue_scripts", cbEnqueue, 10, 0) },
		func() error { return hs.AddAction("wp_head", cbHead, 10, 0) },
		func() error { return hs.AddAction("wp_footer", cbFooter, 10, 0) },
		func() error { return hs.AddAction("wp_footer", cbFonts, 19, 0) },
		func() error { return hs.AddFilter("body_class", cbBodyClass, 10, 1) },
		func() error { return hs.AddAction("save_post", cbSavePost, 10, 3) },
		func() error { return hs.RegisterBlock("blocks/posts", cbPosts) },
		func() error { return hs.AddFilter("excerpt_allowed_wrapper_blocks", cbExcerptWrappers, 10, 1) },
		func() error { return hs.AddFilter("excerpt_allowed_blocks", cbExcerptBlocks, 10, 1) },
		func() error { return hs.AddAction("enqueue_block_editor_assets", cbEditorAssets, 10, 0) },
		func() error {
			return hs.Route("stackable/v3", "/settings", []string{"GET"}, cbSettingsRoute, cbEditPosts)
		},
		func() error {
			return hs.Route("stackable/v3", "/get_theme_fonts", []string{"GET"}, cbFontsRoute, cbEditPosts)
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// fromHost is a value the host handed over as stk reads PHP's.
func fromHost(v hs.Value) stk.Value {
	switch v.F0 {
	case hs.KindBool:
		return stk.Value{K: stk.Bool, B: v.F1 != 0}
	case hs.KindInt:
		return stk.IntV(v.F1)
	case hs.KindFloat:
		return stk.Value{K: stk.Float, F: v.F2}
	case hs.KindText:
		return stk.Str(v.F3)
	case hs.KindJSON:
		decoded, _ := stk.DecodeJSON(v.F3, true)
		return decoded
	}
	return stk.Value{}
}

// toHost is a value as the host takes it.
func toHost(v stk.Value) hs.Value {
	switch v.K {
	case stk.Null:
		return hs.Null()
	case stk.Bool:
		b := int64(0)
		if v.B {
			b = 1
		}
		return hs.Value{F0: hs.KindBool, F1: b}
	case stk.Int:
		return hs.Int(v.I)
	case stk.Float:
		return hs.Value{F0: hs.KindFloat, F2: v.F}
	case stk.String:
		return hs.Text(v.S)
	}
	encoded, _ := stk.EncodeJSON(v)
	return hs.JSON(encoded)
}

func arg(args []hs.Value, i int) stk.Value {
	if i < len(args) {
		return fromHost(args[i])
	}
	return stk.Value{}
}

func text(name string, args ...hs.Value) string {
	v, err := hs.Get(name, args...)
	if err != nil {
		return ""
	}
	return fromHost(v).String()
}

// blockArg is the parsed block of args[i] as Stackable's filters read it:
// its name and attributes, with deep its inner blocks', never their
// markup, which on a long page is most of what each call is handed.
func blockArg(args []hs.Value, i int, deep bool) stk.Block {
	if i < len(args) && args[i].F0 == hs.KindJSON {
		v, _ := stk.DecodeBlock(args[i].F3, deep)
		return stk.BlockOf(v)
	}
	return stk.BlockOf(arg(args, i))
}

// filter hands the value over only where another extension has a callback
// on the hook: with none, PHP's apply_filters() answers the value as it is.
func filter(hook string, v stk.Value, args ...stk.Value) stk.Value {
	if !hs.Hooked(hook) {
		return v
	}
	host := make([]hs.Value, len(args))
	for i, a := range args {
		host[i] = toHost(a)
	}
	return fromHost(hs.ApplyFilters(hook, toHost(v), host...))
}

func action(hook string, args ...stk.Value) {
	if !hs.Hooked(hook) {
		return
	}
	host := make([]hs.Value, len(args))
	for i, a := range args {
		host[i] = toHost(a)
	}
	hs.DoAction(hook, host...)
}

var (
	page       *stk.Page
	registered = map[string]bool{}
	seed       uint64
)

// current is the request's page: a fresh instance serves each request, so
// this is made once a request, as PHP's globals live for one.
func current() *stk.Page {
	if page != nil {
		return page
	}
	opts := stk.Options{}
	for _, name := range stk.OptionNames {
		if v, ok := hs.GetOption(name); ok {
			opts[name] = fromHost(v)
		}
	}
	stylesheet, _ := hs.GetOption("stylesheet")
	template, _ := hs.GetOption("template")
	theme, ok := stk.Themes[fromHost(stylesheet).String()]
	if !ok {
		if theme, ok = stk.Themes[fromHost(template).String()]; !ok {
			theme = stk.Themes[""]
		}
	}
	// A fixed seed: PHP shuffles with rand(), so any order is PHP's, and one
	// that does not come from the request keeps the page cacheable.
	seed = 0x9e3779b97f4a7c15
	page = &stk.Page{
		Opts:   opts,
		Theme:  theme,
		Agent:  func() string { return hs.Server("HTTP_USER_AGENT") },
		Locale: text("get_locale"),
		Filter: filter,
		Action: action,
		Random: func(n int) int {
			seed ^= seed << 13
			seed ^= seed >> 7
			seed ^= seed << 17
			return int(seed % uint64(n))
		},
	}
	return page
}

var styles = map[string]string{
	"ugb-style-css":                         "dist/frontend_blocks.css",
	"ugb-style-css-responsive":              "dist/frontend_blocks_responsive.css",
	"ugb-style-css-nodep":                   "",
	"ugb-block-style-inheritance-nodep":     "",
	"ugb-dep-native-global-style-css-nodep": "",
	"stk-frontend-image-lightbox":           "dist/frontend_image_lightbox.css",
}

// onAdmin is whether the request is an hs-admin screen's.
func onAdmin() bool {
	return hs.Is("is_admin")
}

// ensure registers a handle the first time the page uses it, as Stackable
// registers each just before it enqueues it.
func ensure(style bool, handle string) {
	key := handle
	if style {
		key = "style:" + handle
	}
	if registered[key] {
		return
	}
	registered[key] = true
	if style {
		hs.Register(true, handle, styles[handle], false)
		return
	}
	for _, s := range stk.Scripts {
		if s.Handle == handle {
			hs.Register(false, handle, s.Src, s.Footer)
			return
		}
	}
	hs.Register(false, handle, "", false)
}

// apply makes the host calls of the page's effects so far. On an hs-admin
// screen, where the editor's preloads render blocks, there are none: PHP
// adds the front end's assets of a block only where is_frontend().
func apply(p *stk.Page) {
	effects := p.TakeEffects()
	if onAdmin() {
		return
	}
	for _, e := range effects {
		switch e.Op {
		case "style", "script":
			ensure(e.Op == "style", e.Handle)
			hs.Enqueue(e.Op == "style", e.Handle)
		case "inline":
			ensure(true, e.Handle)
			hs.AddInlineStyle(e.Handle, e.Data)
		case "localize":
			hs.Localize(e.Handle, e.Name, e.Data)
		case "dequeue":
			hs.Dequeue(true, e.Handle)
		}
	}
}

func renderAt(priority int) hs.Callback {
	return func(args []hs.Value) (hs.Value, error) {
		p := current()
		content := arg(args, 0).String()
		block := blockArg(args, 1, false)
		// v0.2.8 does not call an extension block's render callback: the
		// Posts block renders here, first, as its callback would have.
		if priority == 1 && block.Name() == "stackable/posts" {
			if !rendered {
				content = renderPosts(stk.ArrV(block.Attrs()), content)
			}
			rendered = false
		}
		out := p.RenderBlock(priority, content, block)
		apply(p)
		if priority == 10 && p.NativeColorsSeen() && !p.Opts.Get("stackable_global_colors_native_compatibility").Truthy() {
			hs.UpdateOption("stackable_global_colors_native_compatibility", hs.Text("1"))
			p.Opts["stackable_global_colors_native_compatibility"] = stk.Str("1")
		}
		return hs.Text(out), nil
	}
}

func namedAt(priority int) hs.Callback {
	return func(args []hs.Value) (hs.Value, error) {
		p := current()
		block := blockArg(args, 1, true)
		// The FAQ schema reads the markup of the accordion's title and text.
		if block.Name() == "stackable/accordion" {
			block = stk.BlockOf(arg(args, 1))
		}
		return hs.Text(p.RenderNamed(priority, arg(args, 0).String(), block)), nil
	}
}

func video(args []hs.Value) (hs.Value, error) {
	p := current()
	post := stk.VideoPost{}
	if id := stk.Intval(fromHost(must(hs.Get("get_the_ID")))); id > 0 {
		if found, ok := hs.GetPost(uint64(id)); ok {
			post.Title = found.Title
			post.Date = hs.DateFromGMT(found.DateGmt, "c")
		}
	}
	escURL := func(u string) string { return text("esc_url", hs.Text(u)) }
	p.VideoSchema(blockArg(args, 1, true), p.Opts.Get("gmt_offset"), post, escURL)
	return args[0], nil
}

func must(v hs.Value, _ error) hs.Value { return v }

func templateRedirect([]hs.Value) (hs.Value, error) {
	p := current()
	p.Singular, p.Preview, p.Attachment = hs.Is("is_singular"), hs.Is("is_preview"), hs.Is("is_attachment")
	id := stk.Intval(fromHost(must(hs.Get("get_the_ID"))))
	if p.OptimizeOn() && p.UseCachedCSS() {
		cached := stk.Intval(filter("stackable/get_post_id_for_cached_css", stk.IntV(id)))
		if css, ok := hs.PostMeta(uint64(cached), "stackable_optimized_css"); ok {
			p.OptimizedCSS = fromHost(css).String()
		}
		if p.OptimizedCSS != "" {
			if raw, ok := hs.PostMeta(uint64(cached), "stackable_optimized_css_raw"); ok {
				if v := fromHost(raw); v.K == stk.Arr {
					p.CSSRaw = v.A
				}
			}
		}
	}
	if p.Singular && id > 0 {
		if post, ok := hs.GetPost(uint64(id)); ok {
			p.HeadCheck(id, post.Content)
		}
	}
	// The host queues assets from wp_enqueue_scripts on, so what this
	// enqueues waits for it there, first in the queue as in PHP.
	return hs.Null(), nil
}

func enqueue([]hs.Value) (hs.Value, error) {
	p := current()
	apply(p)
	p.ForceCSS()
	if css := stk.NativeColorsCSS(p.Opts); css != "" {
		ensure(true, "ugb-dep-native-global-style-css-nodep")
		hs.Enqueue(true, "ugb-dep-native-global-style-css-nodep")
		hs.AddInlineStyle("ugb-dep-native-global-style-css-nodep", css)
	}
	apply(p)
	return hs.Null(), nil
}

func head([]hs.Value) (hs.Value, error) { return hs.Text(current().OptimizedStyles()), nil }

func footer([]hs.Value) (hs.Value, error) {
	p := current()
	vars := filter("stackable_localize_frontend_script", stk.ArrV(stk.NewArray()))
	return hs.Text(p.Footer(vars)), nil
}

func fonts([]hs.Value) (hs.Value, error) {
	url := current().FontsURL()
	if url == "" {
		return hs.Null(), nil
	}
	href := text("esc_url", hs.Text(url+"&ver="+text("get_bloginfo", hs.Text("version"))))
	return hs.Text("<link rel='stylesheet' id='stackable-google-fonts-css' href='" + href + "' media='all' />\n"), nil
}

// excerptBlocks is stackable_add_excerpt_wrapper_blocks() or
// stackable_add_excerpt_blocks(): the list with Stackable's blocks added.
func excerptBlocks(names []string) hs.Callback {
	return func(args []hs.Value) (hs.Value, error) {
		return toHost(stk.AddExcerptBlocks(arg(args, 0), names)), nil
	}
}

func bodyClass(args []hs.Value) (hs.Value, error) {
	classes := arg(args, 0)
	if classes.K != stk.Arr {
		return args[0], nil
	}
	out := classes.A.Copy()
	for _, c := range current().BodyClasses() {
		out.Append(stk.Str(c))
	}
	return toHost(stk.ArrV(out)), nil
}

func savePost(args []hs.Value) (hs.Value, error) {
	post := arg(args, 1)
	if post.K != stk.Arr {
		return hs.Null(), nil
	}
	get := func(k string) stk.Value { v, _ := post.A.Get(k); return v }
	if stk.SkipsOptimizedCSS(get("post_type").String()) || !get("post_content").Truthy() {
		return hs.Null(), nil
	}
	id := uint64(stk.Intval(arg(args, 0)))
	css, raw := stk.OptimizedCSS(get("post_content").String())
	hs.UpdatePostMeta(id, "stackable_optimized_css", hs.Text(css))
	hs.UpdatePostMeta(id, "stackable_optimized_css_raw", toHost(stk.ArrV(raw)))
	return hs.Null(), nil
}

// rendered is whether the host called the Posts block's render callback
// for the block whose render_block filters run next.
var rendered bool

func posts(args []hs.Value) (hs.Value, error) {
	rendered = true
	return hs.Text(renderPosts(arg(args, 0), arg(args, 1).String())), nil
}

// renderPosts is the Posts block's render callback.
func renderPosts(attrs stk.Value, content string) string {
	var a *stk.Array
	if attrs.K == stk.Arr {
		a = attrs.A
	}
	query := func(q *stk.Array) *stk.Array {
		v := filter("stackable/posts/post_query", stk.ArrV(q))
		if v.K == stk.Arr {
			return v.A
		}
		return q
	}
	out := stk.PostsRender(a, content, site{}, query)
	return filter("stackable.posts.output", stk.Str(out), attrs).String()
}

// site answers the Posts block's reads.
type site struct{}

func (site) Recent(q *stk.Array) []stk.PostItem {
	get := func(k string) stk.Value { v, _ := q.Get(k); return v }
	args := stk.NewArray()
	args.Set("post_type", get("post_type"))
	args.Set("post_status", get("post_status"))
	args.Set("order", get("order"))
	args.Set("orderby", get("orderby"))
	args.Set("posts_per_page", get("numberposts"))
	args.Set("ignore_sticky_posts", stk.Value{K: stk.Bool, B: true})
	for _, k := range []string{"category__in", "category__not_in", "tag__in", "tag__not_in", "tax_query"} {
		if v, ok := q.Get(k); ok {
			args.Set(k, v)
		}
	}
	encoded, _ := stk.EncodeJSON(stk.ArrV(args))
	var items []stk.PostItem
	for _, p := range hs.Posts(encoded) {
		count := stk.Intval(fromHost(must(hs.Get("get_post_field", hs.Text("comment_count"), hs.Int(int64(p.ID))))))
		items = append(items, stk.PostItem{
			ID: int64(p.ID), Author: int64(p.Author), Comments: count,
			Title: p.Title, Content: p.Content, Excerpt: p.Excerpt,
		})
	}
	return items
}

func (site) Thumbnail(id int64, size string) string {
	thumb := hs.ThumbnailID(uint64(id))
	if thumb == 0 {
		return ""
	}
	return hs.Image(thumb, size, `{"class":"attachment-`+size+` size-`+size+` wp-post-image"}`)
}

func (s site) Terms(id int64, taxonomy string) string {
	v, err := hs.Get("get_the_terms", hs.Int(id), hs.Text(taxonomy))
	if err != nil {
		return ""
	}
	terms := fromHost(v)
	if terms.K != stk.Arr {
		if taxonomy == "category" {
			return "Uncategorized"
		}
		return ""
	}
	rel := ` rel="category"`
	if structure, ok := hs.GetOption("permalink_structure"); ok && fromHost(structure).Truthy() {
		rel = ` rel="category tag"`
	}
	var links []string
	for _, t := range terms.A.Values() {
		if t.K != stk.Arr {
			continue
		}
		termID, _ := t.A.Get("term_id")
		name, _ := t.A.Get("name")
		link := text("get_term_link", hs.Int(stk.Intval(termID)), hs.Text(taxonomy))
		if taxonomy == "category" {
			links = append(links, `<a href="`+s.EscURL(link)+`"`+rel+`>`+name.String()+`</a>`)
		} else if link != "" {
			links = append(links, `<a href="`+s.EscURL(link)+`">`+stk.EscHTML(name.String())+`</a>`)
		}
	}
	out := ""
	for i, l := range links {
		if i > 0 {
			out += ", "
		}
		out += l
	}
	return out
}

func (site) Author(id int64) string {
	return text("get_the_author_meta", hs.Text("display_name"), hs.Int(id))
}

func (site) Dates(id int64) (string, string) {
	post, ok := hs.GetPost(uint64(id))
	if !ok {
		return "", ""
	}
	format := "F j, Y"
	if v, ok := hs.GetOption("date_format"); ok && fromHost(v).Truthy() {
		format = fromHost(v).String()
	}
	return hs.DateFromGMT(post.DateGmt, "c"), hs.DateFromGMT(post.DateGmt, format)
}

func (site) Permalink(id int64) string { return text("get_permalink", hs.Int(id)) }

func (site) EscURL(url string) string { return text("esc_url", hs.Text(url)) }

func (site) KsesPost(html string) string { return text("wp_kses_post", hs.Text(html)) }

func (site) Excerpt(t string) string { return stk.TheExcerpt(t) }
