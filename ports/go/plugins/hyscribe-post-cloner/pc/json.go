// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

import (
	"strconv"
	"strings"
)

// parseJSONObject reads a flat JSON object whose values are strings, numbers
// or booleans, returning each as a string. Nested objects and arrays are
// skipped. This avoids encoding/json and reflect for binary size.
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
			// Skip nested structures.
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
			// Number.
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
// Returns ("", -1) on error.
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

// JSONString encodes a Go string as a JSON string with quotes. All
// characters below U+0020 are escaped as \uXXXX per RFC 8259.
func JSONString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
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
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

// atoi is strconv.Atoi that returns 0 on error.
func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// splitLines splits a string on newlines.
func splitLines(s string) []string {
	return strings.Split(s, "\n")
}

// trimSpace trims leading and trailing whitespace.
func trimSpace(s string) string {
	return strings.TrimSpace(s)
}

// encodeJSONObject writes a map as a JSON object with sorted keys.
func encodeJSONObject(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sortStrings(keys)
	b := &jb{}
	b.open()
	for _, k := range keys {
		v := m[k]
		switch v {
		case "true":
			b.boolean(k, true)
		case "false":
			b.boolean(k, false)
		default:
			if isNumeric(v) {
				b.num(k, atoi(v))
			} else {
				b.str(k, v)
			}
		}
	}
	b.close()
	return b.out()
}

// parseJSONObjectRaw reads a JSON object and returns each key's raw JSON
// value (including nested objects and arrays as-is). This lets mergeJSON
// preserve keys whose values are not flat strings.
func parseJSONObjectRaw(raw string) map[string]string {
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
		start := i
		switch raw[i] {
		case '"':
			_, end := readString(raw, i)
			if end < 0 {
				return m
			}
			m[key] = raw[start:end]
			i = end
		case '{', '[':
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
				m[key] = "null"
				i += 4
			}
		default:
			// Number.
			for i < len(raw) && raw[i] != ',' && raw[i] != '}' && raw[i] != ' ' && raw[i] != '\n' && raw[i] != '\r' && raw[i] != '\t' {
				i++
			}
			m[key] = raw[start:i]
		}
	}
	return m
}

// mergeJSONObject takes the stored option's raw JSON, overlays the form's
// flat key-value pairs, and returns the merged JSON. Keys in the stored
// option that the overlay does not set (such as post_types_config) survive.
func mergeJSONObject(storedJSON string, overlay map[string]string) string {
	raw := parseJSONObjectRaw(storedJSON)
	if raw == nil {
		raw = map[string]string{}
	}
	// Overwrite with the overlay's values. Form inputs are always text, so
	// store every value as a JSON string. This prevents titles like "2024"
	// or "007" from being misinterpreted as numbers.
	for k, v := range overlay {
		raw[k] = JSONString(v)
	}
	// Serialize with sorted keys.
	keys := make([]string, 0, len(raw))
	for k := range raw {
		keys = append(keys, k)
	}
	sortStrings(keys)
	var buf strings.Builder
	buf.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.WriteString(JSONString(k))
		buf.WriteByte(':')
		buf.WriteString(raw[k])
	}
	buf.WriteByte('}')
	return buf.String()
}

func isNumeric(s string) bool {
	if len(s) == 0 {
		return false
	}
	start := 0
	if s[0] == '-' {
		start = 1
		if len(s) == 1 {
			return false
		}
	}
	for i := start; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		key := a[i]
		j := i - 1
		for j >= 0 && a[j] > key {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = key
	}
}

// ParsePostData reads the $_POST JSON (a flat object of strings) into a map.
func ParsePostData(raw string) map[string]string {
	m := parseJSONObject(raw)
	if m == nil {
		return map[string]string{}
	}
	return m
}
