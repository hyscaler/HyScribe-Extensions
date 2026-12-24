// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"strconv"
	"strings"
)

// Wpautop is wpautop( $text ), which the host does not serve: each of its
// regular expressions matched by hand with PCRE's semantics, as HyScribe's
// own port does it.
func Wpautop(text string) string {
	if Trim(text) == "" {
		return ""
	}
	text, pre := hidePre(text + "\n")
	text = substitute(text, func(t string, i int) (int, string, bool) {
		end, ok := brTag(t, i)
		if !ok {
			return 0, "", false
		}
		end, ok = brTag(t, skipSpace(t, end))
		return end, "\n\n", ok
	})
	text = substitute(text, func(t string, i int) (int, string, bool) {
		if t[i] != '<' {
			return 0, "", false
		}
		end, ok := blockName(t, i+1)
		if !ok {
			return 0, "", false
		}
		return end + 1, "\n\n" + t[i:end+1], true
	})
	text = substitute(text, func(t string, i int) (int, string, bool) {
		if !strings.HasPrefix(t[i:], "</") {
			return 0, "", false
		}
		end, ok := blockName(t, i+2)
		if !ok || end >= len(t) || t[end] != '>' {
			return 0, "", false
		}
		return end + 1, t[i:end+1] + "\n\n", true
	})
	text = substitute(text, func(t string, i int) (int, string, bool) {
		if !strings.HasPrefix(t[i:], "<hr") {
			return 0, "", false
		}
		end := skipSpace(t, i+3)
		if end < len(t) && t[end] == '/' {
			end++
		}
		if end >= len(t) || t[end] != '>' {
			return 0, "", false
		}
		return end + 1, t[i:end+1] + "\n\n", true
	})
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	text = replaceInHTMLTags(text, "\n", " <!-- wpnl --> ")
	if strings.Contains(text, "<option") {
		text = stripSpaceBefore(text, "<option")
		text = stripSpaceAfter(text, "</option>")
	}
	if strings.Contains(text, "</object>") {
		gt := newNext(text, ">")
		text = substitute(text, func(t string, i int) (int, string, bool) {
			end, ok := tagEnd(t, i, "<object", gt)
			if !ok {
				return 0, "", false
			}
			return skipSpace(t, end), t[i:end], true
		})
		text = stripSpaceBefore(text, "</object>")
		gt = newNext(text, ">")
		text = substitute(text, leadingSpace(func(t string, start int) (int, string, bool) {
			for _, name := range []string{"<param", "</param", "<embed", "</embed"} {
				if strings.HasPrefix(t[start:], name) {
					end := len(t)
					if at, ok := gt.from(start + len(name)); ok {
						end = at + 1
					}
					return skipSpace(t, end), t[start:end], true
				}
			}
			return 0, "", false
		}))
	}
	if strings.Contains(text, "<source") || strings.Contains(text, "<track") {
		text = mediaOpeners(text)
		text = substitute(text, leadingSpace(func(t string, start int) (int, string, bool) {
			tail := t[start:]
			ok := len(tail) >= 8 && (tail[0] == '<' || tail[0] == '[') && tail[1] == '/' &&
				(tail[2:7] == "audio" || tail[2:7] == "video") && (tail[7] == '>' || tail[7] == ']')
			if !ok {
				return 0, "", false
			}
			return start + 8, tail[:8], true
		}))
		gt := newNext(text, ">")
		text = substitute(text, leadingSpace(func(t string, start int) (int, string, bool) {
			name := "<track"
			if strings.HasPrefix(t[start:], "<source") {
				name = "<source"
			}
			end, ok := tagEnd(t, start, name, gt)
			if !ok {
				return 0, "", false
			}
			return skipSpace(t, end), t[start:end], true
		}))
	}
	if strings.Contains(text, "<figcaption") {
		gt := newNext(text, ">")
		text = substitute(text, leadingSpace(func(t string, start int) (int, string, bool) {
			end, ok := tagEnd(t, start, "<figcaption", gt)
			if !ok {
				return 0, "", false
			}
			return end, t[start:end], true
		}))
		text = stripSpaceAfter(text, "</figcaption>")
	}
	text = substitute(text, func(t string, i int) (int, string, bool) {
		run := 0
		for i+run < len(t) && t[i+run] == '\n' {
			run++
		}
		return i + run, "\n\n", run >= 2
	})
	var wrapped strings.Builder
	for _, paragraph := range paragraphs(text) {
		wrapped.WriteString("<p>" + strings.Trim(paragraph, "\n") + "</p>\n")
	}
	text = wrapped.String()
	text = substitute(text, func(t string, i int) (int, string, bool) {
		if !strings.HasPrefix(t[i:], "<p>") {
			return 0, "", false
		}
		after := skipSpace(t, i+3)
		return after + 4, "", strings.HasPrefix(t[after:], "</p>")
	})
	text = unclosedP(text)
	gt := newNext(text, ">")
	text = substitute(text, func(t string, i int) (int, string, bool) {
		if !strings.HasPrefix(t[i:], "<p>") {
			return 0, "", false
		}
		start := skipSpace(t, i+3)
		end, ok := blockTag(t, start, gt)
		if !ok {
			return 0, "", false
		}
		after := skipSpace(t, end)
		return after + 4, t[start:end], strings.HasPrefix(t[after:], "</p>")
	})
	text = liInP(text)
	text = blockquoteInP(text)
	text = strings.ReplaceAll(text, "</blockquote></p>", "</p></blockquote>")
	gt = newNext(text, ">")
	text = substitute(text, func(t string, i int) (int, string, bool) {
		if !strings.HasPrefix(t[i:], "<p>") {
			return 0, "", false
		}
		start := skipSpace(t, i+3)
		end, ok := blockTag(t, start, gt)
		if !ok {
			return 0, "", false
		}
		return end, t[start:end], true
	})
	text = beforeSpace(text, "</p>")
	text = preserveNewlines(text)
	text = strings.ReplaceAll(strings.ReplaceAll(text, "<br>", "<br />"), "<br/>", "<br />")
	text = lineBreaks(text)
	text = strings.ReplaceAll(text, "<WPPreserveNewline />", "\n")
	text = beforeSpace(text, "<br />")
	text = brBeforeBlocks(text)
	for _, tail := range []string{"\n</p>", "\n</p>\n"} {
		if strings.HasSuffix(text, tail) {
			text = text[:len(text)-len(tail)] + "</p>" + tail[5:]
			break
		}
	}
	if len(pre) > 0 {
		text = restorePre(text, pre)
	}
	if strings.Contains(text, "<!-- wpnl -->") {
		text = strings.ReplaceAll(strings.ReplaceAll(text, " <!-- wpnl --> ", "\n"), "<!-- wpnl -->", "\n")
	}
	return text
}

