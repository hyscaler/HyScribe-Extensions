// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"slices"
	"strings"
)

// input is the posted toc-options array as TocSettings::saveSettings()
// reads a request's body.
type input struct{ body, defaults *Map }

func (in input) isset(key string) (any, bool) {
	v, ok := in.body.Get(key)
	return v, ok && v != nil
}

func clean(v any) string { return Trim(SanitizeTextField(stripslashes(Str(v)))) }

func (in input) str(key string) any {
	if v, ok := in.isset(key); ok {
		return clean(v)
	}
	d, _ := in.defaults.Get(key)
	return d
}

func (in input) on(key string) any {
	v, _ := in.body.Get(key)
	return Truthy(v)
}

func (in input) int(key string) any {
	if v, ok := in.isset(key); ok {
		return Number(Int(v))
	}
	d, _ := in.defaults.Get(key)
	return d
}

func (in input) float(key string) any {
	if v, ok := in.isset(key); ok {
		f, _ := leadingNumber(Str(v))
		return f
	}
	d, _ := in.defaults.Get(key)
	return d
}

func (in input) color(key, fallback string) any {
	v, _ := in.body.Get(key)
	if !Truthy(v) {
		return fallback
	}
	return HexValue(Trim(stripslashes(Str(v))), fallback)
}

func (in input) enum(key string, allowed ...string) any {
	if v, ok := in.str(key).(string); ok && slices.Contains(allowed, v) {
		return v
	}
	d, _ := in.defaults.Get(key)
	return d
}

func (in input) list(key string, each func(any) any) any {
	v, _ := in.body.Get(key)
	out := []any{}
	for _, e := range Values(v) {
		out = append(out, each(e))
	}
	return out
}

// Sanitize is TocSettings::saveSettings(): the posted settings, cleaned,
// over the options the plugin reads.
func Sanitize(posted any, stored Options) *Map {
	body, ok := posted.(*Map)
	if !ok {
		body = NewMap()
	}
	in := input{body, Defaults()}
	text := func(v any) any { return SanitizeTextField(stripslashes(Str(v))) }
	number := func(v any) any { return Number(Int(v)) }
	restrict := in.str("restrict_path")
	if Truthy(restrict) && !strings.HasPrefix(Str(restrict), "/") {
		restrict = ""
	}
	out := stored.Map().Copy()
	for _, f := range []struct {
		key string
		v   any
	}{
		{"fragment_prefix", in.str("fragment_prefix")},
		{"position", in.int("position")},
		{"start", in.int("start")},
		{"show_heading_text", in.on("show_heading_text")},
		{"heading_text", in.str("heading_text")},
		{"heading_alignment", in.enum("heading_alignment", "left", "center", "right")},
		{"auto_insert_post_types", in.list("auto_insert_post_types", text)},
		{"show_heirarchy", in.on("show_heirarchy")},
		{"ordered_list", in.on("ordered_list")},
		{"numbering_style", in.enum("numbering_style", "hierarchical", "decimal", "upper-roman", "lower-roman", "upper-alpha", "lower-alpha")},
		{"smooth_scroll", in.on("smooth_scroll")},
		{"smooth_scroll_offset", in.int("smooth_scroll_offset")},
		{"visibility", in.on("visibility")},
		{"visibility_show", in.str("visibility_show")},
		{"visibility_hide", in.str("visibility_hide")},
		{"toggle_style", in.enum("toggle_style", "plus_minus", "caret", "brackets")},
		{"visibility_hide_by_default", in.on("visibility_hide_by_default")},
		{"width", in.str("width")},
		{"width_custom", in.float("width_custom")},
		{"width_custom_units", in.str("width_custom_units")},
		{"wrapping", in.int("wrapping")},
		{"font_size", in.float("font_size")},
		{"font_size_units", in.str("font_size_units")},
		{"theme", in.int("theme")},
		{"custom_background_colour", in.color("custom_background_colour", DefaultBackground)},
		{"custom_border_colour", in.color("custom_border_colour", DefaultBorder)},
		{"custom_title_colour", in.color("custom_title_colour", DefaultTitle)},
		{"custom_links_colour", in.color("custom_links_colour", DefaultLinks)},
		{"custom_links_hover_colour", in.color("custom_links_hover_colour", DefaultLinksHover)},
		{"custom_links_visited_colour", in.color("custom_links_visited_colour", DefaultLinksVisited)},
		{"lowercase", in.on("lowercase")},
		{"hyphenate", in.on("hyphenate")},
		{"bullet_spacing", in.on("bullet_spacing")},
		{"include_homepage", in.on("include_homepage")},
		{"exclude_css", in.on("exclude_css")},
		{"heading_levels", in.list("heading_levels", number)},
		{"exclude", in.str("exclude")},
		{"restrict_path", restrict},
		{"css_container_class", in.str("css_container_class")},
		{"sitemap_show_page_listing", in.on("sitemap_show_page_listing")},
		{"sitemap_show_category_listing", in.on("sitemap_show_category_listing")},
		{"sitemap_heading_type", in.int("sitemap_heading_type")},
		{"sitemap_pages", in.str("sitemap_pages")},
		{"sitemap_categories", in.str("sitemap_categories")},
		{"show_toc_in_widget_only", in.on("show_toc_in_widget_only")},
		{"show_toc_in_widget_only_post_types", in.list("show_toc_in_widget_only_post_types", text)},
		{"rest_toc_output", in.on("rest_toc_output")},
	} {
		out.Set(f.key, f.v)
	}
	return out
}
