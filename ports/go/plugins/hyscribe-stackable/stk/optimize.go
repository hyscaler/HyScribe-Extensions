// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"regexp"
	"strings"
)

// Stackable_CSS_Optimize: a post's block styles gathered into one style tag
// on save, printed in the head and taken out of the blocks.

var (
	styleTag   = regexp.MustCompile(`<style[^>]*>(.*?)</style>`)
	mediaBlock = regexp.MustCompile(`((@media[^\{]+\{)(.*?)\}})`)
	ruleEnd    = regexp.MustCompile(`\}([^\}])`)
	styleRule  = regexp.MustCompile(`(@\w+.*?\{)?(.*?)(\{[^\}]+\})\}?`)
)

// mediaQueryOrder is MEDIA_QUERY_ORDER.
var mediaQueryOrder = []string{
	"",
	"@media screen and (min-width:1024px)",
	"@media screen and (min-width:768px)",
	"@media screen and (min-width:768px) and (max-width:1023px)",
	"@media screen and (max-width:1023px)",
	"@media screen and (max-width:767px)",
}

// SkipsOptimizedCSS is the post types generate_optimied_css_for_post()
// leaves alone.
func SkipsOptimizedCSS(postType string) bool {
	switch postType {
	case "attachment", "revision", "nav_menu_item", "wp_template", "wp_template_part", "stackable_temp_post":
		return true
	}
	return false
}

// OptimizedCSS is what a save stores for a post's content: the combined
// CSS (stackable_optimized_css) and each block's style tags by its unique
// ID (stackable_optimized_css_raw).
func OptimizedCSS(content string) (string, *Array) {
	raw := NewArray()
	collectStyles(ParseBlocks(content), raw)
	var styles []string
	for i := 0; i < raw.Len(); i++ {
		_, tags := raw.At(i)
		for _, tag := range tags.A.Values() {
			css, _ := tag.A.Get("1")
			styles = append(styles, css.S)
		}
	}
	if len(styles) == 0 {
		return "", raw
	}
	return GenerateCSS(styles), raw
}

func collectStyles(blocks []Parsed, raw *Array) {
	for _, b := range blocks {
		if strings.Contains(b.Name, "stackable/") {
			blockStyle(b, raw)
		}
		collectStyles(b.Inner, raw)
	}
}

// blockStyle is parse_block_style().
func blockStyle(b Parsed, raw *Array) {
	if !strings.Contains(strings.ToLower(b.InnerHTML), "<style") || b.Attrs.K != Arr {
		return
	}
	id, ok := b.Attrs.A.Get("uniqueId")
	if !ok {
		return
	}
	tags := NewArray()
	for _, m := range styleTag.FindAllStringSubmatch(b.InnerHTML, -1) {
		if strings.Index(strings.ToLower(m[1]), "!#stk_dynamic") > 0 {
			return
		}
		pair := NewArray()
		pair.Append(Str(m[0]))
		pair.Append(Str(m[1]))
		tags.Append(ArrV(pair))
	}
	raw.Set(arrayKey(id), ArrV(tags))
}

type ruleSet struct {
	rules     []string
	selectors map[string][]string
}

// GenerateCSS is Stackable_CSS_Optimize::generate_css(): rules with the
// same declarations share one selector list, by media query.
func GenerateCSS(styles []string) string {
	all := map[string]*ruleSet{}
	var order []string
	for _, style := range styles {
		style = mediaBlock.ReplaceAllStringFunc(style, func(block string) string {
			head := mediaBlock.FindStringSubmatch(block)[2]
			return ruleEnd.ReplaceAllStringFunc(block, func(m string) string {
				return "}}" + head + m[1:]
			})
		})
		for _, m := range styleRule.FindAllStringSubmatch(style, -1) {
			media := m[1]
			if media != "" {
				media = media[:len(media)-1]
			}
			media = strings.ReplaceAll(media, "width: ", "width:")
			selector, rule := m[2], m[3]
			if strings.Contains(strings.ToLower(selector), ":hover") {
				rule += "/* */"
			}
			set, ok := all[media]
			if !ok {
				set = &ruleSet{selectors: map[string][]string{}}
				all[media] = set
				order = append(order, media)
			}
			if _, ok := set.selectors[rule]; !ok {
				set.rules = append(set.rules, rule)
				set.selectors[rule] = []string{}
			}
			for _, s := range splitSelectors(selector) {
				set.selectors[rule] = append(set.selectors[rule], phpTrim(s))
			}
		}
	}
	queries := append([]string{}, mediaQueryOrder...)
	for _, media := range order {
		known := false
		for _, q := range queries {
			known = known || q == media
		}
		if !known {
			queries = append(queries, media)
		}
	}
	var css strings.Builder
	for _, media := range queries {
		set, ok := all[media]
		if !ok {
			continue
		}
		if media != "" {
			css.WriteString(media + "{")
		}
		for _, hover := range []bool{false, true} {
			for _, rule := range set.rules {
				if strings.Contains(rule, "/* */") != hover {
					continue
				}
				combined := strings.Join(combineSelectors(set.selectors[rule]), ",") + strings.ReplaceAll(rule, "/* */", "")
				if open, closing := strings.Count(combined, "{"), strings.Count(combined, "}"); open > closing {
					combined += strings.Repeat("}", open-closing)
				}
				css.WriteString(combined)
			}
		}
		if media != "" {
			css.WriteString("}")
		}
	}
	return css.String()
}

