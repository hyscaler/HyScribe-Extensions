// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import "strings"

// inc/customizer/css-output/css-variables.php: OceanWP_CSS_Variables.

// cCSSVariablesCompat is OceanWP_CSS_Variables::COMPAT_VERSION.
const cCSSVariablesCompat = "4.2.0"

// cCSSVariablesGenerateCSS prints the custom properties on :root, for
// desktop, tablet and mobile, with Accessibility Mode on.
func cCSSVariablesGenerateCSS(output V) V {
	if !oceanwpIsAccessibilityFeatureEnabled("ocean_accessibility_mode", none) {
		return output
	}
	desktop, tablet, mobile := NewArray(), NewArray(), NewArray()
	for _, token := range cCSSVariablesTokenMap().Values() {
		value := cCSSVariablesTokenValue(token)
		if value == "" {
			continue
		}
		name := token.Get("var").String()
		switch media := cCoalesce(token.Get("media"), S("desktop")); {
		case media.Is("tablet"):
			tablet.Set(name, S(value))
		case media.Is("mobile"):
			mobile.Set(name, S(value))
		default:
			desktop.Set(name, S(value))
		}
	}
	inherits := func(v V) bool { return v.K == Null || v.Is("") || v.Is("inherit") }
	for i, name := range desktop.A.Keys {
		if inherits(tablet.Get(name)) {
			tablet.Set(name, desktop.A.Vals[i])
		}
	}
	for i, name := range desktop.A.Keys {
		tabletValue := cCoalesce(tablet.Get(name), desktop.A.Vals[i])
		if inherits(mobile.Get(name)) {
			mobile.Set(name, tabletValue)
		}
	}
	css := ""
	if desktop.Len() > 0 {
		css += cCSSVariablesRoot(desktop)
	}
	if tablet.Len() > 0 {
		css += "@media screen and (max-width: 768px){" + cCSSVariablesRoot(tablet) + "}"
	}
	if mobile.Len() > 0 {
		css += "@media screen and (max-width: 480px){" + cCSSVariablesRoot(mobile) + "}"
	}
	if css != "" {
		output = cat(output, S("/* CSS Variables */"+css))
	}
	return output
}

// cCSSVariablesRoot is build_root_css().
func cCSSVariablesRoot(vars V) string {
	css := ":root{"
	for i, name := range vars.A.Keys {
		name = cTrim(name)
		if !strings.HasPrefix(name, "--") || len(name) == 2 || !cAllBytes(name[2:], func(c byte) bool { return cAlnum(c) || c == '-' || c == '_' }) {
			continue
		}
		value := strings.NewReplacer(";", "", "{", "", "}", "").Replace(cTrim(vars.A.Vals[i].String()))
		if value == "" {
			continue
		}
		css += name + ":" + value + ";"
	}
	return css + "}"
}

func cAlnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func cAllBytes(s string, ok func(byte) bool) bool {
	for i := 0; i < len(s); i++ {
		if !ok(s[i]) {
			return false
		}
	}
	return true
}

// cCSSVariablesTokenValue is get_token_value(): "" for none.
func cCSSVariablesTokenValue(token V) string {
	setting := cCoalesce(token.Get("setting"), S(""))
	fallback := cCoalesce(token.Get("fallback"), S(""))
	typ := cCoalesce(token.Get("type"), S("text")).String()
	var value V
	if Truthy(setting) {
		def := oceanwpGetCustomizerDefault(setting.String(), fallback, cCSSVariablesCompat)
		value = cCSSVariablesModValue(setting.String(), def)
	} else {
		old := cCoalesce(token.Get("old"), fallback)
		value = cCoalesce(token.Get("new"), old)
		if oceanwpIsExistingInstallation(cCSSVariablesCompat) {
			value = old
		}
	}
	if value.Is("") || value.K == Null {
		return ""
	}
	s := value.String()
	if typ == "size" {
		s = cCSSVariablesAddUnit(s, token)
	}
	return cCSSVariablesSanitize(s, typ)
}

// cCSSVariablesModValue is get_theme_mod_value(): a mod, or a key of an
// array mod named "mod[key]".
func cCSSVariablesModValue(setting string, def V) V {
	if !strings.Contains(setting, "[") {
		return mod(setting, def)
	}
	// /^([^\[]+)\[([^\]]+)\]$/
	open := strings.IndexByte(setting, '[')
	name, key := setting[:open], setting[open+1:]
	if name == "" || !strings.HasSuffix(key, "]") {
		return def
	}
	key = key[:len(key)-1]
	if key == "" || strings.ContainsAny(key, "[]") {
		return def
	}
	if name == "0" || key == "0" {
		// empty() of the match.
		return def
	}
	m := mod(name, NewArray())
	v := m.Get(key)
	if !m.IsArray() || !m.Exists(key) || v.Is("") || v.K == Null {
		return def
	}
	return v
}

