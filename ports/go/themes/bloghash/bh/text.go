// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import (
	"regexp"
	"strings"
)

// The dynamic CSS's minify().

// isSpace is PCRE's \s.
func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

var (
	cssComment     = regexp.MustCompile(`/\*[^!](.*?)\*/`)
	cssAfter       = regexp.MustCompile(`(,|:|;|\{|}) `)
	cssBefore      = regexp.MustCompile(` (,|;|\{|})`)
	cssZeroDecimal = regexp.MustCompile(`(?i)(:| )0\.([0-9]+)(%|em|ex|px|in|cm|mm|pt|pc)`)
	cssZeroUnit    = regexp.MustCompile(`(?i)(:| )(\.?)0(%|em|ex|px|in|cm|mm|pt|pc)`)
)

// minify is Bloghash_Dynamic_Styles::minify().
func minify(css string) string {
	// \s+ becomes one space, so the later patterns see spaces alone.
	var b strings.Builder
	for i := 0; i < len(css); i++ {
		if isSpace(css[i]) {
			for i+1 < len(css) && isSpace(css[i+1]) {
				i++
			}
			b.WriteByte(' ')
			continue
		}
		b.WriteByte(css[i])
	}
	css = cssComment.ReplaceAllString(b.String(), "")
	css = cssAfter.ReplaceAllString(css, "$1")
	css = cssBefore.ReplaceAllString(css, "$1")
	css = cssZeroDecimal.ReplaceAllString(css, "${1}.${2}${3}")
	css = cssZeroUnit.ReplaceAllString(css, "${1}0")
	return strings.Trim(css, " \t\n\r\x00\x0B")
}
