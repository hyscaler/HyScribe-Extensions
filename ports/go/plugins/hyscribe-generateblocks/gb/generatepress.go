// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

// What GenerateBlocks reads of GeneratePress where that theme is active: the
// container width and the headlines' margins and sizes. PHP tests for the
// theme's functions, which exist when its template is loaded; the values are
// those of GeneratePress 3.6.1.

// generatePress is function_exists() of the theme's option functions.
func (e *Env) generatePress() bool {
	if e.gp == nil {
		active := e.Host.Call("get_option", S("template")).Is("generatepress")
		e.gp = &active
	}
	return *e.gp
}

// generateSettings is generate_settings parsed over the theme's defaults,
// which pass the theme's filter for them.
func (e *Env) generateSettings(hook string, defaults V) V {
	defaults = e.Host.Apply(hook, defaults)
	stored := e.Host.Call("get_option", S("generate_settings"))
	if stored.K != Arr {
		stored = NewArray()
	}
	return ParseArgs(stored, defaults)
}

// generateWidth is generate_get_option( 'container_width' ): null where the
// theme's defaults have none.
func (e *Env) generateWidth() V {
	defaults := e.Host.Apply("generate_option_defaults", Map("container_width", "1200"))
	if !defaults.Isset("container_width") {
		return none
	}
	stored := e.Host.Call("get_option", S("generate_settings"))
	if stored.K != Arr {
		stored = NewArray()
	}
	return ParseArgs(stored, defaults).Get("container_width")
}

// blockContainerWidth is the containerWidth default of the Container block,
// which no filter takes back from the theme.
func (e *Env) blockContainerWidth() V {
	if e.generatePress() {
		return e.generateWidth()
	}
	return e.Option("container_width")
}

// globalContainerWidth is generateblocks_get_global_container_width() before
// its filter.
func (e *Env) globalContainerWidth() V {
	if e.generatePress() && Truthy(e.Host.Apply("generateblocks_use_customizer_container_width", B(true))) {
		return e.generateWidth()
	}
	return e.Option("container_width")
}

// headlineStyles is the headline part of generateblocks_get_default_styles().
func (e *Env) headlineStyles() V {
	f := e.generateSettings("generate_font_option_defaults", Map(
		"body_font_size", "17", "paragraph_margin", "1.5",
		"heading_1_font_size", "42", "heading_1_margin_bottom", "20", "mobile_heading_1_font_size", "31",
		"heading_2_font_size", "35", "heading_2_margin_bottom", "20",
		"heading_3_font_size", "29", "heading_3_margin_bottom", "20",
	))
	style := func(margin V, unit string, size, mobile V) V {
		return Map("marginBottom", margin, "marginBottomTablet", "", "marginBottomMobile", "", "marginUnit", unit,
			"fontSize", size, "fontSizeTablet", "", "fontSizeMobile", mobile, "fontSizeUnit", "px")
	}
	// The h2's mobile size is the h1's, as in the original.
	small := style(S("20"), "px", S(""), S(""))
	return Map(
		"p", style(f.Get("paragraph_margin"), "em", f.Get("body_font_size"), S("")),
		"h1", style(f.Get("heading_1_margin_bottom"), "px", f.Get("heading_1_font_size"), f.Get("mobile_heading_1_font_size")),
		"h2", style(f.Get("heading_2_margin_bottom"), "px", f.Get("heading_2_font_size"), f.Get("mobile_heading_1_font_size")),
		"h3", style(f.Get("heading_3_margin_bottom"), "px", f.Get("heading_3_font_size"), S("")),
		"h4", small, "h5", small.Copy(), "h6", small.Copy(),
	)
}
