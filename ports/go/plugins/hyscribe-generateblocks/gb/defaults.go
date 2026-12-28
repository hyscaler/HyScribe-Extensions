// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

// The defaults() of the legacy blocks.

func containerDefaults(width V) V {
	return Map("tagName", "div", "isGrid", false, "backgroundColor", "", "gradient", false, "gradientDirection", "",
		"gradientColorOne", "", "gradientColorOneOpacity", "", "gradientColorStopOne", "", "gradientColorTwo", "",
		"gradientColorTwoOpacity", "", "gradientColorStopTwo", "", "gradientSelector", "element", "textColor", "",
		"linkColor", "", "linkColorHover", "", "bgImage", "",
		"bgOptions", Map("selector", "element", "opacity", 1, "overlay", false, "position", "center center", "size", "cover",
			"repeat", "no-repeat", "attachment", ""),
		"bgImageSize", "full", "bgImageInline", false, "fontFamilyFallback", "", "googleFont", false, "googleFontVariants", "",
		"useInnerContainer", false, "variantRole", "", "containerWidth", width, "outerContainer", "full",
		"innerContainer", "contained", "minHeight", false, "minHeightUnit", "px", "minHeightTablet", false,
		"minHeightUnitTablet", "px", "minHeightMobile", false, "minHeightUnitMobile", "px", "width", "", "widthTablet", "",
		"widthMobile", "", "autoWidth", false, "autoWidthTablet", false, "autoWidthMobile", false, "flexBasisUnit", "px",
		"verticalAlignment", "", "verticalAlignmentTablet", "inherit", "verticalAlignmentMobile", "inherit",
		"borderColorOpacity", 1, "backgroundColorOpacity", 1, "fontSize", "", "fontSizeTablet", "", "fontSizeMobile", "",
		"fontSizeUnit", "px", "fontWeight", "", "textTransform", "", "alignment", "", "alignmentTablet", "",
		"alignmentMobile", "", "removeVerticalGap", false, "removeVerticalGapTablet", false, "removeVerticalGapMobile", false,
		"fontFamily", "", "borderColor", "", "innerZindex", "")
}

func gridDefaults() V {
	return Map("horizontalGap", "", "verticalGap", "", "verticalAlignment", "", "horizontalGapTablet", "",
		"verticalGapTablet", "", "verticalAlignmentTablet", "inherit", "horizontalGapMobile", "", "verticalGapMobile", "",
		"verticalAlignmentMobile", "inherit", "horizontalAlignment", "", "horizontalAlignmentTablet", "",
		"horizontalAlignmentMobile", "", "useLegacyRowGap", false)
}

func buttonContainerDefaults() V {
	return Map("alignment", "", "alignmentTablet", "", "alignmentMobile", "", "marginTop", "", "marginRight", "",
		"marginBottom", "", "marginLeft", "", "marginTopTablet", "", "marginRightTablet", "", "marginBottomTablet", "",
		"marginLeftTablet", "", "marginTopMobile", "", "marginRightMobile", "", "marginBottomMobile", "",
		"marginLeftMobile", "", "marginUnit", "px", "stack", false, "stackTablet", false, "stackMobile", false,
		"fillHorizontalSpace", false, "fillHorizontalSpaceTablet", false, "fillHorizontalSpaceMobile", false)
}

