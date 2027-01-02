// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"slices"
	"strings"
)

// The block editor's scripts and styles: what GenerateBlocks 2.5.2 and
// WordPress register and enqueue for it on enqueue_block_editor_assets,
// in PHP's order, with the data the scripts read.

// AssetOp is what an editor asset call does.
type AssetOp uint8

const (
	OpRegister AssetOp = iota
	OpEnqueue
	OpInline
	OpLocalize
	OpTranslations
)

// AssetCall is one wp_register_script() and the like, as PHP makes it.
type AssetCall struct {
	Op      AssetOp
	Style   bool
	Handle  string
	Src     string // a path of the package's public folder, or "" for an alias
	Deps    []string
	Version string
	Footer  bool   // a script's in_footer
	Data    string // the inline code, or the localized object as JSON
	Object  string // the localized object's name
	Before  bool   // an inline script's position
}

// EditorSite is what the editor's data reads of the site and the user.
type EditorSite struct {
	PluginURL  string // plugins_url( '/' ) of the package, ending in a slash
	ContentURL string
	ImageSizes []string // get_intermediate_image_sizes()
	DateFormat string
	V1Blocks   V // the option gb_use_v1_blocks, false where it is absent
	Can        func(capability string) bool
}

type distAsset struct {
	deps    []string
	version string
}

type editorBlock struct {
	name         string
	deps         []string
	version      string
	blockVersion string
	style        bool
}

// EditorPermissions is generateblocks_set_editor_permissions(), at priority 0.
func (e *Env) EditorPermissions(s EditorSite) []AssetCall {
	permissions := e.Host.Apply("generateblocks_permissions", Map(
		"isAdminUser", s.Can("manage_options"),
		"canEditPosts", s.Can("edit_posts"),
		"isGbProActive", B(Truthy(e.Host.Call("is_plugin_active", S("generateblocks-pro/plugin.php")))),
		"isGpPremiumActive", B(Truthy(e.Host.Call("is_plugin_active", S("gp-premium/gp-premium.php")))),
	))
	return []AssetCall{
		{Op: OpRegister, Handle: "generateblocks-editor-permissions", Version: "1.0"},
		{Op: OpEnqueue, Handle: "generateblocks-editor-permissions"},
		{Op: OpInline, Handle: "generateblocks-editor-permissions",
			Data: "const gbPermissions = " + phpJSON(permissions, false) + ";\n\t\tObject.freeze( gbPermissions );"},
	}
}

