// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Decode is html_entity_decode( $s, ENT_QUOTES, 'UTF-8' ) of the HTML 4.01
// document type: its named entities and the numeric references of the
// characters it allows.
func Decode(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '&' {
			b.WriteByte(s[i])
			continue
		}
		if r, n, ok := entityRef(s[i+1:]); ok {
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
func entityRef(rest string) (string, int, bool) {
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
		if err != nil || !allowed401(n) {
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
	if !ok {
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

// Htmlentities is htmlentities( $s, ENT_COMPAT, 'UTF-8' ): every character
// with an HTML 4.01 entity as that entity, single quotes left as they are.
// Text that is not UTF-8 becomes empty.
func Htmlentities(s string) string {
	if !utf8.ValidString(s) {
		return ""
	}
	var b strings.Builder
	for _, r := range s {
		c := string(r)
		if e, ok := entityOf[c]; ok && r != '\'' {
			b.WriteString(e)
			continue
		}
		b.WriteString(c)
	}
	return b.String()
}
