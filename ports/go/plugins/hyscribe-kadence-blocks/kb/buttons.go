// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import "strings"

// phpSwitch is the first case PHP's switch matches with ==, "" for none.
func phpSwitch(v V, cases ...string) string {
	for _, c := range cases {
		if Loose(v, S(c)) {
			return c
		}
	}
	return ""
}

// addV is add_property() of a raw value: wp_strip_all_tags() makes an
// array empty.
func addV(c *CSS, property string, v V) {
	if v.K == Arr {
		return
	}
	c.AddPropertyV(property, v)
}

// enqueueStyle is enqueue_style() of a stylesheet the port registers,
// kept in scripts under "style:" and its handle.
func (p *Page) enqueueStyle(handle string) {
	a, ok := scripts["style:"+handle]
	if !ok {
		return
	}
	if p.enqueued["css:"+handle] {
		return
	}
	p.enqueued["css:"+handle] = true
	a.Handle = handle
	p.Host.Enqueue(a)
}

// splitWS is preg_split( '/\s+/', $s, -1, PREG_SPLIT_NO_EMPTY ).
func splitWS(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r < 0x80 && strings.ContainsRune(" \t\n\v\f\r", r) })
}

// scalarString is a value get_block_wrapper_attributes() keeps: a string
// or number as a string, ok false for anything else.
func scalarString(v V) (string, bool) {
	switch v.K {
	case Int, Float, Str:
		return v.String(), true
	}
	return "", false
}

// wrapperAttributes is get_block_wrapper_attributes( $extra ) of a Kadence
// block, whose supports add its custom and generated class names and,
// with anchor support, its anchor.
func wrapperAttributes(name string, a V, anchor bool, extra [][2]V) string {
	supports := map[string]string{}
	if a.Exists("className") {
		if s, ok := scalarString(a.Get("className")); ok {
			supports["class"] = s
		}
	}
	generated := "wp-block-kadence-" + name
	if supports["class"] == "" {
		supports["class"] = generated
	} else {
		supports["class"] += " " + generated
	}
	if v := a.Get("anchor"); anchor && a.Len() > 0 && v.K == Str && v.S != "" {
		supports["id"] = v.S
	}
	get := func(k string) string {
		for _, kv := range extra {
			if kv[0].S == k {
				s, _ := scalarString(kv[1])
				return s
			}
		}
		return ""
	}
	var out [][2]string
	for _, k := range []string{"style", "class", "id", "aria-label"} {
		fresh, more := supports[k], get(k)
		if fresh == "" && more == "" {
			continue
		}
		var v string
		switch k {
		case "style":
			var parts []string
			for _, s := range []string{fresh, more} {
				if s = strings.TrimRight(Trim(s), ";"); s != "" && s != "0" {
					parts = append(parts, s)
				}
			}
			v = SafeCSSFilterAttr(strings.Join(parts, ";"))
		case "class":
			var classes []string
			seen := map[string]bool{}
			for _, c := range append(splitWS(more), splitWS(fresh)...) {
				if !seen[c] {
					seen[c] = true
					classes = append(classes, c)
				}
			}
			v = strings.Join(classes, " ")
		default:
			v = fresh
			if more != "" {
				v = more
			}
		}
		out = append(out, [2]string{k, v})
	}
	for _, kv := range extra {
		switch kv[0].S {
		case "style", "class", "id", "aria-label":
			continue
		}
		s, ok := scalarString(kv[1])
		if !ok {
			continue
		}
		replaced := false
		for i := range out {
			if out[i][0] == kv[0].S {
				out[i][1], replaced = s, true
			}
		}
		if !replaced {
			out = append(out, [2]string{kv[0].S, s})
		}
	}
	return attrString(out)
}

// argSet is $args[ $k ] = $v over ordered wrapper args.
func argSet(args *[][2]V, k string, v V) {
	for i := range *args {
		if (*args)[i][0].S == k {
			(*args)[i][1] = v
			return
		}
	}
	*args = append(*args, [2]V{S(k), v})
}

// alignH is the hAlign switch of the advancedbtn block's build_css().
func alignH(c *CSS, property string, v V) {
	switch phpSwitch(v, "left", "center", "right", "space-between") {
	case "left":
		c.AddProperty(property, "flex-start")
	case "center":
		c.AddProperty(property, "center")
	case "right":
		c.AddProperty(property, "flex-end")
	case "space-between":
		if property == "align-items" {
			c.AddProperty(property, "center")
		} else {
			c.AddProperty(property, "space-between")
		}
	}
}

// alignV is the vAlign switch of the advancedbtn block's build_css().
func alignV(c *CSS, property string, v V) {
	switch phpSwitch(v, "top", "center", "bottom") {
	case "top":
		c.AddProperty(property, "flex-start")
	case "center":
		c.AddProperty(property, "center")
	case "bottom":
		c.AddProperty(property, "flex-end")
	}
}

