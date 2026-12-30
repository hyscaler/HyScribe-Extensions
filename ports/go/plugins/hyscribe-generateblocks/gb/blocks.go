// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"strings"
)

// Block is a parsed block as parse_blocks() answers it. A freeform block
// has no name; a nil entry of Content stands for an inner block.
type Block struct {
	Name      string
	Attrs     V
	Inner     []*Block
	InnerHTML string
	Content   []*string
}

const nameChars = "abcdefghijklmnopqrstuvwxyz0123456789-_"

type delimiter struct {
	at, length   int
	name         string
	json         string
	closer, void bool
}

// nextDelimiter is WP_Block_Processor::next_delimiter() from at: ok false
// when the document has no more, or ends inside one.
func nextDelimiter(text string, at int) (delimiter, bool) {
	end := len(text)
	for at < end {
		rel := strings.Index(text[at:], "<!--")
		if rel < 0 {
			return delimiter{}, false
		}
		open := at + rel
		ws := open + 4
		if ws >= end {
			return delimiter{}, false
		}
		wsLen := span(text, " \t\f\r\n", ws)
		prefix := ws + wsLen
		if prefix >= end {
			return delimiter{}, false
		}
		if wsLen == 0 {
			at = commentEnd(text, open, end)
			continue
		}
		closer := false
		if text[prefix] == '/' {
			closer = true
			prefix++
		}
		if prefix < end && !strings.HasPrefix(text[prefix:], "wp:") {
			if (prefix+2 >= end && strings.HasSuffix(text, "wp")) || (prefix+1 >= end && strings.HasSuffix(text, "w")) {
				return delimiter{}, false
			}
			at = commentEnd(text, open, end)
			continue
		}
		nsAt := prefix + 3
		if nsAt >= end {
			return delimiter{}, false
		}
		if text[nsAt] < 'a' || text[nsAt] > 'z' {
			at = commentEnd(text, open, end)
			continue
		}
		nsLen := 1 + span(text, nameChars, nsAt+1)
		sep := nsAt + nsLen
		if sep >= end {
			return delimiter{}, false
		}
		nameAt, nameLen := nsAt, nsLen
		if text[sep] == '/' {
			nameAt = sep + 1
			if nameAt >= end {
				return delimiter{}, false
			}
			if text[nameAt] < 'a' || text[nameAt] > 'z' {
				at = commentEnd(text, open, end)
				continue
			}
			nameLen = 1 + span(text, nameChars, nameAt+1)
		}
		if nameAt+nameLen >= end {
			return delimiter{}, false
		}
		afterName := nameAt + nameLen
		afterLen := span(text, " \t\f\r\n", afterName)
		jsonAt := afterName + afterLen
		if jsonAt >= end {
			return delimiter{}, false
		}
		if afterLen == 0 {
			at = commentEnd(text, open, end)
			continue
		}
		hasJSON := text[jsonAt] == '{'
		after := commentEnd(text, open, end)
		if after >= end && !strings.HasSuffix(text, "-->") && !strings.HasSuffix(text, "--!>") {
			return delimiter{}, false
		}
		if text[after-2] == '!' {
			at = after
			continue
		}
		closing := after - 3
		voidLen := 0
		if text[closing-1] == '/' {
			voidLen = 1
		}
		d := delimiter{at: open, length: closing + 3 - open, closer: closer, void: voidLen == 1}
		d.name = text[nsAt : nameAt+nameLen]
		if !strings.Contains(d.name, "/") {
			d.name = "core/" + d.name
		}
		if !hasJSON {
			if afterName+afterLen == closing-voidLen {
				return d, true
			}
			at = after
			continue
		}
		jsonLen, wsAfter := 0, 0
		matched := false
	scan:
		for c := closing - voidLen - 1; c > jsonAt; c-- {
			switch text[c] {
			case ' ', '\t', '\f', '\r', '\n':
				wsAfter++
			case '}':
				jsonLen = c - jsonAt + 1
				matched = true
				break scan
			default:
				break scan
			}
		}
		if !matched || jsonLen == 0 || wsAfter == 0 {
			at = after
			continue
		}
		d.json = text[jsonAt : jsonAt+jsonLen]
		return d, true
	}
	return delimiter{}, false
}

func span(s, set string, at int) int {
	n := 0
	for at+n < len(s) && strings.IndexByte(set, s[at+n]) >= 0 {
		n++
	}
	return n
}

// commentEnd is WP_Block_Processor::find_html_comment_end().
func commentEnd(text string, open, end int) int {
	dashes := span(text, "-", open+2)
	if open+2+dashes < end && text[open+2+dashes] == '>' {
		return open + 2 + dashes + 1
	}
	now := open + 4
	for now < end {
		rel := strings.Index(text[now:end], "--")
		if rel < 0 {
			return end
		}
		at := now + rel
		closer := at + 2 + span(text[:end], "-", at+2)
		if closer < end && text[closer] == '!' {
			closer++
		}
		if closer < end && text[closer] == '>' {
			return closer + 1
		}
		now = closer
	}
	return end
}

// attrsOf is the delimiter's attributes: an empty array without JSON,
// null where it does not decode to an array.
func (d delimiter) attrs() V {
	if d.json == "" {
		return NewArray()
	}
	v, ok := DecodeJSON(strings.ToValidUTF8(d.json, "\uFFFD"))
	if !ok || v.K != Arr {
		return none
	}
	return v
}

