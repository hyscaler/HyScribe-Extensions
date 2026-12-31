// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Truthy is PHP's boolean cast of a value decoded from JSON.
func Truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != "" && x != "0"
	case float64:
		return x != 0
	case int64:
		return x != 0
	case int:
		return x != 0
	case json.Number:
		f, err := x.Float64()
		return err != nil || f != 0
	case []any:
		return len(x) > 0
	case *Map:
		return x.Len() > 0
	}
	return true
}

// Str is PHP's string cast of a scalar decoded from JSON.
func Str(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case bool:
		if x {
			return "1"
		}
		return ""
	case string:
		return x
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1e15 {
			return strconv.FormatInt(int64(x), 10)
		}
		f := strconv.FormatFloat(x, 'G', 14, 64)
		if m, e, ok := strings.Cut(f, "E"); ok && !strings.Contains(m, ".") {
			f = m + ".0E" + e
		}
		return f
	case int64:
		return strconv.FormatInt(x, 10)
	case int:
		return strconv.Itoa(x)
	case json.Number:
		if strings.ContainsAny(x.String(), ".eE") {
			f, _ := x.Float64()
			return Str(f)
		}
		return x.String()
	}
	return "Array"
}

// Int is PHP's integer cast: a string's leading number, truncated.
func Int(v any) int64 {
	switch x := v.(type) {
	case bool:
		if x {
			return 1
		}
		return 0
	case float64:
		return int64(x)
	case int64:
		return x
	case int:
		return int64(x)
	case json.Number:
		return Int(x.String())
	case string:
		f, ok := leadingNumber(x)
		if !ok {
			return 0
		}
		if f >= math.MaxInt64 || f <= math.MinInt64 {
			return 0
		}
		return int64(f)
	}
	if Truthy(v) {
		return 1
	}
	return 0
}

// leadingNumber is the number a string starts with, as PHP reads one
// after leading white space: digits, a fraction and an exponent.
func leadingNumber(s string) (float64, bool) {
	s = strings.TrimLeft(s, " \t\n\r\v\f")
	end := 0
	if end < len(s) && (s[end] == '-' || s[end] == '+') {
		end++
	}
	digits := 0
	for end < len(s) && isDigit(s[end]) {
		end++
		digits++
	}
	if end < len(s) && s[end] == '.' {
		j := end + 1
		for j < len(s) && isDigit(s[j]) {
			j++
			digits++
		}
		end = j
	}
	if digits == 0 {
		return 0, false
	}
	if end < len(s) && (s[end] == 'e' || s[end] == 'E') {
		j := end + 1
		if j < len(s) && (s[j] == '-' || s[j] == '+') {
			j++
		}
		if j < len(s) && isDigit(s[j]) {
			for j < len(s) && isDigit(s[j]) {
				j++
			}
			end = j
		}
	}
	f, _ := strconv.ParseFloat(s[:end], 64)
	return f, true
}

// numeric is PHP 8's is_numeric() of a string: a whole number with
// optional white space around it.
func numeric(s string) (float64, bool) {
	t := strings.Trim(s, " \t\n\r\v\f")
	f, ok := leadingNumber(t)
	if !ok {
		return 0, false
	}
	i := 0
	if t[i] == '+' || t[i] == '-' {
		i++
	}
	for i < len(t) && (isDigit(t[i]) || t[i] == '.') {
		i++
	}
	if i < len(t) && (t[i] == 'e' || t[i] == 'E') {
		j := i + 1
		if j < len(t) && (t[j] == '+' || t[j] == '-') {
			j++
		}
		k := j
		for k < len(t) && isDigit(t[k]) {
			k++
		}
		if k > j {
			i = k
		}
	}
	return f, i == len(t) && strings.Count(t, ".") <= 1
}

func number(v any) (float64, bool) {
	switch x := v.(type) {
	case nil:
		return 0, true
	case bool:
		if x {
			return 1, true
		}
		return 0, true
	case float64:
		return x, true
	case int64:
		return float64(x), true
	case int:
		return float64(x), true
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	case string:
		return numeric(x)
	}
	return 0, false
}

// compare is PHP 8's `$a <=> $b` for a number b: null and booleans as
// booleans, an array above any number, a string that is not numeric
// against the number's text.
func compare(a any, b float64) int {
	sign := func(d float64) int {
		switch {
		case d > 0:
			return 1
		case d < 0:
			return -1
		}
		return 0
	}
	switch x := a.(type) {
	case nil, bool:
		ta, tb := Truthy(a), b != 0
		if ta == tb {
			return 0
		}
		if ta {
			return 1
		}
		return -1
	case string:
		if f, ok := numeric(x); ok {
			return sign(f - b)
		}
		return strings.Compare(x, strconv.FormatFloat(b, 'f', -1, 64))
	}
	if f, ok := number(a); ok {
		return sign(f - b)
	}
	return 1
}

// InArray is in_array( $needle, $list, true ) of an integer or a string.
func InArray(needle any, list any) bool {
	for _, v := range Values(list) {
		if sameValue(needle, v) {
			return true
		}
	}
	return false
}

