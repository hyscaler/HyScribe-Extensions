// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"errors"
	"strings"

	"hyscribe-generateblocks/gb"
	"hyscribe-generateblocks/hs"
)

// The block editor's assets and the REST routes its scripts call.

// editable is WP_REST_Server::EDITABLE.
var editable = []string{"POST", "PUT", "PATCH"}

// onboardingKey is the user meta of the editor's onboarding tips.
const onboardingKey = "generateblocks_onboarding"

// onboardingFill is the script that gives the editor the user's onboarding
// meta. generateblocks_register_user_meta() shows it in the REST API, and
// GenerateBlocks's tips read it from /wp/v2/users/me, failing where it is
// missing; HyScribe 0.2.15 refuses a user meta registration in init
// (README), so the answer is completed with what is stored, as PHP shows
// it.
const onboardingFill = `( function ( stored ) {
	wp.apiFetch.use( function ( options, next ) {
		return next( options ).then( function ( answer ) {
			var path = options.path || options.url || '';
			if ( answer && answer.meta && /\/wp\/v2\/users\/me(\?|$)/.test( path ) && ! ( 'generateblocks_onboarding' in answer.meta ) ) {
				answer.meta.generateblocks_onboarding = stored;
			}
			return answer;
		} );
	} );
} )( `

// coreImageSizes are get_intermediate_image_sizes() of a site with core's
// sizes only, where the host does not answer it.
var coreImageSizes = []string{"thumbnail", "medium", "medium_large", "large", "1536x1536", "2048x2048"}

func editorSite() gb.EditorSite {
	text := func(name string, args ...hs.Value) string {
		v, err := hs.Get(name, args...)
		if err != nil {
			return ""
		}
		return fromHost(v).String()
	}
	site := gb.EditorSite{
		PluginURL:  text("plugin_dir_url"),
		ContentURL: text("content_url"),
		ImageSizes: coreImageSizes,
		V1Blocks:   gb.B(false),
		Can:        hs.Can,
	}
	if sizes, err := hs.Get("get_intermediate_image_sizes"); err == nil {
		if list := fromHost(sizes); list.K == gb.Arr {
			site.ImageSizes = nil
			for _, size := range list.Values() {
				site.ImageSizes = append(site.ImageSizes, size.String())
			}
		}
	}
	if v, ok := hs.GetOption("date_format"); ok {
		site.DateFormat = fromHost(v).String()
	}
	if v, ok := hs.GetOption("gb_use_v1_blocks"); ok {
		site.V1Blocks = fromHost(v)
	}
	return site
}

func editorPermissions([]hs.Value) (hs.Value, error) {
	return hs.Null(), replay(state().EditorPermissions(editorSite()))
}

// editorAssets is generateblocks_do_block_editor_assets() with what
// WordPress does for the plugin's blocks, and two things hs-admin does not
// fire to extensions on HyScribe 0.2.14, made here instead (see the
// README): the block category of block_categories_all, before the first
// script that registers a block, and the editor styles of
// block_editor_settings_all, as a stylesheet of the editor.
func editorAssets([]hs.Value) (hs.Value, error) {
	e := state()
	calls := e.EditorAssets(editorSite())
	category := "wp.blocks.setCategories( [" + gb.EncodeJSON(gb.EditorCategory()) +
		"].concat( wp.blocks.getCategories().filter( ( category ) => 'generateblocks' !== category.slug ) ) );"
	tips, _ := hs.UserMeta(hs.CurrentUser(), onboardingKey)
	stored := fromHost(tips)
	if stored.K != gb.Arr {
		stored = gb.NewArray()
	}
	before := map[string]string{
		"generateblocks-text-editor-script": category,
		"generateblocks":                    onboardingFill + gb.EncodeJSON(stored) + " );",
	}
	for i := 0; i < len(calls); i++ {
		c := calls[i]
		if data, ok := before[c.Handle]; ok && c.Op == gb.OpRegister && !c.Style {
			inline := gb.AssetCall{Op: gb.OpInline, Handle: c.Handle, Data: data, Before: true}
			calls = append(calls[:i+1], append([]gb.AssetCall{inline}, calls[i+1:]...)...)
			i++
		}
	}
	calls = append(calls,
		gb.AssetCall{Op: gb.OpRegister, Style: true, Handle: "generateblocks-editor-settings"},
		gb.AssetCall{Op: gb.OpEnqueue, Style: true, Handle: "generateblocks-editor-settings"},
		gb.AssetCall{Op: gb.OpInline, Style: true, Handle: "generateblocks-editor-settings", Data: strings.Join(e.EditorSettingsCSS(), "\n")})
	return hs.Null(), replay(calls)
}

