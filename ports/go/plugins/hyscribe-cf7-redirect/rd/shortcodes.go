// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

// atts is shortcode_atts() of one attribute: the given value, or the
// default when the shortcode has no such attribute.
func atts(given Value, name, fallback string) Value {
	if given.K == Arr {
		if v, ok := given.A.Get(name); ok {
			return v
		}
	}
	return Str(fallback)
}

// GetParam is wpcf7r_get_param(), the `[get_param]` and
// `[wpcf7r_posted_param]` shortcodes: the query argument `param` names,
// slashed as wp_magic_quotes() leaves $_GET, through wp_kses() with no
// element allowed and esc_attr(); "" when it is not set or empty.
func (p *Plugin) GetParam(given Value, get *Array) string {
	v, ok := get.Get(atts(given, "param", "").String())
	if !ok || !v.Truthy() {
		return ""
	}
	if v.K == Arr {
		return "Array"
	}
	// array( '' ), as the host takes an allowed list: JSON text.
	return EscAttr(p.Host.Call("wp_kses", Str(Addslashes(v.String())), Str(`[""]`)).String())
}

// QsDate is wpcf7r_qs_date(), the `[qs_date]` shortcode: gmdate() of the
// sanitized `format`, Ydm by default, through esc_html().
func (p *Plugin) QsDate(given Value) string {
	format := p.Host.Call("sanitize_text_field", atts(given, "format", "Ydm")).String()
	return EscHTML(p.Host.GMDate(gmt(format)))
}

// gmt is a date format with each unescaped T written out as the literal
// GMT, which gmdate() prints for it where the host's current_time( T, true )
// answers UTC.
func gmt(format string) string {
	var b []byte
	for i := 0; i < len(format); i++ {
		switch c := format[i]; {
		case c == '\\' && i+1 < len(format):
			b = append(b, c, format[i+1])
			i++
		case c == 'T':
			b = append(b, `\G\M\T`...)
		default:
			b = append(b, c)
		}
	}
	return string(b)
}

// Addslashes is PHP's addslashes().
func Addslashes(s string) string {
	var b []byte
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '\'', '"', '\\':
			b = append(b, '\\', c)
		case 0:
			b = append(b, '\\', '0')
		default:
			b = append(b, c)
		}
	}
	return string(b)
}