func sameValue(a, b any) bool {
	switch x := a.(type) {
	case string:
		y, ok := b.(string)
		return ok && x == y
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	}
	fa, oka := a.(json.Number)
	fb, okb := b.(json.Number)
	return oka && okb && fa == fb
}

// Values are an array's values in order; nothing for a scalar.
func Values(v any) []any {
	switch x := v.(type) {
	case []any:
		return x
	case *Map:
		out := make([]any, 0, len(x.keys))
		for _, k := range x.keys {
			out = append(out, x.vals[k])
		}
		return out
	}
	return nil
}

// IsArray is is_array().
func IsArray(v any) bool {
	switch v.(type) {
	case []any, *Map:
		return true
	}
	return false
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

func isAlpha(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

func isWord(c byte) bool { return isDigit(c) || isAlpha(c) || c == '_' }

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

// Trim is PHP's trim().
func Trim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0b") }

// Map is a PHP array with string keys in their order, as decoded from a
// JSON object.
type Map struct {
	keys []string
	vals map[string]any
}

// NewMap is an empty array.
func NewMap() *Map { return &Map{vals: map[string]any{}} }

// Get is $a[ $key ] and whether it is set.
func (m *Map) Get(key string) (any, bool) {
	if m == nil {
		return nil, false
	}
	v, ok := m.vals[key]
	return v, ok
}

// Set is $a[ $key ] = $v.
func (m *Map) Set(key string, v any) {
	if _, ok := m.vals[key]; !ok {
		m.keys = append(m.keys, key)
	}
	m.vals[key] = v
}

// Keys are the keys in order.
func (m *Map) Keys() []string { return append([]string(nil), m.keys...) }

// Len is count().
func (m *Map) Len() int { return len(m.keys) }

// Copy is a shallow copy.
func (m *Map) Copy() *Map {
	c := NewMap()
	for _, k := range m.keys {
		c.Set(k, m.vals[k])
	}
	return c
}

// DecodeJSON decodes a JSON value as PHP's json_decode( $raw, true ) gives
// it, objects as *Map in their order and numbers as json.Number; nil for
// text that is not JSON.
func DecodeJSON(raw string) any {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	v, err := decodeValue(dec)
	if err != nil {
		return nil
	}
	if _, err := dec.Token(); err == nil {
		return nil
	}
	return v
}

func decodeValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		if t == '[' {
			list := []any{}
			for dec.More() {
				v, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				list = append(list, v)
			}
			_, err := dec.Token()
			return list, err
		}
		m := NewMap()
		for dec.More() {
			k, err := dec.Token()
			if err != nil {
				return nil, err
			}
			v, err := decodeValue(dec)
			if err != nil {
				return nil, err
			}
			m.Set(k.(string), v)
		}
		_, err := dec.Token()
		return m, err
	}
	return tok, nil
}

// EncodeJSON is wp_json_encode() of a value of this package: slashes and
// non-ASCII escaped, arrays with keys 0..n-1 as lists.
func EncodeJSON(v any) string {
	var b strings.Builder
	encode(&b, v)
	return b.String()
}

func encode(b *strings.Builder, v any) {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case string:
		b.WriteString(JSONString(x))
	case int:
		b.WriteString(strconv.Itoa(x))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case json.Number:
		b.WriteString(x.String())
	case float64:
		// A float keeps its fraction, so PHP stores a float again.
		f := strconv.FormatFloat(x, 'f', -1, 64)
		if !strings.Contains(f, ".") {
			f += ".0"
		}
		b.WriteString(f)
	case []any:
		b.WriteByte('[')
		for i, e := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			encode(b, e)
		}
		b.WriteByte(']')
	case *Map:
		if x.isList() {
			encode(b, Values(x))
			return
		}
		b.WriteByte('{')
		for i, k := range x.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(JSONString(k))
			b.WriteByte(':')
			encode(b, x.vals[k])
		}
		b.WriteByte('}')
	default:
		b.WriteString("null")
	}
}

func (m *Map) isList() bool {
	for i, k := range m.keys {
		if k != strconv.Itoa(i) {
			return false
		}
	}
	return true
}

// JSONString is a JSON string as wp_json_encode() writes it by default:
// slashes and non-ASCII escaped, each byte that is not UTF-8 as `?`.
func JSONString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i, r := range s {
		switch {
		case r == utf8.RuneError && !strings.HasPrefix(s[i:], "\uFFFD"):
			b.WriteByte('?')
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '/':
			b.WriteString(`\/`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\f':
			b.WriteString(`\f`)
		case r < 0x20 || r >= 0x80:
			if r > 0xffff {
				r -= 0x10000
				b.WriteString(hex4(0xd800 + (r >> 10)))
				b.WriteString(hex4(0xdc00 + (r & 0x3ff)))
			} else {
				b.WriteString(hex4(r))
			}
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func hex4(r rune) string {
	const digits = "0123456789abcdef"
	return `\u` + string([]byte{digits[r>>12&15], digits[r>>8&15], digits[r>>4&15], digits[r&15]})
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
