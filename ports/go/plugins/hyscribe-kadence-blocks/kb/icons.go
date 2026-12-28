// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"math"
	"regexp"
	"strings"
)

func spacerCSS(c *CSS, a V, id, styleID string) {
	c.SetStyleID("kb-spacer" + styleID)
	spacer := ".wp-block-kadence-spacer.kt-block-spacer-" + id + " .kt-block-spacer"
	c.SetSelector(spacer)
	units := emptyOr(a, "spacerHeightUnits", "px")
	if Truthy(a.Get("spacerHeight")) || units != "px" {
		c.AddProperty("height", emptyOr(a, "spacerHeight", "60")+units)
	}
	for _, pair := range [][2]string{{"tabletSpacerHeight", "tablet"}, {"mobileSpacerHeight", "mobile"}} {
		if Truthy(a.Get(pair[0])) {
			c.SetMediaState(pair[1])
			c.SetSelector(spacer)
			c.AddProperty("height", a.Get(pair[0]).String()+unitOr(a, "spacerHeightUnits", "px")+"!important")
			c.SetMediaState("desktop")
		}
	}
	widthUnits := emptyOr(a, "dividerWidthUnits", "%")
	width := emptyOr(a, "dividerWidth", "80") + widthUnits
	if a.Get("dividerStyle").Is("stripe") {
		stripe := ".wp-block-kadence-spacer.kt-block-spacer-" + id + " .kt-divider-stripe"
		c.SetSelector(stripe)
		c.AddProperty("height", emptyOr(a, "dividerHeight", "10")+"px")
		c.AddProperty("width", width)
		// Outside the Kadence theme's site editing mode PHP takes the
		// spacer's height for the divider's.
		for _, d := range [][3]string{{"tablet", "tabletDividerHeight", "tabletSpacerHeight"}, {"mobile", "mobileDividerHeight", "mobileSpacerHeight"}} {
			widthKey := d[0] + "DividerWidth"
			if !Truthy(a.Get(d[1])) && !Truthy(a.Get(widthKey)) {
				continue
			}
			c.SetMediaState(d[0])
			c.SetSelector(stripe)
			if Truthy(a.Get(d[1])) {
				c.AddProperty("height", a.Get(d[2]).String()+"px !important")
			}
			if Truthy(a.Get(widthKey)) {
				c.AddProperty("width", a.Get(widthKey).String()+widthUnits+"!important")
			}
			c.SetMediaState("desktop")
		}
		return
	}
	divider := ".wp-block-kadence-spacer.kt-block-spacer-" + id + " .kt-divider"
	c.SetSelector(divider)
	if h := a.Get("dividerHeight"); Truthy(h) {
		c.AddProperty("border-top-width", h.String()+"px")
		if absint(h.String())%2 != 0 {
			c.AddProperty("height", "1px")
		}
	}
	if Truthy(a.Get("dividerColor")) {
		opacity := I(100)
		if o := a.Get("dividerOpacity"); numeric(o) {
			opacity = o
		}
		alpha := "0." + opacity.String()
		switch {
		case opacity.Float() < 10:
			alpha = "0.0" + opacity.String()
		case opacity.Float() >= 100:
			alpha = "1"
		}
		c.AddProperty("border-top-color", RenderColor(a.Get("dividerColor"), S(alpha)))
	}
	c.AddProperty("width", width)
	if Truthy(a.Get("dividerStyle")) {
		c.AddPropertyV("border-top-style", a.Get("dividerStyle"))
	}
	for _, device := range []string{"tablet", "mobile"} {
		height, w := a.Get(device+"DividerHeight"), a.Get(device+"DividerWidth")
		if !Truthy(height) && !Truthy(w) {
			continue
		}
		c.SetMediaState(device)
		c.SetSelector(divider)
		if Truthy(height) {
			c.AddProperty("border-top-width", height.String()+"px !important")
		}
		if Truthy(w) {
			c.AddProperty("width", w.String()+widthUnits+"!important")
		}
		c.SetMediaState("desktop")
	}
}

