// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// maxDepth is json_decode()'s default depth: deeper input decodes to null.
const maxDepth = 512

// DecodeJSON is json_decode( $s, $assoc ): ok is false where PHP answers
// null for an error. Objects become arrays, marked as objects unless assoc.
func DecodeJSON(s string, assoc bool) (Value, bool) {
	if !utf8.ValidString(s) {
		return Value{}, false
	}
	d := decoder{s: s, assoc: assoc}
	d.space()
	v, ok := d.value(1)
	if !ok {
		return Value{}, false
	}
	d.space()
	if d.i != len(d.s) {
		return Value{}, false
	}
	return v, true
}

type decoder struct {
	s     string
	i     int
	assoc bool
}

func (d *decoder) space() {
	for d.i < len(d.s) && strings.IndexByte(" \t\n\r", d.s[d.i]) >= 0 {
		d.i++
	}
}

func (d *decoder) literal(word string) bool {
	if strings.HasPrefix(d.s[d.i:], word) {
		d.i += len(word)
		return true
	}
	return false
}

func (d *decoder) value(depth int) (Value, bool) {
	if d.i >= len(d.s) {
		return Value{}, false
	}
	switch c := d.s[d.i]; {
	case c == '{' || c == '[':
		if depth >= maxDepth {
			return Value{}, false
		}
		return d.container(depth)
	case c == '"':
		s, ok := d.str()
		return Str(s), ok
	case d.literal("true"):
		return Value{K: Bool, B: true}, true
	case d.literal("false"):
		return Value{K: Bool}, true
	case d.literal("null"):
		return Value{}, true
	case c == '-' || c >= '0' && c <= '9':
		return d.number()
	}
	return Value{}, false
}

func (d *decoder) container(depth int) (Value, bool) {
	object := d.s[d.i] == '{'
	closing := byte(']')
	if object {
		closing = '}'
	}
	d.i++
	a := &Array{Object: object && !d.assoc}
	d.space()
	if d.i < len(d.s) && d.s[d.i] == closing {
		d.i++
		return ArrV(a), true
	}
	for {
		d.space()
		var key string
		if object {
			if d.i >= len(d.s) || d.s[d.i] != '"' {
				return Value{}, false
			}
			k, ok := d.str()
			if !ok {
				return Value{}, false
			}
			key = k
			d.space()
			if d.i >= len(d.s) || d.s[d.i] != ':' {
				return Value{}, false
			}
			d.i++
			d.space()
		}
		v, ok := d.value(depth + 1)
		if !ok {
			return Value{}, false
		}
		switch {
		case !object:
			a.Append(v)
		case a.Object:
			a.SetKey(Key{S: key}, v)
		default:
			a.Set(key, v)
		}
		d.space()
		if d.i >= len(d.s) {
			return Value{}, false
		}
		switch d.s[d.i] {
		case ',':
			d.i++
		case closing:
			d.i++
			return ArrV(a), true
		default:
			return Value{}, false
		}
	}
}

func (d *decoder) number() (Value, bool) {
	start := d.i
	if d.s[d.i] == '-' {
		d.i++
	}
	digits := func() int {
		n := 0
		for d.i < len(d.s) && d.s[d.i] >= '0' && d.s[d.i] <= '9' {
			d.i++
			n++
		}
		return n
	}
	if d.i < len(d.s) && d.s[d.i] == '0' {
		d.i++
	} else if digits() == 0 {
		return Value{}, false
	}
	isFloat := false
	if d.i < len(d.s) && d.s[d.i] == '.' {
		d.i++
		if digits() == 0 {
			return Value{}, false
		}
		isFloat = true
	}
	if d.i < len(d.s) && (d.s[d.i] == 'e' || d.s[d.i] == 'E') {
		d.i++
		if d.i < len(d.s) && (d.s[d.i] == '+' || d.s[d.i] == '-') {
			d.i++
		}
		if digits() == 0 {
			return Value{}, false
		}
		isFloat = true
	}
	text := d.s[start:d.i]
	if !isFloat {
		if n, err := strconv.ParseInt(text, 10, 64); err == nil {
			return IntV(n), true
		}
	}
	f, _ := strconv.ParseFloat(text, 64)
	return Value{K: Float, F: f}, true
}

func hex4(s string) (rune, bool) {
	if len(s) < 4 {
		return 0, false
	}
	n, err := strconv.ParseUint(s[:4], 16, 32)
	return rune(n), err == nil
}

