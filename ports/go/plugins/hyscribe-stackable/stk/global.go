// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"math"
	"strconv"
	"strings"
)

// Options is what get_option() answers for the options Stackable reads on
// the front end: a missing one is false.
type Options map[string]Value

// Get is get_option( $name ).
func (o Options) Get(name string) Value {
	if v, ok := o[name]; ok {
		return v
	}
	return Value{K: Bool}
}

// OptionNames are the options the front end reads.
var OptionNames = []string{
	"stackable_optimize_inline_css",
	"stackable_global_colors",
	"stackable_global_typography",
	"stackable_global_force_typography",
	"stackable_global_typography_apply_to",
	"stackable_is_apply_body_to_html",
	"stackable_global_spacing_and_borders",
	"stackable_global_buttons_and_icons",
	"stackable_global_custom_preset_controls",
	"stackable_global_block_styles",
	"stackable_disable_block_style_inheritance",
	"stackable_block_default_width",
	"stackable_block_wide_width",
	"stackable_dynamic_breakpoints",
	"stackable_google_maps_api_key",
	"stackable_global_colors_native_compatibility",
	"gmt_offset",
	"date_format",
}

// ColorsCSS is color_add_global_styles() before its filter.
func ColorsCSS(css string, colors Value) string {
	if !colors.Truthy() || colors.K != Arr {
		return css
	}
	var decls []string
	for _, palette := range colors.A.Values() {
		if palette.K != Arr {
			continue
		}
		for _, color := range palette.A.Values() {
			if color.K != Arr {
				continue
			}
			slug, ok1 := color.A.Get("slug")
			c, ok2 := color.A.Get("color")
			rgb, ok3 := color.A.Get("rgb")
			if !ok1 || !ok2 || !ok3 {
				continue
			}
			if c.Truthy() && slug.Truthy() {
				decls = append(decls, "--"+slug.String()+": "+c.String()+";", "--"+slug.String()+"-rgba: "+rgb.String()+";")
			}
		}
	}
	if len(decls) > 0 {
		css += "/* Global colors */\n:root {" + strings.Join(decls, " ") + "}"
	}
	return css
}

// Typography is the global typography of Stackable_Global_Settings, made
// once per request.
type Typography struct {
	CSS              string
	Heading, Body    bool
	Fonts            []string
	force            bool
	applyTo          string
	applyBodyToHTML  bool
	SelectorsFilter  func(selectors []string, tag string) []string
	FrontendCSS      func(css string) string
	FontFamilyLookup func(name string) string
}

// HasGlobalTypography is has_global_typography().
func HasGlobalTypography(o Options) bool {
	t := o.Get("stackable_global_typography")
	if !t.Truthy() || t.K != Arr {
		return false
	}
	active, ok := t.A.Get("0")
	if !ok || !active.Truthy() || active.K != Arr {
		return false
	}
	for _, v := range active.A.Values() {
		if v.Truthy() {
			return true
		}
	}
	return false
}

// ApplyTypographyTo is get_apply_typography_to().
func ApplyTypographyTo(o Options) string {
	v := o.Get("stackable_global_typography_apply_to")
	if !v.Truthy() {
		return "blocks-stackable-native"
	}
	return v.String()
}

// NewTypography is typography_parse_global_styles(), its filters given.
func NewTypography(o Options, selectors func([]string, string) []string, frontend func(string) string) *Typography {
	t := &Typography{
		force:           o.Get("stackable_global_force_typography").Truthy(),
		applyTo:         ApplyTypographyTo(o),
		applyBodyToHTML: o.Get("stackable_is_apply_body_to_html").Truthy(),
		SelectorsFilter: selectors,
		FrontendCSS:     frontend,
	}
	typography := o.Get("stackable_global_typography")
	if !typography.Truthy() || typography.K != Arr {
		return t
	}
	active, _ := typography.A.Get("0")
	if !active.Truthy() || active.K != Arr {
		return t
	}
	var css []string
	for i := 0; i < active.A.Len(); i++ {
		k, styles := active.A.At(i)
		if styles.K != Arr {
			continue
		}
		tag := k.String()
		if generated := t.generate(strings.Join(t.formSelectors(tag), ", "), styles.A); generated != "" {
			css = append(css, generated)
		}
		if family, ok := styles.A.Get("fontFamily"); ok && family.K != Null {
			t.Fonts = append(t.Fonts, family.String())
		}
		switch {
		case tag == "h1" || tag == "h2" || tag == "h3" || tag == "h4" || tag == "h5" || tag == "h6":
			t.Heading = true
		case tag == "p" || strings.HasPrefix(tag, "."):
			t.Body = true
		}
	}
	if len(css) > 0 {
		t.CSS = frontend("/* Global typography */\n" + strings.Join(css, "\n"))
	}
	return t
}

