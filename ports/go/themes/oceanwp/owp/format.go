// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import (
	"strconv"
	"strings"
)

// sprintf is PHP's sprintf() for %s, %d, their numbered forms and %%, over
// string arguments; %d reads one as intval() does.
func sprintf(format string, args ...string) string {
	var b strings.Builder
	next := 0
	for i := 0; i < len(format); i++ {
		c := format[i]
		if c != '%' || i+1 >= len(format) {
			b.WriteByte(c)
			continue
		}
		j := i + 1
		if format[j] == '%' {
			b.WriteByte('%')
			i = j
			continue
		}
		arg := -1
		k := j
		for k < len(format) && format[k] >= '0' && format[k] <= '9' {
			k++
		}
		if k > j && k < len(format) && format[k] == '$' {
			n, _ := strconv.Atoi(format[j:k])
			arg = n - 1
			j = k + 1
		}
		if j >= len(format) || (format[j] != 's' && format[j] != 'd') {
			b.WriteByte(c)
			continue
		}
		if arg < 0 {
			arg = next
			next++
		}
		value := ""
		if arg < len(args) {
			value = args[arg]
		}
		if format[j] == 'd' {
			value = strconv.FormatInt(leadingInt(value), 10)
		}
		b.WriteString(value)
		i = j
	}
	return b.String()
}

// absint is absint(): the absolute value of intval().
func absint(v V) int64 {
	n := v.Int()
	if n < 0 {
		return -n
	}
	return n
}

// rawurlencode is rawurlencode(): every byte but letters, digits and -_.~ as %XX.
func rawurlencode(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

// sanitizeHTMLClass is sanitize_html_class(): percent encodings and every
// byte but letters, digits, - and _ removed.
func sanitizeHTMLClass(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '%' && i+2 < len(s) && isHex(s[i+1]) && isHex(s[i+2]) {
			i += 2
			continue
		}
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func isHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// hexColor is sanitize_hex_color(): the colour when it is #rgb or #rrggbb, else "".
func hexColor(s string) string {
	if len(s) != 4 && len(s) != 7 || s[0] != '#' {
		return ""
	}
	for i := 1; i < len(s); i++ {
		if !isHex(s[i]) {
			return ""
		}
	}
	return s
}

// hashHex is maybe_hash_hex_color(): a hex colour with its hash, anything else as it is.
func hashHex(v V) string {
	s := v.String()
	if c := hexColor("#" + strings.TrimLeft(s, "#")); c != "" && strings.TrimLeft(s, "#") != "" {
		return c
	}
	return s
}

// itoa is an integer as PHP prints it.
func itoa(n int64) string { return strconv.FormatInt(n, 10) }
