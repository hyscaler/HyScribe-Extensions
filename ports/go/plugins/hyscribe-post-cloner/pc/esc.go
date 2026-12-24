// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

import "strings"

// EscHTML escapes a string for safe HTML output, as esc_html() does.
func EscHTML(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, c := range s {
		switch c {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#039;")
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}

// EscAttr escapes a string for use in an HTML attribute value.
func EscAttr(s string) string {
	return EscHTML(s)
}