// EditorAssets is what WordPress's wp_enqueue_registered_block_scripts_and_styles()
// does for the plugin's blocks, then generateblocks_do_block_editor_assets(),
// at priority 10.
func (e *Env) EditorAssets(s EditorSite) []AssetCall {
	var calls []AssetCall
	add := func(c ...AssetCall) { calls = append(calls, c...) }

	// register_block_type_from_metadata() registers each v2 block's editor
	// handles in init, and WordPress enqueues them for the editor.
	for _, b := range editorBlocks {
		script := "generateblocks-" + b.name + "-editor-script"
		add(AssetCall{Op: OpRegister, Handle: script, Src: "dist/blocks/" + b.name + "/index.js", Deps: b.deps, Version: b.version})
		// register_block_script_handle() sets the translations of a script
		// that needs wp-i18n.
		if slices.Contains(b.deps, "wp-i18n") {
			add(AssetCall{Op: OpTranslations, Handle: script})
		}
		if b.style {
			add(AssetCall{Op: OpRegister, Style: true, Handle: "generateblocks-" + b.name + "-editor-style",
				Src: "dist/blocks/" + b.name + "/index.css", Version: b.blockVersion})
		}
	}
	for _, b := range editorBlocks {
		if b.style {
			add(AssetCall{Op: OpEnqueue, Style: true, Handle: "generateblocks-" + b.name + "-editor-style"})
		}
	}
	for _, b := range editorBlocks {
		add(AssetCall{Op: OpEnqueue, Handle: "generateblocks-" + b.name + "-editor-script"})
	}

	add(AssetCall{Op: OpLocalize, Handle: "generateblocks-media-editor-script", Object: "generateblocksBlockMedia",
		Data: EncodeJSON(Map("standardPlaceholder", s.PluginURL+"assets/images/placeholder1280x720.png",
			"squarePlaceholder", s.PluginURL+"assets/images/placeholder800x.png"))})
	add(AssetCall{Op: OpLocalize, Handle: "generateblocks-text-editor-script", Object: "generateblocksBlockText",
		Data: EncodeJSON(Map("defaultButtonAttributes", e.Host.Apply("generateblocks_default_button_attributes", defaultButtonAttributes())))})

	blocks := distAssets["blocks"]
	add(AssetCall{Op: OpRegister, Handle: "generateblocks", Src: "dist/blocks.js", Deps: blocks.deps, Version: blocks.version, Footer: true},
		AssetCall{Op: OpEnqueue, Handle: "generateblocks"},
		AssetCall{Op: OpTranslations, Handle: "generateblocks"},
		// The style needs wp-edit-blocks and generateblocks-packages, which
		// is registered below, as in PHP.
		AssetCall{Op: OpRegister, Style: true, Handle: "generateblocks", Src: "dist/blocks.css",
			Deps: []string{"wp-edit-blocks", "generateblocks-packages"}, Version: blocksCSSTime},
		AssetCall{Op: OpEnqueue, Style: true, Handle: "generateblocks"})

	sizes := []string{}
	for _, size := range s.ImageSizes {
		if size != "1536x1536" && size != "2048x2048" {
			sizes = append(sizes, size)
		}
	}
	info := Map(
		"imageSizes", List(append(sizes, "full")...),
		"svgShapes", e.editorShapes(),
		"syncResponsivePreviews", e.Option("sync_responsive_previews"),
		"excerptLength", e.Host.Apply("excerpt_length", I(55)),
		"excerptMore", e.Host.Apply("excerpt_more", S(" [&hellip;]")),
		"imagePlaceholders", Map("standard", s.PluginURL+"assets/images/image-placeholder.png",
			"square", s.PluginURL+"assets/images/square-image-placeholder.png"),
		"globalContainerWidth", e.globalWidth(),
		"queryLoopEditorPostsCap", I(e.editorPostsCap()),
		"disableGoogleFonts", e.Option("disable_google_fonts"),
		"typographyFontFamilyList", e.fontFamilies(),
		"useV1Blocks", e.useV1Blocks(s),
		"hasBlockInspectorControlsSlot", e.supports("block-inspector-slot"),
	)
	add(AssetCall{Op: OpLocalize, Handle: "generateblocks", Object: "generateBlocksInfo", Data: EncodeJSON(info)})
	if css := e.generatePressButtonCSS(); css != "" {
		add(AssetCall{Op: OpInline, Style: true, Handle: "generateblocks", Data: css})
	}
	add(AssetCall{Op: OpLocalize, Handle: "generateblocks", Object: "generateBlocksDefaults", Data: EncodeJSON(e.Defaults())},
		AssetCall{Op: OpLocalize, Handle: "generateblocks", Object: "generateBlocksStyling", Data: EncodeJSON(e.defaultStyles())},
		AssetCall{Op: OpLocalize, Handle: "generateblocks", Object: "generateBlocksLegacyDefaults",
			Data: EncodeJSON(Map("v_1_4_0", e.Host.Apply("generateblocks_defaults", decoded(editorLegacy))))})

	packages := distAssets["packages"]
	add(AssetCall{Op: OpRegister, Style: true, Handle: "generateblocks-packages", Src: "dist/packages.css", Version: packages.version})
	for _, name := range []string{"block-styles", "components", "styles-builder"} {
		handle := "generateblocks-" + name
		add(AssetCall{Op: OpRegister, Handle: handle, Src: "dist/" + name + ".js", Deps: distAssets[name+"-imported"].deps,
			Version: distAssets[name].version, Footer: true})
		if name == "styles-builder" {
			add(AssetCall{Op: OpInline, Handle: handle, Before: true,
				Data: "window.generateBlocksDefaultAtRules = " + phpJSON(e.atRules(), true) + ";"})
		}
		add(AssetCall{Op: OpRegister, Style: true, Handle: handle, Deps: []string{"generateblocks-packages"}, Version: packages.version})
	}

	editor := distAssets["editor"]
	trusted := e.canAuthorDynamicData(s)
	preview := "disabled"
	if trusted && Truthy(e.Host.Apply("generateblocks_dynamic_tags_preview", B(true))) {
		preview = "enabled"
	}
	add(AssetCall{Op: OpRegister, Handle: "generateblocks-editor", Src: "dist/editor.js", Deps: editor.deps, Version: editor.version, Footer: true},
		AssetCall{Op: OpEnqueue, Handle: "generateblocks-editor"},
		AssetCall{Op: OpLocalize, Handle: "generateblocks-editor", Object: "generateBlocksEditor", Data: EncodeJSON(Map(
			"useV1Blocks", e.useV1Blocks(s),
			"enableCoreAdditionalCss", B(Truthy(e.Host.Apply("generateblocks_enable_core_additional_css", B(false)))),
			"dynamicTags", decoded(editorTags),
			"hasGPFontLibrary", false,
			"dateFormat", s.DateFormat,
			"wpContentUrl", s.ContentURL,
			"typographyFontFamilyList", e.fontFamilies(),
			"dynamicTagsPreview", preview,
			"canAuthorDynamicData", trusted,
		))},
		AssetCall{Op: OpRegister, Style: true, Handle: "generateblocks-editor", Src: "dist/editor.css",
			Deps: []string{"wp-edit-blocks", "generateblocks-packages"}, Version: editorCSSTime},
		AssetCall{Op: OpEnqueue, Style: true, Handle: "generateblocks-editor"})
	return calls
}

