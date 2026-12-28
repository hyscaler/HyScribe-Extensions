// SPDX-License-Identifier: AGPL-3.0-or-later

package hes

import (
	"regexp"
	"strings"
)

// Hestia's inline styles on hestia_style: colours, buttons, fonts, font
// sizes and the social links of menus.

// colorsCSS is Hestia_Colors::colors_inline_style().
func colorsCSS() string {
	css := ""
	accent := themeMod("accent_color", applyFilters("hestia_accent_color_default", S("#e91e63"))).String()
	gradient := themeMod("hestia_header_gradient_color", applyFilters("hestia_header_gradient_default", S("#a81d84"))).String()
	if accent != "" && accent != "0" {
		a := EscHTML(accent)
		p := accentCSS
		shadow := func(o ...string) []string {
			out := make([]string, len(o))
			for i, x := range o {
				out[i] = hexRGBA(accent, x)
			}
			return out
		}
		s1 := shadow("0.14", "0.2", "0.12")
		s2 := shadow("0.42", "0.2")
		parts := []string{p[0], a, p[1], a, p[2], a, p[3], a, p[4], a, p[5], a, p[6],
			s1[0], p[7], s1[1], p[8], s1[2], p[9], s1[0], p[10], s1[1], p[11], s1[2], p[12], a, p[13],
			s2[0], p[14], s2[1], p[15], s2[0], p[16], s2[1], p[17],
			a, p[18], a, p[19], a, p[20], a, p[21], a, p[22], a, p[23], a, p[24]}
		css += strings.Join(parts, "")
	}
	if gradient != "" && gradient != "0" {
		angle := "45deg"
		if is("is_rtl") {
			angle = "-45deg"
		}
		g := gradientCSS
		css += g[0] + angle + g[1] + hexRGBA(gradient, "1") + g[2] + gradientColor(gradient, none) + g[3] + gradient + g[4] + gradient + g[5]
	}
	background := "#" + themeMod("background_color", S("E5E5E5")).String()
	css += backgroundCSS[0] + background + backgroundCSS[1] + background + backgroundCSS[2]
	return css
}

// buttonsPaddingCSS is Hestia_Buttons::buttons_padding_inline_style().
func buttonsPaddingCSS() string {
	def := `{"desktop":"{\"desktop_vertical\":15,\"desktop_horizontal\":33}"}`
	value := themeMod("hestia_button_padding_dimensions", applyFilters("hestia_button_padding_dimensions_default", S(def)))
	decoded, _ := DecodeJSON(value.String())
	desktop, _ := DecodeJSON(decoded.Get("desktop").String())
	horizontal, vertical := S(""), S("")
	if desktop.Isset("desktop_horizontal") {
		horizontal = desktop.Get("desktop_horizontal")
	}
	if desktop.Isset("desktop_vertical") {
		vertical = desktop.Get("desktop_vertical")
	}
	css := strings.Join(paddingRadiusHover, ", ") + ", " + strings.Join(paddingRadius, ", ") + "{"
	if Truthy(vertical) {
		css += " padding-top:" + vertical.String() + "px; "
		css += " padding-bottom:" + vertical.String() + "px; "
	}
	if Truthy(horizontal) {
		css += " padding-left:" + horizontal.String() + "px; "
		css += " padding-right:" + horizontal.String() + "px; "
	}
	return css + "}"
}

// buttonsRadiusCSS is Hestia_Buttons::buttons_radius_inline_style().
func buttonsRadiusCSS() string {
	radius := themeMod("hestia_buttons_border_radius", applyFilters("hestia_buttons_border_radius_default", I(3))).String()
	selectors := strings.Join(paddingRadiusHover, ", ") + ", " + strings.Join(radiusHover, ", ") + ", " + strings.Join(paddingRadius, ", ")
	return ":root {--hestia-button-border-radius:" + radius + "px;}" + selectors + "{" + "border-radius:" + radius + "px;" + "}"
}

func headingsFont() V {
	return themeMod("hestia_headings_font", applyFilters("hestia_headings_default", B(false)))
}

func bodyFont() V {
	return themeMod("hestia_body_font", applyFilters("hestia_body_font_default", B(false)))
}

// fontsCSS is Hestia_Public_Typography::fonts_inline_style() without WooCommerce.
func fontsCSS() string {
	css := ""
	if f := headingsFont(); Truthy(f) {
		css += headingsFontCSS[0] + EscHTML(f.String()) + headingsFontCSS[1]
	}
	if f := bodyFont(); Truthy(f) {
		css += bodyFontCSS[0] + EscHTML(f.String()) + bodyFontCSS[1]
	}
	return css
}

// sizeStyle is one of the get_*_style() methods: for a size offset and a device, the sizes of each rule.
type sizeStyle struct {
	rules [][2]string
	sizes func(value int64, device string) []int64
	// keep says which size each rule tests for empty (get_fp_titles_style tests h2 for h3).
	keep []int
}

// over is the sizes' ( base + (int) offset ) > floor ? ... : floor.
func over(base, offset, floor int64) int64 {
	if base+offset > floor {
		return base + offset
	}
	return floor
}

// part is (int) ( $value / $n ).
func part(value, n int64) int64 { return value / n }

