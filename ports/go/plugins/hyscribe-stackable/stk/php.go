// SPDX-License-Identifier: GPL-3.0-only

// Package stk is Stackable's PHP as pure functions over the values the host
// answers. It imports nothing from the SDK, so go test runs it natively.
package stk

import (
	"math"
	"strconv"
	"strings"
)

// Kind is a PHP value's type.
type Kind uint8

const (
	Null Kind = iota
	Bool
	Int
	Float
	String
	Arr
)

// Value is a PHP value. An array keeps its keys in order, as PHP's does.
type Value struct {
	K Kind
	B bool
	I int64
	F float64
	S string
	A *Array
}

type entry struct {
	key Key
	val Value
}

// Key is an array key: an integer or a string, as PHP normalizes it.
type Key struct {
	S     string
	I     int64
	IsInt bool
}

// Array is a PHP array, or a stdClass object when Object is set.
type Array struct {
	entries []entry
	Object  bool
}

func Str(s string) Value  { return Value{K: String, S: s} }
func IntV(n int64) Value  { return Value{K: Int, I: n} }
func ArrV(a *Array) Value { return Value{K: Arr, A: a} }
func NewArray() *Array    { return &Array{} }

// Len is count($a); a nil array has none.
func (a *Array) Len() int {
	if a == nil {
		return 0
	}
	return len(a.entries)
}

// At is the i-th key and value in order.
func (a *Array) At(i int) (Key, Value) { e := a.entries[i]; return e.key, e.val }

// List makes a PHP list of strings.
func List(items ...string) *Array {
	a := NewArray()
	for _, s := range items {
		a.Append(Str(s))
	}
	return a
}

// KeyOf is the key PHP stores for s: a decimal integer in its canonical form
// becomes an integer key.
func KeyOf(s string) Key {
	// Most keys are names: they are kept without trying them as a number,
	// which allocates for each that is none.
	if s == "" || s[0] != '-' && (s[0] < '0' || s[0] > '9') {
		return Key{S: s}
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil && strconv.FormatInt(n, 10) == s {
		return Key{I: n, IsInt: true}
	}
	return Key{S: s}
}

func (k Key) String() string {
	if k.IsInt {
		return strconv.FormatInt(k.I, 10)
	}
	return k.S
}

func (a *Array) find(k Key) int {
	for i, e := range a.entries {
		if e.key == k {
			return i
		}
	}
	return -1
}

// Get is $a[$key]; ok is false when the key is absent.
func (a *Array) Get(key string) (Value, bool) {
	if a == nil {
		return Value{}, false
	}
	if i := a.find(KeyOf(key)); i >= 0 {
		return a.entries[i].val, true
	}
	return Value{}, false
}

// Isset is isset($a[$key]).
func (a *Array) Isset(key string) bool {
	v, ok := a.Get(key)
	return ok && v.K != Null
}

// Set is $a[$key] = $v, keeping the key's place.
func (a *Array) Set(key string, v Value) { a.SetKey(KeyOf(key), v) }

func (a *Array) SetKey(k Key, v Value) {
	if i := a.find(k); i >= 0 {
		a.entries[i].val = v
		return
	}
	a.entries = append(a.entries, entry{k, v})
}

// Append is $a[] = $v.
func (a *Array) Append(v Value) {
	next := int64(0)
	for _, e := range a.entries {
		if e.key.IsInt && e.key.I >= next {
			next = e.key.I + 1
		}
	}
	a.entries = append(a.entries, entry{Key{I: next, IsInt: true}, v})
}

// Copy is PHP's copy on assignment, one level deep, which is all the
// plugin's arrays need.
func (a *Array) Copy() *Array {
	if a == nil {
		return NewArray()
	}
	c := &Array{entries: make([]entry, len(a.entries)), Object: a.Object}
	copy(c.entries, a.entries)
	return c
}

func (a *Array) isList() bool {
	if a.Object {
		return false
	}
	for i, e := range a.entries {
		if !e.key.IsInt || e.key.I != int64(i) {
			return false
		}
	}
	return true
}

// Values is the array's values in order.
func (a *Array) Values() []Value {
	if a == nil {
		return nil
	}
	out := make([]Value, len(a.entries))
	for i, e := range a.entries {
		out[i] = e.val
	}
	return out
}

// Truthy is PHP's boolean conversion.
func (v Value) Truthy() bool {
	switch v.K {
	case Bool:
		return v.B
	case Int:
		return v.I != 0
	case Float:
		return v.F != 0
	case String:
		return v.S != "" && v.S != "0"
	case Arr:
		return v.A.Len() > 0
	}
	return false
}

// String is PHP's string conversion.
func (v Value) String() string {
	switch v.K {
	case Bool:
		if v.B {
			return "1"
		}
		return ""
	case Int:
		return strconv.FormatInt(v.I, 10)
	case Float:
		return floatString(v.F, 'G', 14)
	case String:
		return v.S
	case Arr:
		return "Array"
	}
	return ""
}

func floatString(f float64, format byte, precision int) string {
	switch {
	case math.IsNaN(f):
		return "NAN"
	case math.IsInf(f, 1):
		return "INF"
	case math.IsInf(f, -1):
		return "-INF"
	}
	s := strconv.FormatFloat(f, format, precision, 64)
	if e := strings.IndexAny(s, "eE"); e >= 0 {
		mantissa, exp := s[:e], s[e+1:]
		if !strings.Contains(mantissa, ".") {
			mantissa += ".0"
		}
		sign := "+"
		if exp[0] == '-' || exp[0] == '+' {
			sign, exp = exp[:1], exp[1:]
		}
		return mantissa + s[e:e+1] + sign + strings.TrimLeft(exp, "0")
	}
	return s
}

// numeric is PHP 8's numeric string test: the number and whether s is one.
func numeric(s string) (float64, bool) {
	t := strings.Trim(s, " \t\n\r\v\f")
	if t == "" {
		return 0, false
	}
	body := strings.TrimLeft(t, "+-")
	if len(t)-len(body) > 1 || body == "" || strings.ContainsAny(body, "xXnN_iI") {
		return 0, false
	}
	f, err := strconv.ParseFloat(t, 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); !ok || ne.Err != strconv.ErrRange {
			return 0, false
		}
	}
	return f, true
}