// firstOf is `! empty( $a ) ? $a : ( ! empty( $b ) ? $b : ... )`.
func firstOf(fallback string, values ...V) V {
	for _, v := range values {
		if Truthy(v) {
			return v
		}
	}
	return S(fallback)
}

// advancedbtnCSS is Kadence_Blocks_Advancedbtn_Block::build_css().
func advancedbtnCSS(c *CSS, a V, id, styleID string) {
	c.SetStyleID("kb-advancedbtn" + styleID)
	c.SetSelector(".wp-block-kadence-advancedbtn.kt-btns" + id + ", .site .entry-content .wp-block-kadence-advancedbtn.kt-btns" + id + ", .wp-block-kadence-advancedbtn.kb-btns" + id + ", .site .entry-content .wp-block-kadence-advancedbtn.kb-btns" + id)
	if m := a.Get("margin").Idx("0"); m.K == Arr {
		c.RenderMeasureOutput(Merge(m, Map("marginType", emptyOr(a, "marginUnit", "px"))), "margin", "margin", MeasureArgs{Desktop: "desk", Tablet: "tablet", Mobile: "mobile"})
	}
	c.SetSelector(".wp-block-kadence-advancedbtn.kb-btns" + id)
	c.RenderMeasureOutput(a, "padding", "padding", MeasureArgs{Unit: "paddingUnit"})
	c.RenderGap(a, "gap", "gap", "gapUnit", [3]string{})
	h, v := "justify-content", "align-items"
	orientation := a.Get("orientation")
	if o := orientation.Idx("0"); Truthy(o) {
		addV(c, "flex-direction", o)
		if o.Is("column") || o.Is("column-reverse") {
			h, v = "align-items", "justify-content"
		}
	}
	if Truthy(a.Get("hAlign")) {
		alignH(c, h, a.Get("hAlign"))
	}
	if Truthy(a.Get("vAlign")) {
		alignV(c, v, a.Get("vAlign"))
	}
	for i, state := range []string{"tablet", "mobile"} {
		c.SetMediaState(state)
		update := false
		if o := orientation.Idx(sideKeys[i+1]); Truthy(o) {
			update = true
			addV(c, "flex-direction", o)
			if o.Is("column") || o.Is("column-reverse") {
				h, v = "align-items", "justify-content"
			} else if o.Is("row") || o.Is("row-reverse") {
				h, v = "justify-content", "align-items"
			}
		}
		hKeys := []V{a.Get("thAlign"), a.Get("hAlign")}
		vKeys := []V{a.Get("tvAlign"), a.Get("vAlign")}
		if state == "mobile" {
			hKeys = append([]V{a.Get("mhAlign")}, hKeys...)
			vKeys = append([]V{a.Get("mvAlign")}, vKeys...)
		}
		if Truthy(hKeys[0]) || update {
			alignH(c, h, firstOf("center", hKeys...))
		}
		if Truthy(vKeys[0]) || update {
			alignV(c, v, firstOf("center", vKeys...))
		}
	}
	c.SetMediaState("desktop")
	btns := a.Get("btns")
	if btns.K == Arr {
		for _, b := range btns.Values() {
			if b.K == Arr && Truthy(b.Get("target")) && Loose(S("video"), b.Get("target")) {
				c.page.enqueueStyle("kadence-simplelightbox-css")
				c.page.EnqueueScript("kadence-blocks-videolight-js")
			}
		}
	}
	if a.Isset("typography") || a.Isset("textTransform") || a.Isset("fontWeight") || a.Isset("fontStyle") {
		c.SetSelector(".kt-btns" + id + " .kt-button")
		if Truthy(a.Get("typography")) {
			c.AddProperty("font-family", c.RenderFontFamily(a.Get("typography"), false, none, none))
		}
		if Truthy(a.Get("fontWeight")) {
			c.AddProperty("font-weight", RenderFontWeight(a.Get("fontWeight"), true))
		}
		if Truthy(a.Get("fontStyle")) {
			addV(c, "font-style", a.Get("fontStyle"))
		}
		if Truthy(a.Get("textTransform")) {
			addV(c, "text-transform", a.Get("textTransform"))
		}
	}
	if btns.K == Arr {
		for i, key := range btns.A.Keys {
			if b := btns.A.Vals[i]; b.K == Arr {
				legacyButtonCSS(c, a, id, key, b)
			}
		}
	}
}

// opacityOr is `isset( $b[ $k ] ) && is_numeric( $b[ $k ] ) ? $b[ $k ] : 1`.
func opacityOr(b V, k string) V {
	if numeric(b.Get(k)) {
		return b.Get(k)
	}
	return I(1)
}

// numOr is `isset( $v ) && is_numeric( $v ) ? $v : $fallback` as a string.
func numOr(v V, fallback string) string {
	if numeric(v) {
		return v.String()
	}
	return fallback
}

