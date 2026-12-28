// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"regexp"
	"strconv"
	"strings"
)

var scriptOrStyle = regexp.MustCompile(`(?is)<(script|style)[^>]*?>.*?</(script|style)>`)

// StripAllTags is wp_strip_all_tags( $text ) without removing breaks.
func StripAllTags(s string) string {
	s = stripScriptStyle(s)
	return trimPHP(StripTags(s))
}

// stripScriptStyle removes <script> and <style> elements, the closing tag
// of the same name as the opening one, as the back reference demands.
func stripScriptStyle(s string) string {
	var b strings.Builder
	for {
		loc := scriptOrStyle.FindStringSubmatchIndex(s)
		if loc == nil {
			b.WriteString(s)
			return b.String()
		}
		open := strings.ToLower(s[loc[2]:loc[3]])
		// Find the first closing tag of the same name after the opening tag.
		start := loc[0]
		tagEnd := strings.IndexByte(s[start:], '>')
		rest := s[start+tagEnd+1:]
		re := regexp.MustCompile(`(?is)</` + open + `>`)
		m := re.FindStringIndex(rest)
		if m == nil {
			b.WriteString(s[:start+1])
			s = s[start+1:]
			continue
		}
		b.WriteString(s[:start])
		s = rest[m[1]:]
	}
}

// StripTags is PHP's strip_tags() with no allowed tags: php_strip_tags_ex()'s
// states 0 (text), 1 (a tag), 2 (a processing instruction), 3 (<!...) and
// 4 (a comment).
func StripTags(s string) string {
	var b strings.Builder
	state, depth, br := 0, 0, 0
	var inQ, lc byte
	isXML := false
	at := func(i int) byte {
		if i >= 0 && i < len(s) {
			return s[i]
		}
		return 0
	}
	lower := func(i int) byte { return at(i) | 0x20 }
	quote := func(i int, c byte) {
		if i != 0 && (inQ == 0 || c == inQ) {
			if inQ != 0 {
				inQ = 0
			} else {
				inQ = c
			}
		}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch state {
		case 0:
			switch c {
			case '\x00':
			case '<':
				if inQ != 0 {
					break
				}
				if isSpace(at(i + 1)) {
					b.WriteByte(c)
					break
				}
				lc, state = '<', 1
			case '>':
				if depth > 0 {
					depth--
				} else if inQ == 0 {
					b.WriteByte(c)
				}
			default:
				b.WriteByte(c)
			}
		case 1:
			switch c {
			case '<':
				if inQ == 0 && !isSpace(at(i+1)) {
					depth++
				}
			case '>':
				if depth > 0 {
					depth--
					break
				}
				if inQ != 0 {
					break
				}
				lc = '>'
				if isXML && at(i-1) == '-' {
					break
				}
				inQ, state, isXML = 0, 0, false
			case '"', '\'':
				quote(i, c)
			case '!':
				if at(i-1) == '<' {
					state, lc = 3, c
				}
			case '?':
				if at(i-1) == '<' {
					br, state = 0, 2
				}
			}
		case 2:
			switch c {
			case '(':
				if lc != '"' && lc != '\'' {
					lc = '('
					br++
				}
			case ')':
				if lc != '"' && lc != '\'' {
					lc = ')'
					br--
				}
			case '>':
				if depth > 0 {
					depth--
					break
				}
				if inQ != 0 {
					break
				}
				if br == 0 && lc != '"' && at(i-1) == '?' {
					inQ, state = 0, 0
				}
			case '"', '\'':
				if i >= 1 && at(i-1) != '\\' {
					if lc == c {
						lc = 0
					} else if lc != '\\' {
						lc = c
					}
				}
				quote(i, c)
			case 'l', 'L':
				if i > 4 && lower(i-1) == 'm' && lower(i-2) == 'x' && at(i-3) == '?' && at(i-4) == '<' {
					state, isXML = 1, true
				}
			}
		case 3:
			switch c {
			case '>':
				if depth > 0 {
					depth--
					break
				}
				if inQ == 0 {
					state = 0
				}
			case '"', '\'':
				if at(i-1) != '\\' {
					quote(i, c)
				}
			case '-':
				if i >= 2 && at(i-1) == '-' && at(i-2) == '!' {
					state = 4
				}
			case 'e', 'E':
				if i > 6 && lower(i-1) == 'p' && lower(i-2) == 'y' && lower(i-3) == 't' && lower(i-4) == 'c' &&
					lower(i-5) == 'o' && lower(i-6) == 'd' {
					state = 1
				}
			}
		case 4:
			if c == '>' && inQ == 0 && i >= 2 && at(i-1) == '-' && at(i-2) == '-' {
				inQ, state = 0, 0
			}
		}
	}
	return b.String()
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

// DecodeEntities is html_entity_decode( $s, ENT_QUOTES, 'UTF-8' ): the HTML
// 4.01 named entities and numeric references.
func DecodeEntities(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '&' {
			b.WriteByte(s[i])
			continue
		}
		end := strings.IndexByte(s[i:], ';')
		if end < 2 {
			b.WriteByte('&')
			continue
		}
		body := s[i+1 : i+end]
		if r, ok := decodeEntity(body); ok {
			b.WriteString(r)
			i += end
			continue
		}
		b.WriteByte('&')
	}
	return b.String()
}

func decodeEntity(body string) (string, bool) {
	if body[0] != '#' {
		if r, ok := html401[body]; ok {
			return string(r), true
		}
		return "", false
	}
	digits, base := body[1:], 10
	if len(digits) > 0 && (digits[0] == 'x' || digits[0] == 'X') {
		digits, base = digits[1:], 16
	}
	if digits == "" || strings.Trim(digits, "0123456789abcdefABCDEF") != "" || base == 10 && strings.Trim(digits, "0123456789") != "" {
		return "", false
	}
	n, err := strconv.ParseUint(digits, base, 32)
	if err != nil || !allowedHTML401(n) {
		return "", false
	}
	return string(rune(n)), true
}

// allowedHTML401 is PHP's unicode_cp_is_allowed() for ENT_HTML401.
func allowedHTML401(n uint64) bool {
	return n >= 0x20 && n <= 0x7e || n == 0x9 || n == 0xa || n == 0xd || n >= 0xa0 && n <= 0xd7ff ||
		n >= 0xe000 && n <= 0x10ffff && n&0xffff < 0xfffe && (n < 0xfdd0 || n > 0xfdef)
}
