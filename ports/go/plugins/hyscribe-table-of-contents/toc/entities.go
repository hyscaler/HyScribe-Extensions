// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Decode is html_entity_decode( $s, ENT_QUOTES, 'UTF-8' ).
func Decode(s string) string { return decode(s, true) }

// DecodeNoQuotes is html_entity_decode( $s, ENT_NOQUOTES, 'UTF-8' ).
func DecodeNoQuotes(s string) string { return decode(s, false) }

// decode is html_entity_decode() of the HTML 4.01 document type: its named
// entities and the numeric references of the characters it allows, the
// quotes only when quotes says so.
func decode(s string, quotes bool) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '&' {
			b.WriteByte(s[i])
			continue
		}
		if r, n, ok := entityRef(s[i+1:], quotes); ok {
			b.WriteString(r)
			i += n
			continue
		}
		b.WriteByte('&')
	}
	return b.String()
}

// entityRef is the reference at the start of rest (after its `&`), what it
// decodes to and its length with the `;`.
func entityRef(rest string, quotes bool) (string, int, bool) {
	if strings.HasPrefix(rest, "#") {
		j, base := 1, 10
		if len(rest) > 1 && (rest[1] == 'x' || rest[1] == 'X') {
			j, base = 2, 16
		}
		k := j
		for k < len(rest) && (isDigit(rest[k]) || base == 16 && strings.IndexByte("abcdefABCDEF", rest[k]) >= 0) {
			k++
		}
		if k == j || k >= len(rest) || rest[k] != ';' {
			return "", 0, false
		}
		n, err := strconv.ParseUint(rest[j:k], base, 32)
		if err != nil || !allowed401(n) || !quotes && (n == '"' || n == '\'') {
			return "", 0, false
		}
		return string(rune(n)), k + 1, true
	}
	k := 0
	for k < len(rest) && (isAlpha(rest[k]) || isDigit(rest[k])) {
		k++
	}
	if k == 0 || k >= len(rest) || rest[k] != ';' {
		return "", 0, false
	}
	name := rest[:k]
	r, ok := html401[name]
	if !ok || !quotes && name == "quot" {
		return "", 0, false
	}
	return r, k + 1, true
}

// allowed401 is PHP's unicode_cp_is_allowed() for ENT_HTML401.
func allowed401(n uint64) bool {
	return n >= 0x20 && n <= 0x7e || n == 0x9 || n == 0xa || n == 0xd || n >= 0xa0 && n <= 0xd7ff ||
		n >= 0xe000 && n <= 0x10ffff && n&0xffff < 0xfffe && (n < 0xfdd0 || n > 0xfdef)
}

// entityOf is get_html_translation_table( HTML_ENTITIES, ENT_QUOTES ):
// each character with its entity.
var entityOf = func() map[string]string {
	m := make(map[string]string, len(html401))
	for name, char := range html401 {
		m[char] = "&" + name + ";"
	}
	return m
}()

// Htmlentities2 is htmlentities2(): every character with an HTML 4.01
// entity encoded, and an `&` that starts no entity as `&amp;`. Bytes that
// are not UTF-8 stay, as strtr() leaves them.
func Htmlentities2(s string) string {
	var b strings.Builder
	for i, r := range s {
		c := string(r)
		if r == utf8.RuneError && !strings.HasPrefix(s[i:], "\uFFFD") {
			c = s[i : i+1]
		}
		if c == "&" {
			b.WriteString(c)
			continue
		}
		if e, ok := entityOf[c]; ok {
			b.WriteString(e)
			continue
		}
		b.WriteString(c)
	}
	t := b.String()
	if !strings.Contains(t, "&") {
		return t
	}
	b.Reset()
	for i := 0; i < len(t); i++ {
		if t[i] == '&' && !startsEntity(t[i+1:]) {
			b.WriteString("&amp;")
			continue
		}
		b.WriteByte(t[i])
	}
	return b.String()
}

// startsEntity is `(?=[A-Za-z]{0,4}\w{2,3};|#[0-9]{2,3};)`.
func startsEntity(s string) bool {
	for letters := 0; letters <= 4; letters++ {
		if letters > 0 && (letters > len(s) || !isAlpha(s[letters-1])) {
			break
		}
		for words := 2; words <= 3; words++ {
			end := letters + words
			if end >= len(s) || s[end] != ';' {
				continue
			}
			ok := true
			for k := letters; k < end; k++ {
				ok = ok && isWord(s[k])
			}
			if ok {
				return true
			}
		}
	}
	if len(s) > 0 && s[0] == '#' {
		for digits := 2; digits <= 3; digits++ {
			if digits+1 < len(s) && s[digits+1] == ';' && strings.Trim(s[1:digits+1], "0123456789") == "" {
				return true
			}
		}
	}
	return false
}
