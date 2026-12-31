// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// heading is a match of `(<h([1-6])[^>]*>).*</h\2>`: the whole element, its
// opening tag and its level.
type heading struct {
	whole, open string
	level       int
}

// headings are preg_match_all()'s ungreedy matches, in order. Content that
// is not UTF-8 has none, as the /u flag demands.
func headings(content string) []heading {
	if !utf8.ValidString(content) {
		return nil
	}
	var out []heading
	for from := 0; ; {
		at := strings.Index(content[from:], "<h")
		if at < 0 {
			return out
		}
		at += from
		from = at + 1
		if at+2 >= len(content) || content[at+2] < '1' || content[at+2] > '6' {
			continue
		}
		gt := strings.IndexByte(content[at+3:], '>')
		if gt < 0 {
			return out
		}
		body := at + 3 + gt + 1
		closing := "</h" + content[at+2:at+3] + ">"
		end := strings.Index(content[body:], closing)
		if end < 0 {
			continue
		}
		end += body + len(closing)
		out = append(out, heading{content[at:end], content[at:body], int(content[at+2] - '0')})
		from = end
	}
}

// wanted reports whether a level is one of heading_levels, as
// in_array( (int) $level, $levels, true ) does.
func (p *Plugin) wanted(level int) bool {
	return InArray(Number(int64(level)), p.Opts.Get("heading_levels"))
}

// excluded drops the headings the exclude option names: patterns separated
// by |, * standing for any text, matched against a line of the heading's
// text.
func (p *Plugin) excluded(list []heading) []heading {
	if !p.Opts.On("exclude") {
		return list
	}
	var patterns []*regexp.Regexp
	for _, part := range strings.Split(p.Opts.Str("exclude"), "|") {
		quoted := strings.ReplaceAll(regexp.QuoteMeta(Trim(part)), `\*`, `.*`)
		if re, err := regexp.Compile(`(?im)^` + quoted + `$`); err == nil {
			patterns = append(patterns, re)
		}
	}
	var kept []heading
next:
	for _, h := range list {
		text := SpecialcharsDecode(StripAllTags(h.whole))
		for _, re := range patterns {
			if re.MatchString(text) {
				continue next
			}
		}
		kept = append(kept, h)
	}
	return kept
}

// ExtractHeadings is extract_headings(): what to find in the content and
// replace it with, so each heading carries its anchor, and the list's
// items, "" for none.
func (p *Plugin) ExtractHeadings(content string) (find, replace []string, items string) {
	p.anchors = map[string]int{}
	all := headings(content)
	var list []heading
	if len(p.Opts.List("heading_levels")) != 6 {
		for _, h := range all {
			if p.wanted(h.level) {
				list = append(list, h)
			}
		}
	} else {
		list = all
	}
	list = p.excluded(list)
	var kept []heading
	for _, h := range list {
		if Trim(StripAllTags(h.whole)) != "" {
			kept = append(kept, h)
		}
	}
	// PHP's matching found nothing: the start option is not compared.
	if len(all) == 0 || compare(p.Opts.Get("start"), float64(len(kept))) > 0 {
		return nil, nil, ""
	}
	hierarchy := p.Opts.On("show_heirarchy")
	var flat strings.Builder
	for _, h := range kept {
		anchor := p.anchor(h.whole)
		level := string(rune('0' + h.level))
		find = append(find, h.whole)
		with := strings.ReplaceAll(h.whole, h.open, h.open+`<span id="`+anchor+`">`)
		replace = append(replace, strings.ReplaceAll(with, "</h"+level+">", "</span></h"+level+">"))
		if !hierarchy {
			flat.WriteString(`<li><a href="#` + anchor + `">`)
			if p.Opts.On("ordered_list") {
				flat.WriteString(itoa(int64(len(replace))) + " ")
			}
			flat.WriteString(StripAllTags(h.whole) + `</a></li>`)
		}
	}
	if hierarchy {
		return find, replace, p.hierarchy(kept)
	}
	return find, replace, flat.String()
}

