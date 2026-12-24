// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import "strings"

// Wptexturize and its helpers follow HyScribe's own wptexturize(), which
// is checked against PHP there.

const (
	openQFlag  = "<!--oq-->"
	openSQFlag = "<!--osq-->"
	aposFlag   = "<!--apos-->"
	primeFlag  = "<!--wp-prime-or-quote-->"
	closeQ     = "&#8221;"
	closeSQ    = "&#8217;"
)

var spaces = []string{"\r", "\n", "\t", " ", "\xc2\xa0", "&nbsp;"}

var noTexturizeTags = []string{"pre", "code", "kbd", "style", "script", "tt"}

// staticReplacements are $static_characters and $static_replacements.
var staticReplacements = [][2]string{
	{"...", "&#8230;"},
	{"``", "&#8220;"},
	{"''", closeQ},
	{" (tm)", " &#8482;"},
	{"'tain't", "&#8217;tain&#8217;t"},
	{"'twere", "&#8217;twere"},
	{"'twas", "&#8217;twas"},
	{"'tis", "&#8217;tis"},
	{"'twill", "&#8217;twill"},
	{"'til", "&#8217;til"},
	{"'bout", "&#8217;bout"},
	{"'nuff", "&#8217;nuff"},
	{"'round", "&#8217;round"},
	{"'cause", "&#8217;cause"},
	{"'em", "&#8217;em"},
}

// match is a pattern tried at one offset: the length matched and its
// replacement, ok false for no match.
type match func(s string, i int) (int, string, bool)

// Wptexturize is wptexturize() with the given registered shortcode tags,
// in registration order.
func Wptexturize(text string, shortcodeTags []string) string {
	if text == "" {
		return text
	}
	found := shortcodeNames(text)
	var names []string
	for _, tag := range shortcodeTags {
		for _, f := range found {
			if f == tag {
				names = append(names, tag)
				break
			}
		}
	}
	var tags, shortcodes []string
	var b strings.Builder
	for _, p := range splitTexturize(text, names) {
		switch {
		case p.kind == pieceHTML && strings.HasPrefix(p.text, "<!--"):
			b.WriteString(p.text)
		case p.kind == pieceHTML:
			element := replaceMatches(p.text, ampersand)
			tags = pushpop(element, tags, noTexturizeTags)
			b.WriteString(element)
		case p.kind == pieceShortcode:
			if !strings.HasPrefix(p.text, "[[") && !strings.HasSuffix(p.text, "]]") {
				shortcodes = pushpop(p.text, shortcodes, []string{"code"})
			}
			b.WriteString(p.text)
		case len(tags) == 0 && len(shortcodes) == 0:
			b.WriteString(texturizeText(p.text))
		default:
			b.WriteString(p.text)
		}
	}
	return b.String()
}

func byteAt(s string, i int) byte {
	if i >= 0 && i < len(s) {
		return s[i]
	}
	return 0
}

func digitAt(s string, i int) bool { return i >= 0 && i < len(s) && isDigit(s[i]) }

func has(s string, i int, lit string) bool {
	return i >= 0 && i <= len(s) && strings.HasPrefix(s[i:], lit)
}

func ends(s string, i int, lit string) bool { return i <= len(s) && strings.HasSuffix(s[:i], lit) }

func spaceBefore(s string, i int) bool {
	for _, sp := range spaces {
		if ends(s, i, sp) {
			return true
		}
	}
	return false
}

func spaceAt(s string, i int) bool {
	for _, sp := range spaces {
		if has(s, i, sp) {
			return true
		}
	}
	return false
}

func startOrSpace(s string, i int) bool { return i == 0 || spaceBefore(s, i) }

func endOrSpace(s string, i int) bool { return i == len(s) || spaceAt(s, i) }

// closer is what may follow a closing quote.
func closer(s string, i int) bool {
	if endOrSpace(s, i) || has(s, i, "&gt;") {
		return true
	}
	return i < len(s) && strings.IndexByte(".,:;!?)}-]", s[i]) >= 0
}

// numberEnd is where the run of `[\d.,]` starting at i ends.
func numberEnd(s string, i int) int {
	for i < len(s) && (isDigit(s[i]) || s[i] == '.' || s[i] == ',') {
		i++
	}
	return i
}

// replaceMatches is preg_replace() of one pattern.
func replaceMatches(s string, m match) string {
	out, _ := replaceCount(s, m)
	return out
}

