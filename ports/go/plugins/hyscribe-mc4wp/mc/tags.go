// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"regexp"
	"strconv"
	"strings"
)

// tagRegex is TAG_REGEX, its look-ahead `(?!\{)` folded into the class.
var tagRegex = regexp.MustCompile(`\{(\w+)( +[^}\n{]+)*\}`)

// tagScope is what a replacement sees: the form, and the element when
// replacing in its fields.
type tagScope struct {
	form    *Form
	element *element
	// integration is set for an integration's checkbox label.
	integration *Integration
}

type tagInfo struct{ raw, url bool }

// tagNames are the tags of MC4WP_Form_Tags, and of
// MC4WP_Integration_Tags without response and data.
func tagNames(s tagScope) map[string]tagInfo {
	tags := map[string]tagInfo{"cookie": {}, "email": {}, "current_url": {url: true}, "current_path": {url: true},
		"date": {}, "time": {}, "language": {}, "ip": {}, "user": {}, "post": {}, "subscriber_count": {}}
	if s.integration == nil {
		tags["response"] = tagInfo{raw: true}
		tags["data"] = tagInfo{}
	}
	return tags
}

// tagValue is get_tag_value(): the raw value, square brackets removed
// (percent-encoded in URLs) unless it is raw HTML.
func (p *Plugin) tagValue(s tagScope, m []string) string {
	info := tagNames(s)[m[1]]
	v := p.rawTagValue(s, m)
	if info.raw {
		return v
	}
	if info.url {
		return strings.NewReplacer("[", "%5B", "]", "%5D").Replace(v)
	}
	return strings.NewReplacer("[", "", "]", "").Replace(v)
}

func (p *Plugin) rawTagValue(s tagScope, m []string) string {
	args := NewArray()
	if m[2] != "" {
		args = ShortcodeParseAtts(m[2])
	}
	arg := func(k string) (string, bool) {
		v, ok := args.Get(k)
		return v.String(), ok && v.Truthy()
	}
	def := func() string {
		v, _ := args.Get("default")
		return v.String()
	}
	switch m[1] {
	case "cookie":
		name, ok := arg("name")
		if !ok {
			return ""
		}
		if v := p.H.Call("cookie", Str(name)); v.K != Null {
			return v.String()
		}
		return def()
	case "email":
		req := p.R.Request()
		for _, k := range []string{"EMAIL", "email", "email_address", "email-address"} {
			if v, ok := req.Get(k); ok && v.Truthy() {
				return p.H.Call("sanitize_email", Str(v.String())).String()
			}
		}
		return p.H.Call("user_property", Str("user_email"), Str("")).String()
	case "current_url":
		return p.requestURL()
	case "current_path":
		return p.R.Server.RequestURI
	case "date":
		return p.H.Call("current_time", Str("Y/m/d")).String()
	case "time":
		return p.H.Call("current_time", Str("H:i:s")).String()
	case "language":
		return p.H.Call("get_locale").String()
	case "ip":
		return p.IP()
	case "user":
		prop, ok := arg("property")
		if !ok {
			prop = "user_email"
		}
		return p.H.Call("user_property", Str(prop), Str(def())).String()
	case "post":
		prop, ok := arg("property")
		if !ok {
			prop = "ID"
		}
		return p.H.Call("post_property", Str(prop), Str(def())).String()
	case "subscriber_count":
		var lists []string
		if s.integration != nil {
			lists = p.integrationLists(s.integration)
		} else {
			lists = p.Lists(s.form)
		}
		return NumberFormat(p.SubscriberCount(lists))
	case "response":
		if s.element != nil {
			return p.ResponseHTML(s.form, s.element.submitted, false)
		}
		return ""
	case "data":
		key, ok := arg("key")
		if !ok {
			return ""
		}
		v, set := p.R.Request().Get(key)
		if !set || v.K == Null {
			return def()
		}
		if v.K == Arr {
			var parts []string
			for _, x := range arrayFilter(v.A).Values() {
				parts = append(parts, x.String())
			}
			return strings.Join(parts, ", ")
		}
		return v.String()
	}
	return ""
}

// requestURL is mc4wp_get_request_url(): home_url( $wp->request ) with a
// trailing slash, $wp->request being the path under the home URL.
func (p *Plugin) requestURL() string {
	path := p.R.Server.RequestURI
	if q := strings.IndexAny(path, "?#"); q >= 0 {
		path = path[:q]
	}
	home := p.H.Call("home_url").String()
	homePath := ""
	if i := strings.Index(home, "://"); i >= 0 {
		if j := strings.IndexByte(home[i+3:], '/'); j >= 0 {
			homePath = home[i+3+j:]
		}
	}
	path = strings.Trim(strings.TrimPrefix(strings.Trim(path, "/"), strings.Trim(homePath, "/")), "/")
	url := p.H.Call("home_url", Str(path)).String()
	return strings.TrimRight(url, "/\\") + "/"
}

// IP is mc4wp_get_request_ip_address() over the client address the host
// gives: X-Forwarded-For is never read, as HyScribe takes the client's
// address from its trusted proxies.
func (p *Plugin) IP() string {
	ip := Trim(strings.Split(p.R.Server.RemoteAddr, ",")[0])
	if ip == "" || !IsIP(ip) {
		return ""
	}
	return ip
}

