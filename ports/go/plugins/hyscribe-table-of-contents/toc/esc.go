// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// EscHTML is esc_html(): `<`, `>`, `"` and `'` as entities, and `&` as
// `&amp;` unless it starts an entity WordPress allows, which is kept, a
// numeric one in its normal form; text that is not UTF-8 becomes empty.
// It follows the Rust SDK's esc_html(), checked against PHP there.
func EscHTML(text string) string { return specialchars(text) }

// EscAttr is esc_attr(), the same escaping.
func EscAttr(text string) string { return specialchars(text) }

func specialchars(text string) string {
	if !utf8.ValidString(text) {
		return ""
	}
	if !strings.ContainsAny(text, "&<>\"'") {
		return text
	}
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		switch c := text[i]; c {
		case '&':
			entity, used := entityAt(text[i+1:])
			b.WriteString(entity)
			i += used
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#039;")
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// entityAt is the entity an `&` followed by after starts, as printed, and
// how many bytes of after it used.
func entityAt(after string) (string, int) {
	semi := strings.IndexByte(after, ';')
	if semi < 0 {
		return "&amp;", 0
	}
	body := after[:semi]
	if number, ok := strings.CutPrefix(body, "#"); ok {
		hex := false
		digits := number
		if len(number) > 0 && (number[0] == 'x' || number[0] == 'X') {
			hex, digits = true, number[1:]
		}
		kept := strings.TrimLeft(digits, "0")
		radix, longest := 10, 7
		if hex {
			radix, longest = 16, 6
		}
		code, err := strconv.ParseUint(kept, radix, 32)
		if err != nil || len(kept) < 1 || len(kept) > longest || strings.ContainsAny(kept, "+-") {
			return "&amp;", 0
		}
		valid := code == 0x9 || code == 0xA || code == 0xD || code >= 0x20 && code <= 0xD7FF ||
			code >= 0xE000 && code <= 0xFFFD || code >= 0x10000 && code <= 0x10FFFF
		switch {
		case valid && hex:
			return "&#x" + kept + ";", semi + 1
		case valid:
			return "&#" + strings.Repeat("0", max(0, 3-len(kept))) + kept + ";", semi + 1
		case hex:
			return "&amp;#x" + digits + ";", semi + 1
		}
		return "&amp;#" + digits + ";", semi + 1
	}
	if body == "apos" {
		return "&amp;apos;", semi + 1
	}
	if entityNames[body] {
		return "&" + body + ";", semi + 1
	}
	return "&amp;", 0
}

var entityNames = func() map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields(`nbsp iexcl cent pound curren yen brvbar sect uml copy ordf
	laquo not shy reg macr deg plusmn acute micro para middot cedil ordm raquo iquest Agrave Aacute
	Acirc Atilde Auml Aring AElig Ccedil Egrave Eacute Ecirc Euml Igrave Iacute Icirc Iuml ETH Ntilde
	Ograve Oacute Ocirc Otilde Ouml times Oslash Ugrave Uacute Ucirc Uuml Yacute THORN szlig agrave
	aacute acirc atilde auml aring aelig ccedil egrave eacute ecirc euml igrave iacute icirc iuml eth
	ntilde ograve oacute ocirc otilde ouml divide oslash ugrave uacute ucirc uuml yacute thorn yuml
	quot amp lt gt OElig oelig Scaron scaron Yuml circ tilde ensp emsp thinsp zwnj zwj lrm rlm ndash
	mdash lsquo rsquo sbquo ldquo rdquo bdquo dagger Dagger permil lsaquo rsaquo euro fnof Alpha Beta
	Gamma Delta Epsilon Zeta Eta Theta Iota Kappa Lambda Mu Nu Xi Omicron Pi Rho Sigma Tau Upsilon Phi
	Chi Psi Omega alpha beta gamma delta epsilon zeta eta theta iota kappa lambda mu nu xi omicron pi
	rho sigmaf sigma tau upsilon phi chi psi omega thetasym upsih piv bull hellip prime Prime oline
	frasl weierp image real trade alefsym larr uarr rarr darr harr crarr lArr uArr rArr dArr hArr forall
	part exist empty nabla isin notin ni prod sum minus lowast radic prop infin ang and or cap cup int
	sim cong asymp ne equiv le ge sub sup nsub sube supe oplus otimes perp sdot lceil rceil lfloor
	rfloor lang rang loz spades clubs hearts diams sup1 sup2 sup3 frac14 frac12 frac34 there4`) {
		m[n] = true
	}
	return m
}()

var jsQuote = regexp.MustCompile(`(?i)&#(?:x0*27|0*39);?`)

// EscJS is esc_js(): the text escaped as esc_attr() escapes it but for
// single quotes, which are backslashed with the other characters
// addslashes() takes, and line breaks as `\n`.
func EscJS(text string) string {
	s := specialchars(text)
	s = strings.ReplaceAll(s, "&#039;", "'")
	s = jsQuote.ReplaceAllLiteralString(stripslashes(s), "'")
	s = strings.ReplaceAll(s, "\r", "")
	return strings.ReplaceAll(addslashes(s), "\n", `\n`)
}

func stripslashes(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			b.WriteByte(s[i])
			continue
		}
		if i+1 < len(s) {
			i++
			if s[i] == '0' {
				b.WriteByte(0)
			} else {
				b.WriteByte(s[i])
			}
		}
	}
	return b.String()
}

func addslashes(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '\'', '"', '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case 0:
			b.WriteString(`\0`)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}
