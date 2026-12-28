// SPDX-License-Identifier: AGPL-3.0-or-later

// Package owp is OceanWP 4.3.0's front end: its setup, settings, dynamic
// CSS and templates, written over Host so that they run natively in tests.
package owp

import (
	"math"
	"strconv"
	"strings"
)

// Kind is the type of a PHP value.
type Kind uint8

const (
	Null Kind = iota
	Bool
	Int
	Float
	Str
	Arr
)

// V is a PHP value. An array keeps its keys in order, integer keys written
// in decimal as PHP prints them.
type V struct {
	K Kind
	I int64
	F float64
	S string
	A *Array
}

// Array is a PHP array.
type Array struct {
	Keys []string
	Vals []V
	// next is the key $a[] takes, as PHP keeps it: one past the largest
	// integer key the array has had.
	next int64
}

var none V

func S(s string) V  { return V{K: Str, S: s} }
func I(n int64) V   { return V{K: Int, I: n} }
func F(f float64) V { return V{K: Float, F: f} }

func B(b bool) V {
	if b {
		return V{K: Bool, I: 1}
	}
	return V{K: Bool}
}

// NewArray is an empty PHP array.
func NewArray() V { return V{K: Arr, A: &Array{}} }

// List is a PHP list of strings.
func List(items ...string) V {
	a := NewArray()
	for _, s := range items {
		a.Push(S(s))
	}
	return a
}

// Map builds an array from key, value pairs.
func Map(pairs ...any) V {
	a := NewArray()
	for i := 0; i+1 < len(pairs); i += 2 {
		var v V
		switch x := pairs[i+1].(type) {
		case V:
			v = x
		case string:
			v = S(x)
		case int:
			v = I(int64(x))
		case bool:
			v = B(x)
		case float64:
			v = F(x)
		}
		a.Set(pairs[i].(string), v)
	}
	return a
}

// IsArray is is_array().
func (v V) IsArray() bool { return v.K == Arr }

// Len is count() of an array, 0 for anything else.
func (v V) Len() int {
	if v.K != Arr {
		return 0
	}
	return len(v.A.Keys)
}

func (v V) index(k string) int {
	if v.K != Arr {
		return -1
	}
	for i, key := range v.A.Keys {
		if key == k {
			return i
		}
	}
	return -1
}

// Get is $v[ $k ], null when absent or when v is no array.
func (v V) Get(k string) V {
	if i := v.index(k); i >= 0 {
		return v.A.Vals[i]
	}
	return none
}

// At is Get over a path of keys.
func (v V) At(keys ...string) V {
	for _, k := range keys {
		v = v.Get(k)
	}
	return v
}

// Exists is array_key_exists().
func (v V) Exists(k string) bool { return v.index(k) >= 0 }

// Isset is isset( $v[ $k ] ).
func (v V) Isset(k string) bool { return v.Get(k).K != Null }

// Set is $v[ $k ] = $x on an array.
func (v V) Set(k string, x V) {
	if v.K != Arr {
		return
	}
	if i := v.index(k); i >= 0 {
		v.A.Vals[i] = x
		return
	}
	if n, ok := intKey(k); ok && n >= v.A.next {
		v.A.next = n + 1
	}
	v.A.Keys = append(v.A.Keys, k)
	v.A.Vals = append(v.A.Vals, x)
}

// Push is $v[] = $x.
func (v V) Push(x V) {
	if v.K != Arr {
		return
	}
	v.A.Keys = append(v.A.Keys, strconv.FormatInt(v.A.next, 10))
	v.A.Vals = append(v.A.Vals, x)
	v.A.next++
}

// Unset removes a key.
func (v V) Unset(k string) {
	i := v.index(k)
	if i < 0 {
		return
	}
	v.A.Keys = append(v.A.Keys[:i:i], v.A.Keys[i+1:]...)
	v.A.Vals = append(v.A.Vals[:i:i], v.A.Vals[i+1:]...)
}

// Copy is a PHP array assignment: arrays are values.
func (v V) Copy() V {
	if v.K != Arr {
		return v
	}
	c := V{K: Arr, A: &Array{Keys: append([]string(nil), v.A.Keys...), Vals: make([]V, len(v.A.Vals)), next: v.A.next}}
	for i, x := range v.A.Vals {
		c.A.Vals[i] = x.Copy()
	}
	return c
}

// Values are an array's values in order.
func (v V) Values() []V {
	if v.K != Arr {
		return nil
	}
	return v.A.Vals
}

