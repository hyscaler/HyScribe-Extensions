// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"regexp"
	"strconv"
	"strings"
)

// Trim is PHP's trim() with its default characters.
func Trim(s string) string { return strings.Trim(s, " \t\n\r\x00\x0B") }

// allowedProtocols is wp_allowed_protocols().
var allowedProtocols = []string{"http", "https", "ftp", "ftps", "mailto", "news", "irc", "irc6", "ircs", "gopher", "nntp", "feed", "telnet", "mms", "rtsp", "sms", "svn", "tel", "fax", "xmpp", "webcal", "urn"}

// EscURLRaw is esc_url_raw(): esc_url() without its escaping for display.
func EscURLRaw(url string) string {
	if url == "" {
		return url
	}
	url = strings.ReplaceAll(strings.TrimLeft(url, " \t\n\r\x00\x0B"), " ", "%20")
	var b strings.Builder
	for i := 0; i < len(url); i++ {
		c := url[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c >= 0x80 || strings.IndexByte("-~+_.?#=!&;,/:%@$|*'()[]", c) >= 0 {
			b.WriteByte(c)
		}
	}
	url = b.String()
	if url == "" {
		return url
	}
	if !strings.HasPrefix(strings.ToLower(url), "mailto:") {
		url = deepReplace(url, "%0d", "%0a", "%0D", "%0A")
	}
	url = strings.ReplaceAll(url, ";//", "://")
	// "%0a" alone leaves nothing here: PHP's $url[0] is then '' and the
	// URL becomes "http://".
	if !strings.Contains(url, ":") && (url == "" || strings.IndexByte("/#?", url[0]) < 0) && !phpFile(url) {
		url = "http://" + url
	}
	if strings.ContainsAny(url, "[]") {
		front := urlFront(url)
		dirty := url
		if front != "" {
			dirty = strings.ReplaceAll(url, front, "")
		}
		clean := strings.NewReplacer("[", "%5B", "]", "%5D").Replace(dirty)
		if dirty != "" {
			url = strings.ReplaceAll(url, dirty, clean)
		}
	}
	if url[0] == '/' {
		return url
	}
	good := badProtocol(url)
	if strings.ToLower(good) != strings.ToLower(url) {
		return ""
	}
	return good
}

// phpFile is preg_match( '/^[a-z0-9-]+?\.php/i', $url ).
func phpFile(url string) bool {
	i := 0
	for i < len(url) && (url[i] >= 'a' && url[i] <= 'z' || url[i] >= 'A' && url[i] <= 'Z' || url[i] >= '0' && url[i] <= '9' || url[i] == '-') {
		i++
	}
	return i > 0 && strings.HasPrefix(strings.ToLower(url[i:]), ".php")
}

func deepReplace(s string, search ...string) string {
	for {
		found := false
		for _, x := range search {
			if strings.Contains(s, x) {
				s = strings.ReplaceAll(s, x, "")
				found = true
			}
		}
		if !found {
			return s
		}
	}
}

// urlFront is the scheme and authority esc_url() rebuilds from
// wp_parse_url() before it encodes the brackets of the rest.
func urlFront(url string) string {
	rest, front := url, ""
	if i := strings.Index(url, "://"); i > 0 && schemeName(url[:i]) {
		front, rest = url[:i]+"://", url[i+3:]
	} else if strings.HasPrefix(url, "//") {
		front, rest = "//", url[2:]
	} else {
		if url[0] == '/' {
			return "//"
		}
		return ""
	}
	if end := strings.IndexAny(rest, "/?#"); end >= 0 {
		rest = rest[:end]
	}
	return front + rest
}

func schemeName(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || i > 0 && (c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.')) {
			return false
		}
	}
	return true
}

// badProtocol is wp_kses_bad_protocol() over wp_allowed_protocols().
func badProtocol(s string) string {
	s = noNull(s)
	if strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://") {
		return s
	}
	var before string
	for n := 0; n < 6; n++ {
		before = s
		s = badProtocolOnce(s, 1)
		if before == s {
			return s
		}
	}
	return ""
}

func badProtocolOnce(s string, count int) string {
	s = closeColonEntities(s)
	scheme, rest, ok := splitColon(s)
	if !ok || strings.Contains(scheme, "/?") {
		return s
	}
	rest = Trim(rest)
	protocol := protocolOf(scheme)
	if protocol == "feed:" {
		if count > 2 {
			return ""
		}
		rest = badProtocolOnce(rest, count+1)
		if rest == "" || rest == "0" {
			return rest
		}
	}
	return protocol + rest
}

// closeColonEntities is preg_replace( '/(&#0*58(?![;0-9])|&#x0*3a(?![;a-f0-9]))/i', '$1;' ).
func closeColonEntities(s string) string {
	if !strings.Contains(s, "&#") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		b.WriteByte(s[i])
		if s[i] != '&' || i+1 >= len(s) || s[i+1] != '#' {
			continue
		}
		j := i + 2
		hex := j < len(s) && (s[j] == 'x' || s[j] == 'X')
		if hex {
			j++
		}
		for j < len(s) && s[j] == '0' {
			j++
		}
		want, more := "58", "0123456789;"
		if hex {
			want, more = "3a", "0123456789abcdefABCDEF;"
		}
		if j+2 > len(s) || strings.ToLower(s[j:j+2]) != want {
			continue
		}
		j += 2
		if j < len(s) && strings.IndexByte(more, s[j]) >= 0 {
			continue
		}
		b.WriteString(s[i+1 : j])
		b.WriteByte(';')
		i = j - 1
	}
	return b.String()
}