func iconCSS(c *CSS, a V, id, styleID string) {
	c.SetStyleID("kb-icon" + styleID)
	if icons := a.Get("icons"); Truthy(icons) && icons.K == Arr {
		for i, key := range icons.A.Keys {
			icon := icons.A.Vals[i]
			if icon.K != Arr {
				continue
			}
			item := ".kt-svg-icons" + id + " .kt-svg-item-" + key
			c.SetSelector(item + " .kb-svg-icon-wrap")
			c.RenderColorOutput(icon, "color", "color", "")
			c.RenderResponsiveSize(icon, [3]string{"size", "tabletSize", "mobileSize"}, "font-size", "")
			if icon.Get("style").Is("stacked") {
				c.RenderColorOutput(icon, "background", "background", "")
				c.RenderColorOutput(icon, "border", "border-color", "")
				c.RenderRange(icon, "borderWidth", "border-width", "px", true)
				c.RenderRange(icon, "borderRadius", "border-radius", "px", true)
				c.RenderMeasureOutput(icon, "padding", "padding", MeasureArgs{})
			}
			c.RenderMeasureOutput(icon, "margin", "margin", MeasureArgs{})
			c.SetSelector(item + ":hover .kb-svg-icon-wrap")
			c.RenderColorOutput(icon, "hColor", "color", "")
			c.RenderColorOutput(icon, "hBackground", "background", "")
			c.RenderColorOutput(icon, "hBorder", "border-color", "")
		}
	}
	c.SetSelector(".wp-block-kadence-icon.kt-svg-icons" + id)
	c.RenderFlexAlign(a, "textAlignment", [3]string{"textAlignment", "tabletTextAlignment", "mobileTextAlignment"})
	if Truthy(a.Get("wrapIcons")) {
		c.AddProperty("flex-wrap", "wrap")
	}
	c.RenderGap(a, "gap", "gap", "gapUnit", [3]string{})
}

func singleIconCSS(c *CSS, a V, id, styleID string) {
	c.SetStyleID("kb-single-icon" + styleID)
	hover := ".kt-svg-item-" + id + ":hover .kb-svg-icon-wrap"
	c.SetSelector(".kt-svg-item-" + id + " .kb-svg-icon-wrap, .kt-svg-style-stacked.kt-svg-item-" + id + " .kb-svg-icon-wrap")
	c.RenderColorOutput(a, "color", "color", "")
	c.RenderResponsiveSize(a, [3]string{"size", "tabletSize", "mobileSize"}, "font-size", "")
	c.RenderMeasureOutput(a, "margin", "margin", MeasureArgs{Unit: "marginUnit"})
	if a.Get("style").Is("stacked") {
		c.RenderColorOutput(a, "background", "background", "")
		c.RenderColorOutput(a, "border", "border-color", "")
		c.RenderRange(a, "borderWidth", "border-width", "px", true)
		c.RenderRange(a, "borderRadius", "border-radius", "%", true)
		c.RenderMeasureOutput(a, "padding", "padding", MeasureArgs{Unit: "paddingUnit"})
		c.SetSelector(hover)
		c.RenderColorOutput(a, "hBackground", "background", "")
		c.RenderColorOutput(a, "hBorder", "border-color", "")
	}
	c.SetSelector(hover)
	c.RenderColorOutput(a, "hColor", "color", "")
}

// tooltipHTML is the build_html() of the blocks that load the tooltip
// script for the tooltips their saved markup holds.
func tooltipHTML(p *Page, a V, id, content string) string {
	if strings.Contains(content, "kb-tooltip-hidden-content") {
		p.EnqueueScript("kadence-blocks-tippy")
	}
	return content
}

func phpAbs(v V) float64 { return math.Abs(v.Float()) }

