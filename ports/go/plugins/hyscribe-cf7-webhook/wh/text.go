// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// phpTrim is the characters PHP's trim() takes off.
const phpTrim = " \t\n\r\x00\x0b"

// Slash is addslashes(), what WordPress gives $_POST: a backslash before
// each quote, double quote, backslash and NUL, which becomes `\0`.
func Slash(s string) string {
	if !strings.ContainsAny(s, "'\"\\\x00") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case 0:
			b.WriteString(`\0`)
		case '\'', '"', '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// Unslash is stripslashes(): each backslash dropped and the character
// after it kept, `\0` a NUL.
func Unslash(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			b.WriteByte(s[i])
			continue
		}
		if i++; i < len(s) {
			if s[i] == '0' {
				b.WriteByte(0)
			} else {
				b.WriteByte(s[i])
			}
		}
	}
	return b.String()
}

var placeholderRE = regexp.MustCompile(`\[[^\[\]]+\]`)

// Placeholders is ctz_get_string_placeholders(): the names between square
// brackets, each once, in order.
func Placeholders(s string) []string {
	var names []string
	seen := map[string]bool{}
	for _, m := range placeholderRE.FindAllString(s, -1) {
		name := m[1 : len(m)-1]
		if key := KeyOf(name).String(); !seen[key] {
			seen[key] = true
			names = append(names, name)
		}
	}
	return names
}

var specialRE = regexp.MustCompile(`\[[^\]]*]`)

// SpecialTag is a line of the Special Mail Tags setting: the tag and the
// key its value is sent under.
type SpecialTag struct{ Key, Tag string }

// SpecialTags is get_special_mail_tags_from_string(): a later tag of the
// same key takes its place.
func SpecialTags(s string) []SpecialTag {
	var tags []SpecialTag
	for _, m := range specialRE.FindAllString(s, -1) {
		words := strings.Split(m[1:len(m)-1], " ")
		if !Str(words[0]).Truthy() {
			continue
		}
		tag, key := words[0], words[0]
		if len(words) > 1 && Str(words[1]).Truthy() {
			key = words[1]
		}
		replaced := false
		for i := range tags {
			if KeyOf(tags[i].Key) == KeyOf(key) {
				tags[i].Tag, replaced = tag, true
			}
		}
		if !replaced {
			tags = append(tags, SpecialTag{Key: key, Tag: tag})
		}
	}
	return tags
}

// URLEncode is PHP's urlencode().
func URLEncode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.':
			b.WriteByte(c)
		case c == ' ':
			b.WriteByte('+')
		default:
			b.WriteByte('%')
			b.WriteByte("0123456789ABCDEF"[c>>4])
			b.WriteByte("0123456789ABCDEF"[c&15])
		}
	}
	return b.String()
}

// BuildQuery is http_build_query() with "&" between the pairs.
func BuildQuery(data *Array) string {
	var pairs []string
	buildQuery(&pairs, data, "")
	return strings.Join(pairs, "&")
}

func buildQuery(pairs *[]string, a *Array, prefix string) {
	for i := 0; i < a.Len(); i++ {
		k, v := a.At(i)
		name := URLEncode(k.String())
		if prefix != "" {
			name = prefix + "%5B" + name + "%5D"
		}
		switch v.K {
		case Null:
		case Arr:
			buildQuery(pairs, v.A, name)
		case Bool:
			*pairs = append(*pairs, name+"="+map[bool]string{true: "1", false: "0"}[v.B])
		default:
			*pairs = append(*pairs, name+"="+URLEncode(v.String()))
		}
	}
}

