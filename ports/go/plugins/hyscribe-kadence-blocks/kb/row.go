// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"math"
	"strconv"
	"strings"
)

// looseIn is in_array( $v, $list ) with ==.
func looseIn(v V, list ...string) bool {
	for _, s := range list {
		if Loose(v, S(s)) {
			return true
		}
	}
	return false
}

// strictIn is `$v === $a || $v === $b ...`.
func strictIn(v V, list ...string) bool {
	for _, s := range list {
		if v.Is(s) {
			return true
		}
	}
	return false
}

// flexAlign is the switch of a vertical alignment to a flex value: the
// cases named map to themselves but top and bottom, anything else to center.
func flexAlign(v V, cases ...string) string {
	switch c := phpSwitch(v, cases...); c {
	case "":
		return "center"
	case "top":
		return "flex-start"
	case "bottom":
		return "flex-end"
	default:
		return c
	}
}

var allAligns = []string{"top", "bottom", "space-between", "space-around", "space-evenly", "stretch"}

// textJustify is the switch of a text alignment to justify-content.
func textJustify(v V) string {
	switch phpSwitch(v, "left", "right") {
	case "left":
		return "flex-start"
	case "right":
		return "flex-end"
	}
	return "center"
}

// backgroundImage is the background image of a column's bgImg item.
func backgroundImage(c *CSS, img V) {
	c.AddProperty("background-image", "url('"+img.Get("bgImg").String()+"')")
	addV(c, "background-size", firstOf("cover", img.Get("bgImgSize")))
	addV(c, "background-position", firstOf("center center", img.Get("bgImgPosition")))
	addV(c, "background-attachment", firstOf("scroll", img.Get("bgImgAttachment")))
	addV(c, "background-repeat", firstOf("no-repeat", img.Get("bgImgRepeat")))
	if a := img.Get("bgImgAttachment"); Truthy(a) && a.Is("fixed") && !c.page.filterBool("kadence_blocks_attachment_fixed_on_mobile", false) {
		c.SetMediaState("tabletPro")
		c.AddProperty("background-attachment", "scroll")
		c.SetMediaState("desktop")
	}
}

// anyNumeric is whether any of the keys is_number().
func anyNumeric(a V, keys ...string) bool {
	for _, k := range keys {
		if numeric(a.Get(k)) {
			return true
		}
	}
	return false
}

// anyNumericSide is whether any side of the measures is_number().
func anyNumericSide(a V, names ...string) bool {
	for _, n := range names {
		for _, k := range sideKeys {
			if numeric(a.Get(n).Idx(k)) {
				return true
			}
		}
	}
	return false
}

// columnVerticalAlign is the column block's set_vertical_align().
func columnVerticalAlign(c *CSS, state string, align, direction V, id string) {
	self, justify := "center", ""
	switch phpSwitch(align, allAligns...) {
	case "top":
		self, justify = "flex-start", "flex-start"
	case "bottom":
		self, justify = "flex-end", "flex-end"
	case "space-between", "space-around", "space-evenly", "stretch":
		justify = phpSwitch(align, allAligns...)
	default:
		justify = "center"
	}
	c.SetMediaState(state)
	c.SetSelector(".kt-row-column-wrap > .kadence-column" + id)
	c.AddProperty("align-self", self)
	c.SetSelector(".kt-inner-column-height-full:not(.kt-has-1-columns) > .wp-block-kadence-column.kadence-column" + id)
	c.AddProperty("align-self", "auto")
	c.SetSelector(".kt-inner-column-height-full:not(.kt-has-1-columns) > .wp-block-kadence-column.kadence-column" + id + " > .kt-inside-inner-col")
	if strictIn(direction, "horizontal", "horizontal-reverse") {
		c.AddProperty("align-items", self)
	} else {
		c.AddProperty("flex-direction", "column")
		c.AddProperty("justify-content", justify)
	}
}

var columnShadow = Map("hOffset", "0", "vOffset", "0", "blur", "14", "spread", "0", "color", "#000000", "opacity", 0.2)

