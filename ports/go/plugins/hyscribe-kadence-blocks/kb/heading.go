// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"regexp"
	"strconv"
	"strings"
)

// unitOr is ( ! isset( $a[ $key ] ) ? $fallback : $a[ $key ] ).
func unitOr(a V, key, fallback string) string {
	if !a.Isset(key) {
		return fallback
	}
	return a.Get(key).String()
}

// emptyOr is ( empty( $a[ $key ] ) ? $fallback : $a[ $key ] ).
func emptyOr(a V, key, fallback string) string {
	if Empty(a.Get(key)) {
		return fallback
	}
	return a.Get(key).String()
}

func numeric(v V) bool { return v.K != Null && v.IsNumeric() }

// googleOf is the two lines that decide whether a family loads from
// Google Fonts: googleFont set, and loadGoogleFont set or absent.
func googleOf(a V, google, load string) bool {
	return Truthy(a.Get(google)) && (Truthy(a.Get(load)) || !a.Isset(load))
}

func headingCSSBuild(c *CSS, a V, id, styleID string) {
	c.SetStyleID("kb-advancedheading" + styleID)
	base := ".wp-block-kadence-advancedheading.kt-adv-heading" + id
	data := base + `[data-kb-block="kb-adv-heading` + id + `"]`
	main := base + ", " + data
	c.SetSelector(main)
	if a.Get("htmlTag").Is("span") {
		c.AddProperty("display", "block")
	}
	marginType := unitOr(a, "marginType", "px")
	for _, side := range []string{"top", "right", "bottom", "left"} {
		v := a.Get(side + "Margin")
		if !numeric(v) {
			continue
		}
		c.AddProperty("margin-"+side, v.String()+marginType)
		if side == "top" && v.Float() < 0 && Truthy(a.Get("background")) {
			c.AddProperty("position", "relative")
		}
	}
	c.RenderResponsiveRange(a, "maxWidth", "max-width", "")
	if Truthy(a.Get("maxWidth").Idx("0")) && Truthy(a.Get("align")) {
		if a.Get("align").Is("center") {
			c.AddProperty("margin-right", "auto")
			c.AddProperty("margin-left", "auto")
		}
		if a.Get("align").Is("right") {
			c.AddProperty("margin-right", "0px")
			c.AddProperty("margin-left", "auto")
		}
	}
	c.RenderMeasureOutput(a, "padding", "padding", MeasureArgs{})
	c.RenderMeasureOutput(a, "margin", "margin", MeasureArgs{})
	if Truthy(a.Get("align")) {
		c.AddPropertyV("text-align", a.Get("align"))
	}
	sizeType := unitOr(a, "sizeType", "px")
	lineType := emptyOr(a, "lineType", "px")
	heightType := emptyOr(a, "fontHeightType", "")
	responsive := func(single string, index string) {
		if Truthy(a.Get(single)) {
			c.AddProperty("font-size", a.Get(single).String()+sizeType)
		} else if v := a.Get("fontSize").Idx(index); Truthy(v) {
			c.AddProperty("font-size", GetFontSize(v, sizeType))
		}
	}
	lines := func(single string, index string) {
		if Truthy(a.Get(single)) {
			c.AddProperty("line-height", a.Get(single).String()+lineType)
		} else if v := a.Get("fontHeight").Idx(index); Truthy(v) {
			c.AddProperty("line-height", v.String()+heightType)
		}
	}
	responsive("size", "0")
	lines("lineHeight", "0")
	if Truthy(a.Get("fontWeight")) {
		c.AddProperty("font-weight", RenderFontWeight(a.Get("fontWeight"), true))
	}
	if Truthy(a.Get("fontStyle")) {
		c.AddPropertyV("font-style", a.Get("fontStyle"))
	}
	if Truthy(a.Get("typography")) {
		variant := none
		if Truthy(a.Get("fontVariant")) {
			variant = a.Get("fontVariant")
		}
		c.AddProperty("font-family", c.RenderFontFamily(a.Get("typography"), googleOf(a, "googleFont", "loadGoogleFont"), variant, none))
	}
	if Truthy(a.Get("textTransform")) {
		c.AddPropertyV("text-transform", a.Get("textTransform"))
	}
	spacingType := unitOr(a, "letterSpacingType", "px")
	for _, pair := range [][2]string{{"letterSpacing", ""}, {"tabletLetterSpacing", "tablet"}, {"mobileLetterSpacing", "mobile"}} {
		if v := a.Get(pair[0]); numeric(v) {
			if pair[1] != "" {
				c.SetMediaState(pair[1])
			}
			c.AddProperty("letter-spacing", v.String()+spacingType)
			c.SetMediaState("desktop")
		}
	}
	gradient := Truthy(a.Get("enableTextGradient"))
	classColor := func(value, class, property string) {
		if !Truthy(a.Get(value)) || gradient {
			return
		}
		noClass := !Truthy(a.Get(class))
		if c.page.Host.KadenceTheme() || !strings.HasPrefix(a.Get(value).String(), "palette") {
			if noClass {
				c.AddProperty(property, RenderColor(a.Get(value), none))
			}
			return
		}
		c.AddProperty(property, RenderColor(a.Get(value), none))
	}
	classColor("color", "colorClass", "color")
	if Truthy(a.Get("textGradient")) && gradient {
		c.SetSelector(base + ", " + data + " .kb-adv-text-inner")
		c.AddPropertyV("background-image", a.Get("textGradient"))
		c.AddProperty("background-clip", "text")
		c.AddProperty("-webkit-box-decoration-break", "clone")
		c.AddProperty("box-decoration-break", "clone")
		c.AddProperty("-webkit-background-clip", "text")
		c.AddProperty("-webkit-text-fill-color", "transparent")
		c.SetSelector(main)
	}
	classColor("background", "backgroundColorClass", "background-color")
	if Truthy(a.Get("enableTextShadow")) || Truthy(a.Get("textShadow").Idx("0").Get("enable")) {
		if Empty(a.Get("textShadow")) {
			a = a.Copy()
			shadow := NewArray()
			shadow.Set("hOffset", I(1))
			shadow.Set("vOffset", I(1))
			shadow.Set("blur", I(1))
			shadow.Set("color", S("#000000"))
			shadow.Set("opacity", F(0.2))
			list := NewArray()
			list.Push(shadow)
			a.Set("textShadow", list)
		}
		textShadow(c, a)
		c.SetMediaState("desktop")
	}
	for i, pair := range [][2]string{{"textOrientation", ""}, {"tabletTextOrientation", "tablet"}, {"mobileTextOrientation", "mobile"}} {
		if !a.Isset(pair[0]) {
			continue
		}
		if pair[1] != "" {
			c.SetMediaState(pair[1])
		}
		textOrientation(c, a.Get(pair[0]))
		maxHeight(c, a, sideKeys[i], pair[0])
	}
	c.SetMediaState("tablet")
	responsive("tabSize", "1")
	lines("tabLineHeight", "1")
	if Truthy(a.Get("tabletAlign")) {
		c.AddProperty("text-align", a.Get("tabletAlign").String()+"!important")
	}
	c.SetMediaState("mobile")
	responsive("mobileSize", "2")
	lines("mobileLineHeight", "2")
	if Truthy(a.Get("mobileAlign")) {
		c.AddProperty("text-align", a.Get("mobileAlign").String()+"!important")
	}
	c.SetMediaState("desktop")
	c.RenderBorderStyles(a, "borderStyle", true, BorderArgs{Transparent: true})
	radiusUnit := emptyOr(a, "borderRadiusUnit", "px")
	c.RenderBorderRadius(a, "borderRadius", radiusUnit)
	c.SetMediaState("tablet")
	c.RenderBorderRadius(a, "tabletBorderRadius", radiusUnit)
	c.SetMediaState("mobile")
	c.RenderBorderRadius(a, "mobileBorderRadius", radiusUnit)
	c.SetMediaState("desktop")
	if Truthy(a.Get("icon")) {
		c.SetSelector(data)
		c.AddProperty("display", "flex")
		c.AddProperty("gap", "0.25em")
		if a.Isset("align") {
			c.AddPropertyV("justify-content", a.Get("align"))
		}
		for _, pair := range [][2]string{{"tabletAlign", "tablet"}, {"mobileAlign", "mobile"}} {
			if Truthy(a.Get(pair[0])) {
				c.SetMediaState(pair[1])
				c.AddPropertyV("justify-content", a.Get(pair[0]))
				c.SetMediaState("desktop")
			}
		}
		if a.Isset("iconVerticalAlign") {
			c.AddPropertyV("align-items", a.Get("iconVerticalAlign"))
		} else {
			c.AddProperty("align-items", "center")
		}
		c.SetSelector(data + " .kb-adv-heading-icon svg")
		c.AddProperty("width", "1em")
		c.AddProperty("height", "1em")
		c.SetSelector(data + " .kb-adv-heading-icon")
		c.RenderColorOutput(a, "iconColor", "color", "")
		c.RenderResponsiveRange(a, "iconSize", "font-size", "iconSizeUnit")
		c.RenderMeasureOutput(a, "iconPadding", "padding", MeasureArgs{Unit: "iconPaddingUnit"})
		if a.Isset("lineHeight") {
			c.AddProperty("line-height", a.Get("lineHeight").String()+lineType)
		}
		if Truthy(a.Get("iconColorHover")) {
			c.SetSelector(data + ":hover .kb-adv-heading-icon")
			c.RenderColorOutput(a, "iconColorHover", "color", "")
		}
	}
	mark := base + " mark.kt-highlight, " + data + " mark.kt-highlight"
	c.SetSelector(mark)
	markCSS(c, a, true)
	c.SetSelector(base + " img.kb-inline-image, " + data + " img.kb-inline-image")
	width := a.Get("inlineImageWidth")
	if Empty(width) || width.K != Arr || !width.Isset("0") || !width.Get("0").IsNumeric() {
		c.AddProperty("width", "150px")
		c.AddProperty("display", "inline-block")
	}
	c.RenderResponsiveRange(a, "inlineImageWidth", "width", "")
	if Truthy(a.Get("inlineImageVerticalAlign")) {
		c.AddPropertyV("vertical-align", a.Get("inlineImageVerticalAlign"))
	}
	if Truthy(a.Get("useRatio")) && Truthy(a.Get("ratio")) {
		for _, ratio := range [][2]string{{"land43", "4 / 3"}, {"land32", "3 / 2"}, {"land169", "16 / 9"}, {"land21", "2 / 1"}, {"land31", "3 / 1"}, {"land41", "4 / 1"}, {"port34", "3 / 4"}, {"port23", "2 / 3"}, {"port916", "9 / 16"}, {"square", "1 / 1"}} {
			if Loose(a.Get("ratio"), S(ratio[0])) {
				c.AddProperty("aspect-ratio", ratio[1])
				c.AddProperty("object-fit", "cover")
				break
			}
		}
	}
	c.RenderBorderStyles(a, "inlineImageBorderStyles", false, BorderArgs{})
	imageUnit := emptyOr(a, "inlineImageBorderRadiusUnit", "px")
	c.RenderBorderRadius(a, "inlineImageBorderRadius", imageUnit)
	c.SetMediaState("tablet")
	c.RenderBorderRadius(a, "tabletInlineImageBorderRadius", imageUnit)
	c.SetMediaState("mobile")
	c.RenderBorderRadius(a, "mobileInlineImageBorderRadius", imageUnit)
	c.SetMediaState("desktop")
	link := ".kt-adv-heading-link" + id
	if Truthy(a.Get("linkColor")) {
		c.SetSelector(data + " a, " + link + ", " + link + " .kt-adv-heading" + id + `[data-kb-block="kb-adv-heading` + id + `"]`)
		c.AddProperty("color", RenderColor(a.Get("linkColor"), none))
	}
	if Truthy(a.Get("linkHoverColor")) {
		c.SetSelector(data + " a:hover, " + link + ":hover, " + link + ":hover .kt-adv-heading" + id + `[data-kb-block="kb-adv-heading` + id + `"]`)
		c.AddProperty("color", RenderColor(a.Get("linkHoverColor"), none))
	}
	if style := a.Get("linkStyle"); Truthy(style) {
		c.SetSelector(data + " a, a.kb-advanced-heading-link" + link)
		hover := data + " a:hover, a.kb-advanced-heading-link" + link + ":hover"
		switch {
		case style.Is("none"):
			c.AddProperty("text-decoration", "none")
		case style.Is("underline"):
			c.AddProperty("text-decoration", "underline")
			c.SetSelector(hover)
			c.AddProperty("text-decoration", "underline")
		case style.Is("hover_underline"):
			c.AddProperty("text-decoration", "none")
			c.SetSelector(hover)
			c.AddProperty("text-decoration", "underline")
		}
	}
	c.SetMediaState("tablet")
	c.SetSelector(mark)
	markSizes(c, a, "1")
	c.SetMediaState("mobile")
	markSizes(c, a, "2")
	c.SetMediaState("desktop")
}

