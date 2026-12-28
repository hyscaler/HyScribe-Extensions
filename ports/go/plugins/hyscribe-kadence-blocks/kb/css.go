// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"regexp"
	"strings"
)

// omap is a PHP array of strings by string keys, in insertion order.
type omap struct {
	keys []string
	vals map[string]string
}

func (m *omap) has(k string) bool { _, ok := m.vals[k]; return ok }

func (m *omap) get(k string) string { return m.vals[k] }

func (m *omap) set(k, v string) {
	if m.vals == nil {
		m.vals = map[string]string{}
	}
	if _, ok := m.vals[k]; !ok {
		m.keys = append(m.keys, k)
	}
	m.vals[k] = v
}

func (m *omap) add(k, v string) { m.set(k, m.vals[k]+v) }

func (m *omap) join() string {
	var b strings.Builder
	for _, k := range m.keys {
		b.WriteString(m.vals[k])
	}
	return b.String()
}

func (m *omap) empty() bool { return len(m.keys) == 0 }

// Font is one family Kadence_Blocks_CSS::maybe_add_google_font() collects.
type Font struct {
	Family   V
	Variants []V
	Subsets  []V
}

// Fonts is an ordered set of families by name.
type Fonts struct {
	Names []string
	By    map[string]*Font
}

func (f *Fonts) lookup(name string) *Font {
	if f.By == nil {
		return nil
	}
	return f.By[name]
}

func (f *Fonts) put(name string, font *Font) {
	if f.By == nil {
		f.By = map[string]*Font{}
	}
	if _, ok := f.By[name]; !ok {
		f.Names = append(f.Names, name)
	}
	f.By[name] = font
}

func pushUnique(list []V, x V) []V {
	for _, have := range list {
		if Same(have, x) {
			return list
		}
	}
	return append(list, x)
}

// CSS is Kadence_Blocks_CSS: the builder each block's build_css() writes
// through, over the request's stylesheet by style id.
type CSS struct {
	page *Page

	styleID       string
	selector      string
	tablet        omap
	tabletOnly    omap
	tabletPro     omap
	tabletOnlyPro omap
	desktopOnly   omap
	mobile        omap
	mediaState    string
	css           string
	cssString     string
	output        string
	mediaQuery    string
	mediaOutput   string
	queries       map[string]string
	fonts         Fonts
}

var specialProperties = []string{"transition", "transition-delay", "transition-duration", "transition-property", "transition-timing-function", "flex", "content"}

var spacingSizes = map[string]string{
	"ss-auto": "var(--global-kb-spacing-auto, auto)",
	"none":    "var(--global-kb-spacing-none, 0rem)",
	"xxs":     "var(--global-kb-spacing-xxs, 0.5rem)",
	"xs":      "var(--global-kb-spacing-xs, 1rem)",
	"sm":      "var(--global-kb-spacing-sm, 1.5rem)",
	"md":      "var(--global-kb-spacing-md, 2rem)",
	"lg":      "var(--global-kb-spacing-lg, 3rem)",
	"xl":      "var(--global-kb-spacing-xl, 4rem)",
	"xxl":     "var(--global-kb-spacing-xxl, 5rem)",
	"3xl":     "var(--global-kb-spacing-3xl, 6.5rem)",
	"4xl":     "var(--global-kb-spacing-4xl, 8rem)",
	"5xl":     "var(--global-kb-spacing-5xl, 10rem)",
}

var fontSizes = map[string]string{
	"sm":  "var(--global-kb-font-size-sm, 0.9rem)",
	"md":  "var(--global-kb-font-size-md, 1.25rem)",
	"lg":  "var(--global-kb-font-size-lg, 2rem)",
	"xl":  "var(--global-kb-font-size-xl, 3rem)",
	"xxl": "var(--global-kb-font-size-xxl, 4rem)",
	"3xl": "var(--global-kb-font-size-xxxl, 5rem)",
}

var gapSizes = map[string]string{
	"none":    "var(--global-kb-gap-none, 0rem )",
	"skinny":  "var(--global-kb-gap-sm, 1rem)",
	"narrow":  "20px",
	"wide":    "40px",
	"widest":  "80px",
	"default": "var(--global-kb-gap-md, 2rem)",
	"wider":   "var(--global-kb-gap-lg, 4rem)",
	"xs":      "var(--global-kb-gap-xs, 0.5rem )",
	"sm":      "var(--global-kb-gap-sm, 1rem)",
	"md":      "var(--global-kb-gap-md, 2rem)",
	"lg":      "var(--global-kb-gap-lg, 4rem)",
}

// SetStyleID is set_style_id().
func (c *CSS) SetStyleID(id string) {
	if id == "" || id == "0" {
		return
	}
	if !c.page.Styles.has(id) {
		c.page.Styles.set(id, "")
	}
	c.styleID = id
}

// SetSelector is set_selector().
func (c *CSS) SetSelector(selector string) {
	if c.selector != "" {
		c.flushSelector()
	}
	c.selector = selector
}

// AddCSSString is add_css_string().
func (c *CSS) AddCSSString(s string) {
	c.cssString += strings.ReplaceAll(Trim(s), "\n", "")
}

