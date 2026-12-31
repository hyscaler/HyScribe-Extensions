// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

import "strings"

// EscHTML escapes a string for safe HTML output without double-escaping
// valid entities. Matches WordPress esc_html / _wp_specialchars behavior.
func EscHTML(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			if isEntity(s[i:]) {
				b.WriteByte('&')
			} else {
				b.WriteString("&amp;")
			}
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#039;")
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func isEntity(s string) bool {
	if len(s) < 3 || s[0] != '&' {
		return false
	}
	if s[1] == '#' {
		if len(s) > 2 && (s[2] == 'x' || s[2] == 'X') {
			for j := 3; j < len(s); j++ {
				if s[j] == ';' && j > 3 {
					return true
				}
				if !((s[j] >= '0' && s[j] <= '9') || (s[j] >= 'a' && s[j] <= 'f') || (s[j] >= 'A' && s[j] <= 'F')) {
					return false
				}
			}
			return false
		}
		for j := 2; j < len(s); j++ {
			if s[j] == ';' && j > 2 {
				return true
			}
			if s[j] < '0' || s[j] > '9' {
				return false
			}
		}
		return false
	}
	for j := 1; j < len(s) && j < 32; j++ {
		if s[j] == ';' && j > 1 {
			return true
		}
		c := s[j]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return false
}

// EscAttr escapes a string for use in an HTML attribute value.
func EscAttr(s string) string {
	return EscHTML(s)
}

// EscJS returns a JavaScript string literal (with quotes) safe for use
// inside a <script> block. Unlike EscAttr, it does not use HTML entities
// which are not decoded inside script elements.
func EscJS(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\'':
			b.WriteString(`\'`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '<':
			b.WriteString(`\x3c`)
		case '>':
			b.WriteString(`\x3e`)
		case '&':
			b.WriteString(`\x26`)
		default:
			if s[i] < 0x20 {
				b.WriteString(`\x`)
				b.WriteByte("0123456789abcdef"[s[i]>>4])
				b.WriteByte("0123456789abcdef"[s[i]&0xf])
			} else {
				b.WriteByte(s[i])
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