// replay makes the calls through the host. hs-admin does not serve a
// style's dependencies on HyScribe 0.2.14, and refuses a style registered
// with them, so a style is registered without them and one of the plugin's
// own that another needs is enqueued before it. The first refusal is answered once
// every call is made.
func replay(calls []gb.AssetCall) error {
	styles := map[string]gb.AssetCall{}
	for _, c := range calls {
		if c.Op == gb.OpRegister && c.Style {
			styles[c.Handle] = c
		}
	}
	registered, enqueued := map[string]bool{}, map[string]bool{}
	var first error
	keep := func(err error) {
		if first == nil {
			first = err
		}
	}
	var do func(c gb.AssetCall)
	do = func(c gb.AssetCall) {
		kind := hs.Script
		if c.Style {
			kind = hs.Style
		}
		switch c.Op {
		case gb.OpRegister:
			if c.Style {
				if registered[c.Handle] {
					return
				}
				registered[c.Handle] = true
			}
			placement, deps := "", c.Deps
			if c.Style {
				placement, deps = "all", nil
			} else if c.Footer {
				placement = "true"
			}
			keep(hs.RegisterDeps(kind, c.Handle, c.Src, deps, c.Version, placement))
		case gb.OpEnqueue:
			if c.Style {
				if enqueued[c.Handle] {
					return
				}
				enqueued[c.Handle] = true
				for _, dep := range styles[c.Handle].Deps {
					if needed, ok := styles[dep]; ok {
						do(needed)
						do(gb.AssetCall{Op: gb.OpEnqueue, Style: true, Handle: dep})
					}
				}
			}
			keep(hs.Enqueue(kind, c.Handle))
		case gb.OpInline:
			keep(hs.AddInline(kind, c.Handle, c.Data, c.Before))
		case gb.OpLocalize:
			keep(hs.Localize(c.Handle, c.Object, c.Data))
		case gb.OpTranslations:
			hs.SetScriptTranslations(c.Handle, "generateblocks")
		}
	}
	for _, c := range calls {
		do(c)
	}
	return first
}

// can is a permission callback of one capability.
func can(capability string) hs.Callback {
	return func([]hs.Value) (hs.Value, error) { return hs.Bool(hs.Can(capability)), nil }
}

// params are a REST request's parameters.
func params(args []hs.Value) gb.V {
	if len(args) == 0 {
		return gb.NewArray()
	}
	return fromHost(args[0]).Get("params")
}

// respond is a WP_REST_Response of the data with its status.
func respond(status int64, data gb.V) hs.Value {
	return hs.JSON(gb.EncodeJSON(gb.Map("status", status, "headers", gb.NewArray(), "data", data)))
}

// restError is GenerateBlocks_Rest::error(): a 401 answer.
func restError(code, message string) hs.Value {
	return respond(401, gb.Map("error", true, "success", false, "error_code", code, "response", message))
}

// settingsRoute is POST generateblocks/v1/settings, the Settings screen's
// save in PHP.
func settingsRoute(args []hs.Value) (hs.Value, error) {
	stored, _ := hs.GetOption(optionName)
	store, write, message := state().UpdateSettings(params(args).Get("settings"), fromHost(stored))
	if write {
		if err := hs.SetOption(optionName, toHost(store)); err != nil {
			return hs.Null(), err
		}
	}
	return respond(200, gb.Success(gb.S(message))), nil
}

