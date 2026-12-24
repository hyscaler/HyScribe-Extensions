// SPDX-License-Identifier: AGPL-3.0-or-later

// Package redirect is the part of HyScribe Website Redirect that does not
// call the host: which requests are redirected, where to, and the markup
// and sanitizing of the settings screen. It imports nothing of the SDK, so
// `go test` runs it natively.
package redirect

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// RedirectBy is what `X-Redirect-By` names, as the PHP plugin sends it.
const RedirectBy = "Simple Website Redirect 1.3.2"

// excludedPaths are never redirected: the PHP plugin's, and HyScribe's own
// admin and login screens (what `is_admin()` and `wp-login.php` cover in PHP).
var excludedPaths = []string{
	"/admin",
	"/login",
	"/wp-admin",
	"/wp-json",
	"/wp-login.php",
	"/wp-cron.php",
	"/hs-admin",
	"/hs-login",
}

// excludedQueryParams stop a redirect whatever their value: the Customizer,
// Elementor, previews and REST requests.
var excludedQueryParams = []string{
	"customize_changeset_uuid",
	"elementor-preview",
	"preview_id",
	"rest_route",
}

// Settings are the plugin's options, each as text.
type Settings struct {
	Status       string
	URL          string
	Type         string
	ToRoot       string
	ExcludePaths string
	ExcludeQuery string
}

// Plan is where a request is sent and how.
type Plan struct {
	Destination string
	Status      int
	// OnSite is true when the destination is on the site's own host, which
	// gets a real 3xx; another host gets the instant redirect page.
	OnSite bool
}

// Decide answers whether the request for requestURI is redirected under s,
// on a site whose home URL is home.
func Decide(s Settings, requestURI, home string) (Plan, bool) {
	if !ValidateBoolean(s.Status) {
		return Plan{}, false
	}
	base := SanitizeDestination(s.URL)
	if base == "" {
		return Plan{}, false
	}
	uri, _, _ := strings.Cut(requestURI, "#")
	path, query, _ := strings.Cut(uri, "?")
	if IsExcludedPath(path, s.ExcludePaths) || IsExcludedQuery(query, s.ExcludeQuery) {
		return Plan{}, false
	}
	destination := BuildDestination(base, path, query, FilterBoolean(s.ToRoot))
	return Plan{
		Destination: destination,
		Status:      RedirectStatus(s.Type),
		OnSite:      SameHost(destination, home),
	}, true
}

// ValidateBoolean is `wp_validate_boolean()`: the string `false` is false,
// otherwise PHP's `(bool)` cast, where only "" and "0" are false.
func ValidateBoolean(raw string) bool {
	return !(raw == "" || raw == "0" || asciiEqualFold(raw, "false"))
}

// FilterBoolean is `filter_var( $v, FILTER_VALIDATE_BOOLEAN )`.
func FilterBoolean(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "on", "yes":
		return true
	}
	return false
}

// RedirectStatus is 302 when the option says so, 301 otherwise, as the PHP
// plugin reads it: `302 === absint( $type )`.
func RedirectStatus(raw string) int {
	n := phpInt(raw)
	if n == 302 || n == -302 {
		return 302
	}
	return 301
}

// phpInt is PHP 8's `(int)` of a string: leading white space, then the
// longest number at the start (a sign, digits, a fraction and an exponent),
// truncated toward zero; 0 when there is none.
func phpInt(s string) int64 {
	i := 0
	for i < len(s) && strings.IndexByte(" \t\n\r\v\f", s[i]) >= 0 {
		i++
	}
	start := i
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	whole := i > digits
	float := false
	if i < len(s) && s[i] == '.' {
		j := i + 1
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j > i+1 || whole {
			i, float = j, true
		}
	}
	if i == digits || (!whole && !float) {
		return 0
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		k := j
		for k < len(s) && s[k] >= '0' && s[k] <= '9' {
			k++
		}
		if k > j {
			i, float = k, true
		}
	}
	if !float {
		n, err := strconv.ParseInt(s[start:i], 10, 64)
		if err != nil {
			if s[start] == '-' {
				return math.MinInt64
			}
			return math.MaxInt64
		}
		return n
	}
	f, _ := strconv.ParseFloat(s[start:i], 64)
	if math.IsNaN(f) || math.IsInf(f, 0) || f >= 9.2e18 || f <= -9.2e18 {
		return 0
	}
	return int64(f)
}

// URL is the parts of an absolute URL this plugin reads.
type URL struct {
	Scheme string
	// Authority is the host and port, without credentials.
	Authority string
	// Host is the host without credentials or port.
	Host string
	Path string
}