func (c *CSS) mediaQueryFor(device string) string {
	if c.queries == nil {
		c.queries = map[string]string{
			"mobile":        c.page.filterString("kadence_mobile_media_query", "(max-width: 767px)"),
			"tablet":        c.page.filterString("kadence_tablet_media_query", "(max-width: 1024px)"),
			"tabletPro":     c.page.filterString("kadence_tablet_pro_media_query", "(max-width: 1024px), only screen and (min-device-width: 1024px) and (max-device-width: 1366px) and (-webkit-min-device-pixel-ratio: 2) and (hover: none)"),
			"desktop":       c.page.filterString("kadence_desktop_media_query", "(min-width: 1025px)"),
			"mobileReverse": c.page.filterString("kadence_mobile_reverse_media_query", "(min-width: 768px)"),
			"tabletOnlyPro": c.page.filterString("kadence_tablet_only_pro_media_query", "(min-width: 768px) and (max-width: 1024px), only screen and (min-device-width: 1024px) and (max-device-width: 1366px) and (-webkit-min-device-pixel-ratio: 2) and (hover: none)"),
			"tabletOnly":    c.page.filterString("kadence_tablet_only_media_query", "(min-width: 768px) and (max-width: 1024px)"),
		}
	}
	return c.queries[device]
}

func (c *CSS) addRule(property, value, prefix string) {
	if value == "" || value == "0" {
		return
	}
	rule := prefix + property + ":" + value + ";"
	switch c.mediaState {
	case "mobile":
		c.mobile.add(c.selector, rule)
	case "tablet":
		c.tablet.add(c.selector, rule)
	case "tabletPro":
		c.tabletPro.add(c.selector, rule)
	case "tabletOnly":
		c.tabletOnly.add(c.selector, rule)
	case "tabletOnlyPro":
		c.tabletOnlyPro.add(c.selector, rule)
	case "desktopOnly":
		c.desktopOnly.add(c.selector, rule)
	default:
		c.css += rule
	}
}

func (c *CSS) addSpecialRules(property, value string) {
	switch property {
	case "border-top-left-radius", "border-top-right-radius", "border-bottom-left-radius", "border-bottom-right-radius", "flex":
		c.addRule(property, value, "-webkit-")
		c.addRule(property, value, "")
	case "background-image":
		c.addRule(property, "url('"+value+"')", "")
	case "content":
		c.addRule(property, value, "")
	default:
		c.addRule(property, value, "-webkit-")
		c.addRule(property, value, "-moz-")
		c.addRule(property, value, "")
	}
}

// AddProperty is add_property() of a value PHP has as a string, or false
// for "": wp_strip_all_tags() first.
func (c *CSS) AddProperty(property, value string) {
	value = StripAllTags(value)
	for _, p := range specialProperties {
		if p == property {
			c.addSpecialRules(property, value)
			return
		}
	}
	c.addRule(property, value, "")
}

// AddPropertyV is add_property() of an attribute's value: null adds nothing.
func (c *CSS) AddPropertyV(property string, value V) {
	if value.K == Null {
		return
	}
	c.AddProperty(property, value.String())
}

// SetMediaState is set_media_state().
func (c *CSS) SetMediaState(state string) { c.mediaState = state }

func (c *CSS) startMediaQuery(q string) {
	c.flushSelector()
	if c.mediaQuery != "" && c.mediaQuery != "0" {
		c.flushMediaQuery()
	}
	c.mediaQuery = q
}

func (c *CSS) flushMediaQuery() {
	if c.mediaOutput != "" && c.mediaOutput != "0" {
		c.output += "@media all and " + c.mediaQuery + "{" + c.mediaOutput + "}"
		c.mediaOutput = ""
	}
}

func (c *CSS) flushSelector() {
	if c.css == "" || c.css == "0" {
		return
	}
	out := c.selector + "{" + c.css + "}"
	if c.mediaQuery != "" && c.mediaQuery != "0" {
		c.mediaOutput += out
	} else {
		c.output += out
	}
	c.css = ""
}

func (c *CSS) renderMediaQueries() {
	whole := func(m *omap, device string) {
		if m.empty() {
			return
		}
		c.startMediaQuery(c.mediaQueryFor(device))
		for _, sel := range m.keys {
			c.SetSelector(sel)
			c.css += m.vals[sel]
		}
		c.startMediaQuery("")
	}
	each := func(m *omap, device string) {
		if m.empty() {
			return
		}
		for _, sel := range m.keys {
			c.startMediaQuery(c.mediaQueryFor(device))
			c.SetSelector(sel)
			c.css += m.vals[sel]
		}
		c.startMediaQuery("")
	}
	whole(&c.desktopOnly, "desktop")
	each(&c.tabletPro, "tabletPro")
	each(&c.tablet, "tablet")
	whole(&c.tabletOnlyPro, "tabletOnlyPro")
	whole(&c.tabletOnly, "tabletOnly")
	whole(&c.mobile, "mobile")
}

func (c *CSS) clear() {
	*c = CSS{page: c.page, mediaState: "desktop", fonts: c.fonts}
}

