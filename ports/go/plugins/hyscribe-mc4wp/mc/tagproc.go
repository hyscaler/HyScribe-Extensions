// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"strconv"
	"strings"
)

type tagAttr struct {
	name                 string // as written
	start, length        int    // the whole attribute
	valueStart, valueLen int
	boolean              bool
}

// TagProc is the part of WP_HTML_Tag_Processor the plugin uses: walking
// the tags and reading their attributes.
type TagProc struct {
	html    string
	at      int
	matched bool
	closing bool
	nameAt  int
	nameLen int
	attrs   map[string]*tagAttr
	order   []string
}

// NewTagProc reads html.
func NewTagProc(html string) *TagProc { return &TagProc{html: html} }

const alpha = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// NextTag is next_tag(): the next opening tag.
func (p *TagProc) NextTag() bool {
	for p.nextToken() {
		if p.matched && !p.closing {
			return true
		}
	}
	return false
}

func (p *TagProc) afterTag() {
	p.matched, p.closing = false, false
	p.attrs, p.order = nil, nil
}

// nextToken finds the next tag, skipping text, comments and the contents
// of the elements whose text is raw.
func (p *TagProc) nextToken() bool {
	p.afterTag()
	html := p.html
	end := len(html)
	for p.at < end {
		rel := strings.IndexByte(html[p.at:], '<')
		if rel < 0 {
			p.at = end
			return false
		}
		at := p.at + rel
		if at+1 >= end {
			return false
		}
		closing := html[at+1] == '/'
		nameAt := at + 1
		if closing {
			nameAt++
		}
		if nameAt < end && strings.IndexByte(alpha, html[nameAt]) >= 0 {
			nameLen := span(html, alpha, nameAt)
			nameLen += cspan(html, " \t\f\r\n/>", nameAt+nameLen)
			was := p.at
			p.at = nameAt + nameLen
			p.closing, p.nameAt, p.nameLen = closing, nameAt, nameLen
			p.attrs = map[string]*tagAttr{}
			for p.nextAttr() {
			}
			if p.at >= end {
				p.at = was
				p.attrs = nil
				return false
			}
			close := strings.IndexByte(html[p.at:], '>')
			if close < 0 {
				p.at = was
				p.attrs = nil
				return false
			}
			p.at += close + 1
			p.matched = true
			if !closing && !p.skipRaw() {
				// An element whose closer is missing is incomplete input.
				p.at, p.matched, p.attrs = end, false, nil
				return false
			}
			return true
		}
		if nameAt >= end {
			return false
		}
		if !closing && html[at+1] == '!' {
			p.at = commentSkip(html, at)
			continue
		}
		if html[nameAt] == '>' {
			p.at = nameAt + 1
			if !closing {
				p.at = at + 1
			}
			continue
		}
		if c := strings.IndexByte(html[at+1:], '>'); c >= 0 && (closing || html[at+1] == '?') {
			p.at = at + 1 + c + 1
			continue
		}
		p.at = at + 1
	}
	return false
}

// commentSkip is where a comment, doctype or bogus comment at `<!` ends.
func commentSkip(html string, at int) int {
	end := len(html)
	if strings.HasPrefix(html[at+2:], "--") {
		closer := at + 4
		dashes := span(html, "-", closer)
		if closer+dashes < end && html[closer+dashes] == '>' {
			return closer + dashes + 1
		}
		for i := closer; i < end; i++ {
			rel := strings.Index(html[i:], "--")
			if rel < 0 {
				return end
			}
			c := i + rel
			if c+2 < end && html[c+2] == '>' {
				return c + 3
			}
			if c+3 < end && html[c+2] == '!' && html[c+3] == '>' {
				return c + 4
			}
			i = c
		}
		return end
	}
	if c := strings.IndexByte(html[at+1:], '>'); c >= 0 {
		return at + 1 + c + 1
	}
	return end
}

func cspan(s, set string, at int) int {
	n := 0
	for at+n < len(s) && strings.IndexByte(set, s[at+n]) < 0 {
		n++
	}
	return n
}

func (p *TagProc) nextAttr() bool {
	html := p.html
	end := len(html)
	p.at += span(html, " \t\f\r\n/", p.at)
	if p.at >= end || html[p.at] == '>' {
		return false
	}
	nameLen := cspan(html, "=/> \t\f\r\n", p.at)
	if html[p.at] == '=' {
		nameLen = 1 + cspan(html, "=/> \t\f\r\n", p.at+1)
	}
	if nameLen == 0 || p.at+nameLen >= end {
		return false
	}
	a := &tagAttr{name: html[p.at : p.at+nameLen], start: p.at}
	p.at += nameLen
	p.at += span(html, " \t\f\r\n", p.at)
	if p.at >= end {
		return false
	}
	attrEnd := a.start + nameLen
	if html[p.at] == '=' {
		p.at++
		p.at += span(html, " \t\f\r\n", p.at)
		if p.at >= end {
			return false
		}
		switch q := html[p.at]; q {
		case '"', '\'':
			a.valueStart = p.at + 1
			closeAt := strings.IndexByte(html[a.valueStart:], q)
			if closeAt < 0 {
				closeAt = end - a.valueStart
			}
			a.valueLen = closeAt
			attrEnd = a.valueStart + closeAt + 1
		default:
			a.valueStart = p.at
			a.valueLen = cspan(html, "> \t\f\r\n", p.at)
			attrEnd = a.valueStart + a.valueLen
		}
		p.at = attrEnd
	} else {
		a.valueStart, a.boolean = p.at, true
	}
	if attrEnd >= end {
		p.at = end
		return false
	}
	a.length = attrEnd - a.start
	if p.closing {
		return true
	}
	key := strings.ToLower(strings.ReplaceAll(a.name, "\x00", "\uFFFD"))
	if _, dup := p.attrs[key]; !dup {
		p.attrs[key] = a
		p.order = append(p.order, key)
	}
	return true
}