// markSizes is the font size and line height of highlighted text on one
// device.
func markSizes(c *CSS, a V, index string) {
	if v := a.Get("markSize").Idx(index); Truthy(v) {
		c.AddProperty("font-size", GetFontSize(v, unitOr(a, "markSizeType", "px")))
	}
	if v := a.Get("markLineHeight").Idx(index); Truthy(v) {
		c.AddProperty("line-height", v.String()+unitOr(a, "markLineType", "px"))
	}
}

// markCSS is the highlight's desktop rules, which the Advanced Text and
// list item blocks share; heading is false for the list item's.
func markCSS(c *CSS, a V, heading bool) {
	if !heading {
		c.AddProperty("background-color", "unset")
	}
	if Truthy(a.Get("markLetterSpacing")) {
		c.AddProperty("letter-spacing", a.Get("markLetterSpacing").String()+unitOr(a, "markLetterSpacingType", "px"))
	}
	markSizes(c, a, "0")
	if Truthy(a.Get("markTypography")) {
		variant := none
		if Truthy(a.Get("markFontVariant")) {
			variant = a.Get("markFontVariant")
		}
		c.AddProperty("font-family", c.RenderFontFamily(a.Get("markTypography"), googleOf(a, "markGoogleFont", "markLoadGoogleFont"), variant, none))
	}
	if Truthy(a.Get("markFontWeight")) {
		c.AddProperty("font-weight", RenderFontWeight(a.Get("markFontWeight"), true))
	}
	if Truthy(a.Get("markFontStyle")) {
		c.AddPropertyV("font-style", a.Get("markFontStyle"))
	}
	if Truthy(a.Get("textGradient")) && Truthy(a.Get("enableTextGradient")) {
		c.AddProperty("-webkit-text-fill-color", "initial !important")
		c.AddProperty("-webkit-background-clip", "initial !important")
		c.AddProperty("background-clip", "initial !important")
	}
	markGradient := Truthy(a.Get("enableMarkGradient"))
	switch {
	case heading && Truthy(a.Get("markColor")) && !markGradient:
		c.AddProperty("color", RenderColor(a.Get("markColor"), none))
	case !heading && !markGradient:
		color := a.Get("markColor")
		if color.K == Null {
			color = S("#f76a0c")
		}
		c.AddProperty("color", RenderColor(color, none))
	case Truthy(a.Get("markGradient")) && markGradient:
		c.AddPropertyV("background-image", a.Get("markGradient"))
		c.AddProperty("-webkit-background-clip", "text")
		c.AddProperty("background-clip", "text")
		c.AddProperty("-webkit-text-fill-color", "transparent")
	}
	if Truthy(a.Get("enableMarkBackgroundGradient")) && Truthy(a.Get("markBackgroundGradient")) {
		c.AddPropertyV("background-image", a.Get("markBackgroundGradient"))
	}
	if Truthy(a.Get("markTextTransform")) {
		c.AddPropertyV("text-transform", a.Get("markTextTransform"))
	}
	alpha := func(key string) V {
		if Truthy(a.Get(key)) {
			return a.Get(key)
		}
		return I(1)
	}
	if Truthy(a.Get("markBG")) && !markGradient && !Truthy(a.Get("enableMarkBackgroundGradient")) {
		c.AddProperty("background", RenderColor(a.Get("markBG"), alpha("markBGOpacity")))
	}
	if Truthy(a.Get("markBorder")) {
		c.AddProperty("border-color", RenderColor(a.Get("markBorder"), alpha("markBorderOpacity")))
	}
	if Truthy(a.Get("markBorderWidth")) {
		c.AddProperty("border-width", a.Get("markBorderWidth").String()+"px")
	}
	if s := a.Get("markBorderStyle"); Truthy(s) && !s.Is("solid") {
		c.AddPropertyV("border-style", s)
	}
	c.RenderBorderStyles(a, "markBorderStyles", false, BorderArgs{})
	unit := emptyOr(a, "markBorderRadiusUnit", "px")
	c.RenderBorderRadius(a, "markBorderRadius", unit)
	c.AddProperty("-webkit-box-decoration-break", "clone")
	c.AddProperty("box-decoration-break", "clone")
	c.SetMediaState("tablet")
	c.RenderBorderRadius(a, "tabletMarkBorderRadius", unit)
	c.SetMediaState("mobile")
	c.RenderBorderRadius(a, "mobileMarkBorderRadius", unit)
	c.SetMediaState("desktop")
	c.RenderMeasureOutput(a, "markPadding", "padding", MeasureArgs{Desktop: "markPadding", Tablet: "markTabPadding", Mobile: "markMobilePadding"})
}