// anchor is url_anchor_target() of a heading element.
func (p *Plugin) anchor(element string) string {
	s := RemoveAccents(Trim(StripAllTags(element)))
	s = strings.NewReplacer("\r", " ", "\n", " ").Replace(s)
	s = strings.ReplaceAll(s, "&amp;", "")
	s = strings.Map(func(r rune) rune {
		if r < 0x80 && (isAlpha(byte(r)) || isDigit(byte(r)) || r == ' ' || r == '-' || r == '_') {
			return r
		}
		return -1
	}, s)
	s = strings.ReplaceAll(strings.ReplaceAll(s, "  ", "_"), " ", "_")
	s = strings.TrimRight(s, "-_")
	if p.Opts.On("lowercase") {
		s = strings.ToLower(s)
	}
	if !Truthy(s) {
		s = "_"
		if p.Opts.On("fragment_prefix") {
			s = p.Host.KsesPost(p.Opts.Str("fragment_prefix"))
		}
	}
	if p.Opts.On("hyphenate") {
		s = strings.ReplaceAll(strings.ReplaceAll(s, "_", "-"), "--", "-")
	}
	if n, used := p.anchors[s]; used {
		p.anchors[s] = n + 1
		return s + "-" + itoa(int64(n+1))
	}
	p.anchors[s] = 1
	return s
}

// hierarchy is build_hierarchy(): the nested list items.
func (p *Plugin) hierarchy(list []heading) string {
	p.anchors = map[string]int{}
	if len(list) == 0 {
		return ""
	}
	depth := 100
	for _, h := range list {
		depth = min(depth, h.level)
	}
	lowest := depth
	numbered := map[int]int64{depth: 0}
	ordered, style := p.Opts.On("ordered_list"), p.Opts.Get("numbering_style")
	var b strings.Builder
	for i, h := range list {
		if depth == h.level {
			b.WriteString("<li>")
		} else {
			for ; depth < h.level; depth++ {
				numbered[depth+1] = 0
				b.WriteString("<ul><li>")
			}
		}
		if p.wanted(h.level) {
			b.WriteString(`<a href="#` + p.anchor(h.whole) + `">`)
			if ordered {
				b.WriteString(`<span class="toc_number toc_depth_` + itoa(int64(depth-lowest+1)) + `">`)
				current := numbered[depth] + 1
				if style == "hierarchical" {
					for j := lowest; j < depth; j++ {
						b.WriteString(itoa(numbered[j]) + ".")
					}
					b.WriteString(itoa(current))
				} else {
					b.WriteString(formatNumber(current, Str(style)))
				}
				b.WriteString(".</span> ")
				numbered[depth]++
			}
			b.WriteString(StripAllTags(h.whole) + "</a>")
		}
		if i == len(list)-1 {
			for ; depth >= lowest; depth-- {
				b.WriteString("</li>")
				if depth != lowest {
					b.WriteString("</ul>")
				}
			}
			break
		}
		next := list[i+1].level
		for ; depth > next; depth-- {
			b.WriteString("</li></ul>")
			numbered[depth] = 0
		}
		if next == depth {
			b.WriteString("</li>")
		}
	}
	return b.String()
}

// formatNumber is format_number().
func formatNumber(n int64, style string) string {
	switch style {
	case "lower-roman":
		return strings.ToLower(roman(n))
	case "upper-roman":
		return roman(n)
	case "lower-alpha":
		return strings.ToLower(letters(n))
	case "upper-alpha":
		return letters(n)
	}
	return itoa(n)
}

func roman(n int64) string {
	if n < 1 || n > 3999 {
		return itoa(n)
	}
	var b strings.Builder
	values := []int64{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	for i, name := range []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"} {
		for ; n >= values[i]; n -= values[i] {
			b.WriteString(name)
		}
	}
	return b.String()
}

// letters is to_alpha() of a positive number: A to Z, then AA.
func letters(n int64) string {
	result := ""
	for n > 0 {
		n--
		result = string(rune('A'+n%26)) + result
		n /= 26
	}
	return result
}
