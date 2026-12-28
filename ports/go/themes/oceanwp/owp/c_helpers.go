// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import "strings"

// The CSS helpers of inc/helpers.php and inc/customizer/customizer-defaults.php.

// oceanwpPageHeaderOverlay prints the background image page header's overlay.
func oceanwpPageHeaderOverlay() {
	if oceanwpPageHeaderStyle() != "background-image" {
		return
	}
	out := applyFilters("ocean_page_header_overlay", S(`<span class="background-image-page-header-overlay"></span>`))
	w(ctx("wp_kses_post", out).String())
}

// oceanwpPageHeaderOverlayCSS answers null when the page header has no
// background image, as PHP's bare return does, which empties the CSS so far.
func oceanwpPageHeaderOverlayCSS(output V) V {
	if oceanwpPageHeaderStyle() != "background-image" {
		return none
	}
	opacity := mod("ocean_page_header_bg_image_overlay_opacity", "0.5")
	overlayColor := mod("ocean_page_header_bg_image_overlay_color", "#000000")
	if Loose(B(true), mod("ocean_blog_single_featured_image_title", false)) && is("is_singular", S("post")) {
		opacity = mod("ocean_blog_single_title_bg_image_overlay_opacity", "0.5")
		overlayColor = mod("ocean_blog_single_title_bg_image_overlay_color", "#000000")
	}
	opacity = applyFilters("ocean_post_title_bg_overlay", cElvis(opacity, S("0.5")))
	overlayColor = applyFilters("ocean_post_title_bg_overlay_color", cElvis(overlayColor, S("#000000")))
	css := ""
	if !Empty(opacity) && !Loose(S("0.5"), opacity) {
		css += "opacity:" + opacity.String() + ";"
	}
	if !Empty(overlayColor) && !Loose(S("#000000"), overlayColor) {
		css += "background-color:" + overlayColor.String() + ";"
	}
	if css != "" {
		output = cat(output, S(".background-image-page-header-overlay{"+css+"}"))
	}
	return output
}

// oceanwpPageHeaderCSS is the page header's background.
func oceanwpPageHeaderCSS(output V) V {
	if !oceanwpHasPageHeader() {
		return output
	}
	css := ""
	bgColor := applyFilters("ocean_post_title_background_color", cElvis(mod("ocean_page_header_background", "#f5f5f5"), S("#f5f5f5")))
	if !Empty(bgColor) && !Loose(S("#f5f5f5"), bgColor) {
		css += "background-color: " + bgColor.String() + ";"
	}
	if oceanwpPageHeaderStyle() == "background-image" {
		single := Loose(B(true), mod("ocean_blog_single_featured_image_title", false)) && is("is_singular", S("post"))
		bgImg := mod("ocean_page_header_bg_image", false)
		bgImgSize := applyFilters("ocean_page_header_background_image_size", S("full"))
		if single && is("has_post_thumbnail") {
			bgImg = get("get_the_post_thumbnail_url")
		}
		bgImg = applyFilters("ocean_page_header_background_image", bgImg)
		src, found := none, false
		if bgImg.IsNumeric() {
			src, found = get("wp_get_attachment_image_src", bgImg, bgImgSize), true
		} else if id := get("attachment_url_to_postid", bgImg); Truthy(id) {
			src, found = get("wp_get_attachment_image_src", id, bgImgSize), true
		}
		if found {
			bgImg = cIf(src.IsArray(), src.Get("0"), none)
		} else {
			bgImg = cIf(Truthy(bgImg), bgImg, none)
		}
		position := mod("ocean_page_header_bg_image_position", "top center")
		attachment := mod("ocean_page_header_bg_image_attachment", "initial")
		repeat := mod("ocean_page_header_bg_image_repeat", "no-repeat")
		size := mod("ocean_page_header_bg_image_size", "cover")
		if single {
			position = mod("ocean_blog_single_title_bg_image_position", "top center")
			attachment = mod("ocean_blog_single_title_bg_image_attachment", "initial")
			repeat = mod("ocean_blog_single_title_bg_image_repeat", "no-repeat")
			size = mod("ocean_blog_single_title_bg_image_size", "cover")
		}
		position = applyFilters("ocean_post_title_bg_image_position", cElvis(position, S("top center")))
		attachment = applyFilters("ocean_post_title_bg_image_attachment", cElvis(attachment, S("initial")))
		repeat = applyFilters("ocean_post_title_bg_image_repeat", cElvis(repeat, S("no-repeat")))
		size = applyFilters("ocean_post_title_bg_image_size", cElvis(size, S("cover")))
		if Truthy(bgImg) {
			css += "background-image: url( " + bgImg.String() + " ) !important;"
			if !Empty(position) && !Loose(S("top center"), position) && !Loose(S("initial"), position) {
				css += "background-position:" + position.String() + ";"
			}
			if !Empty(attachment) && !Loose(S("initial"), attachment) {
				css += "background-attachment:" + attachment.String() + ";"
			}
			if !Empty(repeat) && !Loose(S("no-repeat"), repeat) && !Loose(S("initial"), repeat) {
				css += "background-repeat:" + repeat.String() + ";"
			}
			if !Empty(size) && !Loose(S("cover"), size) && !Loose(S("initial"), size) {
				css += "background-size:" + size.String() + ";"
			}
		}
		height := mod("ocean_page_header_bg_image_height", "400")
		if single {
			height = mod("ocean_blog_single_title_bg_image_height", "400")
		}
		height = applyFilters("ocean_post_title_height", cElvis(height, S("400")))
		if !Empty(height) && !Loose(S("400"), height) {
			css += "height:" + height.String() + "px;"
		}
	}
	if css != "" {
		output = cat(output, S(".page-header { "+css+" }"))
	}
	return output
}