// allBlocks is $allblocks, in its alternation order.
var allBlocks = []string{"table", "thead", "tfoot", "caption", "col", "colgroup", "tbody", "tr", "td", "th",
	"div", "dl", "dd", "dt", "ul", "ol", "li", "pre", "form", "map", "area", "blockquote", "address", "style",
	"p", "h1", "h2", "h3", "h4", "h5", "h6", "hr", "fieldset", "legend", "section", "article", "aside",
	"hgroup", "header", "footer", "nav", "figure", "figcaption", "details", "menu", "summary"}

// brBlocks are the tags a <br /> before them is dropped for.
var brBlocks = []string{"p", "li", "div", "dl", "dd", "dt", "th", "pre", "td", "ul", "ol"}

// pattern is a match starting at i: its end and its replacement.
type pattern func(t string, i int) (int, string, bool)

// substitute is preg_replace() with a pattern matched by hand.
func substitute(text string, match pattern) string {
	var out strings.Builder
	for at := 0; at < len(text); {
		if end, with, ok := match(text, at); ok {
			out.WriteString(with)
			at = end
			continue
		}
		out.WriteByte(text[at])
		at++
	}
	return out.String()
}

// leadingSpace is a pattern that starts with \s*, tried past the run; where
// it fails it fails for the rest of the run, which is skipped.
func leadingSpace(match func(t string, start int) (int, string, bool)) pattern {
	failedUntil := 0
	return func(t string, i int) (int, string, bool) {
		if i < failedUntil {
			return 0, "", false
		}
		start := skipSpace(t, i)
		end, with, ok := match(t, start)
		if !ok {
			failedUntil = start
		}
		return end, with, ok
	}
}