// columnCSS is Kadence_Blocks_Column_Block::build_css().
func columnCSS(c *CSS, a V, id, styleID string) {
	c.SetStyleID("kb-column" + styleID)
	a = a.Copy()
	col := ".kadence-column" + id
	inner := col + " > .kt-inside-inner-col"
	v2 := a.Isset("kbVersion") && greater(a.Get("kbVersion"), 1)
	dva := firstOf("", a.Get("verticalAlignment"))
	tva := firstOf("", a.Get("verticalAlignmentTablet"), dva)
	mva := firstOf("", a.Get("verticalAlignmentMobile"), tva)
	jc := a.Get("justifyContent")
	dha := firstOf("", jc.Idx("0"))
	tha := firstOf("", jc.Idx("1"), dha)
	mha := firstOf("", jc.Idx("2"), tha)
	wrap := a.Get("wrapContent")
	dfw := firstOf("", wrap.Idx("0"))
	tfw := firstOf("", wrap.Idx("1"), dfw)
	mfw := firstOf("", wrap.Idx("2"), tfw)
	dir := a.Get("direction")
	dd := firstOf("vertical", dir.Idx("0"))
	td := firstOf("", dir.Idx("1"), dd)
	md := firstOf("", dir.Idx("2"), td)
	ta := a.Get("textAlign")
	dta := firstOf("", ta.Idx("0"))
	tta := firstOf("", ta.Idx("1"), dta)
	mta := firstOf("", ta.Idx("2"), tta)
	flexDirs := []string{"horizontal", "horizontal-reverse", "vertical-reverse"}
	rowGap := a.Get("rowGapVariable")
	desktopFlex := looseIn(dd, flexDirs...) || Truthy(dva) || Truthy(dha) || Truthy(rowGap.Idx("0"))
	maxUnit := emptyOr(a, "maxWidthUnit", "px")
	tabletMaxUnit := firstOf(maxUnit, a.Get("maxWidthTabletUnit")).String()
	mobileMaxUnit := firstOf(tabletMaxUnit, a.Get("maxWidthMobileUnit")).String()
	if desktopFlex {
		c.SetSelector(inner)
		c.AddProperty("display", "flex")
	} else if looseIn(td, flexDirs...) || Truthy(tva) || Truthy(tha) || Truthy(rowGap.Idx("1")) {
		c.SetMediaState("tablet")
		c.SetSelector(inner)
		c.AddProperty("display", "flex")
		c.SetMediaState("desktop")
	} else if looseIn(md, flexDirs...) || Truthy(mva) || Truthy(mha) || Truthy(rowGap.Idx("2")) {
		c.SetMediaState("mobile")
		c.SetSelector(inner)
		c.AddProperty("display", "flex")
		c.SetMediaState("desktop")
	}
	for i, state := range []string{"desktop", "tablet", "mobile"} {
		g := a.Get("flexGrow").Idx(sideKeys[i])
		if !numeric(g) {
			continue
		}
		c.SetMediaState(state)
		c.SetSelector(col + ", .wp-block-kadence-column.kb-section-dir-horizontal > .kt-inside-inner-col > " + col)
		addV(c, "flex-grow", g)
		c.SetSelector(inner)
		c.AddProperty("height", "100%")
		c.SetMediaState("desktop")
	}
	maxWidth := a.Get("maxWidth")
	mediaQueries := func() bool { return c.page.filterBool("kadence_blocks_css_output_media_queries", true) }
	if w := maxWidth.Idx("0"); Truthy(w) {
		c.SetSelector(col)
		c.AddProperty("max-width", w.String()+maxUnit)
		c.AddProperty("margin-left", "auto")
		c.AddProperty("margin-right", "auto")
		c.SetSelector(".wp-block-kadence-column.kb-section-dir-horizontal:not(.kb-section-md-dir-vertical)>.kt-inside-inner-col>" + col)
		c.AddProperty("flex", "0 1 "+w.String()+maxUnit)
		c.AddProperty("max-width", "unset")
		c.AddProperty("margin-left", "unset")
		c.AddProperty("margin-right", "unset")
		if mediaQueries() {
			c.SetMediaState("desktopOnly")
			c.SetSelector(".wp-block-kadence-column.kb-section-dir-horizontal>.kt-inside-inner-col>" + col)
			c.AddProperty("flex", "0 1 "+w.String()+maxUnit)
			c.AddProperty("max-width", "unset")
			c.AddProperty("margin-left", "unset")
			c.AddProperty("margin-right", "unset")
			c.SetMediaState("desktop")
		}
	}
	offset := a.Get("stickyOffset")
	offsetUnit := unitOr(a, "stickyOffsetUnit", "px")
	if Same(a.Get("sticky"), B(true)) {
		c.SetSelector("#wrapper.site")
		c.AddProperty("overflow", "clip")
		if o := offset.Idx("0"); Truthy(o) {
			c.SetSelector(col)
			c.AddProperty("--kb-section-setting-offset", o.String()+offsetUnit)
		}
	}
	for i, state := range []string{"tablet", "mobile"} {
		if o := offset.Idx(sideKeys[i+1]); Truthy(o) {
			c.SetMediaState(state)
			c.SetSelector(col)
			c.AddProperty("--kb-section-setting-offset", o.String()+offsetUnit)
			c.SetMediaState("desktop")
		}
	}
	c.SetSelector(inner)
	oldPadding := [][]string{
		{"topPadding", "bottomPadding", "leftPadding", "rightPadding"},
		{"topPaddingT", "bottomPaddingT", "leftPaddingT", "rightPaddingT"},
		{"topPaddingM", "bottomPaddingM", "leftPaddingM", "rightPaddingM"},
	}
	if anyNumeric(a, append(append(append([]string{}, oldPadding[0]...), oldPadding[1]...), oldPadding[2]...)...) {
		unit := emptyOr(a, "paddingType", "px")
		for i, state := range []string{"", "tablet", "mobile"} {
			if state != "" {
				c.SetMediaState(state)
			}
			for j, side := range []string{"top", "bottom", "left", "right"} {
				if v := a.Get(oldPadding[i][j]); numeric(v) {
					c.AddProperty("padding-"+side, v.String()+unit)
				}
			}
		}
		c.SetMediaState("desktop")
	} else {
		c.RenderMeasureOutput(a, "padding", "padding", MeasureArgs{Unit: "paddingType"})
	}
	c.SetSelector(inner)
	heightUnit := emptyOr(a, "heightUnit", "px")
	for i, state := range []string{"", "tablet", "mobile"} {
		if state != "" {
			c.SetMediaState(state)
		}
		if h := a.Get("height").Idx(sideKeys[i]); numeric(h) {
			c.AddProperty("min-height", h.String()+heightUnit)
		}
	}
	c.SetMediaState("desktop")
	columnShadowCSS := func(display, name string) {
		if !Truthy(a.Get(display)) {
			return
		}
		if item := a.Get(name).Get("0"); a.Get(name).K == Arr && item.K == Arr {
			s, _ := c.RenderShadow(item, columnShadow)
			c.AddProperty("box-shadow", s)
		} else {
			c.AddProperty("box-shadow", "rgba(0, 0, 0, 0.2) 0px 0px 14px 0px")
		}
	}
	columnShadowCSS("displayShadow", "shadow")
	if Truthy(a.Get("border")) || anyNumericSide(a, "borderWidth", "tabletBorderWidth", "mobileBorderWidth") {
		if Truthy(a.Get("border")) {
			c.AddProperty("border-color", RenderColor(a.Get("border"), opacityOr(a, "borderOpacity")))
		}
		c.RenderMeasureOutput(a, "borderWidth", "border-width", MeasureArgs{})
	} else {
		c.RenderBorderStyles(a, "borderStyle", false, BorderArgs{})
	}
	c.SetSelector(inner + "," + inner + ":before")
	c.RenderMeasureOutput(a, "borderRadius", "border-radius", MeasureArgs{Unit: "borderRadiusUnit"})
	hoverInner := col + ":hover > .kt-inside-inner-col"
	c.SetSelector(hoverInner)
	if Truthy(a.Get("borderHover")) || anyNumericSide(a, "borderHoverWidth", "tabletBorderHoverWidth", "mobileBorderHoverWidth") {
		if Truthy(a.Get("borderHover")) {
			c.AddProperty("border-color", RenderColor(a.Get("borderHover"), none))
		}
		c.RenderMeasureOutput(a, "borderHoverWidth", "border-width", MeasureArgs{})
	} else {
		c.RenderBorderStyles(a, "borderHoverStyle", false, BorderArgs{})
	}
	c.SetSelector(hoverInner + "," + hoverInner + ":before")
	c.RenderMeasureOutput(a, "borderHoverRadius", "border-radius", MeasureArgs{Unit: "borderHoverRadiusUnit"})
	if Truthy(a.Get("displayHoverShadow")) {
		c.SetSelector(hoverInner)
		columnShadowCSS("displayHoverShadow", "shadowHover")
	}
	c.SetSelector(inner)
	if !v2 && dd.Is("horizontal") {
		gutter := a.Get("gutter")
		if !(gutter.K == Arr && numeric(gutter.Get("0"))) {
			a.Set("gutter", setIndex(gutter, "0", I(10)))
		}
		if !Truthy(a.Get("gutterVariable")) {
			a.Set("gutterVariable", List("custom", "custom", "custom"))
		}
		c.RenderRowGap(a, []string{"gutterVariable"}, "gap", "gutter", "gutterUnit")
	} else {
		if g := a.Get("gutterVariable"); !Truthy(g.Idx("0")) {
			a.Set("gutterVariable", setIndex(g, "0", S("sm")))
		}
		c.RenderRowGap(a, []string{"rowGapVariable"}, "row-gap", "rowGap", "rowGapUnit")
		c.RenderRowGap(a, []string{"gutterVariable"}, "column-gap", "gutter", "gutterUnit")
	}
	children := inner + " > *, " + inner + " > figure.wp-block-image, " + inner + " > figure.wp-block-kadence-image"
	horizontal := ".wp-block-kadence-column.kb-section-dir-horizontal" + col + " > .kt-inside-inner-col > "
	flexBasis := a.Get("flexBasis")
	basisUnit := emptyOr(a, "flexBasisUnit", "px")
	if strictIn(dd, "vertical", "vertical-reverse") {
		c.SetSelector(inner)
		c.AddProperty("flex-direction", map[bool]string{true: "column-reverse", false: "column"}[dd.Is("vertical-reverse")])
		if Truthy(dva) {
			c.AddProperty("justify-content", flexAlign(dva, allAligns...))
		}
		if Truthy(dha) {
			addV(c, "align-items", dha)
			c.SetSelector(inner + " > .kb-image-is-ratio-size")
			c.AddProperty("align-self", "stretch")
			c.SetSelector(inner + " > .wp-block-kadence-advancedgallery")
			c.AddProperty("align-self", "stretch")
		}
		c.SetSelector(inner + " > .aligncenter")
		c.AddProperty("width", "100%")
	} else if strictIn(dd, "horizontal", "horizontal-reverse") {
		c.SetSelector(inner)
		c.AddProperty("flex-direction", map[bool]string{true: "row-reverse", false: "row"}[dd.Is("horizontal-reverse")])
		c.AddProperty("flex-wrap", "wrap")
		c.AddProperty("align-items", flexAlign(firstOf("center", dva), allAligns...))
		if Truthy(dha) {
			addV(c, "justify-content", dha)
		} else if !v2 && Truthy(dta) {
			c.AddProperty("justify-content", textJustify(dta))
		}
		if Truthy(dfw) {
			addV(c, "flex-wrap", dfw)
		}
		c.SetSelector(children)
		c.AddProperty("margin-top", "0px")
		c.AddProperty("margin-bottom", "0px")
		c.SetSelector(inner + " > .kb-image-is-ratio-size")
		c.AddProperty("flex-grow", "1")
		if b := flexBasis.Idx("0"); Truthy(b) {
			c.SetSelector(horizontal + "*")
			c.AddProperty("flex-basis", b.String()+basisUnit)
			c.SetSelector(horizontal + ".wp-block-kadence-infobox")
			c.AddProperty("width", "0px")
		}
	}
	for _, s := range []struct {
		state      string
		align, dir V
	}{{"desktop", dva, dd}, {"tablet", tva, td}, {"mobile", mva, md}} {
		if Truthy(s.align) {
			columnVerticalAlign(c, s.state, s.align, s.dir, id)
		}
	}
	c.SetMediaState("desktop")
	c.SetSelector(inner)
	switch phpSwitch(firstOf("normal", a.Get("backgroundType")), "normal", "gradient") {
	case "normal":
		if Truthy(a.Get("background")) {
			alpha := I(1)
			if numeric(a.Get("backgroundOpacity")) {
				alpha = a.Get("backgroundOpacity")
			}
			c.AddProperty("background-color", RenderColor(a.Get("background"), alpha))
		}
		if img := a.Get("backgroundImg").Idx("0"); Truthy(img.Idx("bgImg")) {
			backgroundImage(c, img)
		}
	case "gradient":
		if Truthy(a.Get("gradient")) {
			addV(c, "background-image", a.Get("gradient"))
		}
	}
	c.SetSelector(hoverInner)
	switch phpSwitch(firstOf("normal", a.Get("backgroundHoverType")), "normal", "gradient") {
	case "normal":
		if Truthy(a.Get("backgroundHover")) {
			c.RenderColorOutput(a, "backgroundHover", "background-color", "")
			c.AddProperty("background-image", "none")
		}
		if img := a.Get("backgroundImgHover").Idx("0"); Truthy(img.Idx("bgImg")) {
			backgroundImage(c, img)
		}
	case "gradient":
		if Truthy(a.Get("gradientHover")) {
			addV(c, "background-image", a.Get("gradientHover"))
		}
	}
	if t := a.Get("backdropFilterType"); Truthy(t) && !t.Is("none") {
		c.SetSelector(inner)
		addV(c, "-webkit-backdrop-filter", a.Get("backdropFilterString"))
		addV(c, "backdrop-filter", a.Get("backdropFilterString"))
	}
	for _, o := range []struct{ selector, kind, opacity, blend, color, img, gradient string }{
		{inner + ":before", "overlayType", "overlayOpacity", "overlayBlendMode", "overlay", "overlayImg", "overlayGradient"},
		{hoverInner + ":before", "overlayHoverType", "overlayHoverOpacity", "hoverOverlayBlendMode", "overlayHover", "overlayImgHover", "overlayGradientHover"},
	} {
		c.SetSelector(o.selector)
		if numeric(a.Get(o.opacity)) {
			addV(c, "opacity", a.Get(o.opacity))
		}
		if Truthy(a.Get(o.blend)) {
			addV(c, "mix-blend-mode", a.Get(o.blend))
		}
		switch phpSwitch(firstOf("normal", a.Get(o.kind)), "normal", "gradient") {
		case "normal":
			if Truthy(a.Get(o.color)) {
				c.AddProperty("background-color", RenderColor(a.Get(o.color), none))
				if o.color == "overlayHover" {
					c.AddProperty("background-image", "none")
				}
			}
			if img := a.Get(o.img).Idx("0"); Truthy(img.Idx("bgImg")) {
				if o.color == "overlayHover" {
					c.SetSelector(o.selector)
				}
				backgroundImage(c, img)
			}
		case "gradient":
			if Truthy(a.Get(o.gradient)) {
				addV(c, "background-image", a.Get(o.gradient))
			}
		}
	}
	if Truthy(dta) {
		c.SetSelector(col)
		addV(c, "text-align", dta)
	}
	headings := func(state string) string {
		parts := []string{col + state}
		for _, h := range []string{"h1", "h2", "h3", "h4", "h5", "h6"} {
			parts = append(parts, col+state+" "+h)
		}
		return strings.Join(parts, ", ")
	}
	for _, t := range [][2]string{
		{"textColor", headings("")}, {"linkColor", col + " a"}, {"linkHoverColor", col + " a:hover"},
		{"textColorHover", headings(":hover")}, {"linkColorHover", col + ":hover a"}, {"linkHoverColorHover", col + ":hover a:hover"},
	} {
		if a.Isset(t[0]) {
			c.SetSelector(t[1])
			c.AddProperty("color", RenderColor(a.Get(t[0]), none))
		}
	}
	if a.Isset("zIndex") {
		c.SetSelector(col)
		if Same(a.Get("zIndex"), I(0)) {
			c.AddProperty("z-index", "auto")
		} else {
			addV(c, "z-index", a.Get("zIndex"))
		}
		c.AddProperty("position", "relative")
	}
	c.SetMediaState("tablet")
	if w := maxWidth.Idx("1"); Truthy(w) {
		c.SetSelector(col)
		c.AddProperty("max-width", w.String()+tabletMaxUnit)
		c.SetSelector(".wp-block-kadence-column.kb-section-dir-horizontal:not(.kb-section-md-dir-vertical)>.kt-inside-inner-col>" + col)
		c.AddProperty("flex", "0 1 "+w.String()+tabletMaxUnit)
		if mediaQueries() {
			c.SetMediaState("tabletOnly")
			c.SetSelector(".wp-block-kadence-column.kb-section-dir-horizontal>.kt-inside-inner-col>" + col)
			c.AddProperty("flex", "0 1 "+w.String()+tabletMaxUnit)
			c.AddProperty("max-width", "unset")
			c.AddProperty("margin-left", "unset")
			c.AddProperty("margin-right", "unset")
			c.SetMediaState("tablet")
		}
	}
	grid := func(size string) string {
		var parts []string
		for _, l := range []string{"three-grid", "two-grid", "row"} {
			parts = append(parts, ".kt-row-column-wrap.kt-"+size+"-layout-"+l+" > "+col)
		}
		return strings.Join(parts, ", ")
	}
	if a.Isset("collapseOrder") {
		c.SetSelector(grid("tab"))
		addV(c, "order", a.Get("collapseOrder"))
	}
	if t := ta.Idx("1"); Truthy(t) {
		c.SetSelector(col)
		addV(c, "text-align", t)
	}
	desktopHorizontal := strictIn(dd, "horizontal", "horizontal-reverse")
	tabletHorizontal := strictIn(td, "horizontal", "horizontal-reverse")
	if strictIn(td, "vertical", "vertical-reverse") {
		c.SetSelector(inner)
		c.AddProperty("flex-direction", map[bool]string{true: "column-reverse", false: "column"}[td.Is("vertical-reverse")])
		c.AddProperty("justify-content", flexAlign(firstOf("center", tva), allAligns...))
		if desktopHorizontal && !Truthy(jc.Idx("1")) {
			c.AddProperty("align-items", "stretch")
		} else if Truthy(tha) {
			addV(c, "align-items", tha)
		}
		if desktopHorizontal {
			c.AddProperty("flex-wrap", "nowrap")
			c.SetSelector(horizontal + "*")
			c.AddProperty("flex", "unset")
		}
		if desktopHorizontal && Truthy(flexBasis.Idx("0")) {
			c.SetSelector(horizontal + "*")
			c.AddProperty("flex", "1")
			c.AddProperty("max-width", "100%")
			c.SetSelector(horizontal + ".wp-block-kadence-infobox")
			c.AddProperty("width", "auto")
		}
		if desktopHorizontal && Truthy(dir.Idx("1")) {
			c.SetSelector(horizontal + ".wp-block-kadence-infobox")
			c.AddProperty("align-self", "unset")
		}
	} else if tabletHorizontal {
		if b := flexBasis.Idx("1"); Truthy(b) {
			c.SetSelector(horizontal + "*")
			c.AddProperty("flex-basis", b.String()+basisUnit)
		}
		if strictIn(dd, "vertical", "vertical-reverse") && Truthy(tva) {
			c.SetSelector(inner)
			c.AddProperty("justify-content", "inherit")
			c.SetSelector(inner + " > .aligncenter")
			c.AddProperty("width", "auto")
		}
		c.SetSelector(inner)
		c.AddProperty("flex-direction", map[bool]string{true: "row-reverse", false: "row"}[td.Is("horizontal-reverse")])
		c.AddProperty("flex-wrap", "wrap")
		c.AddProperty("align-items", flexAlign(tva, "top", "bottom", "stretch"))
		if Truthy(tha) {
			addV(c, "justify-content", tha)
		} else if !v2 && Truthy(tta) {
			c.AddProperty("justify-content", textJustify(tta))
		}
		if Truthy(tfw) {
			addV(c, "flex-wrap", tfw)
		}
		c.SetMediaState("tabletOnly")
		c.SetSelector(children)
		c.AddProperty("margin-top", "0px")
		c.AddProperty("margin-bottom", "0px")
		c.SetSelector(inner + " > .kb-image-is-ratio-size")
		c.AddProperty("flex-grow", "1")
	}
	c.SetMediaState("mobile")
	vertical := ".wp-block-kadence-column.kb-section-sm-dir-vertical:not(.kb-section-sm-dir-horizontal):not(.kb-section-sm-dir-specificity)>.kt-inside-inner-col>" + col
	if w := maxWidth.Idx("2"); Truthy(w) {
		c.SetSelector(col)
		c.AddProperty("max-width", w.String()+mobileMaxUnit)
		c.AddProperty("margin-left", "auto")
		c.AddProperty("margin-right", "auto")
		c.SetSelector(vertical)
		c.AddProperty("flex", "0 1 "+w.String()+mobileMaxUnit)
		c.SetSelector(".wp-block-kadence-column>.kt-inside-inner-col>" + col)
		c.AddProperty("flex", "1 "+w.String()+mobileMaxUnit)
		c.SetSelector(".wp-block-kadence-column.kb-section-sm-dir-horizontal>.kt-inside-inner-col>" + col + ", .wp-block-kadence-column.kb-section-dir-horizontal:not(.kb-section-sm-dir-vertical):not(.kb-section-md-dir-vertical) >.kt-inside-inner-col>" + col)
		c.AddProperty("flex", "0 1 "+w.String()+mobileMaxUnit)
		c.AddProperty("max-width", "unset")
		c.AddProperty("margin-left", "unset")
		c.AddProperty("margin-right", "unset")
	} else if w := maxWidth.Idx("1"); Truthy(w) {
		c.SetSelector(vertical)
		c.AddProperty("max-width", w.String()+tabletMaxUnit)
		c.AddProperty("flex", "1")
		c.AddProperty("margin-left", "auto")
		c.AddProperty("margin-right", "auto")
	} else if w := maxWidth.Idx("0"); Truthy(w) {
		c.SetSelector(vertical)
		c.AddProperty("max-width", w.String()+maxUnit)
		c.AddProperty("flex", "1")
		c.AddProperty("margin-left", "auto")
		c.AddProperty("margin-right", "auto")
	}
	if a.Isset("collapseOrder") {
		c.SetSelector(grid("mobile"))
		c.AddProperty("order", a.Get("collapseOrder").String()+" !important")
	}
	if t := ta.Idx("2"); Truthy(t) {
		c.SetSelector(col)
		addV(c, "text-align", t)
	}
	if strictIn(md, "vertical", "vertical-reverse") {
		c.SetSelector(inner)
		c.AddProperty("flex-direction", map[bool]string{true: "column-reverse", false: "column"}[md.Is("vertical-reverse")])
		c.AddProperty("justify-content", flexAlign(firstOf("center", mva), allAligns...))
		if (tabletHorizontal && !Truthy(jc.Idx("2"))) || (desktopHorizontal && !Truthy(jc.Idx("1")) && !Truthy(jc.Idx("2"))) {
			c.AddProperty("align-items", "stretch")
		} else if Truthy(mha) {
			addV(c, "align-items", mha)
		}
		if tabletHorizontal {
			c.AddProperty("flex-wrap", "nowrap")
		}
		if tabletHorizontal && (Truthy(flexBasis.Idx("0")) || Truthy(flexBasis.Idx("1"))) {
			c.SetSelector(horizontal + "*,.wp-block-kadence-column.kb-section-md-dir-vertical" + col + " > .kt-inside-inner-col > *")
			c.AddProperty("flex", "1")
			c.AddProperty("max-width", "100%")
			c.SetSelector(horizontal + ".wp-block-kadence-infobox")
			c.AddProperty("width", "auto")
			c.AddProperty("align-self", "unset")
		}
		if tabletHorizontal && Truthy(dir.Idx("2")) {
			c.SetSelector(horizontal + ".wp-block-kadence-infobox")
			c.AddProperty("align-self", "unset")
		}
	} else if strictIn(md, "horizontal", "horizontal-reverse") {
		if b := flexBasis.Idx("2"); Truthy(b) {
			c.SetSelector(horizontal + "*")
			c.AddProperty("flex-basis", b.String()+basisUnit)
		}
		if td.Is("vertical") && Truthy(mva) {
			c.SetSelector(inner)
			c.AddProperty("justify-content", "inherit")
			c.SetSelector(inner + " > .aligncenter")
			c.AddProperty("width", "auto")
		}
		c.SetSelector(inner)
		c.AddProperty("flex-direction", map[bool]string{true: "row-reverse", false: "row"}[md.Is("horizontal-reverse")])
		c.AddProperty("flex-wrap", "wrap")
		c.AddProperty("justify-content", "flex-start")
		if strictIn(td, "vertical", "vertical-reverse") {
			c.AddProperty("align-items", flexAlign(mva, "top", "bottom", "stretch"))
		}
		if Truthy(mha) {
			addV(c, "justify-content", mha)
		} else if !v2 && Truthy(mta) {
			c.AddProperty("justify-content", textJustify(mta))
		}
		if Truthy(mfw) {
			addV(c, "flex-wrap", mfw)
		}
		c.SetMediaState("mobile")
		c.SetSelector(children)
		c.AddProperty("margin-top", "0px")
		c.AddProperty("margin-bottom", "0px")
		c.SetSelector(inner + " > .kb-image-is-ratio-size")
		c.AddProperty("flex-grow", "1")
	}
	c.SetMediaState("desktop")
	oldMargin := [][]string{
		{"topMargin", "bottomMargin", "rightMargin", "leftMargin"},
		{"topMarginT", "bottomMarginT", "rightMarginT", "leftMarginT"},
		{"topMarginM", "bottomMarginM", "rightMarginM", "leftMarginM"},
	}
	if anyNumeric(a, append(append(append([]string{}, oldMargin[0]...), oldMargin[1]...), oldMargin[2]...)...) {
		c.SetSelector(".wp-block-kadence-column" + col + " > .kt-inside-inner-col")
		unit := emptyOr(a, "marginType", "px")
		for i, state := range []string{"", "tablet", "mobile"} {
			if state != "" {
				c.SetMediaState(state)
			}
			for j, side := range []string{"top", "bottom", "right", "left"} {
				if v := a.Get(oldMargin[i][j]); numeric(v) {
					c.AddProperty("margin-"+side, v.String()+unit)
				}
			}
		}
		c.SetMediaState("desktop")
	} else {
		c.SetSelector(col + ", .kt-inside-inner-col > " + col + ":not(.specificity)")
		c.RenderMeasureOutput(a, "margin", "margin", MeasureArgs{Unit: "marginType"})
	}
	if b := a.Get("kadenceBlockCSS"); Truthy(b) {
		c.AddCSSString(strings.ReplaceAll(b.String(), "selector", col))
	}
}