// Output is css_output(): the style id's CSS, kept in the page's styles,
// and its custom CSS; the fonts go to the page.
func (c *CSS) Output() string {
	if c.page.filterBool("kadence_blocks_css_output_media_queries", true) {
		c.renderMediaQueries()
	}
	c.flushSelector()
	c.page.addFonts(&c.fonts)
	id := c.styleID
	c.page.Styles.set(id, c.output)
	if c.cssString != "" && c.cssString != "0" {
		c.page.Custom.set(id, c.cssString)
	}
	c.clear()
	return c.page.Styles.get(id) + c.page.Custom.get(id)
}

// MaybeAddGoogleFont is maybe_add_google_font().
func (c *CSS) MaybeAddGoogleFont(family, variant, subset V) {
	if Empty(family) {
		return
	}
	name := phpKey(family)
	if f := c.fonts.lookup(name); f != nil {
		if variant.K == Null {
			variant = none
		}
		f.Variants = pushUnique(f.Variants, variant)
		return
	}
	f := &Font{Family: family}
	if Truthy(variant) {
		f.Variants = []V{variant}
	}
	if Truthy(subset) {
		f.Subsets = []V{subset}
	}
	c.fonts.put(name, f)
}

// RenderFontFamily is render_font_family().
func (c *CSS) RenderFontFamily(name V, google bool, variant, subset V) string {
	if Empty(name) {
		return ""
	}
	s := name.String()
	if google {
		c.MaybeAddGoogleFont(name, variant, subset)
	}
	if !strings.Contains(s, `"`) && !strings.Contains(s, ",") && strings.Contains(s, " ") {
		s = "'" + s + "'"
	}
	return c.page.filterString("kadence_blocks_font_family_string", s, name)
}

// RenderFontWeight is render_font_weight(): "" for PHP's false.
func RenderFontWeight(weight V, google bool) string {
	if Empty(weight) || weight.Is("inherit") {
		return ""
	}
	if weight.Is("regular") {
		if google {
			return "normal"
		}
		return ""
	}
	return weight.String()
}

var aliasPattern = regexp.MustCompile(`^\{[\w.-]+\}$`)

// IsAlias is Alias::is_alias().
func IsAlias(v V) bool { return v.K == Str && aliasPattern.MatchString(v.S) }

// tokenRef is get_backed_token_reference(): the CSS variable of a design
// token alias the default library resolves, "" for none.
func tokenRef(v V) string {
	if !IsAlias(v) {
		return ""
	}
	id := v.S[1 : len(v.S)-1]
	if !tokenBacked(id) {
		return ""
	}
	return "var(--kb-token--" + strings.ReplaceAll(id, ".", "--") + ")"
}

// IsTokenReferenceBacked is is_token_reference_backed().
func IsTokenReferenceBacked(v V) bool { return tokenRef(v) != "" }

// GetFontSize is get_font_size().
func GetFontSize(size V, unit string) string {
	if IsAlias(size) {
		return tokenRef(size)
	}
	if size.K == Str {
		if v, ok := fontSizes[size.S]; ok {
			return v
		}
	}
	return size.String() + unit
}

func paletteFallback(color string) string {
	switch color {
	case "palette2":
		return "#2B6CB0"
	case "palette3":
		return "#1A202C"
	case "palette4":
		return "#2D3748"
	case "palette5":
		return "#4A5568"
	case "palette6":
		return "#718096"
	case "palette7":
		return "#EDF2F7"
	case "palette8":
		return "#F7FAFC"
	case "palette9":
		return "#ffffff"
	}
	return "#3182CE"
}

func color(c, opacity V, convert func(string, V) string) string {
	s, _ := colorOK(c, opacity, convert)
	return s
}

// colorOK is the colour and false where PHP answers false.
func colorOK(c, opacity V, convert func(string, V) string) (string, bool) {
	if Empty(c) {
		return "", false
	}
	if r := tokenRef(c); r != "" {
		return r, true
	}
	if IsAlias(c) || c.K == Arr {
		return "", false
	}
	s := c.String()
	if strings.HasPrefix(s, "palette") {
		return "var(--global-" + s + ", " + paletteFallback(s) + ")", true
	}
	if opacity.K != Null && opacity.IsNumeric() && opacity.Int() != 1 {
		return convert(s, opacity), true
	}
	return s, true
}

// RenderColor is render_color().
func RenderColor(c, opacity V) string { return color(c, opacity, Hex2RGBA) }

// SanitizeColor is sanitize_color(), the same with convert_hex().
func SanitizeColor(c, opacity V) string { return color(c, opacity, Hex2RGBA) }

// RenderColorOutput is render_color_output().
func (c *CSS) RenderColorOutput(attrs V, name, field, opacityKey string) {
	if Empty(attrs) || attrs.K != Arr {
		return
	}
	value := attrs.Get(name)
	if Empty(value) {
		return
	}
	if opacityKey != "" && attrs.Isset(opacityKey) {
		c.AddProperty(field, SanitizeColor(value, attrs.Get(opacityKey)))
		return
	}
	c.AddProperty(field, SanitizeColor(value, none))
}

func hexdec(s string) int64 {
	var n int64
	for i := 0; i < len(s); i++ {
		ch := s[i]
		switch {
		case ch >= '0' && ch <= '9':
			n = n*16 + int64(ch-'0')
		case ch >= 'a' && ch <= 'f':
			n = n*16 + int64(ch-'a'+10)
		case ch >= 'A' && ch <= 'F':
			n = n*16 + int64(ch-'A'+10)
		}
	}
	return n
}