func (t *Typography) formSelectors(tag string) []string {
	switch {
	case tag == "h1" || tag == "h2" || tag == "h3" || tag == "h4" || tag == "h5" || tag == "h6":
		return t.tagSelector(tag)
	case tag == "p":
		s := append(append(t.tagSelector("p"), t.tagSelector("li")...), t.tagSelector("td")...)
		if t.applyBodyToHTML {
			s = append(s, "html")
		}
		return s
	case strings.HasPrefix(tag, "."):
		s := []string{tag, ".stk-block " + tag, ".stk-block" + tag,
			`[data-block-type="core"] ` + tag, `[data-block-type="core"]` + tag,
			tag + `[data-block-type="core"]`, tag + `[data-block-type="core"] `,
			`[class*="wp-block-"] ` + tag, `[class*="wp-block-"]` + tag,
			tag + `[class*="wp-block-"]`, tag + `[class*="wp-block-"] `}
		return t.SelectorsFilter(s, tag)
	}
	return nil
}

func (t *Typography) tagSelector(tag string) []string {
	s := []string{".stk-block " + tag}
	if t.applyTo != "blocks-stackable" {
		s = append(s, `[data-block-type="core"] `+tag, tag+`[data-block-type="core"]`)
	}
	if t.applyTo == "blocks-all" {
		s = append(s, `[class*="wp-block-"] `+tag, tag+`[class*="wp-block-"]`)
	}
	return t.SelectorsFilter(s, tag)
}

// V2Selectors is stackable_global_typography_selectors_v2(): the selectors
// for Stackable 2's blocks.
func V2Selectors(selectors []string, tag string) []string {
	if strings.HasPrefix(tag, ".") {
		return append(selectors, ".ugb-main-block"+tag, ".ugb-main-block"+tag+" p")
	}
	return append(selectors, ".ugb-main-block "+tag)
}

// PostsBlockColumnsFix is posts_block_columns_fix().
func PostsBlockColumnsFix(selectors []string, tag string) []string {
	if tag == "li" {
		for i, s := range selectors {
			if s == `[data-block-type="core"] li` {
				selectors[i] = `[data-block-type="core"] li:not(.wp-block-post)`
				break
			}
		}
	}
	return selectors
}

func (t *Typography) style(prop, value string) string {
	if t.force {
		value += " !important"
	}
	return prop + ": " + value + ";"
}

func cleanFontSize(size Value, unit string) string {
	if size.K == String && strings.HasPrefix(size.S, "var") {
		return size.S
	}
	return size.String() + unit
}

// clamp is clamp_inherited_style( $value, 50 ): max( -999999, min( 50,
// $value ) ) when that is not identical to the value, else none.
func clamp(v Value) (Value, bool) {
	f, ok := isNumeric(v)
	if !ok {
		return Value{}, false
	}
	switch {
	case f >= 50:
		return IntV(50), !(v.K == Int && v.I == 50)
	case f <= -999999:
		return IntV(-999999), !(v.K == Int && v.I == -999999)
	}
	return Value{}, false
}

func isNumeric(v Value) (float64, bool) {
	switch v.K {
	case Int:
		return float64(v.I), true
	case Float:
		return v.F, true
	case String:
		return numeric(v.S)
	}
	return 0, false
}

