// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import (
	"math"
	"strings"
)

// PHP's operators over V, as the CSS generators use them.

// cat is PHP's concatenation.
func cat(parts ...V) V {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p.String())
	}
	return S(b.String())
}

// cIf is $c ? $a : $b.
func cIf(c bool, a, b V) V {
	if c {
		return a
	}
	return b
}

// cElvis is $a ?: $b.
func cElvis(a, b V) V { return cIf(Truthy(a), a, b) }

// cCoalesce is $a ?? $b.
func cCoalesce(a, b V) V { return cIf(a.K != Null, a, b) }

// cImplode is implode( $sep, $arr ).
func cImplode(sep string, arr V) string {
	parts := make([]string, 0, arr.Len())
	for _, x := range arr.Values() {
		parts = append(parts, x.String())
	}
	return strings.Join(parts, sep)
}

// cArith is PHP's arithmetic over two values: integers stay integers while
// they fit, anything else is a float.
func cArith(op byte, a, b V) V {
	x, y := a.Num(), b.Num()
	if x.K == Int && y.K == Int {
		switch op {
		case '-':
			if s := x.I - y.I; (s < x.I) == (y.I > 0) {
				return I(s)
			}
		case '*':
			if x.I == 0 || (x.I*y.I)/x.I == y.I && math.Abs(float64(x.I)*float64(y.I)) < 9e18 {
				return I(x.I * y.I)
			}
		case '/':
			if y.I != 0 && x.I%y.I == 0 {
				return I(x.I / y.I)
			}
		}
	}
	f, g := x.Float(), y.Float()
	switch op {
	case '-':
		return F(f - g)
	case '*':
		return F(f * g)
	}
	if g == 0 {
		// PHP throws DivisionByZeroError; the page would stop here.
		return F(math.Inf(1))
	}
	return F(f / g)
}

func cSub(a, b V) V { return cArith('-', a, b) }
func cMul(a, b V) V { return cArith('*', a, b) }
func cDiv(a, b V) V { return cArith('/', a, b) }

// cTrim is trim() with its default characters.
func cTrim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0b") }

// cSanitizeHexColor is sanitize_hex_color(): "" stays "", a valid colour
// is kept, anything else is null.
func cSanitizeHexColor(v V) V {
	s := v.String()
	if s == "" {
		return S("")
	}
	if hexColor(s) != "" {
		return S(s)
	}
	return none
}

// cPostMeta is get_post_meta( oceanwp_post_id(), $key, true ).
func cPostMeta(key V) V {
	id := oceanwpPostId().Int()
	if id <= 0 {
		return S("")
	}
	v, err := site.h.Meta(id, key.String())
	if site.fail("get_post_meta", err) {
		return S("")
	}
	return v
}

// cSanitizeTextField is sanitize_text_field() of a string without markup
// or percent encodings, as the CSS variables hold: line breaks, tabs and
// runs of whitespace become one space, ends trimmed.
func cSanitizeTextField(s string) string {
	if !strings.ContainsAny(s, "<%") {
		return strings.Join(strings.FieldsFunc(s, func(r rune) bool {
			return r == ' ' || r == '\t' || r == '\n' || r == '\r'
		}), " ")
	}
	return ctx("sanitize_text_field", S(s)).String()
}

// cSanitizeKey is sanitize_key(): lowercase letters, digits, _ and - only.
func cSanitizeKey(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// cIsSpace is a byte PCRE's \s matches without the u flag.
func cIsSpace(c byte) bool { return c == ' ' || c >= '\t' && c <= '\r' }

// versionCompare is version_compare( $a, $b ): -1, 0 or 1.
func versionCompare(a, b string) int {
	pa, pb := cVersionParts(a), cVersionParts(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		switch {
		case i >= len(pa):
			return -cVersionCompareTail(pb[i])
		case i >= len(pb):
			return cVersionCompareTail(pa[i])
		}
		if c := cVersionComparePart(pa[i], pb[i]); c != 0 {
			return c
		}
	}
	return 0
}

// cVersionParts is php_canonicalize_version() split on its dots.
func cVersionParts(v string) []string {
	var b strings.Builder
	kind := func(c byte) int {
		switch {
		case c >= '0' && c <= '9':
			return 1
		case c == '.' || c == '-' || c == '_' || c == '+':
			return 0
		}
		return 2
	}
	for i := 0; i < len(v); i++ {
		c := v[i]
		if kind(c) == 0 {
			if b.Len() > 0 && !strings.HasSuffix(b.String(), ".") {
				b.WriteByte('.')
			}
			continue
		}
		if i > 0 && kind(v[i-1]) != 0 && kind(v[i-1]) != kind(c) && !strings.HasSuffix(b.String(), ".") {
			b.WriteByte('.')
		}
		b.WriteByte(c)
	}
	if b.Len() == 0 {
		return nil
	}
	return strings.Split(b.String(), ".")
}

// cVersionOrder is the order of version_compare()'s special forms; numbers
// rank between RC and pl.
func cVersionOrder(s string) int {
	for _, f := range []struct {
		name  string
		order int
	}{{"dev", 0}, {"alpha", 1}, {"a", 1}, {"beta", 2}, {"b", 2}, {"RC", 3}, {"rc", 3}, {"#", 4}, {"pl", 5}, {"p", 5}} {
		if strings.HasPrefix(s, f.name) {
			return f.order
		}
	}
	return -6
}

func cIsDigits(s string) bool {
	return s != "" && strings.Trim(s, "0123456789") == ""
}

func cVersionComparePart(a, b string) int {
	da, db := cIsDigits(a), cIsDigits(b)
	switch {
	case da && db:
		x, y := leadingInt(a), leadingInt(b)
		return cSign(x - y)
	case da:
		return cSign(int64(cVersionOrder("#") - cVersionOrder(b)))
	case db:
		return cSign(int64(cVersionOrder(a) - cVersionOrder("#")))
	}
	return cSign(int64(cVersionOrder(a) - cVersionOrder(b)))
}

// cVersionCompareTail compares a part with a missing one: a number is
// newer, a special form against "#".
func cVersionCompareTail(p string) int {
	if cIsDigits(p) {
		return 1
	}
	return cVersionComparePart(p, "#")
}

func cSign(n int64) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}
