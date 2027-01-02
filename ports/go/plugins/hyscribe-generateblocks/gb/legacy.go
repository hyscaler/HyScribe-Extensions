// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"strconv"
	"strings"
)

// LegacyCSS is get_css_data() of a legacy block by its short name.
func (e *Env) LegacyCSS(name string, attrs V) Sheets {
	switch name {
	case "container":
		return e.containerCSS(attrs)
	case "grid":
		return e.gridCSS(attrs)
	case "button-container":
		return e.buttonContainerCSS(attrs)
	case "button":
		return e.buttonCSS(attrs)
	case "headline":
		return e.headlineCSS(attrs)
	}
	return e.imageCSS(attrs)
}

// selector is generateblocks_get_css_selector() with
// generateblocks_set_block_css_selectors().
func (e *Env) selector(name string, attrs V) string {
	id := attrs.Get("uniqueId").String()
	sel := ""
	switch name {
	case "button":
		sel = ".gb-button-" + id
	case "headline":
		sel = ".gb-headline-" + id
	case "container":
		sel = ".gb-container-" + id
	}
	version := blockVersion(attrs)
	switch name {
	case "button":
		s := ParseArgs(attrs, e.Defaults().Get("button"))
		if lt(version, 3) {
			if !(attrs.Isset("hasUrl") && !Truthy(attrs.Get("hasUrl"))) {
				sel = "a" + sel
			}
		} else {
			link := (Truthy(s.Get("hasUrl")) || Truthy(s.Get("dynamicLinkType"))) && s.Get("buttonType").Is("link")
			if link {
				sel = "a" + sel
			}
			if s.Get("buttonType").Is("button") {
				sel = "button" + sel
			}
		}
		if Truthy(s.Get("hasButtonContainer")) || lt(version, 3) {
			sel = ".gb-button-wrapper " + sel
		} else if s.Isset("isPagination") && Truthy(s.Get("isPagination")) {
			sel = ".gb-query-loop-pagination " + sel
		}
	case "headline":
		s := ParseArgs(attrs, e.Defaults().Get("headline"))
		if Truthy(e.Host.Apply("generateblocks_headline_selector_tagname", B(true), attrs)) {
			sel = s.Get("element").String() + sel
		}
	}
	return e.Host.Apply("generateblocks_block_css_selector", S(sel), S(name), attrs).String()
}

// visited is generateblocks_use_visited_selector().
func (e *Env) visited(name string, attrs V) bool {
	version := blockVersion(attrs)
	use := (name == "button" || name == "container") && lt(version, 3) || name == "headline" && lt(version, 2)
	return Truthy(e.Host.Apply("generateblocks_use_visited_selector", B(use), S(name), attrs))
}

func (e *Env) oneTime(block string) { e.once[block] = true }

func (e *Env) bgImageURL(s V) V {
	url := S("")
	if s.Get("bgImage").Isset("id") {
		url = s.At("bgImage", "image", "url")
		if src := e.imageSrc(s.At("bgImage", "id"), s.Get("bgImageSize")); src != nil {
			url = S(src[0])
		}
	} else if s.Get("bgImage").Get("image").Isset("url") {
		url = s.At("bgImage", "image", "url")
	}
	return e.Host.Apply("generateblocks_background_image_url", url, s)
}

// hasBgImage is generateblocks_has_background_image().
func hasBgImage(s V) bool {
	return Truthy(s.Get("bgImage")) || Truthy(s.Get("useDynamicData")) && !s.Get("dynamicContentType").Is("")
}

// bgCSS is generateblocks_get_background_image_css().
func (e *Env) bgCSS(kind string, s V) string {
	gradient := ""
	if Truthy(s.Get("gradient")) {
		one, two := "", ""
		if Truthy(s.Get("gradientColorOne")) && !s.Get("gradientColorStopOne").Is("") {
			one = " " + s.Get("gradientColorStopOne").String() + "%"
		}
		if Truthy(s.Get("gradientColorTwo")) && !s.Get("gradientColorStopTwo").Is("") {
			two = " " + s.Get("gradientColorStopTwo").String() + "%"
		}
		gradient = "linear-gradient(" + s.Get("gradientDirection").String() + "deg, " +
			hex2rgba(s.Get("gradientColorOne"), s.Get("gradientColorOneOpacity")).String() + one + ", " +
			hex2rgba(s.Get("gradientColorTwo"), s.Get("gradientColorTwoOpacity")).String() + two + ")"
	}
	if kind == "gradient" {
		return gradient
	}
	if !hasBgImage(s) {
		return ""
	}
	url := e.escURL(e.bgImageURL(s).String())
	opts := s.Get("bgOptions")
	if opts.Get("selector").Is("element") && (Truthy(s.Get("backgroundColor")) || Truthy(s.Get("gradient"))) &&
		opts.Isset("overlay") && Truthy(opts.Get("overlay")) {
		if Truthy(s.Get("gradient")) {
			return gradient + ", url(" + url + ")"
		}
		c := hex2rgba(s.Get("backgroundColor"), s.Get("backgroundColorOpacity")).String()
		return "linear-gradient(0deg, " + c + ", " + c + "), url(" + url + ")"
	}
	if Truthy(s.Get("bgImageInline")) && !opts.Get("selector").Is("element") {
		return "var(--background-image)"
	}
	return "url(" + url + ")"
}