func (t *Typography) generate(selector string, s *Array) string {
	styles := NewArray()
	for _, k := range []string{"fontSizeUnit", "tabletFontSizeUnit", "mobileFontSizeUnit"} {
		styles.Set(k, Str("px"))
	}
	for _, k := range []string{"lineHeightUnit", "tabletLineHeightUnit", "mobileLineHeightUnit"} {
		styles.Set(k, Str("em"))
	}
	for i := 0; i < s.Len(); i++ {
		k, v := s.At(i)
		if k.IsInt {
			styles.Append(v)
		} else {
			styles.SetKey(k, v)
		}
	}
	get := func(k string) (Value, bool) {
		v, ok := styles.Get(k)
		return v, ok && v.K != Null
	}
	unit := func(k string) string { v, _ := styles.Get(k); return v.String() }
	var desktop, tablet, mobile []string
	if v, ok := get("fontFamily"); ok {
		desktop = append(desktop, t.style("font-family", FontFamily(v.String())))
	}
	if v, ok := get("fontSize"); ok {
		desktop = append(desktop, t.style("font-size", cleanFontSize(v, unit("fontSizeUnit"))))
	}
	if v, ok := get("fontWeight"); ok {
		desktop = append(desktop, t.style("font-weight", v.String()))
	}
	if v, ok := get("textTransform"); ok {
		desktop = append(desktop, t.style("text-transform", v.String()))
	}
	if v, ok := get("lineHeight"); ok {
		desktop = append(desktop, t.style("line-height", v.String()+unit("lineHeightUnit")))
	}
	if v, ok := get("letterSpacing"); ok {
		desktop = append(desktop, t.style("letter-spacing", v.String()+"px"))
	}
	if v, ok := get("tabletLineHeight"); ok {
		tablet = append(tablet, t.style("line-height", v.String()+unit("tabletLineHeightUnit")))
	}
	if v, ok := get("tabletLetterSpacing"); ok {
		tablet = append(tablet, t.style("letter-spacing", v.String()+"px"))
	}
	fontSize := ""
	if v, ok := get("fontSize"); ok {
		if c, ok := clamp(v); ok {
			fontSize = t.style("font-size", cleanFontSize(c, unit("fontSizeUnit")))
		}
	}
	if v, ok := get("tabletFontSize"); ok {
		fontSize = t.style("font-size", cleanFontSize(v, unit("tabletFontSizeUnit")))
	}
	if fontSize != "" {
		tablet = append(tablet, fontSize)
	}
	if v, ok := get("mobileLineHeight"); ok {
		mobile = append(mobile, t.style("line-height", v.String()+unit("mobileLineHeightUnit")))
	}
	if v, ok := get("mobileLetterSpacing"); ok {
		mobile = append(mobile, t.style("letter-spacing", v.String()+"px"))
	}
	fontSize = ""
	if v, ok := get("fontSize"); ok {
		if c, ok := clamp(v); ok {
			fontSize = t.style("font-size", cleanFontSize(c, unit("fontSizeUnit")))
		}
	}
	if v, ok := get("tabletFontSize"); ok {
		if c, ok := clamp(v); ok {
			fontSize = t.style("font-size", cleanFontSize(c, unit("tabletFontSizeUnit")))
		}
	}
	if v, ok := get("mobileFontSize"); ok {
		fontSize = t.style("font-size", cleanFontSize(v, unit("mobileFontSizeUnit")))
	}
	if fontSize != "" {
		mobile = append(mobile, fontSize)
	}
	css := ""
	if len(desktop) > 0 {
		css += selector + " { " + strings.Join(desktop, "") + " }"
	}
	if len(tablet) > 0 {
		css += "@media screen and (max-width: 1023px) {" + selector + " { " + strings.Join(tablet, "") + " }}"
	}
	if len(mobile) > 0 {
		css += "@media screen and (max-width: 767px) {" + selector + " { " + strings.Join(mobile, "") + " }}"
	}
	return css
}

// FontFamily is get_font_family().
func FontFamily(name string) string {
	switch strings.ToLower(name) {
	case "serif":
		return `"Palatino Linotype", Palatino, Palladio, "URW Palladio L", "Book Antiqua", Baskerville, "Bookman Old Style", "Bitstream Charter", "Nimbus Roman No9 L", Garamond, "Apple Garamond", "ITC Garamond Narrow", "New Century Schoolbook", "Century Schoolbook", "Century Schoolbook L", Georgia, serif`
	case "serif-alt":
		return `Constantia, Lucida Bright, Lucidabright, "Lucida Serif", Lucida, "DejaVu Serif", "Bitstream Vera Serif", "Liberation Serif", Georgia, serif`
	case "monospace":
		return `SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", "Courier New", monospace`
	case "sans-serif":
		return `-apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif, "Apple Color Emoji", "Segoe UI Emoji", "Segoe UI Symbol"`
	}
	if strings.HasPrefix(name, "var(") {
		return name
	}
	return `"` + name + `", sans-serif`
}