func textOrientation(c *CSS, o V) {
	for _, mode := range [][3]string{{"horizontal", "horizontal-tb", "mixed"}, {"stacked", "vertical-lr", "upright"}, {"sideways-down", "vertical-lr", "sideways"}, {"sideways-up", "sideways-lr", "sideways"}} {
		if Loose(o, S(mode[0])) {
			c.AddProperty("writing-mode", mode[1])
			c.AddProperty("text-orientation", mode[2])
			return
		}
	}
}

func maxHeight(c *CSS, a V, index, key string) {
	heights := a.Get("maxHeight")
	if heights.K != Arr || !Truthy(heights.Get(index)) || Same(a.Get(key), S("horizontal")) {
		return
	}
	unit := "px"
	if t := a.Get("maxHeightType").Idx(index); t.K != Null {
		unit = t.String()
	}
	c.AddProperty("max-height", heights.Get(index).String()+unit)
}

// cascade is get_cascading_value().
func cascade(fallback V, values ...V) V {
	for _, v := range values {
		if v.K != Null && !Same(v, S("")) {
			return v
		}
	}
	return fallback
}

func textShadow(c *CSS, a V) {
	desktop := a.Get("textShadow").Idx("0")
	tablet := a.Get("textShadowTablet").Idx("0")
	var shadows [3]V
	if Truthy(a.Get("textShadow")) && desktop.K == Arr && (Truthy(a.Get("enableTextShadow")) || Truthy(desktop.Get("enable"))) {
		s := desktop.Copy()
		for _, k := range []string{"hOffset", "vOffset", "blur"} {
			if s.Get(k).K == Null {
				s.Set(k, I(1))
			}
		}
		s.Set("color", s.Get("color"))
		if !s.Isset("opacity") {
			s.Set("opacity", F(1))
		}
		shadows[0] = s
	}
	keys := []string{"hOffset", "vOffset", "blur", "color", "opacity"}
	fallback := func(k string) V {
		if k == "color" {
			return none
		}
		return I(1)
	}
	if Truthy(a.Get("textShadowTablet")) && tablet.K == Arr {
		s := tablet.Copy()
		for _, k := range keys {
			s.Set(k, cascade(fallback(k), tablet.Get(k), desktop.Get(k)))
		}
		shadows[1] = s
	}
	if mobile := a.Get("textShadowMobile").Idx("0"); Truthy(a.Get("textShadowMobile")) && mobile.K == Arr {
		s := mobile.Copy()
		for _, k := range keys {
			s.Set(k, cascade(fallback(k), mobile.Get(k), tablet.Get(k), desktop.Get(k)))
		}
		shadows[2] = s
	}
	for i, s := range shadows {
		if Empty(s) {
			continue
		}
		part := func(k string) string {
			if Truthy(s.Get(k)) {
				return s.Get(k).String()
			}
			return "0"
		}
		shadow := part("hOffset") + "px " + part("vOffset") + "px " + part("blur") + "px "
		switch {
		case !Truthy(s.Get("color")):
			shadow += RenderColor(S("#000000"), s.Get("opacity"))
		case strings.Contains(s.Get("color").String(), "rgba"):
			shadow += RenderColor(s.Get("color"), none)
		default:
			shadow += RenderColor(s.Get("color"), s.Get("opacity"))
		}
		c.SetMediaState([]string{"desktop", "tablet", "mobile"}[i])
		c.AddProperty("text-shadow", shadow)
	}
}