func (e *Env) containerCSS(attrs V) Sheets {
	sh := newSheets()
	css, tablet, tabletOnly, mobile := sh.Main, sh.Tablet, sh.TabletOnly, sh.Mobile
	defaults := e.Defaults()
	s := ParseArgs(attrs, defaults.Get("container"))
	id := attrs.Get("uniqueId").String()
	version := blockVersion(s)
	if lt(version, 2) {
		s = e.legacySettings("container", s, attrs)
	}
	s = mapDeprecated(s)
	sel := e.selector("container", attrs)
	visited := e.visited("container", attrs)
	s.Set("useInnerContainer", B(lt(version, 3) || Truthy(s.Get("useInnerContainer"))))
	inner := Truthy(s.Get("useInnerContainer"))
	if !s.Get("bgOptions").Isset("selector") {
		set2(s, "bgOptions", "selector", S("element"))
	}
	width := s.Get("containerWidth")
	if s.Isset("useGlobalStyle") && Truthy(s.Get("useGlobalStyle")) && width.String() == defaults.At("container", "containerWidth").String() {
		width = S("")
	}
	bgImage := e.bgCSS("image", s)
	gradient := e.bgCSS("gradient", s)
	hasBg := hasBgImage(s)
	e.oneTime("container")
	g := s.Get
	opts := g("bgOptions")
	pseudo := opts.Get("selector").Is("pseudo-element")
	element := opts.Get("selector").Is("element")
	isGrid := Truthy(g("isGrid"))

	css.Select(sel)
	sizingCSS(css, s, "")
	layoutCSS(css, s, "")
	flexChildCSS(css, s, "")
	typographyCSS(css, s, "")
	spacingCSS(css, s, "")
	borderCSS(css, s, "")
	css.Add("background-color", hex2rgba(g("backgroundColor"), g("backgroundColorOpacity")))
	css.Add("color", g("textColor"))
	if hasBg && element && bgImage != "" {
		if !Truthy(g("bgImageInline")) {
			css.Add("background-image", S(bgImage))
		}
		css.Add("background-repeat", opts.Get("repeat"))
		css.Add("background-position", opts.Get("position"))
		css.Add("background-size", opts.Get("size"))
		css.Add("background-attachment", opts.Get("attachment"))
	} else if Truthy(g("gradient")) && g("gradientSelector").Is("element") {
		css.Add("background-image", S(gradient))
	}
	gradientPseudo := Truthy(g("gradient")) && g("gradientSelector").Is("pseudo-element")
	if inner {
		if hasBg && pseudo || Truthy(g("zindex")) || gradientPseudo {
			css.Add("position", S("relative"))
		}
		if hasBg && pseudo || gradientPseudo {
			css.Add("overflow", S("hidden"))
		}
	}
	if lt(version, 3) {
		css.AddUnit("min-height", g("minHeight"), g("minHeightUnit"))
	}
	minHeightFlex, minHeightInnerWidth := false, false
	if inner {
		if Truthy(g("zindex")) {
			css.Add("z-index", g("zindex"))
		}
		if g("outerContainer").Is("contained") && !isGrid && !Empty(width) {
			css.AddUnit("max-width", absint(width), S("px"))
			css.Add("margin-left", S("auto"))
			css.Add("margin-right", S("auto"))
		}
		minHeight := g("minHeight")
		if !lt(version, 3) {
			minHeight = arrVal("minHeight", g("sizing"))
		}
		if Truthy(minHeight) && Truthy(g("verticalAlignment")) && !isGrid {
			css.Add("display", S("flex"))
			css.Add("flex-direction", S("row"))
			css.Add("align-items", g("verticalAlignment"))
			minHeightFlex = true
		}
	}
	innerZ := g("innerZindex")
	radius := func(device string) V {
		return list4(arrVal("borderTopLeftRadius"+device, g("borders")), arrVal("borderTopRightRadius"+device, g("borders")),
			arrVal("borderBottomRightRadius"+device, g("borders")), arrVal("borderBottomLeftRadius"+device, g("borders")))
	}
	css.Select(sel + ":before")
	if hasBg && pseudo {
		css.Add("content", S(`""`))
		css.Add("background-image", S(bgImage))
		css.Add("background-repeat", opts.Get("repeat"))
		css.Add("background-position", opts.Get("position"))
		css.Add("background-size", opts.Get("size"))
		css.Add("background-attachment", opts.Get("attachment"))
		css.Add("z-index", S("0"))
		css.Add("position", S("absolute"))
		css.Add("top", S("0"))
		css.Add("right", S("0"))
		css.Add("bottom", S("0"))
		css.Add("left", S("0"))
		css.Add("transition", S("inherit"))
		css.Add("border-radius", radius(""))
		css.Add("pointer-events", S("none"))
		if o := opts.Get("opacity"); o.K != Null && !(o.K == Int && o.I == 1) {
			css.Add("opacity", o)
		}
		if lt(version, 2) && !Truthy(innerZ) {
			innerZ = I(1)
		}
	}
	if gradientPseudo {
		css.Select(sel + ":after")
		css.Add("content", S(`""`))
		css.Add("background-image", S(gradient))
		css.Add("z-index", S("0"))
		css.Add("position", S("absolute"))
		css.Add("top", S("0"))
		css.Add("right", S("0"))
		css.Add("bottom", S("0"))
		css.Add("left", S("0"))
		css.Add("pointer-events", S("none"))
		if lt(version, 2) && !Truthy(innerZ) {
			innerZ = I(1)
		}
	}
	padding := func(device string) V {
		if lt(version, 4) {
			return list4(g("paddingTop"+device), g("paddingRight"+device), g("paddingBottom"+device), g("paddingLeft"+device))
		}
		return sides("padding", trbl, device, g("spacing"))
	}
	paddingUnit := func() V {
		if lt(version, 4) {
			return g("paddingUnit")
		}
		return none
	}
	if inner {
		css.Select(sel + " > .gb-inside-container")
		css.AddUnit("padding", padding(""), paddingUnit())
		if g("innerContainer").Is("contained") && !isGrid && !Empty(width) {
			css.AddUnit("max-width", absint(width), S("px"))
			css.Add("margin-left", S("auto"))
			css.Add("margin-right", S("auto"))
		}
		if minHeightFlex {
			css.Add("width", S("100%"))
			minHeightInnerWidth = true
		}
		if Truthy(innerZ) || innerZ.K == Int && innerZ.I == 0 {
			css.Add("z-index", innerZ)
			css.Add("position", S("relative"))
		}
	}
	css.Select(sel + ":hover")
	borderColorCSS(css, s, "Hover")
	css.Select(sel + ".gb-block-is-current, " + sel + ".gb-block-is-current:hover, " + sel + ".gb-block-is-current:active, " + sel + ".gb-block-is-current:focus")
	borderColorCSS(css, s, "Current")
	vis := ""
	if visited {
		vis = ", " + sel + " a:visited"
	}
	css.Select(sel + " a" + vis)
	css.Add("color", g("linkColor"))
	css.Select(sel + " a:hover")
	css.Add("color", g("linkColorHover"))
	column := ".gb-grid-wrapper > .gb-grid-column-" + id
	if isGrid {
		css.Select(column)
		if lt(version, 3) {
			css.AddUnit("width", g("width"), S("%"))
		} else {
			css.Add("width", arrVal("width", g("sizing")))
		}
		css.Add("flex-grow", g("flexGrow"))
		css.Add("flex-shrink", g("flexShrink"))
		if g("flexBasis").IsNumeric() && lt(version, 3) {
			css.AddUnit("flex-basis", g("flexBasis"), g("flexBasisUnit"))
		} else {
			css.Add("flex-basis", g("flexBasis"))
		}
		css.Add("order", g("order"))
	}
	if Truthy(g("removeVerticalGap")) {
		sh.Desktop.Select(".gb-grid-wrapper > div.gb-grid-column-" + id)
		sh.Desktop.Add("padding-bottom", S("0"))
	}
	if inner {
		css.Select(column + " > .gb-container")
		css.Add("justify-content", g("verticalAlignment"))
		css.Add("display", S("flex"))
		css.Add("flex-direction", S("column"))
		css.Add("height", S("100%"))
	}
	shapes := g("shapeDividers")
	shapeDefaults := none
	if !Empty(shapes) {
		shapeDefaults = e.shapeDefaults()
		css.Select(sel)
		if inner {
			css.Add("position", S("relative"))
		}
		for i, opt := range shapeList(shapes) {
			n := strconv.Itoa(i + 1)
			o := ParseArgs(asArray(opt), shapeDefaults)
			var transforms []string
			if o.Get("location").Is("top") {
				transforms = append(transforms, "scaleY(-1)")
			}
			if Truthy(o.Get("flipHorizontally")) {
				transforms = append(transforms, "scaleX(-1)")
			}
			css.Select(sel + " > .gb-shapes .gb-shape-" + n)
			css.Add("color", hex2rgba(o.Get("color"), o.Get("colorOpacity")))
			css.Add("z-index", o.Get("zindex"))
			css.Add("position", S("absolute"))
			css.Add("overflow", S("hidden"))
			css.Add("pointer-events", S("none"))
			css.Add("line-height", S("0"))
			edge := o.Get("location").Is("top") || o.Get("location").Is("bottom")
			if edge {
				css.Add("left", S("0"))
				css.Add("right", S("0"))
			}
			if o.Get("location").Is("bottom") {
				css.Add("bottom", S("-1px"))
			}
			if o.Get("location").Is("top") {
				css.Add("top", S("-1px"))
			}
			if len(transforms) > 0 {
				css.Add("transform", S(strings.Join(transforms, " ")))
			}
			w := o.Get("width").String() + "%"
			if o.Get("width").Int() == 100 {
				w = "calc(" + w + " + 1.3px)"
			}
			css.Select(sel + " > .gb-shapes .gb-shape-" + n + " svg")
			css.AddUnit("height", o.Get("height"), S("px"))
			css.Add("width", S(w))
			css.Add("fill", S("currentColor"))
			if edge {
				css.Add("position", S("relative"))
				css.Add("left", S("50%"))
				css.Add("transform", S("translateX(-50%)"))
				css.Add("min-width", S("100%"))
			}
		}
	}
	boxSizing := false
	for _, d := range []struct {
		name string
		c    *DynCSS
	}{{"Tablet", tablet}, {"Mobile", mobile}} {
		c, dev := d.c, d.name
		c.Select(sel)
		sizingCSS(c, s, dev)
		layoutCSS(c, s, dev)
		flexChildCSS(c, s, dev)
		typographyCSS(c, s, dev)
		spacingCSS(c, s, dev)
		borderCSS(c, s, dev)
		if lt(version, 3) {
			c.AddUnit("min-height", g("minHeight"+dev), g("minHeightUnit"+dev))
		}
		align := g("verticalAlignment" + dev)
		if inner {
			minH := g("minHeight" + dev)
			if !lt(version, 3) {
				minH = arrVal("minHeight"+dev, g("sizing"))
			}
			if !isGrid {
				if !minHeightFlex && Truthy(minH) && !align.Is("inherit") {
					c.Add("display", S("flex"))
					c.Add("flex-direction", S("row"))
					minHeightFlex = true
				}
				if minHeightFlex && !align.Is("inherit") {
					c.Add("align-items", align)
				}
			}
			c.Select(sel + " > .gb-inside-container")
			c.AddUnit("padding", padding(dev), paddingUnit())
			if !isGrid {
				if !minHeightInnerWidth && Truthy(minH) && !align.Is("inherit") {
					c.Add("width", S("100%"))
					if dev == "Tablet" {
						minHeightInnerWidth = true
					}
				} else if minHeightInnerWidth && (dev == "Tablet" || !boxSizing) {
					if g("innerContainer").Is("contained") {
						c.Add("box-sizing", S("border-box"))
						if dev == "Tablet" {
							boxSizing = true
						}
					}
				}
			}
		}
		c.Select(column)
		if lt(version, 3) {
			auto := Truthy(g("autoWidth" + dev))
			if !auto {
				c.AddUnit("width", g("width"+dev), S("%"))
			}
			if auto {
				c.Add("width", S("auto"))
			}
		} else {
			c.Add("width", arrVal("width"+dev, g("sizing")))
		}
		c.Add("flex-grow", g("flexGrow"+dev))
		c.Add("flex-shrink", g("flexShrink"+dev))
		if g("flexBasis" + dev).IsNumeric() {
			c.AddUnit("flex-basis", g("flexBasis"+dev), g("flexBasisUnit"))
		} else {
			c.Add("flex-basis", g("flexBasis"+dev))
		}
		if isGrid {
			c.Add("order", g("order"+dev))
		}
		if Truthy(g("removeVerticalGap" + dev)) {
			gap := tabletOnly
			if dev == "Mobile" {
				gap = mobile
			}
			gap.Select(".gb-grid-wrapper > div.gb-grid-column-" + id)
			gap.Add("padding-bottom", S("0"))
		}
		if inner {
			c.Select(column + " > .gb-container")
			if !align.Is("inherit") {
				c.Add("justify-content", align)
			}
		}
		if hasBg && pseudo {
			c.Select(sel + ":before")
			c.Add("border-radius", radius(dev))
		}
		if !Empty(shapes) {
			for i, opt := range shapeList(shapes) {
				o := ParseArgs(asArray(opt), shapeDefaults)
				c.Select(sel + " > .gb-shapes .gb-shape-" + strconv.Itoa(i+1) + " svg")
				c.AddUnit("height", o.Get("height"+dev), S("px"))
				c.AddUnit("width", o.Get("width"+dev), S("%"))
			}
		}
	}
	if hasBg && opts.Get("attachment").Is("fixed") {
		if element {
			mobile.Select(sel)
		}
		if pseudo {
			mobile.Select(sel + ":before")
		}
		mobile.Add("background-attachment", S("initial"))
	}
	e.storeID("container", id)
	return sh
}

