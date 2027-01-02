// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

const maxDepth = 512

type parser struct {
	s     string
	at    int
	depth int
	// shallow reads past the innerBlocks of the object at the top.
	shallow bool
}

// DecodeJSON is json_decode( $s, true ); ok is false where PHP answers null for an error.
func DecodeJSON(s string) (V, bool) {
	p := parser{s: s}
	v, ok := p.value()
	p.space()
	if !ok || p.at != len(p.s) {
		return none, false
	}
	return v, true
}

// DecodeBlock is DecodeJSON of a parsed block, with its innerBlocks only
// when inner is true: they are read past, and an empty list stands in for
// them, otherwise.
func DecodeBlock(s string, inner bool) (V, bool) {
	p := parser{s: s, shallow: !inner}
	v, ok := p.value()
	p.space()
	if !ok || p.at != len(p.s) {
		return none, false
	}
	return v, true
}

func (p *parser) space() {
	for p.at < len(p.s) && strings.IndexByte(" \t\n\r", p.s[p.at]) >= 0 {
		p.at++
	}
}

func (p *parser) value() (V, bool) {
	p.space()
	if p.at >= len(p.s) {
		return none, false
	}
	switch c := p.s[p.at]; {
	case c == '{' || c == '[':
		return p.composite(c)
	case c == '"':
		s, ok := p.str()
		return S(s), ok
	case p.word("true"):
		return B(true), true
	case p.word("false"):
		return B(false), true
	case p.word("null"):
		return none, true
	}
	return p.number()
}

func (p *parser) word(w string) bool {
	if strings.HasPrefix(p.s[p.at:], w) {
		p.at += len(w)
		return true
	}
	return false
}

func (p *parser) composite(open byte) (V, bool) {
	out := NewArray()
	if p.depth++; p.depth > maxDepth {
		return out, false
	}
	defer func() { p.depth-- }()
	closing := byte(']')
	if open == '{' {
		closing = '}'
	}
	p.at++
	p.space()
	if p.at < len(p.s) && p.s[p.at] == closing {
		p.at++
		return out, true
	}
	for {
		key := ""
		if open == '{' {
			p.space()
			if p.at >= len(p.s) || p.s[p.at] != '"' {
				return out, false
			}
			var ok bool
			if key, ok = p.str(); !ok {
				return out, false
			}
			p.space()
			if p.at >= len(p.s) || p.s[p.at] != ':' {
				return out, false
			}
			p.at++
		}
		if p.shallow && p.depth == 1 && open == '{' && key == "innerBlocks" {
			if !p.skip() {
				return out, false
			}
			out.Set(key, NewArray())
		} else if member, ok := p.value(); !ok {
			return out, false
		} else if open == '{' {
			out.Set(key, member)
		} else {
			out.Push(member)
		}
		p.space()
		if p.at >= len(p.s) {
			return out, false
		}
		switch p.s[p.at] {
		case ',':
			p.at++
		case closing:
			p.at++
			return out, true
		default:
			return out, false
		}
	}
}

