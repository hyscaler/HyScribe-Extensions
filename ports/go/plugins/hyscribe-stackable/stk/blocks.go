// SPDX-License-Identifier: GPL-3.0-only

package stk

import "strings"

// Block is a parsed block as render_block hands it over, decoded as PHP's
// array: blockName, attrs, innerBlocks, innerHTML and innerContent.
type Block struct{ A *Array }

// BlockOf is the block of a decoded value; a value that is no array is a
// block with nothing set.
func BlockOf(v Value) Block {
	if v.K != Arr {
		return Block{NewArray()}
	}
	return Block{v.A}
}

// Name is $block['blockName'], "" when it is not set.
func (b Block) Name() string {
	v, _ := b.A.Get("blockName")
	if v.K == Null {
		return ""
	}
	return v.String()
}

// Attrs is $block['attrs'] when it is an array.
func (b Block) Attrs() *Array {
	if v, ok := b.A.Get("attrs"); ok && v.K == Arr {
		return v.A
	}
	return nil
}

// Attr is $block['attrs'][$name].
func (b Block) Attr(name string) (Value, bool) { return b.Attrs().Get(name) }

// Inner is $block['innerBlocks'].
func (b Block) Inner() []Block {
	v, ok := b.A.Get("innerBlocks")
	if !ok || v.K != Arr {
		return nil
	}
	out := make([]Block, 0, v.A.Len())
	for _, inner := range v.A.Values() {
		out = append(out, BlockOf(inner))
	}
	return out
}

// HTML is $block['innerHTML'] and whether it is set and not null.
func (b Block) HTML() (string, bool) {
	v, ok := b.A.Get("innerHTML")
	if !ok || v.K == Null {
		return "", false
	}
	return v.String(), true
}

// IsStackable is strpos( $block['blockName'], 'stackable/' ) !== false.
func (b Block) IsStackable() bool { return strings.Contains(b.Name(), "stackable/") }

// Parsed is a block of parse_blocks(): its name ("" for freeform HTML), its
// attributes (nil where they were absent or no JSON object), its own HTML
// and its inner blocks.
type Parsed struct {
	Name      string
	Attrs     Value
	InnerHTML string
	Inner     []Parsed
	// Parts is innerContent: its HTML pieces in order, Inner marking the
	// place of the next inner block.
	Parts []Part
}

// Part is one piece of a block's innerContent.
type Part struct {
	HTML  string
	Inner bool
}

func (b *Parsed) html(s string) {
	if s != "" {
		b.InnerHTML += s
		b.Parts = append(b.Parts, Part{HTML: s})
	}
}

// ParseBlocks is WP_Block_Parser's parse() of the block delimiters: the
// HTML between blocks is a freeform block with no name.
func ParseBlocks(doc string) []Parsed {
	p := parser{doc: doc}
	return p.parse()
}

type parser struct {
	doc    string
	offset int
	stack  []*frame
	out    []Parsed
}

// frame is WP_Block_Parser_Frame: a block, where its opener starts and
// ends, the end of what was read into it, and the HTML before it at the top.
type frame struct {
	block        Parsed
	tokenStart   int
	tokenEnd     int
	prevOffset   int
	leadingStart int
}

type token struct {
	kind       int // 0 none, 1 opener, 2 closer, 3 void
	name       string
	attrs      Value
	start, end int
}

func (p *parser) parse() []Parsed {
	for p.step() {
	}
	return p.out
}

func (p *parser) freeform(html string) {
	if html != "" {
		p.out = append(p.out, Parsed{Attrs: ArrV(NewArray()), InnerHTML: html, Parts: []Part{{HTML: html}}})
	}
}

// step is WP_Block_Parser::proceed().
func (p *parser) step() bool {
	t := nextToken(p.doc, p.offset)
	depth := len(p.stack)
	leading := -1
	if p.offset < t.start {
		leading = p.offset
	}
	switch t.kind {
	case 0:
		if depth == 0 {
			p.freeform(p.doc[p.offset:])
			return false
		}
		p.closeAll()
		return false
	case 3:
		b := Parsed{Name: t.name, Attrs: t.attrs}
		if depth == 0 {
			if leading >= 0 {
				p.freeform(p.doc[leading:t.start])
			}
			p.out = append(p.out, b)
			p.offset = t.end
			return true
		}
		p.addInnerAt(b, t.start, t.end)
		p.offset = t.end
		return true
	case 1:
		p.stack = append(p.stack, &frame{
			block:      Parsed{Name: t.name, Attrs: t.attrs},
			tokenStart: t.start, tokenEnd: t.end, prevOffset: t.end, leadingStart: leading,
		})
		p.offset = t.end
		return true
	}
	if depth == 0 {
		p.freeform(p.doc[p.offset:])
		return false
	}
	if depth == 1 {
		p.fromStack(t.start)
		p.offset = t.end
		return true
	}
	f := p.stack[depth-1]
	p.stack = p.stack[:depth-1]
	f.block.html(p.doc[f.prevOffset:t.start])
	p.addInnerAt(f.block, f.tokenStart, t.end)
	p.offset = t.end
	return true
}

// fromStack is add_block_from_stack(): the innermost block, its HTML read
// to end, goes out after its leading HTML.
func (p *parser) fromStack(end int) {
	n := len(p.stack)
	f := p.stack[n-1]
	p.stack = p.stack[:n-1]
	if end > f.prevOffset {
		f.block.html(p.doc[f.prevOffset:end])
	}
	if f.leadingStart >= 0 {
		p.freeform(p.doc[f.leadingStart:f.tokenStart])
	}
	p.out = append(p.out, f.block)
}