func replaceCount(s string, m match) (string, int) {
	var b strings.Builder
	count, next, copied := 0, 0, 0
	for i := 0; i < len(s); i++ {
		if i < next {
			continue
		}
		if n, with, ok := m(s, i); ok {
			b.WriteString(s[copied:i])
			b.WriteString(with)
			count++
			next = i + n
			copied = i + max(n, 1)
		}
	}
	if copied < len(s) {
		b.WriteString(s[copied:])
	}
	return b.String(), count
}

func literal(from, to string) match {
	return func(s string, i int) (int, string, bool) {
		if has(s, i, from) {
			return len(from), to, true
		}
		return 0, "", false
	}
}

type pieceKind int

const (
	pieceText pieceKind = iota
	pieceHTML
	pieceShortcode
)

type piece struct {
	text string
	kind pieceKind
}

// shortcodeNames are the names `[name` or `[/name` mention.
func shortcodeNames(text string) []string {
	var names []string
	for i := 0; i < len(text); i++ {
		if text[i] != '[' {
			continue
		}
		from := i + 1
		if byteAt(text, from) == '/' {
			from++
		}
		end := from
		for end < len(text) && text[end] > ' ' && strings.IndexByte("<>&/[]=", text[end]) < 0 {
			end++
		}
		if end > from {
			names = append(names, text[from:end])
		}
	}
	return names
}

// splitTexturize is preg_split() with _get_wptexturize_split_regex().
func splitTexturize(text string, names []string) []piece {
	var pieces []piece
	from := 0
	for i := 0; i < len(text); i++ {
		if i < from {
			continue
		}
		end, kind := -1, pieceText
		switch text[i] {
		case '<':
			end, kind = htmlEnd(text, i), pieceHTML
		case '[':
			if e, ok := shortcodeEnd(text, i, names); ok {
				end, kind = e, pieceShortcode
			}
		}
		if end >= 0 {
			pieces = append(pieces, piece{text[from:i], pieceText}, piece{text[i:end], kind})
			from = end
		}
	}
	return append(pieces, piece{text[from:], pieceText})
}

func htmlEnd(s string, i int) int {
	if has(s, i+1, "!--") {
		if at := strings.Index(s[i+2:], "-->"); at >= 0 {
			return i + 2 + at + 3
		}
		return len(s)
	}
	if at := strings.IndexByte(s[i:], '>'); at >= 0 {
		return i + at + 1
	}
	return len(s)
}

func shortcodeEnd(s string, i int, names []string) (int, bool) {
	prefix := 0
	if c := byteAt(s, i+1); c == '/' || c == '[' {
		prefix = 1
	}
	for skip := prefix; skip >= 0; skip-- {
		start := i + 1 + skip
		for _, name := range names {
			after := start + len(name)
			if !has(s, start, name) || after >= len(s) || strings.IndexByte(" \t\n\x0b\x0c\r]/", s[after]) < 0 {
				continue
			}
			end := shortcodeBodyEnd(s, after)
			if byteAt(s, end) == ']' {
				if byteAt(s, end+1) == ']' {
					return end + 2, true
				}
				return end + 1, true
			}
		}
	}
	return 0, false
}

func shortcodeBodyEnd(s string, from int) int {
	end := from
	for k := from; k < len(s); k++ {
		if k < end {
			continue
		}
		c := s[k]
		if c == '[' || c == ']' || c == '>' {
			break
		}
		if c == '<' {
			stop := strings.IndexAny(s[k+1:], "[]>")
			if stop < 0 || s[k+1+stop] != '>' {
				break
			}
			end = k + 1 + stop + 1
			continue
		}
		end = k + 1
	}
	return end
}

// pushpop is _wptexturize_pushpop_element().
func pushpop(text string, stack []string, disabled []string) []string {
	opening := len(text) > 1 && text[1] != '/'
	offset := 2
	if opening {
		offset = 1
	}
	end := strings.IndexByte(text, ' ')
	if end < 0 {
		end = max(len(text)-1, 0)
	}
	tag := ""
	if offset <= end {
		tag = text[offset:end]
	}
	for _, name := range disabled {
		if name != tag {
			continue
		}
		if opening {
			return append(stack, name)
		}
		if len(stack) > 0 && stack[len(stack)-1] == name {
			return stack[:len(stack)-1]
		}
	}
	return stack
}