func shapeList(v V) []V { return v.Values() }

func asArray(v V) V {
	if v.K == Arr {
		return v
	}
	return NewArray()
}

func (e *Env) gridCSS(attrs V) Sheets {
	sh := newSheets()
	defaults := e.Defaults()
	s := ParseArgs(attrs, defaults.Get("gridContainer"))
	id := attrs.Get("uniqueId").String()
	version := blockVersion(s)
	if lt(version, 2) {
		s = e.legacySettings("grid", s, attrs)
	}
	dir := "left"
	if e.RTL {
		dir = "right"
	}
	g := s.Get
	if lt(version, 2) && s.Isset("useGlobalStyle") && Truthy(g("useGlobalStyle")) && s.Isset("globalStyleId") && Truthy(g("globalStyleId")) &&
		g("horizontalGap").String() == defaults.At("gridContainer", "horizontalGap").String() {
		s.Set("horizontalGap", S(""))
	}
	e.oneTime("grid")
	legacyGap := lt(version, 3) || Truthy(g("useLegacyRowGap"))
	rowGap := gt(version, 2) && !Truthy(g("useLegacyRowGap"))
	wrapper := ".gb-grid-wrapper-" + id
	css := sh.Main
	css.Select(wrapper)
	css.Add("display", S("flex"))
	css.Add("flex-wrap", S("wrap"))
	css.Add("align-items", g("verticalAlignment"))
	css.Add("justify-content", g("horizontalAlignment"))
	if rowGap {
		css.AddUnit("row-gap", g("verticalGap"), S("px"))
	}
	if Truthy(g("horizontalGap")) {
		css.Add("margin-"+dir, S("-"+g("horizontalGap").String()+"px"))
	}
	css.Select(wrapper + " > .gb-grid-column")
	css.Add("box-sizing", S("border-box"))
	css.AddUnit("padding-"+dir, g("horizontalGap"), S("px"))
	if legacyGap {
		css.AddUnit("padding-bottom", g("verticalGap"), S("px"))
	}
	for _, d := range []struct {
		name string
		c    *DynCSS
	}{{"Tablet", sh.Tablet}, {"Mobile", sh.Mobile}} {
		c, dev := d.c, d.name
		c.Select(wrapper)
		if rowGap {
			c.AddUnit("row-gap", g("verticalGap"+dev), S("px"))
		}
		if !g("verticalAlignment" + dev).Is("inherit") {
			c.Add("align-items", g("verticalAlignment"+dev))
		}
		if !g("horizontalAlignment" + dev).Is("inherit") {
			c.Add("justify-content", g("horizontalAlignment"+dev))
		}
		gap := g("horizontalGap" + dev)
		if Truthy(gap) {
			c.Add("margin-"+dir, S("-"+gap.String()+"px"))
		} else if gap.K == Int && gap.I == 0 {
			c.Add("margin-"+dir, gap)
		}
		c.Select(wrapper + " > .gb-grid-column")
		c.AddUnit("padding-"+dir, gap, S("px"))
		if legacyGap {
			c.AddUnit("padding-bottom", g("verticalGap"+dev), S("px"))
		}
	}
	e.storeID("grid", id)
	return sh
}