// columnHTML is Kadence_Blocks_Column_Block::build_html().
func columnHTML(p *Page, a V, id, content string) string {
	return p.Host.Filter("kadence_blocks_column_html", S(content), a, S(id)).String()
}

// phpAdd is $a + $b over numbers, an int while both are.
func phpAdd(a, b V) V {
	a, b = a.Num(), b.Num()
	if a.K == Int && b.K == Int {
		return I(a.I + b.I)
	}
	return F(a.Float() + b.Float())
}

// phpSub is $a - $b over numbers.
func phpSub(a, b V) V {
	a, b = a.Num(), b.Num()
	if a.K == Int && b.K == Int {
		return I(a.I - b.I)
	}
	return F(a.Float() - b.Float())
}

// absV is abs() kept as an int or a float.
func absV(v V) V {
	v = v.Num()
	if v.K == Int {
		if v.I < 0 {
			return I(-v.I)
		}
		return v
	}
	return F(math.Abs(v.F))
}

// phpRange is range( $start, $end ) stepping by one from an integer.
func phpRange(start int64, end V) []int64 {
	e := end.Num().Float()
	var out []int64
	if e >= float64(start) {
		for i := start; float64(i) <= e; i++ {
			out = append(out, i)
		}
	} else {
		for i := start; float64(i) >= e; i-- {
			out = append(out, i)
		}
	}
	return out
}

// greater is `$v > $n` as PHP 8 compares.
func greater(v V, n int64) bool {
	switch v.K {
	case Null:
		return false
	case Bool:
		return v.I != 0 && n == 0
	case Arr:
		return true
	case Str:
		if f, ok := numericString(v.S); ok {
			return f > float64(n)
		}
		return v.S > I(n).String()
	}
	return v.Float() > float64(n)
}

// rowCustomLayout is get_custom_layout().
func rowCustomLayout(columns V, gap string, cols [6]V) string {
	if !greater(columns, 1) {
		return ""
	}
	gapString := gap
	if !Truthy(S(gap)) {
		gapString = "var(--kb-default-row-gutter, var(--global-row-gutter-md, 2rem))"
	}
	last := phpSub(columns, I(1))
	sum := I(0)
	out := ""
	for _, n := range phpRange(0, last) {
		var width V
		if n >= 0 && n < 6 {
			width = cols[n]
		}
		if Loose(I(n), last) {
			width = absV(phpSub(sum, I(100)))
		}
		out += "minmax(0, calc(" + width.String() + "% - ((" + gapString + " * " + last.String() + " )/" + columns.String() + ")))"
		sum = phpAdd(sum, width)
	}
	return out
}

// resetGridColumn is reset_grid_colum_for_template_columns().
func resetGridColumn(c *CSS, inner string) {
	c.SetSelector(inner + " > div:not(.added-for-specificity)")
	c.AddProperty("grid-column", "initial")
	c.SetSelector(inner)
}

// fullRow spans every nth child across the grid.
func fullRow(c *CSS, inner, nth string) {
	c.SetSelector(inner + " > *:nth-child(" + nth + " of *:not(style))")
	c.AddProperty("grid-column", "1 / -1")
	c.SetSelector(inner)
}

// rowTemplateColumns is get_template_columns().
func rowTemplateColumns(c *CSS, columns, layout V, inner, gap string, cols [6]V) string {
	custom := func(n int) bool {
		for i := 0; i < n; i++ {
			if !Truthy(cols[i]) {
				return false
			}
		}
		return true
	}
	switch {
	case Loose(columns, I(1)):
		if phpSwitch(layout, "grid-layout") != "" {
			return "repeat(12, minmax(0, 1fr))"
		}
	case Loose(columns, I(2)):
		if custom(1) {
			return rowCustomLayout(columns, gap, cols)
		}
		switch phpSwitch(layout, "left-golden", "right-golden", "row") {
		case "left-golden":
			return "minmax(0, 2fr) minmax(0, 1fr)"
		case "right-golden":
			return "minmax(0, 1fr) minmax(0, 2fr)"
		case "row":
			return "minmax(0, 1fr)"
		}
		return "repeat(2, minmax(0, 1fr))"
	case Loose(columns, I(3)):
		if custom(2) {
			a, b := absV(cols[0]), absV(cols[1])
			switch {
			case Same(a, I(50)) && Same(b, I(25)):
				return "minmax(0, 2fr) minmax(0, 1fr) minmax(0, 1fr)"
			case Same(a, I(25)) && Same(b, I(50)):
				return "minmax(0, 1fr) minmax(0, 2fr) minmax(0, 1fr)"
			case Same(a, I(25)) && Same(b, I(25)):
				return "minmax(0, 1fr) minmax(0, 1fr) minmax(0, 2fr)"
			}
			return rowCustomLayout(columns, gap, cols)
		}
		switch phpSwitch(layout, "left-half", "right-half", "center-half", "center-wide", "center-exwide", "first-row", "last-row", "two-grid", "row") {
		case "first-row":
			fullRow(c, inner, "3n+1")
			return "repeat(2, minmax(0, 1fr))"
		case "last-row":
			fullRow(c, inner, "3n")
			return "repeat(2, minmax(0, 1fr))"
		case "left-half":
			resetGridColumn(c, inner)
			return "minmax(0, 2fr) minmax(0, 1fr) minmax(0, 1fr)"
		case "right-half":
			resetGridColumn(c, inner)
			return "minmax(0, 1fr) minmax(0, 1fr) minmax(0, 2fr)"
		case "center-half":
			resetGridColumn(c, inner)
			return "minmax(0, 1fr) minmax(0, 2fr) minmax(0, 1fr)"
		case "center-wide":
			resetGridColumn(c, inner)
			return "minmax(0, 1fr) minmax(0, 3fr) minmax(0, 1fr)"
		case "center-exwide":
			resetGridColumn(c, inner)
			return "minmax(0, 1fr) minmax(0, 6fr) minmax(0, 1fr)"
		case "two-grid":
			resetGridColumn(c, inner)
			return "repeat(2, minmax(0, 1fr))"
		case "row":
			resetGridColumn(c, inner)
			return "minmax(0, 1fr)"
		}
		resetGridColumn(c, inner)
		return "repeat(3, minmax(0, 1fr))"
	case Loose(columns, I(4)):
		if custom(3) {
			return rowCustomLayout(columns, gap, cols)
		}
		resetGridColumn(c, inner)
		switch phpSwitch(layout, "left-forty", "right-forty", "two-grid", "row") {
		case "left-forty":
			return "minmax(0, 2fr) minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1fr)"
		case "right-forty":
			return "minmax(0, 1fr) minmax(0, 1fr) minmax(0, 1fr) minmax(0, 2fr)"
		case "two-grid":
			return "repeat(2, minmax(0, 1fr))"
		case "row":
			return "minmax(0, 1fr)"
		}
		return "repeat(4, minmax(0, 1fr))"
	case Loose(columns, I(5)):
		if custom(4) {
			return rowCustomLayout(columns, gap, cols)
		}
		switch phpSwitch(layout, "first-row", "last-row", "two-grid", "three-grid", "row") {
		case "first-row":
			fullRow(c, inner, "5n+1")
			return "repeat(4, minmax(0, 1fr))"
		case "last-row":
			fullRow(c, inner, "5n")
			return "repeat(4, minmax(0, 1fr))"
		case "two-grid":
			resetGridColumn(c, inner)
			return "repeat(2, minmax(0, 1fr))"
		case "three-grid":
			resetGridColumn(c, inner)
			return "repeat(3, minmax(0, 1fr))"
		case "row":
			resetGridColumn(c, inner)
			return "minmax(0, 1fr)"
		}
		resetGridColumn(c, inner)
		return "repeat(5, minmax(0, 1fr))"
	case Loose(columns, I(6)):
		if custom(5) {
			return rowCustomLayout(columns, gap, cols)
		}
		switch phpSwitch(layout, "two-grid", "three-grid", "row") {
		case "two-grid":
			return "repeat(2, minmax(0, 1fr))"
		case "three-grid":
			return "repeat(3, minmax(0, 1fr))"
		case "row":
			return "minmax(0, 1fr)"
		}
		return "repeat(6, minmax(0, 1fr))"
	}
	return "minmax(0, 1fr)"
}

