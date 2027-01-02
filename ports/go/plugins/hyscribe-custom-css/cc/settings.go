// SPDX-License-Identifier: AGPL-3.0-or-later

package cc

import "strings"

// OptionName is the WordPress option storing the custom CSS.
const OptionName = "sccss_settings"

// PageSlug is the admin page slug, matching PHP's basename(SCCSS_FILE).
const PageSlug = "simple-custom-css"

// NonceName is the nonce action for the settings form.
const NonceName = "sccss_save"

// ParseCSS extracts the CSS content from the option JSON.
// The PHP plugin stores {"sccss-content":"..."}.
func ParseCSS(json string) string {
	m := parseJSONObject(json)
	if m == nil {
		return ""
	}
	if v, ok := m["sccss-content"]; ok {
		return v
	}
	return ""
}

// SettingsJSON serializes the CSS content back to the option format.
func SettingsJSON(css string) string {
	return `{"sccss-content":` + jsonString(css) + `}`
}

// StripTags removes HTML tags (< ... >) from s, matching PHP's strip_tags().
// PHP only treats `<` as a tag start when followed by a letter or `/`.
// This preserves CSS comparison operators like `@media (width < 600px)`.
// A bare `>` without a preceding tag start is kept (CSS child selectors).
func StripTags(s string) string {
	var b strings.Builder
	inTag := false
	for i := 0; i < len(s); i++ {
		if s[i] == '<' && !inTag {
			// PHP only opens a tag when < is followed by a letter or /.
			if i+1 < len(s) && (isLetter(s[i+1]) || s[i+1] == '/') {
				inTag = true
				continue
			}
			b.WriteByte(s[i])
			continue
		}
		if s[i] == '>' && inTag {
			inTag = false
			continue
		}
		if !inTag {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func isLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// CleanCSS processes the raw CSS for output, matching PHP's sccss_the_css().
// It strips tags and restores > selectors that wp_kses escapes, then strips
// again to catch tags that entity replacement revealed (e.g. </style&gt;
// becoming </style>), and removes any remaining </style that could close
// the element the CSS is printed inside.
func CleanCSS(raw string) string {
	css := StripTags(raw)
	css = strings.ReplaceAll(css, "&gt;", ">")
	css = StripTags(css)
	// Replace every </ with <\/ so the CSS cannot close its own <style>
	// element. This catches split injections like </st</styleyle that
	// removeStyleClose's single-pass scan would rejoin into </style.
	css = strings.ReplaceAll(css, "</", `<\/`)
	return css
}

// RenderStyle returns the <style> element for wp_head output.
func RenderStyle(css string) string {
	cleaned := CleanCSS(css)
	if cleaned == "" {
		return ""
	}
	return `<style id="sccss">` + cleaned + `</style>`
}

// SettingsLink returns the HTML for the plugin action link.
func SettingsLink() string {
	return `<a href="themes.php?page=` + PageSlug + `">Add CSS</a>`
}

func parseJSONObject(raw string) map[string]string {
	raw = strings.TrimSpace(raw)
	if len(raw) < 2 || raw[0] != '{' {
		return nil
	}
	m := map[string]string{}
	i := 1
	for i < len(raw) {
		for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r') {
			i++
		}
		if i >= len(raw) || raw[i] == '}' {
			break
		}
		if raw[i] == ',' {
			i++
			continue
		}
		key, next := readString(raw, i)
		if next < 0 {
			break
		}
		i = next
		for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r') {
			i++
		}
		if i >= len(raw) || raw[i] != ':' {
			break
		}
		i++
		for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r') {
			i++
		}
		if i >= len(raw) {
			break
		}
		if raw[i] == '"' {
			val, end := readString(raw, i)
			if end < 0 {
				break
			}
			m[key] = val
			i = end
		} else {
			start := i
			for i < len(raw) && raw[i] != ',' && raw[i] != '}' {
				i++
			}
			m[key] = strings.TrimSpace(raw[start:i])
		}
	}
	return m
}

func readString(s string, i int) (string, int) {
	if i >= len(s) || s[i] != '"' {
		return "", -1
	}
	i++
	var b strings.Builder
	for i < len(s) {
		if s[i] == '"' {
			return b.String(), i + 1
		}
		if s[i] == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case '"', '\\', '/':
				b.WriteByte(s[i])
			case 'n':
				b.WriteByte('\n')
			case 'r':
				b.WriteByte('\r')
			case 't':
				b.WriteByte('\t')
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'u':
				cp, next := readHex4(s, i+1)
				if next < 0 {
					i++
					continue
				}
				i = next
				// Handle surrogate pairs.
				if cp >= 0xD800 && cp <= 0xDBFF && i+1 < len(s) && s[i] == '\\' && s[i+1] == 'u' {
					lo, next2 := readHex4(s, i+2)
					if next2 >= 0 && lo >= 0xDC00 && lo <= 0xDFFF {
						cp = 0x10000 + (cp-0xD800)*0x400 + (lo - 0xDC00)
						i = next2
					}
				}
				b.WriteRune(rune(cp))
				continue
			}
			i++
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return "", -1
}

// readHex4 reads exactly 4 hex digits starting at position i and returns the
// code point and the position after the last digit, or -1 on failure.
func readHex4(s string, i int) (int, int) {
	if i+4 > len(s) {
		return 0, -1
	}
	var cp int
	for j := 0; j < 4; j++ {
		c := s[i+j]
		cp <<= 4
		switch {
		case c >= '0' && c <= '9':
			cp |= int(c - '0')
		case c >= 'a' && c <= 'f':
			cp |= int(c-'a') + 10
		case c >= 'A' && c <= 'F':
			cp |= int(c-'A') + 10
		default:
			return 0, -1
		}
	}
	return cp, i + 4
}

func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range s {
		switch c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if c < 0x20 {
				b.WriteString(`\u00`)
				b.WriteByte("0123456789abcdef"[c>>4])
				b.WriteByte("0123456789abcdef"[c&0xf])
			} else {
				b.WriteRune(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// EscHTML escapes a string for safe HTML output without double-escaping
// valid entities. Matches WordPress esc_html / _wp_specialchars behavior.
func EscHTML(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			if isEntityAt(s, i) {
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

func isEntityAt(s string, i int) bool {
	if len(s)-i < 3 || s[i] != '&' {
		return false
	}
	if s[i+1] == '#' {
		if len(s)-i > 2 && (s[i+2] == 'x' || s[i+2] == 'X') {
			for j := i + 3; j < len(s); j++ {
				if s[j] == ';' && j > i+3 {
					return true
				}
				c := s[j]
				if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
					return false
				}
			}
			return false
		}
		for j := i + 2; j < len(s); j++ {
			if s[j] == ';' && j > i+2 {
				return true
			}
			if s[j] < '0' || s[j] > '9' {
				return false
			}
		}
		return false
	}
	for j := i + 1; j < len(s) && j < i+32; j++ {
		if s[j] == ';' && j > i+1 {
			return true
		}
		c := s[j]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return false
}

// EscTextarea escapes a string for safe output inside a <textarea>,
// matching WordPress esc_textarea(). Unlike EscHTML, this always encodes
// every '&' so that entities like &gt; do not get decoded by the browser
// and then sent back as '>' on the next save.
func EscTextarea(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		switch s[i] {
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
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// ParsePostData reads $_POST JSON into a map.
func ParsePostData(raw string) map[string]string {
	m := parseJSONObject(raw)
	if m == nil {
		return map[string]string{}
	}
	return m
}