func (e *Env) buttonContainerCSS(attrs V) Sheets {
	sh := newSheets()
	s := ParseArgs(attrs, e.Defaults().Get("buttonContainer"))
	id := attrs.Get("uniqueId").String()
	version := blockVersion(s)
	css := sh.Main
	if !e.once["button-container"] {
		css.Select(".gb-button-wrapper")
		css.Add("display", S("flex"))
		css.Add("flex-wrap", S("wrap"))
		css.Add("align-items", S("flex-start"))
		css.Add("justify-content", S("flex-start"))
		css.Add("clear", S("both"))
		e.oneTime("button-container")
	}
	s = mapDeprecated(s)
	g := s.Get
	wrapper := ".gb-button-wrapper-" + id
	css.Select(wrapper)
	css.Add("justify-content", flexAlign(g("alignment")))
	spacingCSS(css, s, "")
	desktop, tabletOnly := sh.Desktop, sh.TabletOnly
	if lt(version, 2) {
		desktop, tabletOnly = css, sh.Tablet
	}
	for _, d := range []struct {
		name  string
		main  *DynCSS
		stack *DynCSS
	}{{"", nil, desktop}, {"Tablet", sh.Tablet, tabletOnly}, {"Mobile", sh.Mobile, sh.Mobile}} {
		dev := d.name
		if d.main != nil {
			d.main.Select(wrapper)
			d.main.Add("justify-content", flexAlign(g("alignment"+dev)))
			spacingCSS(d.main, s, dev)
		}
		stack, fill := Truthy(g("stack"+dev)), Truthy(g("fillHorizontalSpace"+dev))
		if stack {
			if dev != "Mobile" {
				d.stack.Select(wrapper)
			}
			d.stack.Add("flex-direction", S("column"))
			d.stack.Add("align-items", flexAlign(g("alignment"+dev)))
		}
		if fill {
			d.stack.Select(wrapper + " > .gb-button")
			d.stack.Add("flex", S("1"))
		}
		if stack && fill {
			d.stack.Add("width", S("100%"))
			d.stack.Add("box-sizing", S("border-box"))
		}
	}
	e.storeID("button-container", id)
	return sh
}

