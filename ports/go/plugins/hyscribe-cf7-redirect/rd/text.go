// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import (
	"math"
	"strconv"
	"strings"
)

// Trim is PHP's trim().
func Trim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0b") }

// Rawurlencode is PHP's rawurlencode().
func Rawurlencode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-_.~", c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

// isTagNameStart and isTagName are the characters of a mail-tag's name,
// `[a-zA-Z_][0-9a-zA-Z:._-]*`.
func isTagNameStart(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' }

func isTagName(c byte) bool {
	return isTagNameStart(c) || c >= '0' && c <= '9' || c == ':' || c == '.' || c == '-'
}

// mailTag matches WPCF7_MailTaggedText's pattern at s[i], a `[`:
// `(\[?)\[[\t ]*(name)((?:[\t ]+"[^"]*"|[\t ]+'[^']*')*)[\t ]*\](\]?)`,
// answering the match's end, the tag's name and whether it is escaped,
// both optional brackets there. ok is false where it does not match.
func mailTag(s string, i int) (end int, name string, escaped, ok bool) {
	if i+1 < len(s) && s[i+1] == '[' {
		if end, name, ok := tagCore(s, i+1); ok {
			if end < len(s) && s[end] == ']' {
				return end + 1, name, true, true
			}
			return end, name, false, true
		}
	}
	end, name, ok = tagCore(s, i)
	if ok && end < len(s) && s[end] == ']' {
		end++
	}
	return end, name, false, ok
}

// tagCore is the pattern from its `\[` to its `\]`.
func tagCore(s string, i int) (end int, name string, ok bool) {
	i = blanks(s, i+1)
	n := i
	if i >= len(s) || !isTagNameStart(s[i]) {
		return 0, "", false
	}
	for i < len(s) && isTagName(s[i]) {
		i++
	}
	name = s[n:i]
	for {
		j := blanks(s, i)
		if j == i || j >= len(s) || s[j] != '"' && s[j] != '\'' {
			break
		}
		q := strings.IndexByte(s[j+1:], s[j])
		if q < 0 {
			break
		}
		i = j + q + 2
	}
	i = blanks(s, i)
	if i >= len(s) || s[i] != ']' {
		return 0, "", false
	}
	return i + 1, name, true
}

func blanks(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return i
}

// ReplaceTags is wpcf7_mail_replace_tags() of a URL, line by line: a
// posted field's tag gives its value, a list's items trimmed and joined
// with ", ", the whole trimmed; `[[name]]` gives `[name]` and a tag of no
// field is kept as written. ok is false for a tag whose name starts with
// `_` (special mail tags, `_raw_` and `_format_` tags), which the port
// does not guess. PHP then runs do_shortcode() over the URL, which the
// port cannot: a shortcode left in it stays as written.
func ReplaceTags(s string, posted *Array) (string, bool) {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		replaced, ok := replaceLine(line, posted)
		if !ok {
			return "", false
		}
		lines[i] = replaced
	}
	return strings.Join(lines, "\n"), true
}

func replaceLine(s string, posted *Array) (string, bool) {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '[' {
			b.WriteByte(s[i])
			i++
			continue
		}
		end, name, escaped, ok := mailTag(s, i)
		if !ok {
			b.WriteByte('[')
			i++
			continue
		}
		v, found := posted.Get(strings.ReplaceAll(name, ".", "_"))
		switch {
		case escaped:
			b.WriteString(s[i+1 : end-1])
		case strings.HasPrefix(name, "_"):
			return "", false
		case found:
			b.WriteString(Trim(flatJoin(v)))
		default:
			b.WriteString(s[i:end])
		}
		i = end
	}
	return b.String(), true
}

// flatJoin is wpcf7_flat_join(): a list's items trimmed, joined with ", ".
func flatJoin(v Value) string {
	if v.K != Arr {
		return Trim(v.String())
	}
	parts := make([]string, v.A.Len())
	for i := range parts {
		_, x := v.A.At(i)
		parts[i] = flatJoin(x)
	}
	return strings.Join(parts, ", ")
}

