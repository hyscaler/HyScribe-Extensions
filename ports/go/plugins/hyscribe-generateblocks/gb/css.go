// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"strconv"
	"strings"
)

// DynCSS is GenerateBlocks_Dynamic_CSS: rules grouped by selector in the
// order the selectors first held rules.
type DynCSS struct {
	selector string
	css      string
	order    []string
	rules    map[string][]string
}

func NewCSS() *DynCSS { return &DynCSS{rules: map[string][]string{}} }

// Select is set_selector().
func (c *DynCSS) Select(s string) *DynCSS {
	if c.selector != "" {
		c.flush()
	}
	c.selector = s
	return c
}

func (c *DynCSS) flush() {
	if c.css == "" {
		return
	}
	list, seen := c.rules[c.selector]
	if !seen {
		c.order = append(c.order, c.selector)
	}
	for _, r := range list {
		if r == c.css {
			c.css = ""
			return
		}
	}
	c.rules[c.selector] = append(list, c.css)
	c.css = ""
}

// Output is css_output(): selector, rules pairs.
func (c *DynCSS) Output() []Rules {
	c.flush()
	out := make([]Rules, 0, len(c.order))
	for _, s := range c.order {
		out = append(out, Rules{s, c.rules[s]})
	}
	return out
}

// Rules are a selector's rules.
type Rules struct {
	Selector string
	Rules    []string
}

// hasNumber is generateblocks_has_number_value().
func hasNumber(v V) bool {
	return Truthy(v) || (v.K == Int && v.I == 0) || v.Is("0")
}

func isZero(v V) bool { return (v.K == Int && v.I == 0) || v.Is("0") }

// Add is add_property() with no unit.
func (c *DynCSS) Add(prop string, v V) { c.AddUnit(prop, v, none) }

// AddUnit is add_property( $property, $value, $unit ), unit false when null.
func (c *DynCSS) AddUnit(prop string, v V, unit V) {
	if Empty(v) && !v.IsNumeric() {
		return
	}
	if v.K == Arr {
		any := false
		for _, x := range v.Values() {
			if x.IsNumeric() || Truthy(x) {
				any = true
			}
		}
		if !any {
			return
		}
		side := func(i int) V { return v.Get(strconv.Itoa(i)) }
		t, r, b, l := side(0), side(1), side(2), side(3)
		if hasNumber(t) && hasNumber(r) && hasNumber(b) && hasNumber(l) {
			value := shorthand(t, r, b, l, unit)
			if prop == "border-width" {
				c.css += "border-style: solid;"
			}
			c.css += prop + ":" + value + ";"
			return
		}
		names := [4]string{prop + "-top", prop + "-right", prop + "-bottom", prop + "-left"}
		switch prop {
		case "border-radius":
			names = [4]string{"border-top-left-radius", "border-top-right-radius", "border-bottom-right-radius", "border-bottom-left-radius"}
		case "border-width":
			names = [4]string{"border-top-width", "border-right-width", "border-bottom-width", "border-left-width"}
		}
		styles := [4]string{"border-top-style: solid;", "border-right-style: solid;", "border-bottom-style: solid;", "border-left-style: solid;"}
		for i, x := range [4]V{t, r, b, l} {
			if !hasNumber(x) {
				continue
			}
			if prop == "border-width" {
				c.css += styles[i]
			}
			u := unit.String()
			if !x.IsNumeric() || isZero(x) {
				u = ""
			}
			c.css += names[i] + ":" + x.String() + u + ";"
		}
		return
	}
	value := v.String()
	if Truthy(unit) && v.IsNumeric() {
		value += unit.String()
	}
	c.css += prop + ":" + value + ";"
}

// shorthand is generateblocks_get_shorthand_css().
func shorthand(t, r, b, l, unit V) string {
	if t.Is("") && r.Is("") && b.Is("") && l.Is("") {
		return ""
	}
	vals := []string{}
	for _, x := range []V{t, r, b, l} {
		s := "0"
		if Truthy(x) {
			switch {
			case x.IsNumeric() && Truthy(unit):
				s = floatString(x.Float(), 14) + unit.String()
			case x.Is("0px"):
				s = "0"
			default:
				s = x.String()
			}
		}
		vals = append(vals, s)
	}
	if vals[1] == vals[3] {
		vals = vals[:3]
		if vals[0] == vals[2] {
			vals = vals[:2]
			if vals[0] == vals[1] {
				vals = vals[:1]
			}
		}
	}
	return strings.Join(vals, " ")
}

// Data are the rules of one block or of the page by media query, in
// generateblocks_get_compiled_css()'s order.
type Data struct{ Main, Desktop, Tablet, TabletOnly, Mobile string }

// parsed is generateblocks_get_parsed_css().
func parsed(rules []Rules) string {
	var b strings.Builder
	for _, r := range rules {
		n := 0
		var tmp strings.Builder
		tmp.WriteString(r.Selector + "{")
		for _, x := range r.Rules {
			if x == "" || x == "0" {
				continue
			}
			n++
			tmp.WriteString(x)
		}
		tmp.WriteString("}")
		if n > 0 {
			b.WriteString(tmp.String())
		}
	}
	return b.String()
}

