// SPDX-License-Identifier: AGPL-3.0-or-later

package sp

import "strings"

// ExpandTemplate replaces {title}, {permalink}, {year}, {monthnum}, {day},
// {hour}, {minute}, {second}, {post_id}, {category} in the post display
// template, matching PHP's wsp_manage_option() callback.
func ExpandTemplate(template string, wp Wp, postID int) string {
	var b strings.Builder
	i := 0
	for i < len(template) {
		if template[i] == '{' {
			end := strings.IndexByte(template[i:], '}')
			if end < 0 {
				b.WriteByte(template[i])
				i++
				continue
			}
			key := strings.ToLower(template[i+1 : i+end])
			replaced := true
			switch key {
			case "title":
				b.WriteString(wp.GetTitle(postID))
			case "permalink":
				b.WriteString(wp.GetPermalink(postID))
			case "year":
				b.WriteString(wp.GetTime("Y", postID))
			case "monthnum":
				b.WriteString(wp.GetTime("m", postID))
			case "day":
				b.WriteString(wp.GetTime("d", postID))
			case "hour":
				b.WriteString(wp.GetTime("H", postID))
			case "minute":
				b.WriteString(wp.GetTime("i", postID))
			case "second":
				b.WriteString(wp.GetTime("s", postID))
			case "post_id":
				b.WriteString(intStr(postID))
			case "category":
				b.WriteString(wp.GetPostCategory(postID))
			default:
				replaced = false
				b.WriteString(template[i : i+end+1])
			}
			if replaced {
				i += end + 1
			} else {
				i += end + 1
			}
			continue
		}
		b.WriteByte(template[i])
		i++
	}
	return b.String()
}

func intStr(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}