func buttonDefaults() V {
	return Map("backgroundColor", "", "backgroundColorHover", "", "backgroundColorCurrent", "", "textColor", "",
		"textColorHover", "", "textColorCurrent", "", "fontFamilyFallback", "", "googleFont", false, "googleFontVariants", "",
		"icon", "", "hasIcon", false, "iconLocation", "left", "removeText", false, "ariaLabel", "", "gradient", false,
		"gradientDirection", "", "gradientColorOne", "", "gradientColorOneOpacity", "", "gradientColorStopOne", "",
		"gradientColorTwo", "", "gradientColorTwoOpacity", "", "gradientColorStopTwo", "", "hasButtonContainer", false,
		"variantRole", "", "buttonType", "link", "backgroundColorOpacity", 1, "backgroundColorHoverOpacity", 1,
		"borderColorHoverOpacity", 1, "borderColorOpacity", 1, "fontSize", false, "fontSizeTablet", false,
		"fontSizeMobile", false, "fontSizeUnit", "px", "letterSpacing", "", "letterSpacingTablet", "",
		"letterSpacingMobile", "", "fontWeight", "", "textTransform", "", "alignment", "", "alignmentTablet", "",
		"alignmentMobile", "", "fontFamily", "", "iconPaddingTop", "", "iconPaddingRight", "0.5", "iconPaddingBottom", "",
		"iconPaddingLeft", "", "iconPaddingTopTablet", "", "iconPaddingRightTablet", "", "iconPaddingBottomTablet", "",
		"iconPaddingLeftTablet", "", "iconPaddingTopMobile", "", "iconPaddingRightMobile", "", "iconPaddingBottomMobile", "",
		"iconPaddingLeftMobile", "", "iconPaddingUnit", "em", "iconSize", 1, "iconSizeTablet", "", "iconSizeMobile", "",
		"iconSizeUnit", "em", "borderColor", "", "borderColorHover", "", "borderColorCurrent", "")
}

func headlineDefaults() V {
	return Map("element", "h2", "cssClasses", "", "backgroundColor", "", "textColor", "", "linkColor", "",
		"linkColorHover", "", "highlightTextColor", "", "fontFamilyFallback", "", "googleFont", false,
		"googleFontVariants", "", "icon", "", "hasIcon", false, "iconColor", "", "iconLocation", "inline",
		"iconLocationTablet", "", "iconLocationMobile", "", "removeText", false, "ariaLabel", "",
		"backgroundColorOpacity", 1, "borderColorOpacity", 1, "iconColorOpacity", 1, "fontSize", "", "fontSizeTablet", "",
		"fontSizeMobile", "", "fontSizeUnit", "px", "lineHeight", "", "lineHeightTablet", "", "lineHeightMobile", "",
		"lineHeightUnit", "em", "letterSpacing", "", "letterSpacingTablet", "", "letterSpacingMobile", "", "fontWeight", "",
		"textTransform", "", "alignment", "", "alignmentTablet", "", "alignmentMobile", "", "iconVerticalAlignment", "center",
		"iconVerticalAlignmentTablet", "", "iconVerticalAlignmentMobile", "", "inlineWidth", false,
		"inlineWidthTablet", false, "inlineWidthMobile", false, "fontFamily", "", "borderColor", "", "iconPaddingTop", "",
		"iconPaddingRight", "0.5", "iconPaddingBottom", "", "iconPaddingLeft", "", "iconPaddingTopTablet", "",
		"iconPaddingRightTablet", "", "iconPaddingBottomTablet", "", "iconPaddingLeftTablet", "", "iconPaddingTopMobile", "",
		"iconPaddingRightMobile", "", "iconPaddingBottomMobile", "", "iconPaddingLeftMobile", "", "iconPaddingUnit", "em",
		"iconSize", 1, "iconSizeTablet", "", "iconSizeMobile", "", "iconSizeUnit", "em")
}

func imageDefaults() V {
	return Map("mediaId", "", "sizeSlug", "", "width", "", "widthTablet", "", "widthMobile", "", "height", "",
		"heightTablet", "", "heightMobile", "", "borderColor", "", "objectFit", "", "objectFitTablet", "",
		"objectFitMobile", "", "align", "", "alignment", "", "alignmentTablet", "", "alignmentMobile", "")
}

// legacySettings is GenerateBlocks_Legacy_Attributes::get_settings( '1.4.0' ).
func (e *Env) legacySettings(block string, s, atts V) V {
	defaults := e.Host.Apply("generateblocks_defaults", Map(
		"gridContainer", Map("horizontalGap", 30),
		"container", Map("paddingTop", "40", "paddingRight", "40", "paddingBottom", "40", "paddingLeft", "40", "width", 50,
			"widthMobile", 100, "gradientDirection", 90, "gradientColorOne", "#ffffff", "gradientColorOneOpacity", 0.1,
			"gradientColorTwo", "#000000", "gradientColorTwoOpacity", 0.3),
		"button", Map("gradientDirection", 90, "gradientColorOne", "#ffffff", "gradientColorOneOpacity", 0.1,
			"gradientColorTwo", "#000000", "gradientColorTwoOpacity", 0.3),
	))
	var keys []string
	var from V
	switch block {
	case "grid":
		from, keys = defaults.Get("gridContainer"), []string{"horizontalGap"}
	case "container":
		from, keys = defaults.Get("container"), []string{"paddingTop", "paddingRight", "paddingBottom", "paddingLeft", "width",
			"widthMobile", "gradientDirection", "gradientColorOne", "gradientColorOneOpacity", "gradientColorTwo", "gradientColorTwoOpacity"}
	case "button":
		from, keys = defaults.Get("button"), []string{"gradientColorOne", "gradientColorOneOpacity", "gradientColorTwo",
			"gradientColorTwoOpacity", "gradientDirection"}
	}
	legacy := ParseArgs(atts, from)
	for _, k := range keys {
		s.Set(k, legacy.Get(k))
	}
	return s
}

