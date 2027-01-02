// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import "strings"

// Atts are a shortcode's attributes, each value a string.
type Atts map[string]string

// attribute is shortcode_atts(): the given value, else the default.
func (a Atts) attribute(name string, fallback any) any {
	if v, ok := a[name]; ok {
		return v
	}
	return fallback
}

// TOC is [toc]: it changes the request's options and leaves the marker.
func (p *Plugin) TOC(atts Atts) string {
	o := p.Opts
	label := atts.attribute("label", o.Get("heading_text"))
	show := atts.attribute("label_show", o.Get("visibility_show"))
	hide := atts.attribute("label_hide", o.Get("visibility_hide"))
	wrapping := atts.attribute("wrapping", o.Get("wrapping"))
	levels := atts.attribute("heading_levels", o.Get("heading_levels"))
	exclude := atts.attribute("exclude", o.Get("exclude"))
	start := atts.attribute("start", o.Get("start"))
	again := false

	if Truthy(atts.attribute("no_label", false)) {
		o.Set("show_heading_text", false)
	}
	if Truthy(label) {
		o.Set("heading_text", p.Host.KsesPost(Decode(Str(label))))
	}
	if Truthy(show) {
		o.Set("visibility_show", StripAllTags(Str(show)))
		again = true
	}
	if Truthy(hide) {
		o.Set("visibility_hide", StripAllTags(Str(hide)))
		again = true
	}
	if class := atts.attribute("class", false); Truthy(class) {
		o.Set("css_container_class", p.Host.KsesPost(Decode(Str(class))))
	}
	if Truthy(wrapping) {
		switch strings.ToLower(Trim(Str(wrapping))) {
		case "left":
			o.Set("wrapping", Number(WrappingLeft))
		case "right":
			o.Set("wrapping", Number(WrappingRight))
		}
	}
	if Truthy(exclude) {
		o.Set("exclude", exclude)
	}
	if Truthy(atts.attribute("collapse", false)) {
		o.Set("visibility_hide_by_default", true)
		again = true
	}
	if Truthy(atts.attribute("no_numbers", false)) {
		o.Set("ordered_list", false)
	}
	if _, ok := number(start); ok && start != nil {
		if _, isBool := start.(bool); !isBool {
			o.Set("start", start)
		}
	}
	if again {
		p.Host.DeregisterScript(scriptHandle)
		p.Enqueue()
	}
	if text, ok := levels.(string); ok && Truthy(text) {
		clean := []any{}
		for _, part := range strings.Split(text, ",") {
			n, ok := numeric(part)
			if !ok {
				continue
			}
			if level := int64(n); level >= 1 && level <= 6 && !InArray(Number(level), clean) {
				clean = append(clean, Number(level))
			}
		}
		if len(clean) > 0 {
			o.Set("heading_levels", clean)
		}
	}
	if h := p.Host; h.Is("is_search") || h.Is("is_archive") || h.Is("is_feed") {
		return ""
	}
	return marker
}

// NoTOC is [no_toc].
func (p *Plugin) NoTOC() string {
	p.hidden = true
	return ""
}
