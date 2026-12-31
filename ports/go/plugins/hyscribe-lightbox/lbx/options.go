// SPDX-License-Identifier: GPL-3.0-only

package lbx

import (
	_ "embed"
	"strconv"
	"strings"
)

// optionsJSON is Firelight Lightbox's array of options as PHP builds it
// (inc/fancybox-options.php), recorded by reference/export.php: the tree
// with none of the options it reads stored, the values those options
// change and the options uninstall.php deletes.
//
//go:embed options.json
var optionsJSON string

// Opts is get_option() of the site's options without a default: ok is false
// for an option that is not stored.
type Opts func(name string) (Value, bool)

// Get is get_option( $name, $def ): false for an empty name, as PHP
// answers whatever the default.
func (o Opts) Get(name string, def Value) Value {
	name = Trim(name)
	if name == "" || name == "0" {
		return Value{K: Bool}
	}
	if v, ok := o(name); ok {
		return v
	}
	return def
}

// GetText is get_option( $name, $def ) of a text default.
func (o Opts) GetText(name, def string) Value { return o.Get(name, Str(def)) }

// GetNoDefault is get_option( $name ), false when not stored.
func (o Opts) GetNoDefault(name string) Value { return o.Get(name, Value{K: Bool}) }

var exported struct {
	tree      *Array
	dynamic   []dynamic
	uninstall []string
}

type dynamic struct {
	option string
	path   []string
	value  Value
}

func init() {
	v, _ := DecodeJSON(optionsJSON, true)
	exported.tree = Path(v, "tree").A
	for _, d := range Path(v, "dynamic").A.Values() {
		var path []string
		for _, p := range Path(d, "path").A.Values() {
			path = append(path, p.S)
		}
		exported.dynamic = append(exported.dynamic, dynamic{option: Path(d, "option").S, path: path, value: Path(d, "value")})
	}
	for _, name := range Path(v, "uninstall").A.Values() {
		exported.uninstall = append(exported.uninstall, name.S)
	}
}

// Uninstalled is the options uninstall.php deletes.
func Uninstalled() []string { return exported.uninstall }

// Tree is $efb_options as fancybox-options.php builds it over the site's
// options: a copy of its own.
func Tree(o Opts) *Array {
	t := DeepCopy(ArrV(exported.tree)).A
	for _, d := range exported.dynamic {
		if !o.GetNoDefault(d.option).Truthy() {
			continue
		}
		at := t
		for _, k := range d.path[:len(d.path)-1] {
			at = Path(ArrV(at), k).A
		}
		at.Set(d.path[len(d.path)-1], d.value)
	}
	return t
}

// DeepCopy is PHP's copy on assignment of a whole array.
func DeepCopy(v Value) Value {
	if v.K != Arr {
		return v
	}
	c := &Array{Object: v.A.Object}
	for i := 0; i < v.A.Len(); i++ {
		k, item := v.A.At(i)
		c.SetKey(k, DeepCopy(item))
	}
	return ArrV(c)
}

// Path is $v[$k1][$k2]..., null where a key is missing.
func Path(v Value, keys ...string) Value {
	for _, k := range keys {
		if v.K != Arr {
			return Value{}
		}
		v, _ = v.A.Get(k)
	}
	return v
}

// Isset is isset( $v[$k1]...[$kn] ).
func Isset(v Value, keys ...string) bool { return Path(v, keys...).K != Null }

// Has is array_key_exists( $key, $v ) for an array.
func Has(v Value, key string) bool {
	if v.K != Arr {
		return false
	}
	_, ok := v.A.Get(key)
	return ok
}

// Trim is trim() with its default characters.
func Trim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0b") }

// numeric parses a PHP 8 numeric string: leading and trailing whitespace,
// a sign, digits with an optional fraction and exponent. It answers the
// value, whether the string is numeric and whether it is an integer.
func numeric(s string) (float64, bool, bool) {
	t := strings.Trim(s, " \t\n\r\v\f")
	if t == "" {
		return 0, false, false
	}
	i := 0
	if t[i] == '+' || t[i] == '-' {
		i++
	}
	digits, frac := 0, false
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i++
		digits++
	}
	if i < len(t) && t[i] == '.' {
		frac = true
		i++
		for i < len(t) && t[i] >= '0' && t[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return 0, false, false
	}
	if i < len(t) && (t[i] == 'e' || t[i] == 'E') {
		j := i + 1
		if j < len(t) && (t[j] == '+' || t[j] == '-') {
			j++
		}
		if j < len(t) && t[j] >= '0' && t[j] <= '9' {
			for j < len(t) && t[j] >= '0' && t[j] <= '9' {
				j++
			}
			i, frac = j, true
		}
	}
	if i != len(t) {
		return 0, false, false
	}
	// The syntax is checked above: a range error is PHP's 0 or INF.
	f, _ := strconv.ParseFloat(t, 64)
	if !frac {
		if _, err := strconv.ParseInt(t, 10, 64); err != nil {
			// Past the integers: a float.
			frac = true
		}
	}
	return f, true, !frac
}

// IsNumeric is is_numeric().
func IsNumeric(v Value) bool {
	switch v.K {
	case Int, Float:
		return true
	case String:
		_, ok, _ := numeric(v.S)
		return ok
	}
	return false
}

// LooseEq is PHP 8's $v == $s for a string $s.
func LooseEq(v Value, s string) bool {
	switch v.K {
	case Null:
		return s == ""
	case Bool:
		return v.B == Str(s).Truthy()
	case Int, Float:
		if f, ok, _ := numeric(s); ok {
			if v.K == Int {
				return float64(v.I) == f
			}
			return v.F == f
		}
		return v.String() == s
	case String:
		a, okA, _ := numeric(v.S)
		b, okB, _ := numeric(s)
		if okA && okB {
			return a == b
		}
		return v.S == s
	}
	return false
}

// Empty is empty().
func Empty(v Value) bool { return !v.Truthy() }

// Floatval is (float) of a value.
func Floatval(v Value) float64 {
	switch v.K {
	case Bool:
		if v.B {
			return 1
		}
	case Int:
		return float64(v.I)
	case Float:
		return v.F
	case String:
		return stringToFloat(v.S)
	case Arr:
		if v.A.Len() > 0 {
			return 1
		}
	}
	return 0
}

// stringToFloat is (float) of a string: its leading number, 0 for none.
func stringToFloat(s string) float64 {
	t := strings.TrimLeft(s, " \t\n\r\v\f")
	end := 0
	if end < len(t) && (t[end] == '+' || t[end] == '-') {
		end++
	}
	digits := 0
	for end < len(t) && t[end] >= '0' && t[end] <= '9' {
		end++
		digits++
	}
	if end < len(t) && t[end] == '.' {
		end++
		for end < len(t) && t[end] >= '0' && t[end] <= '9' {
			end++
			digits++
		}
	}
	if digits == 0 {
		return 0
	}
	if end < len(t) && (t[end] == 'e' || t[end] == 'E') {
		e := end + 1
		if e < len(t) && (t[e] == '+' || t[e] == '-') {
			e++
		}
		if e < len(t) && t[e] >= '0' && t[e] <= '9' {
			for e < len(t) && t[e] >= '0' && t[e] <= '9' {
				e++
			}
			end = e
		}
	}
	f, _ := strconv.ParseFloat(t[:end], 64)
	return f
}