type frame struct {
	block                      *Block
	tokenStart, tokenLen, prev int
	leading                    int
}

// ParseBlocks is parse_blocks() as WordPress 7.2's WP_Block_Parser answers it.
func ParseBlocks(doc string) []*Block {
	var out []*Block
	var stack []*frame
	offset, at := 0, 0
	freeform := func(html string) *Block {
		return &Block{Attrs: NewArray(), InnerHTML: html, Content: []*string{&html}}
	}
	addHTML := func(b *Block, html string) {
		if html != "" {
			b.InnerHTML += html
			b.Content = append(b.Content, &html)
		}
	}
	addInner := func(b *Block, start, length, last int) {
		parent := stack[len(stack)-1]
		parent.block.Inner = append(parent.block.Inner, b)
		addHTML(parent.block, doc[parent.prev:start])
		parent.block.Content = append(parent.block.Content, nil)
		if last < 0 {
			last = start + length
		}
		parent.prev = last
	}
	for {
		d, ok := nextDelimiter(doc, at)
		if !ok {
			if len(stack) == 0 {
				if offset < len(doc) {
					out = append(out, freeform(doc[offset:]))
				}
				return out
			}
			var last *Block
			lastOpener, lastLeading := len(doc), -1
			for len(stack) > 0 {
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				if lastOpener != top.prev {
					addHTML(top.block, doc[top.prev:lastOpener])
				}
				if last != nil {
					top.block.Content = append(top.block.Content, nil)
					top.block.Inner = append(top.block.Inner, last)
				}
				last, lastOpener, lastLeading = top.block, top.tokenStart, top.leading
			}
			if lastLeading >= 0 && lastOpener > lastLeading {
				out = append(out, freeform(doc[lastLeading:lastOpener]))
			}
			return append(out, last)
		}
		at = d.at + d.length
		leading := -1
		if d.at > offset {
			leading = offset
		}
		switch {
		case d.void:
			b := &Block{Name: d.name, Attrs: d.attrs()}
			if len(stack) == 0 {
				if leading >= 0 {
					out = append(out, freeform(doc[leading:d.at]))
				}
				out = append(out, b)
			} else {
				addInner(b, d.at, d.length, -1)
			}
			offset = d.at + d.length
		case d.closer:
			switch len(stack) {
			case 0:
				if offset < len(doc) {
					out = append(out, freeform(doc[offset:]))
				}
				return out
			case 1:
				top := stack[0]
				stack = stack[:0]
				addHTML(top.block, doc[top.prev:d.at])
				if top.leading >= 0 {
					out = append(out, freeform(doc[top.leading:top.tokenStart]))
				}
				out = append(out, top.block)
			default:
				top := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				addHTML(top.block, doc[top.prev:d.at])
				top.prev = d.at + d.length
				addInner(top.block, top.tokenStart, top.tokenLen, d.at+d.length)
			}
			offset = d.at + d.length
		default:
			stack = append(stack, &frame{block: &Block{Name: d.name, Attrs: d.attrs()},
				tokenStart: d.at, tokenLen: d.length, prev: d.at + d.length, leading: leading})
			offset = d.at + d.length
		}
	}
}

// PHP is the block as the array parse_blocks() answers.
func (b *Block) PHP() V {
	a := NewArray()
	if b.Name == "" {
		a.Set("blockName", none)
	} else {
		a.Set("blockName", S(b.Name))
	}
	a.Set("attrs", b.Attrs)
	inner := NewArray()
	for _, x := range b.Inner {
		inner.Push(x.PHP())
	}
	a.Set("innerBlocks", inner)
	a.Set("innerHTML", S(b.InnerHTML))
	content := NewArray()
	for _, c := range b.Content {
		if c == nil {
			content.Push(none)
		} else {
			content.Push(S(*c))
		}
	}
	a.Set("innerContent", content)
	return a
}

// withInner are the blocks whose render callbacks read their inner blocks:
// the Query and the Looper render them again for each post, and the Buttons
// block counts them.
var withInner = []string{"generateblocks/query", "generateblocks/looper", "generateblocks/button-container"}

// Handed is the block a render_block filter of the plugin is handed as
// JSON, decoded as far as the filter reads it; ok is false for one it
// leaves as it is: another plugin's, of which only the name is read, or
// one that does not decode. The late filter reads only the block's name and
// attributes, the render callbacks the inner blocks of withInner and of a
// block with a dynamic tag in it. So a Container that holds a long part of
// the page is decoded without it, where both filters decoded it whole.
func Handed(raw string, late bool) (*Block, bool) {
	name, ok := BlockName(raw)
	if !ok || !Renders(name) {
		return nil, false
	}
	inner := !late && (contains(withInner, name) || strings.Contains(raw, "{{"))
	v, ok := DecodeBlock(raw, inner)
	if !ok {
		return nil, false
	}
	return FromPHP(v), true
}

// FromPHP reads a parsed block back from its array.
func FromPHP(v V) *Block {
	b := &Block{Name: v.Get("blockName").String(), Attrs: v.Get("attrs"), InnerHTML: v.Get("innerHTML").String()}
	for _, x := range v.Get("innerBlocks").Values() {
		b.Inner = append(b.Inner, FromPHP(x))
	}
	for _, c := range v.Get("innerContent").Values() {
		if c.K == Null {
			b.Content = append(b.Content, nil)
		} else {
			s := c.String()
			b.Content = append(b.Content, &s)
		}
	}
	return b
}
