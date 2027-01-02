// SPDX-License-Identifier: GPL-3.0-only

package stk

import "strings"

// The block editor's side of Stackable: what it registers and enqueues on
// enqueue_block_editor_assets and enqueue_block_assets, the stackable object
// it localizes on wp-blocks, and the answers of its stackable/v3/settings
// and stackable/v3/get_theme_fonts routes.

// Op is what an AssetCall does.
type Op uint8

const (
	OpRegister     Op = iota // wp_register_script() or wp_register_style()
	OpEnqueue                // wp_enqueue_*()
	OpInline                 // wp_add_inline_script() or wp_add_inline_style()
	OpLocalize               // wp_localize_script(), Data a JSON object
	OpTranslations           // wp_set_script_translations() in Stackable's text domain
)

// AssetCall is one call of the plugin's on the editor's assets, with the
// dependencies PHP gives it.
type AssetCall struct {
	Op           Op
	Style        bool
	Handle, Src  string
	Deps         []string
	Version      string
	Data, Object string
}

// EditorSite is what the editor's assets read of the site, the user and
// the screen.
type EditorSite struct {
	// PluginURL is plugins_url( '/', STACKABLE_FILE ), with its slash.
	PluginURL, HomeURL, AdminURL, SiteURL string
	Template, Locale, WPVersion           string
	// PostType is the screen's post type, "" for none.
	PostType string
	// Nonce is wp_create_nonce( 'stackable' ).
	Nonce string
}

// I18N is STACKABLE_I18N, the text domain.
const I18N = "stackable-ultimate-gutenberg-blocks"

// stkDeps are ugb-stk's dependencies.
var stkDeps = []string{"code-editor", "wp-blocks", "wp-element", "wp-block-editor", "wp-components", "wp-api-fetch", "wp-util", "wp-plugins", "wp-i18n", "lodash"}

// EditorAssets are the calls of Stackable's enqueue_block_editor_assets
// callbacks then of its enqueue_block_assets one, in PHP's order:
// the translation strings, the editor's scripts and their data, the front
// end's styles with their inline CSS of the admin, the editor's stylesheet
// and the code editor of its custom CSS. Stackable's own callbacks on its
// CSS filters only run on the front end; another plugin's do through
// Filter.
func (p *Page) EditorAssets(site EditorSite) []AssetCall {
	var calls []AssetCall
	script := func(handle, src string, deps ...string) {
		calls = append(calls,
			AssetCall{Op: OpRegister, Handle: handle, Src: src, Deps: deps, Version: Version},
			AssetCall{Op: OpTranslations, Handle: handle})
	}
	style := func(handle, src string, deps ...string) {
		version := Version
		if src == "" {
			version = ""
		}
		calls = append(calls, AssetCall{Op: OpRegister, Style: true, Handle: handle, Src: src, Deps: deps, Version: version})
	}
	inline := func(style bool, handle, data string) {
		if data != "" {
			calls = append(calls, AssetCall{Op: OpInline, Style: style, Handle: handle, Data: data})
		}
	}
	enqueue := func(style bool, handles ...string) {
		for _, h := range handles {
			calls = append(calls, AssetCall{Op: OpEnqueue, Style: style, Handle: h})
		}
	}
	script("stackable-strings", "dist/translation-strings.js", "wp-i18n")
	enqueue(false, "stackable-strings")
	style("ugb-style-css", "dist/frontend_blocks.css")
	style("ugb-style-css-responsive", "dist/frontend_blocks_responsive.css", "ugb-style-css")
	style("ugb-style-css-nodep", "")
	inline(true, "ugb-style-css-nodep", phpTrim(p.adminNodepCSS()))
	inheritance := p.adminInheritanceCSS()
	enqueue(true, "ugb-style-css", "ugb-style-css-responsive", "ugb-style-css-nodep")
	p.action("stackable_block_enqueue_frontend_assets")
	script("ugb-stk", "dist/stk.js", stkDeps...)
	deps := p.filter("stackable_editor_js_dependencies", ArrV(List("ugb-stk")))
	script("ugb-block-js", "dist/editor_blocks.js", append(stringList(deps), "wp-i18n")...)
	style("ugb-block-editor-css", "dist/editor_blocks.css", "wp-edit-blocks")
	inline(true, "ugb-block-editor-css", p.editorCSS())
	calls = append(calls, AssetCall{Op: OpLocalize, Handle: "wp-blocks", Object: "stackable", Data: p.localized(site)})
	enqueue(false, "ugb-block-js")
	enqueue(true, "ugb-block-editor-css")
	calls = append(calls, AssetCall{Op: OpInline, Handle: "code-editor", Data: strings.ReplaceAll(codeEditorScript, "%site_url%", site.SiteURL)})
	enqueue(false, "code-editor")
	enqueue(true, "code-editor")
	// Registered here, PHP's enqueue_block_assets, so that hs-admin prints
	// it after the editor's stylesheet, as PHP does.
	style("ugb-block-style-inheritance-nodep", "")
	inline(true, "ugb-block-style-inheritance-nodep", inheritance)
	enqueue(true, "ugb-block-style-inheritance-nodep")
	return calls
}

