// SPDX-License-Identifier: AGPL-3.0-or-later

package rt

import (
	"strconv"
	"strings"
)

// parseJSONObject reads a flat JSON object whose values are strings, numbers
// or booleans, returning each as a string. Nested objects and arrays are
// returned as raw JSON. This avoids encoding/json and reflect for binary size.
func parseJSONObject(raw string) map[string]string {
	raw = strings.TrimSpace(raw)
	if len(raw) < 2 || raw[0] != '{' {
		return nil
	}
	m := map[string]string{}
	i := 1
	for i < len(raw) {
		i = skipWS(raw, i)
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
		i = skipWS(raw, next)
		if i >= len(raw) || raw[i] != ':' {
			break
		}
		i = skipWS(raw, i+1)
		if i >= len(raw) {
			break
		}
		switch raw[i] {
		case '"':
			val, end := readString(raw, i)
			if end < 0 {
				break
			}
			m[key] = val
			i = end
		case '{', '[':
			start := i
			depth := 1
			open := raw[i]
			close := byte('}')
			if open == '[' {
				close = ']'
			}
			i++
			for i < len(raw) && depth > 0 {
				if raw[i] == open {
					depth++
				} else if raw[i] == close {
					depth--
				} else if raw[i] == '"' {
					_, end := readString(raw, i)
					if end < 0 {
						depth = 0
						break
					}
					i = end
					continue
				}
				i++
			}
			m[key] = raw[start:i]
		case 't':
			if strings.HasPrefix(raw[i:], "true") {
				m[key] = "true"
				i += 4
			}
		case 'f':
			if strings.HasPrefix(raw[i:], "false") {
				m[key] = "false"
				i += 5
			}
		case 'n':
			if strings.HasPrefix(raw[i:], "null") {
				i += 4
			}
		default:
			start := i
			for i < len(raw) && raw[i] != ',' && raw[i] != '}' && raw[i] != ' ' && raw[i] != '\n' && raw[i] != '\r' && raw[i] != '\t' {
				i++
			}
			m[key] = raw[start:i]
		}
	}
	return m
}

func skipWS(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	return i
}

// readString reads a JSON string starting at s[i] (which must be '"') and
// returns the unescaped content and the index after the closing quote.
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
			case 'u':
				if i+4 < len(s) {
					code, err := strconv.ParseUint(s[i+1:i+5], 16, 32)
					if err == nil {
						b.WriteRune(rune(code))
						i += 4
					}
				}
			}
			i++
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return "", -1
}

// JSONString encodes a Go string as a JSON string with quotes.
func JSONString(s string) string {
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
			b.WriteRune(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// ParsePostData reads the $_POST JSON (a flat object of strings) into a map.
func ParsePostData(raw string) map[string]string {
	m := parseJSONObject(raw)
	if m == nil {
		return map[string]string{}
	}
	return m
}

// parseJSONObjectNested reads a nested JSON object structure like
// {"post":true,"page":true} and returns it as a map of string to bool.
func parseJSONBoolMap(raw string) map[string]bool {
	m := parseJSONObject(raw)
	if m == nil {
		return nil
	}
	result := map[string]bool{}
	for k, v := range m {
		result[k] = v == "true" || v == "1"
	}
	return result
}

func atof(s string) float64 {
	f, _ := strconv.ParseFloat(s, 64)
	return f
}