// closeAll is implicitly_close_and_add_all_open_blocks(): the open blocks
// closed at the end of the document, each the last inner block of its parent.
func (p *parser) closeAll() {
	var last *Parsed
	lastOpener, leading := len(p.doc), -1
	for n := len(p.stack); n > 0; n = len(p.stack) {
		f := p.stack[n-1]
		p.stack = p.stack[:n-1]
		if lastOpener != f.prevOffset {
			html := p.doc[f.prevOffset:lastOpener]
			f.block.InnerHTML += html
			f.block.Parts = append(f.block.Parts, Part{HTML: html})
		}
		if last != nil {
			f.block.Parts = append(f.block.Parts, Part{Inner: true})
			f.block.Inner = append(f.block.Inner, *last)
		}
		closed := f.block
		last, lastOpener, leading = &closed, f.tokenStart, f.leadingStart
	}
	if leading >= 0 && lastOpener > leading {
		p.freeform(p.doc[leading:lastOpener])
	}
	p.out = append(p.out, *last)
	p.offset = len(p.doc)
}

// addInnerAt is add_inner_block(): the parent gains the HTML before the
// block's opener and the block, and reads on from last.
func (p *parser) addInnerAt(b Parsed, tokenStart, last int) {
	parent := p.stack[len(p.stack)-1]
	parent.block.Inner = append(parent.block.Inner, b)
	if tokenStart > parent.prevOffset {
		parent.block.html(p.doc[parent.prevOffset:tokenStart])
	}
	parent.block.Parts = append(parent.block.Parts, Part{Inner: true})
	parent.prevOffset = last
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}

func isNameStart(c byte) bool { return c >= 'a' && c <= 'z' }

func isNameByte(c byte) bool { return isNameStart(c) || c >= '0' && c <= '9' || c == '_' || c == '-' }

// nextToken is the parser's delimiter regular expression, searched from
// offset: /<!--\s+(\/)?wp:([a-z][a-z0-9_-]*\/)?([a-z][a-z0-9_-]*)\s+({...}\s+)?(\/)?-->/s
func nextToken(doc string, offset int) token {
	for at := offset; at < len(doc); {
		i := strings.Index(doc[at:], "<!--")
		if i < 0 {
			return token{}
		}
		start := at + i
		if t, ok := tokenAt(doc, start); ok {
			return t
		}
		at = start + 1
	}
	return token{}
}

func tokenAt(doc string, start int) (token, bool) {
	i := start + 4
	j := i
	for j < len(doc) && isSpace(doc[j]) {
		j++
	}
	if j == i {
		return token{}, false
	}
	closer := false
	if j < len(doc) && doc[j] == '/' {
		closer = true
		j++
	}
	if !strings.HasPrefix(doc[j:], "wp:") {
		return token{}, false
	}
	j += 3
	name, k, ok := blockName(doc, j)
	if !ok {
		return token{}, false
	}
	ws := k
	for ws < len(doc) && isSpace(doc[ws]) {
		ws++
	}
	if ws == k {
		return token{}, false
	}
	attrs := ArrV(NewArray())
	rest := ws
	if ws < len(doc) && doc[ws] == '{' {
		if end, after, found := attrsEnd(doc, ws); found {
			attrs, _ = DecodeJSON(doc[ws:end+1], true)
			if attrs.K != Arr {
				attrs = Value{}
			}
			rest = after
		}
	}
	void := false
	if rest < len(doc) && doc[rest] == '/' {
		void = true
		rest++
	}
	if !strings.HasPrefix(doc[rest:], "-->") {
		return token{}, false
	}
	end := rest + 3
	kind := 1
	switch {
	case void:
		kind = 3
	case closer:
		kind = 2
	}
	return token{kind: kind, name: name, attrs: attrs, start: start, end: end}, true
}

// blockName reads ([a-z][a-z0-9_-]*\/)?([a-z][a-z0-9_-]*), adding core/
// where there is no namespace.
func blockName(doc string, i int) (string, int, bool) {
	word := func(at int) int {
		if at >= len(doc) || !isNameStart(doc[at]) {
			return at
		}
		at++
		for at < len(doc) && isNameByte(doc[at]) {
			at++
		}
		return at
	}
	first := word(i)
	if first == i {
		return "", i, false
	}
	if first < len(doc) && doc[first] == '/' {
		second := word(first + 1)
		if second > first+1 {
			return doc[i:second], second, true
		}
	}
	return "core/" + doc[i:first], first, true
}

// attrsEnd finds the `}` that ends the attributes: the first one followed
// by whitespace and `/-->` or `-->`. It answers that brace and where the
// whitespace after it ends.
func attrsEnd(doc string, open int) (int, int, bool) {
	for i := open + 1; i < len(doc); i++ {
		if doc[i] != '}' {
			continue
		}
		j := i + 1
		for j < len(doc) && isSpace(doc[j]) {
			j++
		}
		if j == i+1 {
			continue
		}
		if strings.HasPrefix(doc[j:], "-->") || strings.HasPrefix(doc[j:], "/-->") {
			return i, j, true
		}
	}
	return 0, 0, false
}

// Value is the block as the host hands it to render_block: PHP's array of
// WP_Block_Parser_Block.
func (b Parsed) Value() Value {
	a := NewArray()
	if b.Name == "" {
		a.Set("blockName", Value{})
	} else {
		a.Set("blockName", Str(b.Name))
	}
	a.Set("attrs", b.Attrs)
	inner := NewArray()
	for _, child := range b.Inner {
		inner.Append(child.Value())
	}
	a.Set("innerBlocks", ArrV(inner))
	a.Set("innerHTML", Str(b.InnerHTML))
	parts := NewArray()
	for _, part := range b.Parts {
		if part.Inner {
			parts.Append(Value{})
		} else {
			parts.Append(Str(part.HTML))
		}
	}
	a.Set("innerContent", ArrV(parts))
	return ArrV(a)
}