// num is a number's value as a float.
func num(v Value) float64 {
	if v.K == Float {
		return v.F
	}
	return float64(v.I)
}

// Intval is intval() of a value.
func Intval(v Value) int64 {
	switch v.K {
	case Bool:
		if v.B {
			return 1
		}
		return 0
	case Int:
		return v.I
	case Float:
		return floatToInt(v.F)
	case String:
		return stringToInt(v.S)
	case Arr:
		if v.A.Len() > 0 {
			return 1
		}
	}
	return 0
}

func floatToInt(f float64) int64 {
	const two63, two64 = 9223372036854775808.0, 18446744073709551616.0
	switch {
	case math.IsNaN(f) || math.IsInf(f, 0):
		return 0
	case f >= -two63 && f < two63:
		return int64(f)
	}
	// Out of range, PHP wraps modulo 2^64.
	m := math.Mod(f, two64)
	if m < 0 {
		m += two64
	}
	if m >= two63 {
		m -= two64
	}
	return int64(m)
}

// floatToIntCap is a numeric string's float form as (int) takes it: out
// of range saturates.
func floatToIntCap(f float64) int64 {
	switch {
	case math.IsNaN(f) || math.IsInf(f, 0):
		return 0
	case f >= 9223372036854775807.0:
		return math.MaxInt64
	case f <= -9223372036854775808.0:
		return math.MinInt64
	}
	return int64(f)
}

// stringToInt is (int) of a string: its leading number, 0 for none, a
// float form cut toward zero.
func stringToInt(s string) int64 {
	t := strings.TrimLeft(s, " \t\n\r\v\f")
	end := 0
	if end < len(t) && (t[end] == '+' || t[end] == '-') {
		end++
	}
	digits := end
	for end < len(t) && t[end] >= '0' && t[end] <= '9' {
		end++
	}
	intEnd := end
	if end < len(t) && t[end] == '.' {
		end++
		for end < len(t) && t[end] >= '0' && t[end] <= '9' {
			end++
		}
	}
	if end > digits && end < len(t) && (t[end] == 'e' || t[end] == 'E') {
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
	if end == intEnd {
		n, err := strconv.ParseInt(t[:end], 10, 64)
		if err != nil {
			if end == digits {
				return 0
			}
			if t[0] == '-' {
				return -1 << 63
			}
			return 1<<63 - 1
		}
		return n
	}
	f, err := strconv.ParseFloat(t[:end], 64)
	if err != nil && f == 0 {
		return 0
	}
	return floatToIntCap(f)
}

// pairs makes an array of keys and values given in turn.
func pairs(kv ...interface{}) Value {
	a := NewArray()
	for i := 0; i+1 < len(kv); i += 2 {
		a.Set(kv[i].(string), kv[i+1].(Value))
	}
	return ArrV(a)
}

// stripos is stripos( $haystack, $needle ) !== false for a lower case
// needle: PHP folds ASCII letters only, and no copy of the haystack is made,
// as each block's content is looked through.
func stripos(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		j := 0
		for j < len(needle) {
			c := haystack[i+j]
			if 'A' <= c && c <= 'Z' {
				c += 'a' - 'A'
			}
			if c != needle[j] {
				break
			}
			j++
		}
		if j == len(needle) {
			return true
		}
	}
	return false
}