// legacyGradient is the gradient of a legacy button's colours.
func legacyGradient(bg1 string, g V, fallback string) string {
	bg2 := RenderColor(S(fallback), opacityOr2(g.Idx("1")))
	if Truthy(g.Idx("0")) {
		bg2 = RenderColor(g.Idx("0"), opacityOr2(g.Idx("1")))
	}
	if g.Idx("4").Is("radial") {
		return "radial-gradient(at " + firstOf("center center", g.Idx("6")).String() + ", " + bg1 + " " + numOr(g.Idx("2"), "0") + "%, " + bg2 + " " + numOr(g.Idx("3"), "100") + "%)"
	}
	return "linear-gradient(" + firstOf("180", g.Idx("5")).String() + "deg, " + bg1 + " " + numOr(g.Idx("2"), "0") + "%, " + bg2 + " " + numOr(g.Idx("3"), "100") + "%)"
}

func opacityOr2(v V) V {
	if numeric(v) {
		return v
	}
	return I(1)
}

var (
	legacyShadow      = Map("hOffset", "1", "vOffset", "1", "blur", "2", "spread", "0", "color", "#000000", "opacity", 0.2)
	legacyShadowHover = Map("hOffset", "2", "vOffset", "2", "blur", "3", "spread", "0", "color", "#000000", "opacity", 0.4)
)

// shadowOn is `isset( $s ) && is_array( $s ) && isset( $s[0] ) && true === $s[0]`.
func shadowOn(s V) bool { return s.K == Arr && Same(s.Get("0"), B(true)) }

