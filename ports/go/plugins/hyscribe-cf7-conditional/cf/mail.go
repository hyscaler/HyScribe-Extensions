// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

import (
	"strconv"
	"strings"
)

// isMailName is a character of a mail group's name after its first.
func isMailName(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || strings.IndexByte(":._-", c) >= 0
}

func skipSpace(s string, i int) int {
	for i < len(s) && isSpace(s[i]) {
		i++
	}
	return i
}

// joinGaps is one pass of preg_replace( WPCF7CF_REGEX_MAIL_UNWANTED_WHITESPACE,
// '$1$2', $s ): the whitespace between a closing tag and the next tag cut.
func joinGaps(s string) (string, bool) {
	var b strings.Builder
	changed := false
	from := 0
	for i := 0; i+1 < len(s); i++ {
		if s[i] != '[' || s[i+1] != '/' {
			continue
		}
		close := strings.IndexByte(s[i:], ']')
		if close < 0 {
			break
		}
		gap := i + close + 1
		next := skipSpace(s, gap)
		if next == gap || next >= len(s) || s[next] != '[' {
			continue
		}
		b.WriteString(s[from:gap])
		b.WriteByte('[')
		from, i, changed = next+1, next, true
	}
	b.WriteString(s[from:])
	return b.String(), changed
}

// mailGroup is a match of WPCF7CF_REGEX_MAIL_GROUP_INVERTIBLE at i.
type mailGroup struct {
	end      int
	inverted bool
	name     string
	content  string
}

// openTag is `\[\s*(!?)\s*([a-zA-Z_][0-9a-zA-Z:._-]*)\s*\]` at i.
func openTag(s string, i int) (end int, inverted bool, name string, ok bool) {
	j := skipSpace(s, i+1)
	if j < len(s) && s[j] == '!' {
		inverted = true
		j = skipSpace(s, j+1)
	}
	k := j
	if k < len(s) && (s[k] == '_' || s[k] >= 'a' && s[k] <= 'z' || s[k] >= 'A' && s[k] <= 'Z') {
		for k++; k < len(s) && isMailName(s[k]); k++ {
		}
	}
	if k == j {
		return 0, false, "", false
	}
	end = skipSpace(s, k)
	if end >= len(s) || s[end] != ']' {
		return 0, false, "", false
	}
	return end + 1, inverted, s[j:k], true
}

// closeTag is `\[\s*/\s*\1\s*\2\s*\]` at i: where it ends, or -1.
func closeTag(s string, i int, inverted bool, name string) int {
	j := skipSpace(s, i+1)
	if j >= len(s) || s[j] != '/' {
		return -1
	}
	j = skipSpace(s, j+1)
	if inverted {
		if j >= len(s) || s[j] != '!' {
			return -1
		}
		j++
	}
	j = skipSpace(s, j)
	if !strings.HasPrefix(s[j:], name) {
		return -1
	}
	j = skipSpace(s, j+len(name))
	if j >= len(s) || s[j] != ']' {
		return -1
	}
	return j + 1
}

func groupAt(s string, i int) (mailGroup, bool) {
	start, inverted, name, ok := openTag(s, i)
	if !ok {
		return mailGroup{}, false
	}
	for j := start; j < len(s); j++ {
		if s[j] != '[' {
			continue
		}
		if end := closeTag(s, j, inverted, name); end >= 0 {
			return mailGroup{end, inverted, name, s[start:j]}, true
		}
	}
	return mailGroup{}, false
}

// MailParser is Wpcf7cfMailParser over what a submission posted.
type MailParser struct {
	Hidden, Visible, Repeaters Value
	Posted                     *Array
	// MaxRepeaters is the wpcf7cf_max_repeater_count filter of 200.
	MaxRepeaters func() int64
}

// among is in_array( $name, $list ), loosely, of a decoded list.
func among(name string, list Value) bool {
	if list.K != Arr {
		return false
	}
	for _, v := range list.A.Values() {
		switch v.K {
		case Bool:
			if v.B {
				return true
			}
		case Int, Float, String:
			if v.String() == name {
				return true
			}
		}
	}
	return false
}

