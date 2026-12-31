// SPDX-License-Identifier: AGPL-3.0-or-later

package ae

import (
	"strings"
	"unicode/utf8"
)

// MayUseCustomExcerpt reports whether the custom excerpt (the stored
// post_excerpt) may replace the filter content. It returns false when
// the post is password-protected or the host could not answer
// post_password_required, so the filter content (which is the password
// form for a protected post) stays as given.
func MayUseCustomExcerpt(noCustom, noCustomFromCustom bool, passwordRequired bool, pwErr error) bool {
	if !noCustom || !noCustomFromCustom {
		return false
	}
	if pwErr != nil {
		return false
	}
	if passwordRequired {
		return false
	}
	return true
}

// TextExcerpt trims text to the given length by words or characters,
// optionally finishing at a word or sentence boundary. Matches PHP's
// Advanced_Excerpt::text_excerpt().
func TextExcerpt(text string, length int, lengthType, finish string, balanceTags func(string) string) string {
	tokens := tokenize(text)
	var out strings.Builder
	w := 0

	for _, t := range tokens {
		if w >= length && finish != "sentence" {
			break
		}
		if len(t) > 0 && t[0] != '<' {
			// Text token (not a tag)
			tTrimmed := strings.TrimSpace(t)
			if w >= length && finish == "sentence" {
				// Continue until sentence-ending punctuation
				if matchesSentenceEnd(tTrimmed) {
					out.WriteString(strings.TrimRight(t, " \t\n\r"))
					break
				}
			}
			if lengthType == "words" {
				w++
			} else {
				var chars string
				if finish == "exact_w_spaces" {
					chars = t
				} else {
					chars = strings.TrimSpace(t)
				}
				c := utf8.RuneCountInString(chars)
				if c+w > length && finish != "sentence" {
					if finish == "word" {
						// Keep the whole token to finish the word
					} else {
						// Trim to exact length
						t = substringRunes(t, 0, length-w)
					}
					c = length - w
					if finish == "word" {
						c = utf8.RuneCountInString(strings.TrimSpace(t))
					}
				}
				w += c
			}
		}
		out.WriteString(t)
	}

	result := strings.TrimSpace(out.String())
	return strings.TrimSpace(balanceTags(result))
}

// tokenize splits text into HTML tags and text tokens (with trailing whitespace),
// matching PHP's preg_match_all('/(<[^>]+>|[^<>\s]+)\s*/u', ...).
func tokenize(text string) []string {
	var tokens []string
	i := 0
	for i < len(text) {
		// Skip leading whitespace between tokens
		if text[i] == ' ' || text[i] == '\t' || text[i] == '\n' || text[i] == '\r' {
			i++
			continue
		}
		if text[i] == '<' {
			// HTML tag: collect trailing whitespace as PHP's \s* does
			end := strings.IndexByte(text[i:], '>')
			if end < 0 {
				tokens = append(tokens, text[i:])
				break
			}
			tagEnd := i + end + 1
			// Collect trailing whitespace after the tag
			wsEnd := tagEnd
			for wsEnd < len(text) && (text[wsEnd] == ' ' || text[wsEnd] == '\t' || text[wsEnd] == '\n' || text[wsEnd] == '\r') {
				wsEnd++
			}
			tokens = append(tokens, text[i:wsEnd])
			i = wsEnd
		} else {
			// Text token: collect until < or whitespace
			start := i
			for i < len(text) && text[i] != '<' && text[i] != ' ' && text[i] != '\t' && text[i] != '\n' && text[i] != '\r' {
				i++
			}
			token := text[start:i]
			// Collect trailing whitespace
			for i < len(text) && (text[i] == ' ' || text[i] == '\t' || text[i] == '\n' || text[i] == '\r') {
				i++
			}
			if i > start+len(token) {
				token = text[start:i]
			}
			tokens = append(tokens, token)
		}
	}
	return tokens
}

// matchesSentenceEnd checks if text ends with sentence-ending punctuation (. ? !)
// not followed by a digit, matching PHP's preg_match('/[\?\.\!](?!\d).*$/uS', ...).
func matchesSentenceEnd(s string) bool {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '.' || s[i] == '?' || s[i] == '!' {
			// Check it's not followed by a digit
			if i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9' {
				continue
			}
			return true
		}
	}
	return false
}

func substringRunes(s string, start, length int) string {
	runes := []rune(s)
	end := start + length
	if end > len(runes) {
		end = len(runes)
	}
	if start > len(runes) {
		return ""
	}
	return string(runes[start:end])
}