var devices = []string{"", "Tablet", "Mobile"}

func set2(s V, group, key string, v V) {
	g := s.Get(group)
	if g.K != Arr {
		g = NewArray()
	}
	g.Set(key, v)
	s.Set(group, g)
}

func present(v V) bool { return Truthy(v) || v.IsNumeric() }

// mapDeprecated is GenerateBlocks_Map_Deprecated_Attributes::map_attributes().
func mapDeprecated(s V) V {
	if Empty(s.Get("spacing")) {
		for _, d := range devices {
			for _, kind := range []string{"padding", "margin"} {
				for _, side := range trbl {
					name := kind + side + d
					v := s.Get(name)
					if present(v) {
						unit := ""
						if v.IsNumeric() {
							unit = s.Get(kind + "Unit").String()
						}
						set2(s, "spacing", name, S(v.String()+unit))
					}
				}
			}
		}
	}
	if Empty(s.Get("borders")) {
		radius := [][2]string{{"borderRadiusTopLeft", "borderTopLeftRadius"}, {"borderRadiusTopRight", "borderTopRightRadius"},
			{"borderRadiusBottomRight", "borderBottomRightRadius"}, {"borderRadiusBottomLeft", "borderBottomLeftRadius"}}
		for _, d := range devices {
			for _, r := range radius {
				v := s.Get(r[0] + d)
				if present(v) {
					unit := ""
					if v.IsNumeric() {
						unit = s.Get("borderRadiusUnit").String()
					}
					set2(s, "borders", r[1]+d, S(v.String()+unit))
				}
			}
		}
		for _, d := range devices {
			for _, side := range trbl {
				v := s.Get("borderSize" + side + d)
				if !present(v) {
					continue
				}
				unit := ""
				if v.IsNumeric() {
					unit = "px"
				}
				set2(s, "borders", "border"+side+"Width"+d, S(v.String()+unit))
				set2(s, "borders", "border"+side+"Style"+d, S("solid"))
				if Truthy(s.Get("borderColor")) {
					c := s.Get("borderColor")
					if s.Isset("borderColorOpacity") {
						c = hex2rgba(c, s.Get("borderColorOpacity"))
					}
					set2(s, "borders", "border"+side+"Color", c)
				}
				if Truthy(s.Get("borderColorHover")) {
					c := s.Get("borderColorHover")
					if s.Isset("borderColorHoverOpacity") {
						c = hex2rgba(c, s.Get("borderColorHoverOpacity"))
					}
					set2(s, "borders", "border"+side+"ColorHover", c)
				}
				if Truthy(s.Get("borderColorCurrent")) {
					set2(s, "borders", "border"+side+"ColorCurrent", s.Get("borderColorCurrent"))
				}
			}
		}
	}
	if Empty(s.Get("typography")) {
		for _, d := range devices {
			for _, a := range []string{"fontFamily", "fontSize", "lineHeight", "letterSpacing", "fontWeight", "textTransform", "alignment"} {
				v := s.Get(a + d)
				if v.K == Null || !present(v) {
					continue
				}
				unit := ""
				switch a {
				case "fontSize":
					unit = s.Get("fontSizeUnit").String()
				case "lineHeight":
					unit = s.Get("lineHeightUnit").String()
				case "letterSpacing":
					unit = "em"
				case "alignment":
					set2(s, "typography", "textAlign"+d, v)
					continue
				}
				set2(s, "typography", a+d, S(v.String()+unit))
			}
		}
	}
	return s
}