// AllowedScheme is has_allowed_scheme( $url, array( 'http', 'https' ) ):
// a relative URL, or one whose scheme in any letter case is http or
// https. A scheme with an entity in it, which PHP decodes first, is not
// taken.
func AllowedScheme(url string) bool {
	prefix := url[:strcspn(url, "/?")]
	if strings.IndexByte(prefix, '&') >= 0 {
		return false
	}
	scheme, _, found := strings.Cut(prefix, ":")
	if !found {
		return true
	}
	var b strings.Builder
	for i := 0; i < len(scheme); i++ {
		c := scheme[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c > ' ' {
			b.WriteByte(c)
		}
	}
	scheme = b.String()
	if !isScheme(scheme) {
		return true
	}
	return scheme == "http" || scheme == "https"
}

func strcspn(s, chars string) int {
	if i := strings.IndexAny(s, chars); i >= 0 {
		return i
	}
	return len(s)
}

// isScheme is `^[a-z][a-z0-9+.\-]*$`.
func isScheme(s string) bool {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '+' || c == '.' || c == '-') {
			return false
		}
	}
	return true
}

// urldecode is PHP's urldecode().
func urldecode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '+':
			b.WriteByte(' ')
		case c == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]):
			n, _ := strconv.ParseUint(s[i+1:i+3], 16, 8)
			b.WriteByte(byte(n))
			i += 2
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func isHex(c byte) bool { return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }

// ParseStr is parse_str() of a query: each variable's name decoded, its
// leading spaces dropped, `.` and ` ` as `_` before a `[`, and a `[`
// without its `]` as `_`. A name with an index makes an array, which the
// form prints as "Array", so only its name is kept.
func ParseStr(q string) *Array {
	out := NewArray()
	for _, pair := range strings.Split(q, "&") {
		if pair == "" {
			continue
		}
		name, value, _ := strings.Cut(pair, "=")
		name, _, _ = strings.Cut(urldecode(name), "\x00")
		name = strings.TrimLeft(name, " ")
		v := Str(urldecode(value))
		if name == "" || name[0] == '[' {
			continue
		}
		var b strings.Builder
		for i := 0; i < len(name); i++ {
			c := name[i]
			if c == '[' {
				if strings.IndexByte(name[i+1:], ']') >= 0 {
					v = ArrV(NewArray())
				} else {
					b.WriteString("_" + name[i+1:])
				}
				break
			}
			if c == ' ' || c == '.' {
				c = '_'
			}
			b.WriteByte(c)
		}
		out.Set(b.String(), v)
	}
	return out
}

// number is a string as PHP's arithmetic reads it: its leading number,
// an int where it is one and fits, else a float. ok is false for a string
// with no leading number, which PHP 8 refuses with a TypeError.
func number(s string) (Value, bool) {
	t := strings.TrimLeft(s, " \t\n\r\v\f")
	end := 0
	if end < len(t) && (t[end] == '+' || t[end] == '-') {
		end++
	}
	digits := end
	for end < len(t) && t[end] >= '0' && t[end] <= '9' {
		end++
	}
	intEnd := end
	if end < len(t) && t[end] == '.' {
		end++
		for end < len(t) && t[end] >= '0' && t[end] <= '9' {
			end++
		}
	}
	if end == digits || end == digits+1 && intEnd == digits {
		return Value{}, false
	}
	if end < len(t) && (t[end] == 'e' || t[end] == 'E') {
		e := end + 1
		if e < len(t) && (t[e] == '+' || t[e] == '-') {
			e++
		}
		if e < len(t) && t[e] >= '0' && t[e] <= '9' {
			for e < len(t) && t[e] >= '0' && t[e] <= '9' {
				e++
			}
			end = e
		}
	}
	if end == intEnd {
		if n, err := strconv.ParseInt(t[:end], 10, 64); err == nil {
			return IntV(n), true
		}
	}
	f, _ := strconv.ParseFloat(t[:end], 64)
	return Value{K: Float, F: f}, true
}

// Multiply is `$a * $b` of two strings, PHP's int product unless it
// overflows. ok is false where PHP 8 throws.
func Multiply(a, b Value) (Value, bool) {
	if a.K != String || b.K != String {
		return Value{}, false
	}
	x, ok := number(a.S)
	y, ok2 := number(b.S)
	if !ok || !ok2 {
		return Value{}, false
	}
	if x.K == Int && y.K == Int {
		if p := x.I * y.I; x.I == 0 || p/x.I == y.I && !(x.I == -1 && y.I == math.MinInt64) {
			return IntV(p), true
		}
	}
	return Value{K: Float, F: toFloat(x) * toFloat(y)}, true
}

func toFloat(v Value) float64 {
	if v.K == Int {
		return float64(v.I)
	}
	return v.F
}