var headingTags = []string{"heading", "p", "span", "div"}

// htmlTag is get_html_tag().
func htmlTag(a V, key, fallback string, allowed []string, levelKey string) string {
	tag := a.Get(key)
	if !Truthy(tag) || tag.K != Str {
		return fallback
	}
	for _, t := range allowed {
		if tag.S != t {
			continue
		}
		if t != "heading" {
			return t
		}
		level := a.Get(levelKey)
		if n, ok := validInt(level); ok && n >= 1 && n <= 6 {
			return "h" + I(n).String()
		}
		return "h2"
	}
	return fallback
}

// validInt is filter_var( $v, FILTER_VALIDATE_INT ).
func validInt(v V) (int64, bool) {
	switch v.K {
	case Int:
		return v.I, true
	case Bool:
		if v.I != 0 {
			return 1, true
		}
		return 0, false
	case Float:
		if v.F == float64(int64(v.F)) {
			return int64(v.F), true
		}
	case Str:
		s := Trim(v.S)
		body := strings.TrimPrefix(strings.TrimPrefix(s, "-"), "+")
		if body == "" || (len(body) > 1 && body[0] == '0') {
			return 0, false
		}
		for i := 0; i < len(body); i++ {
			if body[i] < '0' || body[i] > '9' {
				return 0, false
			}
		}
		n, err := strconv.ParseInt(s, 10, 64)
		return n, err == nil
	}
	return 0, false
}