// oceanwpSpacingCSS is the shorthand of four padding or margin values.
func oceanwpSpacingCSS(top, right, bottom, left V) string {
	side := func(v V, unit string) (string, int64) {
		if v.K == Null || v.Is("") {
			return "0" + unit, 0
		}
		n := v.Int()
		return itoa(n) + unit, n
	}
	t, tn := side(top, "px ")
	r, rn := side(right, "px ")
	b, bn := side(bottom, "px ")
	l, ln := side(left, "px")
	if tn == rn && rn == bn && bn == ln {
		return l
	}
	return t + r + b + l
}

// oceanwpMinifyCSS answers null for no CSS, as PHP does.
func oceanwpMinifyCSS(css V) V {
	if !Truthy(css) {
		return none
	}
	return S(cMinify(css.String()))
}

// cMinify is oceanwp_minify_css()'s regular expressions, in their order.
func cMinify(s string) string {
	// /\s+/ => ' '
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if cIsSpace(s[i]) {
			for i+1 < len(s) && cIsSpace(s[i+1]) {
				i++
			}
			b.WriteByte(' ')
			continue
		}
		b.WriteByte(s[i])
	}
	s = b.String()
	// /;(?=\s*})/ => ''
	b.Reset()
	for i := 0; i < len(s); i++ {
		if s[i] == ';' && (i+1 < len(s) && s[i+1] == '}' || i+2 < len(s) && s[i+1] == ' ' && s[i+2] == '}') {
			continue
		}
		b.WriteByte(s[i])
	}
	s = b.String()
	// /(,|:|;|\{|}|\*\/|>) / => '$1'
	b.Reset()
	for i := 0; i < len(s); i++ {
		if strings.HasPrefix(s[i:], "*/ ") {
			b.WriteString("*/")
			i += 2
			continue
		}
		b.WriteByte(s[i])
		if strings.IndexByte(",:;{}>", s[i]) >= 0 && i+1 < len(s) && s[i+1] == ' ' {
			i++
		}
	}
	s = b.String()
	// / (,|;|\{|})/ => '$1'
	b.Reset()
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' && i+1 < len(s) && strings.IndexByte(",;{}", s[i+1]) >= 0 {
			continue
		}
		b.WriteByte(s[i])
	}
	s = b.String()
	// /(:| )0\.([0-9]+)(%|em|ex|px|in|cm|mm|pt|pc)/i => '${1}.${2}${3}'
	b.Reset()
	for i := 0; i < len(s); i++ {
		b.WriteByte(s[i])
		if s[i] != ':' && s[i] != ' ' || !strings.HasPrefix(s[i+1:], "0.") {
			continue
		}
		j := i + 3
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if u := cUnitLen(s[j:]); j > i+3 && u > 0 {
			b.WriteString(s[i+2 : j+u])
			i = j + u - 1
		}
	}
	s = b.String()
	// /(:| )(\.?)0(%|em|ex|px|in|cm|mm|pt|pc)/i => '${1}0'
	b.Reset()
	for i := 0; i < len(s); i++ {
		b.WriteByte(s[i])
		if s[i] != ':' && s[i] != ' ' {
			continue
		}
		j := i + 1
		if j < len(s) && s[j] == '.' {
			j++
		}
		if j < len(s) && s[j] == '0' {
			if u := cUnitLen(s[j+1:]); u > 0 {
				b.WriteByte('0')
				i = j + u
			}
		}
	}
	return cTrim(b.String())
}