// Parse is getParsedMail(): hidden groups dropped, visible ones unwrapped,
// inverted ones the other way, repeaters repeated.
func (p MailParser) Parse(s string) string {
	var b strings.Builder
	from := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '[' {
			continue
		}
		g, ok := groupAt(s, i)
		if !ok {
			continue
		}
		b.WriteString(s[from:i])
		b.WriteString(p.replace(s[i:g.end], g))
		from, i = g.end, g.end-1
	}
	b.WriteString(s[from:])
	return b.String()
}

func (p MailParser) replace(whole string, g mailGroup) string {
	switch {
	case among(g.name, p.Hidden):
		if g.inverted {
			return p.Parse(g.content)
		}
		return ""
	case among(g.name, p.Visible):
		if g.inverted {
			return ""
		}
		return p.Parse(g.content)
	case !g.inverted && p.Repeaters.K != Null && among(g.name, p.Repeaters):
		original, _, _ := strings.Cut(g.name, "__")
		subs := int64(0)
		if count, ok := p.Posted.Get(g.name + "_count"); ok && count.K != Null {
			subs = min(p.MaxRepeaters(), max(0, intval(count)))
		}
		var b strings.Builder
		for i := int64(1); i <= subs; i++ {
			n := strconv.FormatInt(i, 10)
			b.WriteString(suffixTags(indexTags(g.content, original, n), n))
		}
		return p.Parse(b.String())
	}
	return whole
}

// intval is intval() of a posted value.
func intval(v Value) int64 {
	if v.K == Arr {
		if v.A.Len() > 0 {
			return 1
		}
		return 0
	}
	return Intval(v)
}

// indexTags is preg_replace( "/\[{$name}\:index[^\]]*?\]/", $n, $s ), the
// name's `.` matching any character but a line feed, as in the original.
func indexTags(s, name, n string) string {
	var b strings.Builder
	from := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '[' || i+1+len(name) > len(s) {
			continue
		}
		j := i + 1
		for k := 0; k < len(name); k++ {
			if name[k] == '.' && s[j+k] == '\n' || name[k] != '.' && s[j+k] != name[k] {
				j = -1
				break
			}
		}
		if j < 0 || !strings.HasPrefix(s[j+len(name):], ":index") {
			continue
		}
		close := strings.IndexByte(s[j+len(name)+6:], ']')
		if close < 0 {
			continue
		}
		b.WriteString(s[from:i] + n)
		from = j + len(name) + 6 + close + 1
		i = from - 1
	}
	b.WriteString(s[from:])
	return b.String()
}

// suffixTags is preg_replace( "/\[([^\s^\]]*?)([\s\]]+)([^\]]*?)/",
// "[$1__{$n}$2", $s ): each tag's name numbered.
func suffixTags(s, n string) string {
	var b strings.Builder
	from := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '[' {
			continue
		}
		j := i + 1
		for j < len(s) && !isSpace(s[j]) && s[j] != '^' && s[j] != ']' {
			j++
		}
		k := j
		for k < len(s) && (isSpace(s[k]) || s[k] == ']') {
			k++
		}
		if k == j {
			continue
		}
		b.WriteString(s[from:i] + "[" + s[i+1:j] + "__" + n + s[j:k])
		from, i = k, k-1
	}
	b.WriteString(s[from:])
	return b.String()
}

// mailText is a mail's value as preg_replace() takes it: a string, or an
// array of strings.
func (p MailParser) mailText(v Value) Value {
	text := func(s string) Value {
		for changed := true; changed; {
			s, changed = joinGaps(s)
		}
		return Str(p.Parse(s))
	}
	if v.K != Arr {
		return text(v.String())
	}
	out := NewArray()
	for i := 0; i < v.A.Len(); i++ {
		k, x := v.A.At(i)
		out.SetKey(k, text(x.String()))
	}
	return ArrV(out)
}

// StripMails is hide_hidden_mail_fields() over a form's properties: each
// value of mail, mail_2 and messages through the whitespace rule and
// the parser.
func (p MailParser) StripMails(props *Array) {
	for _, key := range []string{"mail", "mail_2", "messages"} {
		mail, ok := props.Get(key)
		if !ok || mail.K != Arr {
			continue
		}
		out := NewArray()
		for i := 0; i < mail.A.Len(); i++ {
			k, v := mail.A.At(i)
			out.SetKey(k, p.mailText(v))
		}
		props.Set(key, ArrV(out))
	}
}