// DetectNativeBlock is typography_detect_native_blocks().
func (t *Typography) DetectNativeBlock(content string, name string) string {
	if t.CSS == "" || !strings.HasPrefix(name, "core/") {
		return content
	}
	if name == "core/paragraph" && !t.Body || name == "core/heading" && !t.Heading {
		return content
	}
	if name == "core/html" || name == "core/embed" {
		return content
	}
	if i := strings.IndexByte(content, '>'); i >= 0 {
		updated := content[:i] + ` data-block-type="core">` + content[i+1:]
		if !strings.Contains(updated, `-- data-block-type="core">`) {
			return updated
		}
	}
	return content
}

// BlockLayoutsCSS is generate_global_block_layouts(), "" for none.
func BlockLayoutsCSS(layouts Value, name string) string {
	if !layouts.Truthy() || layouts.K != Arr {
		return ""
	}
	devices := map[string]*Rule{
		"desktop": {Selector: ":root"},
		"tablet":  {Group: "@media (max-width:1023px)", Selector: ":root"},
		"mobile":  {Group: "@media (max-width:767px)", Selector: ":root"},
	}
	for i := 0; i < layouts.A.Len(); i++ {
		pk, values := layouts.A.At(i)
		property := pk.String()
		if values.K != Arr {
			continue
		}
		for j := 0; j < values.A.Len(); j++ {
			sk, value := values.A.At(j)
			state := sk.String()
			if strings.Contains(state, "Unit") {
				continue
			}
			unit := "px"
			if u, ok := values.A.Get(state + "Unit"); ok && u.K != Null {
				unit = u.String()
			}
			device := "mobile"
			if strings.Contains(state, "desktop") {
				device = "desktop"
			} else if strings.Contains(state, "tablet") {
				device = "tablet"
			}
			prop := "--stk-" + property
			if strings.Contains(state, "ParentHover") {
				prop += "-parent-hover"
			} else if strings.Contains(state, "Hover") {
				prop += "-hover"
			}
			var style string
			switch {
			case value.K == String && !isNumericString(value.S):
				if strings.Index(value.S, "rgb") > 0 {
					options, color := extractRGBA(value.S)
					style = options + " " + rgbaToHexAlpha(color)
				} else {
					style = value.S
				}
			case value.K == Arr:
				def := layoutDefault(property, device)
				side := func(name string) Value {
					if v, ok := value.A.Get(name); ok && v.K != Null {
						return v
					}
					if def.K == Arr {
						v, _ := def.A.Get(name)
						return v
					}
					return def
				}
				style = appendUnit(side("top"), unit) + " " + appendUnit(side("right"), unit) + " " +
					appendUnit(side("bottom"), unit) + " " + appendUnit(side("left"), unit)
			default:
				style = value.String() + unit
			}
			devices[device].Decl(prop, Str(style))
			if property == "button-icon-size" || property == "icon-size" {
				devices[device].Decl("--stk-custom-"+property, Str(style))
			}
		}
	}
	var rules []Rule
	for _, d := range []string{"desktop", "tablet", "mobile"} {
		if len(devices[d].Props) > 0 {
			rules = append(rules, *devices[d])
		}
	}
	css := ""
	if len(rules) > 0 {
		css = "\n/* " + name + " */\n"
	}
	return css + Stylesheet(rules)
}

func isNumericString(s string) bool { _, ok := numeric(s); return ok }

func appendUnit(v Value, unit string) string {
	if v.K == String && strings.HasPrefix(phpTrim(v.S), "var(") {
		return v.S
	}
	return v.String() + unit
}

// extractRGBA is extract_rgba().
func extractRGBA(value string) (string, string) {
	color := ""
	options := value
	body := strings.TrimSuffix(value, "\n")
	for at := 0; ; {
		i := strings.Index(body[at:], "rgba(")
		if i < 0 {
			break
		}
		i += at
		line := body[i:]
		if nl := strings.IndexByte(line, '\n'); nl >= 0 {
			line = line[:nl]
		}
		if line == body[i:] && strings.HasSuffix(line, ")") && len(line) > 5 {
			color = line
			options = strings.ReplaceAll(options, color, "")
			break
		}
		at = i + 1
	}
	return phpTrim(options), color
}