// cUnitLen is the length of the CSS unit at the start of s, any case, or 0.
func cUnitLen(s string) int {
	if strings.HasPrefix(s, "%") {
		return 1
	}
	if len(s) < 2 {
		return 0
	}
	switch strings.ToLower(s[:2]) {
	case "em", "ex", "px", "in", "cm", "mm", "pt", "pc":
		return 2
	}
	return 0
}

// oceanwpIsExistingInstallation is whether OceanWP was first installed
// before version, or at an unknown one.
func oceanwpIsExistingInstallation(version string) bool {
	installed := getOption("oceanwp_theme_installed_version", B(false))
	if Empty(installed) || installed.K != Str {
		return true
	}
	return versionCompare(installed.S, version) < 0
}

// oceanwpSidebarBlockLinkColors is whether sidebar blocks keep their own link colours.
func oceanwpSidebarBlockLinkColors() bool {
	keep := !oceanwpIsExistingInstallation("4.3.0")
	if !keep {
		for _, setting := range []string{"ocean_widget_link_color", "ocean_widget_link_color_hover", "ocean_widget_link_text_decoration", "ocean_widget_link_text_decoration_hover"} {
			if mods().Get(setting).K != Null {
				keep = true
				break
			}
		}
	}
	return Truthy(applyFilters("ocean_sidebar_block_link_colors", B(keep)))
}

// oceanAccessibilityGetDefaultValue is true on installs from 4.2.0.
func oceanAccessibilityGetDefaultValue() bool {
	return Truthy(applyFilters("ocean_accessibility_get_default_value", B(!oceanwpIsExistingInstallation("4.2.0"))))
}

// oceanAccessibilityGetHeaderMediaDefaultValue is the default of the
// accessible header media, on when the header has a video or an image.
func oceanAccessibilityGetHeaderMediaDefaultValue() bool {
	def := oceanAccessibilityGetDefaultValue() && (is("has_header_video") || is("has_header_image"))
	return Truthy(applyFilters("ocean_accessibility_get_header_media_default_value", B(def)))
}

// oceanwpIsAccessibilityFeatureEnabled is oceanwp_is_accessibility_feature_enabled( $theme_mod, $default ):
// def null for no default.
func oceanwpIsAccessibilityFeatureEnabled(themeMod string, def V) bool {
	if def.K == Null {
		def = B(oceanAccessibilityGetDefaultValue())
	}
	if themeMod != "ocean_accessibility_mode" {
		if !Truthy(mod("ocean_accessibility_mode", B(oceanAccessibilityGetDefaultValue()))) {
			return Truthy(applyFilters("oceanwp_is_accessibility_feature_enabled", B(false), S(themeMod), def))
		}
	}
	return Truthy(applyFilters("oceanwp_is_accessibility_feature_enabled", mod(themeMod, def), S(themeMod), def))
}