// ParseURL reads `scheme://[user@]host[:port]/path?query#fragment`; ok is
// false without a scheme or a host.
func ParseURL(raw string) (URL, bool) {
	scheme, rest, found := strings.Cut(strings.TrimSpace(raw), "://")
	if !found || scheme == "" {
		return URL{}, false
	}
	for i := 0; i < len(scheme); i++ {
		b := scheme[i]
		if !isASCIIAlnum(b) && b != '+' && b != '-' && b != '.' {
			return URL{}, false
		}
	}
	authority := rest
	rest = ""
	if end := strings.IndexAny(authority, "/?#"); end >= 0 {
		authority, rest = authority[:end], authority[end:]
	}
	if at := strings.LastIndexByte(authority, '@'); at >= 0 {
		authority = authority[at+1:]
	}
	host := authority
	if strings.HasPrefix(authority, "[") {
		if end := strings.IndexByte(authority, ']'); end >= 0 {
			host = authority[:end+1]
		}
	} else if colon := strings.IndexByte(authority, ':'); colon >= 0 {
		host = authority[:colon]
	}
	if host == "" {
		return URL{}, false
	}
	path := rest
	if end := strings.IndexAny(path, "?#"); end >= 0 {
		path = path[:end]
	}
	return URL{Scheme: scheme, Authority: authority, Host: host, Path: path}, true
}

// SanitizeDestination is the configured destination as the PHP plugin stores
// it: scheme, host and path only (the port kept, which PHP drops, so a site
// on a port other than 80 or 443 can be named); empty when it is not an http
// or https URL with a host.
func SanitizeDestination(raw string) string {
	u, ok := ParseURL(raw)
	if !ok || !(asciiEqualFold(u.Scheme, "http") || asciiEqualFold(u.Scheme, "https")) {
		return ""
	}
	return u.Scheme + "://" + u.Authority + u.Path
}

// BuildDestination is the destination for a request: the request's path
// appended to the destination's and the request's query in place of its
// own, unless everything goes to the destination as it is.
func BuildDestination(base, path, query string, toRoot bool) string {
	if toRoot {
		return base
	}
	url := base
	if path != "" && path != "/" {
		url = strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/")
	}
	if query != "" {
		url += "?" + query
	}
	return url
}

// SameHost is whether destination is on the host of the site's home URL.
func SameHost(destination, home string) bool {
	to, ok := ParseURL(destination)
	if !ok {
		return false
	}
	site, ok := ParseURL(home)
	return ok && asciiEqualFold(to.Host, site.Host)
}