// hasCustomWidths is has_custom_widths().
func hasCustomWidths(columns V, cols [6]V) bool {
	for n := 1; n <= 6; n++ {
		if !Loose(columns, I(int64(n))) {
			continue
		}
		for i := 0; i < n; i++ {
			if Truthy(cols[i]) {
				return true
			}
		}
		return false
	}
	return false
}

// rowOrder is the reversed order of a collapsed row's columns, four rows deep.
func rowOrder(c *CSS, inner string, columns V) {
	for row := int64(0); row < 4; row++ {
		for _, n := range phpRange(1, columns) {
			nth := I(n)
			for r := int64(0); r < row; r++ {
				nth = phpAdd(nth, columns)
			}
			c.SetSelector(inner + " > .wp-block-kadence-column:nth-child(" + nth.String() + " of *:not(style))")
			c.AddProperty("order", phpAdd(phpSub(columns, I(n)), I(1+10*row)).String())
		}
	}
}

var rowGutters = [3]string{"columnGutter", "tabletGutter", "mobileGutter"}

// columnWidths are a row's six column widths at a size, empty where unset.
func columnWidths(a V, size string) [6]V {
	var out [6]V
	for i, n := range []string{"first", "second", "third", "fourth", "fifth", "sixth"} {
		out[i] = firstOf("", a.Get(n+"ColumnWidth"+size))
	}
	return out
}

// attachment is a background's attachment, parallax as fixed.
func attachment(v V, set bool) V {
	if !set {
		return S("scroll")
	}
	if v.Is("parallax") {
		return S("fixed")
	}
	return v
}

// rowImage is the background image of a row or its overlay at prefix, its
// settings taken where set (isset) or else where not empty.
func rowImage(c *CSS, b V, prefix string, isset bool, important string, attach V) {
	or := func(k, fallback string) V {
		if isset {
			if b.Isset(prefix + k) {
				return b.Get(prefix + k)
			}
			return S(fallback)
		}
		return firstOf(fallback, b.Get(prefix+k))
	}
	c.AddProperty("background-image", "url('"+b.Get(prefix).String()+"')"+important)
	addV(c, "background-size", or("Size", "cover"))
	addV(c, "background-position", or("Position", "center center"))
	addV(c, "background-attachment", attach)
	addV(c, "background-repeat", or("Repeat", "no-repeat"))
}

// scrollOnTablet turns a fixed background back to scroll on touch screens.
func scrollOnTablet(c *CSS, attach V) {
	if attach.Is("fixed") && !c.page.filterBool("kadence_blocks_attachment_fixed_on_mobile", false) {
		c.SetMediaState("tabletPro")
		c.AddProperty("background-attachment", "scroll")
		c.SetMediaState("desktop")
	}
}

// gradientString is render_gradient() as a string is made of it.
func gradientString(v V) string {
	if v.K == Arr && Truthy(v) {
		return "Array"
	}
	return RenderGradient(v)
}

// addGradient is add_property() of render_gradient().
func addGradient(c *CSS, property string, v V) {
	if v.K != Arr {
		c.AddProperty(property, RenderGradient(v))
	}
}

// oldGradient is an overlay's old gradient ('grad'), its settings taken
// where set (isset) or else where not empty.
func oldGradient(c *CSS, o V, isset bool, first, second V) {
	has := func(k string) bool {
		if isset {
			return o.Isset(k)
		}
		return Truthy(o.Get(k))
	}
	or := func(k, fallback string) string {
		if has(k) {
			return o.Get(k).String()
		}
		return fallback
	}
	kind := S("linear")
	if has("overlayGradType") {
		kind = o.Get("overlayGradType")
	}
	angle := "180deg"
	if kind.Is("radial") {
		angle = "at center center"
		if has("overlayBgImgPosition") {
			angle = "at " + o.Get("overlayBgImgPosition").String()
		}
	} else if has("overlayGradAngle") {
		angle = o.Get("overlayGradAngle").String() + "deg"
	}
	color, colorSecond := "transparent", "#00B5E2"
	if has("overlay") {
		color = RenderColor(o.Get("overlay"), first)
	}
	if has("overlaySecond") {
		colorSecond = RenderColor(o.Get("overlaySecond"), second)
	}
	c.AddProperty("background-image", kind.String()+"-gradient("+angle+", "+color+" "+or("overlayGradLoc", "0")+"%, "+colorSecond+" "+or("overlayGradLocSecond", "100")+"%)")
}

// firstItem is `isset( $a[ $k ][0] ) && is_array( $a[ $k ][0] ) ? $a[ $k ][0] : array()`.
func firstItem(a V, k string) V {
	if item := a.Get(k).Idx("0"); item.K == Arr {
		return item
	}
	return NewArray()
}

// parallaxOf is `! empty( $b['bgImg'] ) && ! empty( $b['bgImgAttachment'] ) && 'parallax' === $b['bgImgAttachment']`.
func parallaxOf(b V) bool {
	return Truthy(b.Get("bgImg")) && b.Get("bgImgAttachment").Is("parallax")
}

// rowState is what the responsive backgrounds of a row look at.
type rowState struct {
	a                      V
	base, margin, jarallax string
	normal, inline         bool
	desktopParallax        bool
	tb                     V
}

func (s *rowState) hideJarallax(c *CSS) {
	c.SetSelector(s.jarallax)
	c.AddProperty("display", "none !important")
}

func (s *rowState) important(on bool) string {
	if on || s.inline {
		return "!important"
	}
	return ""
}

// tabletBackground is the tablet background of build_css().
func (s *rowState) tabletBackground(c *CSS) {
	tb := s.tb
	if !Truthy(tb.Get("enable")) {
		return
	}
	c.SetMediaState("tabletPro")
	c.SetSelector(s.margin)
	switch phpSwitch(firstOf("normal", tb.Get("type")), "normal", "gradient") {
	case "normal":
		property := "background"
		if Truthy(tb.Get("bgImg")) {
			property = "background-color"
		}
		if Truthy(tb.Get("bgColor")) {
			c.RenderColorOutput(tb, "bgColor", property, "")
		}
		if Truthy(tb.Get("bgImg")) {
			attach := attachment(tb.Get("bgImgAttachment"), Truthy(tb.Get("bgImgAttachment")))
			on := s.normal && Truthy(s.a.Get("bgImg")) && s.a.Get("bgImgAttachment").Is("parallax") && tb.Isset("bgImgAttachment") && !tb.Get("bgImgAttachment").Is("parallax")
			rowImage(c, tb, "bgImg", false, s.important(on), attach)
		} else if Truthy(tb.Get("forceOverDesk")) {
			c.SetSelector(s.base)
			c.AddProperty("background-image", "none !important")
			s.hideJarallax(c)
		}
		if s.normal && s.desktopParallax && Truthy(tb.Get("bgImg")) && Truthy(tb.Get("bgImgAttachment")) && !tb.Get("bgImgAttachment").Is("parallax") {
			s.hideJarallax(c)
		}
	case "gradient":
		if Truthy(tb.Get("gradient")) {
			on := s.normal && s.desktopParallax
			c.AddProperty("background-image", gradientString(tb.Get("gradient"))+s.important(on))
			if on {
				s.hideJarallax(c)
			}
		}
	}
	s.hideMedia(c)
}

// mobileBackground is the mobile background of build_css().
func (s *rowState) mobileBackground(c *CSS) {
	mb := firstItem(s.a, "mobileBackground")
	if !Truthy(mb.Get("enable")) {
		return
	}
	c.SetMediaState("mobile")
	c.SetSelector(s.margin)
	kind := firstOf("normal", mb.Get("type"))
	mobileNormal := kind.Is("normal")
	tabletParallax := Truthy(s.tb.Get("bgImg")) && s.tb.Get("bgImgAttachment").Is("parallax")
	notParallax := mb.Isset("bgImgAttachment") && !mb.Get("bgImgAttachment").Is("parallax")
	under := (s.normal && s.desktopParallax) || (mobileNormal && tabletParallax)
	switch phpSwitch(kind, "normal", "gradient") {
	case "normal":
		property := "background"
		if Truthy(mb.Get("bgImg")) {
			property = "background-color"
		}
		if Truthy(mb.Get("bgColor")) {
			c.RenderColorOutput(mb, "bgColor", property, "")
		}
		if Truthy(mb.Get("bgImg")) {
			attach := attachment(mb.Get("bgImgAttachment"), Truthy(mb.Get("bgImgAttachment")))
			on := Truthy(s.a.Get("bgImg")) && s.a.Get("bgImgAttachment").Is("parallax") && notParallax
			on = on || (mobileNormal && tabletParallax && notParallax)
			rowImage(c, mb, "bgImg", false, s.important(on), attach)
		} else if Truthy(mb.Get("forceOverDesk")) {
			c.AddProperty("background-image", "none !important")
			s.hideJarallax(c)
		}
		if under && Truthy(mb.Get("bgImg")) && notParallax {
			s.hideJarallax(c)
		}
	case "gradient":
		if Truthy(mb.Get("gradient")) {
			on := s.desktopParallax || (mobileNormal && tabletParallax)
			c.AddProperty("background-image", gradientString(mb.Get("gradient"))+s.important(on))
			if under {
				s.hideJarallax(c)
			}
		}
	}
	s.hideMedia(c)
}

// hideMedia hides a video or slider background under a responsive one.
func (s *rowState) hideMedia(c *CSS) {
	if !s.normal {
		c.SetSelector(s.base + " .kb-blocks-bg-video-container," + s.base + " .kb-blocks-bg-slider")
		c.AddProperty("display", "none")
	}
	c.SetMediaState("desktop")
}

// responsiveOverlay is the tablet or mobile overlay of build_css().
func responsiveOverlay(c *CSS, a V, key, state, base string) {
	o := NewArray()
	if a.Get(key).K == Arr && a.Get(key).Get("0").K == Arr {
		o = a.Get(key).Get("0")
	}
	if !Truthy(o.Get("enable")) {
		return
	}
	c.SetMediaState(state)
	c.SetSelector(base + " > .kt-row-layout-overlay")
	c.RenderOpacityFrom100(o, "overlayOpacity")
	switch phpSwitch(firstOf("normal", o.Get("currentOverlayTab")), "normal", "gradient", "grad") {
	case "normal":
		property := "background"
		if Truthy(o.Get("overlayBgImg")) {
			property = "background-color"
		}
		if Truthy(o.Get("overlay")) {
			c.RenderColorOutput(o, "overlay", property, "")
		}
		if Truthy(o.Get("overlayBgImg")) {
			attach := attachment(o.Get("overlayBgImgAttachment"), Truthy(o.Get("overlayBgImgAttachment")))
			rowImage(c, o, "overlayBgImg", false, "", attach)
		}
	case "gradient":
		addGradient(c, "background", o.Get("gradient"))
	case "grad":
		oldGradient(c, o, false, none, none)
	}
	if b := o.Get("overlayBlendMode"); Truthy(b) {
		addV(c, "mix-blend-mode", b)
	}
	c.SetMediaState("desktop")
}

