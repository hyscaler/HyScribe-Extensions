// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// maxSanitizeDepth is HT_CTC_Sanitizer::MAX_RECURSION_DEPTH.
const maxSanitizeDepth = 12

// isArray is is_array(): a PHP array, not an object.
func isArray(v Value) bool { return v.K == Arr && !v.A.Object }

// isScalar is is_scalar().
func isScalar(v Value) bool { return v.K == Bool || v.K == Int || v.K == Float || v.K == String }

// reject is HT_CTC_Sanitizer::reject().
func reject(refs *Array, path []string, reason string) {
	keys := NewArray()
	for _, k := range path {
		keys.Append(Str(k))
	}
	r := NewArray()
	r.Set("path", ArrV(keys))
	r.Set("reason", Str(reason))
	refs.Append(ArrV(r))
}

// with is array_merge( $path, array( $key ) ), leaving path as it was.
func with(path []string, key string) []string {
	return append(path[:len(path):len(path)], key)
}

// SanitizePatch is HT_CTC_Sanitizer::sanitize_patch() over the settings
// groups: each group's patch cleaned by its schema, and what was refused,
// by group.
func (p *Plugin) SanitizePatch(patch Value) (sanitized, rejected *Array) {
	sanitized, rejected = NewArray(), NewArray()
	if !isArray(patch) {
		return sanitized, rejected
	}
	for i := 0; i < patch.A.Len(); i++ {
		k, value := patch.A.At(i)
		group := k.String()
		refs := NewArray()
		n := schema(group)
		switch {
		case n == nil:
			reject(refs, nil, "unknown")
		case !isArray(value):
			reject(refs, nil, "type")
		default:
			sanitized.Set(group, ArrV(p.sanitizeObject(value.A, n, nil, 0, refs)))
		}
		if refs.Len() > 0 {
			rejected.Set(group, ArrV(refs))
		}
	}
	return sanitized, rejected
}

// sanitizeNode is HT_CTC_Sanitizer::sanitize_node(); ok is $kept.
func (p *Plugin) sanitizeNode(value Value, n *node, key string, path []string, depth int, refs *Array) (Value, bool) {
	if n.kind == "string" {
		if !isScalar(value) {
			reject(refs, path, "type")
			return Value{}, false
		}
		clean := p.sanitizeLeaf(value, n.sanitize, key)
		if !n.allows(clean) {
			reject(refs, path, "enum")
			return Value{}, false
		}
		return Str(clean), true
	}
	if !isArray(value) {
		reject(refs, path, "type")
		return Value{}, false
	}
	if depth > maxSanitizeDepth {
		reject(refs, path, "depth")
		return Value{}, false
	}
	var clean *Array
	if n.kind == "object" {
		clean = p.sanitizeObject(value.A, n, path, depth, refs)
	} else {
		clean = p.sanitizeList(value.A, n, key, path, depth, refs)
	}
	if clean.Len() == 0 && value.A.Len() > 0 {
		return Value{}, false
	}
	return ArrV(clean), true
}

func (p *Plugin) sanitizeObject(value *Array, n *node, path []string, depth int, refs *Array) *Array {
	out := NewArray()
	for i := 0; i < value.Len(); i++ {
		k, v := value.At(i)
		key := k.String()
		at := with(path, key)
		child := n.child(key)
		if child == nil {
			reject(refs, at, "unknown")
			continue
		}
		if v.K == Null {
			out.Set(key, Value{})
			continue
		}
		if clean, kept := p.sanitizeNode(v, child, key, at, depth+1, refs); kept {
			out.Set(key, clean)
		}
	}
	return out
}

func (p *Plugin) sanitizeList(value *Array, n *node, key string, path []string, depth int, refs *Array) *Array {
	out := NewArray()
	for i := 0; i < value.Len(); i++ {
		k, item := value.At(i)
		at := with(path, k.String())
		child := n.child(k.String())
		if child == nil {
			reject(refs, at, "unknown")
			continue
		}
		if item.K == Null {
			reject(refs, at, "type")
			continue
		}
		if clean, kept := p.sanitizeNode(item, child, key, at, depth+1, refs); kept {
			out.SetKey(k, clean)
		}
	}
	return out
}