// FormatGet is Requests' Curl::format_get( $url, $data ): the query built
// from the data after the URL's own.
func FormatGet(url string, data *Array) string {
	if data.Len() == 0 {
		return url
	}
	query := url
	if hash := strings.IndexByte(query, '#'); hash >= 0 {
		query = query[:hash]
	}
	if q := strings.IndexByte(query, '?'); q >= 0 {
		query = query[q+1:]
	} else {
		query = ""
	}
	if !Str(query).Truthy() {
		return url + "?" + strings.Trim("&"+BuildQuery(data), "&")
	}
	return strings.ReplaceAll(url, query, strings.Trim(query+"&"+BuildQuery(data), "&"))
}

// Strtr is strtr( $s, $pairs ): the longest key at each place replaced,
// in one pass.
func Strtr(s string, pairs map[string]string) string {
	longest := 0
	for k := range pairs {
		longest = max(longest, len(k))
	}
	if longest == 0 {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		hit := false
		for n := min(longest, len(s)-i); n > 0; n-- {
			if to, ok := pairs[s[i:i+n]]; ok {
				b.WriteString(to)
				i += n
				hit = true
				break
			}
		}
		if !hit {
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String()
}

var entityFormsRE = []struct {
	re *regexp.Regexp
	to string
}{
	{regexp.MustCompile(`&#0*60;`), "&#060;"}, {regexp.MustCompile(`&#0*62;`), "&#062;"},
	{regexp.MustCompile(`&#0*38;`), "&#038;"}, {regexp.MustCompile(`(?i)&#x0*26;`), "&#x26;"},
	{regexp.MustCompile(`&#0*39;`), "&#039;"}, {regexp.MustCompile(`(?i)&#x0*27;`), "&#x27;"},
	{regexp.MustCompile(`&#0*34;`), "&#034;"}, {regexp.MustCompile(`(?i)&#x0*22;`), "&#x22;"},
}

var specialChars = map[string]string{
	"&lt;": "<", "&#060;": "<", "&gt;": ">", "&#062;": ">", "&amp;": "&", "&#038;": "&", "&#x26;": "&",
	"&#039;": "'", "&#x27;": "'", "&quot;": `"`, "&#034;": `"`, "&#x22;": `"`,
}

// SpecialcharsDecode is wp_specialchars_decode( $s, ENT_QUOTES ).
func SpecialcharsDecode(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	for _, f := range entityFormsRE {
		s = f.re.ReplaceAllString(s, f.to)
	}
	return Strtr(s, specialChars)
}

// SanitizeTextarea is sanitize_textarea_field() of a text, strip the
// host's wp_strip_all_tags().
func SanitizeTextarea(s string, strip func(string) string) string {
	if !utf8.ValidString(s) {
		return ""
	}
	if strings.Contains(s, "<") {
		s = preKsesLessThan(s)
		s = strip(s)
		s = strings.ReplaceAll(s, "<\n", "&lt;\n")
	}
	s = strings.Trim(s, phpTrim)
	found := false
	for {
		at := percentAt(s)
		if at < 0 {
			break
		}
		s = strings.ReplaceAll(s, s[at:at+3], "")
		found = true
	}
	if found {
		s = strings.Trim(collapseSpaces(s), phpTrim)
	}
	return s
}

// preKsesLessThan is wp_pre_kses_less_than(): a `<` no `>` closes before
// the next `<` escaped.
func preKsesLessThan(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '<' {
			b.WriteByte(s[i])
			i++
			continue
		}
		end := i + 1
		for end < len(s) && s[end] != '>' && s[end] != '<' && !(s[end] == '\n' && end == len(s)-1) {
			end++
		}
		if end < len(s) && s[end] == '>' {
			b.WriteString(s[i : end+1])
			i = end + 1
			continue
		}
		b.WriteString(EscHTML(s[i:end]))
		i = end
	}
	return b.String()
}

func percentAt(s string) int {
	hex := func(c byte) bool { return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }
	for i := 0; i+2 < len(s); i++ {
		if s[i] == '%' && hex(s[i+1]) && hex(s[i+2]) {
			return i
		}
	}
	return -1
}

func collapseSpaces(s string) string {
	for strings.Contains(s, "  ") {
		s = strings.ReplaceAll(s, "  ", " ")
	}
	return s
}

// ampToken stands for each `&` of a URL while the host's esc_url(), which
// escapes for display, cleans it: esc_url_raw() leaves entities as they are.
const ampToken = "~38~38~"

// EscURLRaw is esc_url_raw() through the host's esc_url(), which encodes
// `&` and `'`: each `&` crosses as a token the URL does not hold.
func EscURLRaw(url string, escURL func(string) string) string {
	if !strings.Contains(url, "&") {
		return strings.ReplaceAll(escURL(url), "&#039;", "'")
	}
	token := ampToken
	for strings.Contains(url, token) {
		token += "38~"
	}
	cleaned := escURL(strings.ReplaceAll(url, "&", token))
	return strings.ReplaceAll(strings.ReplaceAll(cleaned, "&#039;", "'"), token, "&")
}

// StatusDesc is get_status_header_desc( $code ).
func StatusDesc(code int64) string {
	return statusDescs[code]
}

var statusDescs = map[int64]string{
	100: "Continue", 101: "Switching Protocols", 102: "Processing", 103: "Early Hints",
	200: "OK", 201: "Created", 202: "Accepted", 203: "Non-Authoritative Information", 204: "No Content",
	205: "Reset Content", 206: "Partial Content", 207: "Multi-Status", 226: "IM Used",
	300: "Multiple Choices", 301: "Moved Permanently", 302: "Found", 303: "See Other", 304: "Not Modified",
	305: "Use Proxy", 306: "Reserved", 307: "Temporary Redirect", 308: "Permanent Redirect",
	400: "Bad Request", 401: "Unauthorized", 402: "Payment Required", 403: "Forbidden", 404: "Not Found",
	405: "Method Not Allowed", 406: "Not Acceptable", 407: "Proxy Authentication Required",
	408: "Request Timeout", 409: "Conflict", 410: "Gone", 411: "Length Required", 412: "Precondition Failed",
	413: "Request Entity Too Large", 414: "Request-URI Too Long", 415: "Unsupported Media Type",
	416: "Requested Range Not Satisfiable", 417: "Expectation Failed", 418: "I'm a teapot",
	421: "Misdirected Request", 422: "Unprocessable Entity", 423: "Locked", 424: "Failed Dependency",
	425: "Too Early", 426: "Upgrade Required", 428: "Precondition Required", 429: "Too Many Requests",
	431: "Request Header Fields Too Large", 451: "Unavailable For Legal Reasons",
	500: "Internal Server Error", 501: "Not Implemented", 502: "Bad Gateway", 503: "Service Unavailable",
	504: "Gateway Timeout", 505: "HTTP Version Not Supported", 506: "Variant Also Negotiates",
	507: "Insufficient Storage", 510: "Not Extended", 511: "Network Authentication Required",
}

var ipv4RE = regexp.MustCompile(`^(([1-9]?\d|1\d\d|25[0-5]|2[0-4]\d)\.){3}([1-9]?\d|1\d\d|25[0-5]|2[0-4]\d)$`)

// ValidURL is wp_http_validate_url() without a lookup (scheme, host, user,
// IPv4 and port checks); the host checks the names it resolves.
func ValidURL(url, home string) bool {
	scheme, rest, ok := strings.Cut(url, "://")
	if !ok || !strings.EqualFold(scheme, "http") && !strings.EqualFold(scheme, "https") {
		return false
	}
	authority := rest
	if end := strings.IndexAny(rest, "/?#"); end >= 0 {
		authority = rest[:end]
	}
	if strings.Contains(authority, "@") {
		return false
	}
	host, port := splitPort(authority)
	if host == "" || port < 0 || strings.ContainsAny(host, ":#?[]") {
		return false
	}
	homeHost, homePort := "", int64(0)
	if _, homeRest, ok := strings.Cut(home, "://"); ok {
		if end := strings.IndexAny(homeRest, "/?#"); end >= 0 {
			homeRest = homeRest[:end]
		}
		homeHost, homePort = splitPort(homeRest)
	}
	same := homeHost != "" && strings.EqualFold(homeHost, host)
	if trimmed := strings.Trim(host, "."); !same && ipv4RE.MatchString(trimmed) && !publicIPv4(trimmed) {
		return false
	}
	return port == 0 || port == 80 || port == 443 || port == 8080 || same && port == homePort
}

// splitPort is a URL authority's host and port: 0 for none, -1 for one
// parse_url() refuses.
func splitPort(authority string) (string, int64) {
	colon := strings.LastIndexByte(authority, ':')
	if colon < 0 || strings.Contains(authority[colon:], "]") {
		return authority, 0
	}
	digits := authority[colon+1:]
	if digits == "" {
		return authority[:colon], 0
	}
	n, err := strconv.ParseInt(digits, 10, 64)
	if err != nil || n > 65535 {
		return authority[:colon], -1
	}
	return authority[:colon], n
}

// publicIPv4 is whether WordPress 7.2's wp_http_validate_url() lets an
// address through.
func publicIPv4(ip string) bool {
	var p [4]int
	for i, part := range strings.Split(ip, ".") {
		p[i], _ = strconv.Atoi(part)
	}
	switch {
	case p[0] == 0, p[0] == 10, p[0] == 127, p[0] >= 224:
		return false
	case p[0] == 172 && p[1] >= 16 && p[1] <= 31, p[0] == 192 && p[1] == 168, p[0] == 169 && p[1] == 254:
		return false
	case p[0] == 100 && p[1] >= 64 && p[1] <= 127, p[0] == 198 && (p[1] == 18 || p[1] == 19):
		return false
	case p[0] == 192 && p[1] == 0 && (p[2] == 0 || p[2] == 2), p[0] == 192 && p[1] == 88 && p[2] == 99:
		return false
	case p[0] == 198 && p[1] == 51 && p[2] == 100, p[0] == 203 && p[1] == 0 && p[2] == 113:
		return false
	}
	return true
}

// ControlsToSpace is preg_replace( '/[\x00-\x1F\x7F]+/', ' ', $s ).
func ControlsToSpace(s string) string {
	var b strings.Builder
	run := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		control := c < 0x20 || c == 0x7f
		if !control {
			b.WriteByte(c)
		} else if !run {
			b.WriteByte(' ')
		}
		run = control
	}
	return b.String()
}