// segments are the URL path's segments, empty ones dropped.
func segments(path string) []string {
	var out []string
	for _, s := range strings.Split(path, "/") {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// PathMatches is whether path starts with excluded, segment by segment:
// `/news` excludes `/news` and `/news/x`, not `/newsletter`.
func PathMatches(path, excluded string) bool {
	excluded = strings.TrimSpace(excluded)
	if excluded == "" || !strings.HasPrefix(path, excluded) {
		return false
	}
	current := segments(path)
	for i, segment := range segments(excluded) {
		if i >= len(current) || current[i] != segment {
			return false
		}
	}
	return true
}

// IsExcludedPath is whether path is one never redirected or one of the
// comma separated excludedCSV.
func IsExcludedPath(path, excludedCSV string) bool {
	for _, ex := range excludedPaths {
		if PathMatches(path, ex) {
			return true
		}
	}
	for _, ex := range strings.Split(excludedCSV, ",") {
		if PathMatches(path, ex) {
			return true
		}
	}
	return false
}

// URLDecode is `%xx` and `+` decoded, as `parse_str()` reads a query.
func URLDecode(raw string) string {
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		switch b := raw[i]; b {
		case '+':
			out = append(out, ' ')
		case '%':
			if i+2 < len(raw) {
				hi, okHi := unhex(raw[i+1])
				lo, okLo := unhex(raw[i+2])
				if okHi && okLo {
					out = append(out, hi<<4|lo)
					i += 2
					continue
				}
			}
			out = append(out, '%')
		default:
			out = append(out, b)
		}
	}
	return strings.ToValidUTF8(string(out), "\uFFFD")
}

type pair struct{ key, value string }

// IsExcludedQuery is whether query names a parameter never redirected, or
// one of the comma separated excludedCSV, each `name` (any value) or
// `name=value`.
func IsExcludedQuery(query, excludedCSV string) bool {
	var pairs []pair
	for _, p := range strings.Split(query, "&") {
		if p == "" {
			continue
		}
		k, v, _ := strings.Cut(p, "=")
		pairs = append(pairs, pair{URLDecode(k), URLDecode(v)})
	}
	if len(pairs) == 0 {
		return false
	}
	has := func(name string) bool {
		for _, p := range pairs {
			if p.key == name {
				return true
			}
		}
		return false
	}
	for _, name := range excludedQueryParams {
		if has(name) {
			return true
		}
	}
	for _, rule := range parseQueryParams(excludedCSV+",page=simple-website-redirect", strings.TrimSpace) {
		if !phpEmpty(rule.value) {
			for _, p := range pairs {
				if p.key == rule.key && p.value == rule.value {
					return true
				}
			}
		} else if has(rule.key) {
			return true
		}
	}
	return false
}

// parseQueryParams is the PHP plugin's `parse_query_params()` over a comma
// separated list, each part through clean first: parts PHP counts as empty
// ("" and "0") are skipped, a name given again takes the later value in the
// earlier place.
func parseQueryParams(csv string, clean func(string) string) []pair {
	var out []pair
	for _, part := range strings.Split(csv, ",") {
		if phpEmpty(part) {
			continue
		}
		name, value, _ := strings.Cut(part, "=")
		out = setPair(out, clean(name), clean(value))
	}
	return out
}

// setPair is `$params[ $key ] = $value` on an ordered PHP array.
func setPair(list []pair, key, value string) []pair {
	for i := range list {
		if list[i].key == key {
			list[i].value = value
			return list
		}
	}
	return append(list, pair{key, value})
}

// phpEmpty is PHP's `empty()` of a string.
func phpEmpty(s string) bool { return s == "" || s == "0" }

// escapeHTML is `esc_attr()` for a URL placed in markup.
func escapeHTML(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;").Replace(text)
}

// JSString is a JavaScript string literal safe inside a `<script>` element.
func JSString(text string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, c := range text {
		if c < 0x20 || strings.ContainsRune("\"\\<>&'\u2028\u2029", c) {
			h := strconv.FormatInt(int64(c), 16)
			b.WriteString(`\u` + strings.Repeat("0", max(0, 4-len(h))) + h)
		} else {
			b.WriteRune(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// Page is the page that sends a browser on to another host at once.
func Page(destination string) string {
	attr := escapeHTML(destination)
	return "<!DOCTYPE html>\n<html><head><meta charset=\"utf-8\">" +
		"<meta http-equiv=\"refresh\" content=\"0;url=" + attr + "\">" +
		"<link rel=\"canonical\" href=\"" + attr + "\">" +
		"<meta name=\"robots\" content=\"noindex\">" +
		"<title>Redirecting</title>" +
		"<script>window.location.replace(" + JSString(destination) + ");</script>" +
		"</head><body><p>Redirecting to <a href=\"" + attr + "\">" + attr + "</a>.</p></body></html>\n"
}

// Header is one response header: its name and its value.
type Header struct{ Name, Value string }

// PageHeaders are the headers sent with Page: content type, a canonical
// link, caching (a 301 may be cached, a 302 not) and `X-Redirect-By`.
func PageHeaders(destination string, status int) []Header {
	cache := "no-cache, no-store, must-revalidate, max-age=0"
	if status == 301 {
		cache = "public, max-age=3600"
	}
	return []Header{
		{"Content-Type", "text/html; charset=UTF-8"},
		{"Link", "<" + destination + ">; rel=\"canonical\""},
		{"Cache-Control", cache},
		{"X-Redirect-By", RedirectBy},
	}
}

// SanitizeTextField is WordPress's `sanitize_text_field()`: invalid UTF-8
// is emptied; a `<` that starts no tag is escaped, script and style elements
// are removed with their content and the other tags stripped, as
// `wp_strip_all_tags()` does; runs of spaces, tabs and line breaks become
// one space, and percent-encoded octets are removed.
func SanitizeTextField(raw string) string {
	if !utf8.ValidString(raw) {
		return ""
	}
	s := raw
	if strings.Contains(s, "<") {
		s = phpTrim(stripTags(stripScripts(preKsesLessThan(s))))
		s = strings.ReplaceAll(s, "<\n", "&lt;\n")
	}
	s = phpTrim(collapse(s, "\r\n\t "))
	found := false
	for {
		at := percentOctet(s)
		if at < 0 {
			break
		}
		s = strings.ReplaceAll(s, s[at:at+3], "")
		found = true
	}
	if found {
		s = phpTrim(collapse(s, " "))
	}
	return s
}

// preKsesLessThan is `wp_pre_kses_less_than()`: each `<` and what follows
// it up to the next `<` or the end, when no `>` comes first, escaped.
func preKsesLessThan(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] != '<' {
			b.WriteByte(s[i])
			i++
			continue
		}
		j := i + 1
		for j < len(s) && s[j] != '<' && s[j] != '>' {
			j++
		}
		if j < len(s) && s[j] == '>' {
			b.WriteString(s[i : j+1])
			i = j + 1
			continue
		}
		b.WriteString(EscHTML(s[i:j]))
		i = j
	}
	return b.String()
}

// stripScripts removes `<script ...>...</script>` and `<style ...>...</style>`,
// case aside, as `wp_strip_all_tags()`'s first step does.
func stripScripts(s string) string {
	var b strings.Builder
	lower := strings.ToLower(s)
	i := 0
	for i < len(s) {
		if s[i] == '<' {
			for _, name := range []string{"script", "style"} {
				if !strings.HasPrefix(lower[i+1:], name) {
					continue
				}
				open := strings.IndexByte(s[i+1+len(name):], '>')
				if open < 0 {
					continue
				}
				from := i + 1 + len(name) + open + 1
				end := strings.Index(lower[from:], "</"+name+">")
				if end < 0 {
					continue
				}
				i = from + end + len(name) + 3
				goto next
			}
		}
		b.WriteByte(s[i])
		i++
	next:
	}
	return b.String()
}

// stripTags is PHP's `strip_tags()` without allowed tags: a tag, quoted
// attribute values in it and nested `<` included, and a comment, removed;
// a `<` before white space kept.
func stripTags(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c != '<' {
			b.WriteByte(c)
			continue
		}
		if i+1 < len(s) && strings.IndexByte(" \t\n\r\v\f", s[i+1]) >= 0 {
			b.WriteByte(c)
			continue
		}
		if strings.HasPrefix(s[i:], "<!--") {
			end := strings.Index(s[i+4:], "-->")
			if end < 0 {
				return b.String()
			}
			i += 4 + end + 2
			continue
		}
		depth, quote := 1, byte(0)
		for i++; i < len(s); i++ {
			switch c := s[i]; {
			case quote != 0:
				if c == quote {
					quote = 0
				}
			case c == '"' || c == '\'':
				quote = c
			case c == '<':
				depth++
			case c == '>':
				depth--
			}
			if depth == 0 {
				break
			}
		}
	}
	return b.String()
}

// collapse makes each run of the bytes in set one space.
func collapse(s, set string) string {
	var b strings.Builder
	run := false
	for i := 0; i < len(s); i++ {
		if strings.IndexByte(set, s[i]) >= 0 {
			if !run {
				b.WriteByte(' ')
			}
			run = true
			continue
		}
		run = false
		b.WriteByte(s[i])
	}
	return b.String()
}

// phpTrim is PHP's `trim()`: spaces, tabs, line breaks, NUL and vertical tabs.
func phpTrim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0b") }

// percentOctet is where the first `%` and two hex digits are, or -1.
func percentOctet(s string) int {
	for i := 0; i+2 < len(s); i++ {
		if s[i] == '%' {
			if _, ok := unhex(s[i+1]); ok {
				if _, ok := unhex(s[i+2]); ok {
					return i
				}
			}
		}
	}
	return -1
}

// SanitizeQueryParams is the PHP plugin's query parameter list: each `name`
// or `name=value`, both kept to `[0-9a-zA-Z_+=%\[\]-]`, joined with commas.
func SanitizeQueryParams(raw string) string {
	if phpEmpty(raw) {
		return ""
	}
	clean := func(part string) string {
		var b strings.Builder
		for _, c := range phpTrim(part) {
			if c < 0x80 && (isASCIIAlnum(byte(c)) || strings.ContainsRune("_-+[]=%", c)) {
				b.WriteRune(c)
			}
		}
		return b.String()
	}
	// PHP cleans the names and values after parsing, then pairs them up
	// again with array_combine(), so names that clean alike collapse.
	var cleaned []pair
	for _, p := range parseQueryParams(raw, func(s string) string { return s }) {
		cleaned = setPair(cleaned, clean(p.key), clean(p.value))
	}
	out := make([]string, 0, len(cleaned))
	for _, p := range cleaned {
		if phpEmpty(p.value) {
			out = append(out, p.key)
		} else {
			out = append(out, p.key+"="+p.value)
		}
	}
	return strings.Join(out, ",")
}

// SanitizeBool is `wp_validate_boolean()`, stored as PHP stores `true` and
// `false`.
func SanitizeBool(raw string) string {
	if ValidateBoolean(raw) {
		return "1"
	}
	return ""
}

func isASCIIAlnum(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func unhex(b byte) (byte, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	}
	return 0, false
}

func asciiEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		x, y := a[i], b[i]
		if x >= 'A' && x <= 'Z' {
			x += 'a' - 'A'
		}
		if y >= 'A' && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}