// It allocates nothing: the collector never frees, and arrays ask often.
func intKey(k string) (int64, bool) {
	digits := k
	if len(digits) > 1 && digits[0] == '-' {
		digits = digits[1:]
	}
	if digits == "" || len(digits) > 19 || (digits[0] == '0' && len(k) > 1) {
		return 0, false
	}
	var n uint64
	for i := 0; i < len(digits); i++ {
		c := digits[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + uint64(c-'0')
	}
	if k[0] == '-' {
		if n > 1<<63 {
			return 0, false
		}
		return -int64(n), true
	}
	if n > 1<<63-1 {
		return 0, false
	}
	return int64(n), true
}

// Empty is PHP's empty().
func Empty(v V) bool { return !Truthy(v) }

// Truthy is PHP's conversion to bool.
func Truthy(v V) bool {
	switch v.K {
	case Bool, Int:
		return v.I != 0
	case Float:
		return v.F != 0
	case Str:
		return v.S != "" && v.S != "0"
	case Arr:
		return len(v.A.Keys) > 0
	}
	return false
}

// String is PHP's conversion to string, as echo prints a value.
func (v V) String() string {
	switch v.K {
	case Bool:
		if v.I != 0 {
			return "1"
		}
		return ""
	case Int:
		return strconv.FormatInt(v.I, 10)
	case Float:
		return floatString(v.F, 14)
	case Str:
		return v.S
	case Arr:
		return "Array"
	}
	return ""
}

// floatString is a float as PHP 8 prints it: (string) with precision 14,
// json_encode() with the shortest digits that read back (prec -1).
func floatString(f float64, prec int) string {
	switch {
	case math.IsInf(f, 1):
		return "INF"
	case math.IsInf(f, -1):
		return "-INF"
	case math.IsNaN(f):
		return "NAN"
	case f == 0:
		if math.Signbit(f) {
			return "-0"
		}
		return "0"
	}
	limit := prec
	if prec < 0 {
		limit = 17
	}
	digits := strconv.FormatFloat(f, 'e', prec-1, 64)
	if prec < 0 {
		digits = strconv.FormatFloat(f, 'e', -1, 64)
	}
	mant, exp, _ := strings.Cut(digits, "e")
	e, _ := strconv.Atoi(exp)
	if strings.Contains(mant, ".") {
		mant = strings.TrimRight(strings.TrimRight(mant, "0"), ".")
	}
	if e < -4 || e >= limit {
		if !strings.Contains(mant, ".") {
			mant += ".0"
		}
		sign := "+"
		if e < 0 {
			sign, e = "-", -e
		}
		return mant + "E" + sign + strconv.Itoa(e)
	}
	neg := strings.HasPrefix(mant, "-")
	mant = strings.TrimPrefix(mant, "-")
	whole := strings.Replace(mant, ".", "", 1)
	var out string
	if e < 0 {
		out = "0." + strings.Repeat("0", -e-1) + whole
	} else if e+1 >= len(whole) {
		out = whole + strings.Repeat("0", e+1-len(whole))
	} else {
		out = whole[:e+1] + "." + whole[e+1:]
	}
	if neg {
		out = "-" + out
	}
	return out
}

// IsNumeric is is_numeric().
func (v V) IsNumeric() bool {
	switch v.K {
	case Int, Float:
		return true
	case Str:
		_, ok := numericString(v.S)
		return ok
	}
	return false
}

// numericString reads a PHP numeric string: leading whitespace, a sign, digits
// with an optional fraction and exponent, trailing whitespace.
func numericString(s string) (float64, bool) {
	t := strings.TrimLeft(s, " \t\n\r\v\f")
	t = strings.TrimRight(t, " \t\n\r\v\f")
	if t == "" {
		return 0, false
	}
	i := 0
	if t[i] == '+' || t[i] == '-' {
		i++
	}
	digits := 0
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i++
		digits++
	}
	if i < len(t) && t[i] == '.' {
		i++
		for i < len(t) && t[i] >= '0' && t[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return 0, false
	}
	if i < len(t) && (t[i] == 'e' || t[i] == 'E') {
		j := i + 1
		if j < len(t) && (t[j] == '+' || t[j] == '-') {
			j++
		}
		k := j
		for k < len(t) && t[k] >= '0' && t[k] <= '9' {
			k++
		}
		if k > j {
			i = k
		}
	}
	if i != len(t) {
		return 0, false
	}
	f, err := strconv.ParseFloat(t, 64)
	if err != nil {
		// Out of range: PHP reads it as INF.
		return f, true
	}
	return f, true
}

// Float is floatval().
func (v V) Float() float64 {
	switch v.K {
	case Bool, Int:
		return float64(v.I)
	case Float:
		return v.F
	case Str:
		return leadingFloat(v.S)
	case Arr:
		if len(v.A.Keys) > 0 {
			return 1
		}
	}
	return 0
}

// Int is intval().
func (v V) Int() int64 {
	switch v.K {
	case Bool, Int:
		return v.I
	case Float:
		return dvalToLval(v.F)
	case Str:
		f := leadingFloat(v.S)
		if strings.ContainsAny(v.S, ".eE") {
			return dvalToLval(f)
		}
		return leadingInt(v.S)
	case Arr:
		if len(v.A.Keys) > 0 {
			return 1
		}
	}
	return 0
}

// dvalToLval is PHP's float to int: truncated, out of range modulo 2^64.
func dvalToLval(f float64) int64 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	if f >= -9.223372036854775808e18 && f < 9.223372036854775808e18 {
		return int64(f)
	}
	const two64 = 18446744073709551616.0
	d := math.Mod(f, two64)
	if d < 0 {
		d += two64
	}
	if d > 9.223372036854775807e18 {
		d -= two64
	}
	return int64(d)
}