// cCSSVariablesKeyword is a value that never takes a unit.
func cCSSVariablesKeyword(s string) bool {
	switch s {
	case "inherit", "initial", "unset", "revert", "auto":
		return true
	}
	return false
}

// cCSSVariablesAddUnit is maybe_add_unit().
func cCSSVariablesAddUnit(value string, token V) string {
	value = cTrim(value)
	if value == "" || cCSSVariablesKeyword(value) {
		return value
	}
	low := strings.ToLower(value)
	for _, u := range []string{"px", "em", "rem", "%", "vw", "vh", "pt", "ch", "ex", "clamp(", "calc(", "min(", "max("} {
		if strings.Contains(low, u) {
			return value
		}
	}
	unit := cCoalesce(token.Get("unit"), S(""))
	if Truthy(token.Get("unit_setting")) {
		unitSetting := token.Get("unit_setting").String()
		fallback := cCoalesce(token.Get("unit_fallback"), unit)
		unit = cCSSVariablesModValue(unitSetting, oceanwpGetCustomizerDefault(unitSetting, fallback, cCSSVariablesCompat))
	}
	if unit.Is("") || unit.K == Null {
		return value
	}
	u := cCSSVariablesSanitize(unit.String(), "unit")
	if u == "" {
		return value
	}
	return value + u
}

// cCSSVariablesSanitize is sanitize_token_value().
func cCSSVariablesSanitize(value, typ string) string {
	value = cTrim(value)
	if value == "" {
		return ""
	}
	in := func(list ...string) string {
		for _, x := range list {
			if x == value {
				return value
			}
		}
		return ""
	}
	switch typ {
	case "color":
		if cIsCSSColor(value) {
			return value
		}
		return ""
	case "raw":
		if cAllBytes(value, func(c byte) bool { return cAlnum(c) || strings.IndexByte("#(),.%-_", c) >= 0 || cIsSpace(c) }) {
			return value
		}
		return ""
	case "size":
		if cCSSVariablesKeyword(value) {
			return value
		}
		if cAllBytes(value, func(c byte) bool { return cAlnum(c) || strings.IndexByte(".-+%(),/", c) >= 0 || cIsSpace(c) }) {
			return value
		}
		return ""
	case "number":
		if S(value).IsNumeric() {
			return value
		}
		return ""
	case "unit":
		return in("px", "em", "rem", "%", "vw", "vh", "pt", "ch", "ex")
	case "font-weight":
		return in("normal", "bold", "bolder", "lighter", "100", "200", "300", "400", "500", "600", "700", "800", "900")
	case "text-transform":
		return in("none", "capitalize", "uppercase", "lowercase")
	case "text-decoration":
		return in("none", "underline", "overline", "line-through")
	case "keyword":
		return cSanitizeKey(value)
	}
	return cSanitizeTextField(value)
}

// cToken is one entry of the token map: its keys in PHP's order, empty ones left out.
type cToken struct {
	Var, Setting, UnitSetting, Old, New, Type, Unit, UnitFallback, Media string
	Fallback                                                             V
	internal                                                             bool
}

func (t cToken) value() V {
	a := Map("var", t.Var)
	if t.internal {
		a.Set("setting", S(""))
		a.Set("old", S(t.Old))
		a.Set("new", S(t.New))
	} else {
		a.Set("setting", S(t.Setting))
		if t.UnitSetting != "" {
			a.Set("unit_setting", S(t.UnitSetting))
		}
		a.Set("fallback", t.Fallback)
		if t.UnitFallback != "" {
			a.Set("unit_fallback", S(t.UnitFallback))
		}
	}
	for _, kv := range [][2]string{{"type", t.Type}, {"unit", t.Unit}, {"media", t.Media}} {
		if kv[1] != "" {
			a.Set(kv[0], S(kv[1]))
		}
	}
	return a
}

