// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import "strings"

// cssBuilder collects CSS property declarations and renders them through
// parseCSS. It groups declarations by selector.
type cssBuilder struct {
	selectors []string
	props     map[string][][2]string
}

func (c *cssBuilder) add(selector, property, value string) {
	if value == "" {
		return
	}
	if c.props == nil {
		c.props = map[string][][2]string{}
	}
	if _, ok := c.props[selector]; !ok {
		c.selectors = append(c.selectors, selector)
	}
	c.props[selector] = append(c.props[selector], [2]string{property, value})
}

func (c *cssBuilder) render(minMedia, maxMedia string) string {
	if len(c.selectors) == 0 {
		return ""
	}
	rules := NewArray()
	for _, sel := range c.selectors {
		props := NewArray()
		for _, pv := range c.props[sel] {
			props.Set(pv[0], S(pv[1]))
		}
		rules.Set(sel, props)
	}
	return parseCSS(rules, minMedia, maxMedia)
}

func (c *cssBuilder) renderRaw() string { return c.render("", "") }

// responsiveFontSize generates desktop, tablet and mobile font-size CSS
// for a selector from a responsive value map with "desktop", "tablet", "mobile" keys.
func responsiveFontSize(selector string, fontSizeOption V) string {
	if fontSizeOption.K == Null {
		return ""
	}
	var out strings.Builder
	desktop := fontSizeOption.Get("desktop")
	if desktop.K != Null && desktop.String() != "" {
		val := desktop.String()
		if !hasCSSUnit(val) {
			val += "px"
		}
		out.WriteString(parseCSS(Map(selector, Map("font-size", val)), "", ""))
	}
	tablet := fontSizeOption.Get("tablet")
	if tablet.K != Null && tablet.String() != "" {
		val := tablet.String()
		if !hasCSSUnit(val) {
			val += "px"
		}
		out.WriteString(parseCSS(Map(selector, Map("font-size", val)), "", tabletBreakpoint))
	}
	mobile := fontSizeOption.Get("mobile")
	if mobile.K != Null && mobile.String() != "" {
		val := mobile.String()
		if !hasCSSUnit(val) {
			val += "px"
		}
		out.WriteString(parseCSS(Map(selector, Map("font-size", val)), "", mobileBreakpoint))
	}
	return out.String()
}

// hasCSSUnit checks if a value string ends with a CSS unit.
func hasCSSUnit(s string) bool {
	for _, u := range []string{"px", "em", "rem", "%", "vw", "vh", "pt"} {
		if strings.HasSuffix(s, u) {
			return true
		}
	}
	return false
}