// legacyButtonCSS is the old per-button CSS of build_css() for one of btns.
func legacyButtonCSS(c *CSS, a V, id, key string, b V) {
	c.page.enqueueStyle("kb-button-deprecated-styles")
	wrap := ".kt-btns" + id + " .kt-btn-wrap-" + key
	button := ".wp-block-kadence-advancedbtn.kt-btns" + id + " .kt-btn-wrap-" + key + " .kt-button"
	hover := button + ":hover, " + button + ":focus"
	if numeric(b.Get("gap")) {
		c.SetSelector(wrap)
		c.AddProperty("margin-right", b.Get("gap").String()+"px")
		if c.page.Host.RTL() {
			c.SetSelector(".rtl " + wrap)
			c.AddProperty("margin-left", b.Get("gap").String()+"px")
			c.AddProperty("margin-right", "0px")
		}
	}
	gradient := b.Get("backgroundType").Is("gradient") || b.Get("backgroundHoverType").Is("gradient")
	c.SetSelector(button)
	fixed := a.Get("widthType").Is("fixed")
	width := b.Get("width")
	if fixed && width.K == Arr && Truthy(width.Get("0")) {
		c.AddProperty("width", width.Get("0").String()+"px")
	}
	if !b.Isset("btnSize") || b.Get("btnSize").Is("custom") {
		if numeric(b.Get("paddingLR")) {
			c.AddProperty("padding-left", b.Get("paddingLR").String()+"px")
			c.AddProperty("padding-right", b.Get("paddingLR").String()+"px")
		}
		if numeric(b.Get("paddingBT")) {
			c.AddProperty("padding-top", b.Get("paddingBT").String()+"px")
			c.AddProperty("padding-bottom", b.Get("paddingBT").String()+"px")
		}
	}
	if Truthy(b.Get("color")) {
		c.AddProperty("color", RenderColor(b.Get("color"), none))
	}
	sizeType := emptyOr(b, "sizeType", "px")
	if Truthy(b.Get("size")) {
		c.AddProperty("font-size", GetFontSize(b.Get("size"), sizeType))
	}
	switch bg := b.Get("background"); {
	case b.Get("backgroundType").Is("gradient"):
		bg1 := "rgba(255,255,255,0)"
		if b.Isset("background") && !bg.Is("transparent") {
			bg1 = RenderColor(bg, opacityOr(b, "backgroundOpacity"))
		}
		c.AddProperty("background", legacyGradient(bg1, b.Get("gradient"), "#999999"))
	case Truthy(bg) && bg.Is("transparent"):
		c.AddProperty("background", "transparent")
	case Truthy(bg):
		c.AddProperty("background", RenderColor(bg, opacityOr(b, "backgroundOpacity")))
	}
	if Truthy(b.Get("border")) {
		c.AddProperty("border-color", RenderColor(b.Get("border"), opacityOr(b, "borderOpacity")))
	}
	if Truthy(b.Get("borderStyle")) {
		addV(c, "border-style", b.Get("borderStyle"))
	} else if Truthy(b.Get("borderWidth")) {
		c.AddProperty("border-style", "solid")
	}
	if shadowOn(b.Get("boxShadow")) {
		c.AddProperty("box-shadow", c.RenderLegacyShadow(b.Get("boxShadow"), legacyShadow))
	}
	c.RenderMeasureOutput(b, "margin", "margin", MeasureArgs{Unit: "marginUnit"})
	c.SetSelector(hover)
	if Truthy(b.Get("colorHover")) {
		c.AddProperty("color", RenderColor(b.Get("colorHover"), none))
	}
	if Truthy(b.Get("borderHover")) {
		c.AddProperty("border-color", RenderColor(b.Get("borderHover"), opacityOr(b, "borderHoverOpacity")))
	}
	shadowHover := b.Get("boxShadowHover")
	insetHover := shadowOn(shadowHover) && shadowHover.Isset("7")
	if insetHover && !Same(shadowHover.Get("7"), B(true)) {
		c.AddProperty("box-shadow", c.RenderLegacyShadow(shadowHover, legacyShadowHover))
	}
	insetHover = insetHover && Same(shadowHover.Get("7"), B(true))
	c.SetSelector(button + "::before")
	if gradient {
		c.AddProperty("transition", "opacity .3s ease-in-out")
		if b.Get("backgroundHoverType").Is("gradient") {
			bg1 := RenderColor(S("#444444"), opacityOr(b, "backgroundHoverOpacity"))
			if b.Isset("backgroundHover") {
				bg1 = RenderColor(b.Get("backgroundHover"), opacityOr(b, "backgroundHoverOpacity"))
			}
			c.AddProperty("background", legacyGradient(bg1, b.Get("gradientHover"), "#999999"))
		} else if Truthy(b.Get("backgroundHover")) {
			c.AddProperty("background", RenderColor(b.Get("backgroundHover"), opacityOr(b, "backgroundHoverOpacity")))
		}
		if insetHover {
			c.AddProperty("box-shadow", c.RenderLegacyShadow(shadowHover, legacyShadowHover))
			c.AddProperty("border-radius", numOr(b.Get("borderRadius"), "3")+"px")
		}
	} else {
		c.AddProperty("display", "none")
		c.SetSelector(hover)
		if Truthy(b.Get("backgroundHover")) {
			c.AddProperty("background", RenderColor(b.Get("backgroundHover"), opacityOr(b, "backgroundHoverOpacity")))
		} else if !b.Isset("inheritStyles") || !b.Get("inheritStyles").Is("inherit") {
			c.AddProperty("background", RenderColor(S("#444444"), opacityOr(b, "backgroundHoverOpacity")))
		}
		if insetHover {
			c.AddProperty("box-shadow", c.RenderLegacyShadow(shadowHover, legacyShadowHover))
		}
	}
	size, lr, bt := b.Get("responsiveSize"), b.Get("responsivePaddingLR"), b.Get("responsivePaddingBT")
	custom := b.Get("btnSize").Is("custom")
	for i, state := range []string{"tablet", "mobile"} {
		k := sideKeys[i]
		if g := b.Get(state + "Gap"); numeric(g) {
			c.SetMediaState(state)
			c.SetSelector(wrap)
			c.AddProperty("margin-right", g.String()+"px")
			c.SetMediaState("desktop")
		}
		sized := size.K == Arr && numeric(size.Get(k))
		wide := fixed && width.K == Arr && Truthy(width.Get(sideKeys[i+1]))
		if sized || wide {
			c.SetMediaState(state)
			c.SetSelector(button)
			if sized {
				c.AddProperty("font-size", GetFontSize(size.Get(k), sizeType))
			}
			if wide {
				c.AddProperty("width", width.Get(sideKeys[i+1]).String()+"px")
			}
			c.SetMediaState("desktop")
		}
		hasLR := lr.K == Arr && numeric(lr.Get(k))
		hasBT := bt.K == Arr && numeric(bt.Get(k))
		if custom && (hasLR || hasBT) {
			c.SetMediaState(state)
			c.SetSelector(button)
			if hasLR {
				c.AddProperty("padding-left", lr.Get(k).String()+"px")
				c.AddProperty("padding-right", lr.Get(k).String()+"px")
			}
			if hasBT {
				c.AddProperty("padding-top", bt.Get(k).String()+"px")
				c.AddProperty("padding-bottom", bt.Get(k).String()+"px")
			}
			c.SetMediaState("desktop")
		}
	}
	if !Truthy(b.Get("icon")) {
		return
	}
	icon := button + " .kt-btn-svg-icon"
	iconWrap := wrap + " .kt-btn-svg-icon"
	c.SetSelector(icon)
	if Truthy(b.Get("iconColor")) {
		c.AddProperty("color", RenderColor(b.Get("iconColor"), none))
	}
	iconSize := b.Get("iconSize")
	iconType := emptyOr(b, "iconSizeType", "px")
	if numeric(iconSize.Idx("0")) {
		c.AddProperty("font-size", GetFontSize(iconSize.Idx("0"), iconType))
	}
	if Truthy(b.Get("iconColorHover")) {
		c.SetSelector(icon)
		c.AddProperty("transition", "all .3s ease-in-out")
		c.SetSelector(button + ":hover .kt-btn-svg-icon")
		c.AddProperty("color", RenderColor(b.Get("iconColorHover"), none))
	}
	iconPadding := func(p V) {
		c.SetSelector(iconWrap)
		for j, side := range []string{"top", "right", "bottom", "left"} {
			if v := p.Get(sideKeys[j]); numeric(v) {
				c.AddProperty("padding-"+side, v.String()+"px")
			}
		}
	}
	if p := b.Get("iconPadding"); p.K == Arr {
		iconPadding(p)
	}
	for i, state := range []string{"tablet", "mobile"} {
		p := b.Get("icon" + ucfirst(state) + "Padding")
		s := iconSize.Idx(sideKeys[i+1])
		if p.K != Arr && !numeric(s) {
			continue
		}
		c.SetMediaState(state)
		if numeric(s) {
			c.SetSelector(icon)
			c.AddProperty("font-size", GetFontSize(s, iconType))
		}
		if p.K == Arr {
			iconPadding(p)
		}
		c.SetMediaState("desktop")
	}
}