// innerContent is get_inner_content(): what the first tag of that name holds.
func innerContent(content, tag string) string {
	re, err := regexp.Compile(`(?s)<\s*?` + regexp.QuoteMeta(tag) + `\b[^>]*>(.*?)</` + regexp.QuoteMeta(tag) + `\b[^>]*>`)
	if err != nil {
		return ""
	}
	if m := re.FindStringSubmatch(content); m != nil {
		return m[1]
	}
	return ""
}

// aosArgs is kadence_apply_aos_wrapper_args().
func aosArgs(a V, args *[][2]string) {
	if !Truthy(a.Get("kadenceAnimation")) {
		return
	}
	*args = append(*args, [2]string{"data-aos", a.Get("kadenceAnimation").String()})
	options := a.Get("kadenceAOSOptions")
	if !Truthy(options) || !options.Isset("0") {
		return
	}
	o := options.Idx("0")
	for _, k := range []string{"offset", "duration", "easing", "delay"} {
		if Truthy(o.Get(k)) {
			*args = append(*args, [2]string{"data-aos-" + k, o.Get(k).String()})
		}
	}
	if once := o.Get("once"); once.K != Null && !Same(once, S("")) {
		*args = append(*args, [2]string{"data-aos-once", once.String()})
	}
}

func attrString(args [][2]string) string {
	parts := make([]string, len(args))
	for i, kv := range args {
		parts[i] = kv[0] + `="` + EscAttr(kv[1]) + `"`
	}
	return strings.Join(parts, " ")
}