func texturizeText(text string) string {
	for _, r := range staticReplacements {
		if strings.Contains(text, r[0]) {
			text = replaceMatches(text, literal(r[0], r[1]))
		}
	}
	if strings.Contains(text, "'") {
		for _, m := range []match{
			yearQuoted('\'', closeSQ), yearQuoted('"', closeQ), abbreviatedYear,
			quotedNumber('\'', openSQFlag, closeSQ), openingSingle, apostropheInWord,
		} {
			text = replaceMatches(text, m)
		}
		text = primes(text, '\'', "&#8242;", openSQFlag, closeSQ)
		text = replaceMatches(text, literal(aposFlag, closeSQ))
		text = replaceMatches(text, literal(openSQFlag, "&#8216;"))
	}
	if strings.Contains(text, `"`) {
		text = replaceMatches(text, quotedNumber('"', openQFlag, closeQ))
		text = replaceMatches(text, openingDouble)
		text = primes(text, '"', "&#8243;", openQFlag, closeQ)
		text = replaceMatches(text, literal(openQFlag, "&#8220;"))
	}
	if strings.Contains(text, "-") {
		for _, m := range dashes {
			text = replaceMatches(text, m)
		}
	}
	if hasTimes(text) {
		text = replaceMatches(text, times)
	}
	return replaceMatches(text, ampersand)
}

var dashes = []match{
	func(s string, i int) (int, string, bool) {
		return 3, "&#8212;", has(s, i, "---")
	},
	func(s string, i int) (int, string, bool) {
		return 2, "&#8212;", has(s, i, "--") && startOrSpace(s, i) && endOrSpace(s, i+2)
	},
	func(s string, i int) (int, string, bool) {
		return 2, "&#8211;", has(s, i, "--") && !ends(s, i, "xn")
	},
	func(s string, i int) (int, string, bool) {
		return 1, "&#8211;", byteAt(s, i) == '-' && startOrSpace(s, i) && endOrSpace(s, i+1)
	},
}

func hasTimes(s string) bool {
	for i := 0; i+2 < len(s); i++ {
		if isDigit(s[i]) && s[i+1] == 'x' && isDigit(s[i+2]) {
			return true
		}
	}
	return false
}

func yearQuoted(quote byte, close string) match {
	return func(s string, i int) (int, string, bool) {
		if byteAt(s, i) == '\'' && digitAt(s, i+1) && digitAt(s, i+2) && byteAt(s, i+3) == quote && closer(s, i+4) {
			return 4, aposFlag + s[i+1:i+3] + close, true
		}
		return 0, "", false
	}
}

func abbreviatedYear(s string, i int) (int, string, bool) {
	c := byteAt(s, i+3)
	ok := byteAt(s, i) == '\'' && digitAt(s, i+1) && digitAt(s, i+2) && c != '%' && !isDigit(c) &&
		!((c == '.' || c == ',') && digitAt(s, i+4))
	return 1, aposFlag, ok
}

func quotedNumber(quote byte, flag, close string) match {
	return func(s string, i int) (int, string, bool) {
		if byteAt(s, i) != quote || !startOrSpace(s, i) || !digitAt(s, i+1) {
			return 0, "", false
		}
		end := numberEnd(s, i+1)
		if byteAt(s, end) != quote {
			return 0, "", false
		}
		return end + 1 - i, flag + s[i+1:end] + close, true
	}
}

func openingSingle(s string, i int) (int, string, bool) {
	ok := byteAt(s, i) == '\'' && (startOrSpace(s, i) || i > 0 && strings.IndexByte("([{\"-", s[i-1]) >= 0 || ends(s, i, "&lt;"))
	return 1, openSQFlag, ok
}

func apostropheInWord(s string, i int) (int, string, bool) {
	ok := byteAt(s, i) == '\'' && !spaceBefore(s, i) && !endOrSpace(s, i+1) &&
		strings.IndexByte(".,:;!?\"'(){}[]-", s[i+1]) < 0 && !has(s, i+1, "&lt;") && !has(s, i+1, "&gt;")
	return 1, aposFlag, ok
}

func openingDouble(s string, i int) (int, string, bool) {
	ok := byteAt(s, i) == '"' && (startOrSpace(s, i) || i > 0 && strings.IndexByte("([{-", s[i-1]) >= 0 || ends(s, i, "&lt;")) &&
		!spaceAt(s, i+1)
	return 1, openQFlag, ok
}

