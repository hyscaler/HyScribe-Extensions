// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import (
	"strings"
	"unicode/utf8"
)

// tagTypes are the form-tag types Contact Form 7 6.2.6 registers, in
// order, and whether each takes a name (`name-attr`).
var tagTypes = []struct {
	name  string
	named bool
}{
	{"acceptance", true}, {"checkbox", true}, {"checkbox*", true}, {"radio", true},
	{"count", true}, {"date", true}, {"date*", true}, {"file", true}, {"file*", true},
	{"hidden", true}, {"number", true}, {"number*", true}, {"range", true}, {"range*", true},
	{"quiz", true}, {"captchac", true}, {"captchar", true}, {"reflection", true},
	{"output", true}, {"response", false}, {"select", true}, {"select*", true},
	{"stripe", false}, {"submit", false}, {"text", true}, {"text*", true}, {"email", true},
	{"email*", true}, {"url", true}, {"url*", true}, {"tel", true}, {"tel*", true},
	{"textarea", true}, {"textarea*", true}, {"turnstile", false},
}

// isWS is a character of wpcf7_get_unicode_whitespaces().
func isWS(r rune) bool {
	switch {
	case r >= 0x9 && r <= 0xd, r == ' ', r == 0x85, r == 0xa0, r == 0x1680,
		r >= 0x2000 && r <= 0x200a, r == 0x2028, r == 0x2029, r == 0x202f, r == 0x205f, r == 0x3000:
		return true
	}
	return false
}

func wsEnd(s string, at int) int {
	for at < len(s) {
		r, n := utf8.DecodeRuneInString(s[at:])
		if !isWS(r) {
			break
		}
		at += n
	}
	return at
}

// tail is `(?:[ws]+(\/))?\]` at at: where it ends, or -1.
func tail(s string, at int) int {
	if spaces := wsEnd(s, at); spaces > at && strings.HasPrefix(s[spaces:], "/]") {
		return spaces + 2
	}
	if strings.HasPrefix(s[at:], "]") {
		return at + 1
	}
	return -1
}

// afterType is the attributes and the end of the closing bracket of a
// form-tag whose type ends at at.
func afterType(s string, at int) (string, int, bool) {
	from := wsEnd(s, at)
	if from == at {
		end := tail(s, at)
		return "", end, end >= 0
	}
	for x := from; x < len(s); {
		if end := tail(s, x); end >= 0 {
			return s[from:x], end, true
		}
		_, n := utf8.DecodeRuneInString(s[x:])
		x += n
	}
	return "", 0, false
}

type found struct {
	end            int
	opened, closed bool
	named          bool
	typ, attr      string
}

// matchAt is the form-tag regex tried at start, its leading `\[?` taken or
// not.
func matchAt(s string, start int, opened bool) (found, bool) {
	open := start
	if opened {
		if s[start] != '[' {
			return found{}, false
		}
		open++
	}
	if !strings.HasPrefix(s[open:], "[") {
		return found{}, false
	}
	after := s[open+1:]
	for _, t := range tagTypes {
		if !strings.HasPrefix(after, t.name) {
			continue
		}
		attr, end, ok := afterType(s, open+1+len(t.name))
		if !ok {
			continue
		}
		if bracket := strings.IndexByte(s[end:], '['); bracket >= 0 &&
			strings.HasPrefix(s[end+bracket:], "[/"+t.name+"]") {
			end += bracket + 3 + len(t.name)
		}
		closed := strings.HasPrefix(s[end:], "]")
		if closed {
			end++
		}
		return found{end: end, opened: opened, closed: closed, named: t.named, typ: t.name, attr: attr}, true
	}
	return found{}, false
}

// Tag is a scanned form-tag, as WPCF7_FormTag holds it.
type Tag struct {
	Type, Basetype, Name string
	Options              []string
	// Values are the pipes' befores, trimmed; Pipes each value's before
	// and after.
	Values []string
	Pipes  [][2]string
}