// next finds a needle from a position, remembering the last answer.
type next struct {
	haystack, needle string
	searched         bool
	at               int
}

func newNext(haystack, needle string) *next { return &next{haystack: haystack, needle: needle} }

func (n *next) from(from int) (int, bool) {
	if n.searched && (n.at < 0 || n.at >= from) {
		return n.at, n.at >= 0
	}
	n.searched, n.at = true, -1
	if from <= len(n.haystack) {
		if at := strings.Index(n.haystack[from:], n.needle); at >= 0 {
			n.at = from + at
		}
	}
	return n.at, n.at >= 0
}

func skipSpace(t string, i int) int {
	for i < len(t) && isSpace(t[i]) {
		i++
	}
	return i
}

// brTag is <br\s*/?> at i.
func brTag(t string, i int) (int, bool) {
	if !strings.HasPrefix(t[min(i, len(t)):], "<br") {
		return 0, false
	}
	end := skipSpace(t, i+3)
	if end < len(t) && t[end] == '/' {
		end++
	}
	if end >= len(t) || t[end] != '>' {
		return 0, false
	}
	return end + 1, true
}

// blockName is $allblocks[\s/>] at i: the end of the first alternative a
// space, / or > follows.
func blockName(t string, i int) (int, bool) {
	for _, name := range allBlocks {
		end := i + len(name)
		if strings.HasPrefix(t[i:], name) && end < len(t) && (isSpace(t[end]) || t[end] == '/' || t[end] == '>') {
			return end, true
		}
	}
	return 0, false
}

// blockTag is </?$allblocks[^>]*> at i.
func blockTag(t string, i int, gt *next) (int, bool) {
	if i >= len(t) || t[i] != '<' {
		return 0, false
	}
	name := i + 1
	if name < len(t) && t[name] == '/' {
		name++
	}
	for _, block := range allBlocks {
		if strings.HasPrefix(t[name:], block) {
			if at, ok := gt.from(name); ok {
				return at + 1, true
			}
			return len(t), true
		}
	}
	return 0, false
}

// tagEnd is <name[^>]*> at i.
func tagEnd(t string, i int, name string, gt *next) (int, bool) {
	if !strings.HasPrefix(t[i:], name) {
		return 0, false
	}
	if at, ok := gt.from(i + len(name)); ok {
		return at + 1, true
	}
	return len(t), true
}

func stripSpaceBefore(text, needle string) string {
	return substitute(text, leadingSpace(func(t string, start int) (int, string, bool) {
		return start + len(needle), needle, strings.HasPrefix(t[start:], needle)
	}))
}

func stripSpaceAfter(text, needle string) string {
	return substitute(text, func(t string, i int) (int, string, bool) {
		if !strings.HasPrefix(t[i:], needle) {
			return 0, "", false
		}
		return skipSpace(t, i+len(needle)), needle, true
	})
}

// beforeSpace replaces (</?$allblocks[^>]*>)\s*after by the tag.
func beforeSpace(text, after string) string {
	gt := newNext(text, ">")
	return substitute(text, func(t string, i int) (int, string, bool) {
		end, ok := blockTag(t, i, gt)
		if !ok {
			return 0, "", false
		}
		n := skipSpace(t, end)
		return n + len(after), t[i:end], strings.HasPrefix(t[n:], after)
	})
}

// mediaOpeners replaces ([<\[](?:audio|video)[^>\]]*[>\]])\s* by its group.
func mediaOpeners(text string) string {
	noCloser := false
	return substitute(text, func(t string, i int) (int, string, bool) {
		named := (t[i] == '<' || t[i] == '[') && i+6 <= len(t) && (t[i+1:i+6] == "audio" || t[i+1:i+6] == "video")
		if !named || noCloser {
			return 0, "", false
		}
		c := strings.IndexAny(t[i+6:], ">]")
		if c < 0 {
			noCloser = true
			return 0, "", false
		}
		c += i + 6
		return skipSpace(t, c+1), t[i : c+1], true
	})
}

