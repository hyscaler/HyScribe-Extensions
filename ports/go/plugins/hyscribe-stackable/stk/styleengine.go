// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"regexp"
	"strings"
)

// Rule is one rule given to wp_style_engine_get_stylesheet_from_css_rules():
// a selector, an optional rules group and declarations in order.
type Rule struct {
	Group, Selector string
	Props           []string
	Values          []Value
}

// Decl adds a declaration, a later one of the same property replacing it
// in its place, as the engine's array does.
func (r *Rule) Decl(prop string, v Value) {
	for i, p := range r.Props {
		if p == prop {
			r.Values[i] = v
			return
		}
	}
	r.Props = append(r.Props, prop)
	r.Values = append(r.Values, v)
}

// Stylesheet is wp_style_engine_get_stylesheet_from_css_rules() without
// prettifying: rules of one selector and group merged, each declaration
// sanitized as WP_Style_Engine_CSS_Declarations does it.
func Stylesheet(rules []Rule) string {
	type merged struct {
		key   string
		props []string
		vals  []string
		group string
		sel   string
	}
	var order []*merged
	byKey := map[string]*merged{}
	for _, r := range rules {
		sel := phpTrim(r.Selector)
		if sel == "" || len(r.Props) == 0 {
			continue
		}
		group := phpTrim(r.Group)
		key := sel
		if group != "" {
			key = group + " " + sel
		}
		m, ok := byKey[key]
		if !ok {
			m = &merged{key: key, group: group, sel: sel}
			byKey[key] = m
			order = append(order, m)
		}
		for i, prop := range r.Props {
			prop = sanitizeKey(prop)
			v := r.Values[i]
			if prop == "" || v.K != String {
				continue
			}
			val := phpTrim(v.S)
			if val == "" {
				continue
			}
			replaced := false
			for j, p := range m.props {
				if p == prop {
					m.vals[j], replaced = val, true
				}
			}
			if !replaced {
				m.props = append(m.props, prop)
				m.vals = append(m.vals, val)
			}
		}
	}
	var css strings.Builder
	for _, m := range order {
		var decls strings.Builder
		for i, prop := range m.props {
			value := StripAllTags(m.vals[i], true)
			if value == "" {
				continue
			}
			if d := SafeCSS(prop + ":" + value); d != "" {
				decls.WriteString(d + ";")
			}
		}
		body := strings.TrimRight(decls.String(), " \t\n\r\x00\x0b")
		if body == "" {
			continue
		}
		if m.group != "" {
			css.WriteString(m.group + "{" + m.sel + "{" + body + "}}")
		} else {
			css.WriteString(m.sel + "{" + body + "}")
		}
	}
	return css.String()
}

// sanitizeKey is sanitize_key().
func sanitizeKey(s string) string {
	var b strings.Builder
	for _, c := range []byte(strings.ToLower(s)) {
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func isWordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}

var cssFunctions = []string{
	"var", "calc", "min", "max", "minmax", "clamp", "repeat",
	"matrix", "matrix3d", "perspective",
	"rotate", "rotate3d", "rotateX", "rotateY", "rotateZ",
	"scale", "scale3d", "scaleX", "scaleY", "scaleZ",
	"skew", "skewX", "skewY",
	"translate", "translate3d", "translateX", "translateY", "translateZ",
	"circle", "ellipse", "inset", "path", "polygon", "rect", "shape", "xywh",
}

// balanced is where the parenthesized group starting at s[i] == '(' ends,
// or -1 when it does not close.
func balanced(s string, i int) int {
	depth := 0
	for j := i; j < len(s); j++ {
		switch s[j] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return j + 1
			}
		}
	}
	return -1
}

