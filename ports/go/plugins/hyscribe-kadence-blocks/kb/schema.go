// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import "strings"

// schema is a block's registered attributes, decoded once a request.
func (p *Page) schema(block string) V {
	if s, ok := p.defaults[block]; ok {
		return s
	}
	s, _ := DecodeJSON(schemas[block])
	p.defaults[block] = s
	return s
}

func numericList(v V) bool {
	if v.K != Arr {
		return false
	}
	for _, k := range v.A.Keys {
		if _, ok := intKey(k); !ok {
			return false
		}
	}
	return true
}

// restIsArray is rest_is_array(): a list, or a scalar read as one.
func restIsArray(v V) bool {
	switch v.K {
	case Bool, Int, Float, Str:
		return true
	}
	return numericList(v)
}

func restIsBoolean(v V) bool {
	switch v.K {
	case Bool:
		return true
	case Str:
		switch strings.ToLower(v.S) {
		case "0", "1", "false", "true":
			return true
		}
	case Int:
		return v.I == 0 || v.I == 1
	}
	return false
}

func typeFits(v V, kind string) bool {
	switch kind {
	case "array":
		return restIsArray(v)
	case "object":
		return v.Is("") || v.K == Arr
	case "number":
		return v.K != Bool && v.IsNumeric()
	case "boolean":
		return restIsBoolean(v)
	case "string":
		return v.K == Str
	}
	return true
}

// validFor is rest_validate_value_from_schema() of the types an attribute
// may have, which is all Kadence's block.json files declare.
func validFor(v V, schema V) bool {
	t := schema.Get("type")
	switch t.K {
	case Str:
		return typeFits(v, t.S)
	case Arr:
		for _, kind := range t.Values() {
			if typeFits(v, kind.String()) {
				return true
			}
		}
		return false
	}
	return true
}

// WithDefaults is WP_Block_Type::prepare_attributes_for_render(): the
// attributes a render callback receives, those of the wrong type dropped
// and the missing ones given their defaults.
func (p *Page) WithDefaults(block string, attrs V) V {
	schema := p.schema(block)
	out := NewArray()
	if attrs.K == Arr {
		for i, k := range attrs.A.Keys {
			v := attrs.A.Vals[i]
			if s := schema.Get(k); s.K == Arr && !validFor(v, s) {
				continue
			}
			out.Set(k, v)
		}
	}
	for i, k := range keysOf(schema) {
		s := schema.A.Vals[i]
		if !out.Isset(k) && s.Exists("default") {
			out.Set(k, s.Get("default"))
		}
	}
	return out
}

// registeredDefaults is get_block_default_attributes(): the defaults
// that are not null, through kadence_blocks_block_default_attributes,
// whose callbacks in the plugin give presetDefaults.
func (p *Page) registeredDefaults(block string) V {
	out, _ := DecodeJSON(presetDefaults[block])
	if out.K != Arr {
		out = NewArray()
	}
	if filtered := p.Host.Filter("kadence_blocks_block_default_attributes", out, S("kadence/"+block)); filtered.K == Arr {
		return filtered
	}
	return out
}

// MergeDefaults is get_attributes_with_defaults() of the blocks that
// support merged defaults: a one item list of settings merges key by key.
func (p *Page) MergeDefaults(block string, attrs V) V {
	merged := p.registeredDefaults(block).Copy()
	for i, k := range keysOf(attrs) {
		v := attrs.A.Vals[i]
		have := merged.Get(k)
		if have.K == Arr && have.Len() == 1 && have.Get("0").K == Arr &&
			v.K == Arr && v.Len() == 1 && v.Get("0").K == Arr {
			fresh := have.Copy()
			fresh.Set("0", Merge(have.Get("0"), v.Get("0")))
			merged.Set(k, fresh)
			continue
		}
		merged.Set(k, v)
	}
	return merged
}