// cCSSVariablesTokenMap is get_token_map(), through its filter.
func cCSSVariablesTokenMap() V {
	color := func(v, setting, fallback string) cToken {
		return cToken{Var: v, Setting: setting, Fallback: S(fallback), Type: "color"}
	}
	size := func(v, setting, fallback, unit, media string) cToken {
		return cToken{Var: v, Setting: setting, Fallback: S(fallback), Type: "size", Unit: unit, Media: media}
	}
	sized := func(v, setting, unitSetting string, fallback V, media string) cToken {
		return cToken{Var: v, Setting: setting, UnitSetting: unitSetting, Fallback: fallback, UnitFallback: "px", Type: "size", Media: media}
	}
	internal := func(v, old, new, typ, unit string) cToken {
		return cToken{Var: v, Old: old, New: new, Type: typ, Unit: unit, internal: true}
	}
	tokens := []cToken{
		color("--owp-primary-color", "ocean_primary_color", "#13aff0"),
		color("--owp-primary-color-hover", "ocean_hover_primary_color", "#0b7cac"),
		color("--owp-link-color", "ocean_links_color", "#333333"),
		color("--owp-link-color-hover", "ocean_links_color_hover", "#13aff0"),
		color("--owp-button-bg-color", "ocean_theme_button_bg", "#13aff0"),
		color("--owp-button-bg-color-hover", "ocean_theme_button_hover_bg", "#0b7cac"),
		color("--owp-button-text-color", "ocean_theme_button_color", "#ffffff"),
		color("--owp-button-text-color-hover", "ocean_theme_button_hover_color", "#ffffff"),
		size("--owp-button-padding-top", "ocean_theme_button_top_padding", "14", "px", ""),
		size("--owp-button-padding-right", "ocean_theme_button_right_padding", "20", "px", ""),
		size("--owp-button-padding-bottom", "ocean_theme_button_bottom_padding", "14", "px", ""),
		size("--owp-button-padding-left", "ocean_theme_button_left_padding", "20", "px", ""),
		sized("--owp-button-font-size", "button_typography[font-size]", "button_typography[font-size-unit]", S("12"), ""),
		{Var: "--owp-button-font-weight", Setting: "button_typography[font-weight]", Fallback: S("600"), Type: "font-weight"},
		{Var: "--owp-button-letter-spacing", Setting: "button_typography[letter-spacing]", UnitSetting: "button_typography[letter-spacing-unit]", Fallback: S("0.1"), UnitFallback: "em", Type: "size"},
		{Var: "--owp-button-line-height", Setting: "button_typography[line-height]", Fallback: S("1"), Type: "number"},
		{Var: "--owp-button-text-transform", Setting: "button_typography[text-transform]", Fallback: S("uppercase"), Type: "text-transform"},
		sized("--owp-button-font-size", "button_tablet_typography[font-size]", "button_typography[font-size-unit]", S(""), "tablet"),
		sized("--owp-button-font-size", "button_mobile_typography[font-size]", "button_typography[font-size-unit]", S(""), "mobile"),
		color("--owp-input-text-color", "ocean_input_color", "#333333"),
		color("--owp-input-border-color", "ocean_input_border_color", "#dddddd"),
		color("--owp-input-border-color-focus", "ocean_input_border_color_focus", "#bbbbbb"),
		internal("--owp-input-font-size", "14", "16", "size", "px"),
		internal("--owp-input-line-height", "1.8", "1.6", "number", ""),
		color("--owp-widget-link-color", "ocean_widget_link_color", ""),
		color("--owp-widget-link-color-hover", "ocean_widget_link_color_hover", ""),
		{Var: "--owp-widget-link-text-decoration", Setting: "ocean_widget_link_text_decoration", Fallback: S("none"), Type: "text-decoration"},
		{Var: "--owp-widget-link-text-decoration-hover", Setting: "ocean_widget_link_text_decoration_hover", Fallback: S("none"), Type: "text-decoration"},
		internal("--owp-widget-link-underline-offset", "auto", "0.2em", "size", ""),
		internal("--owp-focus-outline-width", "2", "2", "size", "px"),
		internal("--owp-focus-outline-offset", "2", "2", "size", "px"),
		internal("--owp-focus-outline-color", "currentColor", "currentColor", "color", ""),
		internal("--owp-button-focus-outline-color", "var(--owp-button-bg-color-hover, var(--owp-button-bg-color, var(--owp-primary-color, currentColor)))", "var(--owp-button-bg-color-hover, var(--owp-button-bg-color, var(--owp-primary-color, currentColor)))", "raw", ""),
		color("--owp-search-form-label-color", "ocean_custom_header_search_form_label_color", "#000000"),
		sized("--owp-search-form-label-font-size", "ocean_custom_header_search_form_label_size", "ocean_custom_header_search_form_label_size_unit", S("inherit"), ""),
		sized("--owp-search-form-label-font-size", "ocean_custom_header_search_form_label_size_tablet", "ocean_custom_header_search_form_label_size_unit", S("inherit"), "tablet"),
		sized("--owp-search-form-label-font-size", "ocean_custom_header_search_form_label_size_mobile", "ocean_custom_header_search_form_label_size_unit", S("inherit"), "mobile"),
		color("--owp-comment-form-label-color", "ocean_comment_form_label_color", "#000000"),
		color("--owp-comment-form-label-required-mark-color", "ocean_comment_form_label_required_mark_color", "#000000"),
		sized("--owp-comment-form-label-font-size", "ocean_comment_form_label_size", "ocean_comment_form_label_size_unit", S("inherit"), ""),
		sized("--owp-comment-form-label-font-size", "ocean_comment_form_label_size", "ocean_comment_form_label_size_unit", S("inherit"), "tablet"),
		sized("--owp-comment-form-label-font-size", "ocean_comment_form_label_size_mobile", "ocean_comment_form_label_size_unit", S("inherit"), "mobile"),
		color("--owp-social-external-mark-color", "ocean_header_social_external_icon_color", "#ffffff"),
		color("--owp-social-external-mark-bg", "ocean_header_social_external_icon_background_color", "#000000"),
		size("--owp-social-external-mark-size", "ocean_header_social_external_icon_size", "0.72", "em", ""),
		size("--owp-social-external-mark-size", "ocean_header_social_external_icon_size_tablet", "", "em", "tablet"),
		size("--owp-social-external-mark-size", "ocean_header_social_external_icon_size_mobile", "", "em", "mobile"),
		size("--owp-social-external-mark-offset-x", "ocean_header_social_external_icon_x_offset", "-0.15", "em", ""),
		size("--owp-social-external-mark-offset-y", "ocean_header_social_external_icon_y_offset", "-0.25", "em", ""),
		color("--owp-header-media-button-bg-color", "ocean_header_video_button_background_color", "rgba(0, 0, 0, 0.5)"),
		color("--owp-header-media-button-bg-color-hover", "ocean_header_video_button_background_color_hover", "rgba(0, 0, 0, 0.75)"),
		color("--owp-header-media-button-bg-color-focus", "ocean_header_video_button_background_color_focus", "rgba(0, 0, 0, 0.75)"),
		color("--owp-header-media-button-icon-color", "ocean_header_video_button_icon_color", "rgba(255, 255, 255, 0.8)"),
		color("--owp-header-media-button-icon-color-hover", "ocean_header_video_button_icon_color_hover", "#ffffff"),
		color("--owp-header-media-button-icon-color-focus", "ocean_header_video_button_icon_color_focus", "#ffffff"),
		color("--owp-header-media-button-border-color", "ocean_header_video_button_border_color", "rgba(255, 255, 255, 0.6)"),
		color("--owp-header-media-button-border-color-hover", "ocean_header_video_button_border_color_hover", "rgba(255, 255, 255, 0.9)"),
		color("--owp-header-media-button-border-color-focus", "ocean_header_video_button_border_color_focus", "rgba(255, 255, 255, 0.9)"),
		color("--owp-header-media-overlay-color", "ocean_header_image_overlay_color", "rgba(0, 0, 0, 0.3)"),
		sized("--owp-header-media-height", "ocean_accessible_header_media_height", "ocean_accessible_header_media_height_unit", I(600), ""),
		sized("--owp-header-media-height", "ocean_accessible_header_media_height_tablet", "ocean_accessible_header_media_height_unit", S("inherit"), "tablet"),
		sized("--owp-header-media-height", "ocean_accessible_header_media_height_mobile", "ocean_accessible_header_media_height_unit", S("inherit"), "mobile"),
		{Var: "--owp-header-media-image-position", Setting: "ocean_header_image_position", Fallback: S("initial")},
		{Var: "--owp-header-media-image-size", Setting: "ocean_header_image_size", Fallback: S("initial")},
		color("--owp-topbar-social-external-mark-color", "ocean_top_bar_social_external_icon_color", "#ffffff"),
		color("--owp-topbar-social-external-mark-bg", "ocean_top_bar_social_external_icon_background_color", "#000000"),
		size("--owp-topbar-social-external-mark-size", "ocean_top_bar_social_external_icon_size", "0.72", "em", ""),
		size("--owp-topbar-social-external-mark-size", "ocean_top_bar_social_external_icon_size_tablet", "", "em", "tablet"),
		size("--owp-topbar-social-external-mark-size", "ocean_top_bar_social_external_icon_size_mobile", "", "em", "mobile"),
		size("--owp-topbar-social-external-mark-offset-x", "ocean_top_bar_social_external_icon_x_offset", "-0.15", "em", ""),
		size("--owp-topbar-social-external-mark-offset-y", "ocean_top_bar_social_external_icon_y_offset", "-0.25", "em", ""),
	}
	out := NewArray()
	for _, t := range tokens {
		out.Push(t.value())
	}
	return applyFilters("oceanwp_css_variables_token_map", out)
}