func (e *Env) buttonCSS(attrs V) Sheets {
	sh := newSheets()
	s := ParseArgs(attrs, e.Defaults().Get("button"))
	id := attrs.Get("uniqueId").String()
	version := blockVersion(s)
	if lt(version, 2) {
		s = e.legacySettings("button", s, attrs)
	}
	s = mapDeprecated(s)
	sel := e.selector("button", attrs)
	visited := e.visited("button", attrs)
	g := s.Get
	global := s.Isset("useGlobalStyle") && Truthy(g("useGlobalStyle"))
	if Truthy(g("icon")) {
		s.Set("hasIcon", B(true))
	}
	stopOne, stopTwo := "", ""
	if Truthy(g("gradient")) {
		if Truthy(g("gradientColorOne")) && !g("gradientColorStopOne").Is("") {
			stopOne = " " + g("gradientColorStopOne").String() + "%"
		}
		if Truthy(g("gradientColorTwo")) && !g("gradientColorStopTwo").Is("") {
			stopTwo = " " + g("gradientColorStopTwo").String() + "%"
		}
	}
	e.oneTime("button")
	css := sh.Main
	vis := ""
	if visited {
		vis = ", " + sel + ":visited"
	}
	css.Select(sel + vis)
	layoutCSS(css, s, "")
	sizingCSS(css, s, "")
	flexChildCSS(css, s, "")
	typographyCSS(css, s, "")
	spacingCSS(css, s, "")
	borderCSS(css, s, "")
	css.Add("background-color", hex2rgba(g("backgroundColor"), g("backgroundColorOpacity")))
	css.Add("color", g("textColor"))
	css.Add("text-decoration", S("none"))
	if Truthy(g("gradient")) {
		css.Add("background-image", S("linear-gradient("+g("gradientDirection").String()+"deg, "+
			hex2rgba(g("gradientColorOne"), g("gradientColorOneOpacity")).String()+stopOne+", "+
			hex2rgba(g("gradientColorTwo"), g("gradientColorTwoOpacity")).String()+stopTwo+")"))
	}
	if lt(version, 3) && !global {
		css.Add("display", S("inline-flex"))
		css.Add("align-items", S("center"))
		css.Add("justify-content", S("center"))
		css.Add("text-align", S("center"))
	}
	css.Select(sel + ":hover, " + sel + ":active, " + sel + ":focus")
	borderColorCSS(css, s, "Hover")
	css.Add("background-color", hex2rgba(g("backgroundColorHover"), g("backgroundColorHoverOpacity")))
	css.Add("color", g("textColorHover"))
	vis = ""
	if visited {
		vis = ", " + sel + ".gb-block-is-current:visited"
	}
	css.Select(sel + ".gb-block-is-current, " + sel + ".gb-block-is-current:hover, " + sel + ".gb-block-is-current:active, " + sel + ".gb-block-is-current:focus" + vis)
	borderColorCSS(css, s, "Current")
	css.Add("background-color", g("backgroundColorCurrent"))
	css.Add("color", g("textColorCurrent"))
	hasIcon := Truthy(g("hasIcon"))
	iconPadding := func(dev string) (V, V) {
		if lt(version, 4) {
			return list4(g("iconPaddingTop"+dev), g("iconPaddingRight"+dev), g("iconPaddingBottom"+dev), g("iconPaddingLeft"+dev)), g("iconPaddingUnit")
		}
		return sides("padding", trbl, dev, g("iconStyles")), none
	}
	if hasIcon {
		css.Select(sel + " .gb-icon")
		if lt(version, 4) {
			css.AddUnit("font-size", g("iconSize"), g("iconSizeUnit"))
		}
		css.Add("line-height", S("0"))
		if !Truthy(g("removeText")) {
			p, u := iconPadding("")
			css.AddUnit("padding", p, u)
		}
		if lt(version, 3) {
			css.Add("align-items", S("center"))
			css.Add("display", S("inline-flex"))
		}
		css.Select(sel + " .gb-icon svg")
		if lt(version, 4) {
			css.Add("height", S("1em"))
			css.Add("width", S("1em"))
		}
		css.Add("width", arrVal("width", g("iconStyles")))
		css.Add("height", arrVal("height", g("iconStyles")))
		css.Add("fill", S("currentColor"))
	}
	for _, d := range []struct {
		name string
		c    *DynCSS
	}{{"Tablet", sh.Tablet}, {"Mobile", sh.Mobile}} {
		c, dev := d.c, d.name
		c.Select(sel)
		layoutCSS(c, s, dev)
		sizingCSS(c, s, dev)
		flexChildCSS(c, s, dev)
		typographyCSS(c, s, dev)
		spacingCSS(c, s, dev)
		borderCSS(c, s, dev)
		if hasIcon {
			c.Select(sel + " .gb-icon")
			if lt(version, 4) {
				c.AddUnit("font-size", g("iconSize"+dev), g("iconSizeUnit"))
			}
			if !Truthy(g("removeText")) {
				p, u := iconPadding(dev)
				c.AddUnit("padding", p, u)
			}
			c.Select(sel + " .gb-icon svg")
			c.Add("width", arrVal("width"+dev, g("iconStyles")))
			c.Add("height", arrVal("height"+dev, g("iconStyles")))
		}
	}
	e.storeID("button", id)
	return sh
}

