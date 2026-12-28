// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"regexp"
	"strings"
)

// The few edits Kadence makes with WP_HTML_Tag_Processor: one attribute
// or class on the first tag that matches.

var (
	openTag   = regexp.MustCompile(`<([A-Za-z][A-Za-z0-9-]*)((?:\s+[^\s"'>/=]+(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]*))?)*)\s*/?>`)
	attribute = regexp.MustCompile(`\s+([^\s"'>/=]+)(?:\s*=\s*("[^"]*"|'[^']*'|[^\s>]*))?`)
)

type tagSpan struct{ start, end int }

// firstTag is the first opening tag of that name, or with that class
// when name is "".
func firstTag(content, name, class string) (tagSpan, bool) {
	for _, m := range openTag.FindAllStringSubmatchIndex(content, -1) {
		tag := content[m[2]:m[3]]
		if name != "" {
			if strings.EqualFold(tag, name) {
				return tagSpan{m[0], m[1]}, true
			}
			continue
		}
		value, ok := attrValue(content[m[4]:m[5]], "class")
		if !ok {
			continue
		}
		for _, c := range strings.Fields(value) {
			if c == class {
				return tagSpan{m[0], m[1]}, true
			}
		}
	}
	return tagSpan{}, false
}

func attrValue(attrs, name string) (string, bool) {
	for _, m := range attribute.FindAllStringSubmatch(attrs, -1) {
		if strings.EqualFold(m[1], name) {
			return strings.Trim(m[2], `"'`), true
		}
	}
	return "", false
}

// setAttribute is set_attribute() on the tag at span, value already escaped.
func setAttribute(content string, span tagSpan, name, value string) string {
	tag := content[span.start:span.end]
	fresh := name + `="` + value + `"`
	for _, m := range attribute.FindAllStringSubmatchIndex(tag, -1) {
		if strings.EqualFold(tag[m[2]:m[3]], name) {
			tag = tag[:m[2]] + fresh + tag[m[1]:]
			return content[:span.start] + tag + content[span.end:]
		}
	}
	nameEnd := 1
	for nameEnd < len(tag) && !isSpace(tag[nameEnd]) && tag[nameEnd] != '>' && tag[nameEnd] != '/' {
		nameEnd++
	}
	tag = tag[:nameEnd] + " " + fresh + tag[nameEnd:]
	return content[:span.start] + tag + content[span.end:]
}

// addClasses is add_class() of each class on the tag at span.
func addClasses(content string, span tagSpan, classes []string) string {
	tag := content[span.start:span.end]
	value, _ := attrValue(tag[1:], "class")
	have := strings.Fields(value)
	out := strings.TrimSpace(value)
	for _, c := range classes {
		seen := false
		for _, h := range have {
			if h == c {
				seen = true
			}
		}
		if seen {
			continue
		}
		have = append(have, c)
		if out != "" {
			out += " "
		}
		out += c
	}
	return setAttribute(content, span, "class", EscAttr(out))
}

var cssIdentifierJunk = regexp.MustCompile(`[^A-Za-z0-9_-]+`)

// setPalette is render_palette_attribute().
func setPalette(name string, a V, content string) string {
	palette := a.Get("kbPalette")
	if palette.K != Str || palette.S == "" || content == "" {
		return content
	}
	span, ok := firstTag(content, "", "wp-block-kadence-"+name)
	if !ok {
		return content
	}
	return setAttribute(content, span, "data-kb-palette", EscAttr(cssIdentifierJunk.ReplaceAllString(palette.S, "-")))
}

// legacyPresets is the singlebtn block's LEGACY_PRESETS.
var legacyPresets = map[string]string{"inherit": "theme-base", "inherit-secondary": "theme-secondary", "outline": "outline"}

// castString is Cast::to_string().
func castString(v V) string {
	if v.K == Arr {
		return ""
	}
	return v.String()
}

// storedPreset is stored_preset(), with the singlebtn block's legacy styles.
func storedPreset(name string, a V) string {
	stored := castString(a.Get("kbPreset"))
	if stored == "" && name == "singlebtn" {
		stored = legacyPresets[castString(a.Get("inheritStyles"))]
	}
	return stored
}

// Preset is what resolved_preset() answers.
type Preset struct {
	Slug, Class string
	Default     bool
}

// resolvedPreset is resolved_preset() over the active library, with
// Preset_Fallback::resolve(); ok false for a block without presets.
func resolvedPreset(name string, a V) (Preset, bool) {
	list, ok := active.presets[name]
	if !ok {
		return Preset{}, false
	}
	stored := storedPreset(name, a)
	resolved := list[0]
	found := false
	for _, p := range list {
		if stored != "" && p[0] == stored {
			resolved, found = p, true
		}
	}
	if !found && len(stored) > len("theme-") && strings.HasPrefix(stored, "theme-") {
		for _, p := range list {
			if p[0] == "theme-base" {
				resolved = p
			}
		}
	}
	return Preset{Slug: resolved[0], Class: resolved[1], Default: resolved[0] == list[0][0]}, true
}

// setPresetClass is render_preset_class() over the active library.
func setPresetClass(name string, a V, content string) string {
	if a.K != Arr || content == "" || storedPreset(name, a) == "" {
		return content
	}
	preset, class := castString(a.Get("kbPreset")), ""
	if resolved, ok := resolvedPreset(name, a); ok {
		if resolved.Default {
			return content
		}
		preset, class = resolved.Slug, resolved.Class
	}
	if preset == "" {
		return content
	}
	classes := []string{"kb-preset--" + cssIdentifierJunk.ReplaceAllString(preset, "-")}
	for _, c := range strings.Fields(class) {
		if c = sanitizeHTMLClass(c); c != "" && c != classes[0] {
			classes = append(classes, c)
		}
	}
	span, ok := firstTag(content, "", "wp-block-kadence-"+name)
	if !ok {
		return content
	}
	return addClasses(content, span, classes)
}

// sanitizeHTMLClass is sanitize_html_class(): percent escapes and every
// byte but letters, digits, `_` and `-` out.
func sanitizeHTMLClass(c string) string {
	c = percentEscape.ReplaceAllString(c, "")
	return cssIdentifierJunk.ReplaceAllString(c, "")
}

var percentEscape = regexp.MustCompile(`%[a-fA-F0-9][a-fA-F0-9]`)
