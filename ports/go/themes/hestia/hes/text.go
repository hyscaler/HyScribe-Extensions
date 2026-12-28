// SPDX-License-Identifier: AGPL-3.0-or-later

package hes

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Text functions of PHP the host does not serve, and hestia_minimize_css().

// namedEntities are html_entity_decode()'s named entities, from entities401.
var namedEntities = func() map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(entities401, "\n") {
		name, text, _ := strings.Cut(line, " ")
		m[name] = text
	}
	return m
}()

// htmlEntityDecode is html_entity_decode( $s, ENT_COMPAT, 'UTF-8' ): the
// numeric entities but the single quote's, and the named ones of HTML 4.01.
func htmlEntityDecode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '&' {
			b.WriteByte(s[i])
			continue
		}
		end := strings.IndexByte(s[i:], ';')
		if end < 2 || end > 12 {
			b.WriteByte('&')
			continue
		}
		name := s[i+1 : i+end]
		if r, ok := numericEntity(name); ok && r != '\'' {
			b.WriteRune(r)
			i += end
			continue
		}
		if v, ok := namedEntities[name]; ok {
			b.WriteString(v)
			i += end
			continue
		}
		b.WriteByte('&')
	}
	return b.String()
}

func numericEntity(name string) (rune, bool) {
	if !strings.HasPrefix(name, "#") || len(name) < 2 {
		return 0, false
	}
	base, digits := 10, name[1:]
	if digits[0] == 'x' || digits[0] == 'X' {
		base, digits = 16, digits[1:]
	}
	n, err := strconv.ParseUint(digits, base, 32)
	// HTML 4.01 has no controls but tab, newline and carriage return, and no surrogates.
	control := n < 0x20 && n != '\t' && n != '\n' && n != '\r' || n >= 0x7F && n <= 0x9F
	if err != nil || control || n > utf8.MaxRune || (n >= 0xD800 && n <= 0xDFFF) {
		return 0, false
	}
	return rune(n), true
}

// isSpace is PCRE's \s.
func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

var (
	cssComment     = regexp.MustCompile(`( +)(/\*(.*?)\*/)( +)`)
	cssAfter       = regexp.MustCompile(`(,|:|;|\{|}|\*/|>) `)
	cssBefore      = regexp.MustCompile(` (,|;|\{|}|\(|\)|>)`)
	cssZeroDecimal = regexp.MustCompile(`(?i)(:| )0\.([0-9]+)(%|em|ex|px|in|cm|mm|pt|pc)`)
	cssZeroUnit    = regexp.MustCompile(`(?i)(:| )(\.?)0(%|em|ex|px|in|cm|mm|pt|pc)`)
)

// minimizeCSS is hestia_minimize_css().
func minimizeCSS(css string) string {
	if css == "" || css == "0" {
		return css
	}
	// \s+ becomes one space, so the later patterns see spaces alone.
	var b strings.Builder
	for i := 0; i < len(css); i++ {
		if isSpace(css[i]) {
			for i+1 < len(css) && isSpace(css[i+1]) {
				i++
			}
			b.WriteByte(' ')
			continue
		}
		b.WriteByte(css[i])
	}
	css = cssComment.ReplaceAllString(b.String(), "$2")
	css = dropComments(css)
	css = dropSemicolons(css)
	css = cssAfter.ReplaceAllString(css, "$1")
	css = cssBefore.ReplaceAllString(css, "$1")
	css = cssZeroDecimal.ReplaceAllString(css, "${1}.${2}${3}")
	css = cssZeroUnit.ReplaceAllString(css, "${1}0")
	css = strings.ReplaceAll(css, "0 0 0 0", "0")
	css = shortHex(css)
	return strings.Trim(css, " \t\n\r\x00\x0B")
}

// dropComments is ~/\*(?![\!|\*])(.*?)\*/~ replaced by nothing.
func dropComments(css string) string {
	var b strings.Builder
	for i := 0; i < len(css); {
		if strings.HasPrefix(css[i:], "/*") && (i+2 >= len(css) || !strings.ContainsRune("!|*", rune(css[i+2]))) {
			if end := strings.Index(css[i+2:], "*/"); end >= 0 {
				i += 2 + end + 2
				continue
			}
		}
		b.WriteByte(css[i])
		i++
	}
	return b.String()
}

// dropSemicolons is /;(?=\s*})/ replaced by nothing.
func dropSemicolons(css string) string {
	var b strings.Builder
	for i := 0; i < len(css); i++ {
		if css[i] == ';' {
			j := i + 1
			for j < len(css) && isSpace(css[j]) {
				j++
			}
			if j < len(css) && css[j] == '}' {
				continue
			}
		}
		b.WriteByte(css[i])
	}
	return b.String()
}

func lowerHex(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9', c >= 'a' && c <= 'f':
		return c, true
	case c >= 'A' && c <= 'F':
		return c + 32, true
	}
	return 0, false
}

// shortHex is /#([a-f0-9])\1([a-f0-9])\2([a-f0-9])\3/i replaced by #\1\2\3.
func shortHex(css string) string {
	var b strings.Builder
	for i := 0; i < len(css); i++ {
		if css[i] == '#' && i+6 < len(css) {
			pairs := true
			for k := 0; k < 3 && pairs; k++ {
				x, ok1 := lowerHex(css[i+1+2*k])
				y, ok2 := lowerHex(css[i+2+2*k])
				pairs = ok1 && ok2 && x == y
			}
			if pairs {
				b.WriteByte('#')
				b.WriteByte(css[i+1])
				b.WriteByte(css[i+3])
				b.WriteByte(css[i+5])
				i += 6
				continue
			}
		}
		b.WriteByte(css[i])
	}
	return b.String()
}
