// SPDX-License-Identifier: AGPL-3.0-or-later

package ae

import "strings"

// EscHTML escapes a string for safe HTML output without double-escaping
// valid entities. Matches WordPress's esc_html / _wp_specialchars behavior:
// &amp; &lt; &gt; &quot; &#039; and &#xNN; are left alone.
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

// isEntity reports whether s starts with a valid HTML entity reference
// (&amp; &lt; &gt; &quot; &#039; &#NNN; &#xHH;).
func isEntity(s string) bool {
	if len(s) < 3 || s[0] != '&' {
		return false
	}
	// Numeric: &#NNN; or &#xHH;
	if s[1] == '#' {
		if len(s) > 2 && (s[2] == 'x' || s[2] == 'X') {
			for j := 3; j < len(s); j++ {
				if s[j] == ';' && j > 3 {
					return true
				}
				if !isHex(s[j]) {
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
	// Named: &name;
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

func isHex(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// EscAttr escapes a string for use in an HTML attribute value.
func EscAttr(s string) string { return EscHTML(s) }
