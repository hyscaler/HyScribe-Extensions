// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"crypto/md5"
	"encoding/hex"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Trim is PHP's trim().
func Trim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0b") }

// Stripslashes is PHP's stripslashes().
func Stripslashes(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			b.WriteByte(s[i])
			continue
		}
		i++
		if i < len(s) {
			if s[i] == '0' {
				b.WriteByte(0)
			} else {
				b.WriteByte(s[i])
			}
		}
	}
	return b.String()
}

// DecodeNoQuotes is html_entity_decode( $s, ENT_NOQUOTES ): the HTML 4.01
// named entities and numeric references, quotes left encoded.
func DecodeNoQuotes(s string) string {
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
		if r, ok := decodeEntity(s[i+1 : i+end]); ok {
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
		r, ok := html401[body]
		return r, ok && body != "quot"
	}
	digits, base := body[1:], 10
	if len(digits) > 0 && (digits[0] == 'x' || digits[0] == 'X') {
		digits, base = digits[1:], 16
	}
	if digits == "" || strings.Trim(digits, "0123456789abcdefABCDEF") != "" || base == 10 && strings.Trim(digits, "0123456789") != "" {
		return "", false
	}
	n, err := strconv.ParseUint(digits, base, 32)
	if err != nil || n == '"' || n == '\'' || !allowedHTML401(n) {
		return "", false
	}
	return string(rune(n)), true
}

// allowedHTML401 is PHP's unicode_cp_is_allowed() for ENT_HTML401.
func allowedHTML401(n uint64) bool {
	return n >= 0x20 && n <= 0x7e || n == 0x9 || n == 0xa || n == 0xd || n >= 0xa0 && n <= 0xd7ff || n >= 0xe000 && n <= 0x10ffff
}

// Specialchars is htmlspecialchars( $s, ENT_QUOTES ): every `&` encoded,
// "" for text that is not UTF-8.
func Specialchars(s string) string {
	if !utf8.ValidString(s) {
		return ""
	}
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;").Replace(s)
}

const upperHex = "0123456789ABCDEF"

func percent(b *strings.Builder, c byte) {
	b.WriteByte('%')
	b.WriteByte(upperHex[c>>4])
	b.WriteByte(upperHex[c&15])
}

func unreserved(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.'
}

// Urlencode is PHP's urlencode().
func Urlencode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case unreserved(c):
			b.WriteByte(c)
		case c == ' ':
			b.WriteByte('+')
		default:
			percent(&b, c)
		}
	}
	return b.String()
}

// Rawurlencode is PHP's rawurlencode().
func Rawurlencode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if c := s[i]; unreserved(c) || c == '~' {
			b.WriteByte(c)
		} else {
			percent(&b, c)
		}
	}
	return b.String()
}

// Md5 is md5().
func Md5(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// localPart and domainName are FILTER_VALIDATE_EMAIL's pattern, its
// look-aheads checked in IsEmail; its {1,126} repeats are + here, as they
// overflow TinyGo's stack.
var (
	localPart  = regexp.MustCompile(`(?i)^(?:[\x21\x23-\x27\x2A\x2B\x2D\x2F-\x39\x3D\x3F\x5E-\x7E]+|"(?:[\x01-\x08\x0B\x0C\x0E-\x1F\x21\x23-\x5B\x5D-\x7F]|\\[\x00-\x7F])*")(?:\.(?:[\x21\x23-\x27\x2A\x2B\x2D\x2F-\x39\x3D\x3F\x5E-\x7E]+|"(?:[\x01-\x08\x0B\x0C\x0E-\x1F\x21\x23-\x5B\x5D-\x7F]|\\[\x00-\x7F])*"))*$`)
	domainName = regexp.MustCompile(`(?i)^(?:(?:xn--)?[a-z0-9]+(?:-+[a-z0-9]+)*\.)+(?:[a-z][a-z0-9]*|xn--[a-z0-9]+)(?:-+[a-z0-9]+)*$`)
	ipv4Lit    = regexp.MustCompile(`^(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])(?:\.(?:25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])){3}$`)
)

// emailUnits counts the units of FILTER_VALIDATE_EMAIL's length checks: a
// character, a quote counting with the character it wraps.
func emailUnits(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
		case '\\':
			n++
			i++
		default:
			n++
		}
	}
	return n
}

// IsEmail is mc4wp_is_email(): a string of at most 320 bytes that
// filter_var( $value, FILTER_VALIDATE_EMAIL ) accepts.
func IsEmail(s string) bool {
	if s == "" || len(s) > 320 || strings.ContainsAny(s, "\n") {
		return false
	}
	at := strings.LastIndexByte(s, '@')
	if at < 1 || emailUnits(s) >= 255 || emailUnits(s[:at]) >= 65 {
		return false
	}
	local, domain := s[:at], s[at+1:]
	if !localPart.MatchString(local) {
		return false
	}
	for _, label := range strings.Split(domain, ".") {
		if len(label) >= 64 {
			return false
		}
	}
	if domainName.MatchString(domain) {
		return true
	}
	if len(domain) < 2 || domain[0] != '[' || domain[len(domain)-1] != ']' {
		return false
	}
	lit := domain[1 : len(domain)-1]
	if ipv4Lit.MatchString(lit) {
		return true
	}
	v6, ok := strings.CutPrefix(lit, "IPv6:")
	if !ok || strings.ContainsAny(v6, "%.") {
		return false
	}
	addr, err := netip.ParseAddr(v6)
	return err == nil && addr.Is6()
}