// rowSeparator is the height and width of a row's divider at a size.
func rowSeparator(c *CSS, sel, unit string, height, width V, check func(V) bool) {
	if check(height) {
		c.SetSelector(sel)
		c.AddProperty("height", height.String()+unit)
	}
	if check(width) {
		c.SetSelector(sel + " svg")
		c.AddProperty("width", width.String()+"%")
	}
}

func isSet(v V) bool { return v.K != Null }

// rowlayoutCSS is Kadence_Blocks_Rowlayout_Block::build_css(). The global
// $content_width is unset, as under a block theme, and GeneratePress_CSS
// does not exist.
func rowlayoutCSS(c *CSS, a V, id, styleID string) {
	c.SetStyleID("kb-rowlayout" + styleID)
	v2 := Truthy(a.Get("kbVersion")) && greater(a.Get("kbVersion"), 1)
	margin, base := "#kt-layout-id"+id, "#kt-layout-id"+id
	if v2 {
		margin = ".kb-row-layout-wrap.wp-block-kadence-rowlayout.kb-row-layout-id" + id
		base = ".kb-row-layout-id" + id
	}
	inner := base + " > .kt-row-column-wrap"
	c.SetSelector(margin)
	marginUnit := emptyOr(a, "marginUnit", "px")
	oldMargins := []string{"topMargin", "bottomMargin", "topMarginT", "bottomMarginT", "topMarginM", "bottomMarginM"}
	if anyNumeric(a, oldMargins...) {
		for i, state := range []string{"desktop", "tablet", "mobile"} {
			if i > 0 {
				c.SetMediaState(state)
			}
			for j, side := range []string{"margin-top", "margin-bottom"} {
				if v := a.Get(oldMargins[2*i+j]); numeric(v) {
					c.AddProperty(side, v.String()+marginUnit)
				}
			}
		}
		c.SetMediaState("desktop")
	} else {
		c.RenderMeasureOutput(a, "margin", "margin", MeasureArgs{Unit: "marginUnit"})
	}
	c.SetSelector(inner)
	sep := func(k string) bool { return Truthy(a.Get(k)) && !a.Get(k).Is("none") }
	if !v2 && (sep("topSep") || sep("bottomSep")) {
		c.AddProperty("z-index", "10")
		c.AddProperty("position", "relative")
	}
	if va := a.Get("verticalAlignment"); Truthy(va) {
		if m := phpSwitch(va, "middle", "bottom", "top"); m != "" {
			value := map[string]string{"middle": "center", "bottom": "end", "top": "start"}[m]
			c.AddProperty("align-content", value)
			c.SetSelector(":where(" + inner + ") > .wp-block-kadence-column")
			c.AddProperty("justify-content", value)
			c.SetSelector(inner)
		}
	}
	c.RenderRowGap(a, rowGutters[:], "column-gap", "customGutter", "gutterType")
	c.RenderRowGap(a, []string{"collapseGutter", "tabletRowGutter", "mobileRowGutter"}, "row-gap", "customRowGutter", "rowGutterType")
	inheritMax := Same(a.Get("inheritMaxWidth"), B(true))
	if inheritMax {
		// $content_width is unset.
		c.AddProperty("max-width", "var(--wp--style--global--content-size)")
	} else {
		unit := emptyOr(a, "maxWidthUnit", "px")
		widths := []V{a.Get("maxWidth"), a.Get("responsiveMaxWidth").Idx("0"), a.Get("responsiveMaxWidth").Idx("1")}
		for i, state := range []string{"", "tablet", "mobile"} {
			if !numeric(widths[i]) {
				continue
			}
			if state != "" {
				c.SetMediaState(state)
			}
			c.AddProperty("max-width", widths[i].String()+unit)
			c.AddProperty("margin-left", "auto")
			c.AddProperty("margin-right", "auto")
			if state != "" {
				c.SetMediaState("desktop")
			}
		}
	}
	if !Truthy(a.Get("kbVersion")) {
		c.AddProperty("padding-top", "var( --global-kb-row-default-top, 25px )")
		c.AddProperty("padding-bottom", "var( --global-kb-row-default-bottom, 25px )")
	}
	if anyNumeric(a, "topPadding", "bottomPadding", "leftPadding", "rightPadding", "topPaddingM", "bottomPaddingM", "leftPaddingM", "rightPaddingM") {
		unit := emptyOr(a, "paddingUnit", "px")
		notPX := Truthy(a.Get("paddingUnit")) && !a.Get("paddingUnit").Is("px")
		for _, side := range []string{"top", "bottom"} {
			if v := a.Get(side + "Padding"); numeric(v) || notPX {
				c.AddProperty("padding-"+side, numOr(v, "25")+unit)
			}
		}
		for _, side := range []string{"left", "right"} {
			if v := a.Get(side + "Padding"); numeric(v) {
				c.AddProperty("padding-"+side, v.String()+unit)
			}
		}
		c.SetMediaState("tablet")
		for j, side := range []string{"top", "right", "bottom", "left"} {
			if v := a.Get("tabletPadding").Idx(sideKeys[j]); numeric(v) {
				c.AddProperty("padding-"+side, v.String()+unit)
			}
		}
		c.SetMediaState("mobile")
		for _, side := range []string{"top", "bottom", "left", "right"} {
			if v := a.Get(side + "PaddingM"); numeric(v) {
				c.AddProperty("padding-"+side, v.String()+unit)
			}
		}
		c.SetMediaState("desktop")
	} else {
		if !a.Isset("padding") {
			c.AddProperty("padding-top", "var( --global-kb-row-default-top, var(--global-kb-spacing-sm, 1.5rem) )")
			c.AddProperty("padding-bottom", "var( --global-kb-row-default-bottom, var(--global-kb-spacing-sm, 1.5rem) )")
		}
		c.RenderMeasureOutput(a, "padding", "padding", MeasureArgs{Unit: "paddingUnit"})
	}
	heightUnit := emptyOr(a, "minHeightUnit", "px")
	if v := a.Get("minHeight"); Truthy(v) {
		c.AddProperty("min-height", v.String()+heightUnit)
	}
	for _, s := range [][2]string{{"minHeightTablet", "tablet"}, {"minHeightMobile", "mobile"}} {
		if v := a.Get(s[0]); numeric(v) {
			c.SetMediaState(s[1])
			c.AddProperty("min-height", v.String()+heightUnit)
			c.SetMediaState("desktop")
		}
	}
	rowGrid(c, a, inner)
	if inheritMax && Truthy(a.Get("align")) && a.Get("align").Is("full") && Same(rowColumns(a), I(2)) && !firstOf("equal", a.Get("colLayout")).Is("row") && (Same(a.Get("breakoutLeft"), B(true)) || Same(a.Get("breakoutRight"), B(true))) {
		rowBreakout(c, a, base, inner)
	}
	c.SetSelector(base)
	c.RenderMeasureOutput(a, "borderRadius", "border-radius", MeasureArgs{Unit: "borderRadiusUnit"})
	radius := false
	for _, k := range sideKeys {
		if v := a.Get("borderRadius").Idx(k); numeric(v) && !Same(v, I(0)) {
			radius = true
		}
	}
	if radius {
		if !Same(a.Get("borderRadiusOverflow"), B(false)) {
			c.AddProperty("overflow", "clip")
		}
		c.AddProperty("isolation", "isolate")
		c.SetSelector(base + " > .kt-row-layout-overlay")
		c.RenderMeasureOutput(a, "borderRadius", "border-radius", MeasureArgs{Unit: "borderRadiusUnit"})
	}
	c.SetSelector(base)
	if Truthy(a.Get("displayBoxShadow")) {
		if item := a.Get("boxShadow").Get("0"); a.Get("boxShadow").K == Arr && item.K == Arr {
			s, _ := c.RenderShadow(item, columnShadow)
			c.AddProperty("box-shadow", s)
		} else {
			c.AddProperty("box-shadow", "rgba(0, 0, 0, 0.2) 0px 0px 14px 0px")
		}
	}
	if Truthy(a.Get("border")) || Truthy(a.Get("tabletBorder")) || Truthy(a.Get("mobileBorder")) || anyNumericSide(a, "borderWidth", "tabletBorderWidth", "mobileBorderWidth") {
		if Truthy(a.Get("border")) {
			c.AddProperty("border-color", RenderColor(a.Get("border"), none))
		}
		c.RenderMeasureOutput(a, "borderWidth", "border-width", MeasureArgs{})
		for _, s := range [][2]string{{"tabletBorder", "tablet"}, {"mobileBorder", "mobile"}} {
			if v := a.Get(s[0]); Truthy(v) {
				c.SetMediaState(s[1])
				c.AddProperty("border-color", RenderColor(v, none))
				c.SetMediaState("desktop")
			}
		}
	} else {
		c.RenderBorderStyles(a, "borderStyle", false, BorderArgs{})
	}
	bgType := firstOf("normal", a.Get("backgroundSettingTab"))
	c.SetSelector(base)
	switch phpSwitch(bgType, "normal", "gradient") {
	case "normal":
		if bg := a.Get("bgColor"); Truthy(bg) {
			noClass := !Truthy(a.Get("bgColorClass"))
			if c.page.Host.KadenceTheme() {
				if noClass {
					c.RenderColorOutput(a, "bgColor", "background-color", "")
				}
			} else if strings.HasPrefix(bg.String(), "palette") || noClass {
				c.RenderColorOutput(a, "bgColor", "background-color", "")
			}
		}
		if Truthy(a.Get("bgImg")) {
			attach := attachment(a.Get("bgImgAttachment"), a.Isset("bgImgAttachment"))
			rowImage(c, a, "bgImg", true, "", attach)
			scrollOnTablet(c, attach)
		}
	case "gradient":
		if Truthy(a.Get("gradient")) {
			addGradient(c, "background-image", a.Get("gradient"))
		}
	}
	s := &rowState{
		a: a, base: base, margin: margin, jarallax: base + ` [id*="jarallax-container-"]`,
		normal: bgType.Is("normal"), inline: Same(a.Get("backgroundInline"), B(true)),
		desktopParallax: parallaxOf(a), tb: firstItem(a, "tabletBackground"),
	}
	s.tabletBackground(c)
	s.mobileBackground(c)
	if Truthy(a.Get("overlay")) || Truthy(a.Get("overlayBgImg")) || Truthy(a.Get("overlaySecond")) || Truthy(a.Get("overlayGradient")) {
		c.SetSelector(base + " > .kt-row-layout-overlay")
		c.RenderOpacityFrom100(a, "overlayOpacity")
		first, second := opacityOr(a, "overlayFirstOpacity"), opacityOr(a, "overlaySecondOpacity")
		switch phpSwitch(firstOf("normal", a.Get("currentOverlayTab")), "normal", "gradient", "grad") {
		case "normal":
			if a.Isset("overlay") {
				c.AddProperty("background-color", RenderColor(a.Get("overlay"), first))
			}
			if Truthy(a.Get("overlayBgImg")) {
				attach := attachment(a.Get("overlayBgImgAttachment"), a.Isset("overlayBgImgAttachment"))
				rowImage(c, a, "overlayBgImg", true, "", attach)
				scrollOnTablet(c, attach)
			}
		case "gradient":
			if Truthy(a.Get("overlayGradient")) {
				addGradient(c, "background", a.Get("overlayGradient"))
			}
		case "grad":
			oldGradient(c, a, true, first, second)
		}
		if b := a.Get("overlayBlendMode"); Truthy(b) && !b.Is("none") {
			addV(c, "mix-blend-mode", b)
		}
	}
	responsiveOverlay(c, a, "tabletOverlay", "tablet", base)
	responsiveOverlay(c, a, "mobileOverlay", "mobile", base)
	if z := a.Get("zIndex"); numeric(z) {
		if v2 {
			c.SetSelector(base)
		} else {
			c.SetSelector(inner)
		}
		addV(c, "z-index", z)
		c.AddProperty("position", "relative")
	}
	if Truthy(a.Get("textColor")) {
		sel := base + " "
		for _, h := range []string{"h1", "h2", "h3", "h4", "h5", "h6"} {
			sel += "," + base + " " + h
		}
		c.SetSelector(sel)
		c.RenderColorOutput(a, "textColor", "color", "")
	}
	for _, l := range [][2]string{{"linkColor", " a"}, {"linkHoverColor", " a:hover"}} {
		if Truthy(a.Get(l[0])) {
			c.SetSelector(base + l[1])
			c.RenderColorOutput(a, l[0], "color", "")
		}
	}
	if a.Isset("bottomSep") && !Loose(a.Get("bottomSep"), S("none")) {
		unit := emptyOr(a, "bottomSepHeightUnit", "px")
		sel := base + " .kt-row-layout-bottom-sep"
		c.SetSelector(sel)
		c.AddProperty("height", firstOf("100", a.Get("bottomSepHeight")).String()+unit)
		if w := a.Get("bottomSepWidth"); isSet(w) {
			c.SetSelector(sel + " svg")
			c.AddProperty("width", w.String()+"%")
		}
		if Truthy(a.Get("bottomSepColor")) {
			c.SetSelector(sel + " svg")
			c.AddProperty("fill", RenderColor(a.Get("bottomSepColor"), none)+"!important")
		}
		for _, sz := range [][2]string{{"Tab", "tablet"}, {"Mobile", "mobile"}} {
			h, w := a.Get("bottomSepHeight"+sz[0]), a.Get("bottomSepWidth"+sz[0])
			if isSet(h) || isSet(w) {
				c.SetMediaState(sz[1])
				rowSeparator(c, sel, unit, h, w, isSet)
				c.SetMediaState("desktop")
			}
		}
	}
	if a.Isset("topSep") && !Loose(a.Get("topSep"), S("none")) {
		unit := emptyOr(a, "topSepHeightUnit", "px")
		sel := base + " .kt-row-layout-top-sep"
		c.SetSelector(sel)
		c.AddProperty("height", firstOf("100", a.Get("topSepHeight")).String()+unit)
		if w := a.Get("topSepWidth"); numeric(w) {
			c.SetSelector(sel + " svg")
			c.AddProperty("width", w.String()+"%")
		}
		if Truthy(a.Get("topSepColor")) {
			c.SetSelector(sel + " svg")
			c.AddProperty("fill", RenderColor(a.Get("topSepColor"), none)+"!important")
		}
		for _, sz := range [][2]string{{"Tab", "tablet"}, {"Mobile", "mobile"}} {
			c.SetMediaState(sz[1])
			rowSeparator(c, sel, unit, a.Get("topSepHeight"+sz[0]), a.Get("topSepWidth"+sz[0]), numeric)
		}
		c.SetMediaState("desktop")
	}
	for _, v := range [][2]string{{"vsdesk", "desktopOnly"}, {"vstablet", "tabletOnly"}, {"vsmobile", "mobile"}} {
		if Truthy(a.Get(v[0])) {
			c.SetMediaState(v[1])
			c.SetSelector(base)
			c.AddProperty("display", "none !important")
		}
	}
	c.SetMediaState("desktop")
	if a.Get("backgroundSettingTab").Is("slider") {
		settings := a.Get("backgroundSliderSettings").Idx("0")
		if Truthy(settings.Idx("showPauseButton")) {
			c.SetSelector(base + " .kb-blocks-bg-slider .kb-gallery-pause-button")
			background, color, border := "rgba(0, 0, 0, 0.8)", "#fff", "none"
			switch phpSwitch(firstOf("none", settings.Idx("arrowStyle")), "blackonlight", "outlineblack", "outlinewhite") {
			case "blackonlight":
				background, color = "rgba(255, 255, 255, 0.8)", "#000"
			case "outlineblack":
				background, color, border = "transparent", "#000", "2px solid #000"
			case "outlinewhite":
				background, border = "transparent", "2px solid #fff"
			}
			c.AddProperty("background-color", background)
			c.AddProperty("color", color)
			c.AddProperty("border", border)
		}
	}
	if b := a.Get("kadenceBlockCSS"); Truthy(b) {
		c.AddCSSString(strings.ReplaceAll(b.String(), "selector", base))
	}
}