// str reads a string. One without escapes is a part of the input, which a
// component's memory never reuses; one with escapes is built once at the
// size it can take at most.
func (d *decoder) str() (string, bool) {
	d.i++
	start, end := d.i, d.i
	for end < len(d.s) && d.s[end] != '"' && d.s[end] != '\\' && d.s[end] >= 0x20 {
		end++
	}
	if end < len(d.s) && d.s[end] == '"' {
		d.i = end + 1
		return d.s[start:end], true
	}
	var b strings.Builder
	b.Grow(stringEnd(d.s, start) - start)
	for d.i < len(d.s) {
		c := d.s[d.i]
		switch {
		case c == '"':
			d.i++
			return b.String(), true
		case c < 0x20:
			return "", false
		case c != '\\':
			b.WriteByte(c)
			d.i++
			continue
		}
		d.i++
		if d.i >= len(d.s) {
			return "", false
		}
		e := d.s[d.i]
		d.i++
		switch e {
		case '"', '\\', '/':
			b.WriteByte(e)
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'u':
			r, ok := hex4(d.s[d.i:])
			if !ok {
				return "", false
			}
			d.i += 4
			if utf16.IsSurrogate(r) {
				if r >= 0xDC00 || !strings.HasPrefix(d.s[d.i:], `\u`) {
					return "", false
				}
				low, ok := hex4(d.s[d.i+2:])
				if !ok || low < 0xDC00 || low > 0xDFFF {
					return "", false
				}
				d.i += 6
				r = utf16.DecodeRune(r, low)
			}
			b.WriteRune(r)
		default:
			return "", false
		}
	}
	return "", false
}

// stringEnd is where the string whose text starts at from ends: its closing
// quote, or the end of s. Its text decodes to no more bytes than that.
func stringEnd(s string, from int) int {
	for i := from; i < len(s); i++ {
		switch s[i] {
		case '"':
			return i
		case '\\':
			i++
		}
	}
	return len(s)
}

// skip passes over a value without keeping it: false where it is malformed.
func (d *decoder) skip(depth int) bool {
	if d.i >= len(d.s) {
		return false
	}
	c := d.s[d.i]
	switch {
	case c == '"':
		end := stringEnd(d.s, d.i+1)
		d.i = end + 1
		return end < len(d.s)
	case c != '{' && c != '[':
		_, ok := d.value(depth)
		return ok
	case depth >= maxDepth:
		return false
	}
	closing := byte(']')
	if c == '{' {
		closing = '}'
	}
	d.i++
	d.space()
	if d.i < len(d.s) && d.s[d.i] == closing {
		d.i++
		return true
	}
	for {
		d.space()
		if c == '{' {
			if d.i >= len(d.s) || d.s[d.i] != '"' || !d.skip(depth+1) {
				return false
			}
			d.space()
			if d.i >= len(d.s) || d.s[d.i] != ':' {
				return false
			}
			d.i++
			d.space()
		}
		if !d.skip(depth + 1) {
			return false
		}
		d.space()
		if d.i >= len(d.s) {
			return false
		}
		switch d.s[d.i] {
		case ',':
			d.i++
		case closing:
			d.i++
			return true
		default:
			return false
		}
	}
}

// DecodeBlock is json_decode( $s, true ) of a parsed block as a
// render_block filter reads it: its blockName and attrs, and with deep its
// innerBlocks read the same way. Its innerHTML and innerContent, which hold
// the markup of every block inside it, are left out, as is anything else.
// ok is false for JSON that is not UTF-8 or not one object, or whose parts
// it reads are malformed; what it skips is only checked for its shape.
func DecodeBlock(s string, deep bool) (Value, bool) {
	if !utf8.ValidString(s) {
		return Value{}, false
	}
	d := decoder{s: s, assoc: true}
	d.space()
	v, ok := d.block(1, deep)
	d.space()
	if !ok || d.i != len(d.s) {
		return Value{}, false
	}
	return v, true
}

func (d *decoder) block(depth int, deep bool) (Value, bool) {
	if d.i >= len(d.s) || d.s[d.i] != '{' {
		return Value{}, false
	}
	if depth >= maxDepth {
		return Value{}, false
	}
	d.i++
	a := NewArray()
	d.space()
	if d.i < len(d.s) && d.s[d.i] == '}' {
		d.i++
		return ArrV(a), true
	}
	for {
		d.space()
		if d.i >= len(d.s) || d.s[d.i] != '"' {
			return Value{}, false
		}
		key, ok := d.str()
		d.space()
		if !ok || d.i >= len(d.s) || d.s[d.i] != ':' {
			return Value{}, false
		}
		d.i++
		d.space()
		switch {
		case key == "blockName" || key == "attrs":
			var v Value
			if v, ok = d.value(depth + 1); ok {
				a.Set(key, v)
			}
		case key == "innerBlocks" && deep:
			var v Value
			if v, ok = d.blocks(depth + 1); ok {
				a.Set(key, v)
			}
		default:
			ok = d.skip(depth + 1)
		}
		if !ok {
			return Value{}, false
		}
		d.space()
		if d.i >= len(d.s) {
			return Value{}, false
		}
		switch d.s[d.i] {
		case ',':
			d.i++
		case '}':
			d.i++
			return ArrV(a), true
		default:
			return Value{}, false
		}
	}
}