func substr(s string, start, length int) string {
	if start >= len(s) {
		return ""
	}
	end := min(start+length, len(s))
	return s[start:end]
}

// Hex2RGBA is kadence_blocks_hex2rgba() and convert_hex().
func Hex2RGBA(hex string, alpha V) string {
	if hex == "" || hex == "0" {
		return ""
	}
	if hex == "transparent" {
		return hex
	}
	hex = strings.ReplaceAll(hex, "#", "")
	var r, g, b int64
	if len(hex) == 3 {
		r = hexdec(substr(hex, 0, 1) + substr(hex, 0, 1))
		g = hexdec(substr(hex, 1, 1) + substr(hex, 1, 1))
		b = hexdec(substr(hex, 2, 1) + substr(hex, 2, 1))
	} else {
		r = hexdec(substr(hex, 0, 2))
		g = hexdec(substr(hex, 2, 2))
		b = hexdec(substr(hex, 4, 2))
	}
	return "rgba(" + I(r).String() + ", " + I(g).String() + ", " + I(b).String() + ", " + alpha.String() + ")"
}

// RenderRange is render_range().
func (c *CSS) RenderRange(attrs V, name, property, unit string, renderZero bool) {
	if Empty(attrs) || attrs.K != Arr || !attrs.Isset(name) {
		return
	}
	value := attrs.Get(name)
	if r := tokenRef(value); r != "" {
		c.AddProperty(property, r)
		return
	}
	if renderZero {
		if !value.IsNumeric() {
			return
		}
	} else if Empty(value) {
		return
	}
	c.AddProperty(property, value.String()+unit)
}

// sides is the four properties of a measure attribute.
func sides(property string) [4]string {
	switch property {
	case "border-width":
		return [4]string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"}
	case "border-radius":
		return [4]string{"border-top-left-radius", "border-top-right-radius", "border-bottom-right-radius", "border-bottom-left-radius"}
	case "position":
		return [4]string{"top", "right", "bottom", "left"}
	}
	return [4]string{property + "-top", property + "-right", property + "-bottom", property + "-left"}
}

var sideKeys = [4]string{"0", "1", "2", "3"}

// RenderBorderRadius is render_border_radius().
func (c *CSS) RenderBorderRadius(attrs V, name, unit string) {
	if Empty(attrs) || attrs.K != Arr {
		return
	}
	value := attrs.Get(name)
	if value.K != Arr {
		return
	}
	props := sides("border-radius")
	for i, k := range sideKeys {
		side := value.Get(k)
		if r := tokenRef(side); r != "" {
			c.AddProperty(props[i], r)
		} else if side.K != Null && side.IsNumeric() {
			c.AddProperty(props[i], side.String()+unit)
		}
	}
}

// RenderResponsiveRange is render_responsive_range().
func (c *CSS) RenderResponsiveRange(attrs V, name, property, unit string) {
	if Empty(attrs) || attrs.K != Arr {
		return
	}
	if unit == "" {
		unit = name + "Type"
	}
	u := "px"
	if Truthy(attrs.Get(unit)) {
		u = attrs.Get(unit).String()
	}
	value := attrs.Get(name)
	if value.K != Arr {
		return
	}
	for i, state := range []string{"", "tablet", "mobile"} {
		side := value.Get(sideKeys[i])
		out := tokenRef(side)
		if out == "" && side.K != Null && side.IsNumeric() {
			out = side.String() + u
		}
		if out == "" {
			continue
		}
		if state != "" {
			c.SetMediaState(state)
		}
		c.AddProperty(property, out)
	}
	c.SetMediaState("desktop")
}

// RenderResponsiveSize is render_responsive_size() with its default
// fallbacks empty.
func (c *CSS) RenderResponsiveSize(attrs V, names [3]string, property, unit string) {
	if Empty(attrs) || attrs.K != Arr {
		return
	}
	if unit == "" {
		unit = names[0] + "Type"
	}
	u := "px"
	if Truthy(attrs.Get(unit)) {
		u = attrs.Get(unit).String()
	}
	for i, state := range []string{"desktop", "tablet", "mobile"} {
		c.SetMediaState(state)
		value := attrs.Get(names[i])
		if r := tokenRef(value); r != "" {
			c.AddProperty(property, r)
		} else if !IsAlias(value) && value.K != Null && !value.Is("") {
			c.AddProperty(property, value.String()+u)
		}
	}
	c.SetMediaState("desktop")
}

func justify(v V) string {
	for _, pair := range [][2]string{{"left", "flex-start"}, {"center", "center"}, {"right", "flex-end"}, {"space-between", "space-between"}} {
		if Loose(v, S(pair[0])) {
			return pair[1]
		}
	}
	return ""
}

// RenderFlexAlign is render_flex_align() with its three keys.
func (c *CSS) RenderFlexAlign(attrs V, name string, keys [3]string) {
	if Empty(attrs) || attrs.K != Arr {
		return
	}
	for i, state := range []string{"", "tablet", "mobile"} {
		var value V
		if keys[i] != "" && attrs.Isset(keys[i]) {
			value = attrs.Get(keys[i])
		} else if list := attrs.Get(name); list.K == Arr {
			value = list.Get(sideKeys[i])
		}
		if Empty(value) {
			continue
		}
		if state != "" {
			c.SetMediaState(state)
		}
		if j := justify(value); j != "" {
			c.AddProperty("justify-content", j)
		}
	}
	c.SetMediaState("desktop")
}