func (e *Env) headlineCSS(attrs V) Sheets {
	sh := newSheets()
	s := ParseArgs(attrs, e.Defaults().Get("headline"))
	id := attrs.Get("uniqueId").String()
	version := blockVersion(s)
	s = mapDeprecated(s)
	sel := e.selector("headline", attrs)
	g := s.Get
	if Truthy(g("icon")) {
		s.Set("hasIcon", B(true))
	}
	e.oneTime("headline")
	hasIcon, removeText := Truthy(g("hasIcon")), Truthy(g("removeText"))
	css := sh.Main
	if !attrs.Isset("hasWrapper") {
		e.headlineNoWrapper(sh, s, sel, version, hasIcon, removeText)
		e.storeID("headline", id)
		return sh
	}
	family := g("fontFamily")
	if Truthy(family) && Truthy(g("fontFamilyFallback")) {
		family = S(family.String() + ", " + g("fontFamilyFallback").String())
	}
	four := func(prefix, dev string) V {
		return list4(g(prefix+"Top"+dev), g(prefix+"Right"+dev), g(prefix+"Bottom"+dev), g(prefix+"Left"+dev))
	}
	head := ".gb-headline-" + id
	wrap := ".gb-headline-wrapper-" + id
	css.Select(".gb-headline-wrapper")
	css.Add("display", S("flex"))
	css.Select(".gb-headline-wrapper > .gb-headline")
	css.Add("margin", S("0"))
	css.Add("padding", S("0"))
	css.Select(head)
	css.Add("font-family", family)
	css.Add("text-align", g("alignment"))
	css.Add("color", g("textColor"))
	if !hasIcon {
		css.Add("background-color", hex2rgba(g("backgroundColor"), g("backgroundColorOpacity")))
		if Truthy(g("inlineWidth")) {
			css.Add("display", S("inline-block"))
		}
		css.AddUnit("border-width", four("borderSize", ""), S("px"))
		css.Add("border-color", hex2rgba(g("borderColor"), g("borderColorOpacity")))
	}
	css.AddUnit("font-size", g("fontSize"), g("fontSizeUnit"))
	css.Add("font-weight", g("fontWeight"))
	css.Add("text-transform", g("textTransform"))
	css.AddUnit("line-height", g("lineHeight"), g("lineHeightUnit"))
	css.AddUnit("letter-spacing", g("letterSpacing"), S("em"))
	if !hasIcon {
		css.AddUnit("padding", four("padding", ""), g("paddingUnit"))
		css.AddUnit("margin", four("margin", ""), g("marginUnit"))
		if e.generatePress() && g("marginBottom").Is("") {
			if style := e.headlineStyle(g("element")); style.Isset("marginBottom") {
				css.AddUnit("margin-bottom", style.Get("marginBottom"), style.Get("marginUnit"))
			}
		}
	}
	css.Select(head + " a, " + head + " a:visited")
	css.Add("color", g("linkColor"))
	css.Select(head + " a:hover")
	css.Add("color", g("linkColorHover"))
	above := g("iconLocation").Is("above")
	if hasIcon {
		css.Select(wrap + " .gb-icon")
		css.Add("line-height", S("0"))
		if !removeText {
			css.AddUnit("padding", four("iconPadding", ""), g("iconPaddingUnit"))
		}
		css.Add("color", hex2rgba(g("iconColor"), g("iconColorOpacity")))
		if above {
			css.Add("display", S("inline"))
		}
		css.Select(wrap + " .gb-icon svg")
		css.AddUnit("width", g("iconSize"), g("iconSizeUnit"))
		css.AddUnit("height", g("iconSize"), g("iconSizeUnit"))
		css.Add("fill", S("currentColor"))
		css.Select(wrap)
		css.AddUnit("padding", four("padding", ""), g("paddingUnit"))
		css.AddUnit("margin", four("margin", ""), g("marginUnit"))
		style := e.headlineStyle(g("element"))
		headlineMargin(css, s, style, "", removeText)
		if g("fontSize").Is("") && !removeText && style.Isset("fontSize") {
			css.AddUnit("font-size", style.Get("fontSize"), style.Get("fontSizeUnit"))
		} else {
			css.AddUnit("font-size", g("fontSize"), g("fontSizeUnit"))
		}
		if above {
			css.Add("text-align", g("alignment"))
		} else {
			css.Add("justify-content", flexAlign(g("alignment")))
		}
		if Truthy(g("inlineWidth")) {
			css.Add("display", S("inline-flex"))
		}
		if g("iconLocation").Is("inline") {
			css.Add("align-items", flexAlign(g("iconVerticalAlignment")))
		}
		css.Add("background-color", hex2rgba(g("backgroundColor"), g("backgroundColorOpacity")))
		css.Add("color", g("textColor"))
		css.AddUnit("border-width", four("borderSize", ""), S("px"))
		css.Add("border-color", hex2rgba(g("borderColor"), g("borderColorOpacity")))
		if above {
			css.Add("flex-direction", S("column"))
		}
	}
	if Truthy(g("highlightTextColor")) {
		css.Select(head + " .gb-highlight")
		css.Add("color", g("highlightTextColor"))
	}
	for _, d := range []struct {
		name string
		c    *DynCSS
	}{{"Tablet", sh.Tablet}, {"Mobile", sh.Mobile}} {
		c, dev := d.c, d.name
		loc := g("iconLocation" + dev)
		c.Select(head)
		c.Add("text-align", g("alignment"+dev))
		c.AddUnit("font-size", g("fontSize"+dev), g("fontSizeUnit"))
		c.AddUnit("line-height", g("lineHeight"+dev), g("lineHeightUnit"))
		c.AddUnit("letter-spacing", g("letterSpacing"+dev), S("em"))
		if !hasIcon {
			c.AddUnit("margin", four("margin", dev), g("marginUnit"))
			c.AddUnit("padding", four("padding", dev), g("paddingUnit"))
			c.AddUnit("border-width", four("borderSize", dev), S("px"))
			if Truthy(g("inlineWidth" + dev)) {
				c.Add("display", S("inline-flex"))
			}
			continue
		}
		c.Select(wrap + " .gb-icon")
		if !removeText {
			c.AddUnit("padding", four("iconPadding", dev), g("iconPaddingUnit"))
		}
		alignSelf := loc.Is("above") || above && Loose(loc, S(""))
		if dev == "Mobile" {
			alignSelf = alignSelf || g("iconLocationTablet").Is("above") && Loose(loc, S(""))
		}
		if alignSelf {
			c.Add("align-self", flexAlign(g("alignment"+dev)))
		}
		c.Select(wrap + " .gb-icon svg")
		c.AddUnit("width", g("iconSize"+dev), g("iconSizeUnit"))
		c.AddUnit("height", g("iconSize"+dev), g("iconSizeUnit"))
		c.Select(wrap)
		c.AddUnit("margin", four("margin", dev), g("marginUnit"))
		c.AddUnit("padding", four("padding", dev), g("paddingUnit"))
		if dev == "Tablet" {
			c.AddUnit("border-width", four("borderSize", dev), S("px"))
		}
		c.Add("justify-content", flexAlign(g("alignment"+dev)))
		style := e.headlineStyle(g("element"))
		headlineMargin(c, s, style, dev, removeText)
		// The tablet size needs the default set, the mobile one not empty.
		size := style.Get("fontSize" + dev)
		if g("fontSize"+dev).Is("") && !removeText && (dev == "Tablet" && style.Isset("fontSize"+dev) || Truthy(size)) {
			c.AddUnit("font-size", size, style.Get("fontSizeUnit"))
		} else {
			c.AddUnit("font-size", g("fontSize"+dev), g("fontSizeUnit"))
		}
		if Truthy(g("inlineWidth" + dev)) {
			c.Add("display", S("inline-flex"))
		}
		if loc.Is("inline") {
			c.Add("align-items", flexAlign(g("iconVerticalAlignment"+dev)))
		}
		if loc.Is("above") {
			c.Add("flex-direction", S("column"))
		}
	}
	e.storeID("headline", id)
	return sh
}

