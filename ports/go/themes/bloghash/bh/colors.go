// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// The colour helpers of inc/common.php and the sanitizers of
// inc/customizer/customizer-callbacks.php the dynamic CSS uses.

var (
	hexColor3or6 = regexp.MustCompile(`^#([A-Fa-f0-9]{3}){1,2}$`)
	rgbaParts    = regexp.MustCompile(`(?i)rgba?\(\s?([0-9]{1,3}),\s?([0-9]{1,3}),\s?([0-9]{1,3})`)
)

// charAt is $s[ $i ], "" past the end, as PHP answers with a warning.
func charAt(s string, i int) string {
	if i < 0 || i >= len(s) {
		return ""
	}
	return s[i : i+1]
}

// hexdec is hexdec(): the hexadecimal digits of s, the others ignored.
func hexdec(s string) int64 {
	var n int64
	for i := 0; i < len(s); i++ {
		if !isHex(s[i]) {
			continue
		}
		d, _ := strconv.ParseInt(s[i:i+1], 16, 64)
		n = n*16 + d
	}
	return n
}

// sanitizeColor is bloghash_sanitize_color().
func sanitizeColor(color V) string {
	if !Truthy(color) || color.K == Arr {
		return ""
	}
	if !strings.Contains(color.String(), "rgba") {
		return sanitizeHexColor(color.String())
	}
	return sanitizeAlphaColor(color.String())
}

// sanitizeHexColor is bloghash_sanitize_hex_color().
func sanitizeHexColor(color string) string {
	if hexColor3or6.MatchString(color) {
		return color
	}
	return ""
}

// sanitizeAlphaColor is bloghash_sanitize_alpha_color(): sscanf() of
// rgba(%d,%d,%d,%f), what it could not read printed as nothing.
func sanitizeAlphaColor(color string) string {
	if color == "" {
		return ""
	}
	if !strings.Contains(color, "rgba") {
		return sanitizeHexColor(color)
	}
	s := strings.ReplaceAll(color, " ", "")
	parts := []string{"", "", "", ""}
	if rest, ok := strings.CutPrefix(s, "rgba("); ok {
		for i := 0; i < 4; i++ {
			if i > 0 {
				var sep bool
				if rest, sep = strings.CutPrefix(rest, ","); !sep {
					break
				}
			}
			n := scanNumber(rest, i == 3)
			if n == 0 {
				break
			}
			if i == 3 {
				f, _ := strconv.ParseFloat(rest[:n], 64)
				parts[i] = F(f).String()
			} else {
				parts[i] = itoa(S(rest[:n]).Int())
			}
			rest = rest[n:]
		}
	}
	return "rgba(" + parts[0] + "," + parts[1] + "," + parts[2] + "," + parts[3] + ")"
}

// scanNumber is the length of the number sscanf()'s %d, or %f, reads at the start of s.
func scanNumber(s string, float bool) int {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	start := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if float && i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
	}
	if i == start || (float && i == start+1 && s[start] == '.') {
		return 0
	}
	if float && i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		if j < len(s) && s[j] >= '0' && s[j] <= '9' {
			for j < len(s) && s[j] >= '0' && s[j] <= '9' {
				j++
			}
			i = j
		}
	}
	return i
}

// hex2rgba is bloghash_hex2rgba( $color, $opacity ).
func hex2rgba(color V, opacity float64) string {
	const fallback = "rgb(0,0,0)"
	if !Truthy(color) {
		return fallback
	}
	c := color.String()
	if strings.HasPrefix(c, "rgba") {
		return c
	}
	if charAt(c, 0) == "#" {
		c = c[1:]
	}
	var hex []string
	switch len(c) {
	case 6:
		hex = []string{c[0:2], c[2:4], c[4:6]}
	case 3:
		hex = []string{c[0:1] + c[0:1], c[1:2] + c[1:2], c[2:3] + c[2:3]}
	default:
		return fallback
	}
	rgb := make([]string, 3)
	for i, h := range hex {
		rgb[i] = itoa(hexdec(h))
	}
	if opacity != 0 {
		if opacity > 1 || opacity < -1 {
			opacity = 1
		}
		return "rgba(" + strings.Join(rgb, ",") + "," + F(opacity).String() + ")"
	}
	return "rgb(" + strings.Join(rgb, ",") + ")"
}

// rgba2hex is bloghash_rgba2hex(): "" for false.
func rgba2hex(color string) string {
	m := rgbaParts.FindStringSubmatch(color)
	if m == nil {
		return ""
	}
	hex := ""
	for i := 1; i <= 3; i++ {
		n, _ := strconv.ParseInt(m[i], 10, 64)
		x := strconv.FormatInt(n, 16)
		if len(x) == 1 {
			x = "0" + x
		}
		hex += x
	}
	return "#" + hex
}

// luminance is bloghash_luminance( $hexcolor, $percent ): null for no colour.
func luminance(color V, percent float64) V {
	if !Truthy(color) {
		return none
	}
	c := color.String()
	if strings.Contains(c, "rgb") {
		c = rgba2hex(c)
	}
	if len(c) < 6 {
		c = charAt(c, 0) + charAt(c, 0) + charAt(c, 1) + charAt(c, 1) + charAt(c, 2) + charAt(c, 2)
	}
	c = strings.ReplaceAll(c, "#", "")
	for len(c) < 6 {
		c += "0"
	}
	out := "#"
	for i := 0; i < len(c); i += 2 {
		n := hexdec(c[i:min(i+2, len(c))])
		from, to := n, int64(255)
		if percent < 0 {
			from, to = 0, n
		}
		x := strconv.FormatInt(n+int64(math.Ceil(float64(to-from)*percent)), 16)
		if len(x) < 2 {
			x = strings.Repeat("0", 2-len(x)) + x
		}
		out += x
	}
	return S(out)
}

// isLightColor is bloghash_is_light_color().
func isLightColor(color V) bool {
	c := color.String()
	if strings.Contains(c, "rgb") {
		c = rgba2hex(c)
	}
	hex := strings.ReplaceAll(c, "#", "")
	part := func(i int) int64 {
		if i >= len(hex) {
			return 0
		}
		return hexdec(hex[i:min(i+2, len(hex))])
	}
	brightness := float64(part(0)*299+part(2)*587+part(4)*114) / 1000
	return brightness > 155
}

// lightOrDark is bloghash_light_or_dark().
func lightOrDark(color, dark, light V) V {
	if isLightColor(color) {
		return dark
	}
	return light
}

// getBackgroundColor is bloghash_get_background_color().
func getBackgroundColor() V {
	if getSiteLayout() == "boxed" || Same(opt("blog_card_border"), B(true)) {
		return opt("boxed_content_background_color")
	}
	return S("#" + get("get_background_color").String())
}

// sanitizeTextField is sanitize_text_field(), which the host serves.
func sanitizeTextField(s string) string { return ctx("sanitize_text_field", S(s)).String() }