// RenderGap is render_gap() of a gap array or three keys.
func (c *CSS) RenderGap(attrs V, name, property, unitName string, keys [3]string) {
	if Empty(attrs) || attrs.K != Arr {
		return
	}
	unit := "px"
	if Truthy(attrs.Get(unitName)) {
		unit = attrs.Get(unitName).String()
	}
	if keys[0] != "" {
		name = keys[0]
	}
	var values [3]V
	if list := attrs.Get(name); list.K == Arr {
		for i := range values {
			values[i] = list.Get(sideKeys[i])
			if values[i].K == Null {
				values[i] = S("")
			}
		}
	} else {
		for i := range values {
			values[i] = attrs.Get(keys[i])
			if values[i].K == Null {
				values[i] = S("")
			}
		}
	}
	for i, state := range []string{"", "tablet", "mobile"} {
		v := values[i]
		if v.Is("") || v.K == Arr {
			continue
		}
		if state != "" {
			c.SetMediaState(state)
		}
		c.AddProperty(property, gapSize(v, unit))
	}
	c.SetMediaState("desktop")
}

func gapSize(v V, unit string) string {
	if g, ok := gapSizes[v.String()]; ok && v.K != Arr {
		return g
	}
	return v.String() + unit
}

func (c *CSS) measureSide(prop string, value V, unit, property string) {
	isNumber := value.K != Null && value.IsNumeric()
	switch {
	case isNumber:
		c.AddProperty(prop, value.String()+unit)
	case property == "position" && Truthy(value):
		c.AddPropertyV(prop, value)
	case Truthy(value) && tokenRef(value) != "":
		c.AddProperty(prop, tokenRef(value))
	case Truthy(value) && value.K == Str && spacingSizes[value.S] != "":
		c.AddProperty(prop, spacingSizes[value.S])
	}
}

// MeasureArgs are render_measure_output()'s keys, "" for their defaults.
type MeasureArgs struct {
	Desktop, Tablet, Mobile, Unit string
}

// RenderMeasureOutput is render_measure_output().
func (c *CSS) RenderMeasureOutput(attrs V, name, property string, args MeasureArgs) {
	if Empty(attrs) || attrs.K != Arr || name == "" {
		return
	}
	props := sides(property)
	if args.Desktop == "" {
		args.Desktop = name
	}
	if args.Tablet == "" {
		args.Tablet = "tablet" + ucfirst(name)
	}
	if args.Mobile == "" {
		args.Mobile = "mobile" + ucfirst(name)
	}
	if args.Unit == "" {
		args.Unit = name + "Type"
	}
	unit := "px"
	if Truthy(attrs.Get(args.Unit)) {
		unit = attrs.Get(args.Unit).String()
	}
	for i, key := range []string{args.Desktop, args.Tablet, args.Mobile} {
		if i == 1 {
			c.SetMediaState("tablet")
		} else if i == 2 {
			c.SetMediaState("mobile")
		}
		value := attrs.Get(key)
		if value.K != Arr {
			continue
		}
		for j, k := range sideKeys {
			c.measureSide(props[j], value.Get(k), unit, property)
		}
	}
	c.SetMediaState("desktop")
}

func ucfirst(s string) string {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return s
	}
	return string(s[0]-32) + s[1:]
}

// BorderArgs are render_border_styles()'s keys.
type BorderArgs struct {
	Desktop, Tablet, Mobile string
	Props                   [4]string
	Transparent             bool
}

var borderSides = [4]string{"top", "right", "bottom", "left"}

// RenderBorderStyles is render_border_styles().
func (c *CSS) RenderBorderStyles(attrs V, name string, single bool, args BorderArgs) {
	if Empty(attrs) || attrs.K != Arr || name == "" {
		return
	}
	if args.Desktop == "" {
		args.Desktop = name
	}
	if args.Tablet == "" {
		args.Tablet = "tablet" + ucfirst(name)
	}
	if args.Mobile == "" {
		args.Mobile = "mobile" + ucfirst(name)
	}
	if args.Props[0] == "" {
		args.Props = [4]string{"border-top", "border-right", "border-bottom", "border-left"}
	}
	for _, size := range []string{"desktop", "tablet", "mobile"} {
		c.SetMediaState(size)
		for i, side := range borderSides {
			prop := args.Props[i]
			width := c.borderValue(attrs, args, side, size, "width", single)
			col := c.borderValue(attrs, args, side, size, "color", single)
			colFalse := col == phpFalse
			if colFalse {
				col = ""
			}
			style := c.borderValue(attrs, args, side, size, "style", single)
			switch {
			case Truthy(S(width)):
				if args.Transparent && col == "" && !colFalse {
					col = "transparent"
				}
				c.AddProperty(prop, width+" "+style+" "+col)
			case single && Truthy(S(col)):
				c.AddProperty(prop+"-color", col)
				if Truthy(S(style)) && storedBorderStyle(attrs, args, side, size, true) {
					c.AddProperty(prop+"-style", style)
				}
			case single && Truthy(S(style)):
				desktop := c.borderValue(attrs, args, side, "desktop", "width", single)
				tablet := c.borderValue(attrs, args, side, "tablet", "width", single)
				stored := storedBorderStyle(attrs, args, side, size, false)
				if stored || (size == "tablet" && Truthy(S(desktop))) || (size == "mobile" && Truthy(S(desktop)) && Truthy(S(tablet))) {
					c.AddProperty(prop+"-style", style)
				}
			}
		}
	}
	c.SetMediaState("desktop")
}