var sizeStyles = []struct {
	mod   string
	style sizeStyle
}{
	{"hestia_header_titles_fs", sizeStyle{rules: headerTitlesCSS, sizes: func(v int64, d string) []int64 {
		if d == "desktop" {
			return []int64{over(42, v, 0)}
		}
		return []int64{over(26, v, 0)}
	}}},
	{"hestia_post_page_headings_fs", sizeStyle{rules: postHeadingsCSS, sizes: func(v int64, d string) []int64 {
		base := []int64{42, 37, 32, 27, 23, 18}
		if d != "desktop" {
			base = []int64{30, 28, 24, 22, 20, 18}
		}
		out := make([]int64, len(base))
		for i, b := range base {
			out[i] = over(b, v, 0)
		}
		return out
	}}},
	{"hestia_post_page_content_fs", sizeStyle{rules: postContentCSS, sizes: func(v int64, d string) []int64 {
		if d == "desktop" {
			return []int64{over(18, v, 0)}
		}
		return []int64{over(16, v, 0)}
	}}},
	{"hestia_big_title_fs", sizeStyle{rules: bigTitleCSS, sizes: func(v int64, d string) []int64 {
		if d == "desktop" {
			return []int64{over(67, v, 0), over(18, part(v, 8), 0), over(14, part(v, 12), 0)}
		}
		return []int64{over(36, part(v, 4), 0), over(18, part(v, 4), 0), over(14, part(v, 6), 0)}
	}}},
	{"hestia_section_primary_headings_fs", sizeStyle{rules: fpTitlesCSS, keep: []int{0, 1, 2, 3, 4, 4, 6}, sizes: func(v int64, d string) []int64 {
		first := over(37, v, 18)
		if d != "desktop" {
			first = over(24, v, 18)
		}
		t := part(v, 3)
		return []int64{first, over(18, t, 14), over(23, t, 0), over(42, t, 0), over(37, t, 0), over(32, t, 0), over(27, t, 0)}
	}}},
	{"hestia_section_secondary_headings_fs", sizeStyle{rules: fpSubtitlesCSS, sizes: func(v int64, _ string) []int64 {
		return []int64{over(18, part(v, 3), 12)}
	}}},
	{"hestia_section_content_fs", sizeStyle{rules: fpContentCSS, sizes: func(v int64, _ string) []int64 {
		t := part(v, 3)
		return []int64{over(14, t, 12), over(12, t, 12)}
	}}},
}

func (s sizeStyle) css(value int64, device string) string {
	if device != "desktop" && device != "tablet" && device != "mobile" {
		return ""
	}
	sizes := s.sizes(value, device)
	css := ""
	for i, r := range s.rules {
		k := i
		if s.keep != nil {
			k = s.keep[i]
		}
		if sizes[k] != 0 {
			css += r[0] + itoa(sizes[i]) + r[1]
		}
	}
	switch device {
	case "desktop":
		css = "@media (min-width: 769px){" + css + "}"
	case "tablet":
		css = "@media (max-width: 768px){" + css + "}"
	case "mobile":
		css = "@media (max-width: 480px){" + css + "}"
	}
	return css
}

// typographyCSS is Hestia_Public_Typography::typography_inline_style().
func typographyCSS() string {
	css := ""
	for _, s := range sizeStyles {
		value := themeMod(s.mod, none)
		if s.mod == "hestia_header_titles_fs" {
			value = themeMod(s.mod, applyFilters("hestia_header_titles_fs_default", I(0)))
		}
		if !Truthy(value) && !value.IsNumeric() {
			continue
		}
		if decoded, ok := DecodeJSON(value.String()); value.K == Str && ok && decoded.K == Arr {
			for i, k := range keysOf(decoded) {
				css += s.style.css(intval(decoded.A.Vals[i]), k)
			}
			continue
		}
		css += s.style.css(intval(value), "desktop")
	}
	return css
}

// socialMenusCSS is Hestia_Compatibility_Style's social menu styles, the
// only ones of it that apply with no plugin.
func socialMenusCSS() string {
	css := ""
	locations := get("get_nav_menu_locations")
	for _, m := range socialMenuCSS {
		if !locations.Exists(m[0]) {
			continue
		}
		for _, item := range get("wp_get_nav_menu_items", locations.Get(m[0])).Values() {
			if socialLink.MatchString(item.Get("url").String()) {
				loadFA()
				css += m[1]
				break
			}
		}
	}
	return css
}

// googleFontURL is the stylesheet Hestia_Inline_Style_Manager::enqueue_google_font() queues, "" for none.
func googleFontURL(font string) (string, string) {
	if !InArray(font, applyFilters("hestia_google_fonts_array", List(strings.Split(googleFontNames, "\n")...))) {
		return "", ""
	}
	handle := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(font)), " ", "-")
	font = strings.TrimSpace(font)
	subsets := ""
	if got := themeMod("hestia_font_subsets", List("latin")); Truthy(got) {
		var list []string
		for _, s := range got.Values() {
			list = append(list, s.String())
		}
		subsets = strings.Join(list, ",")
	}
	if weights := applyFilters("hestia_font_weights", List("300", "400", "500", "700")); Truthy(weights) {
		var list []string
		for _, s := range weights.Values() {
			list = append(list, s.String())
		}
		font += ":" + strings.Join(list, ",")
	}
	pairs := [][2]string{{"family", urlencode(font)}}
	if subsets != "" {
		pairs = append(pairs, [2]string{"subset", urlencode(subsets)})
	}
	return "hestia-google-font-" + handle, addQueryArg(pairs, "//fonts.googleapis.com/css")
}

// urlencode is PHP's urlencode().
func urlencode(s string) string {
	return strings.NewReplacer("%20", "+", "~", "%7E").Replace(rawurlencode(s))
}

// socialLink is maybe_should_load_menu_social_fa()'s pattern, whose
// parentheses PHP takes as its delimiters.
var socialLink = regexp.MustCompile(`facebook|twitter|pinterest|google|linkedin|dribbble|github|youtube|instagram|reddit|tumblr|behance|snapchat|deviantart|vimeo|x`)