// sanitizeLeaf is HT_CTC_Sanitizer::sanitize_leaf(): a scalar through the
// schema's callback, sanitize_text_field() for none or an unknown one.
func (p *Plugin) sanitizeLeaf(value Value, sanitize, key string) string {
	s := value.String()
	switch sanitize {
	case sanTextarea:
		return p.textarea(s)
	case sanEmojiText:
		return p.textField(s)
	case sanEmojiArea:
		return p.textarea(s)
	case sanEditor:
		if s == "" {
			return ""
		}
		return p.textarea(Htmlentities(p.text("wp_kses_post", Decode(s, false))))
	case sanCSS:
		if value.Truthy() {
			s = p.text("wp_kses_post", s)
		}
		return p.textarea(s)
	case sanURL:
		if value.K != String {
			return ""
		}
		return p.escURLRaw(s)
	case sanNumber:
		return WaNumber(p.textField(s))
	case sanSuffix:
		return p.cssSuffix(s, key)
	}
	return p.textField(s)
}

// The emoji callbacks are HT_CTC_Sanitizer::encode_emoji() first, which
// changes nothing where DB_CHARSET is utf8mb4, as HyScribe's tables are.

func (p *Plugin) textField(s string) string { return p.text("sanitize_text_field", s) }

// textarea is sanitize_textarea_field(), which the host does not serve:
// _sanitize_text_fields( $str, true ) and its filter.
func (p *Plugin) textarea(s string) string {
	out := s
	if !utf8.ValidString(out) {
		out = ""
	}
	if strings.Contains(out, "<") {
		out = strings.ReplaceAll(StripAllTags(preKsesLessThan(out)), "<\n", "&lt;\n")
	}
	out = Trim(out)
	found := false
	for {
		m := percentOctet.FindString(out)
		if m == "" {
			break
		}
		out, found = strings.ReplaceAll(out, m, ""), true
	}
	if found {
		out = Trim(runOfSpaces.ReplaceAllString(out, " "))
	}
	return p.H.Filter("sanitize_textarea_field", Str(out), Str(s)).String()
}

var (
	percentOctet = regexp.MustCompile(`(?i)%[a-f0-9]{2}`)
	runOfSpaces  = regexp.MustCompile(` +`)
	lessThan     = regexp.MustCompile(`<[^>]*?(?:<|>|$)`)
)

// preKsesLessThan is wp_pre_kses_less_than(): a "<" that opens no tag
// escaped. PHP's pattern ends at a lookahead "<", left in place.
func preKsesLessThan(s string) string {
	var b strings.Builder
	for {
		loc := lessThan.FindStringIndex(s)
		if loc == nil {
			b.WriteString(s)
			return b.String()
		}
		end := loc[1]
		if end > loc[0]+1 && s[end-1] == '<' {
			end--
		}
		m := s[loc[0]:end]
		b.WriteString(s[:loc[0]])
		if strings.Contains(m, ">") {
			b.WriteString(m)
		} else {
			b.WriteString(EscHTML(m))
		}
		s = s[end:]
	}
}

var (
	cssSuffix      = regexp.MustCompile(`^(-?[0-9]+(?:\.[0-9]+)?)([a-zA-Z%]+)$`)
	cssUnits       = []string{"px", "em", "rem", "%", "vh", "vw"}
	cssSuffixUnset = map[string]string{
		"s5_img_height": "70px", "s5_img_width": "70px", "s5_content_height": "70px",
		"s5_content_width": "270px", "s7_icon_size": "24px", "s7_border_size": "12px",
		"s7_border_radius": "4px", "side_1_value": "0px", "side_2_value": "0px",
		"mobile_side_1_value": "0px", "mobile_side_2_value": "0px",
	}
)

// cssSuffix is ctc_sanitize_normalize_css_suffix(): a CSS length with a
// unit, px where it has none or one not allowed.
func (p *Plugin) cssSuffix(s, key string) string {
	s = strings.ReplaceAll(p.textField(s), " ", "")
	if s == "" {
		return cssSuffixUnset[key]
	}
	if IsNumeric(s) {
		return s + "px"
	}
	m := cssSuffix.FindStringSubmatch(Trim(s))
	if m == nil {
		return "0px"
	}
	unit := strings.ToLower(m[2])
	for _, u := range cssUnits {
		if u == unit {
			return m[1] + unit
		}
	}
	return m[1] + "px"
}

