// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import "strings"

// inc/customizer/css-output/typography.php (OceanWP_Typography_CSS) and
// inc/customizer/webfonts.php. The controls come from c_fonts_gen.go.

// cTypo is a typography control: its selector and setting_args.
type cTypo struct {
	Selector string
	Args     []cTypoArg
}

// cTypoArg is one of setting_args: its key, the setting's id, and its
// attr default when set.
type cTypoArg struct {
	Key, ID string
	HasDef  bool
	Def     V
}

// cTypographySettings is process_settings(): the control's values by key.
func cTypographySettings(c cTypo) V {
	out := NewArray()
	for _, a := range c.Args {
		// Every control's setting is a key of a mod: name[property].
		parts := strings.Split(a.ID, "[")
		name := strings.TrimRight(parts[0], "[")
		property := strings.TrimRight(parts[1], "]")
		value := cCoalesce(mod(name, NewArray()).Get(property), S(""))
		if Empty(value) && a.HasDef {
			value = a.Def
		}
		out.Set(a.Key, value)
	}
	return out
}

// cTypographyHasUnit is preg_match( '/(px|em|rem|%|vw|vh|pt)$/', $value ).
func cTypographyHasUnit(s string) bool {
	s = strings.TrimSuffix(s, "\n")
	for _, u := range []string{"px", "em", "%", "vw", "vh", "pt"} {
		if strings.HasSuffix(s, u) {
			return true
		}
	}
	return false
}

// cTypographyValue is a property's value with its unit, as each of
// generate_css_string()'s three branches makes it.
func cTypographyValue(settings V, key string, value V) string {
	s := value.String()
	unit := settings.Get(key + "Unit")
	switch key {
	case "fontSize", "letterSpacing":
		if !cTypographyHasUnit(s) {
			if Truthy(unit) {
				s += unit.String()
			} else {
				s += "px"
			}
		}
	case "lineHeight":
		if !cTypographyHasUnit(s) && Truthy(unit) {
			s += unit.String()
		}
	}
	return s
}

// cTypographyCSSString is generate_css_string() for one control.
func cTypographyCSSString(selector string, settings V) string {
	css, tablet, mobile := "", "", ""
	for _, p := range [][2]string{
		{"font-family", "fontFamily"}, {"font-size", "fontSize"}, {"line-height", "lineHeight"},
		{"letter-spacing", "letterSpacing"}, {"font-weight", "fontWeight"},
		{"text-transform", "textTransform"}, {"text-decoration", "textDecoration"},
	} {
		property, key := p[0], p[1]
		if v := settings.Get(key); Truthy(v) {
			value := cTypographyValue(settings, key, v)
			if key == "fontFamily" {
				low := strings.ToLower(cTrim(value))
				if strings.IndexFunc(value, func(r rune) bool { return r < 0x80 && cIsSpace(byte(r)) }) >= 0 && !strings.Contains(value, ",") &&
					low != "serif" && low != "sans-serif" && low != "monospace" {
					value = "'" + value + "'"
				}
			}
			css += property + ": " + value + ";"
		}
		if v := settings.Get(key + "Tablet"); Truthy(v) {
			tablet += "@media screen and (max-width: 768px) { " + selector + " {" + property + ": " + cTypographyValue(settings, key, v) + ";}}"
		}
		if v := settings.Get(key + "Mobile"); Truthy(v) {
			mobile += "@media screen and (max-width: 480px) { " + selector + " {" + property + ": " + cTypographyValue(settings, key, v) + ";}}"
		}
	}
	out := ""
	if css != "" {
		out += selector + "{" + css + "}"
	}
	// No control has the textColorHover key PHP would print last.
	return out + tablet + mobile
}

// cTypographyGenerateCSS is OceanWP_Typography_CSS::generate_css().
func cTypographyGenerateCSS(output V) V {
	css := ""
	for _, c := range cTypographyControls {
		css += cTypographyCSSString(c.Selector, cTypographySettings(c))
	}
	if css != "" {
		output = cat(output, S("/* Typography */"+css))
	}
	return output
}

// cTypographyLoadFonts is load_fonts(): each control's font family.
func cTypographyLoadFonts() {
	for _, c := range cTypographyControls {
		if font := cTypographySettings(c).Get("fontFamily"); Truthy(font) {
			oceanwpEnqueueGoogleFont(font)
		}
	}
}

// oceanwpGoogleFontsArray is oceanwp_google_fonts_array().
// It is built once a request: the collector never frees, and each font
// setting asks for it.
func oceanwpGoogleFontsArray() V {
	return once("google_fonts", func() V {
		return applyFilters("ocean_google_fonts_array", List(strings.Split(cGoogleFontNames, "\n")...))
	})
}

// oceanwpEnqueueGoogleFont enqueues a Google font's stylesheet, loaded from
// fonts.googleapis.com, when Google fonts are on and the font is one.
func oceanwpEnqueueGoogleFont(font V) {
	if !Same(mod("ocean_enable_google_fonts", oceanInheritLegacyGoogleSettings()), B(true)) {
		return
	}
	fonts := oceanwpGoogleFontsArray()
	found := false
	for _, f := range fonts.Values() {
		if Loose(font, f) {
			found = true
			break
		}
	}
	if !Truthy(fonts) || !found {
		return
	}
	name := cTrim(font.String())
	handle := strings.ReplaceAll(strings.ToLower(name), " ", "-")
	name = strings.ReplaceAll(name, " ", "+")
	subsets := mod("ocean_google_font_subsets", List("latin"))
	if subsets.K == Str {
		subsets, _ = DecodeJSON(subsets.S)
	}
	subset := "latin"
	if !Empty(subsets) {
		subset = cImplode(",", subsets)
	}
	weights := applyFilters("ocean_google_font_enqueue_weights", List("100", "200", "300", "400", "500", "600", "700", "800", "900"), S(name))
	italics := applyFilters("ocean_google_font_enqueue_italics", B(true))
	url := "//fonts.googleapis.com/css?family=" + strings.ReplaceAll(name, " ", "%20") + ":"
	if !Empty(weights) {
		url += cImplode(",", weights) + ","
		if Truthy(italics) {
			var italic []string
			for _, wt := range weights.Values() {
				italic = append(italic, wt.String()+"i")
			}
			url += strings.Join(italic, ",")
		}
	}
	url += "&amp;subset=" + subset + "&display=swap"
	url = applyFilters("oceanwp_enqueue_google_font_url", S(url), S(handle)).String()
	// wp_enqueue_style( ..., false, false, 'all' ). The host queues no file
	// of another site, so the theme prints the tag at wp_print_styles' place.
	links := once("google_font_links", NewArray)
	if links.index("oceanwp-google-font-"+handle) < 0 {
		links.Set("oceanwp-google-font-"+handle, S(url))
	}
}

// cGoogleFontLinks prints the Google fonts' tags as wp_print_styles() does
// on wp_head at 8, after the queued styles: no version of their own, so
// WordPress's.
func cGoogleFontLinks() {
	links := once("google_font_links", NewArray)
	for i, handle := range links.A.Keys {
		src := links.A.Vals[i].String()
		if !strings.Contains(src, "ver=") {
			sep := "?"
			if strings.Contains(src, "?") {
				sep = "&"
			}
			src += sep + "ver=" + get("get_bloginfo", S("version")).String()
		}
		href := escURL(applyFilters("style_loader_src", S(src), S(handle)).String())
		tag := "<link rel='stylesheet' id='" + escAttr(handle) + "-css' href='" + href + "' media='all' />\n"
		w(applyFilters("style_loader_tag", S(tag), S(handle), S(href), S("all")).String())
	}
}