// stringList is a PHP list of strings as Go's.
func stringList(v Value) []string {
	var out []string
	if v.K == Arr {
		for _, item := range v.A.Values() {
			out = append(out, item.String())
		}
	}
	return out
}

// adminNodepCSS is apply_filters( 'stackable_inline_styles_nodep', ” ) in
// the admin, where only the preset controls of Stackable's callbacks run.
func (p *Page) adminNodepCSS() string {
	css := ""
	if presets := PresetsCSS(p.Theme.Presets, p.Opts.Get("stackable_global_custom_preset_controls")); presets != "" {
		css = p.filter("stackable_frontend_css", Str(presets)).String()
	}
	return p.filter("stackable_inline_styles_nodep", Str(css)).String()
}

// adminInheritanceCSS is the block style inheritance CSS in the admin.
func (p *Page) adminInheritanceCSS() string {
	css := ""
	if !p.Opts.Get("stackable_disable_block_style_inheritance").Truthy() && p.Theme.Inheritance != "" {
		css = p.filter("stackable_frontend_css", Str(p.Theme.Inheritance)).String()
	}
	return p.filter("stackable_block_style_inheritance_inline_styles_nodep", Str(css)).String()
}

// editorCSS is apply_filters( 'stackable_inline_editor_styles', ” ): the
// block widths, then the preset controls without the custom presets,
// which the editor makes itself.
func (p *Page) editorCSS() string {
	css := BlockWidthsCSS(p.Opts, p.Theme.ContentWidth)
	if presets := PresetsCSS(p.Theme.Presets, Value{}); presets != "" {
		css = p.filter("stackable_frontend_css", Str(css+presets)).String()
	}
	return p.filter("stackable_inline_editor_styles", Str(css)).String()
}

// setting is get_option( $name ) of a setting the admin registers: its
// default where it is not stored.
func (p *Page) setting(name string) Value {
	if v, ok := p.Opts[name]; ok {
		return v
	}
	for _, s := range Settings() {
		if s.Name == name && s.HasDefault {
			return s.Default
		}
	}
	return Value{K: Bool}
}

// optionOr is get_option( $name, $default ).
func (p *Page) optionOr(name string, def Value) Value {
	if v, ok := p.Opts[name]; ok {
		return v
	}
	return def
}

// JSSettings is apply_filters( 'stackable_js_settings', array() ) with
// Stackable's callbacks. The design library is not ported, so its button
// is turned off.
func (p *Page) JSSettings(postType string) Value {
	s := NewArray()
	for _, name := range []string{
		"stackable_google_maps_api_key", "stackable_block_states", "stackable_enable_design_library",
		"stackable_optimize_inline_css", "stackable_auto_collapse_panels", "stackable_enable_global_settings",
		"stackable_enable_block_linking", "stackable_enable_text_highlight", "stackable_enable_dynamic_content",
		"stackable_enable_copy_paste_styles", "stackable_enable_reset_layout", "stackable_enable_save_as_default_block",
		"stackable_enable_text_default_block", "stackable_enable_heading_default_theme_margins_posts",
		"stackable_enable_heading_default_theme_margins_non_posts", "stackable_icon_list_block_default_icon",
	} {
		s.Set(name, p.setting(name))
	}
	s.Set("stackable_enable_design_library", Value{K: Bool})
	s.Set("stackable_current_post_type", Str(postType))
	s.Set("stackable_disable_block_style_inheritance", p.optionOr("stackable_disable_block_style_inheritance", Value{K: Bool}))
	s.Set("stackable_use_size_presets_by_default", p.setting("stackable_use_size_presets_by_default"))
	s.Set("stackable_enable_block_defaults", Value{K: Bool, B: p.optionOr("stackable_enable_block_defaults", Value{K: Bool}).Truthy()})
	return p.filter("stackable_js_settings", ArrV(s))
}