// primes is wptexturize_primes().
func primes(text string, needle byte, prime, open, close string) string {
	quote := func(s string, i int) (int, string, bool) {
		return 1, primeFlag, byteAt(s, i) == needle && closer(s, i+1)
	}
	primeAt := func(s string, i int) (int, string, bool) {
		return 1, prime, byteAt(s, i) == needle && digitAt(s, i-1)
	}
	flag := func(afterDigit bool, with string) match {
		return func(s string, i int) (int, string, bool) {
			return len(primeFlag), with, has(s, i, primeFlag) && digitAt(s, i-1) == afterDigit
		}
	}
	sentences := strings.Split(text, open)
	for key, sentence := range sentences {
		if strings.IndexByte(sentence, needle) < 0 {
			continue
		}
		if key > 0 && !strings.Contains(sentence, close) {
			flagged := replaceMatches(sentence, quote)
			closed, closes := replaceCount(flagged, flag(false, close))
			if closes == 0 {
				at := strings.LastIndex(closed, primeFlag+".")
				if at < 0 {
					at = strings.LastIndex(closed, primeFlag)
				}
				if at >= 0 {
					closed = closed[:at] + close + closed[at+len(primeFlag):]
				}
			}
			primed := replaceMatches(closed, primeAt)
			primed = replaceMatches(primed, flag(true, prime))
			sentence = strings.ReplaceAll(primed, primeFlag, close)
		} else {
			primed := replaceMatches(sentence, primeAt)
			sentence = replaceMatches(primed, func(s string, i int) (int, string, bool) {
				n, _, ok := quote(s, i)
				return n, close, ok
			})
		}
		if needle == '"' {
			sentence = strings.ReplaceAll(sentence, `"`, close)
		}
		sentences[key] = sentence
	}
	return strings.Join(sentences, open)
}

// times is `\b(\d(?(?<=0)[\d\.,]+|[\d\.,]*))x(\d[\d\.,]*)\b` to `$1&#215;$2`.
func times(s string, i int) (int, string, bool) {
	if !digitAt(s, i) || i > 0 && isWord(s[i-1]) {
		return 0, "", false
	}
	x := numberEnd(s, i)
	if s[i] == '0' && x == i+1 {
		return 0, "", false
	}
	word := func(k int) bool { return k >= 0 && k < len(s) && isWord(s[k]) }
	end := -1
	if byteAt(s, x) == 'x' && digitAt(s, x+1) {
		for k := numberEnd(s, x+1); k >= x+2; k-- {
			if word(k-1) != word(k) {
				end = k
				break
			}
		}
	}
	if end < 0 {
		return x - i, s[i:x], true
	}
	return end - i, s[i:x] + "&#215;" + s[x+1:end], true
}

// ampersand is `&(?!#(?:\d+|x[a-f0-9]+);|[a-z1-4]{1,8};)` (case-insensitive)
// to `&#038;`.
func ampersand(s string, i int) (int, string, bool) {
	if byteAt(s, i) != '&' {
		return 0, "", false
	}
	run := func(from int, keep func(byte) bool) int {
		n := 0
		for from+n < len(s) && keep(s[from+n]) {
			n++
		}
		return n
	}
	terminated := func(from, n int) bool { return n > 0 && byteAt(s, from+n) == ';' }
	hex := func(c byte) bool { return isDigit(c) || strings.IndexByte("abcdefABCDEF", c) >= 0 }
	var entity bool
	switch {
	case byteAt(s, i+1) == '#' && (byteAt(s, i+2) == 'x' || byteAt(s, i+2) == 'X'):
		entity = terminated(i+3, run(i+3, hex))
	case byteAt(s, i+1) == '#':
		entity = terminated(i+2, run(i+2, isDigit))
	default:
		n := run(i+1, func(c byte) bool { return isAlpha(c) || c >= '1' && c <= '4' })
		entity = n <= 8 && terminated(i+1, n)
	}
	return 1, "&#038;", !entity
}

// ConvertChars is convert_chars(): a bare `&` becomes `&#038;`.
func ConvertChars(text string) string {
	var b strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] == '&' && i+1 < len(text) && text[i+1] != '#' && !namedReference(text[i+2:]) {
			b.WriteString("&#038;")
			b.WriteByte(text[i+1])
			i++
			continue
		}
		b.WriteByte(text[i])
	}
	return b.String()
}

// namedReference is `[a-z1-4]{1,8};` at the start of s, case-insensitive.
func namedReference(s string) bool {
	n := 0
	for n < len(s) && (isAlpha(s[n]) || s[n] >= '1' && s[n] <= '4') {
		n++
	}
	return n >= 1 && n <= 8 && byteAt(s, n) == ';'
}