// BalanceTags closes unclosed HTML tags, matching PHP's force_balance_tags().
func BalanceTags(html string) string {
	var stack []string
	var out strings.Builder
	i := 0
	for i < len(html) {
		if html[i] == '<' {
			end := strings.IndexByte(html[i:], '>')
			if end < 0 {
				out.WriteString(html[i:])
				break
			}
			tag := html[i : i+end+1]
			out.WriteString(tag)
			i = i + end + 1

			inner := strings.TrimSpace(tag[1 : len(tag)-1])
			if len(inner) == 0 {
				continue
			}

			// Self-closing tag
			if inner[len(inner)-1] == '/' {
				continue
			}

			// Closing tag
			if inner[0] == '/' {
				name := strings.ToLower(strings.TrimSpace(inner[1:]))
				name = strings.Fields(name)[0]
				// Pop from stack
				for j := len(stack) - 1; j >= 0; j-- {
					if stack[j] == name {
						stack = stack[:j]
						break
					}
				}
				continue
			}

			// Opening tag
			name := strings.ToLower(inner)
			if idx := strings.IndexAny(name, " \t\n\r"); idx >= 0 {
				name = name[:idx]
			}
			// Skip void elements
			if isVoidElement(name) {
				continue
			}
			stack = append(stack, name)
		} else {
			out.WriteByte(html[i])
			i++
		}
	}
	// Close unclosed tags in reverse order
	for j := len(stack) - 1; j >= 0; j-- {
		out.WriteString("</")
		out.WriteString(stack[j])
		out.WriteString(">")
	}
	return out.String()
}

func isVoidElement(name string) bool {
	switch name {
	case "area", "base", "br", "col", "embed", "hr", "img", "input",
		"link", "meta", "param", "source", "track", "wbr":
		return true
	}
	return false
}

// StripTags removes HTML tags except those in allowed list.
// If allowed is nil or empty, all tags are removed.
func StripTags(s string, allowed []string) string {
	if len(allowed) == 0 {
		return stripAllTags(s)
	}
	allowMap := make(map[string]bool, len(allowed))
	for _, t := range allowed {
		allowMap[strings.ToLower(t)] = true
	}
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '<' {
			end := strings.IndexByte(s[i:], '>')
			if end < 0 {
				b.WriteString(s[i:])
				break
			}
			tag := s[i : i+end+1]
			name := extractTagName(tag)
			if allowMap[name] {
				b.WriteString(tag)
			}
			i = i + end + 1
		} else {
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String()
}

func stripAllTags(s string) string {
	var b strings.Builder
	inTag := false
	for i := 0; i < len(s); i++ {
		if s[i] == '<' {
			inTag = true
			continue
		}
		if s[i] == '>' && inTag {
			inTag = false
			continue
		}
		if !inTag {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

func extractTagName(tag string) string {
	if len(tag) < 3 {
		return ""
	}
	inner := tag[1 : len(tag)-1]
	inner = strings.TrimSpace(inner)
	if len(inner) > 0 && inner[0] == '/' {
		inner = inner[1:]
	}
	name := ""
	for _, c := range inner {
		if c == ' ' || c == '\t' || c == '/' || c == '>' {
			break
		}
		name += string(c)
	}
	return strings.ToLower(name)
}

// TextAddMore adds ellipsis and read-more link to the excerpt,
// matching PHP's text_add_more(). The link is inserted before the last
// closing tag if it's p, article, or section; otherwise appended.
func TextAddMore(text, ellipsis, readMore, permalink, title string, linkNewTab, linkScreenReader bool) string {
	suffix := ellipsis
	if readMore != "" {
		screenReaderHTML := ""
		if linkScreenReader {
			screenReaderHTML = `<span class="screen-reader-text"> &#8220;` + title + `&#8221;</span>`
		}
		target := ""
		if linkNewTab {
			target = ` target="_blank"`
		}
		readMore = strings.ReplaceAll(readMore, "{title}", title)
		suffix += ` <a href="` + permalink + `" class="read-more"` + target + `>` + readMore + ` ` + screenReaderHTML + `</a>`
	}

	pos := strings.LastIndex(text, "</")
	if pos >= 0 {
		lastTag := extractClosingTagName(text[pos:])
		appendableTags := map[string]bool{"p": true, "article": true, "section": true}
		if !appendableTags[lastTag] {
			return text + suffix
		}
		return text[:pos] + suffix + text[pos:]
	}

	return text + suffix
}

func extractClosingTagName(s string) string {
	s = strings.TrimPrefix(s, "</")
	s = strings.TrimSuffix(s, ">")
	s = strings.TrimSpace(s)
	return strings.ToLower(s)
}
