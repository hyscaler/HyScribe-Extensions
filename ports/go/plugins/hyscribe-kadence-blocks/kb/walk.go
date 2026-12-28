// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"regexp"
	"strings"
)

// Walk is frontend_inline_css() on wp_enqueue_scripts at 20: the head walk
// of a post's blocks, which enqueues their assets and builds their CSS
// before the page renders.
func (p *Page) Walk(content string) {
	if !strings.Contains(content, "<!-- wp:") {
		return
	}
	p.walk(ParseBlocks(content))
}

// walkedRefs are the blocks whose referenced post the walk follows: the
// attribute that names it and the post type it must have.
var walkedRefs = map[string][2]string{
	"core/block":            {"ref", "wp_block"},
	"kadence/advanced-form": {"id", "kadence_form"},
	"kadence/header":        {"id", "kadence_header"},
	"kadence/navigation":    {"id", "kadence_navigation"},
}

func (p *Page) walk(blocks []*Block) {
	for _, b := range blocks {
		filtered := p.Host.Filter("kadence_blocks_frontend_build_css", blockValue(b))
		if filtered.K != Arr {
			continue
		}
		if filtered.Get("blockName").K != Str {
			continue
		}
		b = blockFrom(filtered, b)
		if name, ok := strings.CutPrefix(b.Name, "kadence/"); ok {
			if d := Defs[name]; d != nil {
				p.HeadData(d, b)
			}
		}
		attrs := b.Attrs
		if b.Name == "kadence/accordion" && attrs.K == Arr {
			p.accordionHead(b)
		}
		if ref, ok := walkedRefs[b.Name]; ok && attrs.K == Arr && attrs.Isset(ref[0]) {
			if post, found := p.Host.GetPost(attrs.Get(ref[0]).Int()); found && post.Type == ref[1] {
				p.cycle(post)
			}
		}
		if len(b.Inner) > 0 {
			p.walk(b.Inner)
		}
	}
}

func (p *Page) cycle(post Post) {
	if p.walking[post.ID] {
		return
	}
	p.walking[post.ID] = true
	p.walk(ParseBlocks(post.Content))
	delete(p.walking, post.ID)
}

// blockValue is a block as the kadence_blocks_frontend_build_css filter
// sees it; blockFrom reads it back, keeping the parsed block when the
// filter left it as it was.
func blockValue(b *Block) V {
	v := NewArray()
	if b.Name == "" {
		v.Set("blockName", none)
	} else {
		v.Set("blockName", S(b.Name))
	}
	v.Set("attrs", b.Attrs)
	v.Set("innerHTML", S(b.HTML))
	return v
}

func blockFrom(v V, b *Block) *Block {
	if name := v.Get("blockName"); name.K == Str && name.S != b.Name {
		return &Block{Name: name.S, Attrs: v.Get("attrs"), HTML: v.Get("innerHTML").String()}
	}
	out := *b
	out.Attrs = v.Get("attrs")
	return &out
}

// accordionHead is the accordion's output_head_data() and
// render_accordion_scheme_head(): the FAQ schema of its panes.
func (p *Page) accordionHead(b *Block) {
	attrs := b.Attrs
	if !Truthy(attrs.Get("faqSchema")) {
		return
	}
	if p.FAQ == nil && attrs.Isset("uniqueID") {
		s := `<script type="application/ld+json" class="kadence-faq-schema-graph kadence-faq-schema-graph--kb-faq` + EscAttr(attrs.Get("uniqueID").String()) + `">{"@context":"https://schema.org","@type":"FAQPage","mainEntity":[]}</script>`
		p.FAQ = &s
	}
	for _, pane := range b.Inner {
		if pane.Name == "kadence/pane" {
			p.paneSchema(pane)
		}
	}
}

var (
	tagAttributes = regexp.MustCompile(`(?i)<([a-z][a-z0-9]*)[^>]*>`)
	paneTitle     = regexp.MustCompile(`(?s)<span class="kt-blocks-accordion-title">(.*?)</span>`)
)

func (p *Page) paneSchema(pane *Block) {
	if p.FAQ == nil || len(pane.Inner) == 0 {
		return
	}
	allowed := p.filterString("kadence_blocks_faq_schema_allowed_tags", "<a><strong><br><h2><h3><h4><h5><ul><li><ol><p>", blockValue(pane))
	answer := ""
	for _, inner := range pane.Inner {
		html := removeScriptStyle(inner.Rendered())
		html = StripTagsAllowed(html, allowed)
		html = tagAttributes.ReplaceAllString(html, "<$1>")
		answer += Trim(html)
	}
	question := ""
	if m := paneTitle.FindStringSubmatch(pane.HTML); m != nil {
		question = m[1]
	}
	question = p.Host.Filter("kadence_blocks_faq_schema_question", S(question), blockValue(pane)).String()
	answer = p.Host.Filter("kadence_blocks_faq_schema_answer", S(answer), blockValue(pane)).String()
	schema := ""
	if strings.Contains(*p.FAQ, "}]}</script>") {
		schema = ","
	}
	schema += `{"@type":"Question","name": "` + EscAttr(question) + `","acceptedAnswer":{"@type": "Answer","text": "` + strings.ReplaceAll(answer, `"`, "&quot;") + `"}}`
	replacement := "]}</script>"
	if Truthy(S(question)) && Truthy(S(answer)) {
		replacement = schema + "]}</script>"
	}
	s := strings.ReplaceAll(*p.FAQ, "]}</script>", replacement)
	p.FAQ = &s
}