var rawElements = []string{"SCRIPT", "IFRAME", "NOEMBED", "NOFRAMES", "STYLE", "TEXTAREA", "TITLE", "XMP"}

// skipRaw moves past the text of an element whose contents are not markup;
// false when its closing tag is missing.
func (p *TagProc) skipRaw() bool {
	tag := p.Tag()
	if !contains(rawElements, tag) {
		return true
	}
	lower := strings.ToLower(p.html)
	closer := "</" + strings.ToLower(tag)
	for i := p.at; i < len(p.html); {
		rel := strings.Index(lower[i:], closer)
		if rel < 0 {
			return false
		}
		at := i + rel + len(closer)
		if at < len(p.html) && strings.IndexByte(" \t\f\r\n/>", p.html[at]) >= 0 {
			p.at = i + rel
			return true
		}
		i = at
	}
	return false
}

// Tag is get_tag(): the tag name in upper case.
func (p *TagProc) Tag() string {
	if !p.matched {
		return ""
	}
	return strings.ToUpper(p.html[p.nameAt : p.nameAt+p.nameLen])
}

// AttrNames is get_attribute_names_with_prefix( ” ).
func (p *TagProc) AttrNames() []string { return append([]string(nil), p.order...) }

// Attr is get_attribute(): ok is false when absent, and a boolean
// attribute's value is "".
func (p *TagProc) Attr(name string) (string, bool) {
	a, ok := p.attrs[strings.ToLower(name)]
	if !ok {
		return "", false
	}
	if a.boolean {
		return "", true
	}
	return DecodeAttribute(p.html[a.valueStart : a.valueStart+a.valueLen]), true
}

// DecodeAttribute is WP_HTML_Decoder::decode_attribute().
func DecodeAttribute(text string) string {
	if !strings.Contains(text, "&") {
		return text
	}
	var b strings.Builder
	was := 0
	for at := 0; at < len(text); {
		rel := strings.IndexByte(text[at:], '&')
		if rel < 0 {
			break
		}
		ref := at + rel
		if r, n, ok := readReference(text, ref); ok {
			b.WriteString(text[was:ref])
			b.WriteString(r)
			at = ref + n
			was = at
			continue
		}
		at = ref + 1
	}
	b.WriteString(text[was:])
	return b.String()
}

var windows1252 = [32]rune{0x20AC, 0x81, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021, 0x02C6, 0x2030, 0x0160, 0x2039,
	0x0152, 0x8D, 0x017D, 0x8F, 0x90, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014, 0x02DC, 0x2122, 0x0161,
	0x203A, 0x0153, 0x9D, 0x017E, 0x0178}

// readReference is read_character_reference( 'attribute', ... ).
func readReference(text string, at int) (string, int, bool) {
	n := len(text)
	if at+1 >= n {
		return "", 0, false
	}
	if text[at+1] == '#' {
		if at+2 >= n {
			return "", 0, false
		}
		digitsAt, set, max, base := at+2, "0123456789", 7, 10
		if text[digitsAt] == 'x' || text[digitsAt] == 'X' {
			digitsAt, set, max, base = digitsAt+1, "0123456789abcdefABCDEF", 6, 16
		}
		zeros := span(text, "0", digitsAt)
		count := span(text, set, digitsAt+zeros)
		after := digitsAt + zeros + count
		endAt := after
		if after < n && text[after] == ';' {
			endAt++
		}
		if count == 0 && zeros == 0 {
			return "", 0, false
		}
		if count == 0 || count > max {
			return "\uFFFD", endAt - at, true
		}
		var cp int64
		for _, c := range text[digitsAt+zeros : after] {
			d, _ := strconv.ParseInt(string(c), 16, 64)
			cp = cp*int64(base) + d
		}
		if cp >= 0x80 && cp <= 0x9f {
			cp = int64(windows1252[cp-0x80])
		}
		if cp > 0x10ffff || cp >= 0xd800 && cp <= 0xdfff {
			return "\uFFFD", endAt - at, true
		}
		return string(rune(cp)), endAt - at, true
	}
	if at+3 > n {
		return "", 0, false
	}
	best := 0
	for l := 1; l <= 32 && at+1+l <= n; l++ {
		if _, ok := html5Refs[text[at+1:at+1+l]]; ok {
			best = l
		}
	}
	if best == 0 {
		return "", 0, false
	}
	name := text[at+1 : at+1+best]
	after := at + 1 + best
	if name[len(name)-1] != ';' && after < n {
		c := text[after]
		if c == '=' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' {
			return "", 0, false
		}
	}
	return html5Refs[name], after - at, true
}

func span(s, set string, at int) int {
	n := 0
	for at+n < len(s) && strings.IndexByte(set, s[at+n]) >= 0 {
		n++
	}
	return n
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
