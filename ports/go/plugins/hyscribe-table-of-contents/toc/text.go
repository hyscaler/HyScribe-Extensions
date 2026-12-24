// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"regexp"
	"strconv"
	"strings"
)

// lessOrEqual is PHP 8's `$n <= $v`.
func lessOrEqual(n int64, v any) bool { return compare(v, float64(n)) >= 0 }

// IsMobile is wp_is_mobile() of the request's user agent.
func IsMobile(h Host) bool {
	ua := h.Server("HTTP_USER_AGENT")
	for _, s := range []string{"Mobile", "Android", "Silk/", "Kindle", "BlackBerry", "Opera Mini", "Opera Mobi"} {
		if strings.Contains(ua, s) {
			return true
		}
	}
	return false
}

var (
	styleElements  = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	scriptElements = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
)

// WordCount is how the word count limit counts a post's words:
// str_word_count() of its text.
func WordCount(content string) int64 {
	content = styleElements.ReplaceAllLiteralString(content, "")
	content = scriptElements.ReplaceAllLiteralString(content, "")
	content = Decode(StripAllTags(content))
	content = whiteSpace.ReplaceAllLiteralString(Trim(content), " ")
	return strWordCount(content)
}

// strWordCount is str_word_count(): runs of letters, `'` and `-`, but not
// a `'` or `-` that starts the text or a `-` that ends it.
func strWordCount(s string) int64 {
	p, e := 0, len(s)
	if p < e && (s[p] == '\'' || s[p] == '-') {
		p++
	}
	if e > p && s[e-1] == '-' {
		e--
	}
	var n int64
	for p < e {
		start := p
		for p < e && (isAlpha(s[p]) || s[p] == '\'' || s[p] == '-') {
			p++
		}
		if p > start {
			n++
		} else {
			p++
		}
	}
	return n
}

var wordSplit = regexp.MustCompile(`[\n\r\t ]+`)

// TrimWords is wp_trim_words( $text, $n ) in English.
func TrimWords(text string, n int64) string {
	text = StripAllTags(text)
	var words []string
	for _, w := range wordSplit.Split(text, -1) {
		if w != "" {
			words = append(words, w)
		}
	}
	// preg_split()'s limit of n + 1 leaves a count above n whenever there
	// are more words; a limit below 1 is none, which drops the last word.
	switch {
	case n < 0 && len(words) > 0:
		return strings.Join(words[:len(words)-1], " ") + "&hellip;"
	case n >= 0 && int64(len(words)) > n:
		return strings.Join(words[:n], " ") + "&hellip;"
	}
	return strings.Join(words, " ")
}

var breakElement = regexp.MustCompile(`(?i)<br(?:[\s/][^>]*)?>`)

// StripTagsAllow is strip_tags( $text, '<br>' ): the line break tags kept
// as written.
func StripTagsAllow(text, _ string) string {
	var kept []string
	text = breakElement.ReplaceAllStringFunc(text, func(tag string) string {
		kept = append(kept, tag)
		return "\uE000" + strconv.Itoa(len(kept)-1) + "\uE001"
	})
	text = StripTags(text)
	for i, tag := range kept {
		text = strings.Replace(text, "\uE000"+strconv.Itoa(i)+"\uE001", tag, 1)
	}
	return text
}

// TheTitle is get_the_title() of a title: the_title's texturizing,
// characters, trimming and capital P.
func TheTitle(title string) string {
	title = Trim(ConvertChars(texturize(title)))
	return strings.ReplaceAll(title, "Wordpress", "WordPress")
}