func headingHTML(p *Page, a V, id, content string) string {
	if strings.Contains(content, "kt-typed-text") {
		p.EnqueueScript("kadence-blocks-advancedheading")
	}
	icon := Truthy(a.Get("icon"))
	if strings.Contains(content, "kb-tooltips") || (icon && Truthy(a.Get("iconTooltip"))) {
		p.EnqueueScript("kadence-blocks-tippy")
	}
	wrap := icon || (Truthy(a.Get("enableTextGradient")) && !strings.Contains(content, "kt-typed-text"))
	if !wrap {
		if link := a.Get("link"); Truthy(link) && strings.Contains(link.String(), "[") {
			return setFirstHref(content, EscURLRaw(p.Host.Shortcodes(link.String())))
		}
		return content
	}
	tag := htmlTag(a, "htmlTag", "h2", headingTags, "level")
	text := innerContent(content, tag)
	animation := a.Get("kadenceAnimation")
	reveal := false
	for _, r := range []string{"reveal-left", "reveal-right", "reveal-up", "reveal-down"} {
		if animation.Is(r) {
			reveal = true
		}
	}
	side := emptyOr(a, "iconSide", "left")
	classes := []string{"kt-adv-heading" + id, "wp-block-kadence-advancedheading"}
	if icon {
		classes = append(classes, "kt-adv-heading-has-icon")
	}
	linked := Truthy(a.Get("link"))
	if linked && Truthy(a.Get("linkStyle")) {
		classes = append(classes, "hls-"+a.Get("linkStyle").String())
	}
	if Truthy(a.Get("className")) && !reveal && !linked {
		classes = append(classes, a.Get("className").String())
	}
	if Truthy(a.Get("colorClass")) {
		classes = append(classes, "has-"+a.Get("colorClass").String()+"-color", "has-text-color")
	}
	if Truthy(a.Get("backgroundColorClass")) {
		classes = append(classes, "has-"+a.Get("backgroundColorClass").String()+"-background-color", "has-background")
	}
	args := [][2]string{{"class", strings.Join(classes, " ")}, {"data-kb-block", "kb-adv-heading" + id}}
	if Truthy(a.Get("anchor")) {
		args = append(args, [2]string{"id", a.Get("anchor").String()})
	}
	aosArgs(a, &args)
	left, right := "", ""
	if icon {
		if side == "left" {
			left = headingIcon(p, a)
		}
		if side == "right" {
			right = headingIcon(p, a)
		}
	}
	content = "<" + tag + " " + attrString(args) + ">" + left + `<span class="kb-adv-text-inner">` + text + "</span>" + right + "</" + tag + ">"
	if linked {
		linkClasses := []string{"kb-advanced-heading-link", "kt-adv-heading-link" + id}
		if Truthy(a.Get("linkStyle")) {
			linkClasses = append(linkClasses, "hls-"+a.Get("linkStyle").String())
		}
		if !reveal && Truthy(a.Get("className")) {
			linkClasses = append(linkClasses, a.Get("className").String())
		}
		if Truthy(a.Get("class")) && !reveal {
			linkClasses = append(linkClasses, a.Get("class").String())
		}
		link := [][2]string{{"class", strings.Join(linkClasses, " ")}, {"href", EscURL(p.Host.Shortcodes(a.Get("link").String()))}}
		rel := ""
		if Truthy(a.Get("linkTarget")) {
			link = append(link, [2]string{"target", "_blank"})
			rel = "noreferrer noopener"
		}
		for _, pair := range [][2]string{{"linkNoFollow", "nofollow"}, {"linkSponsored", "sponsored"}} {
			if Truthy(a.Get(pair[0])) {
				if rel != "" {
					rel += " "
				}
				rel += pair[1]
			}
		}
		if rel != "" {
			link = append(link, [2]string{"rel", rel})
		}
		content = "<a " + attrString(link) + ">" + content + "</a>"
	}
	if reveal {
		wrapper := []string{"kb-adv-heading-wrap" + id, "kadence-advanced-heading-wrapper", "kadence-heading-clip-animation"}
		if Truthy(a.Get("class")) {
			wrapper = append(wrapper, a.Get("class").String())
		}
		content = "<div " + attrString([][2]string{{"class", strings.Join(wrapper, " ")}}) + ">" + content + "</div>"
	}
	return content
}