// EditorSettingsCSS is what generateblocks_do_block_css_reset() and
// generateblocks_do_block_editor_styles() add to the editor's styles on
// block_editor_settings_all, in their order.
func (e *Env) EditorSettingsCSS() []string {
	reset := []string{
		".editor-styles-wrapper .wp-block-generateblocks-text:where(:not(h1, h2, h3, h4, h5, h6, p))",
		".editor-styles-wrapper .wp-block-generateblocks-element",
		".editor-styles-wrapper .wp-block-generateblocks-shape",
		".editor-styles-wrapper .wp-block-generateblocks-media",
		".editor-styles-wrapper .wp-block-generateblocks-query",
		".editor-styles-wrapper .wp-block-generateblocks-query-no-results",
		".editor-styles-wrapper .wp-block-generateblocks-query-page-numbers",
		".editor-styles-wrapper .wp-block-generateblocks-looper",
		".editor-styles-wrapper .wp-block-generateblocks-loop-item",
	}
	return []string{
		".gb-container, .gb-headline, .gb-button {max-width:unset;margin-left:0;margin-right:0;}",
		strings.Join(reset, ",") + "{max-width:unset;margin:0;}" +
			".editor-styles-wrapper .wp-block-generateblocks-text:where(h1, h2, h3, h4, h5, h6, p){max-width:unset;margin-left:0;margin-right:0;}",
		":where(:root){--gb-container-width:" + e.globalWidth().String() + ";}",
		".gb-shape{line-height:0;}",
	}
}

// EditorCategory is the block category generateblocks_do_category() puts
// first on block_categories_all.
func EditorCategory() V { return Map("slug", "generateblocks", "title", "GenerateBlocks") }

func decoded(raw string) V {
	v, _ := DecodeJSON(raw)
	return v
}

// phpJSON is wp_json_encode( $v ), which escapes slashes, and with hex
// JSON_HEX_TAG | JSON_HEX_AMP too, for code printed in a script.
func phpJSON(v V, hex bool) string {
	pairs := []string{"/", `\/`}
	if hex {
		pairs = append(pairs, "<", `\u003C`, ">", `\u003E`, "&", `\u0026`)
	}
	return strings.NewReplacer(pairs...).Replace(EncodeJSON(v))
}

// globalWidth is generateblocks_get_global_container_width().
func (e *Env) globalWidth() V {
	return e.Host.Apply("generateblocks_global_container_width", S(e.globalContainerWidth().String()+"px"))
}

func defaultButtonAttributes() V {
	return Map("styles", Map("display", "inline-flex", "alignItems", "center", "backgroundColor", "#215bc2", "color", "#ffffff",
		"paddingTop", "1rem", "paddingRight", "2rem", "paddingBottom", "1rem", "paddingLeft", "2rem", "textDecoration", "none",
		"&:is(:hover, :focus)", Map("backgroundColor", "#1a4a9b", "color", "#ffffff")))
}

// editorShapes is generateblocks_get_svg_shapes().
func (e *Env) editorShapes() V {
	if !e.Host.Hooked("generateblocks_svg_shapes") {
		return decoded(editorShapes)
	}
	return e.Host.Apply("generateblocks_svg_shapes", decoded(editorShapes))
}

// fontFamilies is generateblocks_get_font_family_list().
func (e *Env) fontFamilies() V {
	return e.Host.Apply("generateblocks_typography_font_family_list", decoded(editorFonts))
}

// useV1Blocks is generateblocks_use_v1_blocks().
func (e *Env) useV1Blocks(s EditorSite) V {
	return e.Host.Apply("generateblocks_use_v1_blocks", s.V1Blocks)
}