func leadingInt(s string) int64 {
	s = strings.TrimLeft(s, " \t\n\r\v\f")
	neg := false
	if s != "" && (s[0] == '-' || s[0] == '+') {
		neg = s[0] == '-'
		s = s[1:]
	}
	var n int64
	for i := 0; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		if n > (math.MaxInt64-9)/10 {
			if neg {
				return math.MinInt64
			}
			return math.MaxInt64
		}
		n = n*10 + int64(s[i]-'0')
	}
	if neg {
		return -n
	}
	return n
}

// leadingFloat is the number at the start of a string, as PHP's arithmetic reads it.
func leadingFloat(s string) float64 {
	t := strings.TrimLeft(s, " \t\n\r\v\f")
	end := 0
	best := 0.0
	for end < len(t) {
		end++
		if f, err := strconv.ParseFloat(t[:end], 64); err == nil {
			best = f
		} else if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			best = f
		}
	}
	return best
}

// Num is a value used in arithmetic: an int stays an int, a numeric string
// becomes the int or float it spells.
func (v V) Num() V {
	switch v.K {
	case Int, Float:
		return v
	case Null:
		return I(0)
	case Bool:
		return I(v.I)
	case Str:
		t := strings.TrimSpace(v.S)
		if n, ok := intKey(strings.TrimPrefix(t, "+")); ok && !strings.ContainsAny(t, ".eE") {
			return I(n)
		}
		return F(leadingFloat(v.S))
	}
	return I(int64(v.Len()))
}

// Loose is PHP 8's == between two values.
func Loose(a, b V) bool {
	if a.K == Str && b.K == Str {
		fa, oka := numericString(a.S)
		fb, okb := numericString(b.S)
		if oka && okb {
			return fa == fb
		}
		return a.S == b.S
	}
	if a.K == Null || b.K == Null {
		if a.K == Null && b.K == Null {
			return true
		}
		other := a
		if a.K == Null {
			other = b
		}
		if other.K == Str {
			return other.S == ""
		}
		return !Truthy(other)
	}
	if a.K == Bool || b.K == Bool {
		return Truthy(a) == Truthy(b)
	}
	if a.K == Arr || b.K == Arr {
		if a.K != Arr || b.K != Arr || a.Len() != b.Len() {
			return false
		}
		for i, k := range a.A.Keys {
			if !b.Exists(k) || !Loose(a.A.Vals[i], b.Get(k)) {
				return false
			}
		}
		return true
	}
	if a.K == Str || b.K == Str {
		s, n := a, b
		if b.K == Str {
			s, n = b, a
		}
		f, ok := numericString(s.S)
		if !ok {
			return s.S == n.String()
		}
		return f == n.Float()
	}
	return a.Float() == b.Float()
}

// Same is PHP's ===.
func Same(a, b V) bool {
	if a.K != b.K {
		return false
	}
	switch a.K {
	case Null:
		return true
	case Bool, Int:
		return a.I == b.I
	case Float:
		return a.F == b.F
	case Str:
		return a.S == b.S
	}
	if a.Len() != b.Len() {
		return false
	}
	for i, k := range a.A.Keys {
		if b.A.Keys[i] != k || !Same(a.A.Vals[i], b.A.Vals[i]) {
			return false
		}
	}
	return true
}

// Is is `$v === $s` for a string.
func (v V) Is(s string) bool { return v.K == Str && v.S == s }

// InArray is in_array( $needle, $haystack, true ) for a string.
func InArray(needle string, haystack V) bool {
	for _, x := range haystack.Values() {
		if x.Is(needle) {
			return true
		}
	}
	return false
}

// Merge is array_merge(): string keys replaced, integer keys renumbered.
func Merge(arrays ...V) V {
	out := NewArray()
	for _, a := range arrays {
		for i, k := range keysOf(a) {
			if _, ok := intKey(k); ok {
				out.Push(a.A.Vals[i])
			} else {
				out.Set(k, a.A.Vals[i])
			}
		}
	}
	return out
}

// ParseArgs is wp_parse_args( $args, $defaults ) of two arrays.
func ParseArgs(args, defaults V) V {
	out := defaults.Copy()
	if out.K != Arr {
		out = NewArray()
	}
	for i, k := range keysOf(args) {
		out.Set(k, args.A.Vals[i])
	}
	return out
}

func keysOf(a V) []string {
	if a.K != Arr {
		return nil
	}
	return a.A.Keys
}