// brBeforeBlocks replaces <br />(\s*</?(?:p|li|...)[^>]*>) by its group.
func brBeforeBlocks(text string) string {
	gt := newNext(text, ">")
	return substitute(text, func(t string, i int) (int, string, bool) {
		if !strings.HasPrefix(t[i:], "<br />") {
			return 0, "", false
		}
		start := skipSpace(t, i+6)
		if start >= len(t) || t[start] != '<' {
			return 0, "", false
		}
		name := start + 1
		if name < len(t) && t[name] == '/' {
			name++
		}
		for _, block := range brBlocks {
			if strings.HasPrefix(t[name:], block) {
				c, ok := gt.from(name)
				if !ok {
					c = len(t)
				}
				return c + 1, t[i+6 : min(c+1, len(t))], true
			}
		}
		return 0, "", false
	})
}

// unclosedP replaces <p>([^<]+)</(div|address|form)> by <p>$1</p></$2>.
func unclosedP(text string) string {
	return substitute(text, func(t string, i int) (int, string, bool) {
		if !strings.HasPrefix(t[i:], "<p>") {
			return 0, "", false
		}
		body := t[i+3:]
		run := strings.IndexByte(body, '<')
		if run <= 0 || !strings.HasPrefix(body[run:], "</") {
			return 0, "", false
		}
		closer := body[run+2:]
		for _, name := range []string{"div", "address", "form"} {
			if strings.HasPrefix(closer, name+">") {
				return i + 3 + run + 3 + len(name), "<p>" + body[:run] + "</p></" + name + ">", true
			}
		}
		return 0, "", false
	})
}

// hidePre swaps <pre> elements for numbered placeholders.
func hidePre(text string) (string, [][2]string) {
	var tags [][2]string
	if !strings.Contains(text, "<pre") {
		return text, nil
	}
	parts := strings.Split(text, "</pre>")
	last := parts[len(parts)-1]
	var out strings.Builder
	for _, part := range parts[:len(parts)-1] {
		start := strings.Index(part, "<pre")
		if start < 0 {
			out.WriteString(part)
			continue
		}
		name := "<pre wp-pre-tag-" + strconv.Itoa(len(tags)) + "></pre>"
		out.WriteString(part[:start] + name)
		tags = append(tags, [2]string{name, part[start:] + "</pre>"})
	}
	out.WriteString(last)
	return out.String(), tags
}

// restorePre is the sequential str_replace() of the placeholders in one
// pass: a later placeholder is replaced inside an element put back before.
func restorePre(text string, tags [][2]string) string {
	const prefix = "<pre wp-pre-tag-"
	type piece struct {
		rest  string
		first int
	}
	var out strings.Builder
	stack := []piece{{text, 0}}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		at := strings.Index(p.rest, prefix)
		if at < 0 {
			out.WriteString(p.rest)
			continue
		}
		digits := p.rest[at+len(prefix):]
		n := 0
		for n < len(digits) && digits[n] >= '0' && digits[n] <= '9' {
			n++
		}
		number, err := strconv.Atoi(digits[:n])
		if err == nil && strconv.Itoa(number) == digits[:n] && number >= p.first && number < len(tags) &&
			strings.HasPrefix(p.rest[at:], tags[number][0]) {
			out.WriteString(p.rest[:at])
			stack = append(stack, piece{p.rest[at+len(tags[number][0]):], p.first}, piece{tags[number][1], number + 1})
			continue
		}
		out.WriteString(p.rest[:at+1])
		stack = append(stack, piece{p.rest[at+1:], p.first})
	}
	return out.String()
}

// paragraphs is preg_split( '/\n\s*\n/', $text, -1, PREG_SPLIT_NO_EMPTY ).
func paragraphs(text string) []string {
	var parts []string
	from, at := 0, 0
	for at < len(text) {
		if text[at] == '\n' {
			run := text[at+1 : skipSpace(text, at)]
			if last := strings.LastIndexByte(run, '\n'); last >= 0 {
				if at > from {
					parts = append(parts, text[from:at])
				}
				at += last + 2
				from = at
				continue
			}
		}
		at++
	}
	if from < len(text) {
		parts = append(parts, text[from:])
	}
	return parts
}