var buttonShadow = Map("hOffset", "0", "vOffset", "0", "blur", "14", "spread", "0", "color", "#000000", "opacity", 0.2)

// hasVisibleShadow is has_visible_shadow().
func hasVisibleShadow(item V) bool {
	if token := item.Get(shadowTokenKey); IsAlias(token) {
		return IsTokenReferenceBacked(token)
	}
	for _, axis := range []string{"hOffset", "vOffset", "blur", "spread"} {
		v := item.Get(axis)
		if v.K == Null {
			v = I(0)
		}
		if numeric(v) {
			if v.Float() != 0 {
				return true
			}
			continue
		}
		if v.K == Str && Trim(v.S) != "" {
			return true
		}
	}
	return false
}

// buttonShadowCSS is render_button_shadow().
func (c *CSS) buttonShadowCSS(shadow V) string {
	if shadow.K != Arr {
		shadow = NewArray()
	}
	s, _ := c.RenderShadow(shadow, buttonShadow)
	return s
}

// shownShadow is a shadow item `[0]` that is an array and visible, when
// the display flag is on.
func shownShadow(a V, display, name string) (V, bool) {
	item := a.Get(name).Idx("0")
	return item, Truthy(a.Get(display)) && item.K == Arr && hasVisibleShadow(item)
}

// singlebtnSized is sized_dynamic_styles(): the transparent and sticky
// header styles, which read the same attributes at every size.
func singlebtnSized(c *CSS, a V, id, size string) {
	lower := strings.ToLower(size)
	c.SetMediaState(lower)
	for _, part := range []struct{ prefix, name string }{
		{".header-" + lower + "-transparent .wp-block-kadence-advancedbtn .kb-btn" + id + ".kb-button", "Transparent"},
		{".item-is-stuck .wp-block-kadence-advancedbtn .kb-btn" + id + ".kb-button", "Sticky"},
	} {
		n := part.name
		c.SetSelector(part.prefix)
		bgType := firstOf("normal", a.Get("background"+n+"Type"))
		bgHoverType := firstOf("normal", a.Get("background"+n+"HoverType"))
		if Truthy(a.Get("color" + n)) {
			c.AddProperty("color", RenderColor(S(castString(a.Get("color"+n))), none))
		}
		if bgType.Is("normal") && Truthy(a.Get("background"+n)) {
			important := ""
			if bgHoverType.Is("gradient") {
				important = " !important"
			}
			c.AddProperty("background", RenderColor(S(castString(a.Get("background"+n))), none)+important)
		}
		if bgType.Is("gradient") && Truthy(a.Get("gradient"+n)) {
			c.AddProperty("background", a.Get("gradient"+n).String()+" !important")
		}
		c.RenderMeasureOutput(a, "border"+n+"Radius", "border-radius", MeasureArgs{Unit: "border" + n + "RadiusUnit"})
		c.RenderBorderStyles(a, "border"+n+"Style", true, BorderArgs{})
		if item, ok := shownShadow(a, "displayShadow"+n, "shadow"+n); ok {
			c.AddProperty("box-shadow", c.buttonShadowCSS(item))
		}
		c.SetSelector(part.prefix + ":hover")
		if Truthy(a.Get("color" + n + "Hover")) {
			c.AddProperty("color", RenderColor(S(castString(a.Get("color"+n+"Hover"))), none))
		}
		if !bgType.Is("gradient") && bgHoverType.Is("normal") && Truthy(a.Get("background"+n+"Hover")) {
			c.AddProperty("background", RenderColor(S(castString(a.Get("background"+n+"Hover"))), none))
		}
		c.RenderMeasureOutput(a, "border"+n+"HoverRadius", "border-radius", MeasureArgs{})
		c.RenderBorderStyles(a, "border"+n+"HoverStyle", true, BorderArgs{})
		item, ok := shownShadow(a, "displayHoverShadow"+n, "shadow"+n+"Hover")
		if ok && (bgType.Is("gradient") || bgHoverType.Is("gradient")) && Same(item.Get("inset"), B(true)) {
			c.AddProperty("box-shadow", "none")
			c.SetSelector(".kb-btn" + id + ".kb-button:hover::before")
		}
		if ok {
			c.AddProperty("box-shadow", c.buttonShadowCSS(item))
		}
	}
}