// rgbaToHexAlpha is rgba_to_hex_alpha().
func rgbaToHexAlpha(color string) string {
	inner := ""
	if len(color) >= 6 {
		inner = color[5 : len(color)-1]
	}
	parts := strings.Split(inner, ",")
	var b strings.Builder
	b.WriteByte('#')
	for i, p := range parts {
		var h string
		if i == 3 {
			f, _ := strconv.ParseFloat(leadingFloat(p), 64)
			h = strconv.FormatUint(uint64(int64(math.Ceil(f*255))), 16)
		} else {
			h = strconv.FormatUint(uint64(stringToInt(p)), 16)
		}
		for len(h) < 2 {
			h = "0" + h
		}
		b.WriteString(h)
	}
	return b.String()
}

// leadingFloat is the part of s floatval() reads.
func leadingFloat(s string) string {
	s = strings.TrimLeft(s, " \t\n\r\v\f")
	end := 0
	dot, exp := false, false
	for end < len(s) {
		c := s[end]
		switch {
		case c >= '0' && c <= '9':
		case (c == '+' || c == '-') && (end == 0 || s[end-1] == 'e' || s[end-1] == 'E'):
		case c == '.' && !dot && !exp:
			dot = true
		case (c == 'e' || c == 'E') && !exp && end > 0:
			exp = true
		default:
			return s[:end]
		}
		end++
	}
	return s[:end]
}

// layoutDefault is get_block_layout_defaults().
func layoutDefault(property, device string) Value {
	d, ok := designSystem[property]
	if !ok {
		return Str("")
	}
	if v, ok := d[device]; ok {
		return v
	}
	return d["desktop"]
}

// BlockWidthsCSS is add_nested_block_width() then add_block_widths(), the
// active theme's $content_width given (0 for none).
func BlockWidthsCSS(o Options, contentWidth int64) string {
	css := ""
	def, wide := o.Get("stackable_block_default_width"), o.Get("stackable_block_wide_width")
	if def.Truthy() || wide.Truthy() {
		css += ":root {"
		if def.Truthy() {
			css += "--stk-block-default-width: " + EscAttr(withPx(def)) + ";"
		}
		if wide.Truthy() {
			css += "--stk-block-wide-width: " + EscAttr(withPx(wide)) + ";"
		}
		css += "}"
	}
	if contentWidth != 0 {
		css += ":root {--stk-block-width-default-detected: " + strconv.FormatInt(contentWidth, 10) + "px;}"
	}
	return css
}

func withPx(v Value) string {
	s := v.String()
	if _, ok := isNumeric(v); ok {
		s += "px"
	}
	return s
}

// PresetsCSS is add_preset_controls_styles() before its filter: each
// preset of the theme (or core's) as --stk--preset--<prefix>--<slug>, the
// custom presets of the option over them.
func PresetsCSS(theme ThemePresets, custom Value) string {
	var rules []Rule
	for _, m := range presetMapping {
		r := Rule{Selector: ":root"}
		for _, slug := range theme[m.key] {
			r.Decl("--stk--preset--"+m.prefix+"--"+slug, Str("var(--wp--preset--"+m.prefix+"--"+slug+")"))
		}
		if custom.K == Arr {
			if presets, ok := custom.A.Get(m.key); ok && presets.K == Arr {
				for _, p := range presets.A.Values() {
					if p.K != Arr {
						continue
					}
					slug, _ := p.A.Get("slug")
					size, _ := p.A.Get("size")
					r.Decl("--stk--preset--"+m.prefix+"--"+slug.String(), size)
				}
			}
		}
		rules = append(rules, r)
	}
	css := Stylesheet(rules)
	if css == "" {
		return ""
	}
	return "\n/* Global Preset Controls */\n" + css
}

// ThemePresets are the preset slugs of a theme's theme.json (or core's
// where the theme has none), by Stackable's preset keys.
type ThemePresets map[string][]string

var presetMapping = []struct{ key, prefix string }{
	{"fontSizes", "font-size"},
	{"spacingSizes", "spacing"},
	{"blockHeights", "block-height"},
	{"borderRadius", "border-radius"},
}

// BlockStylesCSS is add_global_block_styles().
func BlockStylesCSS(styles Value) string {
	if !styles.Truthy() || styles.K != Arr {
		return ""
	}
	css := ""
	for i := 0; i < styles.A.Len(); i++ {
		k, list := styles.A.At(i)
		css += "\n/* Global Block Styles (" + k.String() + ") */\n"
		if list.K != Arr {
			continue
		}
		for _, s := range list.A.Values() {
			if s.K != Arr {
				continue
			}
			save, _ := s.A.Get("saveCss")
			css += save.String()
		}
	}
	return css
}
