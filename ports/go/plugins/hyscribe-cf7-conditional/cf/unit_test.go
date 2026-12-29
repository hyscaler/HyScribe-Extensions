// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

import (
	"math"
	"strings"
	"testing"
)

func TestValues(t *testing.T) {
	for _, c := range []struct {
		v      Value
		truthy bool
		text   string
		n      int64
	}{
		{Value{}, false, "", 0},
		{Value{K: Bool, B: true}, true, "1", 1},
		{Value{K: Bool}, false, "", 0},
		{IntV(0), false, "0", 0},
		{Value{K: Float, F: 0.5}, true, "0.5", 0},
		{Value{K: Float, F: 1e20}, true, "1.0E+20", 9223372036854775807},
		{Value{K: Float, F: -1e20}, true, "-1.0E+20", -9223372036854775808},
		{Value{K: Float, F: 1.5e-7}, true, "1.5E-7", 0},
		{Str("12abc"), true, "12abc", 12},
		{Str(" -3.9e1x"), true, " -3.9e1x", -39},
		{Str("99999999999999999999"), true, "99999999999999999999", 9223372036854775807},
		{Str("-99999999999999999999"), true, "-99999999999999999999", -9223372036854775808},
		{Str("-"), true, "-", 0},
		{Str("1e+"), true, "1e+", 1},
		{Str("1e999"), true, "1e999", 0},
		{ArrV(NewArray()), false, "Array", 0},
	} {
		if c.v.Truthy() != c.truthy || c.v.String() != c.text || Intval(c.v) != c.n {
			t.Errorf("%v: %v %q %d", c.v, c.v.Truthy(), c.v.String(), Intval(c.v))
		}
	}
	var none *Array
	if none.Len() != 0 || none.Values() != nil {
		t.Error("a nil array")
	}
	a := NewArray()
	a.Set("007", Str("x"))
	a.Set("7", Str("y"))
	a.Set("-0", Str("z"))
	if got, _ := EncodeJSON(ArrV(a)); got != `{"007":"x","7":"y","-0":"z"}` {
		t.Errorf("got %s", got)
	}
}

