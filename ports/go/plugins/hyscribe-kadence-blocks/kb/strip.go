// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import "strings"

// StripTags is strip_tags() with no tags allowed.
func StripTags(s string) string { return stripTags(s, "") }

// StripTagsAllowed is strip_tags() keeping the tags of allowed, written
// as "<a><p>".
func StripTagsAllowed(s, allowed string) string { return stripTags(s, allowed) }

// stripTags is PHP's php_strip_tags_ex(): its states are text (0), a tag
// (1), a processing instruction (2), a declaration (3) and a comment (4).
func stripTags(s, allow string) string {
	allow = strings.ToLower(allow)
	at := func(i int) byte {
		if i >= 0 && i < len(s) {
			return s[i]
		}
		return 0
	}
	var out, tag strings.Builder
	state, depth, br := 0, 0, 0
	var inQ, lc byte
	isXML := false
	for p := 0; p < len(s); p++ {
		c := s[p]
		switch state {
		case 0:
			switch c {
			case 0:
			case '<':
				if inQ != 0 {
					break
				}
				if isSpace(at(p + 1)) {
					out.WriteByte(c)
					break
				}
				lc, state = '<', 1
				tag.Reset()
				tag.WriteByte('<')
			case '>':
				if depth > 0 {
					depth--
					break
				}
				if inQ != 0 {
					break
				}
				out.WriteByte(c)
			default:
				out.WriteByte(c)
			}
		case 1:
			switch c {
			case 0:
			case '<':
				if inQ != 0 {
					break
				}
				if isSpace(at(p + 1)) {
					tag.WriteByte(c)
					break
				}
				depth++
			case '>':
				if depth > 0 {
					depth--
					break
				}
				if inQ != 0 {
					break
				}
				lc = '>'
				if isXML && at(p-1) == '-' {
					break
				}
				inQ, state, isXML = 0, 0, false
				if allow != "" {
					tag.WriteByte('>')
					if tagAllowed(tag.String(), allow) {
						out.WriteString(tag.String())
					}
				}
				tag.Reset()
			case '"', '\'':
				if p != 0 && (inQ == 0 || c == inQ) {
					if inQ != 0 {
						inQ = 0
					} else {
						inQ = c
					}
				}
				tag.WriteByte(c)
			case '!':
				if at(p-1) == '<' {
					state, lc = 3, c
					break
				}
				tag.WriteByte(c)
			case '?':
				if at(p-1) == '<' {
					br, state = 0, 2
					break
				}
				tag.WriteByte(c)
			default:
				tag.WriteByte(c)
			}
		case 2:
			switch c {
			case '(':
				if lc != '"' && lc != '\'' {
					lc = '('
					br++
				}
			case ')':
				if lc != '"' && lc != '\'' {
					lc = ')'
					br--
				}
			case '>':
				if depth > 0 {
					depth--
					break
				}
				if inQ != 0 {
					break
				}
				if br == 0 && lc != '"' && at(p-1) == '?' {
					inQ, state = 0, 0
					tag.Reset()
				}
			case '"', '\'':
				if p >= 1 && at(p-1) != '\\' {
					if lc == c {
						lc = 0
					} else if lc != '\\' {
						lc = c
					}
				}
				if p != 0 && (inQ == 0 || c == inQ) {
					if inQ != 0 {
						inQ = 0
					} else {
						inQ = c
					}
				}
			case 'l', 'L':
				if p > 4 && (at(p-1) == 'm' || at(p-1) == 'M') && (at(p-2) == 'x' || at(p-2) == 'X') && at(p-3) == '?' && at(p-4) == '<' {
					state, isXML = 1, true
				}
			}
		case 3:
			switch c {
			case '>':
				if depth > 0 {
					depth--
					break
				}
				if inQ != 0 {
					break
				}
				inQ, state = 0, 0
				tag.Reset()
			case '"', '\'':
				if p != 0 && at(p-1) != '\\' && (inQ == 0 || c == inQ) {
					if inQ != 0 {
						inQ = 0
					} else {
						inQ = c
					}
				}
			case '-':
				if p >= 2 && at(p-1) == '-' && at(p-2) == '!' {
					state = 4
				}
			case 'E', 'e':
				if p > 6 && strings.EqualFold(s[p-6:p], "doctyp") {
					state = 1
				}
			}
		case 4:
			if c == '>' && inQ == 0 && p >= 2 && at(p-1) == '-' && at(p-2) == '-' {
				inQ, state = 0, 0
				tag.Reset()
			}
		}
	}
	return out.String()
}

// tagAllowed is php_tag_find(): the tag reduced to "<name>", looked for in
// the allowed set as a substring.
func tagAllowed(tag, set string) bool {
	var norm strings.Builder
	started := false
	for t := 0; t < len(tag); t++ {
		c := tag[t]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c == '>' {
			break
		}
		if c == '<' {
			norm.WriteByte(c)
			continue
		}
		if isSpace(c) {
			if started {
				break
			}
			continue
		}
		started = true
		if c != '/' || (tag[t-1] != '<' && (t+1 >= len(tag) || tag[t+1] != '>')) {
			norm.WriteByte(c)
		}
	}
	norm.WriteByte('>')
	return strings.Contains(set, norm.String())
}

// removeScriptStyle is preg_replace( '@<(script|style)[^>]*?>.*?</\1>@si',
// ”, $s ): each element closed by its own name.
func removeScriptStyle(s string) string {
	lower := strings.ToLower(s)
	var out strings.Builder
	for i := 0; i < len(s); {
		name := ""
		for _, n := range []string{"script", "style"} {
			if strings.HasPrefix(lower[i:], "<"+n) {
				name = n
			}
		}
		if name == "" {
			out.WriteByte(s[i])
			i++
			continue
		}
		open := strings.IndexByte(lower[i:], '>')
		end := -1
		if open >= 0 {
			end = strings.Index(lower[i+open+1:], "</"+name+">")
		}
		if end < 0 {
			out.WriteByte(s[i])
			i++
			continue
		}
		i += open + 1 + end + len(name) + 3
	}
	return out.String()
}
