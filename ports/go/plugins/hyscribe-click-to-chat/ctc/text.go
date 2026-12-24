// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"regexp"
	"strconv"
	"strings"
)

// Trim is PHP's trim().
func Trim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0b") }

// Decode is html_entity_decode( $s, ENT_QUOTES ), ENT_HTML401 or, with
// html5, ENT_HTML5: a reference ends at its `;`, and one PHP does not know
// or does not allow in the document type is left as written.
func Decode(s string, html5 bool) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '&' {
			b.WriteByte(s[i])
			continue
		}
		if r, used, ok := reference(s[i+1:], html5); ok {
			b.WriteString(r)
			i += used
			continue
		}
		b.WriteByte('&')
	}
	return b.String()
}

// reference is the character the reference after an `&` stands for, and
// how many bytes it took.
func reference(after string, html5 bool) (string, int, bool) {
	if strings.HasPrefix(after, "#") {
		digits, base := after[1:], 10
		if len(digits) > 0 && (digits[0] == 'x' || digits[0] == 'X') {
			digits, base = digits[1:], 16
		}
		n := 0
		for n < len(digits) && (base == 10 && isDigit(digits[n]) || base == 16 && isHexDigit(digits[n])) {
			n++
		}
		if n == 0 || n >= len(digits) || digits[n] != ';' {
			return "", 0, false
		}
		// Past seven significant digits the number is out of range anyway.
		significant := strings.TrimLeft(digits[:n], "0")
		code, _ := strconv.ParseUint("0"+significant, base, 32)
		if len(significant) > 7 || code > 0x10FFFF || !allowed(code, html5) || html5 && code == 0x0D {
			return "", 0, false
		}
		return string(rune(code)), len(after) - len(digits) + n + 1, true
	}
	n := 0
	for n < len(after) && (isDigit(after[n]) || after[n]|0x20 >= 'a' && after[n]|0x20 <= 'z') {
		n++
	}
	if n == 0 || n >= len(after) || after[n] != ';' {
		return "", 0, false
	}
	name := after[:n]
	var r string
	var ok bool
	if html5 {
		r, ok = html5Refs[name+";"]
	} else {
		r, ok = html401[name]
	}
	return r, n + 1, ok
}

func isDigit(c byte) bool    { return c >= '0' && c <= '9' }
func isHexDigit(c byte) bool { return isDigit(c) || c|0x20 >= 'a' && c|0x20 <= 'f' }

// allowed is PHP's unicode_cp_is_allowed() for the document type.
func allowed(n uint64, html5 bool) bool {
	controls := n == 0x09 || n == 0x0A || n == 0x0D || html5 && n == 0x0C
	return n >= 0x20 && n <= 0x7E || controls || n >= 0xA0 && n <= 0xD7FF ||
		n >= 0xE000 && n <= 0x10FFFF && n&0xFFFF < 0xFFFE && (n < 0xFDD0 || n > 0xFDEF)
}

const upperHex = "0123456789ABCDEF"

// Rawurlencode is PHP's rawurlencode().
func Rawurlencode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || isDigit(c) || strings.IndexByte("-_.~", c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(upperHex[c>>4])
		b.WriteByte(upperHex[c&15])
	}
	return b.String()
}

var (
	fileSpecials = strings.NewReplacer("?", "", "[", "", "]", "", "/", "", "\\", "", "=", "", "<", "", ">", "", ":", "",
		";", "", ",", "", "'", "", "\"", "", "&", "", "$", "", "#", "", "*", "", "(", "", ")", "", "|", "", "~", "",
		"`", "", "!", "", "{", "", "}", "", "%", "", "+", "", "\u2019", "", "\u00ab", "", "\u00bb", "", "\u201d", "",
		"\u201c", "", "\x00", "")
	fileDots   = regexp.MustCompile(`\.{2,}`)
	fileDashes = regexp.MustCompile(`[\r\n\t -]+`)
)

// sanitizeFileName is sanitize_file_name() of a name without an extension,
// as the template and style names the plugin passes it are, and without
// remove_accents(): the result only counts where it is one of the
// plugin's own ASCII names.
func sanitizeFileName(name string) string {
	name = strings.ReplaceAll(name, "\u00a0", " ")
	name = fileSpecials.Replace(name)
	name = strings.NewReplacer("%20", "-", "+", "-").Replace(name)
	name = fileDots.ReplaceAllString(name, ".")
	name = fileDashes.ReplaceAllString(name, "-")
	return strings.Trim(name, ".-_")
}

// strReplace is str_replace() with arrays of searches and replacements:
// each pair runs over the result of the one before.
func strReplace(subject string, pairs ...string) string {
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i] != "" {
			subject = strings.ReplaceAll(subject, pairs[i], pairs[i+1])
		}
	}
	return subject
}
