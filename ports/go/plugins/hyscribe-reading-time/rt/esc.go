// SPDX-License-Identifier: AGPL-3.0-or-later

package rt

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

// WPKses filters HTML to allow only the tags that the PHP plugin's
// $rtwp_kses allows: br, em, b, strong (no attributes).
func WPKses(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '<' {
			tag, end := readHTMLTag(s, i)
			if end > i && isAllowedTag(tag) {
				b.WriteString(s[i:end])
				i = end
				continue
			}
			// Disallowed tag: escape everything from < to >
			if end > i {
				b.WriteString("&lt;")
				b.WriteString(EscHTML(s[i+1 : end-1]))
				b.WriteString("&gt;")
				i = end
				continue
			}
			b.WriteString("&lt;")
			i++
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func readHTMLTag(s string, start int) (tag string, end int) {
	if start >= len(s) || s[start] != '<' {
		return "", start
	}
	closing := start + 1
	for closing < len(s) && s[closing] != '>' {
		closing++
	}
	if closing >= len(s) {
		return "", start
	}
	inner := s[start+1 : closing]
	inner = strings.TrimSpace(inner)
	if len(inner) > 0 && inner[0] == '/' {
		inner = strings.TrimSpace(inner[1:])
	}
	name := ""
	for _, c := range inner {
		if c == ' ' || c == '\t' || c == '/' {
			break
		}
		name += string(c)
	}
	return strings.ToLower(name), closing + 1
}

func isAllowedTag(tag string) bool {
	switch tag {
	case "br", "em", "b", "strong":
		return true
	}
	return false
}
