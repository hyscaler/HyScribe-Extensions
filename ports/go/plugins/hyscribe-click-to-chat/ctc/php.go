// SPDX-License-Identifier: AGPL-3.0-or-later

// Package ctc is Click to Chat's PHP as pure functions over the values the
// host answers. It imports nothing from the SDK, so go test runs it natively.
package ctc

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

// KeyOf is the key PHP stores for s: a decimal integer in its canonical form
// becomes an integer key.
func KeyOf(s string) Key {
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

// Delete is unset( $a[$key] ).
func (a *Array) Delete(key string) {
	if i := a.find(KeyOf(key)); i >= 0 {
		a.entries = append(a.entries[:i:i], a.entries[i+1:]...)
	}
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
	// JSON gives no NAN, but 1e400 is INF.
	switch {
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