// oceanwpGetThemeModDefault is a setting's default for the site's first
// installed version (4.2.0 when version is not given).
func oceanwpGetThemeModDefault(settingID string, fallback V, version ...string) V {
	return oceanwpGetCustomizerDefault(settingID, fallback, version...)
}

// oceanwpGetCustomizerDefaultsMap are the settings whose default changed in 4.2.0.
func oceanwpGetCustomizerDefaultsMap() V {
	pair := func(old, new any) V { return Map("old", old, "new", new) }
	m := Map(
		"ocean_primary_color", pair("#13aff0", "#007a99"),
		"ocean_hover_primary_color", pair("#0b7cac", "#005f78"),
		"ocean_links_color", pair("#333333", "#333333"),
		"ocean_links_color_hover", pair("#13aff0", "#007a99"),
		"ocean_theme_button_bg", pair("#13aff0", "#007a99"),
		"ocean_theme_button_hover_bg", pair("#0b7cac", "#005f78"),
		"ocean_theme_button_color", pair("#ffffff", "#ffffff"),
		"ocean_theme_button_hover_color", pair("#ffffff", "#ffffff"),
		"ocean_theme_button_top_padding", pair("14", "14"),
		"ocean_theme_button_right_padding", pair("20", "20"),
		"ocean_theme_button_bottom_padding", pair("14", "14"),
		"ocean_theme_button_left_padding", pair("20", "20"),
		"button_typography[font-size]", pair("12", "14"),
		"button_typography[font-size-unit]", pair("px", "px"),
		"button_typography[font-weight]", pair("600", "600"),
		"button_typography[line-height]", pair("1", "1.2"),
		"button_typography[letter-spacing]", pair("0.1", "0.05"),
		"button_typography[letter-spacing-unit]", pair("em", "em"),
		"button_typography[text-transform]", pair("uppercase", "none"),
		"button_typography", pair(
			Map("font-size", "12", "font-size-unit", "px", "font-weight", "600", "line-height", "1", "letter-spacing", "0.1", "letter-spacing-unit", "em", "text-transform", "uppercase"),
			Map("font-size", "14", "font-size-unit", "px", "font-weight", "600", "line-height", "1.2", "letter-spacing", "0.05", "letter-spacing-unit", "em", "text-transform", "none"),
		),
		"ocean_input_color", pair("#333333", "#333333"),
		"ocean_input_border_color", pair("#dddddd", "#767676"),
		"ocean_input_border_color_focus", pair("#bbbbbb", "#333333"),
		"ocean_widget_link_color", pair("", "#007a99"),
		"ocean_widget_link_color_hover", pair("", "#005f78"),
		"ocean_widget_link_text_decoration", pair("none", "underline"),
		"ocean_widget_link_text_decoration_hover", pair("none", "none"),
	)
	return applyFilters("oceanwp_customizer_defaults_map", m)
}

// oceanwpGetCustomizerDefault is oceanwp_get_customizer_default( $setting_id, $fallback, $version ),
// version 4.2.0 when not given.
func oceanwpGetCustomizerDefault(settingID string, fallback V, version ...string) V {
	ver := "4.2.0"
	if len(version) > 0 {
		ver = version[0]
	}
	defaults := oceanwpGetCustomizerDefaultsMap()
	entry := defaults.Get(settingID)
	if !defaults.Exists(settingID) || !entry.IsArray() {
		return fallback
	}
	key := "new"
	if oceanwpIsExistingInstallation(ver) {
		key = "old"
	}
	if entry.Exists(key) {
		return entry.Get(key)
	}
	return fallback
}

// oceanInheritLegacyGoogleSettings is whether Google fonts are on by the
// setting before 4.0.1.
func oceanInheritLegacyGoogleSettings() bool {
	return Same(mod("ocean_disable_google_font", false), B(false))
}