// singlebtnBridges is the properties preset_values() answers for the
// resolved preset of a singlebtn block, as the letters of themeData's
// bridges, and whether the button paints its own shape (no theme class).
func singlebtnBridges(a V) (string, bool) {
	p, _ := resolvedPreset("singlebtn", a)
	if p.Class != "" {
		return "", false
	}
	return active.bridges[p.Slug], true
}

// singlebtnCSS is Kadence_Blocks_Singlebtn_Block::build_css().
func singlebtnCSS(c *CSS, a V, id, styleID string) {
	c.SetStyleID("kb-singlebtn" + styleID)
	for _, size := range []string{"Desktop", "Tablet", "Mobile"} {
		singlebtnSized(c, a, id, size)
	}
	c.SetMediaState("desktop")
	button := ".wp-block-kadence-advancedbtn .kb-btn" + id + ".kb-button"
	if firstOf("auto", a.Get("widthType")).Is("fixed") {
		c.SetSelector(button + ", ul.menu " + button)
		c.RenderResponsiveRange(a, "width", "width", "widthUnit")
	} else {
		c.SetSelector("ul.menu " + button)
		c.AddProperty("width", "initial")
	}
	c.SetSelector(button)
	bgType := firstOf("normal", a.Get("backgroundType"))
	bgHoverType := firstOf("normal", a.Get("backgroundHoverType"))
	textType := a.Get("textBackgroundType")
	if Truthy(a.Get("color")) && (!Truthy(textType) || textType.Is("normal")) {
		c.AddProperty("color", RenderColor(a.Get("color"), none))
	} else if Truthy(textType) && textType.Is("gradient") {
		c.SetSelector(button + " .kt-btn-inner-text")
		addV(c, "background", a.Get("textGradient"))
		c.AddProperty("-webkit-background-clip", "text")
		c.AddProperty("-webkit-text-fill-color", "transparent")
		c.SetSelector(button)
	}
	if bgType.Is("normal") && Truthy(a.Get("background")) {
		important := ""
		if bgHoverType.Is("gradient") {
			important = " !important"
		}
		c.AddProperty("background", RenderColor(a.Get("background"), none)+important)
	}
	if bgType.Is("gradient") && Truthy(a.Get("gradient")) {
		c.AddProperty("background", a.Get("gradient").String()+" !important")
	}
	c.RenderTypography(a, "typography")
	c.RenderMeasureOutput(a, "borderRadius", "border-radius", MeasureArgs{Unit: "borderRadiusUnit"})
	bridges, ownShape := singlebtnBridges(a)
	bridge := func(flag, prop string) {
		if strings.Contains(bridges, flag) {
			c.AddProperty(prop, "var(--kb-btn-"+prop+")")
		}
	}
	bridge("w", "border-width")
	bridge("s", "border-style")
	bridge("c", "border-color")
	c.RenderBorderStyles(a, "borderStyle", true, BorderArgs{})
	bridge("p", "padding")
	bridge("m", "margin")
	c.RenderMeasureOutput(a, "padding", "padding", MeasureArgs{Unit: "paddingUnit"})
	c.RenderMeasureOutput(a, "margin", "margin", MeasureArgs{Unit: "marginUnit"})
	presetShadow := strings.Contains(bridges, "h")
	if presetShadow {
		c.AddProperty("box-shadow", "var(--kb-btn-shadow)")
	}
	if item, ok := shownShadow(a, "displayShadow", "shadow"); ok {
		c.AddProperty("box-shadow", c.buttonShadowCSS(item))
	} else if !presetShadow && ownShape {
		c.AddProperty("box-shadow", "none")
	}
	if Truthy(a.Get("textUnderline")) {
		c.SetSelector(button + ":not(.specificity):not(.extra-specificity)")
		addV(c, "text-decoration", a.Get("textUnderline"))
	}
	c.SetSelector(".kb-btn" + id + ".kb-button .kb-svg-icon-wrap")
	if Truthy(a.Get("iconColor")) {
		c.AddProperty("color", RenderColor(a.Get("iconColor"), none))
	}
	c.RenderMeasureOutput(a, "iconPadding", "padding", MeasureArgs{Unit: "iconPaddingUnit"})
	c.RenderResponsiveRange(a, "iconSize", "font-size", "iconSizeUnit")
	c.RenderResponsiveRange(a, "iconSize", "--kb-button-icon-size", "iconSizeUnit")
	c.SetSelector(".kb-btn" + id + ".kb-button:hover .kb-svg-icon-wrap, .kb-btn" + id + ".kb-button:focus .kb-svg-icon-wrap")
	if Truthy(a.Get("iconColorHover")) {
		c.AddProperty("color", RenderColor(a.Get("iconColorHover"), none))
	}
	hover := button + ":hover, " + button + ":focus"
	c.SetSelector(hover)
	textHoverType := a.Get("textBackgroundHoverType")
	if Truthy(a.Get("colorHover")) && (!Truthy(textHoverType) || textHoverType.Is("normal")) {
		c.AddProperty("color", RenderColor(a.Get("colorHover"), none))
	} else if Truthy(textHoverType) && textHoverType.Is("gradient") {
		c.SetSelector(button + ":hover .kt-btn-inner-text, " + button + ":focus .kt-btn-inner-text")
		addV(c, "background", a.Get("textGradientHover"))
		c.AddProperty("-webkit-background-clip", "text")
		c.AddProperty("-webkit-text-fill-color", "transparent")
		c.SetSelector(hover)
	}
	if !bgType.Is("gradient") && bgHoverType.Is("normal") && Truthy(a.Get("backgroundHover")) {
		c.AddProperty("background", RenderColor(a.Get("backgroundHover"), none))
	}
	c.RenderMeasureOutput(a, "borderHoverRadius", "border-radius", MeasureArgs{})
	c.RenderBorderStyles(a, "borderHoverStyle", true, BorderArgs{})
	item, ok := shownShadow(a, "displayHoverShadow", "shadowHover")
	if ok && (bgType.Is("gradient") || bgHoverType.Is("gradient")) && Same(item.Get("inset"), B(true)) {
		c.AddProperty("box-shadow", "none")
		c.SetSelector(".kb-btn" + id + ".kb-button:hover::before")
	}
	if ok {
		c.AddProperty("box-shadow", c.buttonShadowCSS(item))
	} else if ownShape {
		c.AddProperty("box-shadow", "var(--kb-btn-shadow-hover, none)")
	}
	if bgType.Is("gradient") && bgHoverType.Is("normal") && Truthy(a.Get("backgroundHover")) {
		c.SetSelector(".kb-btn" + id + ".kb-button::before")
		c.AddProperty("background", RenderColor(a.Get("backgroundHover"), none))
		c.AddProperty("transition", "opacity .3s ease-in-out")
	}
	if bgHoverType.Is("gradient") && Truthy(a.Get("gradientHover")) {
		c.SetSelector(".kb-btn" + id + ".kb-button::before")
		addV(c, "background", a.Get("gradientHover"))
		c.AddProperty("transition", "opacity .3s ease-in-out")
	}
	inner := ".kb-btn" + id + ".kb-button .kt-btn-inner-text"
	iconWrap := ".kb-btn" + id + ".kb-button .kb-svg-icon-wrap"
	onlyIcon, onlyText := a.Get("onlyIcon"), a.Get("onlyText")
	set := func(v V) bool { return v.K != Null && !Same(v, S("")) }
	if v := onlyIcon.Idx("0"); set(v) && Truthy(v) {
		c.SetSelector(inner)
		c.AddProperty("display", "none")
	}
	if v := onlyIcon.Idx("1"); set(v) {
		c.SetMediaState("tablet")
		c.SetSelector(inner)
		if Truthy(v) {
			c.AddProperty("display", "none")
		} else {
			c.AddProperty("display", "block")
		}
	}
	if v := onlyText.Idx("0"); set(v) {
		c.SetMediaState("tablet")
		c.SetSelector(iconWrap)
		if Truthy(v) {
			c.AddProperty("display", "none")
		}
	}
	if v := onlyIcon.Idx("2"); set(v) {
		c.SetMediaState("mobile")
		c.SetSelector(inner)
		if Truthy(v) {
			c.AddProperty("display", "none")
		}
	}
	if v := onlyText.Idx("1"); set(v) {
		c.SetMediaState("mobile")
		c.SetSelector(iconWrap)
		if Truthy(v) {
			c.AddProperty("display", "none")
		} else {
			c.AddProperty("display", "block")
		}
	}
	c.SetMediaState("desktop")
}