const markerPrefix = "mc4wphyscribe0x"

var markerRegex = regexp.MustCompile(markerPrefix + `(\d+)x`)

// replaceInHTML is replace_in_html(): each known tag's value escaped for
// where it stands, a text, an attribute or a URL attribute.
func (p *Plugin) replaceInHTML(f *Form, e *element, html string) string {
	return p.replaceTags(tagScope{form: f, element: e}, html)
}

func (p *Plugin) replaceTags(s tagScope, html string) string {
	if !strings.Contains(html, "{") {
		return html
	}
	names := tagNames(s)
	var matches [][]string
	marked := tagRegex.ReplaceAllStringFunc(html, func(m string) string {
		sub := tagRegex.FindStringSubmatch(m)
		if _, ok := names[sub[1]]; !ok {
			return m
		}
		matches = append(matches, sub)
		return markerPrefix + strconv.Itoa(len(matches)-1) + "x"
	})
	if len(matches) == 0 {
		return html
	}
	values := make([]string, len(matches))
	for i, m := range matches {
		values[i] = p.tagValue(s, m)
	}
	escapes := attributeEscapes(marked, values)
	return markerRegex.ReplaceAllStringFunc(marked, func(m string) string {
		i, _ := strconv.Atoi(markerRegex.FindStringSubmatch(m)[1])
		if esc, ok := escapes[i]; ok {
			return esc(values[i])
		}
		if names[matches[i][1]].raw {
			return values[i]
		}
		return EscHTML(values[i])
	})
}

// uriAttributes is wp_kses_uri_attributes().
var uriAttributes = []string{"action", "archive", "background", "cite", "classid", "codebase", "data", "formaction",
	"href", "icon", "longdesc", "manifest", "poster", "profile", "src", "usemap", "xmlns"}

// allowedProtocols is wp_allowed_protocols().
var allowedProtocols = []string{"http", "https", "ftp", "ftps", "mailto", "news", "irc", "irc6", "ircs", "gopher",
	"nntp", "feed", "telnet", "mms", "rtsp", "sms", "svn", "tel", "fax", "xmpp", "webcal", "urn"}

func empty(string) string { return "" }

// attributeEscapes is get_attribute_escape_functions(): for each marker
// inside a tag, how its value is escaped there.
func attributeEscapes(html string, values []string) map[int]func(string) string {
	out := map[int]func(string) string{}
	add := func(text string, esc func(string) string) {
		for _, m := range markerRegex.FindAllStringSubmatch(text, -1) {
			i, _ := strconv.Atoi(m[1])
			if _, ok := out[i]; !ok {
				out[i] = esc
			}
		}
	}
	tp := NewTagProc(html + `'">`)
	for tp.NextTag() {
		for _, name := range tp.AttrNames() {
			add(name, empty)
			value, _ := tp.Attr(name)
			if !markerRegex.MatchString(value) {
				continue
			}
			add(value, attributeEscape(name, value, values))
		}
	}
	return out
}

func attributeEscape(name, value string, values []string) func(string) string {
	if strings.HasPrefix(name, "on") || name == "srcdoc" {
		return empty
	}
	if contains(uriAttributes, name) {
		url := markerRegex.ReplaceAllStringFunc(value, func(m string) string {
			i, _ := strconv.Atoi(markerRegex.FindStringSubmatch(m)[1])
			return values[i]
		})
		protocol, has := protocolOf(url)
		head := url[:strings.IndexAny(url+"/", "/?#")]
		if has && !contains(allowedProtocols, protocol) || strings.Contains(head, "&") {
			return empty
		}
	}
	return escapeAttribute
}

var protocolRegex = regexp.MustCompile(`(?i)^([a-z][a-z0-9+.-]*):`)

// protocolOf is get_protocol().
func protocolOf(url string) (string, bool) {
	url = strings.TrimLeft(url, "\x00\x01\x02\x03\x04\x05\x06\x07\x08\x09\x0a\x0b\x0c\x0d\x0e\x0f\x10\x11\x12\x13\x14\x15\x16\x17\x18\x19\x1a\x1b\x1c\x1d\x1e\x1f\x20")
	url = strings.NewReplacer("\t", "", "\n", "", "\r", "").Replace(url)
	m := protocolRegex.FindStringSubmatch(url)
	if m == nil {
		return "", false
	}
	return strings.ToLower(m[1]), true
}

// escapeAttribute is escape_attribute(): htmlspecialchars() with white
// space as character references.
func escapeAttribute(v string) string {
	return strings.NewReplacer(" ", "&#32;", "\t", "&#9;", "\n", "&#10;", "\r", "&#13;", "\f", "&#12;").Replace(Specialchars(v))
}

// replaceInURL is replace_in_url(): each known tag's value urlencoded.
func (p *Plugin) replaceInURL(f *Form, url string) string {
	s := tagScope{form: f}
	if !strings.Contains(url, "{") {
		return url
	}
	names := tagNames(s)
	return tagRegex.ReplaceAllStringFunc(url, func(m string) string {
		sub := tagRegex.FindStringSubmatch(m)
		if _, ok := names[sub[1]]; !ok {
			return m
		}
		v := p.tagValue(s, sub)
		if names[sub[1]].raw {
			return v
		}
		return Urlencode(v)
	})
}