// stripFunctions is preg_replace( '/\b(?:names)(\((?:[^()]|(?1))*\))/', ” ).
func stripFunctions(s string, names []string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if isWordByte(s[i]) && (i == 0 || !isWordByte(s[i-1])) {
			end := -1
			for _, name := range names {
				if strings.HasPrefix(s[i:], name) && i+len(name) < len(s) && s[i+len(name)] == '(' {
					if e := balanced(s, i+len(name)); e > 0 {
						end = e
						break
					}
				}
			}
			if end > 0 {
				i = end - 1
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func customProperty(s string) bool {
	if len(s) < 3 || !strings.HasPrefix(s, "--") {
		return false
	}
	for _, c := range []byte(s[2:]) {
		if !(isWordByte(c) || c == '-') {
			return false
		}
	}
	return true
}

var gradient = regexp.MustCompile(`(?:repeating-)?(?:linear|radial|conic)-gradient\((?:[^()]|\([^()]*\))*\)`)

// SafeCSS is safecss_filter_attr() of the declarations this port writes,
// custom properties, with Stackable's filter that allows color-mix().
// Declarations of other properties are left out.
func SafeCSS(css string) string {
	css = strings.ReplaceAll(css, "\x00", "")
	css = strings.NewReplacer("\n", "", "\r", "", "\t", "").Replace(css)
	var out []string
	for _, item := range strings.Split(phpTrim(css), ";") {
		if item == "" {
			continue
		}
		test := item
		found := !strings.Contains(item, ":")
		if !found {
			parts := strings.SplitN(item, ":", 2)
			if !customProperty(phpTrim(parts[0])) {
				continue
			}
			found = true
			value := phpTrim(parts[1])
			if strings.HasPrefix(value, "url(") && !urlsAllowed(parts[1], &test) {
				continue
			}
			if strings.Contains(value, "-gradient(") {
				test = gradient.ReplaceAllString(test, "")
			}
		}
		test = stripFunctions(test, cssFunctions)
		test = stripFunctions(test, []string{"color-mix"})
		if strings.ContainsAny(test, `\(&=}`) || strings.Contains(test, "/*") {
			continue
		}
		out = append(out, item)
	}
	return strings.Join(out, ";")
}

// urlsAllowed checks each url(...) of a value as safecss_filter_attr()
// does, taking the allowed ones out of the test string.
func urlsAllowed(value string, test *string) bool {
	for at := 0; ; {
		i := strings.Index(value[at:], "url(")
		if i < 0 {
			return true
		}
		start := at + i
		end := strings.IndexByte(value[start+4:], ')')
		if end <= 0 {
			return true
		}
		match := value[start : start+4+end+1]
		inner := phpTrim(match[4 : len(match)-1])
		if len(inner) >= 2 && (inner[0] == '"' || inner[0] == '\'') && inner[len(inner)-1] == inner[0] {
			inner = inner[1 : len(inner)-1]
		}
		url := phpTrim(inner)
		if url == "" || !protocolAllowed(url) {
			return false
		}
		*test = strings.ReplaceAll(*test, match, "")
		at = start + len(match)
	}
}

var allowedProtocols = []string{"http", "https", "ftp", "ftps", "mailto", "news", "irc", "irc6", "ircs", "gopher", "nntp", "feed", "telnet", "mms", "rtsp", "sms", "svn", "tel", "fax", "xmpp", "webcal", "urn"}

func protocolAllowed(url string) bool {
	colon := strings.IndexByte(url, ':')
	if colon < 0 || strings.ContainsAny(url[:colon], "/?#") {
		return true
	}
	scheme := strings.ToLower(url[:colon])
	for _, p := range allowedProtocols {
		if p == scheme {
			return true
		}
	}
	return false
}

// StripAllTags is wp_strip_all_tags(): script and style elements and every
// tag taken out, with removeBreaks runs of whitespace made one space, trimmed.
func StripAllTags(s string, removeBreaks bool) string {
	s = stripScriptStyle(s)
	s = StripTags(s, nil)
	if removeBreaks {
		s = collapseSpace(s)
	}
	return phpTrim(s)
}

func collapseSpace(s string) string {
	var b strings.Builder
	space := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\r' || c == '\n' || c == '\t' || c == ' ' {
			if !space {
				b.WriteByte(' ')
			}
			space = true
			continue
		}
		space = false
		b.WriteByte(c)
	}
	return b.String()
}

// stripScriptStyle is preg_replace( '@<(script|style)[^>]*?>.*?</\1>@si', ” ).
func stripScriptStyle(s string) string {
	lower := strings.ToLower(s)
	var b strings.Builder
	at := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '<' {
			continue
		}
		for _, tag := range []string{"script", "style"} {
			if !strings.HasPrefix(lower[i+1:], tag) {
				continue
			}
			gt := strings.IndexByte(s[i+1+len(tag):], '>')
			if gt < 0 {
				continue
			}
			closing := strings.Index(lower[i+1+len(tag)+gt+1:], "</"+tag+">")
			if closing < 0 {
				continue
			}
			end := i + 1 + len(tag) + gt + 1 + closing + len(tag) + 3
			b.WriteString(s[at:i])
			at = end
			i = end - 1
			break
		}
	}
	b.WriteString(s[at:])
	return b.String()
}