// legacyClasses is the singlebtn block's LEGACY_CLASSES.
var legacyClasses = map[string]string{
	"inherit":           "kb-btn-global-inherit wp-block-button__link",
	"inherit-secondary": "kb-btn-global-inherit button-style-secondary wp-block-button__link",
	"outline":           "kb-btn-global-outline",
}

// singlebtnScripts is the singlebtn block's render_scripts(): the video
// lightbox. wp_localize_script()'s kadence_video_pop (the plyr URLs) is not
// ported.
func singlebtnScripts(p *Page, a V) {
	if a.Get("target").Is("video") {
		p.enqueueStyle("kadence-glightbox")
		p.EnqueueScript("kadence-blocks-glight-video-init")
		l10n := NewArray()
		l10n.Set("plyr_js", S(p.Host.URL("includes/assets/js/plyr.min.js")))
		l10n.Set("plyr_css", S(p.Host.URL("includes/assets/css/plyr.min.css")))
		p.Host.Localize("kadence-blocks-glight-video-init", "kadence_video_pop", l10n)
	}
}

// singlebtnHTML is Kadence_Blocks_Singlebtn_Block::build_html().
func singlebtnHTML(p *Page, a V, id, content string) string {
	if Truthy(a.Get("tooltip")) {
		p.EnqueueScript("kadence-blocks-tippy")
	}
	legacy := castString(a.Get("inheritStyles"))
	resolved, _ := resolvedPreset("singlebtn", a)
	classes := []string{"kb-button", "kt-button", "button", "kb-btn" + id}
	classes = append(classes, "kt-btn-size-"+firstOf("standard", a.Get("sizePreset")).String())
	classes = append(classes, "kt-btn-width-type-"+firstOf("auto", a.Get("widthType")).String())
	if resolved.Class != "" {
		classes = append(classes, resolved.Class)
		if storedPreset("singlebtn", a) == "theme-secondary" {
			classes = append(classes, "button-style-secondary")
		}
	} else if c, ok := legacyClasses[legacy]; ok {
		classes = append(classes, c)
	} else {
		classes = append(classes, "kb-btn-global-fill")
	}
	text, icon := Truthy(a.Get("text")), Truthy(a.Get("icon"))
	classes = append(classes, map[bool]string{true: "kt-btn-has-text-true", false: "kt-btn-has-text-false"}[text])
	classes = append(classes, map[bool]string{true: "kt-btn-has-svg-true", false: "kt-btn-has-svg-false"}[icon])
	if Truthy(a.Get("iconReveal")) && icon {
		classes = append(classes, "icon-reveal")
	}
	if a.Get("target").Is("video") {
		classes = append(classes, "ktblocksvideopop")
	}
	var kept []string
	seen := map[string]bool{}
	for _, c := range strings.Split(strings.Join(classes, " "), " ") {
		if Truthy(S(c)) && !seen[c] {
			seen[c] = true
			kept = append(kept, c)
		}
	}
	args := [][2]V{{S("class"), S(strings.Join(kept, " "))}}
	if Truthy(a.Get("anchor")) {
		argSet(&args, "id", S(castString(a.Get("anchor"))))
	}
	if Truthy(a.Get("label")) {
		argSet(&args, "aria-label", S(castString(a.Get("label"))))
	}
	link := a.Get("link")
	blank := false
	if Truthy(link) {
		argSet(&args, "href", S(EscURL(p.Host.Shortcodes(castString(link)))))
		rel := ""
		if Truthy(a.Get("download")) {
			argSet(&args, "download", S(""))
		}
		if a.Get("target").Is("_blank") {
			argSet(&args, "target", S("_blank"))
			blank = true
			rel = "noreferrer noopener"
		}
		if Truthy(a.Get("noFollow")) {
			rel += " nofollow"
		}
		if Truthy(a.Get("sponsored")) {
			rel += " sponsored"
		}
		if Truthy(S(rel)) {
			argSet(&args, "rel", S(rel))
		}
	}
	if Truthy(a.Get("isSubmit")) {
		argSet(&args, "type", S("submit"))
	}
	if Truthy(a.Get("tooltip")) {
		argSet(&args, "data-kb-tooltip-content", S(EscAttr(castString(a.Get("tooltip")))))
		if Truthy(a.Get("tooltipPlacement")) {
			argSet(&args, "data-tooltip-placement", S(EscAttr(castString(a.Get("tooltipPlacement")))))
		}
	}
	if Truthy(a.Get("buttonRole")) {
		argSet(&args, "role", S("button"))
	}
	if Truthy(link) && p.filterBool("kadence_blocks_button_auto_apply_role", true) && link.Is("#") && !blank {
		argSet(&args, "role", S("button"))
	}
	wrapper := wrapperAttributes("singlebtn", a, true, args)
	inner := ""
	if text {
		inner = `<span class="kt-btn-inner-text">` + a.Get("text").String() + "</span>"
	}
	svg := ""
	if icon {
		name := castString(a.Get("icon"))
		fill, stroke := "currentColor", ""
		if substr(name, 0, 2) == "fe" {
			fill, stroke = "none", "2"
		}
		title := firstOf("", a.Get("iconTitle")).String()
		svg = p.RenderSVG(a.Get("icon").String(), fill, stroke, title, title == "")
	}
	left, right := "", ""
	if Truthy(S(svg)) {
		span := `<span class="kb-svg-icon-wrap kb-svg-icon-` + EscAttr(castString(a.Get("icon"))) + " kt-btn-icon-side-"
		switch side := a.Get("iconSide"); {
		case side.Is("left"):
			left = span + `left">` + svg + "</span>"
		case side.Is("right"):
			right = span + `right">` + svg + "</span>"
		}
	}
	tag := "span"
	if Truthy(link) {
		tag = "a"
	}
	if lock := a.Get("lock"); lock.K == Arr && Truthy(lock) && Truthy(lock.Get("remove")) && Truthy(lock.Get("move")) && !Truthy(link) {
		tag = "button"
	}
	content = "<" + tag + " " + wrapper + ">" + left + inner + right + "</" + tag + ">"
	var aos [][2]string
	aosArgs(a, &aos)
	if len(aos) > 0 {
		aos = append(aos, [2]string{"class", "kb-blocks-button-aos kb-btn-width-type-" + firstOf("auto", a.Get("widthType")).String()})
		content = "<div " + attrString(aos) + ">" + content + "</div>"
	}
	return content
}