// supports is generateblocks_supports().
func (e *Env) supports(feature string) V {
	features := e.Host.Apply("generateblocks_supported_features", Map("block-inspector-slot", true, "settings-page-owner", true))
	return B(Truthy(features.Get(feature)))
}

// editorPostsCap is generateblocks_get_query_loop_editor_posts_cap().
func (e *Env) editorPostsCap() int64 {
	limit := e.Host.Apply("generateblocks_query_loop_editor_posts_cap", I(50))
	if limit.K == Arr || limit.K == Null || !limit.IsNumeric() || limit.Int() < 1 {
		return 50
	}
	return limit.Int()
}

// canAuthorDynamicData is GenerateBlocks_Dynamic_Tag_Security::user_can_author_dynamic_data().
func (e *Env) canAuthorDynamicData(s EditorSite) bool {
	can := s.Can("unfiltered_html") || s.Can("manage_options")
	return Truthy(e.Host.Apply("generateblocks_user_can_author_dynamic_data", B(can)))
}

// atRules is generateblocks_get_default_at_rules().
func (e *Env) atRules() V {
	defaults := Map(
		"largeWidth", Map("value", "@media (min-width:1025px)"),
		"mediumLargeWidth", Map("value", "@media (min-width:768px)"),
		"mediumWidth", Map("value", "@media (max-width:1024px) and (min-width:768px)"),
		"mediumSmallWidth", Map("value", "@media (max-width:1024px)"),
		"smallWidth", Map("value", "@media (max-width:767px)"),
	)
	rules := e.Host.Apply("generateblocks_default_at_rules", defaults.Copy())
	if rules.K != Arr {
		rules = defaults
	}
	presets := NewArray()
	for _, id := range keysOf(rules) {
		rule := rules.Get(id)
		if _, numeric := intKey(id); numeric {
			id = "preset-" + id
		}
		if id == "all" {
			continue
		}
		value := ""
		if v := rule.Get("value"); rule.K == Arr && v.K == Str {
			value = strings.Trim(v.S, " \t\n\r\x00\x0B")
		}
		if value == "" && defaults.Exists(id) {
			value = defaults.At(id, "value").S
		}
		if value == "" {
			continue
		}
		preset := Map("id", id, "value", value)
		if label := rule.Get("label"); rule.K == Arr && label.K == Str {
			preset.Set("label", e.Host.Call("sanitize_text_field", label))
		}
		if show := rule.Get("show"); rule.K == Arr && rule.Exists("show") && show.K != Null {
			preset.Set("show", B(Truthy(show)))
		}
		presets.Push(preset)
	}
	return presets
}

// generatePressButtonCSS is the inline style the editor gets for buttons
// with the theme's classes where GeneratePress is active.
func (e *Env) generatePressButtonCSS() string {
	if !e.generatePress() {
		return ""
	}
	colors := e.generateSettings("generate_color_option_defaults", Map(
		"form_button_background_color", "#55555e", "form_button_background_color_hover", "#3f4047",
		"form_button_text_color", "#ffffff", "form_button_text_color_hover", "#ffffff",
	))
	s := e.Host.Apply("generateblocks_gp_default_styling", Map(
		"buttonBackground", colors.Get("form_button_background_color"),
		"buttonBackgroundHover", colors.Get("form_button_background_color_hover"),
		"buttonText", colors.Get("form_button_text_color"),
		"buttonTextHover", colors.Get("form_button_text_color_hover"),
		"buttonPaddingTop", "10px", "buttonPaddingRight", "20px", "buttonPaddingBottom", "10px", "buttonPaddingLeft", "20px",
	))
	get := func(k string) string { return s.Get(k).String() }
	return ".gb-button.button {\n\t\t\t\tbackground-color: " + get("buttonBackground") +
		";\n\t\t\t\tcolor: " + get("buttonText") +
		";\n\t\t\t\tpadding-top: " + get("buttonPaddingTop") +
		";\n\t\t\t\tpadding-right: " + get("buttonPaddingRight") +
		";\n\t\t\t\tpadding-bottom: " + get("buttonPaddingBottom") +
		";\n\t\t\t\tpadding-left: " + get("buttonPaddingLeft") +
		";\n\t\t\t}" +
		".gb-button.button:active, .gb-button.button:hover, .gb-button.button:focus {\n\t\t\t\tbackground-color: " + get("buttonBackgroundHover") +
		";\n\t\t\t\tcolor: " + get("buttonTextHover") + ";\n\t\t\t}"
}