func storedBorderStyle(attrs V, args BorderArgs, side, size string, fallback bool) bool {
	keys := map[string][]string{
		"desktop": {args.Desktop},
		"tablet":  {args.Tablet, args.Desktop},
		"mobile":  {args.Mobile, args.Tablet, args.Desktop},
	}[size]
	if !fallback {
		keys = keys[:1]
	}
	for _, k := range keys {
		border := attrs.Get(k).Get("0")
		values := border.Get(side)
		if values.K == Arr && Truthy(values.Get("1")) {
			return true
		}
	}
	return false
}

// phpFalse is the colour get_border_value() answers false for.
const phpFalse = "\x00false"

// pick is PHP's ?: over strings.
func pick(values ...string) string {
	for _, v := range values {
		if Truthy(S(v)) {
			return v
		}
	}
	return values[len(values)-1]
}

func (c *CSS) borderValue(attrs V, args BorderArgs, side, size, what string, single bool) string {
	position := map[string]string{"color": "0", "style": "1", "width": "2"}[what]
	values := map[string]V{"desktop": S(""), "tablet": S(""), "mobile": S("")}
	units := map[string]string{}
	for s, key := range map[string]string{"mobile": args.Mobile, "tablet": args.Tablet, "desktop": args.Desktop} {
		border := attrs.Get(key).Idx("0")
		if border.K != Arr {
			continue
		}
		if u := border.Get("unit"); Truthy(u) {
			units[s] = u.String()
		}
		v := border.Get(side).Idx(position)
		if v.K == Null {
			v = S("")
		}
		values[s] = v
	}
	var value V
	var unit string
	switch size {
	case "desktop":
		value, unit = values["desktop"], units["desktop"]
	case "tablet":
		if what == "width" {
			value = values["desktop"]
			if values["tablet"].IsNumeric() {
				value = values["tablet"]
			}
		} else {
			value = values["desktop"]
			if Truthy(values["tablet"]) {
				value = values["tablet"]
			}
		}
		unit = pick(units["tablet"], units["desktop"])
	default:
		if what == "width" {
			value = values["desktop"]
			if Truthy(values["tablet"]) {
				value = values["tablet"]
			}
			if values["mobile"].IsNumeric() {
				value = values["mobile"]
			}
		} else {
			value = values["desktop"]
			if Truthy(values["tablet"]) {
				value = values["tablet"]
			}
			if Truthy(values["mobile"]) {
				value = values["mobile"]
			}
		}
		unit = pick(units["mobile"], units["tablet"], units["desktop"])
	}
	if what == "color" && Empty(value) && single {
		return ""
	}
	if Same(value, S("")) {
		value = S(map[string]string{"color": "transparent", "style": "solid", "width": ""}[what])
	}
	if unit == "" || unit == "0" {
		unit = "px"
	}
	switch what {
	case "color":
		if s, ok := colorOK(value, none, Hex2RGBA); ok {
			return s
		}
		return phpFalse
	case "width":
		if r := tokenRef(value); r != "" {
			return r
		}
		if value.IsNumeric() {
			return value.String() + unit
		}
		return ""
	}
	return value.String()
}

// StripAllTags is wp_strip_all_tags() of a CSS value.
func StripAllTags(s string) string {
	s = removeScriptStyle(s)
	return Trim(StripTags(s))
}

func isSpace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\v' || ch == '\f'
}