func iconListCSS(c *CSS, a V, id, styleID string) {
	c.SetStyleID("kb-iconlist" + styleID)
	root := ".wp-block-kadence-iconlist.kt-svg-icon-list-items" + id
	styles := a.Get("listStyles")
	first := styles.Idx("0")
	if styles.K == Arr && first.K == Arr && Truthy(first.Get("google")) &&
		(!first.Isset("loadGoogle") || Same(first.Get("loadGoogle"), B(true))) && first.Isset("family") {
		variant, subset := none, none
		if Truthy(first.Get("variant")) {
			variant = first.Get("variant")
		}
		if Truthy(first.Get("subset")) {
			subset = first.Get("subset")
		}
		c.MaybeAddGoogleFont(first.Get("family"), variant, subset)
	}
	if margin := a.Get("listMargin"); margin.K == Arr && margin.Isset("0") {
		c.SetSelector(root + ":not(.this-stops-third-party-issues)")
		c.AddProperty("margin-top", "0px")
		c.AddProperty("margin-bottom", "0px")
	} else if !a.Isset("listMargin") {
		c.SetSelector(root + ":not(.this-stops-third-party-issues)")
		c.AddProperty("margin-bottom", "var(--global-kb-spacing-sm, 1.5rem)")
	}
	responsive := func(name string, keys [3]string, fallback string, empty bool) V {
		values := NewArray()
		for i, k := range keys {
			v := a.Get(k)
			if (empty && !Truthy(v)) || (!empty && !a.Isset(k)) {
				v = S("")
				if i == 0 {
					v = S(fallback)
				}
			}
			values.Push(v)
		}
		props := NewArray()
		props.Set(name, values)
		return props
	}
	c.SetSelector(root + " ul.kt-svg-icon-list:not(.this-prevents-issues):not(.this-stops-third-party-issues):not(.tijsloc)")
	c.RenderMeasureOutput(a, "listMargin", "margin", MeasureArgs{})
	c.RenderMeasureOutput(a, "listPadding", "padding", MeasureArgs{})
	c.RenderResponsiveRange(responsive("columnGap", [3]string{"columnGap", "tabletColumnGap", "mobileColumnGap"}, "", true), "columnGap", "column-gap", "")
	c.SetSelector(root + " ul.kt-svg-icon-list")
	c.RenderResponsiveRange(responsive("listGap", [3]string{"listGap", "tabletListGap", "mobileListGap"}, "5", false), "listGap", "grid-row-gap", "")
	columns, tablet, mobile := a.Get("columns"), a.Get("tabletColumns"), a.Get("mobileColumns")
	many := func(v V) bool { return Truthy(v) && phpAbs(v) > 1 }
	item := " ul.kt-svg-icon-list .kt-svg-icon-list-item-wrap:not(:last-child)"
	if many(columns) {
		c.SetMediaState("desktopOnly")
		c.SetSelector(root + ":not(.kt-svg-icon-list-columns-1)" + item)
		c.AddProperty("margin", "0px")
	}
	if many(tablet) || (!Truthy(tablet) && many(columns)) {
		c.SetMediaState("tabletOnly")
		c.SetSelector(root + ":not(.kt-tablet-svg-icon-list-columns-1)" + item)
		c.AddProperty("margin", "0px")
	}
	if many(mobile) || (!Truthy(mobile) && many(tablet)) || (!Truthy(tablet) && !Truthy(mobile) && many(columns)) {
		c.SetMediaState("mobile")
		c.SetSelector(root + ":not(.kt-mobile-svg-icon-list-columns-1)" + item)
		c.AddProperty("margin", "0px")
	}
	c.SetMediaState("desktop")
	c.SetSelector(root + " .kb-svg-icon-wrap")
	c.RenderResponsiveRange(a, "iconSize", "font-size", "")
	if Truthy(a.Get("color")) {
		c.AddProperty("color", SanitizeColor(a.Get("color"), none))
	}
	if gap := a.Get("listLabelGap"); Truthy(gap) {
		c.SetSelector(root + " ul.kt-svg-icon-list .kt-svg-icon-list-item-wrap .kt-svg-icon-list-single")
		side := "margin-right"
		if c.page.Host.RTL() {
			side = "margin-left"
		}
		c.AddProperty(side, gap.String()+"px")
	}
	short := ".kt-svg-icon-list-items" + id + " ul.kt-svg-icon-list"
	if styles.K == Arr && first.K == Arr {
		c.SetSelector(short + " .kt-svg-icon-list-item-wrap, " + short + " .kt-svg-icon-list-item-wrap a")
		if Truthy(first.Get("color")) {
			c.AddProperty("color", SanitizeColor(first.Get("color"), none))
		}
		c.RenderTypography(a, "listStyles")
	}
	if items := a.Get("items"); Truthy(items) && items.K == Arr {
		for i, level := range items.A.Keys {
			if size := items.A.Vals[i].Get("size"); numeric(size) {
				c.SetSelector(short + " .kt-svg-icon-list-level-" + level + " .kt-svg-icon-list-single svg")
				c.AddProperty("font-size", size.String()+"px")
			}
		}
	}
	if a.Get("style").Is("stacked") {
		c.SetSelector(root + " ul.kt-svg-icon-list .kt-svg-icon-list-single")
		if a.Isset("background") {
			c.AddProperty("background-color", SanitizeColor(a.Get("background"), none))
		}
		if a.Isset("borderRadius") {
			c.AddProperty("border-radius", a.Get("borderRadius").String()+"%")
		}
		if a.Isset("border") {
			c.AddProperty("border-color", SanitizeColor(a.Get("border"), none))
		}
		if a.Isset("borderWidth") {
			c.AddProperty("border-width", a.Get("borderWidth").String()+"px")
		} else {
			c.AddProperty("border-width", "0px")
		}
		c.AddProperty("border-style", "solid")
		if a.Isset("padding") {
			c.AddProperty("padding", a.Get("padding").String()+"px")
		}
	}
	link := root + " .wp-block-kadence-listitem a"
	underline := a.Get("linkUnderline")
	if Truthy(underline) && (underline.Is("always") || underline.Is("none")) {
		c.SetSelector(link)
		if underline.Is("always") {
			c.AddProperty("text-decoration", "underline")
		} else {
			c.AddProperty("text-decoration", "none")
		}
	}
	if Truthy(underline) && underline.Is("hover") {
		c.SetSelector(link)
		c.AddProperty("text-decoration", "none")
		c.SetSelector(link + ":hover")
		c.AddProperty("text-decoration", "underline")
	}
	if Truthy(a.Get("linkColor")) {
		c.SetSelector(root + " ul.kt-svg-icon-list .wp-block-kadence-listitem a")
		c.AddProperty("color", SanitizeColor(a.Get("linkColor"), none))
	}
	if Truthy(a.Get("linkHoverColor")) {
		c.SetSelector(root + " ul.kt-svg-icon-list .wp-block-kadence-listitem a:hover")
		c.AddProperty("color", SanitizeColor(a.Get("linkHoverColor"), none))
	}
}