func TestJSON(t *testing.T) {
	for in, want := range map[string]string{
		` {"a" : [1, -2.5e1, 0, true, false, null, "\"\\\/\b\f\n\r\t\u00e9\ud83d\ude00"]} `: `{"a":[1,-25,0,true,false,null,"\"\\\/\b\f\n\r\t\u00e9\ud83d\ude00"]}`,
		`[]`: `[]`, `{}`: `[]`, `[1.5,1e-7,1e20,0.0001]`: `[1.5,1.0e-7,1.0e+20,0.0001]`,
		`99999999999999999999`: `1.0e+20`, `"\u0001<>"`: `"\u0001<>"`,
	} {
		v, ok := DecodeJSON(in)
		got, _ := EncodeJSON(v)
		if !ok || got != want {
			t.Errorf("%s: got %s %v", in, got, ok)
		}
	}
	for _, in := range []string{
		"", "[", "{", `{"a"}`, `{"a":}`, `{1:2}`, `{"a":1 "b"}`, `[1,]`, `"\x"`, `"\u12"`, `"\ud83d"`,
		`"\ud83dx"`, `"\ude00\ude00"`, `"\ud83d\u0041"`, "\"\x01\"", `"`, `"\`, `-`, `01`, `1.`, `1e`, `nul`,
		"\xff", `[1] 2`, strings.Repeat("[", 600),
	} {
		if _, ok := DecodeJSON(in); ok {
			t.Errorf("%q decoded", in)
		}
	}
	for _, v := range []Value{Str("\xff"), {K: Float, F: math.Inf(1)}, nested(600), keyed("\xff"), listOf(Str("\xff"))} {
		if _, ok := EncodeJSON(v); ok {
			t.Errorf("%v encoded", v)
		}
	}
	if got, _ := EncodeJSON(Str("\U0001F600\x7f")); got != `"\ud83d\ude00`+"\x7f\"" {
		t.Errorf("got %s", got)
	}
}

func nested(depth int) Value {
	v := ArrV(NewArray())
	for i := 0; i < depth; i++ {
		v = listOf(v)
	}
	return v
}

func listOf(v Value) Value {
	a := NewArray()
	a.Append(v)
	return ArrV(a)
}

func keyed(key string) Value {
	a := NewArray()
	a.Set(key, Str("x"))
	return ArrV(a)
}
func TestEscaping(t *testing.T) {
	for in, want := range map[string]string{
		`a<b>"c"'d'`:                  "a&lt;b&gt;&quot;c&quot;&#039;d&#039;",
		"&amp; &foo; &apos; & &copy;": "&amp; &amp;foo; &amp;apos; &amp; &copy;",
		"&#39; &#x41; &#X41; &#0; &#xD800; &#12345678; &#+1; &#; &#x;": "&#039; &#x41; &#x41; &amp;#0; &amp;#xD800; &amp;#12345678; &amp;#+1; &amp;#; &amp;#x;",
		"\xff":  "",
		"plain": "plain",
	} {
		if got := EscAttr(in); got != want {
			t.Errorf("%q: got %q", in, got)
		}
	}
	if EscHTML("<") != "&lt;" {
		t.Error(EscHTML("<"))
	}
}

func TestPostedValuesInTheMail(t *testing.T) {
	posted := NewArray()
	posted.Set("r_count", ArrV(NewArray()))
	if _, ok := (*Array)(nil).Get("x"); ok {
		t.Error("a nil array has no keys")
	}
	posted.Set("s_count", listOf(Str("x")))
	repeaters := NewArray()
	repeaters.Append(Str("r"))
	repeaters.Append(Str("s"))
	p := MailParser{Repeaters: ArrV(repeaters), Posted: posted, MaxRepeaters: func() int64 { return 2 }}
	if got := p.Parse("[r]a[/r][s]b[s:index][/s]"); got != "b1" {
		t.Errorf("got %q", got)
	}
	props := NewArray()
	props.Set("mail", Str("not an array"))
	mail := NewArray()
	mail.Set("body", listOf(Str("[/a] [b]")))
	props.Set("mail_2", ArrV(mail))
	p.StripMails(props)
	if got, _ := EncodeJSON(ArrV(props)); got != `{"mail":"not an array","mail_2":{"body":["[\/a][b]"]}}` {
		t.Errorf("got %s", got)
	}
	if among("a", Str("a")) || !among("1", listOf(IntV(1))) {
		t.Error("among")
	}
}

func TestPageSettingsOfOtherKinds(t *testing.T) {
	for _, c := range []struct {
		v    Value
		want bool
	}{{Value{K: Bool, B: true}, true}, {Value{K: Float, F: 1}, false}, {Str("yes"), true}, {ArrV(NewArray()), false}, {Value{}, false}} {
		if selected(c.v, "yes") != c.want {
			t.Errorf("%v", c.v)
		}
	}
	defaults := DefaultSettings()
	defaults.Delete("animation")
	page := SettingsPage(NewArray(), defaults, false, "", "")
	if !strings.Contains(page, `data-default-value="" name="wpcf7cf_options[animation]"`) ||
		strings.Contains(page, "Use animations while showing/hiding groups (Default") {
		t.Error(page)
	}
}

func TestTemplatesAndScansAtTheirEdges(t *testing.T) {
	fg := GroupsOf("[repeater r][/group][text a][/repeater][/repeater][group]")
	if fg.InHiddenGroup("a__1", map[string]bool{"r": true}) || fg.InHiddenGroup("b", map[string]bool{"r": true}) {
		t.Error("a field in no group is in none hidden")
	}
	for _, s := range []string{"[text", "[text\n", "[text a\nb]", "[text* ]", "[group\n"} {
		_ = FieldNames(s)
	}
	if got := noBreaks("a\u00a0\u200bb\u00a0c"); got != "a b c" {
		t.Error(got)
	}
	conditions, _ := DecodeJSON(`[{"if_field":"a","then_field":"g"},"x"]`)
	if got, _ := EncodeJSON(ArrV(Conditions(conditions))); got != `[{"then_field":"g","and_rules":[{"if_field":"a","operator":null,"if_value":null}]},"x"]` {
		t.Errorf("got %s", got)
	}
}

func TestEdgesOfValuesAndEscaping(t *testing.T) {
	for in, want := range map[string]string{
		"a & b":        "a &amp; b",
		"&#x110000; x": "&amp;#x110000; x",
		"&#1114112;":   "&amp;#1114112;",
	} {
		if got := EscHTML(in); got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
	for _, in := range []string{`{"\u12":1}`, `{"a"`, `{"a":1`, `[1`} {
		if _, ok := DecodeJSON(in); ok {
			t.Errorf("%s decoded", in)
		}
	}
	if got := (Value{K: Float, F: math.Inf(1)}).String() + (Value{K: Float, F: math.Inf(-1)}).String(); got != "INF-INF" {
		t.Error(got)
	}
}
