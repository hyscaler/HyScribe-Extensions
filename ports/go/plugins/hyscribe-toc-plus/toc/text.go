// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// TheTitle is the_title's filters on a title: texturizing, characters,
// trimming and capital P.
func TheTitle(title string) string {
	title = Trim(ConvertChars(texturize(title)))
	return strings.ReplaceAll(title, "Wordpress", "WordPress")
}

// WidgetTitle is the widget_title filters on a title.
func WidgetTitle(title string) string { return EscHTML(ConvertChars(texturize(title))) }

var numericEntities = regexp.MustCompile(`&#(?:[xX]0*(?:27|22|26)|0*(?:39|34|60|62|38));|&(?:quot|lt|gt|amp);`)

// SpecialcharsDecode is wp_specialchars_decode( $s, ENT_QUOTES ): the
// quotes, angle brackets and ampersand from their entities.
func SpecialcharsDecode(s string) string {
	return numericEntities.ReplaceAllStringFunc(s, func(e string) string {
		body := strings.TrimLeft(strings.ToLower(strings.Trim(e, "&#;")), "x0")
		hex := len(e) > 2 && (e[2] == 'x' || e[2] == 'X')
		switch {
		case body == "quot", !hex && body == "34", hex && body == "22":
			return `"`
		case body == "lt", !hex && body == "60":
			return "<"
		case body == "gt", !hex && body == "62":
			return ">"
		case body == "amp", !hex && body == "38", hex && body == "26":
			return "&"
		}
		return "'"
	})
}

var (
	octet     = regexp.MustCompile(`(?i)%[a-f0-9]{2}`)
	textSpace = regexp.MustCompile(`[\r\n\t ]+`)
	spaceRuns = regexp.MustCompile(` +`)
)

// preKsesLessThan is wp_pre_kses_less_than(): a `<` that opens no tag,
// up to the next `<` or the end, escaped.
func preKsesLessThan(s string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(s, '<')
		if i < 0 {
			return b.String() + s
		}
		b.WriteString(s[:i])
		j := i + 1
		for j < len(s) && s[j] != '>' && s[j] != '<' {
			j++
		}
		if j < len(s) && s[j] == '>' {
			b.WriteString(s[i : j+1])
			s = s[j+1:]
			continue
		}
		b.WriteString(EscHTML(s[i:j]))
		s = s[j:]
	}
}

// SanitizeTextField is sanitize_text_field().
func SanitizeTextField(s string) string {
	if !utf8.ValidString(s) {
		return ""
	}
	if strings.Contains(s, "<") {
		s = strings.ReplaceAll(StripAllTags(preKsesLessThan(s)), "<\n", "&lt;\n")
	}
	s = Trim(textSpace.ReplaceAllLiteralString(s, " "))
	found := false
	for {
		m := octet.FindString(s)
		if m == "" {
			break
		}
		s, found = strings.ReplaceAll(s, m, ""), true
	}
	if found {
		s = Trim(spaceRuns.ReplaceAllLiteralString(s, " "))
	}
	return s
}

// HasShortcode is has_shortcode( $content, $tag ) of a registered tag.
func HasShortcode(content, tag string) bool {
	for from := 0; ; {
		at := strings.Index(content[from:], "["+tag)
		if at < 0 {
			return false
		}
		after := from + at + 1 + len(tag)
		from += at + 1
		if after < len(content) && (isWord(content[after]) || content[after] == '-') {
			continue
		}
		if strings.Contains(content[after:], "]") {
			return true
		}
	}
}
