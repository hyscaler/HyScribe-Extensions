// SPDX-License-Identifier: GPL-3.0-only

package lbx

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The sanitize callbacks register_settings() gives each option, and the
// value update_option() then stores, as text.

// Sanitizer is a sanitize_callback of the options tree.
type Sanitizer uint8

// The callbacks the tree names; None stores what was posted.
const (
	None Sanitizer = iota
	ValidateBoolean
	IntvalS
	TextField
	HexColor
	Number
	ColorVal
)

var sanitizerNames = map[string]Sanitizer{
	"wp_validate_boolean":                 ValidateBoolean,
	"intval":                              IntvalS,
	"sanitize_text_field":                 TextField,
	"sanitize_hex_color":                  HexColor,
	"easyFancyBox_Admin::sanitize_number": Number,
	"easyFancyBox_Admin::colorval":        ColorVal,
}

// Setting is one register_setting() of the group.
type Setting struct {
	Name     string
	Sanitize Sanitizer
}

// Settings is register_settings(): fancybox_scriptVersion, then each
// option of the tree with an id, in the order the recursion meets them,
// a name registered again keeping its first place and its last callback.
func Settings() []Setting {
	list := []Setting{{Name: "fancybox_scriptVersion", Sanitize: TextField}}
	at := map[string]int{"fancybox_scriptVersion": 0}
	var walk func(*Array)
	walk = func(a *Array) {
		for _, s := range a.Values() {
			if s.K != Arr {
				continue
			}
			if id, ok := s.A.Get("id"); ok && !(id.K == String && id.S == "") {
				name := id.String()
				setting := Setting{Name: name, Sanitize: sanitizerNames[callbackName(Path(s, "sanitize_callback"))]}
				if i, ok := at[name]; ok {
					list[i] = setting
				} else {
					at[name] = len(list)
					list = append(list, setting)
				}
			}
			if o, ok := s.A.Get("options"); ok && o.K == Arr {
				walk(o.A)
			}
		}
	}
	walk(exported.tree)
	return list
}

// callbackName is a callable as text: a static method's class::method.
func callbackName(v Value) string {
	if v.K == Arr && v.A.Len() == 2 {
		return Path(v, "0").String() + "::" + Path(v, "1").String()
	}
	return v.String()
}

// Sanitize is the callback's answer as update_option() stores it; ok is
// false where PHP stops on a TypeError (an array given to the colour
// callbacks), which leaves the stored value as it is.
func Sanitize(s Sanitizer, v Value) (string, bool) {
	switch s {
	case ValidateBoolean:
		if validateBoolean(v) {
			return "1", true
		}
		return "", true
	case IntvalS:
		return strconv.FormatInt(Intval(v), 10), true
	case TextField:
		if v.K == Arr {
			return "", true
		}
		return SanitizeTextField(v.String()), true
	case HexColor:
		if v.K == Arr {
			return "", false
		}
		c, _ := SanitizeHexColor(v.String())
		return c, true
	case Number:
		return Value{K: Float, F: Floatval(v)}.String(), true
	case ColorVal:
		if v.K == Arr {
			return "", false
		}
		return colorval(v.String()), true
	}
	return v.String(), true
}

// validateBoolean is wp_validate_boolean().
func validateBoolean(v Value) bool {
	if v.K == String && strings.ToLower(v.S) == "false" {
		return false
	}
	return v.Truthy()
}

// colorval is easyFancyBox_Admin::colorval().
func colorval(s string) string {
	s = strings.TrimLeft(Trim(s), "#")
	if strings.HasPrefix(s, "rgb") {
		s = strings.NewReplacer("rgb(", "", "rgba(", "", ")", "").Replace(s)
		parts := strings.Split(s, ",")
		part := func(i int) Value {
			if i < len(parts) {
				return Str(parts[i])
			}
			return Value{}
		}
		channel := func(i int) string {
			if p := part(i); p.Truthy() {
				return strconv.FormatInt(Intval(p), 10)
			}
			return "0"
		}
		a := "0.6"
		if p := part(3); p.Truthy() {
			a = Value{K: Float, F: Floatval(p)}.String()
		}
		return "rgba(" + channel(0) + "," + channel(1) + "," + channel(2) + "," + a + ")"
	}
	if s != "" && strings.Trim(s, "0123456789abcdefABCDEF") == "" {
		if len(s) > 6 {
			s = s[:6]
		}
		return "#" + s
	}
	return ""
}

var (
	octet     = regexp.MustCompile(`(?i)%[a-f0-9]{2}`)
	textSpace = regexp.MustCompile(`[\r\n\t ]+`)
	spaceRuns = regexp.MustCompile(` +`)
)

// preKsesLessThan is wp_pre_kses_less_than(): a `<` that opens no tag,
// up to the next `<` or the end, escaped.
func preKsesLessThan(s string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(s, '<')
		if i < 0 {
			return b.String() + s
		}
		b.WriteString(s[:i])
		j := i + 1
		for j < len(s) && s[j] != '>' && s[j] != '<' {
			j++
		}
		if j < len(s) && s[j] == '>' {
			b.WriteString(s[i : j+1])
			s = s[j+1:]
			continue
		}
		b.WriteString(EscHTML(s[i:j]))
		s = s[j:]
	}
}

// SanitizeTextField is sanitize_text_field().
func SanitizeTextField(s string) string {
	if !utf8.ValidString(s) {
		return ""
	}
	if strings.Contains(s, "<") {
		s = strings.ReplaceAll(StripAllTags(preKsesLessThan(s)), "<\n", "&lt;\n")
	}
	s = Trim(textSpace.ReplaceAllLiteralString(s, " "))
	found := false
	for {
		m := octet.FindString(s)
		if m == "" {
			break
		}
		s, found = strings.ReplaceAll(s, m, ""), true
	}
	if found {
		s = Trim(spaceRuns.ReplaceAllLiteralString(s, " "))
	}
	return s
}