// Sheets are the five DynCSS objects of a legacy get_css_data().
type Sheets struct{ Main, Desktop, Tablet, TabletOnly, Mobile *DynCSS }

func newSheets() Sheets {
	return Sheets{NewCSS(), NewCSS(), NewCSS(), NewCSS(), NewCSS()}
}

// Group is generateblocks_group_css_data() of one block's sheets.
func (d *Data) Group(s Sheets) {
	d.Main += parsed(s.Main.Output())
	d.Desktop += parsed(s.Desktop.Output())
	d.Tablet += parsed(s.Tablet.Output())
	d.TabletOnly += parsed(s.TabletOnly.Output())
	d.Mobile += parsed(s.Mobile.Output())
}

// MediaQueries are generateblocks_get_media_queries() unfiltered.
var MediaQueries = map[string]string{
	"desktop":        "(min-width: 1025px)",
	"desktop_tablet": "(min-width: 768px)",
	"tablet_only":    "(max-width: 1024px) and (min-width: 768px)",
	"tablet":         "(max-width: 1024px)",
	"mobile":         "(max-width: 767px)",
}

// Compiled is generateblocks_get_compiled_css() of the data, queries the
// filtered media queries.
func (d Data) Compiled(queries map[string]string) string {
	css := d.Main
	for _, q := range []struct{ name, css string }{
		{"desktop", d.Desktop}, {"tablet", d.Tablet}, {"tablet_only", d.TabletOnly}, {"mobile", d.Mobile},
	} {
		if q.css != "" {
			css += "@media " + queries[q.name] + " {" + q.css + "}"
		}
	}
	return css
}

// hex2rgba is generateblocks_hex2rgba(); null for an empty colour.
func hex2rgba(hex, alpha V) V {
	if Empty(hex) {
		return none
	}
	if (alpha.K == Int && alpha.I == 1) || !alpha.IsNumeric() {
		return hex
	}
	s := hex.String()
	if hex.K == Str && s[0] != '#' {
		return hex
	}
	s = strings.ReplaceAll(s, "#", "")
	var r, g, b int64
	if len(s) == 3 {
		r, g, b = hexdec(s[0:1]+s[0:1]), hexdec(s[1:2]+s[1:2]), hexdec(s[2:3]+s[2:3])
	} else {
		r, g, b = hexdec(substr(s, 0, 2)), hexdec(substr(s, 2, 2)), hexdec(substr(s, 4, 2))
	}
	return S("rgba(" + strconv.FormatInt(r, 10) + ", " + strconv.FormatInt(g, 10) + ", " + strconv.FormatInt(b, 10) + ", " + alpha.String() + ")")
}

func substr(s string, at, n int) string {
	if at >= len(s) {
		return ""
	}
	if at+n > len(s) {
		n = len(s) - at
	}
	return s[at : at+n]
}

// hexdec is PHP's hexdec(), which skips any character that is not a hex digit.
func hexdec(s string) int64 {
	var n int64
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			n = n*16 + int64(c-'0')
		case c >= 'a' && c <= 'f':
			n = n*16 + int64(c-'a'+10)
		case c >= 'A' && c <= 'F':
			n = n*16 + int64(c-'A'+10)
		}
	}
	return n
}

// flexAlign is generateblocks_get_flexbox_alignment().
func flexAlign(v V) V {
	switch {
	case v.Is("left"), v.Is("top"):
		return S("flex-start")
	case v.Is("right"), v.Is("bottom"):
		return S("flex-end")
	}
	return v
}

// floatAlign is generateblocks_get_float_alignment().
func floatAlign(v V) V {
	switch {
	case v.Is("floatLeft"):
		return S("left")
	case v.Is("floatRight"):
		return S("right")
	case v.Is("floatNone"):
		return S("none")
	}
	return v
}

// arrVal is generateblocks_get_array_attribute_value().
func arrVal(name string, a V) V {
	if v := a.Get(name); v.K != Null {
		return v
	}
	return S("")
}

func isset(s V, k string) V {
	if v := s.Get(k); v.K != Null {
		return v
	}
	return S("")
}

// layoutCSS is generateblocks_add_layout_css().
func layoutCSS(c *DynCSS, s V, device string) {
	if Truthy(s.Get("useInnerContainer")) {
		return
	}
	for _, p := range [][2]string{{"display", "display"}, {"flex-direction", "flexDirection"}, {"flex-wrap", "flexWrap"},
		{"align-items", "alignItems"}, {"justify-content", "justifyContent"}, {"column-gap", "columnGap"}, {"row-gap", "rowGap"},
		{"z-index", "zindex"}, {"position", "position"}, {"overflow-x", "overflowX"}, {"overflow-y", "overflowY"}} {
		c.Add(p[0], isset(s, p[1]+device))
	}
}