func listItemCSS(c *CSS, a V, id, styleID string) {
	c.SetStyleID("kb-listitem" + styleID)
	c.SetSelector(".kt-svg-icon-list-item-" + id + " .kt-svg-icon-list-single")
	if size := a.Get("size"); numeric(size) {
		c.AddProperty("font-size", size.String()+"px !important")
	}
	if Truthy(a.Get("color")) {
		c.AddProperty("color", RenderColor(a.Get("color"), none)+" !important")
	}
	styled := Truthy(a.Get("style")) && !a.Get("style").Is("default")
	for _, prop := range [][3]string{
		{"background", "background-color", "!important"},
		{"padding", "padding", "px !important"},
		{"border", "border-color", " !important"},
		{"borderWidth", "border-width", "px !important"},
		{"borderRadius", "border-radius", "% !important"},
	} {
		v := a.Get(prop[0])
		if !Truthy(v) || !styled {
			continue
		}
		value := v.String()
		if prop[0] == "background" || prop[0] == "border" {
			value = RenderColor(v, none)
		}
		c.AddProperty(prop[1], value+prop[2])
	}
	mark := ".kt-svg-icon-list-item-" + id + " .kt-svg-icon-list-text mark.kt-highlight"
	c.SetSelector(mark)
	markCSS(c, a, false)
	c.SetMediaState("tablet")
	c.SetSelector(mark)
	markSizes(c, a, "1")
	c.SetMediaState("mobile")
	markSizes(c, a, "2")
	c.SetMediaState("desktop")
}

// The list item's icon and stroke width come from its list.
const (
	parentIcon  = "USE_PARENT_DEFAULT_ICON"
	parentWidth = "USE_PARENT_DEFAULT_WIDTH"
)

var (
	iconNameJunk = regexp.MustCompile(`[^A-Za-z0-9_-]`)
	iconWidthOK  = regexp.MustCompile(`^\d+(\.\d+)?$`)
	zeroWidth    = regexp.MustCompile(`^0+(\.0+)?$`)
)

// ListContext is the build_html() of the list items of a list: the
// list's icon and stroke width where they hold the parent's placeholders.
func ListContext(list V, content string) string {
	if !strings.Contains(content, parentIcon) && !strings.Contains(content, parentWidth) {
		return content
	}
	if list.Isset("icon") {
		content = strings.ReplaceAll(content, parentIcon, EscAttr(iconNameJunk.ReplaceAllString(list.Get("icon").String(), "")))
	}
	if list.Isset("width") {
		width := list.Get("width").String()
		if !iconWidthOK.MatchString(width) || zeroWidth.MatchString(width) {
			width = "2"
		}
		content = strings.ReplaceAll(content, parentWidth, EscAttr(width))
	}
	return content
}
