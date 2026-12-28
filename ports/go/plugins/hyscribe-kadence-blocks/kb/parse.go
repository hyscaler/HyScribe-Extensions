// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import "strings"

// Block is one block as parse_blocks() answers it. Name is "" for
// freeform HTML (PHP's null), Content holds the HTML pieces with a nil
// where each inner block goes.
type Block struct {
	Name    string
	Attrs   V
	Inner   []*Block
	HTML    string
	Content []*string
}

type token struct {
	kind       byte // 'o' opener, 'c' closer, 'v' void
	name       string
	attrs      V
	start, end int
}

func isNameStart(c byte) bool { return c >= 'a' && c <= 'z' }

func isNameByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-'
}

func skipSpace(s string, i int) (int, bool) {
	from := i
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	return i, i > from
}

// delimiter reads the block comment at s[at:], which starts with "<!--":
// WP_Block_Parser's pattern, by hand.
func delimiter(s string, at int) (token, bool) {
	t := token{start: at}
	i, ok := skipSpace(s, at+4)
	if !ok {
		return t, false
	}
	if i < len(s) && s[i] == '/' {
		t.kind = 'c'
		i++
	}
	if !strings.HasPrefix(s[i:], "wp:") {
		return t, false
	}
	i += 3
	word := func() string {
		from := i
		if i < len(s) && isNameStart(s[i]) {
			i++
			for i < len(s) && isNameByte(s[i]) {
				i++
			}
		}
		return s[from:i]
	}
	first := word()
	if first == "" {
		return t, false
	}
	t.name = "core/" + first
	if i < len(s) && s[i] == '/' {
		back := i
		i++
		if second := word(); second != "" {
			t.name = first + "/" + second
		} else {
			i = back
		}
	}
	if i, ok = skipSpace(s, i); !ok {
		return t, false
	}
	hasAttrs := false
	if i < len(s) && s[i] == '{' {
		if end := attrsEnd(s, i); end > 0 {
			raw := s[i : end+1]
			if v, good := DecodeJSON(raw); good {
				t.attrs = v
			}
			hasAttrs = true
			i, _ = skipSpace(s, end+1)
		}
	}
	void := false
	if i < len(s) && s[i] == '/' {
		void = true
		i++
	}
	if !strings.HasPrefix(s[i:], "-->") {
		return t, false
	}
	t.end = i + 3
	if t.kind != 'c' {
		t.kind = 'o'
		if void {
			t.kind = 'v'
		}
		if !hasAttrs {
			t.attrs = NewArray()
		}
	}
	return t, true
}

// attrsEnd is the index of the "}" that closes a block's attributes: the
// first one followed by spaces, an optional "/" and "-->".
func attrsEnd(s string, open int) int {
	for j := open + 1; j < len(s); j++ {
		if s[j] != '}' {
			continue
		}
		k, ok := skipSpace(s, j+1)
		if !ok {
			continue
		}
		if k < len(s) && s[k] == '/' {
			k++
		}
		if strings.HasPrefix(s[k:], "-->") {
			return j
		}
	}
	return -1
}

func nextToken(s string, from int) (token, bool) {
	for {
		at := strings.Index(s[from:], "<!--")
		if at < 0 {
			return token{}, false
		}
		at += from
		if t, ok := delimiter(s, at); ok {
			return t, true
		}
		from = at + 4
	}
}

type frame struct {
	block       *Block
	tokenStart  int
	tokenLength int
	prevOffset  int
	leading     int // start of leading HTML, -1 for none
}

func freeform(html string) *Block {
	h := html
	return &Block{Attrs: NewArray(), HTML: html, Content: []*string{&h}}
}

func appendHTML(b *Block, html string) {
	b.HTML += html
	h := html
	b.Content = append(b.Content, &h)
}

// ParseBlocks is parse_blocks().
func ParseBlocks(doc string) []*Block {
	var out []*Block
	var stack []*frame
	offset := 0
	addFreeform := func(length int) {
		rest := doc[offset:]
		if length >= 0 {
			rest = doc[offset : offset+length]
		}
		if rest != "" {
			out = append(out, freeform(rest))
		}
	}
	popToOutput := func(end int) {
		f := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		prev := doc[f.prevOffset:]
		if end >= 0 {
			prev = doc[f.prevOffset:end]
		}
		if Truthy(S(prev)) {
			appendHTML(f.block, prev)
		}
		if f.leading >= 0 {
			out = append(out, freeform(doc[f.leading:f.tokenStart]))
		}
		out = append(out, f.block)
	}
	addInner := func(b *Block, start, length, last int) {
		parent := stack[len(stack)-1]
		parent.block.Inner = append(parent.block.Inner, b)
		html := doc[parent.prevOffset:start]
		if Truthy(S(html)) {
			appendHTML(parent.block, html)
		}
		parent.block.Content = append(parent.block.Content, nil)
		parent.prevOffset = start + length
		if last >= 0 {
			parent.prevOffset = last
		}
	}
	for {
		t, found := nextToken(doc, offset)
		if !found {
			switch len(stack) {
			case 0:
				addFreeform(-1)
			default:
				for len(stack) > 0 {
					popToOutput(-1)
				}
			}
			return out
		}
		length := t.end - t.start
		leading := -1
		if t.start > offset {
			leading = offset
		}
		switch t.kind {
		case 'v':
			b := &Block{Name: t.name, Attrs: t.attrs}
			if len(stack) == 0 {
				if leading >= 0 {
					out = append(out, freeform(doc[leading:t.start]))
				}
				out = append(out, b)
			} else {
				addInner(b, t.start, length, -1)
			}
			offset = t.end
		case 'o':
			stack = append(stack, &frame{block: &Block{Name: t.name, Attrs: t.attrs}, tokenStart: t.start, tokenLength: length, prevOffset: t.end, leading: leading})
			offset = t.end
		default:
			if len(stack) == 0 {
				addFreeform(-1)
				return out
			}
			if len(stack) == 1 {
				popToOutput(t.start)
				offset = t.end
				continue
			}
			f := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			appendHTML(f.block, doc[f.prevOffset:t.start])
			f.prevOffset = t.end
			addInner(f.block, f.tokenStart, f.tokenLength, t.end)
			offset = t.end
		}
	}
}

// Rendered is the block's saved markup with its inner blocks' put back,
// as render_block() prints a block that has no render callback.
func (b *Block) Rendered() string {
	var s strings.Builder
	i := 0
	for _, piece := range b.Content {
		if piece != nil {
			s.WriteString(*piece)
			continue
		}
		if i < len(b.Inner) {
			s.WriteString(b.Inner[i].Rendered())
		}
		i++
	}
	return s.String()
}
