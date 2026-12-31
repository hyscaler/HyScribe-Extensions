// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import "strings"

// The handles of the plugin's stylesheet and script.
const (
	styleHandle  = "toc-screen"
	scriptHandle = "toc-front"
)

// Enqueue is wp_enqueue_scripts().
func (p *Plugin) Enqueue() {
	h, o := p.Host, p.Opts
	h.RegisterStyle(styleHandle, "assets/screen.min.css", Version)
	h.RegisterScript(scriptHandle, "assets/front.min.js", []string{"jquery"}, Version, true)
	if !o.On("exclude_css") {
		h.Enqueue(false, styleHandle)
		if css := p.CustomCSS(); css != "" {
			h.InlineStyle(styleHandle, css)
		}
	}
	vars := NewMap()
	if o.On("smooth_scroll") {
		vars.Set("smooth_scroll", true)
	}
	h.Enqueue(true, scriptHandle)
	if o.On("show_heading_text") && o.On("visibility") {
		width := o.Str("width")
		if o.Get("width") == "User defined" {
			width = o.Str("width_custom") + o.Str("width_custom_units")
		}
		vars.Set("visibility_show", StripAllTags(o.Str("visibility_show")))
		vars.Set("visibility_hide", StripAllTags(o.Str("visibility_hide")))
		vars.Set("toggle_style", EscJS(o.Str("toggle_style")))
		if o.On("visibility_hide_by_default") {
			vars.Set("visibility_hide_by_default", true)
		}
		vars.Set("width", EscJS(width))
	}
	if !o.isInt("smooth_scroll_offset", SmoothScrollOffset) {
		vars.Set("smooth_scroll_offset", EscJS(o.Str("smooth_scroll_offset")))
	}
	if vars.Len() > 0 {
		h.Localize(scriptHandle, "tocplus", vars)
	}
}

// HexValue is hex_value(): a color from the hexadecimal digits of input,
// else the fallback.
func HexValue(input, fallback string) string {
	if !Truthy(input) {
		return fallback
	}
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F' {
			return r
		}
		return -1
	}, input)
	switch n := len(digits); {
	case n == 3 || n >= 6:
		return "#" + digits[:min(n, 6)]
	case n > 3:
		return "#" + digits[:3]
	}
	return fallback
}

// CustomCSS is get_custom_css().
func (p *Plugin) CustomCSS() string {
	o := p.Opts
	css := ""
	custom := o.isInt("theme", ThemeCustom)
	sized := o.Get("width") != "Auto"
	if custom || sized {
		css += "div#toc_container {"
		if custom {
			css += "background: " + o.Str("custom_background_colour") + ";border: 1px solid " + o.Str("custom_border_colour") + ";"
		}
		if sized {
			css += "width: "
			if o.Get("width") != "User defined" {
				css += o.Str("width")
			} else {
				css += o.Str("width_custom") + o.Str("width_custom_units")
			}
			css += ";"
		}
		css += "}"
	}
	if size := o.Str("font_size") + o.Str("font_size_units"); size != "95%" {
		css += "div#toc_container ul li {font-size: " + size + ";}"
	}
	if !custom {
		return css
	}
	rule := func(key, fallback, selector string) {
		if o.Get(key) != fallback {
			css += selector + " {color: " + o.Str(key) + ";}"
		}
	}
	rule("custom_title_colour", DefaultTitle, "div#toc_container .toc_title")
	rule("custom_links_colour", DefaultLinks, "div#toc_container .toc_title a,div#toc_container ul.toc_list a")
	// The plugin prints the hover rule twice.
	for range 2 {
		rule("custom_links_hover_colour", DefaultLinksHover, "div#toc_container .toc_title a:hover,div#toc_container ul.toc_list a:hover")
	}
	rule("custom_links_visited_colour", DefaultLinksVisited, "div#toc_container .toc_title a:visited,div#toc_container ul.toc_list a:visited")
	return css
}