// replaceInHTMLTags is wp_replace_in_html_tags() of one needle: the
// replacement inside the elements wp_html_split() finds.
func replaceInHTMLTags(text, needle, with string) string {
	var out strings.Builder
	comments, cdata, gt := newNext(text, "-->"), newNext(text, "]]>"), newNext(text, ">")
	at := 0
	for {
		s := strings.IndexByte(text[at:], '<')
		if s < 0 {
			break
		}
		start := at + s
		rest := text[start:]
		var last int
		var ok bool
		switch {
		case strings.HasPrefix(rest, "<!--"):
			last, ok = comments.from(start + 2)
			last += 2
		case strings.HasPrefix(rest, "<![CDATA["):
			last, ok = cdata.from(start + 9)
			last += 2
		default:
			last, ok = gt.from(start)
		}
		if !ok {
			last = len(text) - 1
		}
		out.WriteString(text[at:start] + strings.ReplaceAll(text[start:last+1], needle, with))
		at = last + 1
	}
	out.WriteString(text[at:])
	return out.String()
}

// liInP replaces <p>(<li.+?)</p> by its group: . stops at a line feed.
func liInP(text string) string {
	closers, newlines := newNext(text, "</p>"), newNext(text, "\n")
	return substitute(text, func(t string, i int) (int, string, bool) {
		if !strings.HasPrefix(t[i:], "<p><li") {
			return 0, "", false
		}
		lineEnd, ok := newlines.from(i + 6)
		if !ok {
			lineEnd = len(t)
		}
		c, ok := closers.from(i + 7)
		if !ok || c+4 > lineEnd {
			return 0, "", false
		}
		return c + 4, t[i+3 : c], true
	})
}

// blockquoteInP replaces <p><blockquote((?:[^>"']|"[^"]*"|'[^']*')*)>,
// case-insensitively, by <blockquote$1><p>. Where attributes starting at
// each byte end is worked out backwards once.
func blockquoteInP(text string) string {
	const opener = "<p><blockquote"
	if !strings.Contains(strings.ToLower(text), opener) {
		return text
	}
	ends := make([]int, len(text)+1)
	ends[len(text)] = -1
	nextDouble, nextSingle := -1, -1
	for i := len(text) - 1; i >= 0; i-- {
		switch text[i] {
		case '>':
			ends[i] = i
		case '"':
			ends[i] = -1
			if nextDouble >= 0 {
				ends[i] = ends[nextDouble+1]
			}
			nextDouble = i
		case '\'':
			ends[i] = -1
			if nextSingle >= 0 {
				ends[i] = ends[nextSingle+1]
			}
			nextSingle = i
		default:
			ends[i] = ends[i+1]
		}
	}
	return substitute(text, func(t string, i int) (int, string, bool) {
		if i+len(opener) > len(t) || !strings.EqualFold(t[i:i+len(opener)], opener) {
			return 0, "", false
		}
		attributes := i + len(opener)
		end := ends[attributes]
		if end < 0 {
			return 0, "", false
		}
		return end + 1, "<blockquote" + t[attributes:end] + "><p>", true
	})
}

// preserveNewlines keeps the line feeds of <(script|style|svg|math).*?</\1>
// as <WPPreserveNewline />.
func preserveNewlines(text string) string {
	names := []string{"script", "style", "svg", "math"}
	closers := make([]*next, len(names))
	for k, name := range names {
		closers[k] = newNext(text, "</"+name+">")
	}
	return substitute(text, func(t string, i int) (int, string, bool) {
		if t[i] != '<' {
			return 0, "", false
		}
		for k, name := range names {
			if strings.HasPrefix(t[i+1:], name) {
				at, ok := closers[k].from(i)
				if !ok {
					return 0, "", false
				}
				end := at + len(name) + 3
				return end, strings.ReplaceAll(t[i:end], "\n", "<WPPreserveNewline />"), true
			}
		}
		return 0, "", false
	})
}

// lineBreaks replaces (?<!<br />)\s*\n by <br />\n.
func lineBreaks(text string) string {
	var out strings.Builder
	for at := 0; at < len(text); {
		if !isSpace(text[at]) {
			out.WriteByte(text[at])
			at++
			continue
		}
		end := skipSpace(text, at)
		start := at
		if strings.HasSuffix(text[:at], "<br />") {
			start++
		}
		last := strings.LastIndexByte(text[at:end], '\n')
		if last >= 0 && at+last >= start {
			out.WriteString(text[at:start] + "<br />\n" + text[at+last+1:end])
		} else {
			out.WriteString(text[at:end])
		}
		at = end
	}
	return out.String()
}