// rowColumns is `! empty( $attributes['columns'] ) ? $attributes['columns'] : 2`.
func rowColumns(a V) V {
	if v := a.Get("columns"); Truthy(v) {
		return v
	}
	return I(2)
}

// rowGrid is the column layout part of build_css().
func rowGrid(c *CSS, a V, inner string) {
	columns := rowColumns(a)
	layout := firstOf("equal", a.Get("colLayout"))
	desktop, tablet, mobile := columnWidths(a, ""), columnWidths(a, "Tablet"), columnWidths(a, "Mobile")
	gap := func(device string) string {
		s, _ := c.RenderRowGapProperty(a, rowGutters, device, "customGutter", "gutterType")
		return s
	}
	order := a.Get("collapseOrder")
	ordered := func(l V) bool {
		return Truthy(order) && !order.Is("left-to-right") && looseIn(l, "row", "two-grid", "three-grid", "last-row", "first-row")
	}
	c.AddProperty("grid-template-columns", rowTemplateColumns(c, columns, layout, inner, gap("desktop"), desktop))
	if ordered(layout) {
		c.SetMediaState("tablet")
		rowOrder(c, inner, columns)
		c.SetMediaState("desktop")
	}
	tabletLayout := a.Get("tabletLayout")
	if !Truthy(tabletLayout) && Truthy(S(gap("tablet"))) {
		c.SetMediaState("tablet")
		c.SetSelector(inner)
		widths := desktop
		if hasCustomWidths(columns, tablet) {
			widths = tablet
		}
		c.AddProperty("grid-template-columns", rowTemplateColumns(c, columns, layout, inner, gap("tablet"), widths))
	}
	if Truthy(tabletLayout) || Truthy(tablet[0]) {
		use := layout
		if Truthy(tabletLayout) && !tabletLayout.Is("inherit") {
			use = tabletLayout
		}
		c.SetMediaState("tablet")
		c.SetSelector(inner)
		c.AddProperty("grid-template-columns", rowTemplateColumns(c, columns, use, inner, gap("tablet"), tablet))
		if ordered(use) {
			rowOrder(c, inner, columns)
		}
		c.SetMediaState("desktop")
	} else if greater(columns, 4) {
		use := firstOf("row", a.Get("mobileLayout"))
		c.SetMediaState("tablet")
		c.SetSelector(inner)
		c.AddProperty("grid-template-columns", rowTemplateColumns(c, columns, use, inner, gap("tablet"), mobile))
		if ordered(use) {
			rowOrder(c, inner, columns)
		}
		c.SetMediaState("desktop")
	}
	use := firstOf("row", a.Get("mobileLayout"))
	c.SetMediaState("mobile")
	c.SetSelector(inner)
	c.AddProperty("grid-template-columns", rowTemplateColumns(c, columns, use, inner, gap("mobile"), mobile))
	if ordered(use) {
		rowOrder(c, inner, columns)
	}
	c.SetMediaState("desktop")
}

// rowBreakout is the breakout of a full width two column row. With
// $content_width unset and kadence_blocks_is_fse_mode() false there is no
// breakpoint of its own.
func rowBreakout(c *CSS, a V, base, inner string) {
	left, right := Same(a.Get("breakoutLeft"), B(true)), Same(a.Get("breakoutRight"), B(true))
	width := "var(--wp--style--global--content-size)"
	padLeft, padRight := "0px", "0px"
	if c.page.Host.KadenceTheme() {
		padLeft, padRight = "var(--global-content-edge-padding)", "var(--global-content-edge-padding)"
	}
	unit := emptyOr(a, "paddingUnit", "px")
	side := func(k string, pad *string) {
		v := a.Get("padding").Idx(k)
		if numeric(v) {
			*pad = v.String() + unit
		} else if IsVariableValue(v) {
			*pad = spacingSizes[v.S]
		}
	}
	side("1", &padRight)
	side("3", &padLeft)
	nth := func(n string) string {
		return inner + " > .wp-block-kadence-column:nth-child(" + n + " of *:not(style))"
	}
	margins := func(suffix, start, end string) {
		if left {
			c.SetSelector(nth("1") + suffix)
			c.AddProperty("margin-inline-start", start)
		}
		if right {
			c.SetSelector(nth("2") + suffix)
			c.AddProperty("margin-inline-end", end)
		}
	}
	c.SetSelector(base)
	c.AddProperty("--breakout-negative-margin-right", "calc( ( ( ( var(--global-vw, 100vw) - ( "+width+" - ( "+padRight+"*2 ) ) ) / 2 ) *-1) + -1px)")
	c.AddProperty("--breakout-negative-margin-left", "calc( ( ( ( var(--global-vw, 100vw) - ( "+width+" - ( "+padLeft+"*2 ) ) ) / 2 ) *-1) + -1px)")
	if c.page.filterBool("kadence_blocks_css_output_media_queries", true) {
		c.SetMediaState("desktopOnly")
	}
	margins("", "calc( "+padLeft+" *-1 )", "calc( "+padRight+" *-1 )")
	c.SetMediaState("desktop")
	if c.page.filterBool("kadence_blocks_css_output_media_queries", true) {
		c.SetMediaState("desktopOnly")
		margins("", "var(--breakout-negative-margin-left)", "var(--breakout-negative-margin-right)")
		c.SetMediaState("desktop")
	} else {
		margins(":not(.specificity)", "var(--breakout-negative-margin-left, calc( "+padLeft+" *-1 ) )", "var(--breakout-negative-margin-right, calc( "+padRight+" *-1 ))")
	}
	c.SetMediaState("tabletOnly")
	if left {
		c.SetSelector(inner + ":not(.kt-tab-layout-row) > .wp-block-kadence-column:nth-child(1 of *:not(style))")
		c.AddProperty("margin-inline-start", "calc( "+padLeft+" *-1 )")
	}
	if right {
		c.SetSelector(inner + ":not(.kt-tab-layout-row) > .wp-block-kadence-column:nth-child(2 of *:not(style))")
		c.AddProperty("margin-inline-end", "calc( "+padRight+" *-1 )")
	}
	c.SetMediaState("desktop")
}

// rowDividers are get_divider_render()'s paths.
var rowDividers = [][2]string{
	{"ct", `<path d="M1000,0l-500,98l-500,-98l0,100l1000,0l0,-100Z" />`},
	{"cti", `<path d="M500,2l500,98l-1000,0l500,-98Z" />`},
	{"ctd", `<path d="M1000,0l-500,98l-500,-98l0,100l1000,0l0,-100Z" style="opacity: 0.4" /><path d="M1000,20l-500,78l-500,-78l0,80l1000,0l0,-80Z" />`},
	{"ctdi", `<path d="M500,2l500,78l0,20l-1000,0l0,-20l500,-78Z" style="opacity: 0.4" /><path d="M500,2l500,98l-1000,0l500,-98Z" />`},
	{"sltl", `<path d="M1000,0l-1000,100l1000,0l0,-100Z" />`},
	{"sltli", `<path d="M0,100l1000,-100l-1000,0l0,100Z" />`},
	{"sltr", `<path d="M0,0l1000,100l-1000,0l0,-100Z" />`},
	{"sltri", `<path d="M1000,100l-1000,-100l1000,0l0,100Z" />`},
	{"crv", `<path d="M1000,100c0,0 -270.987,-98 -500,-98c-229.013,0 -500,98 -500,98l1000,0Z" />`},
	{"crvi", `<path d="M1000,0c0,0 -270.987,98 -500,98c-229.013,0 -500,-98 -500,-98l0,100l1000,0l0,-100Z" />`},
	{"crvl", `<path d="M1000,100c0,0 -420.987,-98 -650,-98c-229.013,0 -350,98 -350,98l1000,0Z" />`},
	{"crvli", `<path d="M1000,0c0,0 -420.987,98 -650,98c-229.013,0 -350,-98 -350,-98l0,100l1000,0l0,-100Z" />`},
	{"crvr", `<path d="M1000,100c0,0 -120.987,-98 -350,-98c-229.013,0 -650,98 -650,98l1000,0Z" />`},
	{"crvri", `<path d="M1000,0c0,0 -120.987,98 -350,98c-229.013,0 -650,-98 -650,-98l0,100l1000,0l0,-100Z" />`},
	{"wave", `<path d="M1000,40c0,0 -120.077,-38.076 -250,-38c-129.923,0.076 -345.105,78 -500,78c-154.895,0 -250,-30 -250,-30l0,50l1000,0l0,-60Z" />`},
	{"wavei", `<path d="M0,40c0,0 120.077,-38.076 250,-38c129.923,0.076 345.105,78 500,78c154.895,0 250,-30 250,-30l0,50l-1000,0l0,-60Z" />`},
	{"waves", `<path d="M1000,40c0,0 -120.077,-38.076 -250,-38c-129.923,0.076 -345.105,78 -500,78c-154.895,0 -250,-30 -250,-30l0,50l1000,0l0,-60Z" /><path d="M1000,40c0,0 -120.077,-38.076 -250,-38c-129.923,0.076 -345.105,73 -500,73c-154.895,0 -250,-45 -250,-45l0,70l1000,0l0,-60Z" style="opacity: 0.4" /><path d="M1000,40c0,0 -120.077,-38.076 -250,-38c-129.923,0.076 -345.105,68 -500,68c-154.895,0 -250,-65 -250,-65l0,95l1000,0l0,-60Z" style="opacity: 0.4" />`},
	{"wavesi", `<path d="M0,40c0,0 120.077,-38.076 250,-38c129.923,0.076 345.105,78 500,78c154.895,0 250,-30 250,-30l0,50l-1000,0l0,-60Z" /><path d="M0,40c0,0 120.077,-38.076 250,-38c129.923,0.076 345.105,73 500,73c154.895,0 250,-45 250,-45l0,70l-1000,0l0,-60Z" style="opacity: 0.4" /><path d="M0,40c0,0 120.077,-38.076 250,-38c129.923,0.076 345.105,68 500,68c154.895,0 250,-65 250,-65l0,95l-1000,0l0,-60Z" style="opacity: 0.4" />`},
	{"mtns", `<path d="M1000,50l-182.69,-45.286l-292.031,61.197l-190.875,-41.075l-143.748,28.794l-190.656,-23.63l0,70l1000,0l0,-50Z" style="opacity: 0.4" /><path d="M1000,57l-152.781,-22.589l-214.383,19.81l-159.318,-21.471l-177.44,25.875l-192.722,5.627l-103.356,-27.275l0,63.023l1000,0l0,-43Z" />`},
	{"littri", `<path d="M500,2l25,98l-50,0l25,-98Z" />`},
	{"littrii", `<path d="M1000,100l-1000,0l0,-100l475,0l25,98l25,-98l475,0l0,100Z" />`},
	{"threelevels", `<path style="opacity: 0.33" d="M0 95L1000 0v100H0v-5z"></path><path style="opacity: 0.66" d="M0 95l1000-67.944V100H0v-5z"></path><path d="M0 95l1000-40.887V100H0v-5z"></path>`},
	{"threelevelsi", `<path style="opacity: 0.33" d="M1000 95L0 0v100h1000v-5z"></path><path style="opacity: 0.66" d="M1000 95L0 27.056V100h1000v-5z"></path><path d="M1000 95L0 54.113V100h1000v-5z"></path>`},
}

