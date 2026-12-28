// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import "encoding/json"

// OptionName is the option the plugin keeps its settings in.
const OptionName = "ez-toc-settings"

// Version is the plugin's version, as its markup and assets carry it.
const Version = "2.0.91"

// Options are ezTOC_Option's settings: the stored option, or the defaults
// when there is none.
type Options struct{ m *Map }

// NewOptions reads the stored option's JSON; an absent option (raw "")
// gives the defaults, as get_option( 'ez-toc-settings', $defaults ) does.
func NewOptions(raw string, exists bool) Options {
	if !exists {
		return Options{Defaults()}
	}
	switch v := DecodeJSON(raw).(type) {
	case *Map:
		return Options{v}
	case []any:
		m := NewMap()
		for i, e := range v {
			m.Set(itoa(i), e)
		}
		return Options{m}
	case nil, bool:
		if raw == "" || raw == "false" || raw == "null" {
			return Options{NewMap()}
		}
	}
	// A scalar option is cast to an array of one element.
	m := NewMap()
	m.Set("0", DecodeJSON(raw))
	return Options{m}
}

// OptionsFrom wraps a settings array.
func OptionsFrom(m *Map) Options { return Options{m} }

// Map is the settings array itself.
func (o Options) Map() *Map { return o.m }

// Get is ezTOC_Option::get( $key, $default ).
func (o Options) Get(key string, def any) any {
	if v, ok := o.m.Get(key); ok {
		return v
	}
	return def
}

// Has is ezTOC_Option::get( $key ) taken as a boolean.
func (o Options) Has(key string) bool { return Truthy(o.Get(key, false)) }

// Str is ezTOC_Option::get( $key, $default ) as a string.
func (o Options) Str(key string, def any) string { return Str(o.Get(key, def)) }

// Is is `$value == ezTOC_Option::get( $key, $default )`.
func (o Options) Is(key string, def any, value any) bool { return LooseEqual(o.Get(key, def), value) }

func itoa(i int) string { return Str(int64(i)) }

func num(n int64) json.Number { return json.Number(Str(n)) }

func strs(list ...string) []any {
	out := make([]any, len(list))
	for i, s := range list {
		out[i] = s
	}
	return out
}

// Defaults is ezTOC_Option::getDefaults().
func Defaults() *Map {
	m, _ := DecodeJSON(defaultsJSON).(*Map)
	return m
}
