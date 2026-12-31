// SPDX-License-Identifier: AGPL-3.0-or-later

package rt

import (
	"strings"
	"unicode"
)

// CalculateReadingTime calculates the estimated reading time for a piece of
// content, matching PHP's rt_calculate_reading_time().
//
// content is the raw post_content HTML. wpm is words per minute.
// excludeImages controls whether images add to the reading time.
// stripShortcodes strips shortcodes from content (pass nil to keep them).
// stripTags strips HTML tags from content.
//
// Returns a display string: "< 1" for under a minute, or the ceiling integer.
func CalculateReadingTime(content string, wpm float64, excludeImages bool, stripShortcodes, stripTags func(string) string) string {
	if wpm <= 0 {
		wpm = 300
	}

	numberOfImages := countImages(content)

	if stripShortcodes != nil {
		content = stripShortcodes(content)
	}

	if stripTags != nil {
		content = stripTags(content)
	}

	wordCount := CountWords(content)

	if !excludeImages {
		additional := CalculateImages(numberOfImages, wpm)
		wordCount += additional
	}

	readingTime := float64(wordCount) / wpm

	if readingTime < 1 {
		return "< 1"
	}
	return intStr(ceil(readingTime))
}

// CalculateImages returns additional word-equivalent count for images, matching
// PHP's rt_calculate_images(). Based on Medium's methodology:
// first image 12 seconds, second 11, ..., image 10+ is 3 seconds each.
func CalculateImages(totalImages int, wpm float64) int {
	if wpm <= 0 {
		wpm = 300
	}
	additional := 0.0
	for i := 1; i <= totalImages; i++ {
		if i >= 10 {
			additional += 3.0 * wpm / 60.0
		} else {
			additional += float64(12-(i-1)) * wpm / 60.0
		}
	}
	return int(additional)
}

// CountWords counts the number of words in text by splitting on whitespace,
// matching PHP's preg_split('/\s+/', $content).
func CountWords(text string) int {
	fields := strings.FieldsFunc(text, unicode.IsSpace)
	return len(fields)
}

// StripTags removes all HTML tags from s, matching PHP's wp_strip_all_tags().
func StripTags(s string) string {
	var b strings.Builder
	inTag := false
	for i := 0; i < len(s); i++ {
		if s[i] == '<' {
			inTag = true
			continue
		}
		if s[i] == '>' {
			inTag = false
			b.WriteByte(' ')
			continue
		}
		if !inTag {
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// StripShortcodes removes WordPress shortcodes from content, matching PHP's
// strip_shortcodes(). Removes both [tag ...] and [tag ...]...[/tag].
func StripShortcodes(s string) string {
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '[' {
			end := findShortcodeEnd(s, i)
			if end > i {
				i = end
				continue
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func findShortcodeEnd(s string, start int) int {
	// Find the tag name after [
	i := start + 1
	if i >= len(s) {
		return -1
	}
	// Skip closing shortcodes [/tag]
	if s[i] == '/' {
		return -1
	}
	// Read tag name
	tagStart := i
	for i < len(s) && s[i] != ']' && s[i] != ' ' && s[i] != '/' {
		i++
	}
	if i >= len(s) || tagStart == i {
		return -1
	}
	tagName := s[tagStart:i]

	// Skip to closing ]
	for i < len(s) && s[i] != ']' {
		i++
	}
	if i >= len(s) {
		return -1
	}
	i++ // past ]

	// Check for self-closing [tag /]
	if i >= 2 && s[i-2] == '/' {
		return i
	}

	// Look for [/tag]
	closer := "[/" + tagName + "]"
	idx := strings.Index(s[i:], closer)
	if idx >= 0 {
		return i + idx + len(closer)
	}

	// Self-closing (no closing tag found), just remove the opening tag
	return i
}

// countImages counts <img occurrences in content, matching PHP's
// substr_count(strtolower($content), '<img ').
func countImages(content string) int {
	lower := strings.ToLower(content)
	return strings.Count(lower, "<img ")
}

func ceil(f float64) int {
	n := int(f)
	if f > float64(n) {
		return n + 1
	}
	return n
}

// AddPostfix chooses the singular or plural postfix based on reading time,
// matching PHP's rt_add_postfix().
func AddPostfix(readingTime, singular, multiple string) string {
	// If the reading time parses to > 1, use multiple; otherwise singular.
	n := 0
	for _, c := range readingTime {
		if c >= '0' && c <= '9' {
			n = n*10 + int(c-'0')
		}
	}
	if n > 1 {
		return multiple
	}
	return singular
}

// GenerateOutput generates the reading time HTML output, matching PHP's
// rt_generate_reading_time_output(). The label and postfix must already be
// sanitized by the caller (the host's wp_kses with the plugin's allowed tags).
func GenerateOutput(label, readingTime, postfix, style string) string {
	var b strings.Builder
	b.WriteString(`<span class="span-reading-time rt-reading-time"`)
	if style != "" {
		b.WriteString(` style="display: `)
		b.WriteString(EscAttr(style))
		b.WriteString(`;"`)
	}
	b.WriteString(`><span class="rt-label rt-prefix">`)
	b.WriteString(label)
	b.WriteString(`</span> <span class="rt-time"> `)
	b.WriteString(EscHTML(readingTime))
	b.WriteString(`</span> <span class="rt-label rt-postfix">`)
	b.WriteString(postfix)
	b.WriteString(`</span></span>`)
	return b.String()
}

// KsesAllowed is the JSON allowed-tags list the PHP plugin passes to wp_kses:
// br, em, b, strong with no attributes.
const KsesAllowed = `{"br":[],"em":[],"b":[],"strong":[]}`

// SettingsLink returns the HTML for the Settings link on the Plugins screen.
func SettingsLink() string {
	return `<a href="options-general.php?page=` + PageSlug + `">Settings</a>`
}
