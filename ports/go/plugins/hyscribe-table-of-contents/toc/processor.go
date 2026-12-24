// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"strings"
	"unicode/utf8"
)

// Processor is ezTOC_Post: a post's headings, by page, and the markup made
// of them.
type Processor struct {
	host       Host
	opts       Options
	post       Post
	permalink  string
	queriedID  int64
	pages      [][]Heading
	hasItems   bool
	collisions map[string]int
	override   *Override
}

// Override is what a shortcode's `exclude` and `heading_levels` set for
// one processing, where the plugin writes them to the post's meta for the
// time it takes.
type Override struct {
	Exclude   string
	HasLevels bool
	Levels    []any
}

func (o *Override) exclude() (string, bool) {
	if o == nil || o.Exclude == "" {
		return "", false
	}
	return o.Exclude, true
}

func (o *Override) levels() ([]any, bool) {
	if o == nil || !o.HasLevels {
		return nil, false
	}
	return o.Levels, true
}

// NewProcessor processes a post's content as given: the content the_content
// rendered, or the post's own.
func NewProcessor(h Host, opts Options, post Post, content string, override *Override, noTOC bool) *Processor {
	p := &Processor{
		host: h, opts: opts, post: post, permalink: h.Permalink(post.ID), queriedID: h.QueriedID(),
		collisions: map[string]int{}, override: override,
	}
	if noTOC {
		content = ""
	}
	if h.Is("is_category") {
		if d := h.TermDescription(); d != "" {
			content = d
		}
	}
	if h.Is("is_tax") || h.Is("is_tag") {
		content = h.TermDescription()
	}
	if !utf8.ValidString(content) {
		p.pages = [][]Heading{}
		return p
	}
	for i, part := range strings.Split(content, "<!--nextpage-->") {
		p.pages = append(p.pages, p.extractHeadings(part, i+1))
	}
	return p
}

// HasItems is hasTOCItems().
func (p *Processor) HasItems() bool { return p.hasItems }

func (p *Processor) extractHeadings(content string, page int) []Heading {
	if !p.host.PluginActive("elementor/elementor.php") && !p.host.PluginActive("divi-machine/divi-machine.php") &&
		p.host.ThemeName() != "Fortunato Pro" {
		content = texturize(content)
	}
	if p.opts.Has("seedprod-pro") || p.opts.Has("beaver-builder") {
		content = strings.NewReplacer("&#8211;", "-", "&#8212;", "-", "\u2013", "-", "\u2014", "-").Replace(content)
	}
	matches := FindHeadings(content)
	if len(matches) == 0 {
		return nil
	}
	minimum := Absint(p.opts.Get("start", false))
	matches = p.removeHeadings(matches)
	matches = p.excludeHeadings(matches)
	matches = removeEmptyHeadings(matches)
	if int64(len(matches)) < minimum {
		return nil
	}
	p.alternateHeadings(matches)
	for i := range matches {
		matches[i].ID = p.uniqueID(GenerateID(matches[i].Match, p.opts))
		matches[i].Page = page
	}
	p.hasItems = true
	return matches
}

// currentPage is getCurrentPage(): the `page` query variable, at least 1.
func (p *Processor) currentPage() int {
	n := Int(p.host.PageVar())
	if n < 1 {
		return 1
	}
	return int(n)
}

// pageHeadings is getHeadingsfromPageContents( $page ).
func (p *Processor) pageHeadings(page int) []Heading {
	var out []Heading
	for _, headings := range p.pages {
		if len(headings) > 0 && headings[0].Page == page {
			out = append(out, headings...)
		}
	}
	return out
}

// flat is get_flat_toc_headings(): every page's headings.
func (p *Processor) flat() []Heading {
	var out []Heading
	for _, headings := range p.pages {
		out = append(out, headings...)
	}
	return out
}

// Headings is getHeadings(): what the current page's headings look like
// in the content, their opening tag cut to its `>`.
func (p *Processor) Headings() []string {
	var out []string
	for _, m := range p.pageHeadings(p.currentPage()) {
		closing := "</h" + m.Level + ">"
		out = append(out, strings.ReplaceAll(strings.ReplaceAll(m.Match, m.Open, ">"), closing, closing))
	}
	return out
}

// HeadingsWithAnchors is getHeadingsWithAnchors(): the same with the
// anchor spans.
func (p *Processor) HeadingsWithAnchors() []string {
	var out []string
	for _, m := range p.pageHeadings(p.currentPage()) {
		closing := "</h" + m.Level + ">"
		s := strings.ReplaceAll(m.Match, m.Open, `><span class="ez-toc-section" id="`+m.ID+`"></span>`)
		out = append(out, strings.ReplaceAll(s, closing, `<span class="ez-toc-section-end"></span>`+closing))
	}
	return out
}

// NavItem is one entry of getTocTitleId().
type NavItem struct{ Title, ID string }

// TitleIDs is getTocTitleId(): the current page's headings as the
// navigation schema lists them.
func (p *Processor) TitleIDs() []NavItem {
	var out []NavItem
	for _, m := range p.pageHeadings(p.currentPage()) {
		out = append(out, NavItem{StripAllTags(m.Match), strings.ToLower(strings.ReplaceAll(m.ID, "_", "-"))})
	}
	return out
}

// FindReplace is the plugin's mb_find_replace(): each find replaced once,
// where it first appears, else where its decoded form does.
func FindReplace(find, replace []string, s string) string {
	if s == "" || s == "0" {
		return s
	}
	for i, needle := range find {
		start := strings.Index(s, needle)
		if start < 0 {
			needle = strings.NewReplacer("’", "'", "“", `"`, "”", `"`).Replace(Decode(needle))
			start = strings.Index(s, needle)
		}
		if start >= 0 {
			with := ""
			if i < len(replace) {
				with = replace[i]
			}
			s = s[:start] + with + s[start+len(needle):]
		}
	}
	return s
}