// Addslashes is addslashes() of every string, as wp_magic_quotes() leaves
// the request's superglobals.
func Addslashes(v Value) Value {
	switch v.K {
	case String:
		return Str(strings.NewReplacer(`\`, `\\`, `'`, `\'`, `"`, `\"`, "\x00", `\0`).Replace(v.S))
	case Arr:
		out := &Array{Object: v.A.Object}
		for i := 0; i < v.A.Len(); i++ {
			k, x := v.A.At(i)
			out.SetKey(k, Addslashes(x))
		}
		return ArrV(out)
	}
	return v
}

// IsIP is filter_var( $s, FILTER_VALIDATE_IP ) !== false.
func IsIP(s string) bool {
	if strings.ContainsAny(s, "% ") {
		return false
	}
	_, err := netip.ParseAddr(s)
	return err == nil
}

// NumberFormat is number_format( $n ): thousands separated by commas.
func NumberFormat(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

var (
	shortcodeAtts = regexp.MustCompile(`([\w-]+)\s*=\s*"([^"]*)"(?:\s|$)|([\w-]+)\s*=\s*'([^']*)'(?:\s|$)|([\w-]+)\s*=\s*([^\s'"]+)(?:\s|$)|"([^"]*)"(?:\s|$)|'([^']*)'(?:\s|$)|(\S+)(?:\s|$)`)
	balanced      = regexp.MustCompile(`^[^<]*(?:<[^>]*>[^<]*)*$`)
	nbsp          = regexp.MustCompile("[\u00a0\u200b]+")
)

// ShortcodeParseAtts is shortcode_parse_atts() for text with attributes:
// named ones by their lower case name, the rest by position.
func ShortcodeParseAtts(text string) *Array {
	text = nbsp.ReplaceAllString(text, " ")
	out := NewArray()
	for _, m := range shortcodeAtts.FindAllStringSubmatchIndex(text, -1) {
		group := func(n int) (string, bool) {
			if m[2*n] < 0 {
				return "", false
			}
			return text[m[2*n]:m[2*n+1]], true
		}
		named := false
		for _, n := range []int{1, 3, 5} {
			if k, _ := group(n); k != "" && k != "0" {
				v, _ := group(n + 1)
				out.Set(strings.ToLower(k), Str(Stripcslashes(v)))
				named = true
				break
			}
		}
		if named {
			continue
		}
		for _, n := range []int{7, 8, 9} {
			if v, ok := group(n); ok && (v != "" || n == 9) {
				out.Append(Str(Stripcslashes(v)))
				break
			}
		}
	}
	for i := 0; i < out.Len(); i++ {
		k, v := out.At(i)
		if strings.Contains(v.S, "<") && !balanced.MatchString(v.S) {
			out.SetKey(k, Str(""))
		}
	}
	return out
}

// Stripcslashes is PHP's stripcslashes().
func Stripcslashes(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '\\' || i+1 >= len(s) {
			if c != '\\' {
				b.WriteByte(c)
			}
			continue
		}
		i++
		switch e := s[i]; e {
		case 'n':
			b.WriteByte('\n')
		case 't':
			b.WriteByte('\t')
		case 'r':
			b.WriteByte('\r')
		case 'a':
			b.WriteByte('\a')
		case 'v':
			b.WriteByte('\v')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'x':
			if i+1 < len(s) && isHexDigit(s[i+1]) {
				j := i + 1
				for j < len(s) && j < i+3 && isHexDigit(s[j]) {
					j++
				}
				n, _ := strconv.ParseUint(s[i+1:j], 16, 8)
				b.WriteByte(byte(n))
				i = j - 1
			} else {
				b.WriteByte('x')
			}
		default:
			if e >= '0' && e <= '7' {
				j := i
				for j < len(s) && j < i+3 && s[j] >= '0' && s[j] <= '7' {
					j++
				}
				n, _ := strconv.ParseUint(s[i:j], 8, 16)
				b.WriteByte(byte(n))
				i = j - 1
			} else {
				b.WriteByte(e)
			}
		}
	}
	return b.String()
}

func isHexDigit(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

// BuildQuery is add_query_arg( $args, $url ) for a URL with no query or
// fragment: build_query()'s pairs, keys and values as they are, nested
// arrays' keys bracketed as %5B and %5D.
func BuildQuery(url string, args *Array) string {
	var parts []string
	var walk func(prefix string, a *Array)
	walk = func(prefix string, a *Array) {
		for i := 0; i < a.Len(); i++ {
			k, v := a.At(i)
			key := k.String()
			if prefix != "" {
				key = prefix + "%5B" + key + "%5D"
			}
			switch {
			case v.K == Arr:
				walk(key, v.A)
			case v.K == Null:
			case v.K == Bool && !v.B:
				// add_query_arg() drops a false argument, build_query() keeps a nested one as 0.
				if prefix != "" {
					parts = append(parts, key+"=0")
				}
			default:
				parts = append(parts, key+"="+v.String())
			}
		}
	}
	walk("", args)
	if len(parts) == 0 {
		return url
	}
	return url + "?" + strings.Join(parts, "&")
}