// splitColon is preg_split( '/:|&#0*58;|&#x0*3a;|&colon;/i', $s, 2 ).
func splitColon(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			return s[:i], s[i+1:], true
		}
		if s[i] != '&' {
			continue
		}
		low := strings.ToLower(s[i:])
		if strings.HasPrefix(low, "&colon;") {
			return s[:i], s[i+7:], true
		}
		if !strings.HasPrefix(low, "&#") {
			continue
		}
		j := 2
		hex := j < len(low) && low[j] == 'x'
		if hex {
			j++
		}
		for j < len(low) && low[j] == '0' {
			j++
		}
		want := "58;"
		if hex {
			want = "3a;"
		}
		if strings.HasPrefix(low[j:], want) {
			return s[:i], s[i+j+3:], true
		}
	}
	return "", "", false
}

func protocolOf(scheme string) string {
	scheme = decodeKsesEntities(scheme)
	scheme = strings.Map(func(r rune) rune {
		if strings.ContainsRune(" \t\n\v\f\r", r) {
			return -1
		}
		return r
	}, scheme)
	scheme = strings.ToLower(noNull(scheme))
	for _, p := range allowedProtocols {
		if p == scheme {
			return scheme + ":"
		}
	}
	return ""
}

// noNull is wp_kses_no_null(): control characters out, and any run of
// backslashes followed by zeros.
func noNull(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c <= 0x08 || c == 0x0B || c == 0x0C || c >= 0x0E && c <= 0x1F {
			continue
		}
		if c == '\\' {
			j := i
			for j < len(s) && s[j] == '\\' {
				j++
			}
			k := j
			for k < len(s) && s[k] == '0' {
				k++
			}
			if k > j {
				i = k - 1
				continue
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}

// EscURL is esc_url() for display: esc_url_raw(), then `&` as `&#038;`
// unless it starts an entity, and `'` as `&#039;`.
func EscURL(url string) string {
	url = EscURLRaw(url)
	var b strings.Builder
	for i := 0; i < len(url); i++ {
		switch url[i] {
		case '&':
			text, n := entityAt(url[i+1:])
			if n == 0 {
				b.WriteString("&#038;")
				continue
			}
			b.WriteString(strings.Replace(text, "&amp;", "&#038;", 1))
			i += n
		case '\'':
			b.WriteString("&#039;")
		default:
			b.WriteByte(url[i])
		}
	}
	return b.String()
}

// decodeKsesEntities is wp_kses_decode_entities(): numeric entities as
// the byte chr() makes of them.
func decodeKsesEntities(s string) string {
	if !strings.Contains(s, "&#") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '&' && i+2 < len(s) && s[i+1] == '#' {
			j, hex := i+2, false
			if s[j] == 'x' || s[j] == 'X' {
				j, hex = j+1, true
			}
			start := j
			for j < len(s) && (hex && isHex(s[j]) || !hex && s[j] >= '0' && s[j] <= '9') {
				j++
			}
			if j > start && j < len(s) && s[j] == ';' {
				base := 10
				if hex {
					base = 16
				}
				n, err := strconv.ParseUint(s[start:j], base, 64)
				if err != nil {
					n = ^uint64(0)
				}
				b.WriteByte(byte(n))
				i = j
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// safeStyleCSS is the default list of safecss_filter_attr().
var safeStyleCSS = strings.Fields(`background background-color background-image background-position
background-repeat background-size background-attachment background-blend-mode background-clip
-webkit-background-clip -webkit-text-fill-color border border-radius border-width border-color
border-style border-right border-right-color border-right-style border-right-width border-bottom
border-bottom-color border-bottom-left-radius border-bottom-right-radius border-bottom-style
border-bottom-width border-left border-left-color border-left-style border-left-width border-top
border-top-color border-top-left-radius border-top-right-radius border-top-style border-top-width
border-spacing border-collapse caption-side columns column-count column-fill column-gap column-rule
column-span column-width display color filter font font-family font-size font-style font-variant
font-weight letter-spacing line-height text-align text-decoration text-indent text-shadow
text-transform white-space height min-height max-height width min-width max-width margin
margin-right margin-bottom margin-left margin-top margin-block-start margin-block-end
margin-inline-start margin-inline-end padding padding-right padding-bottom padding-left padding-top
padding-block-start padding-block-end padding-inline-start padding-inline-end flex flex-basis
flex-direction flex-flow flex-grow flex-shrink flex-wrap gap row-gap grid-template-columns
grid-auto-columns grid-column-start grid-column-end grid-column grid-column-gap grid-template-rows
grid-auto-rows grid-row-start grid-row-end grid-row grid-row-gap grid-gap justify-content
justify-items justify-self align-content align-items align-self clear cursor direction float
list-style-type object-fit object-position opacity overflow vertical-align writing-mode position
top right bottom left z-index box-shadow aspect-ratio container-type fill fill-opacity fill-rule
stroke stroke-dasharray stroke-dashoffset stroke-linecap stroke-linejoin stroke-miterlimit
stroke-opacity stroke-width color-interpolation color-interpolation-filters paint-order stop-color
stop-opacity flood-color flood-opacity lighting-color marker marker-end marker-mid marker-start
clip-path clip-rule mask mask-type cx cy r rx ry x y d alignment-baseline baseline-shift
dominant-baseline glyph-orientation-horizontal glyph-orientation-vertical text-anchor unicode-bidi
word-spacing font-size-adjust font-stretch color-rendering image-rendering shape-rendering
text-rendering vector-effect transform transform-origin pointer-events visibility anchor-name
anchor-scope position-anchor position-area position-try position-try-fallbacks position-try-order
position-visibility`)

var (
	cssURLTypes      = []string{"background", "background-image", "cursor", "filter", "list-style", "list-style-image", "clip-path", "fill", "marker", "marker-end", "marker-mid", "marker-start", "mask", "stroke"}
	cssGradientTypes = []string{"background", "background-image"}
	cssFunctions     = strings.Fields("var calc min max minmax clamp repeat matrix matrix3d perspective rotate rotate3d rotateX rotateY rotateZ scale scale3d scaleX scaleY scaleZ skew skewX skewY translate translate3d translateX translateY translateZ circle ellipse inset path polygon rect shape xywh")
	cssURLMatch      = regexp.MustCompile(`url\([^)]+\)`)
	cssGradientMatch = regexp.MustCompile(`(?:repeating-)?(?:linear|radial|conic)-gradient\((?:[^()]|\([^()]*\))*\)`)
	cssCustomVar     = regexp.MustCompile(`^--[a-zA-Z0-9-_]+$`)
)

func inList(s string, list []string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// SafeCSSFilterAttr is safecss_filter_attr() with no filter on
// safe_style_css or safecss_filter_attr_allow_css.
func SafeCSSFilterAttr(css string) string {
	css = strings.NewReplacer("\n", "", "\r", "", "\t", "").Replace(noNull(css))
	var out []string
	for _, item := range strings.Split(Trim(css), ";") {
		if item == "" {
			continue
		}
		item = Trim(item)
		test := item
		found, urlAttr, gradientAttr := false, false, false
		var value string
		if !strings.Contains(item, ":") {
			found = true
		} else {
			name, rest, _ := strings.Cut(item, ":")
			value = rest
			name = Trim(name)
			custom := cssCustomVar.MatchString(name)
			if custom || inList(name, safeStyleCSS) {
				found = true
				urlAttr, gradientAttr = inList(name, cssURLTypes), inList(name, cssGradientTypes)
			}
			if custom {
				v := Trim(rest)
				urlAttr, gradientAttr = strings.HasPrefix(v, "url("), strings.Contains(v, "-gradient(")
			}
		}
		if found && urlAttr {
			for _, m := range cssURLMatch.FindAllString(value, -1) {
				url, ok := cssURLPiece(m)
				if url = Trim(url); !ok || url == "" || url == "0" || badProtocol(url) != url {
					found = false
					break
				}
				test = strings.ReplaceAll(test, m, "")
			}
		}
		if found && gradientAttr {
			for _, m := range cssGradientMatch.FindAllString(test, -1) {
				test = strings.ReplaceAll(test, m, "")
			}
		}
		if found {
			test = stripCSSFunctions(test)
			if !strings.ContainsAny(test, `\(&=}`) && !strings.Contains(test, "/*") {
				out = append(out, item)
			}
		}
	}
	return strings.Join(out, ";")
}

// cssURLPiece is the URL of `^url\(\s*(['"]?)(.*)(\g1)\s*\)$`, ok false
// where it is empty.
func cssURLPiece(m string) (string, bool) {
	inner := strings.TrimRight(m[len("url("):len(m)-1], " \t\n\r\f\v")
	inner = strings.TrimLeft(inner, " \t\n\r\f\v")
	if len(inner) >= 2 && (inner[0] == '\'' || inner[0] == '"') && inner[len(inner)-1] == inner[0] {
		inner = inner[1 : len(inner)-1]
	}
	return inner, inner != "" && inner != "0"
}

func wordByte(b byte) bool {
	return b == '_' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// stripCSSFunctions removes the value functions safecss_filter_attr()
// allows, each with its balanced parentheses.
func stripCSSFunctions(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if wordByte(s[i]) && (i == 0 || !wordByte(s[i-1])) {
			j := i
			for j < len(s) && wordByte(s[j]) {
				j++
			}
			if j < len(s) && s[j] == '(' && inList(s[i:j], cssFunctions) {
				depth, k := 0, j
				for ; k < len(s); k++ {
					if s[k] == '(' {
						depth++
					} else if s[k] == ')' {
						depth--
						if depth == 0 {
							break
						}
					}
				}
				if k < len(s) {
					i = k + 1
					continue
				}
			}
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}
