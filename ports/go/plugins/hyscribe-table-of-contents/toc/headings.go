// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// Heading is one match of the heading pattern, as the plugin keeps it.
type Heading struct {
	// Match, Open, Level and Inner are the pattern's groups 0 to 3.
	Match, Open, Level, Inner string
	Alternate                 string
	HasAlternate              bool
	ID                        string
	Page                      int
}

// FindHeadings is preg_match_all( '/(<h([1-6]{1})[^>]*>)(.*)<\/h\2>/msuUi' ):
// each opening tag up to its first `>`, then the shortest text up to the
// closing tag of the same level. Text that is not UTF-8 has none.
func FindHeadings(s string) []Heading {
	if !utf8.ValidString(s) {
		return nil
	}
	var out []Heading
	for i := 0; i+2 < len(s); {
		if s[i] != '<' || s[i+1]|0x20 != 'h' || s[i+2] < '1' || s[i+2] > '6' {
			i++
			continue
		}
		gt := strings.IndexByte(s[i+3:], '>')
		if gt < 0 {
			break
		}
		openEnd := i + 3 + gt + 1
		level := s[i+2]
		end := closeTag(s, openEnd, level)
		if end < 0 {
			i++
			continue
		}
		stop := end + 5
		out = append(out, Heading{
			Match: s[i:stop], Open: s[i:openEnd], Level: string(level), Inner: s[openEnd:end],
		})
		i = stop
	}
	return out
}

// closeTag is where the first `</hN>` at or after from starts, any case.
func closeTag(s string, from int, level byte) int {
	for k := from; k+5 <= len(s); k++ {
		if s[k] == '<' && s[k+1] == '/' && s[k+2]|0x20 == 'h' && s[k+3] == level && s[k+4] == '>' {
			return k
		}
	}
	return -1
}

// pregQuote is preg_quote() without a delimiter.
func pregQuote(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == 0:
			b.WriteString(`\000`)
			continue
		case strings.IndexByte(`.\+*?[^]$(){}=!<>|:-#`, c) >= 0:
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	return b.String()
}

// wildcard turns a quoted pattern's `\*` into `.*` and escapes `/` and
// `%`, as the plugin does before matching.
func wildcard(s string) string {
	s = strings.ReplaceAll(s, `\*`, ".*")
	s = strings.ReplaceAll(s, "/", `\/`)
	return strings.ReplaceAll(s, "%", `\%`)
}

// pregMatchLine is preg_match( '/^' . $pattern . '$/imU', $subject ): false
// for a pattern that does not compile, as PHP warns and answers false.
func pregMatchLine(pattern, subject string) bool {
	re, err := regexp.Compile(`(?imU)^` + pattern + `$`)
	if err != nil {
		return false
	}
	return re.MatchString(subject)
}

// levels is the heading levels kept: the post's, else the settings'.
func (p *Processor) levels() []any {
	if v, ok := p.override.levels(); ok {
		return v
	}
	if list := Values(p.host.Meta(p.post.ID, "_ez-toc-heading-levels")); len(list) > 0 {
		return list
	}
	return Values(p.opts.Get("heading_levels", []any{}))
}

// exclusion is the exclude setting: the post's, else the settings'.
func (p *Processor) exclusion() string {
	if v, ok := p.override.exclude(); ok {
		return v
	}
	if m := p.host.Meta(p.post.ID, "_ez-toc-exclude"); Truthy(m) {
		return Str(m)
	}
	return p.opts.Str("exclude", false)
}

// texturizes is whether the plugin texturizes a heading before matching,
// which it skips under Divi Machine and the Fortunato Pro theme.
func (p *Processor) texturizes() bool {
	return !p.host.PluginActive("divi-machine/divi-machine.php") && p.host.ThemeName() != "Fortunato Pro"
}

func (p *Processor) excludeHeadings(matches []Heading) []Heading {
	exclude := p.exclusion()
	if !Truthy(exclude) {
		return matches
	}
	patterns := strings.Split(exclude, "|")
	for j, e := range patterns {
		patterns[j] = wildcard(Trim(pregQuote(e)))
	}
	var kept []Heading
	for _, m := range matches {
		against := StripAllTags(strings.NewReplacer("\r", " ", "\n", " ").Replace(m.Match))
		if p.texturizes() {
			against = texturize(against)
		}
		against = Trim(DecodeNoQuotes(against))
		found := false
		for _, e := range patterns {
			if p.texturizes() {
				e = texturize(e)
			}
			if pregMatchLine(DecodeNoQuotes(e), against) {
				found = true
				break
			}
		}
		if !found {
			kept = append(kept, m)
		}
	}
	return kept
}

func (p *Processor) removeHeadings(matches []Heading) []Heading {
	levels := p.levels()
	if len(levels) == 6 {
		return matches
	}
	var kept []Heading
	for _, m := range matches {
		if InArray(m.Level, levels, false) {
			kept = append(kept, m)
		}
	}
	return kept
}