// headlineStyle is the default style of a headline's element, null where
// generateblocks_get_default_styles() has none.
func (e *Env) headlineStyle(element V) V {
	return e.defaultStyles().At("headline", element.String())
}

// headlineMargin adds the default bottom margin of a headline with an icon
// that sets none of its own on a device.
func headlineMargin(c *DynCSS, s, style V, dev string, removeText bool) {
	margin := style.Get("marginBottom" + dev)
	if s.Get("marginBottom"+dev).Is("") && !removeText && margin.IsNumeric() {
		c.AddUnit("margin-bottom", margin, style.Get("marginUnit"))
	}
}

func (e *Env) headlineNoWrapper(sh Sheets, s V, sel string, version V, hasIcon, removeText bool) {
	g := s.Get
	css := sh.Main
	above := g("iconLocation").Is("above")
	iconPadding := func(dev string) (V, V) {
		if lt(version, 3) {
			return list4(g("iconPaddingTop"+dev), g("iconPaddingRight"+dev), g("iconPaddingBottom"+dev), g("iconPaddingLeft"+dev)), g("iconPaddingUnit")
		}
		return sides("padding", trbl, dev, g("iconStyles")), none
	}
	css.Select(sel)
	layoutCSS(css, s, "")
	sizingCSS(css, s, "")
	flexChildCSS(css, s, "")
	typographyCSS(css, s, "")
	spacingCSS(css, s, "")
	borderCSS(css, s, "")
	css.Add("color", g("textColor"))
	css.Add("background-color", hex2rgba(g("backgroundColor"), g("backgroundColorOpacity")))
	if lt(version, 2) && Truthy(g("inlineWidth")) {
		if hasIcon {
			css.Add("display", S("inline-flex"))
		} else {
			css.Add("display", S("inline-block"))
		}
	}
	if lt(version, 2) && hasIcon {
		if !Truthy(g("inlineWidth")) {
			css.Add("display", S("flex"))
		}
		if above {
			css.Add("text-align", g("alignment"))
		} else {
			css.Add("justify-content", flexAlign(g("alignment")))
		}
		if g("iconLocation").Is("inline") {
			css.Add("align-items", flexAlign(g("iconVerticalAlignment")))
		}
		if above {
			css.Add("flex-direction", S("column"))
		}
	}
	css.Select(sel + " a")
	css.Add("color", g("linkColor"))
	css.Select(sel + " a:hover")
	css.Add("color", g("linkColorHover"))
	if hasIcon {
		css.Select(sel + " .gb-icon")
		css.Add("line-height", S("0"))
		css.Add("color", hex2rgba(g("iconColor"), g("iconColorOpacity")))
		if !removeText {
			p, u := iconPadding("")
			css.AddUnit("padding", p, u)
		}
		if lt(version, 2) {
			if above {
				css.Add("display", S("inline"))
			} else {
				css.Add("display", S("inline-flex"))
			}
		}
		css.Select(sel + " .gb-icon svg")
		if lt(version, 3) {
			css.AddUnit("width", g("iconSize"), g("iconSizeUnit"))
			css.AddUnit("height", g("iconSize"), g("iconSizeUnit"))
		}
		css.Add("width", arrVal("width", g("iconStyles")))
		css.Add("height", arrVal("height", g("iconStyles")))
		css.Add("fill", S("currentColor"))
	}
	if Truthy(g("highlightTextColor")) {
		css.Select(sel + " .gb-highlight")
		css.Add("color", g("highlightTextColor"))
	}
	for _, d := range []struct {
		name string
		c    *DynCSS
	}{{"Tablet", sh.Tablet}, {"Mobile", sh.Mobile}} {
		c, dev := d.c, d.name
		loc := g("iconLocation" + dev)
		c.Select(sel)
		layoutCSS(c, s, dev)
		sizingCSS(c, s, dev)
		flexChildCSS(c, s, dev)
		typographyCSS(c, s, dev)
		spacingCSS(c, s, dev)
		borderCSS(c, s, dev)
		if lt(version, 2) && Truthy(g("inlineWidth"+dev)) {
			if hasIcon {
				c.Add("display", S("inline-flex"))
			} else {
				c.Add("display", S("inline-block"))
			}
		}
		if !hasIcon {
			continue
		}
		if lt(version, 2) {
			c.Add("justify-content", flexAlign(g("alignment"+dev)))
			if loc.Is("inline") {
				c.Add("align-items", flexAlign(g("iconVerticalAlignment"+dev)))
			}
			if loc.Is("above") {
				c.Add("flex-direction", S("column"))
			}
		}
		c.Select(sel + " .gb-icon")
		if !removeText {
			p, u := iconPadding(dev)
			c.AddUnit("padding", p, u)
		}
		if lt(version, 2) {
			if loc.Is("above") || above && Loose(loc, S("")) {
				c.Add("align-self", flexAlign(g("alignment"+dev)))
			}
			if loc.Is("above") {
				c.Add("display", S("inline"))
			}
		}
		c.Select(sel + " .gb-icon svg")
		if lt(version, 3) {
			c.AddUnit("width", g("iconSize"+dev), g("iconSizeUnit"))
			c.AddUnit("height", g("iconSize"+dev), g("iconSizeUnit"))
		}
		c.Add("width", arrVal("width"+dev, g("iconStyles")))
		c.Add("height", arrVal("height"+dev, g("iconStyles")))
	}
}