// Canonical is wpcf7_canonicalize( $s, 'strto=as-is' ); false for an entity
// or half width katakana, which the Contact Forms port does not convert.
func Canonical(s string) (string, bool) {
	if entityRE.MatchString(s) {
		return "", false
	}
	var b strings.Builder
	run := false
	for _, r := range s {
		if r >= 0xff61 && r <= 0xff9f {
			return "", false
		}
		switch {
		case r >= 0xff01 && r <= 0xff5e:
			r -= 0xfee0
		case r == 0x3000:
			r = ' '
		}
		space := r == '\r' || r == '\n' || r == '\t' || r == ' '
		if space && run {
			continue
		}
		if space {
			r = ' '
		}
		run = space
		b.WriteRune(r)
	}
	return StripWS(b.String()), true
}

var entityRE = regexp.MustCompile(`&[#0-9A-Za-z]+;`)

// validUTF8 is wp_json_encode()'s cleanup of a text that is not UTF-8:
// mb_convert_encoding() makes each bad sequence a `?`.
func validUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return strings.ToValidUTF8(s, "?")
}

// numeric is a PHP 8 numeric string's value: whitespace around it, no hex.
func numeric(s string) (float64, bool) {
	t := strings.Trim(s, " \t\n\r\v\f")
	if t == "" || strings.ContainsAny(t, "xXnN_") {
		return 0, false
	}
	f, err := strconv.ParseFloat(t, 64)
	return f, err == nil
}