// rowDivider is get_divider_render().
func rowDivider(p *Page, divider V, location string) string {
	paths := NewArray()
	for _, d := range rowDividers {
		paths.Set(d[0], S(d[1]))
	}
	paths = p.Host.Filter("kadence_blocks_row_divider_paths", paths, S(location))
	key, ok := scalarString(divider)
	if !ok || paths.K != Arr || !paths.Isset(key) {
		return ""
	}
	return `<div class="kt-row-layout-` + EscAttr(location) + `-sep kt-row-sep-type-` + EscAttr(key) + `"><svg viewBox="0 0 1000 100" preserveAspectRatio="none">` + paths.Get(key).String() + `</svg></div>`
}

// overlayOn is has_overlay()'s test of one overlay.
func overlayOn(o V, gradient string) bool {
	switch phpSwitch(firstOf("normal", o.Get("currentOverlayTab")), "normal", "gradient", "grad") {
	case "normal":
		return Truthy(o.Get("overlay")) || Truthy(o.Get("overlayBgImg"))
	case "gradient":
		return Truthy(o.Get(gradient))
	case "grad":
		return Truthy(o.Get("overlay"))
	}
	return false
}

// hasOverlay is has_overlay().
func hasOverlay(a V) bool {
	if overlayOn(a, "overlayGradient") {
		return true
	}
	for _, k := range []string{"tabletOverlay", "mobileOverlay"} {
		o := a.Get(k)
		if o.K != Arr || o.Get("0").K != Arr {
			continue
		}
		if o = o.Get("0"); Truthy(o.Get("enable")) && overlayOn(o, "gradient") {
			return true
		}
	}
	return false
}

var paletteFallbacks = map[string]string{"palette2": "#2B6CB0", "palette3": "#1A202C", "palette4": "#2D3748", "palette5": "#4A5568", "palette6": "#718096", "palette7": "#EDF2F7", "palette8": "#F7FAFC", "palette9": "#ffffff"}

// outputColor is output_color() with no opacity.
func outputColor(color V) V {
	if !Truthy(color) || color.K == Arr || !strings.HasPrefix(color.String(), "palette") {
		return color
	}
	fallback, ok := paletteFallbacks[color.String()]
	if !ok || color.K != Str {
		fallback = "#3182CE"
	}
	return S("var(--global-" + color.String() + ", " + fallback + ")")
}

// escapedAttributes is build_escaped_html_attributes().
func escapedAttributes(attrs V) string {
	out := ""
	for i, k := range attrs.A.Keys {
		v := attrs.A.Vals[i]
		if v.K == Bool {
			if v.I != 0 {
				out += " " + EscAttr(k)
			}
			continue
		}
		out += " " + EscAttr(k) + `="` + EscAttr(v.String()) + `"`
	}
	return out
}

// rowSlider is get_slider_render().
func rowSlider(p *Page, a V) string {
	count, slides := a.Get("backgroundSliderCount"), a.Get("backgroundSlider")
	if !Truthy(count) || !Truthy(slides) {
		return ""
	}
	set := a.Get("backgroundSliderSettings").Idx("0")
	dot := firstOf("dark", set.Idx("dotStyle")).String()
	arrow := firstOf("none", set.Idx("arrowStyle")).String()
	speed := I(400)
	if v := set.Idx("tranSpeed"); Truthy(v) {
		speed = v
	}
	pause := I(7000)
	if v := set.Idx("speed"); Truthy(v) {
		pause = v
	}
	fade, auto, button := true, true, false
	if v := set.Idx("fade"); isSet(v) {
		fade = Truthy(v)
	}
	if v := set.Idx("autoPlay"); isSet(v) {
		auto = Truthy(v)
	}
	if v := set.Idx("showPauseButton"); isSet(v) {
		button = Truthy(v)
	}
	tf := map[bool]string{true: "true", false: "false"}
	out := `<div class="kt-blocks-carousel kb-blocks-bg-slider kt-carousel-container-dotstyle-` + EscAttr(dot) + `">`
	out += `<div class="kt-blocks-carousel-init splide kb-blocks-bg-slider-init kt-carousel-arrowstyle-` + EscAttr(arrow) + ` kt-carousel-dotstyle-` + EscAttr(dot) + `" data-slider-anim-speed="` + EscAttr(speed.String()) + `" data-slider-type="slider" data-slider-scroll="1" data-slider-arrows="` + tf[arrow != "none"] + `" data-slider-fade="` + tf[fade] + `" data-slider-dots="` + tf[dot != "none"] + `" data-slider-hover-pause="false" data-slider-auto="` + tf[auto] + `" data-slider-speed="` + EscAttr(pause.String()) + `" data-show-pause-button="` + tf[button] + `">`
	out += `<div class="splide__track"><ul class="splide__list">`
	if slides.K == Arr {
		for i, key := range slides.A.Keys {
			slide := slides.A.Vals[i]
			var style []string
			if c := slide.Idx("bgColor"); Truthy(c) {
				style = append(style, "background-color:"+EscAttr(outputColor(c).String())+";")
			}
			if img := slide.Idx("bgImg"); Truthy(img) {
				style = append(style, "background-image:"+EscAttr("url("+img.String()+")")+";")
				for _, s := range [][2]string{{"bgImgSize", "background-size"}, {"bgImgPosition", "background-position"}, {"bgImgRepeat", "background-repeat"}} {
					if v := a.Get(s[0]); Truthy(v) {
						style = append(style, s[1]+":"+EscAttr(v.String())+";")
					}
				}
			}
			attrs := Map("class", "kb-bg-slide kb-bg-slide-"+key, "style", strings.Join(style, " "))
			attrs = p.Host.Filter("kadence_blocks_row_slider_attrs", attrs, a)
			out += `<li class="splide__slide kb-bg-slide-contain"><div ` + escapedAttributes(attrs) + `></div></li>`
			if Loose(count, I(int64(i+1))) {
				break
			}
		}
	}
	out += `</ul></div>`
	if auto && button {
		out += `<button class="kb-gallery-pause-button splide__toggle" type="button" aria-label="Toggle autoplay">`
		out += `<span class="kb-gallery-pause-icon splide__toggle__pause"><svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><rect x="6" y="4" width="4" height="16" fill="currentColor"/><rect x="14" y="4" width="4" height="16" fill="currentColor"/></svg></span>`
		out += `<span class="kb-gallery-play-icon splide__toggle__play"><svg width="24" height="24" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M8 5v14l11-7z" fill="currentColor"/></svg></span>`
		out += `</button>`
	}
	return out + `</div></div>`
}

// preventPreload is prevent_preload_when_hidden().
func preventPreload(p *Page, a V) bool {
	on := func(k string) bool { return Truthy(a.Get(k).Idx("0").Idx("enable")) }
	return (on("tabletBackground") || on("mobileBackground")) && p.filterBool("kadence_blocks_rowlayout_prevent_preload_for_mobile", true)
}

// phpURLEncode is urlencode().
func phpURLEncode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case wordByte(c) || c == '-' || c == '.':
			b.WriteByte(c)
		case c == ' ':
			b.WriteByte('+')
		default:
			b.WriteString("%" + strings.ToUpper(strconv.FormatUint(uint64(c)|0x100, 16)[1:]))
		}
	}
	return b.String()
}

// buildQuery is http_build_query() of ordered pairs of scalars: null is
// left out, a boolean is 0 or 1.
func buildQuery(pairs [][2]V) string {
	var parts []string
	for _, kv := range pairs {
		v := kv[1]
		switch v.K {
		case Null, Arr:
			continue
		case Bool:
			v = I(v.I)
		}
		parts = append(parts, phpURLEncode(kv[0].S)+"="+phpURLEncode(v.String()))
	}
	return strings.Join(parts, "&")
}

const (
	rowPlayIcon   = `<svg viewBox="0 0 448 512" height="16" width="16" fill="currentColor" xmlns="https://www.w3.org/2000/svg"><path d="M424.4 214.7L72.4 6.6C43.8-10.3 0 6.1 0 47.9V464c0 37.5 40.7 60.1 72.4 41.3l352-208c31.4-18.5 31.5-64.1 0-82.6z"></path></svg>`
	rowPauseIcon  = `<svg viewBox="0 0 448 512" height="16" width="16" fill="currentColor" xmlns="https://www.w3.org/2000/svg"><path d="M144 479H48c-26.5 0-48-21.5-48-48V79c0-26.5 21.5-48 48-48h96c26.5 0 48 21.5 48 48v352c0 26.5-21.5 48-48 48zm304-48V79c0-26.5-21.5-48-48-48h-96c-26.5 0-48 21.5-48 48v352c0 26.5 21.5 48 48 48h96c26.5 0 48-21.5 48-48z"></path></svg>`
	rowUnmuteIcon = `<svg viewBox="0 0 256 512" height="16" width="16" fill="currentColor" xmlns="https://www.w3.org/2000/svg"><path d="M256 88.017v335.964c0 21.438-25.943 31.998-40.971 16.971L126.059 352H24c-13.255 0-24-10.745-24-24V184c0-13.255 10.745-24 24-24h102.059l88.971-88.954c15.01-15.01 40.97-4.49 40.97 16.971z"></path></svg>`
	rowMuteIcon   = `<svg viewBox="0 0 576 512" height="16" width="16" fill="currentColor" xmlns="http://www.w3.org/2000/svg"><path d="M256 88.017v335.964c0 21.438-25.943 31.998-40.971 16.971L126.059 352H24c-13.255 0-24-10.745-24-24V184c0-13.255 10.745-24 24-24h102.059l88.971-88.954c15.01-15.01 40.97-4.49 40.97 16.971zm182.056-77.876C422.982.92 403.283 5.668 394.061 20.745c-9.221 15.077-4.473 34.774 10.604 43.995C468.967 104.063 512 174.983 512 256c0 73.431-36.077 142.292-96.507 184.206-14.522 10.072-18.129 30.01-8.057 44.532 10.076 14.528 30.016 18.126 44.531 8.057C529.633 438.927 576 350.406 576 256c0-103.244-54.579-194.877-137.944-245.859zM480 256c0-68.547-36.15-129.777-91.957-163.901-15.076-9.22-34.774-4.471-43.994 10.607-9.22 15.078-4.471 34.774 10.607 43.994C393.067 170.188 416 211.048 416 256c0 41.964-20.62 81.319-55.158 105.276-14.521 10.073-18.128 30.01-8.056 44.532 6.216 8.96 16.185 13.765 26.322 13.765a31.862 31.862 0 0 0 18.21-5.709C449.091 377.953 480 318.938 480 256zm-96 0c0-33.717-17.186-64.35-45.972-81.944-15.079-9.214-34.775-4.463-43.992 10.616s-4.464 34.775 10.615 43.992C314.263 234.538 320 244.757 320 256a32.056 32.056 0 0 1-13.802 26.332c-14.524 10.069-18.136 30.006-8.067 44.53 10.07 14.525 30.008 18.136 44.53 8.067C368.546 316.983 384 287.478 384 256z"></path></svg>`
)