// localized is the stackable object of wp_localize_script() as JSON. What
// HyScribe does not serve to a plugin is PHP's answer without it: the
// theme's primary color mod, the global stylesheet (read by the design
// library) and the image optimizer's offer, of which the notice flag stays.
func (p *Page) localized(site EditorSite) string {
	b := func(v bool) Value { return Value{K: Bool, B: v} }
	width := p.Theme.ContentWidth
	if width == 0 {
		width = 900
	}
	args := NewArray()
	for _, kv := range []struct {
		k string
		v Value
	}{
		{"srcUrl", Str(strings.TrimRight(site.PluginURL, "/\\"))},
		{"homeUrl", Str(site.HomeURL)},
		{"contentWidth", IntV(width)},
		{"i18n", Str(I18N)},
		{"nonce", Str(site.Nonce)},
		{"devMode", b(false)},
		{"cdnUrl", Str("https://stackable-files.pages.dev")},
		{"currentTheme", Str(EscHTML(site.Template))},
		{"settingsUrl", Str(site.AdminURL + "admin.php?page=stackable-settings")},
		{"version", Str(Version)},
		{"wpVersion", Str(wpVersion(site.WPVersion))},
		{"adminUrl", Str(site.AdminURL)},
		{"ajaxUrl", Str(site.AdminURL + "admin-ajax.php")},
		{"locale", Str(site.Locale)},
		{"primaryColor", Str("#2091e1")},
		{"isPro", b(false)},
		// Premium's notices are upsells, left out (README).
		{"showProNotice", b(false)},
		{"pricingURL", Str("https://wpstackable.com/premium/?utm_source=wp-settings&utm_campaign=gopremium&utm_medium=wp-dashboard")},
		{"planName", Str("")},
		{"fontAwesomeSearchProIcons", p.filter("stackable_search_fontawesome_pro_icons", b(false))},
		{"settings", p.JSSettings(site.PostType)},
		{"isContentOnlyMode", p.filter("stackable_editor_role_is_content_only", b(false))},
		{"blockCategoryIndex", p.filter("stackable_block_category_index", IntV(0))},
		{"iconsFaFreeKitVersion", p.setting("stackable_icons_fa_free_version")},
		{"wpGlobalStylesInlineCss", Str("")},
		{"guidedTourStates", p.optionOr("stackable_guided_tour_states", ArrV(NewArray()))},
	} {
		args.Set(kv.k, kv.v)
	}
	// The image optimizer's download offer, an upsell left out (README):
	// its notice hidden, as the option hides it.
	cimo := NewArray()
	cimo.Set("hideNotice", b(true))
	args.Set("cimo", ArrV(cimo))
	out, _ := EncodeJSONFlags(p.filter("stackable_localize_script", ArrV(args)), UnescapedSlashes)
	return out
}

// wpVersion is $wp_version up to its first dash.
func wpVersion(v string) string {
	if i := strings.IndexByte(v, '-'); i >= 0 {
		return v[:i]
	}
	return v
}

// Setting is one of the settings Stackable registers for the REST API.
type Setting struct {
	Name       string
	Default    Value
	HasDefault bool
	Schema     Value
}

var settings []Setting

// Settings are the registered settings in order, read once from
// settingsJSON.
func Settings() []Setting {
	if settings == nil {
		list, _ := DecodeJSON(settingsJSON, true)
		for _, entry := range list.A.Values() {
			name, _ := entry.A.Get("name")
			def, has := entry.A.Get("default")
			schema, _ := entry.A.Get("schema")
			settings = append(settings, Setting{Name: name.S, Default: def, HasDefault: has, Schema: schema})
		}
	}
	return settings
}

// SettingsAnswer is the data of GET stackable/v3/settings:
// WP_REST_Settings_Controller::get_item() over the settings whose names
// start with stackable.
func (p *Page) SettingsAnswer() Value {
	out := NewArray()
	for _, s := range Settings() {
		v := s.Default
		if stored, ok := p.Opts[s.Name]; ok {
			v = stored
		}
		out.Set(s.Name, SettingValue(v, s.Schema))
	}
	return ArrV(out)
}

// ThemeFonts is the data of GET stackable/v3/get_theme_fonts: the font
// families of the theme's theme.json.
func (p *Page) ThemeFonts() Value {
	return ArrV(List(p.Theme.Fonts...))
}

// SettingNames are the options the editor reads.
func SettingNames() []string {
	names := []string{"stackable_global_custom_preset_controls"}
	for _, s := range Settings() {
		names = append(names, s.Name)
	}
	return names
}
