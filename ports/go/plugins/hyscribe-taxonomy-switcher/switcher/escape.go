// SPDX-License-Identifier: AGPL-3.0-or-later

package switcher

import (
	"strconv"
	"strings"
)

// EscHTML is `esc_html()`: `<`, `>`, quotes and a lone `&` escaped, an
// entity already in the text kept as WordPress keeps it (the Rust SDK's
// `format::esc_html`, which follows `_wp_specialchars()` with
// `$double_encode` false).
func EscHTML(text string) string {
	var b strings.Builder
	rest := text
	for {
		at := strings.IndexAny(rest, "&<>\"'")
		if at < 0 {
			break
		}
		b.WriteString(rest[:at])
		found, after := rest[at], rest[at+1:]
		switch found {
		case '&':
			var entity string
			entity, rest = entityAt(after)
			b.WriteString(entity)
			continue
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		default:
			b.WriteString("&#039;")
		}
		rest = after
	}
	b.WriteString(rest)
	return b.String()
}

// EscAttr is `esc_attr()`: the same escaping as EscHTML.
func EscAttr(text string) string { return EscHTML(text) }

// entityAt is the entity an `&` followed by after starts, written as it is
// printed, and what follows it; `&amp;` and after when it starts none.
func entityAt(after string) (string, string) {
	body, rest, found := strings.Cut(after, ";")
	if !found {
		return "&amp;", after
	}
	if number, ok := strings.CutPrefix(body, "#"); ok {
		digits, hex := number, false
		if len(number) > 0 && (number[0] == 'x' || number[0] == 'X') {
			digits, hex = number[1:], true
		}
		// Leading zeros, then one to seven decimal or six hex digits, the
		// first of them not a zero.
		kept := strings.TrimLeft(digits, "0")
		base, longest := 10, 7
		if hex {
			base, longest = 16, 6
		}
		code, err := strconv.ParseUint(kept, base, 32)
		if err != nil || len(kept) < 1 || len(kept) > longest || strings.ContainsAny(kept, "+-") {
			return "&amp;", after
		}
		valid := validUnicode(uint32(code))
		switch {
		case valid && hex:
			return "&#x" + kept + ";", rest
		case valid:
			return "&#" + strings.Repeat("0", max(0, 3-len(kept))) + kept + ";", rest
		case hex:
			return "&amp;#x" + digits + ";", rest
		default:
			return "&amp;#" + digits + ";", rest
		}
	}
	// `&apos;` is allowed but is not HTML 4.01's, so it is encoded again.
	if body == "apos" {
		return "&amp;apos;", rest
	}
	if entityNames[body] {
		return "&" + body + ";", rest
	}
	return "&amp;", after
}

// validUnicode is a character XML allows: no surrogate, U+FFFE or U+FFFF.
func validUnicode(c uint32) bool {
	return c == 0x9 || c == 0xA || c == 0xD || c >= 0x20 && c <= 0xD7FF ||
		c >= 0xE000 && c <= 0xFFFD || c >= 0x10000 && c <= 0x10FFFF
}

// entityNames are the named entities of HTML 4.01.
var entityNames = func() map[string]bool {
	m := map[string]bool{}
	for _, n := range []string{
		"nbsp", "iexcl", "cent", "pound", "curren", "yen", "brvbar", "sect", "uml", "copy", "ordf",
		"laquo", "not", "shy", "reg", "macr", "deg", "plusmn", "acute", "micro", "para", "middot",
		"cedil", "ordm", "raquo", "iquest", "Agrave", "Aacute", "Acirc", "Atilde", "Auml", "Aring",
		"AElig", "Ccedil", "Egrave", "Eacute", "Ecirc", "Euml", "Igrave", "Iacute", "Icirc", "Iuml",
		"ETH", "Ntilde", "Ograve", "Oacute", "Ocirc", "Otilde", "Ouml", "times", "Oslash", "Ugrave",
		"Uacute", "Ucirc", "Uuml", "Yacute", "THORN", "szlig", "agrave", "aacute", "acirc", "atilde",
		"auml", "aring", "aelig", "ccedil", "egrave", "eacute", "ecirc", "euml", "igrave", "iacute",
		"icirc", "iuml", "eth", "ntilde", "ograve", "oacute", "ocirc", "otilde", "ouml", "divide",
		"oslash", "ugrave", "uacute", "ucirc", "uuml", "yacute", "thorn", "yuml", "quot", "amp", "lt",
		"gt", "OElig", "oelig", "Scaron", "scaron", "Yuml", "circ", "tilde", "ensp", "emsp",
		"thinsp", "zwnj", "zwj", "lrm", "rlm", "ndash", "mdash", "lsquo", "rsquo", "sbquo", "ldquo",
		"rdquo", "bdquo", "dagger", "Dagger", "permil", "lsaquo", "rsaquo", "euro", "fnof", "Alpha",
		"Beta", "Gamma", "Delta", "Epsilon", "Zeta", "Eta", "Theta", "Iota", "Kappa", "Lambda",
		"Mu", "Nu", "Xi", "Omicron", "Pi", "Rho", "Sigma", "Tau", "Upsilon", "Phi", "Chi", "Psi",
		"Omega", "alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta", "iota",
		"kappa", "lambda", "mu", "nu", "xi", "omicron", "pi", "rho", "sigmaf", "sigma", "tau",
		"upsilon", "phi", "chi", "psi", "omega", "thetasym", "upsih", "piv", "bull", "hellip",
		"prime", "Prime", "oline", "frasl", "weierp", "image", "real", "trade", "alefsym", "larr",
		"uarr", "rarr", "darr", "harr", "crarr", "lArr", "uArr", "rArr", "dArr", "hArr", "forall",
		"part", "exist", "empty", "nabla", "isin", "notin", "ni", "prod", "sum", "minus", "lowast",
		"radic", "prop", "infin", "ang", "and", "or", "cap", "cup", "int", "sim", "cong", "asymp",
		"ne", "equiv", "le", "ge", "sub", "sup", "nsub", "sube", "supe", "oplus", "otimes", "perp",
		"sdot", "lceil", "rceil", "lfloor", "rfloor", "lang", "rang", "loz", "spades", "clubs",
		"hearts", "diams", "sup1", "sup2", "sup3", "frac14", "frac12", "frac34", "there4",
	} {
		m[n] = true
	}
	return m
}()