// sizingCSS is generateblocks_add_sizing_css().
func sizingCSS(c *DynCSS, s V, device string) {
	opts := [][2]string{{"width", "width"}, {"height", "height"}, {"min-width", "minWidth"}, {"min-height", "minHeight"},
		{"max-width", "maxWidth"}, {"max-height", "maxHeight"}}
	inner, grid := Truthy(s.Get("useInnerContainer")), Truthy(s.Get("isGrid"))
	for _, p := range opts {
		if (inner || grid) && p[0] == "max-width" || grid && (p[0] == "width" || p[0] == "min-width") {
			continue
		}
		v := arrVal(p[1]+device, s.Get("sizing"))
		if p[0] == "max-width" && Truthy(s.Get("useGlobalMaxWidth")) && device == "" {
			v = S("var(--gb-container-width)")
		}
		c.Add(p[0], v)
	}
}

// flexChildCSS is generateblocks_add_flex_child_css().
func flexChildCSS(c *DynCSS, s V, device string) {
	if Truthy(s.Get("isGrid")) {
		return
	}
	for _, p := range [][2]string{{"flex-grow", "flexGrow"}, {"flex-shrink", "flexShrink"}, {"flex-basis", "flexBasis"}, {"order", "order"}} {
		c.Add(p[0], isset(s, p[1]+device))
	}
}

// typographyCSS is generateblocks_add_typography_css().
func typographyCSS(c *DynCSS, s V, device string) {
	for _, p := range [][2]string{{"font-family", "fontFamily"}, {"font-size", "fontSize"}, {"line-height", "lineHeight"},
		{"letter-spacing", "letterSpacing"}, {"font-weight", "fontWeight"}, {"text-transform", "textTransform"}, {"text-align", "textAlign"}} {
		v := arrVal(p[1]+device, s.Get("typography"))
		if p[1] == "fontFamily" && Truthy(v) && Truthy(s.Get("fontFamilyFallback")) {
			v = S(v.String() + ", " + s.Get("fontFamilyFallback").String())
		}
		c.Add(p[0], v)
	}
}

func list4(a, b, c, d V) V {
	l := NewArray()
	for _, x := range []V{a, b, c, d} {
		l.Push(x)
	}
	return l
}

func sides(prefix string, names [4]string, device string, from V) V {
	return list4(arrVal(prefix+names[0]+device, from), arrVal(prefix+names[1]+device, from),
		arrVal(prefix+names[2]+device, from), arrVal(prefix+names[3]+device, from))
}

var trbl = [4]string{"Top", "Right", "Bottom", "Left"}

// spacingCSS is generateblocks_add_spacing_css().
func spacingCSS(c *DynCSS, s V, device string) {
	if Truthy(s.Get("useInnerContainer")) {
		c.AddUnit("padding", list4(B(false), B(false), B(false), B(false)), none)
	} else {
		c.Add("padding", sides("padding", trbl, device, s.Get("spacing")))
	}
	c.Add("margin", sides("margin", trbl, device, s.Get("spacing")))
}

// borderCSS is generateblocks_add_border_css().
func borderCSS(c *DynCSS, s V, device string) {
	borders := s.Get("borders")
	c.Add("border-radius", list4(arrVal("borderTopLeftRadius"+device, borders), arrVal("borderTopRightRadius"+device, borders),
		arrVal("borderBottomRightRadius"+device, borders), arrVal("borderBottomLeftRadius"+device, borders)))
	type pv struct {
		prop string
		v    V
	}
	var groups []string
	values := map[string][]pv{}
	for _, side := range trbl {
		short := "border-" + strings.ToLower(side)
		for _, part := range []string{"Width", "Style", "Color"} {
			v := arrVal("border"+side+part+device, borders)
			if Truthy(v) || v.IsNumeric() {
				if _, ok := values[short]; !ok {
					groups = append(groups, short)
				}
				values[short] = append(values[short], pv{short + "-" + strings.ToLower(part), v})
			}
		}
	}
	if len(groups) == 0 {
		return
	}
	joined := func(g string) string {
		parts := []string{}
		for _, x := range values[g] {
			parts = append(parts, x.v.String())
		}
		return strings.Trim(strings.Join(parts, " "), " \t\n\r\x00\x0b")
	}
	if len(groups) == 4 {
		first := joined(groups[0])
		equal := true
		for _, g := range groups[1:] {
			if joined(g) != first {
				equal = false
			}
		}
		if equal {
			c.Add("border", S(joined("border-top")))
			return
		}
	}
	for _, g := range groups {
		if len(values[g]) == 3 {
			c.Add(g, S(joined(g)))
			continue
		}
		for _, x := range values[g] {
			c.Add(x.prop, x.v)
		}
	}
}

// borderColorCSS is generateblocks_add_border_color_css().
func borderColorCSS(c *DynCSS, s V, state string) {
	var props []string
	var vals []V
	for _, side := range trbl {
		v := arrVal("border"+side+"Color"+state, s.Get("borders"))
		if Truthy(v) {
			props = append(props, "border-"+strings.ToLower(side)+"-color")
			vals = append(vals, v)
		}
	}
	if len(props) == 0 {
		return
	}
	if len(props) == 4 {
		equal := true
		for _, v := range vals[1:] {
			if v.String() != vals[0].String() {
				equal = false
			}
		}
		if equal {
			c.Add("border-color", vals[0])
			return
		}
	}
	for i, p := range props {
		c.Add(p, vals[i])
	}
}
