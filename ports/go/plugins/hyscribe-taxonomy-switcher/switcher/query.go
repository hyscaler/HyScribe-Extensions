// SPDX-License-Identifier: AGPL-3.0-or-later

package switcher

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Query is `$_GET`, each value as text.
type Query map[string]string

// ParseQuery reads `$_GET` as the host gives it, a JSON object: strings as
// they are, numbers written out, anything else (arrays, objects, booleans,
// null) left out. Anything but one well formed object is an empty query.
// It reads only what the host sends, so `encoding/json` and its size stay
// out of the component.
func ParseQuery(getJSON string) Query {
	p := parser{s: getJSON}
	q := Query{}
	p.space()
	if !p.eat('{') {
		return Query{}
	}
	p.space()
	if p.eat('}') {
		return p.end(q)
	}
	for {
		p.space()
		key, ok := p.str()
		if !ok {
			return Query{}
		}
		p.space()
		if !p.eat(':') {
			return Query{}
		}
		p.space()
		switch {
		case p.peek() == '"':
			v, ok := p.str()
			if !ok {
				return Query{}
			}
			q[key] = v
		case p.peek() == '-' || p.peek() >= '0' && p.peek() <= '9':
			v, ok := p.number()
			if !ok {
				return Query{}
			}
			q[key] = v
		default:
			if !p.skip(0) {
				return Query{}
			}
			delete(q, key)
		}
		p.space()
		if p.eat('}') {
			return p.end(q)
		}
		if !p.eat(',') {
			return Query{}
		}
	}
}

// maxDepth bounds the nesting of a skipped value.
const maxDepth = 64

type parser struct {
	s string
	i int
}

func (p *parser) peek() byte {
	if p.i < len(p.s) {
		return p.s[p.i]
	}
	return 0
}

func (p *parser) eat(c byte) bool {
	if p.peek() == c && p.i < len(p.s) {
		p.i++
		return true
	}
	return false
}

func (p *parser) space() {
	for p.i < len(p.s) && strings.IndexByte(" \t\r\n", p.s[p.i]) >= 0 {
		p.i++
	}
}

// end is q when nothing but white space follows the object.
func (p *parser) end(q Query) Query {
	p.space()
	if p.i != len(p.s) {
		return Query{}
	}
	return q
}

func hex4(s string) (rune, bool) {
	if len(s) < 4 {
		return 0, false
	}
	var r rune
	for i := 0; i < 4; i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			r = r<<4 | rune(c-'0')
		case c >= 'a' && c <= 'f':
			r = r<<4 | rune(c-'a'+10)
		case c >= 'A' && c <= 'F':
			r = r<<4 | rune(c-'A'+10)
		default:
			return 0, false
		}
	}
	return r, true
}

// str reads a JSON string, its escapes decoded; a lone surrogate becomes
// U+FFFD, as encoding/json reads it.
func (p *parser) str() (string, bool) {
	if !p.eat('"') {
		return "", false
	}
	var b strings.Builder
	for p.i < len(p.s) {
		c := p.s[p.i]
		switch {
		case c == '"':
			p.i++
			return b.String(), true
		case c < 0x20:
			return "", false
		case c == '\\':
			if p.i+1 >= len(p.s) {
				return "", false
			}
			e := p.s[p.i+1]
			p.i += 2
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
				r, ok := hex4(p.s[p.i:])
				if !ok {
					return "", false
				}
				p.i += 4
				if utf16.IsSurrogate(r) {
					if strings.HasPrefix(p.s[p.i:], `\u`) {
						if lo, ok := hex4(p.s[p.i+2:]); ok {
							if pair := utf16.DecodeRune(r, lo); pair != utf8.RuneError {
								p.i += 6
								b.WriteRune(pair)
								continue
							}
						}
					}
					r = utf8.RuneError
				}
				b.WriteRune(r)
			default:
				return "", false
			}
		default:
			r, size := utf8.DecodeRuneInString(p.s[p.i:])
			p.i += size
			b.WriteRune(r)
		}
	}
	return "", false
}

// number reads a JSON number and answers its text as written.
func (p *parser) number() (string, bool) {
	start := p.i
	p.eat('-')
	switch {
	case p.eat('0'):
	case p.peek() >= '1' && p.peek() <= '9':
		p.digits()
	default:
		return "", false
	}
	if p.eat('.') && !p.digits() {
		return "", false
	}
	if p.peek() == 'e' || p.peek() == 'E' {
		p.i++
		if !p.eat('+') {
			p.eat('-')
		}
		if !p.digits() {
			return "", false
		}
	}
	return p.s[start:p.i], true
}

func (p *parser) digits() bool {
	start := p.i
	for p.i < len(p.s) && p.s[p.i] >= '0' && p.s[p.i] <= '9' {
		p.i++
	}
	return p.i > start
}

// skip reads past one value of any kind, nested at most maxDepth deep.
func (p *parser) skip(depth int) bool {
	if depth > maxDepth {
		return false
	}
	p.space()
	switch c := p.peek(); {
	case c == '"':
		_, ok := p.str()
		return ok
	case c == '-' || c >= '0' && c <= '9':
		_, ok := p.number()
		return ok
	case c == '{' || c == '[':
		closer := byte('}')
		if c == '[' {
			closer = ']'
		}
		p.i++
		p.space()
		if p.eat(closer) {
			return true
		}
		for {
			if c == '{' {
				p.space()
				if _, ok := p.str(); !ok {
					return false
				}
				p.space()
				if !p.eat(':') {
					return false
				}
			}
			if !p.skip(depth + 1) {
				return false
			}
			p.space()
			if p.eat(closer) {
				return true
			}
			if !p.eat(',') {
				return false
			}
		}
	}
	for _, word := range []string{"true", "false", "null"} {
		if strings.HasPrefix(p.s[p.i:], word) {
			p.i += len(word)
			return true
		}
	}
	return false
}

// Params is the `params` of a REST request as the host gives it to a route's
// callback, a JSON object (`method`, `route`, `params` and the rest), read as
// ParseQuery reads an object. Anything else is an empty query.
func Params(requestJSON string) Query {
	p := parser{s: requestJSON}
	p.space()
	if !p.eat('{') {
		return Query{}
	}
	p.space()
	if p.eat('}') {
		return Query{}
	}
	found := ""
	for {
		p.space()
		key, ok := p.str()
		if !ok {
			return Query{}
		}
		p.space()
		if !p.eat(':') {
			return Query{}
		}
		p.space()
		start := p.i
		if !p.skip(0) {
			return Query{}
		}
		if key == "params" {
			found = p.s[start:p.i]
		}
		p.space()
		if p.eat('}') {
			break
		}
		if !p.eat(',') {
			return Query{}
		}
	}
	if p.space(); p.i != len(p.s) || found == "" {
		return Query{}
	}
	return ParseQuery(found)
}