// RenderTypography is render_typography() of a typography attribute.
func (c *CSS) RenderTypography(attrs V, name string) {
	if Empty(attrs) || !attrs.Isset(name) {
		return
	}
	font := attrs.Get(name)
	if Empty(font) || font.K != Arr {
		return
	}
	if first := font.Get("0"); first.K == Arr && !Empty(first) {
		font = first
	}
	sizeType := emptyOr(font, "sizeType", "px")
	lineType := font.Get("lineType").String()
	if lineType == "-" {
		lineType = ""
	}
	letterType := "px"
	pickLetter := font.Get("letterSpacingType")
	if !Truthy(pickLetter) {
		pickLetter = B(Truthy(font.Get("letterType")))
	}
	if Truthy(pickLetter) {
		letterType = font.Get("letterType").String()
	}
	device := func(index, key string) {
		if v := font.Get("size").Idx(index); Truthy(v) {
			c.AddProperty("font-size", GetFontSize(v, sizeType))
		}
		line := font.Get("lineHeight")
		for _, k := range []string{key, index} {
			v := line.Idx(k)
			if r := tokenRef(v); r != "" {
				c.AddProperty("line-height", r)
			} else if Truthy(v) && !IsAlias(v) {
				c.AddProperty("line-height", v.String()+lineType)
			}
		}
		spacing := font.Get("letterSpacing")
		if index == "0" && spacing.K != Arr {
			if r := tokenRef(spacing); r != "" {
				c.AddProperty("letter-spacing", r)
			} else if numeric(spacing) {
				c.AddProperty("letter-spacing", spacing.String()+letterType)
			}
			return
		}
		for _, k := range []string{key, index} {
			v := spacing.Idx(k)
			if r := tokenRef(v); r != "" {
				c.AddProperty("letter-spacing", r)
			} else if numeric(v) {
				c.AddProperty("letter-spacing", v.String()+letterType)
			}
		}
	}
	device("0", "desktop")
	google := false
	if family := font.Get("family"); Truthy(family) && !family.Is("inherit") {
		google = Truthy(font.Get("google"))
		load := google && (Truthy(font.Get("loadGoogle")) || !font.Isset("loadGoogle"))
		variant, subset := S(""), S("")
		if font.Isset("variant") {
			variant = font.Get("variant")
		}
		if font.Isset("subset") {
			subset = font.Get("subset")
		}
		c.AddProperty("font-family", c.RenderFontFamily(family, load, variant, subset))
		if style := font.Get("style"); Truthy(style) && !style.Is("normal") {
			c.AddPropertyV("font-style", style)
		}
	}
	if Truthy(font.Get("weight")) {
		c.AddProperty("font-weight", RenderFontWeight(font.Get("weight"), google))
	}
	if Truthy(font.Get("textTransform")) {
		c.AddPropertyV("text-transform", font.Get("textTransform"))
	}
	if Truthy(font.Get("color")) {
		c.AddProperty("color", SanitizeColor(font.Get("color"), none))
	}
	c.SetMediaState("tablet")
	device("1", "tablet")
	c.SetMediaState("mobile")
	device("2", "mobile")
	c.SetMediaState("desktop")
}

// IsVariableValue is is_variable_value().
func IsVariableValue(v V) bool {
	if v.K != Str {
		return false
	}
	_, ok := spacingSizes[v.S]
	return ok
}

// variableGap is get_variable_gap_value(), false as ok false.
func variableGap(v V) (string, bool) {
	if v.K != Str {
		return "", false
	}
	g, ok := gapSizes[v.S]
	return g, ok
}

// RenderGradient is render_gradient(), "" for PHP's false.
func RenderGradient(v V) string {
	if Empty(v) {
		return ""
	}
	return strings.ReplaceAll(v.String(), "var(u002du002dglobal", "var(--global")
}

// RenderOpacityFrom100 is render_opacity_from_100().
func (c *CSS) RenderOpacityFrom100(attrs V, name string) {
	v := attrs.Get(name)
	if !numeric(v) {
		return
	}
	switch {
	case v.Num().Float() < 10:
		c.AddProperty("opacity", "0.0"+v.String())
	case v.Num().Float() >= 100:
		c.AddProperty("opacity", "1")
	default:
		c.AddProperty("opacity", "0."+v.String())
	}
}

// rowGapValue is one size of render_row_gap(): the custom number with
// its unit, or the variable gap; ok false adds nothing.
func rowGapValue(attrs, value V, custom, index, unit string) (string, bool) {
	if value.Is("custom") {
		if v := attrs.Get(custom).Idx(index); numeric(v) {
			return v.String() + unit, true
		}
		return "", false
	}
	return variableGap(value)
}

// RenderRowGap is render_row_gap(): names holds the three keys of the
// array form, or the one key of the string form, whose tablet check
// reads the attribute named by the key's second byte as PHP's $name[1].
func (c *CSS) RenderRowGap(attrs V, names []string, property, custom, unitName string) {
	if Empty(attrs) || attrs.K != Arr || len(names) == 0 || names[0] == "" {
		return
	}
	unit := emptyOr(attrs, unitName, "px")
	list := len(names) == 3
	add := func(value V, index string, customOK bool) {
		if customOK && value.Is("custom") {
			if out, ok := rowGapValue(attrs, value, custom, index, unit); ok {
				c.AddProperty(property, out)
			}
			return
		}
		g, _ := variableGap(value)
		c.AddProperty(property, g)
	}
	if list {
		if v := attrs.Get(names[0]); Truthy(v) {
			add(v, "0", true)
		}
		if v := attrs.Get(names[1]); Truthy(v) {
			c.SetMediaState("tablet")
			add(v, "1", true)
		}
		if v := attrs.Get(names[2]); Truthy(v) {
			c.SetMediaState("mobile")
			add(v, "2", true)
		}
		c.SetMediaState("desktop")
		return
	}
	name := names[0]
	if v := attrs.Get(name).Idx("0"); Truthy(v) {
		add(v, "0", true)
	}
	second := ""
	if len(name) > 1 {
		second = name[1:2]
	}
	if v := attrs.Get(second); second != "" && Truthy(v) {
		c.SetMediaState("tablet")
		add(v, "1", false)
	} else if v := attrs.Get(name).Idx("1"); Truthy(v) {
		c.SetMediaState("tablet")
		add(v, "1", true)
	}
	if v := attrs.Get(name).Idx("2"); Truthy(v) {
		c.SetMediaState("mobile")
		add(v, "2", true)
	}
	c.SetMediaState("desktop")
}