// Scan is WPCF7_FormTagsManager::scan( $s ): the form-tags in order.
func Scan(s string) []Tag {
	s = strings.ToValidUTF8(s, "\uFFFD")
	var tags []Tag
	for at := 0; at < len(s); {
		hit, ok := matchAt(s, at, true)
		if !ok {
			hit, ok = matchAt(s, at, false)
		}
		if !ok {
			_, n := utf8.DecodeRuneInString(s[at:])
			at += n
			continue
		}
		at = hit.end
		if hit.opened && hit.closed {
			continue
		}
		options, raw, ok := parseAtts(hit.attr)
		tag := Tag{Type: hit.typ, Basetype: strings.Trim(hit.typ, "*")}
		if hit.named {
			if !ok || len(options) == 0 || !isName(options[0]) {
				continue
			}
			tag.Name = strings.ReplaceAll(options[0], ".", "_")
			options = options[1:]
		}
		tag.Options = options
		for _, text := range raw {
			before, after := text, text
			if bar := strings.IndexByte(text, '|'); bar >= 0 {
				before, after = text[:bar], text[bar+1:]
			}
			pipe := [2]string{StripWS(before), StripWS(after)}
			tag.Pipes = append(tag.Pipes, pipe)
			tag.Values = append(tag.Values, strings.Trim(pipe[0], " \t\n\r\x00\x0b"))
		}
		tags = append(tags, tag)
	}
	return tags
}

// Option is WPCF7_FormTag::get_option( $name ): each option's text after
// `name:`, the name matched without case and the text never empty.
func (t Tag) Option(name string) []string {
	var found []string
	for _, o := range t.Options {
		if len(o) > len(name)+1 && strings.EqualFold(o[:len(name)], name) && o[len(name)] == ':' {
			found = append(found, o[len(name)+1:])
		}
	}
	return found
}

// HasOption is WPCF7_FormTag::has_option( $name ).
func (t Tag) HasOption(name string) bool {
	for _, o := range t.Options {
		if strings.EqualFold(o, name) || len(o) > len(name)+1 && strings.EqualFold(o[:len(name)], name) && o[len(name)] == ':' {
			return true
		}
	}
	return false
}

// StripWS is wpcf7_strip_whitespaces(): leading and trailing Unicode
// whitespace and U+FEFF.
func StripWS(s string) string {
	return strings.TrimFunc(s, func(r rune) bool { return isWS(r) || r == 0xfeff })
}

// isName is wpcf7_is_name().
func isName(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		letter := c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		if !letter && (i == 0 || !(c >= '0' && c <= '9' || strings.IndexByte("-_:.", c) >= 0)) {
			return false
		}
	}
	return s != ""
}

func optionChar(r rune) bool {
	return r < 0x80 && (r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' ||
		strings.ContainsRune("-+*=:.!?#$&@_/|%", r)) || isWS(r)
}

// quoted is whether s is nothing but quoted values and whitespace.
func quoted(s string) bool {
	for {
		s = strings.TrimLeftFunc(s, isWS)
		if s == "" {
			return true
		}
		q := s[0]
		if q != '"' && q != '\'' {
			return false
		}
		end := strings.IndexByte(s[1:], q)
		if end < 0 {
			return false
		}
		s = s[end+2:]
	}
}

// parseAtts is WPCF7_FormTagsManager::parse_atts(): the options and the
// quoted values; ok is false where it answers the text instead.
func parseAtts(s string) (options, values []string, ok bool) {
	s = noBreaks(s)
	s = StripWS(s)
	quote := strings.IndexAny(s, `"'`)
	if quote < 0 {
		quote = len(s)
	}
	head := s[:quote]
	if strings.IndexFunc(head, func(r rune) bool { return !optionChar(r) }) >= 0 || !quoted(s[quote:]) {
		return nil, nil, false
	}
	if head = StripWS(head); head != "" && head != "0" {
		options = strings.FieldsFunc(head, isWS)
	}
	for rest := s[quote:]; rest != ""; {
		q := strings.IndexAny(rest, `"'`)
		if q < 0 {
			break
		}
		end := strings.IndexByte(rest[q+1:], rest[q])
		values = append(values, rest[q+1:q+1+end])
		rest = rest[q+2+end:]
	}
	return options, values, true
}

// noBreaks is preg_replace( '/[\x{00a0}\x{200b}]+/u', ' ', $s ).
func noBreaks(s string) string {
	var b strings.Builder
	run := false
	for _, r := range s {
		space := r == 0xa0 || r == 0x200b
		if !space {
			b.WriteRune(r)
		} else if !run {
			b.WriteByte(' ')
		}
		run = space
	}
	return b.String()
}