// IsNumeric is PHP 8's is_numeric() of a string.
func IsNumeric(s string) bool {
	const space = " \t\n\r\v\f"
	s = strings.Trim(s, space)
	if s != "" && (s[0] == '+' || s[0] == '-') {
		s = s[1:]
	}
	digits := 0
	i := 0
	for ; i < len(s) && isDigit(s[i]); i++ {
		digits++
	}
	if i < len(s) && s[i] == '.' {
		for i++; i < len(s) && isDigit(s[i]); i++ {
			digits++
		}
	}
	if digits == 0 {
		return false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		start := i
		for i < len(s) && isDigit(s[i]) {
			i++
		}
		if i == start {
			return false
		}
	}
	return i == len(s)
}

// SanitizeKey is sanitize_key(): ASCII lower case letters, digits, `_` and
// `-` only, then its filter.
func (p *Plugin) SanitizeKey(key Value) string {
	clean := ""
	if isScalar(key) {
		var b strings.Builder
		for _, c := range []byte(key.String()) {
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			if c >= 'a' && c <= 'z' || isDigit(c) || c == '_' || c == '-' {
				b.WriteByte(c)
			}
		}
		clean = b.String()
	}
	return p.H.Filter("sanitize_key", Str(clean), key).String()
}

// entityOf are the characters htmlentities() writes as named entities in
// HTML 4.01, from the table html_entity_decode() reads.
var entityOf = func() map[string]string {
	m := map[string]string{"'": "&#039;"}
	for name, char := range html401 {
		if name[0] != '#' {
			m[char] = "&" + name + ";"
		}
	}
	return m
}()

// Htmlentities is htmlentities( $s ) with PHP 8's default flags,
// ENT_QUOTES | ENT_SUBSTITUTE | ENT_HTML401, over UTF-8.
func Htmlentities(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		n, ok := utf8Next(s, i)
		char := s[i : i+n]
		i += n
		switch e, named := entityOf[char]; {
		case !ok:
			b.WriteString("\uFFFD")
		case named:
			b.WriteString(e)
		default:
			b.WriteString(char)
		}
	}
	return b.String()
}

func utf8Trail(c byte) bool { return c >= 0x80 && c <= 0xBF }
func utf8Lead(c byte) bool  { return c < 0x80 || c >= 0xC2 && c <= 0xF4 }

// utf8Next is php_next_utf8_char(): the length of the character at i,
// or of the bytes one error takes, with ok false for an error.
func utf8Next(s string, i int) (int, bool) {
	c := s[i]
	avail := len(s) - i
	// bad is how many bytes a broken sequence of want bytes takes.
	bad := func(want int) int {
		for k := 1; k < want; k++ {
			if avail <= k || utf8Lead(s[i+k]) {
				return k
			}
		}
		return want
	}
	trails := func(want int) bool {
		if avail < want {
			return false
		}
		for k := 1; k < want; k++ {
			if !utf8Trail(s[i+k]) {
				return false
			}
		}
		return true
	}
	switch {
	case c < 0x80:
		return 1, true
	case c < 0xC2:
		return 1, false
	case c < 0xE0:
		if !trails(2) {
			return bad(2), false
		}
		return 2, true
	case c < 0xF0:
		if !trails(3) {
			return bad(3), false
		}
		r := rune(c&0x0F)<<12 | rune(s[i+1]&0x3F)<<6 | rune(s[i+2]&0x3F)
		if r < 0x800 || r >= 0xD800 && r <= 0xDFFF {
			return 3, false
		}
		return 3, true
	case c < 0xF5:
		if !trails(4) {
			return bad(4), false
		}
		r := rune(c&0x07)<<18 | rune(s[i+1]&0x3F)<<12 | rune(s[i+2]&0x3F)<<6 | rune(s[i+3]&0x3F)
		if r < 0x10000 || r > 0x10FFFF {
			return 4, false
		}
		return 4, true
	}
	return 1, false
}