// RenderRowGapProperty is render_row_gap_property() of the array form;
// ok false is PHP's false from an unknown gap name.
func (c *CSS) RenderRowGapProperty(attrs V, names [3]string, device, custom, unitName string) (string, bool) {
	if Empty(attrs) || attrs.K != Arr {
		return "", true
	}
	unit := emptyOr(attrs, unitName, "px")
	if Truthy(attrs.Get(names[0])) {
		attrs = attrs.Copy()
		if !Truthy(attrs.Get(names[1])) {
			attrs.Set(names[1], attrs.Get(names[0]))
		}
		if !Truthy(attrs.Get(names[2])) {
			attrs.Set(names[2], attrs.Get(names[1]))
		}
		if attrs.Get(names[1]).Is("custom") && !Truthy(attrs.Get(custom).Idx("1")) {
			fill := attrs.Get(custom).Idx("0")
			if fill.K == Null {
				fill = S("")
			}
			attrs.Set(custom, setIndex(attrs.Get(custom), "1", fill))
		}
		if attrs.Get(names[2]).Is("custom") && !Truthy(attrs.Get(custom).Idx("2")) {
			attrs.Set(custom, setIndex(attrs.Get(custom), "2", attrs.Get(custom).Idx("1")))
		}
	}
	i := map[string]int{"tablet": 1, "mobile": 2}[device]
	value := attrs.Get(names[i])
	if !Truthy(value) {
		return "", true
	}
	if value.Is("custom") {
		out, _ := rowGapValue(attrs, value, custom, sideKeys[i], unit)
		return out, true
	}
	return variableGap(value)
}

// setIndex is $v[ $k ] = $x on a value PHP may write into: an array, or
// null and false, which become one, or a string, whose byte at an offset
// becomes the first of x, padded with spaces. Where PHP stops with an
// error v is kept.
func setIndex(v V, k string, x V) V {
	switch v.K {
	case Arr:
		v = v.Copy()
	case Null:
		v = NewArray()
	case Bool:
		if v.I != 0 {
			return v
		}
		v = NewArray()
	case Str:
		n, ok := intKey(k)
		b := x.String()
		if !ok || b == "" || x.K == Arr {
			return v
		}
		if n < 0 {
			n += int64(len(v.S))
		}
		if n < 0 {
			return v
		}
		s := []byte(v.S)
		for int64(len(s)) <= n {
			s = append(s, ' ')
		}
		s[n] = b[0]
		return S(string(s))
	default:
		return v
	}
	v.Set(k, x)
	return v
}

// shadowTokenKey is the shadow item key that binds a whole shadow to a token.
const shadowTokenKey = "shadowToken"

// RenderShadow is render_shadow() with its defaults, false as ok false.
func (c *CSS) RenderShadow(shadow, defaults V) (string, bool) {
	if shadow.K != Arr {
		return "", false
	}
	token := shadow.Get(shadowTokenKey)
	if r := tokenRef(token); r != "" {
		return r, true
	}
	if IsAlias(token) {
		return "", false
	}
	if !Empty(defaults) {
		shadow = normalizeShadow(shadow, defaults)
	}
	if Empty(shadow) {
		return "", false
	}
	for _, k := range []string{"color", "opacity", "hOffset", "vOffset", "blur", "spread", "inset"} {
		if !shadow.Isset(k) {
			return "", false
		}
	}
	leg := func(k string) (string, bool) {
		v := shadow.Get(k)
		if r := tokenRef(v); r != "" {
			return r, true
		}
		if IsAlias(v) {
			return "", false
		}
		if Truthy(v) {
			return v.String() + "px", true
		}
		return "0px", true
	}
	parts := make([]string, 0, 5)
	for _, k := range []string{"hOffset", "vOffset", "blur", "spread"} {
		s, ok := leg(k)
		if !ok {
			return "", false
		}
		parts = append(parts, s)
	}
	col := S("#000000")
	if Truthy(shadow.Get("color")) {
		col = shadow.Get("color")
	}
	rendered, ok := colorOK(col, shadow.Get("opacity"), Hex2RGBA)
	if !ok {
		return "", false
	}
	out := strings.Join(parts, " ") + " " + rendered
	if Truthy(shadow.Get("inset")) {
		out = "inset " + out
	}
	return out, true
}

// normalizeShadow is normalize_shadow_defaults().
func normalizeShadow(shadow, defaults V) V {
	pick := func(k string) V {
		if v := shadow.Get(k); v.K != Null && !v.Is("") {
			return v
		}
		return defaults.Get(k)
	}
	out := NewArray()
	for _, k := range []string{"hOffset", "vOffset", "blur", "spread", "color"} {
		out.Set(k, pick(k))
	}
	if o := shadow.Get("opacity"); numeric(o) {
		out.Set("opacity", o)
	} else {
		out.Set("opacity", defaults.Get("opacity"))
	}
	out.Set("inset", B(Truthy(shadow.Get("inset"))))
	return out
}

// RenderLegacyShadow is render_legacy_shadow() of a positional shadow.
func (c *CSS) RenderLegacyShadow(box, defaults V) string {
	at := func(k string) V {
		if v := box.Get(k); v.K != Null {
			return v
		}
		return S("")
	}
	s, _ := c.RenderShadow(Map("color", at("1"), "opacity", at("2"), "hOffset", at("3"), "vOffset", at("4"), "blur", at("5"), "spread", at("6"), "inset", Truthy(box.Get("7"))), defaults)
	return s
}
