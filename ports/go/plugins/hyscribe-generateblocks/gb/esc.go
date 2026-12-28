// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// EscHTML is esc_html() and esc_attr() on a UTF-8 site: "" for invalid
// UTF-8, then _wp_specialchars( $text, ENT_QUOTES ), which keeps valid
// entities and encodes the rest.
func EscHTML(s string) string {
	if !utf8.ValidString(s) {
		return ""
	}
	if !strings.ContainsAny(s, "&<>\"'") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#039;")
		case '&':
			kept, n := entity(s[i:])
			b.WriteString(kept)
			i += n - 1
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// entity is what wp_kses_normalize_entities() then htmlspecialchars()
// without double encoding make of the text at an ampersand, and how many
// bytes of it that consumes.
func entity(s string) (string, int) {
	end := strings.IndexByte(s, ';')
	if end < 0 {
		return "&amp;", 1
	}
	body := s[1:end]
	switch {
	case namedEntity(body):
		return s[:end+1], end + 1
	case len(body) > 1 && body[0] == '#' && (body[1] == 'x' || body[1] == 'X'):
		hex := body[2:]
		if len(hex) < 1 || len(strings.TrimLeft(hex, "0")) > 6 || strings.Trim(hex, "0123456789abcdefABCDEF") != "" {
			return "&amp;", 1
		}
		n, _ := strconv.ParseUint(hex, 16, 32)
		if !validUnicode(n) {
			return "&amp;", 1
		}
		return "&#x" + strings.TrimLeft(hex, "0") + ";", end + 1
	case len(body) > 0 && body[0] == '#':
		dec := body[1:]
		if len(dec) < 1 || len(strings.TrimLeft(dec, "0")) > 7 || strings.Trim(dec, "0123456789") != "" {
			return "&amp;", 1
		}
		n, _ := strconv.ParseUint(dec, 10, 32)
		if !validUnicode(n) {
			return "&amp;", 1
		}
		dec = strings.TrimLeft(dec, "0")
		for len(dec) < 3 {
			dec = "0" + dec
		}
		return "&#" + dec + ";", end + 1
	}
	return "&amp;", 1
}

// namedEntity is a name wp_kses_named_entities() allows that PHP's HTML
// 4.01 table also knows, the only names that pass both.
func namedEntity(name string) bool {
	if len(name) < 2 || len(name) > 10 {
		return false
	}
	return strings.Contains(entityNames, " "+name+" ")
}

// validUnicode is valid_unicode().
func validUnicode(n uint64) bool {
	return n == 0x9 || n == 0xa || n == 0xd || (n >= 0x20 && n <= 0xd7ff) ||
		(n >= 0xe000 && n <= 0xfffd) || (n >= 0x10000 && n <= 0x10ffff)
}
