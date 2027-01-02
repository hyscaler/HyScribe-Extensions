// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"encoding/base64"
	"strconv"
	"strings"
	"testing"
)

// Each PHP function the port reimplements answers as PHP did.
func TestHelperGoldens(t *testing.T) {
	n := 0
	lines(t, "../tests/golden/helpers.jsonl.gz", func(line []byte) {
		n++
		m := DecodeJSON(string(line)).(*Map)
		text := func(key string) (any, bool) {
			if v, ok := m.Get(key + "64"); ok {
				b, err := base64.StdEncoding.DecodeString(Str(v))
				if err != nil {
					t.Fatal(err)
				}
				return string(b), true
			}
			return m.Get(key)
		}
		fn, _ := m.Get("fn")
		in, _ := text("in")
		want, _ := text("out")
		name := Str(fn)
		s := Str(in)
		var got any
		switch name {
		case "wptexturize":
			got = texturize(s)
		case "sanitize_text_field":
			got = SanitizeTextField(s)
		case "esc_html":
			got = EscHTML(s)
		case "esc_js":
			got = EscJS(s)
		case "decode":
			got = Decode(s)
		case "htmlentities":
			got = Htmlentities(s)
		case "specialchars_decode":
			got = SpecialcharsDecode(s)
		case "remove_accents":
			got = RemoveAccents(s)
		case "wp_strip_all_tags":
			got = StripAllTags(s)
		case "convert_chars":
			got = ConvertChars(s)
		case "the_title":
			got = TheTitle(s)
		case "widget_title":
			got = WidgetTitle(s)
		case "has_shortcode":
			got = HasShortcode(s, "toc")
		case "hex_value":
			got = HexValue(s, "#abcdef")
		case "string":
			got = Str(in)
		case "int":
			got = Number(Int(in))
			if IsArray(in) {
				got = Number(int64(len(Values(in))))
			}
		case "bool":
			got = Truthy(in)
		case "numeric":
			_, ok := number(in)
			if _, isBool := in.(bool); isBool || in == nil {
				ok = false
			}
			got = ok
		case "json":
			got = EncodeJSON(in)
		default:
			kind, arg, _ := strings.Cut(name, ":")
			switch kind {
			case "eq", "gt":
				b, _ := strconv.ParseFloat(arg, 64)
				got = compare(in, b) == 0
				if kind == "gt" {
					got = compare(in, b) > 0
				}
			case "anchor":
				flags, prefix, _ := strings.Cut(arg, ":")
				o := NewOptions("")
				o.Set("lowercase", flags[0] == 't')
				o.Set("hyphenate", flags[1] == 't')
				o.Set("fragment_prefix", prefix)
				pl := New(identity{}, o)
				pl.anchors = map[string]int{}
				element := "<h2>" + s + "</h2>"
				got = []any{pl.anchor(element), pl.anchor(element)}
			default:
				t.Fatalf("no such function: %s", name)
			}
		}
		if EncodeJSON(got) != EncodeJSON(want) {
			t.Errorf("%s(%q) = %s, want %s", name, s, EncodeJSON(got), EncodeJSON(want))
		}
	})
	if n < 1000 {
		t.Fatalf("only %d rows", n)
	}
}

// identity is a host whose wp_kses_post() changes nothing, for the prefixes
// the anchors are given.
type identity struct{ Host }

func (identity) KsesPost(s string) string { return s }