// onboardingRoute is POST generateblocks/v1/onboarding: the user has seen a
// tip.
func onboardingRoute(args []hs.Value) (hs.Value, error) {
	user := hs.CurrentUser()
	stored, _ := hs.UserMeta(user, onboardingKey)
	onboard := gb.Onboarded(fromHost(stored), params(args).Get("key"))
	if onboard.K == gb.Null {
		return hs.Null(), errors.New("generateblocks_onboarding is not an array")
	}
	if err := hs.UpdateUserMeta(user, onboardingKey, toHost(onboard)); err != nil {
		return hs.Null(), err
	}
	return respond(200, gb.Map("success", true)), nil
}

// attachmentRoute is GET generateblocks/v1/get-attachment-by-url: the
// attachment of an image URL, with its sizes.
func attachmentRoute(args []hs.Value) (hs.Value, error) {
	url := params(args).Get("url")
	if !gb.Truthy(url) {
		return restError("no_url", "No URL provided."), nil
	}
	id := hs.AttachmentID(gb.AttachmentURL(url.String()))
	if id == 0 {
		return restError("no_attachment", "No attachment found."), nil
	}
	metadata, _ := gb.DecodeJSON(hs.AttachmentMetadata(id))
	full := gb.B(false)
	if u, ok := hs.AttachmentURL(id); ok {
		full = gb.S(u)
	}
	sizes := gb.AttachmentSizes(full.String(), editorSite().ImageSizes, func(size string) []string {
		u, w, h, ok := hs.ImageSrc(id, hs.Text(size))
		if !ok {
			return nil
		}
		return []string{u, gb.I(int64(w)).String(), gb.I(int64(h)).String()}
	})
	dimension := func(key string) gb.V {
		if v := metadata.Get(key); v.K != gb.Null {
			return v
		}
		return gb.S("")
	}
	return respond(200, gb.Success(gb.Map("id", id, "full_url", full, "width", dimension("width"),
		"height", dimension("height"), "sizes", sizes))), nil
}

// tagsRoute is POST generateblocks/v1/dynamic-tag-replacements: the values
// of the content's dynamic tags for the editor's preview.
func tagsRoute(args []hs.Value) (hs.Value, error) {
	p := params(args)
	return respond(200, state().TagReplacements(p.Get("content"), p.Get("context"), gb.EditorSite{Can: hs.Can},
		int64(hs.CurrentUser()))), nil
}

// queryRoute is POST generateblocks/v1/get-wp-query: the posts a Query
// block or the post picker previews.
func queryRoute(args []hs.Value) (hs.Value, error) {
	env := state()
	found := host{}.Query(env.EditorQueryArgs(params(args), gb.EditorSite{Can: hs.Can}))
	if found == nil {
		found = &gb.Found{}
	}
	// The host does not answer a post's password: the posts that have one
	// are listed (HyScribe 0.2.14 serves no post__in). When that is refused
	// every post counts as protected, which hides more than PHP, never less.
	protected, known := map[int64]bool{}, true
	if len(found.Posts) > 0 {
		has, ok := hs.Posts(gb.EncodeJSON(gb.Map("post_type", "any", "post_status", "any", "has_password", true,
			"nopaging", true, "no_found_rows", true, "ignore_sticky_posts", true)))
		known = ok
		if ok {
			for _, p := range has.Posts.Slice() {
				protected[int64(p.ID)] = true
			}
		}
	}
	user := int64(hs.CurrentUser())
	posts := make([]gb.QueryPost, len(found.Posts))
	for i, p := range found.Posts {
		id := hs.Int(p.ID)
		field := func(name string) string {
			v, err := hs.Get("get_post_field", hs.Text(name), id)
			if err != nil {
				return ""
			}
			return fromHost(v).String()
		}
		posts[i] = gb.QueryPost{Post: p, Date: hs.DateFromGMT(p.DateGMT), Modified: hs.DateFromGMT(p.ModifiedGMT),
			CommentStatus: field("comment_status"), CommentCount: field("comment_count"),
			MimeType: field("post_mime_type"), Protected: protected[p.ID] || !known,
			CanRead: hs.CanFor("read_post", id), CanEdit: hs.CanFor("edit_post", id)}
	}
	return respond(200, gb.QueryAnswer(found, posts, user)), nil
}
