// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

import "strings"

// Version is the original's version, which the package keeps.
const Version = "2.8.11"

// isSpace is PCRE's \s without the u flag.
func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

// tagEnd is where `\[\/?(?:names)(?:\]|\s.*?\])` matching at i ends, or
// -1: `.` stops at a line feed, as without the s flag.
func tagEnd(s string, i int, names []string) int {
	j := i + 1
	if j < len(s) && s[j] == '/' {
		j++
	}
	for _, name := range names {
		if !strings.HasPrefix(s[j:], name) {
			continue
		}
		k := j + len(name)
		if k < len(s) && s[k] == ']' {
			return k + 1
		}
		if k >= len(s) || !isSpace(s[k]) {
			return -1
		}
		for k++; k < len(s) && s[k] != '\n'; k++ {
			if s[k] == ']' {
				return k + 1
			}
		}
		return -1
	}
	return -1
}

// splitTags is preg_split() of s on the tags of names, the tags kept,
// with PREG_SPLIT_NO_EMPTY and PREG_SPLIT_DELIM_CAPTURE.
func splitTags(s string, names []string) []string {
	var parts []string
	add := func(part string) {
		if part != "" {
			parts = append(parts, part)
		}
	}
	from := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '[' {
			continue
		}
		if end := tagEnd(s, i, names); end >= 0 {
			add(s[from:i])
			add(s[i:end])
			from, i = end, end-1
		}
	}
	add(s[from:])
	return parts
}

// FormHTML is wpcf7cf_properties()'s form: each [group] tag as the
// element the script shows and hides.
func FormHTML(form string) string {
	var b strings.Builder
	var stack []string
	for _, part := range splitTags(form, []string{"group"}) {
		switch {
		case strings.HasPrefix(part, "[group "):
			parts := strings.Split(strings.TrimRight(part, "]"), " ")[1:]
			id, element := parts[0], "div"
			var data, classes []string
			for _, option := range parts[1:] {
				name, value, _ := strings.Cut(option, ":")
				switch name {
				case "inline":
					element = "span"
				case "clear_on_hide":
					data = append(data, "data-clear_on_hide")
				case "class":
					if value, _, _ = strings.Cut(value, ":"); value != "" && value != "0" {
						classes = append(classes, value)
					}
				}
			}
			stack = append(stack, element)
			b.WriteString("<" + element + ` data-id="` + EscAttr(id) + `" data-orig_data_id="` + EscAttr(id) + `" ` +
				strings.Join(data, " ") + ` class="` + EscAttr(strings.Join(classes, " ")) + `" data-class="wpcf7cf_group">`)
		case part == "[/group]":
			element := ""
			if n := len(stack); n > 0 {
				element, stack = stack[n-1], stack[:n-1]
			}
			b.WriteString("</" + element + ">")
		default:
			b.WriteString(part)
		}
	}
	return b.String()
}