// blocks reads innerBlocks: a list of blocks, or any other value as it is.
func (d *decoder) blocks(depth int) (Value, bool) {
	if d.i >= len(d.s) || d.s[d.i] != '[' {
		return d.value(depth)
	}
	if depth >= maxDepth {
		return Value{}, false
	}
	d.i++
	a := NewArray()
	d.space()
	if d.i < len(d.s) && d.s[d.i] == ']' {
		d.i++
		return ArrV(a), true
	}
	for {
		d.space()
		var v Value
		var ok bool
		if d.i < len(d.s) && d.s[d.i] == '{' {
			v, ok = d.block(depth+1, true)
		} else {
			v, ok = d.value(depth + 1)
		}
		if !ok {
			return Value{}, false
		}
		a.Append(v)
		d.space()
		if d.i >= len(d.s) {
			return Value{}, false
		}
		switch d.s[d.i] {
		case ',':
			d.i++
		case ']':
			d.i++
			return ArrV(a), true
		default:
			return Value{}, false
		}
	}
}

// The json_encode() flags this port uses.
const (
	UnescapedSlashes = 64
	UnescapedUnicode = 256
)

// EncodeJSON is json_encode( $v ) with no flags: slashes and every
// character past ASCII escaped. ok is false where PHP answers false, for
// a string that is not UTF-8.
func EncodeJSON(v Value) (string, bool) { return EncodeJSONFlags(v, 0) }

// EncodeJSONFlags is json_encode( $v, $flags ) of UnescapedSlashes and
// UnescapedUnicode.
func EncodeJSONFlags(v Value, flags int) (string, bool) {
	var b strings.Builder
	if !encode(&b, v, 0, flags) {
		return "", false
	}
	return b.String(), true
}

func encode(b *strings.Builder, v Value, depth, flags int) bool {
	switch v.K {
	case Null:
		b.WriteString("null")
	case Bool:
		if v.B {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case Int:
		b.WriteString(strconv.FormatInt(v.I, 10))
	case Float:
		if math.IsNaN(v.F) || math.IsInf(v.F, 0) {
			return false
		}
		b.WriteString(jsonFloat(v.F))
	case String:
		return encodeString(b, v.S, flags)
	case Arr:
		if depth >= maxDepth {
			return false
		}
		list := v.A.isList()
		open, closing := byte('{'), byte('}')
		if list {
			open, closing = '[', ']'
		}
		b.WriteByte(open)
		for i := 0; i < v.A.Len(); i++ {
			if i > 0 {
				b.WriteByte(',')
			}
			k, val := v.A.At(i)
			if !list {
				if !encodeString(b, k.String(), flags) {
					return false
				}
				b.WriteByte(':')
			}
			if !encode(b, val, depth+1, flags) {
				return false
			}
		}
		b.WriteByte(closing)
	}
	return true
}

// jsonFloat is a float as json_encode() writes it with serialize_precision
// -1: the shortest digits, in exponent form past 17 digits or below 0.0001.
func jsonFloat(f float64) string {
	e := strconv.FormatFloat(f, 'e', -1, 64)
	exp, _ := strconv.Atoi(e[strings.IndexByte(e, 'e')+1:])
	if exp+1 < -3 || exp+1 > 17 {
		return floatString(f, 'e', -1)
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

const hexDigits = "0123456789abcdef"

func encodeString(b *strings.Builder, s string, flags int) bool {
	if !utf8.ValidString(s) {
		return false
	}
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '/' && flags&UnescapedSlashes != 0:
			b.WriteByte('/')
		case r == '"' || r == '\\' || r == '/':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r == '\b':
			b.WriteString(`\b`)
		case r == '\f':
			b.WriteString(`\f`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r > 0x7f && flags&UnescapedUnicode != 0 && r != 0x2028 && r != 0x2029:
			b.WriteRune(r)
		case r < 0x20 || r > 0x7f:
			if r > 0xFFFF {
				hi, lo := utf16.EncodeRune(r)
				writeU(b, hi)
				writeU(b, lo)
			} else {
				writeU(b, r)
			}
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return true
}

func writeU(b *strings.Builder, r rune) {
	b.WriteString(`\u`)
	for shift := 12; shift >= 0; shift -= 4 {
		b.WriteByte(hexDigits[(r>>uint(shift))&15])
	}
}
