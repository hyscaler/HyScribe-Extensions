// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import "encoding/json"

// OptionName is the option the plugin keeps its settings in.
const OptionName = "toc-options"

// Version is TOC_VERSION.
const Version = "202609.1"

// The positions, themes and wrappings of includes' globals.
const (
	PositionBeforeFirstHeading   = 1
	PositionTop                  = 2
	PositionBottom               = 3
	PositionAfterFirstHeading    = 4
	PositionBeforeFirstParagraph = 5
	PositionAfterFirstParagraph  = 6

	WrappingNone  = 0
	WrappingLeft  = 1
	WrappingRight = 2

	ThemeGrey        = 1
	ThemeLightBlue   = 2
	ThemeWhite       = 3
	ThemeBlack       = 4
	ThemeTransparent = 99
	ThemeCustom      = 100

	SmoothScrollOffset = 30
)

// The custom theme's default colours.
const (
	DefaultBackground   = "#f9f9f9"
	DefaultBorder       = "#aaaaaa"
	DefaultTitle        = "#"
	DefaultLinks        = "#"
	DefaultLinksHover   = "#"
	DefaultLinksVisited = "#"
)

// defaultsJSON are Frontend's default options, in their order.
const defaultsJSON = `{"fragment_prefix":"i","position":1,"start":3,"show_heading_text":true,"heading_text":"Contents",` +
	`"heading_alignment":"left","auto_insert_post_types":["post","page"],"show_heirarchy":true,"ordered_list":true,` +
	`"numbering_style":"hierarchical","smooth_scroll":true,"smooth_scroll_offset":30,"visibility":true,` +
	`"visibility_show":"show","visibility_hide":"hide","toggle_style":"plus_minus","visibility_hide_by_default":false,` +
	`"width":"Auto","width_custom":"275","width_custom_units":"px","wrapping":0,"font_size":"95","font_size_units":"%",` +
	`"theme":1,"custom_background_colour":"#f9f9f9","custom_border_colour":"#aaaaaa","custom_title_colour":"#",` +
	`"custom_links_colour":"#","custom_links_hover_colour":"#","custom_links_visited_colour":"#","lowercase":true,` +
	`"hyphenate":true,"bullet_spacing":false,"include_homepage":false,"exclude_css":false,"exclude":"",` +
	`"heading_levels":[1,2,3,4,5,6],"restrict_path":"","css_container_class":"","sitemap_show_page_listing":true,` +
	`"sitemap_show_category_listing":true,"sitemap_heading_type":3,"sitemap_pages":"Pages",` +
	`"sitemap_categories":"Categories","show_toc_in_widget_only":false,"show_toc_in_widget_only_post_types":["page"],` +
	`"rest_toc_output":false}`

// Defaults are the default options.
func Defaults() *Map { return DecodeJSON(defaultsJSON).(*Map) }

// Options are the settings a request reads and its shortcodes change.
type Options struct{ m *Map }

// NewOptions is wp_parse_args( $stored, $defaults ) of the option's value,
// stored its JSON and "" when the option does not exist. A value that is not
// an array leaves the defaults.
func NewOptions(stored string) Options {
	m := Defaults()
	if s, ok := DecodeJSON(stored).(*Map); ok {
		for _, k := range s.Keys() {
			v, _ := s.Get(k)
			m.Set(k, v)
		}
	}
	return Options{m}
}

// Get is $options[ $key ].
func (o Options) Get(key string) any { v, _ := o.m.Get(key); return v }

// Set is $options[ $key ] = $v.
func (o Options) Set(key string, v any) { o.m.Set(key, v) }

// On is the boolean cast of an option.
func (o Options) On(key string) bool { return Truthy(o.Get(key)) }

// Str is the string cast of an option.
func (o Options) Str(key string) string { return Str(o.Get(key)) }

// List are an option array's values.
func (o Options) List(key string) []any { return Values(o.Get(key)) }

// Map is the options as an array.
func (o Options) Map() *Map { return o.m }

// is is $options[ $key ] == $n, as a switch compares.
func (o Options) is(key string, n int) bool { return compare(o.Get(key), float64(n)) == 0 }

// isInt is $n === $options[ $key ].
func (o Options) isInt(key string, n int) bool { return sameValue(o.Get(key), Number(int64(n))) }

// Number is an integer as DecodeJSON gives one.
func Number(n int64) json.Number { return json.Number(itoa(n)) }