// str reads a string. One without escapes is a part of the input, so what
// is kept of a callback's arguments past its return is copied (hs/realloc.go);
// one with escapes is built once at the size it can take at most.
func (p *parser) str() (string, bool) {
	p.at++
	start := p.at
	end := start
	for end < len(p.s) && p.s[end] != '"' && p.s[end] != '\\' && p.s[end] >= 0x20 {
		end++
	}
	if end < len(p.s) && p.s[end] == '"' {
		p.at = end + 1
		s := p.s[start:end]
		return s, utf8.ValidString(s)
	}
	var b strings.Builder
	b.Grow(stringEnd(p.s, start) - start)
	for p.at < len(p.s) {
		c := p.s[p.at]
		switch {
		case c == '"':
			p.at++
			s := b.String()
			return s, utf8.ValidString(s)
		case c < 0x20:
			return "", false
		case c != '\\':
			b.WriteByte(c)
			p.at++
			continue
		}
		if p.at+1 >= len(p.s) {
			return "", false
		}
		e := p.s[p.at+1]
		p.at += 2
		if i := strings.IndexByte(`"\/bfnrt`, e); i >= 0 {
			b.WriteByte("\"\\/\b\f\n\r\t"[i])
			continue
		}
		if e != 'u' {
			return "", false
		}
		r, ok := p.hex4()
		if !ok {
			return "", false
		}
		if r >= 0xd800 && r < 0xdc00 {
			if !strings.HasPrefix(p.s[p.at:], `\u`) {
				return "", false
			}
			p.at += 2
			low, ok := p.hex4()
			if !ok || low < 0xdc00 || low >= 0xe000 {
				return "", false
			}
			r = 0x10000 + (r-0xd800)<<10 + (low - 0xdc00)
		} else if r >= 0xdc00 && r < 0xe000 {
			return "", false
		}
		b.WriteRune(r)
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
func (p *parser) skip() bool {
	p.space()
	if p.at >= len(p.s) {
		return false
	}
	switch c := p.s[p.at]; c {
	case '"':
		end := stringEnd(p.s, p.at+1)
		p.at = end + 1
		return end < len(p.s)
	case '{', '[':
		if p.depth++; p.depth > maxDepth {
			return false
		}
		defer func() { p.depth-- }()
		closing := byte(']')
		if c == '{' {
			closing = '}'
		}
		p.at++
		p.space()
		if p.at < len(p.s) && p.s[p.at] == closing {
			p.at++
			return true
		}
		for {
			if c == '{' {
				if !p.skip() {
					return false
				}
				p.space()
				if p.at >= len(p.s) || p.s[p.at] != ':' {
					return false
				}
				p.at++
			}
			if !p.skip() {
				return false
			}
			p.space()
			if p.at >= len(p.s) {
				return false
			}
			switch p.s[p.at] {
			case ',':
				p.at++
			case closing:
				p.at++
				return true
			default:
				return false
			}
		}
	}
	_, ok := p.value()
	return ok
}

// BlockName is the blockName of a parsed block as JSON, read without
// decoding the rest of it: ok is false where the JSON is no object with
// blockName a string or null.
func BlockName(raw string) (name string, ok bool) {
	p := parser{s: raw}
	p.space()
	if p.at >= len(p.s) || p.s[p.at] != '{' {
		return "", false
	}
	p.at++
	for {
		p.space()
		if p.at >= len(p.s) || p.s[p.at] != '"' {
			return "", false
		}
		key, good := p.str()
		p.space()
		if !good || p.at >= len(p.s) || p.s[p.at] != ':' {
			return "", false
		}
		p.at++
		if key == "blockName" {
			v, good := p.value()
			return v.S, good && (v.K == Str || v.K == Null)
		}
		if !p.skip() {
			return "", false
		}
		p.space()
		if p.at >= len(p.s) || p.s[p.at] != ',' {
			return "", false
		}
		p.at++
	}
}

func (p *parser) hex4() (rune, bool) {
	if p.at+4 > len(p.s) {
		return 0, false
	}
	n, err := strconv.ParseUint(p.s[p.at:p.at+4], 16, 32)
	if err != nil {
		return 0, false
	}
	p.at += 4
	return rune(n), true
}

func (p *parser) number() (V, bool) {
	start := p.at
	if p.at < len(p.s) && p.s[p.at] == '-' {
		p.at++
	}
	digits := func() int {
		from := p.at
		for p.at < len(p.s) && p.s[p.at] >= '0' && p.s[p.at] <= '9' {
			p.at++
		}
		return p.at - from
	}
	whole := p.at
	if digits() == 0 || (p.s[whole] == '0' && p.at-whole > 1) {
		return none, false
	}
	integer := true
	if p.at < len(p.s) && p.s[p.at] == '.' {
		p.at++
		integer = false
		if digits() == 0 {
			return none, false
		}
	}
	if p.at < len(p.s) && (p.s[p.at] == 'e' || p.s[p.at] == 'E') {
		p.at++
		integer = false
		if p.at < len(p.s) && (p.s[p.at] == '+' || p.s[p.at] == '-') {
			p.at++
		}
		if digits() == 0 {
			return none, false
		}
	}
	text := p.s[start:p.at]
	if integer {
		if n, err := strconv.ParseInt(text, 10, 64); err == nil {
			return I(n), true
		}
	}
	f, _ := strconv.ParseFloat(text, 64)
	return F(f), true
}

// EncodeJSON is wp_json_encode( $v, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ):
// a list is a JSON array, any other array an object.
func EncodeJSON(v V) string {
	var b strings.Builder
	encode(&b, v)
	return b.String()
}

func encode(b *strings.Builder, v V) {
	switch v.K {
	case Null:
		b.WriteString("null")
	case Bool:
		if v.I != 0 {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case Int:
		b.WriteString(strconv.FormatInt(v.I, 10))
	case Float:
		if math.IsNaN(v.F) || math.IsInf(v.F, 0) {
			b.WriteString("0")
			return
		}
		b.WriteString(strings.ToLower(floatString(v.F, -1)))
	case Str:
		quoteTo(b, v.S)
	case Arr:
		if isList(v) {
			b.WriteByte('[')
			for i, x := range v.A.Vals {
				if i > 0 {
					b.WriteByte(',')
				}
				encode(b, x)
			}
			b.WriteByte(']')
			return
		}
		b.WriteByte('{')
		for i, k := range v.A.Keys {
			if i > 0 {
				b.WriteByte(',')
			}
			quoteTo(b, k)
			b.WriteByte(':')
			encode(b, v.A.Vals[i])
		}
		b.WriteByte('}')
	}
}

func isList(v V) bool {
	for i, k := range v.A.Keys {
		if k != strconv.Itoa(i) {
			return false
		}
	}
	return true
}

// quoteTo writes s as a JSON string with slashes and unicode unescaped.
func quoteTo(b *strings.Builder, s string) {
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteString(`\t`)
		case c == '\b':
			b.WriteString(`\b`)
		case c == '\f':
			b.WriteString(`\f`)
		case c < 0x20:
			b.WriteString(`\u00`)
			b.WriteByte("0123456789abcdef"[c>>4])
			b.WriteByte("0123456789abcdef"[c&15])
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
}
