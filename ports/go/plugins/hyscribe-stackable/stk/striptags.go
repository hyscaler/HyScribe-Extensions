// SPDX-License-Identifier: GPL-3.0-only

package stk

import "strings"

func isCSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\v' || c == '\f'
}

func lowerByte(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 32
	}
	return c
}

// StripTags is PHP's strip_tags( $s, $allowed ), allowed a list of tags
// written as "<br>", following php_strip_tags_ex()'s state machine.
func StripTags(s string, allowed []string) string {
	allow := strings.ToLower(strings.Join(allowed, ""))
	var out, tbuf strings.Builder
	state, depth, br := 0, 0, 0
	var inQ, lc byte
	isXML := false
	at := func(i int) byte {
		if i < 0 || i >= len(s) {
			return 0
		}
		return s[i]
	}
	keep := func(c byte) {
		if allow != "" && state == 1 {
			tbuf.WriteByte(c)
		}
	}
	for p := 0; p < len(s); p++ {
		c := s[p]
		switch c {
		case 0:
		case '<':
			if inQ != 0 {
				break
			}
			if isCSpace(at(p + 1)) {
				if state == 0 {
					out.WriteByte(c)
				}
				break
			}
			if state == 0 {
				lc = '<'
				state = 1
				if allow != "" {
					tbuf.Reset()
					tbuf.WriteByte('<')
				}
			} else if state == 1 {
				depth++
			}
		case '(':
			switch state {
			case 2:
				if lc != '"' && lc != '\'' {
					lc = '('
					br++
				}
			case 0:
				out.WriteByte(c)
			default:
				keep(c)
			}
		case ')':
			switch state {
			case 2:
				if lc != '"' && lc != '\'' {
					lc = ')'
					br--
				}
			case 0:
				out.WriteByte(c)
			default:
				keep(c)
			}
		case '>':
			if depth > 0 {
				depth--
				break
			}
			if inQ != 0 {
				break
			}
			switch state {
			case 1:
				lc = '>'
				if isXML && at(p-1) == '-' {
					break
				}
				inQ, state, isXML = 0, 0, false
				if allow != "" {
					tbuf.WriteByte('>')
					if tagAllowed(tbuf.String(), allow) {
						out.WriteString(tbuf.String())
					}
					tbuf.Reset()
				}
			case 2:
				if br == 0 && p >= 1 && lc != '"' && at(p-1) == '?' {
					inQ, state = 0, 0
					tbuf.Reset()
				}
			case 3:
				inQ, state = 0, 0
				tbuf.Reset()
			case 4:
				if p >= 2 && at(p-1) == '-' && at(p-2) == '-' {
					inQ, state = 0, 0
					tbuf.Reset()
				}
			default:
				out.WriteByte(c)
			}
		case '"', '\'':
			if state == 4 {
				break
			} else if state == 2 && at(p-1) != '\\' {
				if lc == c {
					lc = 0
				} else if lc != '\\' {
					lc = c
				}
			} else if state == 0 {
				out.WriteByte(c)
			} else {
				keep(c)
			}
			if state != 0 && p != 0 && (state == 1 || at(p-1) != '\\') && (inQ == 0 || c == inQ) {
				if inQ != 0 {
					inQ = 0
				} else {
					inQ = c
				}
			}
		case '!':
			if state == 1 && at(p-1) == '<' {
				state = 3
				lc = c
			} else if state == 0 {
				out.WriteByte(c)
			} else {
				keep(c)
			}
		case '-':
			if state == 3 && p >= 2 && at(p-1) == '-' && at(p-2) == '!' {
				state = 4
			} else {
				regular(&out, state, c, keep)
			}
		case '?':
			if state == 1 && at(p-1) == '<' {
				br = 0
				state = 2
				break
			}
			regular(&out, state, c, keep)
		case 'E', 'e':
			if state == 3 && p > 6 && strings.EqualFold(s[p-6:p+1], "doctype") {
				state = 1
				break
			}
			regular(&out, state, c, keep)
		case 'l', 'L':
			if state == 2 && p > 4 && strings.EqualFold(s[p-4:p], "<?xm") {
				state = 1
				isXML = true
				break
			}
			regular(&out, state, c, keep)
		default:
			regular(&out, state, c, keep)
		}
	}
	return out.String()
}

func regular(out *strings.Builder, state int, c byte, keep func(byte)) {
	if state == 0 {
		out.WriteByte(c)
		return
	}
	keep(c)
}

// tagAllowed is php_tag_find(): the tag's name, normalized to <name>, is
// among the allowed ones.
func tagAllowed(tag, allow string) bool {
	var n strings.Builder
	state := 0
	for i := 0; i < len(tag); i++ {
		c := lowerByte(tag[i])
		done := false
		switch c {
		case '<':
			n.WriteByte(c)
		case '>':
			done = true
		default:
			if !isCSpace(c) {
				if state == 0 {
					state = 1
				}
				prev, next := byte(0), byte(0)
				if i > 0 {
					prev = tag[i-1]
				}
				if i+1 < len(tag) {
					next = tag[i+1]
				}
				if c != '/' || prev != '<' && next != '>' {
					n.WriteByte(c)
				}
			} else if state == 1 {
				done = true
			}
		}
		if done {
			break
		}
	}
	n.WriteByte('>')
	return strings.Contains(allow, n.String())
}