func (e *Env) imageCSS(attrs V) Sheets {
	sh := newSheets()
	s := ParseArgs(attrs, e.Defaults().Get("image"))
	id := attrs.Get("uniqueId").String()
	e.oneTime("image")
	s = mapDeprecated(s)
	g := s.Get
	isFloat := func(v V) bool { return v.Is("floatLeft") || v.Is("floatRight") }
	block, img := ".gb-block-image-"+id, ".gb-image-"+id
	css := sh.Main
	css.Select(block)
	spacingCSS(css, s, "")
	desktopFloat, tabletFloat := isFloat(g("alignment")), isFloat(g("alignmentTablet"))
	if desktopFloat {
		css.Add("float", floatAlign(g("alignment")))
	} else {
		css.Add("text-align", g("alignment"))
	}
	css.Select(img)
	borderCSS(css, s, "")
	css.Add("width", g("width"))
	css.Add("height", g("height"))
	css.Add("object-fit", g("objectFit"))
	css.Add("vertical-align", S("middle"))
	disable := false
	t := sh.Tablet
	t.Select(block)
	spacingCSS(t, s, "Tablet")
	if tabletFloat {
		t.Add("float", floatAlign(g("alignmentTablet")))
	} else {
		t.Add("text-align", g("alignmentTablet"))
		if Truthy(g("alignmentTablet")) && desktopFloat {
			t.Add("float", S("none"))
			disable = true
		}
	}
	t.Select(img)
	borderCSS(t, s, "Tablet")
	t.Add("width", g("widthTablet"))
	t.Add("height", g("heightTablet"))
	t.Add("object-fit", g("objectFitTablet"))
	m := sh.Mobile
	m.Select(block)
	spacingCSS(m, s, "Mobile")
	if isFloat(g("alignmentMobile")) {
		m.Add("float", floatAlign(g("alignmentMobile")))
	} else {
		m.Add("text-align", g("alignmentMobile"))
		if Truthy(g("alignmentMobile")) && !disable && (desktopFloat || tabletFloat) {
			m.Add("float", S("none"))
		}
	}
	m.Select(img)
	borderCSS(m, s, "Mobile")
	m.Add("width", g("widthMobile"))
	m.Add("height", g("heightMobile"))
	m.Add("object-fit", g("objectFitMobile"))
	e.storeID("image", id)
	return sh
}
