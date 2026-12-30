// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// maxDepth is json_decode()'s default depth: deeper input decodes to null.
const maxDepth = 512

// DecodeJSON is json_decode( $s, true ): ok is false where PHP answers
// null for an error. Objects become arrays.
func DecodeJSON(s string) (Value, bool) { return decodeJSON(s, false) }

// DecodeObjects is json_decode( $s ): objects stay objects.
func DecodeObjects(s string) (Value, bool) { return decodeJSON(s, true) }

func decodeJSON(s string, objects bool) (Value, bool) {
	if !utf8.ValidString(s) {
		return Value{}, false
	}
	d := decoder{s: s, objects: objects}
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
	s       string
	i       int
	objects bool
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
	a := &Array{Obj: object && d.objects}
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
		if object {
			a.Set(key, v)
		} else {
			a.Append(v)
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

func (d *decoder) str() (string, bool) {
	d.i++
	var b strings.Builder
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

// EncodeJSON is json_encode( $v ) with no flags; ok is false where PHP
// answers false, for a string that is not UTF-8.
func EncodeJSON(v Value) (string, bool) {
	var b strings.Builder
	if !encode(&b, v, 0, "") {
		return "", false
	}
	return b.String(), true
}

// EncodePretty is json_encode( $v, JSON_PRETTY_PRINT ).
func EncodePretty(v Value) (string, bool) {
	var b strings.Builder
	if !encode(&b, v, 0, "\n") {
		return "", false
	}
	return b.String(), true
}

// encode writes v; pretty is empty, or the line break and indent before
// v's own items.
func encode(b *strings.Builder, v Value, depth int, pretty string) bool {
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
		return encodeString(b, v.S)
	case Arr:
		if depth >= maxDepth {
			return false
		}
		list := !v.A.Obj && v.A.isList()
		open, closing := byte('{'), byte('}')
		if list {
			open, closing = '[', ']'
		}
		inner, colon := pretty, ":"
		if pretty != "" {
			inner, colon = pretty+"    ", ": "
		}
		b.WriteByte(open)
		for i := 0; i < v.A.Len(); i++ {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(inner)
			k, val := v.A.At(i)
			if !list {
				if !encodeString(b, k.String()) {
					return false
				}
				b.WriteString(colon)
			}
			if !encode(b, val, depth+1, inner) {
				return false
			}
		}
		if v.A.Len() > 0 {
			b.WriteString(pretty)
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

func encodeString(b *strings.Builder, s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	b.WriteByte('"')
	for _, r := range s {
		switch {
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