func removeEmptyHeadings(matches []Heading) []Heading {
	var kept []Heading
	for _, m := range matches {
		if Truthy(Trim(StripAllTags(m.Match))) {
			kept = append(kept, m)
		}
	}
	return kept
}

// alternates are the post's alternate heading titles, `heading|alternate`
// a line.
func (p *Processor) alternates() [][2]string {
	value := p.host.Meta(p.post.ID, "_ez-toc-alttext")
	if !Truthy(value) {
		return nil
	}
	lines := regexp.MustCompile(`\r\n|[\r\n]`).Split(Str(value), -1)
	var out [][2]string
	seen := map[string]int{}
	for _, line := range lines {
		parts := strings.Split(line, "|")
		if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
			continue
		}
		if at, ok := seen[parts[0]]; ok {
			out[at][1] = parts[1]
			continue
		}
		seen[parts[0]] = len(out)
		out = append(out, [2]string{parts[0], parts[1]})
	}
	return out
}

func (p *Processor) alternateHeadings(matches []Heading) {
	alts := p.alternates()
	for i := range matches {
		for _, alt := range alts {
			original := Trim(alt[0])
			if p.texturizes() {
				original = texturize(original)
			}
			original = strings.ReplaceAll(original, "\xc2\xa0", " ")
			original = wildcard(pregQuote(original))
			subject := strings.ReplaceAll(StripAllTags(matches[i].Match), "\xc2\xa0", " ")
			if pregMatchLine(original, subject) {
				matches[i].Alternate, matches[i].HasAlternate = alt[1], true
			}
		}
	}
}

var (
	breakTag   = regexp.MustCompile("(?i)<br[/\\s]*>")
	whiteSpace = regexp.MustCompile(`[ \t\n\v\f\r]+`)
	hyphens    = regexp.MustCompile(`-+`)
	underlines = regexp.MustCompile(`_+`)
)

// br2 is the plugin's br2(): line break tags replaced.
func br2(s, to string) string { return breakTag.ReplaceAllLiteralString(s, to) }

// GenerateID is generateHeadingIDFromTitle() of a heading's match, before
// its collision suffix.
func GenerateID(heading string, opts Options) string {
	s := Decode(heading)
	s = br2(s, " ")
	s = Trim(StripAllTags(s))
	s = RemoveAccents(s)
	s = strings.NewReplacer("\r", " ", "\n", " ").Replace(s)
	s = Htmlentities2(s)
	s = strings.NewReplacer("&amp;", " ", "&nbsp;", " ").Replace(s)
	s = strings.ReplaceAll(s, "&shy;", "")
	s = Decode(s)
	// preg_replace() with /u answers null for text that is not UTF-8.
	if !utf8.ValidString(s) {
		s = ""
	}
	s = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s)
	// One replacement at a time, as str_replace() goes through its list.
	for _, from := range []string{"*", "'", "(", ")", ";", "@", "&", "=", "+", "$", ",", "/", "?", "#", "[", "]"} {
		s = strings.ReplaceAll(s, from, "")
	}
	for _, from := range []string{"%", "{", "}", "|", "\\", "^", "~", "[", "]", "`"} {
		s = strings.ReplaceAll(s, from, "")
	}
	for _, from := range []string{"$", ".", "+", "!", "*", "'", "(", ")", ",", "’"} {
		s = strings.ReplaceAll(s, from, "")
	}
	for _, from := range []string{"â€“", "â€”"} {
		s = strings.ReplaceAll(s, from, "-")
	}
	for _, from := range []string{"â€˜", "â€™", "â€œ", "â€"} {
		s = strings.ReplaceAll(s, from, "")
	}
	s = strings.ReplaceAll(s, ":", "_")
	s = whiteSpace.ReplaceAllLiteralString(s, "_")
	s = hyphens.ReplaceAllLiteralString(s, "-")
	s = underlines.ReplaceAllLiteralString(s, "_")
	s = strings.TrimRight(s, "-_")
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isDigit(c) || isAlpha(c) || strings.IndexByte("_.!~*'();,/?:@&=+$#-", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	s = b.String()
	if opts.Has("lowercase") {
		s = strings.ToLower(s)
	}
	if !Truthy(s) || LooseEqual(true, opts.Get("all_fragment_prefix", false)) {
		if prefix := opts.Get("fragment_prefix", false); Truthy(prefix) {
			s = Str(prefix)
		} else {
			s = "_"
		}
	}
	if opts.Has("hyphenate") {
		s = hyphens.ReplaceAllLiteralString(strings.ReplaceAll(s, "_", "-"), "-")
	}
	return s
}

// uniqueID adds the collision suffix: the second heading with an ID gets
// `-2`, and so on.
func (p *Processor) uniqueID(id string) string {
	if n, ok := p.collisions[id]; ok {
		p.collisions[id] = n + 1
		return id + "-" + itoa(n+1)
	}
	p.collisions[id] = 1
	return id
}