// rowVideo is get_video_render().
func rowVideo(p *Page, a V) string {
	video := a.Get("backgroundVideo").Idx("0")
	if !Truthy(video.Idx("local")) && !Truthy(video.Idx("vimeo")) && !Truthy(video.Idx("youTube")) {
		return ""
	}
	kind := S("local")
	if v := a.Get("backgroundVideoType"); Truthy(v) {
		kind = v
	}
	prevent := preventPreload(p, a)
	off := func(k string) bool { return Same(video.Get(k), B(false)) }
	id := "bg-row-video-" + EscAttr(a.Get("uniqueID").String())
	local := Loose(S("local"), kind)
	var args V
	if local {
		args = Map("class", "kb-blocks-bg-video", "id", id, "playsinline", "", "muted", map[bool]string{true: "false", false: ""}[off("mute")], "loop", map[bool]string{true: "false", false: ""}[off("loop")], "src", video.Get("local"))
	} else {
		base, videoID := "https://player.vimeo.com/video/", video.Get("vimeo")
		if Loose(S("youtube"), kind) {
			base, videoID = "https://www.youtube.com/embed/", video.Get("youTube")
		}
		flag := func(k string) V {
			if off(k) {
				return I(0)
			}
			return I(1)
		}
		query := "?" + buildQuery([][2]V{{S("autoplay"), I(1)}, {S("controls"), I(0)}, {S("mute"), flag("mute")}, {S("muted"), flag("mute")}, {S("loop"), flag("loop")}, {S("playlist"), videoID}, {S("disablekb"), I(1)}, {S("modestbranding"), I(1)}, {S("playsinline"), I(1)}, {S("rel"), I(0)}, {S("background"), I(1)}})
		args = Map("class", "kb-blocks-bg-video "+kind.String(), "id", id, "src", base+videoID.String()+query)
	}
	if Truthy(a.Get("bgImg")) && kind.Is("local") {
		args.Set("poster", a.Get("bgImg"))
	}
	if prevent {
		args.Set("preload", S("none"))
	} else {
		args.Set("autoplay", S(""))
	}
	for _, k := range []string{"loop", "muted"} {
		if args.Isset(k) && Loose(args.Get(k), S("false")) {
			args.Unset(k)
		}
	}
	args = p.Host.Filter("kadence_blocks_row_video_attrs", args, a)
	var attrs []string
	if args.K == Arr {
		for i, k := range args.A.Keys {
			if v := args.A.Vals[i]; Truthy(v) {
				attrs = append(attrs, k+`="`+EscAttr(v.String())+`"`)
			} else {
				attrs = append(attrs, k)
			}
		}
	}
	ratio := "16-9"
	if r := video.Get("ratio"); Truthy(r) {
		ratio = strings.ReplaceAll(r.String(), "/", "-")
	}
	if !local {
		return `<div class="kb-blocks-bg-video-container embedded"><div class="kb-bg-video-iframe kb-bg-video-ratio-` + EscAttr(ratio) + `"><iframe frameborder="0" ` + strings.Join(attrs, " ") + `></iframe></div></div>`
	}
	buttons := ""
	play := Truthy(video.Get("btns"))
	unmuted := off("mute")
	audio := (!video.Isset("btnsMute") && play && unmuted) || Truthy(video.Get("btnsMute"))
	if play || audio {
		buttons += `<div class="kb-background-video-buttons-wrapper kb-background-video-buttons-html5">`
		if play {
			buttons += `<button class="kb-background-video-play kb-toggle-video-btn" aria-label="Play" aria-hidden="true" style="display: none;">` + rowPlayIcon + `</button>`
			buttons += `<button class="kb-background-video-pause kb-toggle-video-btn" aria-label="Pause" aria-hidden="false">` + rowPauseIcon + `</button>`
		}
		if audio {
			hidden, shown := `aria-hidden="true" style="display: none;"`, `aria-hidden="false"`
			if unmuted {
				hidden, shown = shown, hidden
			}
			buttons += `<button class="kb-background-video-unmute kb-toggle-video-btn" aria-label="Unmute" ` + shown + `>` + rowUnmuteIcon + `</button>`
			buttons += `<button class="kb-background-video-mute kb-toggle-video-btn" aria-label="Mute" ` + hidden + `>` + rowMuteIcon + `</button>`
		}
		buttons += `</div>`
	}
	return `<div class="kb-blocks-bg-video-container"><video ` + strings.Join(attrs, " ") + `></video>` + buttons + `</div>`
}

var rowTags = []string{"div", "header", "section", "article", "main", "aside", "footer"}

// rowScripts is the rowlayout block's render_scripts() past its own stylesheet.
func rowScripts(p *Page, a V) {
	parallax := func(k string) bool { return Truthy(a.Get(k)) && a.Get(k+"Attachment").Is("parallax") }
	if parallax("bgImg") || parallax("overlayBgImg") {
		p.EnqueueScript("kadence-blocks-parallax-js")
	}
	if a.Get("backgroundSettingTab").Is("slider") {
		p.enqueueStyle("kadence-blocks-splide")
		p.EnqueueScript("kadence-blocks-splide-init")
	}
	if !a.Get("backgroundSettingTab").Is("video") || !a.Isset("backgroundVideo") {
		return
	}
	video := a.Get("backgroundVideo").Idx("0")
	if !isSet(video) {
		return
	}
	play := Same(video.Idx("btns"), B(true))
	audio := (!isSet(video.Idx("btnsMute")) && play && Same(video.Idx("mute"), B(false))) || Truthy(video.Idx("btnsMute"))
	if play || audio {
		p.EnqueueScript("kadence-blocks-video-bg")
	}
}

// previewScript is the script build_html() adds after a video row whose
// video is held back on small screens.
func previewScript(a V) string {
	size := "767"
	if Loose(S("true"), a.Get("tabletBackground").Idx("0").Idx("enable")) && Truthy(a.Get("tabletBackground").Idx("0").Idx("enable")) {
		size = "1024"
	}
	id := EscAttr(a.Get("uniqueID").String())
	return `<script>if( window.innerWidth > ` + size + ` ){document.getElementById("bg-row-video-` + id + `").removeAttribute("preload");document.getElementById("bg-row-video-` + id + `").setAttribute("autoplay","");}</script>`
}

// rowlayoutHTML is Kadence_Blocks_Rowlayout_Block::build_html().
func rowlayoutHTML(p *Page, a V, id, content string) string {
	videoTab := Truthy(a.Get("backgroundSettingTab")) && a.Get("backgroundSettingTab").Is("video") && Truthy(a.Get("backgroundVideo").Idx("0").Idx("local"))
	if !(Truthy(a.Get("kbVersion")) && greater(a.Get("kbVersion"), 1)) {
		if !videoTab || !preventPreload(p, a) {
			return content
		}
		uid := EscAttr(a.Get("uniqueID").String())
		if img := a.Get("bgImg"); Truthy(img) {
			content = strings.ReplaceAll(content, `kt-layout-id`+uid+`"><div class="kb-blocks-bg-video-container"><video class="kb-blocks-bg-video" poster="`+img.String()+`" playsinline autoplay`, `kt-layout-id`+uid+`"><div class="kb-blocks-bg-video-container"><video id="bg-row-video-`+uid+`" class="kb-blocks-bg-video" poster=" `+img.String()+`" playsinline preload="none"`)
		} else {
			content = strings.ReplaceAll(content, `kt-layout-id`+uid+`"><div class="kb-blocks-bg-video-container"><video class="kb-blocks-bg-video" playsinline autoplay`, `kt-layout-id`+uid+`"><div class="kb-blocks-bg-video-container"><video id="bg-row-video-`+uid+`" class="kb-blocks-bg-video" playsinline preload="none"`)
		}
		return content + previewScript(a)
	}
	tag := htmlTag(a, "htmlTag", "div", rowTags, "")
	outer := []string{"kb-row-layout-wrap", "kb-row-layout-id" + id}
	if v := a.Get("align"); Truthy(v) {
		outer = append(outer, "align"+v.String())
	} else {
		outer = append(outer, "alignnone")
	}
	for _, v := range [][2]string{{"vsdesk", "kb-v-lg-hidden"}, {"vstablet", "kb-v-md-hidden"}, {"vsmobile", "kb-v-sm-hidden"}} {
		if Truthy(a.Get(v[0])) {
			outer = append(outer, v[1])
		}
	}
	if v := a.Get("bgColorClass"); Truthy(v) {
		outer = append(outer, "has-"+v.String()+"-background-color")
	}
	for _, k := range []string{"bgImg", "bgColor", "gradient", "overlay", "overlayBgImg", "overlayGradient"} {
		if Truthy(a.Get(k)) {
			outer = append(outer, "kt-row-has-bg")
			break
		}
	}
	if parallaxOf(a) {
		outer = append(outer, "kt-jarallax")
	}
	inner := []string{"kt-row-column-wrap", "kt-has-" + rowColumns(a).String() + "-columns"}
	for _, l := range [][3]string{{"colLayout", "kt-row-layout-", "equal"}, {"tabletLayout", "kt-tab-layout-", "inherit"}, {"mobileLayout", "kt-mobile-layout-", "inherit"}} {
		inner = append(inner, l[1]+firstOf(l[2], a.Get(l[0])).String())
	}
	if v := a.Get("verticalAlignment"); Truthy(v) {
		inner = append(inner, "kt-row-valign-"+v.String())
	}
	if Truthy(a.Get("columnsInnerHeight")) {
		inner = append(inner, "kt-inner-column-height-full")
	}
	if Truthy(a.Get("inheritMaxWidth")) {
		inner = append(inner, "kb-theme-content-width")
	}
	args := Map("class", strings.Join(outer, " "))
	bgType := firstOf("normal", a.Get("backgroundSettingTab"))
	if bgType.Is("normal") && Truthy(a.Get("bgImg")) && Truthy(a.Get("backgroundInline")) {
		args.Set("style", S("background-image: url("+a.Get("bgImg").String()+");"))
	}
	if v := a.Get("anchor"); Truthy(v) {
		args.Set("id", v)
	}
	extra := ""
	if bgType.Is("slider") {
		extra += rowSlider(p, a)
	}
	if bgType.Is("video") {
		extra += rowVideo(p, a)
	}
	if hasOverlay(a) {
		kind := firstOf("normal", a.Get("currentOverlayTab"))
		jarallax := ""
		if kind.Is("normal") && Truthy(a.Get("overlayBgImg")) && a.Get("overlayBgImgAttachment").Is("parallax") {
			jarallax = " kt-jarallax"
		}
		extra += `<div class="kt-row-layout-overlay kt-row-overlay-` + EscAttr(kind.String()) + jarallax + `"></div>`
	}
	for _, s := range [][2]string{{"topSep", "top"}, {"bottomSep", "bottom"}} {
		if v := a.Get(s[0]); Truthy(v) && !v.Is("none") {
			extra += rowDivider(p, v, s[1])
		}
	}
	if Truthy(a.Get("bgImg")) && Truthy(a.Get("bgImgAttachment")) && Loose(a.Get("bgImgAttachment"), S("parallax")) {
		if v := a.Get("bgImgPosition"); Truthy(v) {
			args.Set("data-img-position", v)
		}
		if v := a.Get("bgImgSize"); Truthy(v) {
			args.Set("data-img-size", v)
			if !v.Is("cover") && Truthy(a.Get("bgImgRepeat")) {
				args.Set("data-img-repeat", a.Get("bgImgRepeat"))
			}
		}
	}
	args = p.Host.Filter("kadence_blocks_row_wrapper_args", args, a)
	var pairs [][2]V
	if args.K == Arr {
		for i, k := range args.A.Keys {
			pairs = append(pairs, [2]V{S(k), args.A.Vals[i]})
		}
	}
	content = "<" + tag + " " + wrapperAttributes("rowlayout", a, true, pairs) + ">" + extra + `<div class="` + EscAttr(strings.Join(inner, " ")) + `">` + content + "</div></" + tag + ">"
	if videoTab && preventPreload(p, a) {
		content += previewScript(a)
	}
	return content
}