// splitSelectors is preg_split( '#,(?![^(]+\))#', $selector ).
func splitSelectors(s string) []string {
	var out []string
	last := 0
	for i := 0; i < len(s); i++ {
		if s[i] != ',' {
			continue
		}
		inParens := false
		for j := i + 1; j < len(s) && s[j] != '('; j++ {
			if s[j] == ')' && j > i+1 {
				inParens = true
				break
			}
		}
		if !inParens {
			out = append(out, s[last:i])
			last = i + 1
		}
	}
	return append(out, s[last:])
}

func phpTrim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0b") }

func isHexDash(c byte) bool { return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c == '-' }

// uniqueClass is the first match of /(.stk-[a-f0-9-]{7})(?=\s|$)/.
func uniqueClass(s string) (string, bool) {
	for i := 0; i+12 <= len(s); i++ {
		if s[i] == '\n' || s[i+1:i+5] != "stk-" {
			continue
		}
		ok := true
		for _, c := range []byte(s[i+5 : i+12]) {
			ok = ok && isHexDash(c)
		}
		if !ok {
			continue
		}
		end := i + 12
		if end == len(s) || isSpace(s[end]) {
			return s[i:end], true
		}
	}
	return "", false
}

// combineSelectors is Stackable_CSS_Optimize::combine_selectors().
func combineSelectors(selectors []string) []string {
	var out []string
	groups := map[string][]string{}
	var order []string
	for _, selector := range selectors {
		selector = phpTrim(selector)
		match, ok := uniqueClass(selector)
		if !ok || selector == match {
			out = append(out, selector)
			continue
		}
		pattern := replaceUnique(selector, match)
		if _, seen := groups[pattern]; !seen {
			order = append(order, pattern)
		}
		groups[pattern] = append(groups[pattern], match)
	}
	for _, pattern := range order {
		classes := groups[pattern]
		with := classes[0]
		if len(classes) > 1 {
			with = ":is(" + strings.Join(classes, ", ") + ")"
		}
		out = append(out, strings.Replace(pattern, "%s", with, 1))
	}
	return out
}

// replaceUnique is preg_replace( "#$match(?!-)#", '%s', $selector, 1 ),
// match's first character any character but a newline.
func replaceUnique(selector, match string) string {
	rest := match[1:]
	for i := 0; i+len(match) <= len(selector); i++ {
		if selector[i] == '\n' || selector[i+1:i+len(match)] != rest {
			continue
		}
		end := i + len(match)
		if end < len(selector) && selector[end] == '-' {
			continue
		}
		return selector[:i] + "%s" + selector[end:]
	}
	return selector
}

// StripStyles is strip_optimized_block_styles() past its checks: the block's
// style tags the save stored are taken out.
func StripStyles(content string, raw *Array, uniqueID string) string {
	tags, ok := raw.Get(uniqueID)
	if !ok || tags.K != Arr {
		return content
	}
	for _, style := range tags.A.Values() {
		switch style.K {
		case Arr:
			tag, _ := style.A.Get("0")
			if t := tag.String(); t != "" {
				content = strings.ReplaceAll(content, t, "")
			}
		case String:
			content = strings.ReplaceAll(content, "<style>"+style.S+"</style>", "")
		}
	}
	return content
}

// arrayKey is the key PHP makes of a value used as an array offset.
func arrayKey(v Value) string {
	switch v.K {
	case Bool:
		if v.B {
			return "1"
		}
		return "0"
	case Float:
		return Value{K: Int, I: floatToInt(v.F)}.String()
	}
	return v.String()
}