func headingIcon(p *Page, a V) string {
	name := a.Get("icon").String()
	side := emptyOr(a, "iconSide", "left")
	fill, stroke := "currentColor", ""
	if substr(name, 0, 2) == "fe" {
		fill, stroke = "none", "2"
	}
	title := emptyOr(a, "iconTitle", "")
	svg := p.RenderSVG(name, fill, stroke, title, title == "")
	tooltip := ""
	if t := a.Get("iconTooltip"); Truthy(t) {
		placement := ""
		if Truthy(a.Get("iconTooltipPlacement")) {
			placement = ` data-tooltip-placement="` + EscAttr(a.Get("iconTooltipPlacement").String()) + `"`
		}
		if Truthy(a.Get("iconTooltipDash")) {
			placement = ` data-kb-tooltip-dash="border"`
		}
		tooltip = ` data-kb-tooltip-content="` + EscAttr(t.String()) + `" tabindex="0"` + placement
	}
	return `<span class="kb-svg-icon-wrap kb-adv-heading-icon kb-svg-icon-` + EscAttr(name) + ` kb-adv-heading-icon-side-` + EscAttr(side) + `"` + tooltip + ">" + svg + "</span>"
}

// setFirstHref is WP_HTML_Tag_Processor's set_attribute( 'href' ) on the
// first link, which escapes a URL as esc_url() does.
func setFirstHref(content, href string) string {
	span, ok := firstTag(content, "a", "")
	if !ok {
		return content
	}
	return setAttribute(content, span, "href", EscURL(href))
}
