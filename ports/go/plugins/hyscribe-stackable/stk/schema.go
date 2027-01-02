// SPDX-License-Identifier: GPL-3.0-only

package stk

import "strings"

// WordPress's REST schema checks, as WP_REST_Settings_Controller runs them
// on each value it answers, for the keywords the schemas of Stackable's
// settings hold: type (array, object, string, number, boolean), properties,
// additionalProperties and items. Other keywords are not read.

// SettingValue is WP_REST_Settings_Controller::prepare_value(): null for a
// value the schema refuses, else the value sanitized by it.
func SettingValue(v Value, schema Value) Value {
	if !schemaValid(v, schema) {
		return Value{}
	}
	return schemaSanitize(v, schema)
}

func schemaType(schema Value) string {
	if schema.K != Arr {
		return ""
	}
	t, _ := schema.A.Get("type")
	return t.S
}

// schemaChild is $args[ $keyword ][ $name ] when it is a schema, ok false
// when the keyword does not name it.
func schemaChild(schema Value, keyword, name string) (Value, bool) {
	if schema.K != Arr {
		return Value{}, false
	}
	props, ok := schema.A.Get(keyword)
	if !ok || props.K != Arr {
		return Value{}, false
	}
	return props.A.Get(name)
}

// additional is $args['additionalProperties']: set, and false or a schema.
func additional(schema Value) (set, refuse bool, sub Value) {
	if schema.K != Arr {
		return false, false, Value{}
	}
	a, ok := schema.A.Get("additionalProperties")
	if !ok {
		return false, false, Value{}
	}
	return true, a.K == Bool && !a.B, a
}

func scalar(v Value) bool { return v.K == Bool || v.K == Int || v.K == Float || v.K == String }

// parseList is wp_parse_list() of a scalar: preg_split( '/[\s,]+/' ).
func parseList(v Value) *Array {
	out := NewArray()
	for _, part := range strings.FieldsFunc(v.String(), func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\v' || r == '\f' || r == '\r'
	}) {
		out.Append(Str(part))
	}
	return out
}

// numericKeys is wp_is_numeric_array(): an array with no string keys.
func numericKeys(a *Array) bool {
	for i := 0; i < a.Len(); i++ {
		if k, _ := a.At(i); !k.IsInt {
			return false
		}
	}
	return true
}

// sanitizeArray is rest_sanitize_array().
func sanitizeArray(v Value) *Array {
	if scalar(v) {
		return parseList(v)
	}
	out := NewArray()
	if v.K == Arr {
		for _, item := range v.A.Values() {
			out.Append(item)
		}
	}
	return out
}

// sanitizeObject is rest_sanitize_object().
func sanitizeObject(v Value) *Array {
	if v.K != Arr {
		return NewArray()
	}
	return v.A
}

// isBoolean is rest_is_boolean().
func isBoolean(v Value) bool {
	switch v.K {
	case Bool:
		return true
	case String:
		switch strings.ToLower(v.S) {
		case "false", "true", "0", "1":
			return true
		}
	case Int:
		return v.I == 0 || v.I == 1
	}
	return false
}

// schemaValid is rest_validate_value_from_schema() without an error's text.
func schemaValid(v Value, schema Value) bool {
	switch schemaType(schema) {
	case "array":
		if v.K != Arr && !scalar(v) || v.K == Arr && !numericKeys(v.A) {
			return false
		}
		if items, ok := schema.A.Get("items"); ok {
			for _, item := range sanitizeArray(v).Values() {
				if !schemaValid(item, items) {
					return false
				}
			}
		}
		return true
	case "object":
		if v.K != Arr && !(v.K == String && v.S == "") {
			return false
		}
		obj := sanitizeObject(v)
		for i := 0; i < obj.Len(); i++ {
			k, item := obj.At(i)
			if sub, ok := schemaChild(schema, "properties", k.String()); ok {
				if !schemaValid(item, sub) {
					return false
				}
				continue
			}
			if set, refuse, sub := additional(schema); set {
				if refuse || sub.K == Arr && !schemaValid(item, sub) {
					return false
				}
			}
		}
		return true
	case "boolean":
		return isBoolean(v)
	case "number":
		switch v.K {
		case Int, Float:
			return true
		case String:
			_, ok := numeric(v.S)
			return ok
		}
		return false
	case "string":
		return v.K == String
	}
	return true
}

// schemaSanitize is rest_sanitize_value_from_schema().
func schemaSanitize(v Value, schema Value) Value {
	switch schemaType(schema) {
	case "array":
		list := sanitizeArray(v)
		items, ok := schema.A.Get("items")
		if !ok || !items.Truthy() {
			return ArrV(list)
		}
		out := NewArray()
		for _, item := range list.Values() {
			out.Append(schemaSanitize(item, items))
		}
		return ArrV(out)
	case "object":
		obj := sanitizeObject(v)
		out := NewArray()
		for i := 0; i < obj.Len(); i++ {
			k, item := obj.At(i)
			if sub, ok := schemaChild(schema, "properties", k.String()); ok {
				out.SetKey(k, schemaSanitize(item, sub))
				continue
			}
			set, refuse, sub := additional(schema)
			switch {
			case set && refuse:
			case set && sub.K == Arr:
				out.SetKey(k, schemaSanitize(item, sub))
			default:
				out.SetKey(k, item)
			}
		}
		return ArrV(out)
	case "number":
		return Value{K: Float, F: floatval(v)}
	case "boolean":
		if v.K == String && strings.ToLower(v.S) == "false" {
			return Value{K: Bool}
		}
		return Value{K: Bool, B: v.Truthy()}
	case "string":
		return Str(v.String())
	}
	return v
}

// floatval is (float) of a value that is numeric.
func floatval(v Value) float64 {
	if v.K == String {
		f, _ := numeric(v.S)
		return f
	}
	return num(v)
}
