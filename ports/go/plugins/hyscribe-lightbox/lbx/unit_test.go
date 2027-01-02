// SPDX-License-Identifier: GPL-3.0-only

package lbx

import (
	"math"
	"strings"
	"testing"
)

// PHP's answers for the edges of the helpers the goldens do not reach.

func TestNumeric(t *testing.T) {
	for _, c := range []struct {
		in          string
		f           float64
		ok, integer bool
	}{
		{"12", 12, true, true}, {" 12 ", 12, true, true}, {"+5", 5, true, true}, {"-3", -3, true, true},
		{"1.5", 1.5, true, false}, {".5", 0.5, true, false}, {"5.", 5, true, false}, {"1e3", 1000, true, false},
		{"1e-400", 0, true, false}, {"99999999999999999999", 1e20, true, false},
		{"", 0, false, false}, {"abc", 0, false, false}, {".", 0, false, false}, {"-", 0, false, false},
		{"1e", 0, false, false}, {"0x1A", 0, false, false}, {"12px", 0, false, false},
	} {
		f, ok, integer := numeric(c.in)
		if f != c.f || ok != c.ok || integer != c.integer {
			t.Errorf("numeric(%q) = %v %v %v, want %v %v %v", c.in, f, ok, integer, c.f, c.ok, c.integer)
		}
	}
	if !IsNumeric(IntV(1)) || !IsNumeric(Value{K: Float, F: 1}) || IsNumeric(Value{K: Bool, B: true}) || IsNumeric(ArrV(&Array{})) {
		t.Error("IsNumeric of the other kinds")
	}
}

func TestLooseEq(t *testing.T) {
	for _, c := range []struct {
		v    Value
		s    string
		want bool
	}{
		{Value{}, "", true}, {Value{}, "0", false},
		{Value{K: Bool, B: true}, "1", true}, {Value{K: Bool}, "0", true}, {Value{K: Bool}, "a", false},
		{IntV(1), "1.0", true}, {IntV(1), "abc", false}, {IntV(1), "1", true},
		{Value{K: Float, F: 1.5}, "1.5", true}, {Value{K: Float, F: 1.5}, "x", false},
		{Str("1e1"), "10", true}, {Str("abc"), "abc", true}, {Str("abc"), "abd", false},
		{ArrV(&Array{}), "", false},
	} {
		if got := LooseEq(c.v, c.s); got != c.want {
			t.Errorf("LooseEq(%#v, %q) = %v", c.v, c.s, got)
		}
	}
}

func TestCasts(t *testing.T) {
	full := &Array{}
	full.Append(IntV(1))
	for _, c := range []struct {
		v Value
		f float64
		i int64
	}{
		{Str("1.5abc"), 1.5, 1}, {Str("abc"), 0, 0}, {Str(" 1e3"), 1000, 1000}, {Str("12px"), 12, 12},
		{Str("-2.9"), -2.9, -2}, {Value{K: Bool, B: true}, 1, 1}, {Value{K: Bool}, 0, 0},
		{IntV(3), 3, 3}, {Value{K: Float, F: 1.9}, 1.9, 1}, {Value{K: Float, F: -1.9}, -1.9, -1},
		{ArrV(&Array{}), 0, 0}, {ArrV(full), 1, 1}, {Value{}, 0, 0},
	} {
		if f := Floatval(c.v); f != c.f {
			t.Errorf("Floatval(%#v) = %v", c.v, f)
		}
		if i := Intval(c.v); i != c.i {
			t.Errorf("Intval(%#v) = %v", c.v, i)
		}
	}
	// A numeric string past the integers saturates; a float wraps.
	for in, want := range map[string]int64{"9999999999999999999": math.MaxInt64, "-9999999999999999999": math.MinInt64, "1e100": math.MaxInt64, "1e1000": 0} {
		if got := Intval(Str(in)); got != want {
			t.Errorf("Intval(%q) = %v", in, got)
		}
	}
	if Intval(Value{K: Float, F: math.NaN()}) != 0 || Intval(Value{K: Float, F: math.Inf(1)}) != 0 {
		t.Error("Intval of NAN or INF")
	}
}

func TestGreater(t *testing.T) {
	for _, c := range []struct {
		a, b Value
		want bool
	}{
		{IntV(2), Str("10"), false}, {Str("10"), IntV(2), true}, {Str("b"), Str("a"), true}, {Str("abc"), Str("abd"), false},
		{Value{}, Str(""), false}, {Str("a"), Value{}, true}, {Value{K: Bool, B: true}, Value{}, true},
		{IntV(5), Str("abc"), false}, {Value{K: Float, F: 1.5}, IntV(1), true}, {Value{}, IntV(1), false},
	} {
		if got := Greater(c.a, c.b); got != c.want {
			t.Errorf("Greater(%#v, %#v) = %v", c.a, c.b, got)
		}
	}
}

func TestJSON(t *testing.T) {
	v, ok := DecodeJSON(` [1, 2.5, -0.5e1, "a\u00e9\/\ud83d\ude00", true, false, null, {"k": "v"}, []] `, true)
	if !ok {
		t.Fatal("not decoded")
	}
	out, _ := EncodeJSON(v)
	if want := `[1,2.5,-5,"a\u00e9\/\ud83d\ude00",true,false,null,{"k":"v"},[]]`; out != want {
		t.Errorf("EncodeJSON = %s, want %s", out, want)
	}
	for _, bad := range []string{"", "[", "01", `{"a":1} x`, `"\x"`, `"\u12"`, "\xff", `{"a" 1}`, `[1,]`, "tru", `"a`, "-", "1.", "1e"} {
		if _, ok := DecodeJSON(bad, true); ok {
			t.Errorf("DecodeJSON(%q) decoded", bad)
		}
	}
	if _, ok := EncodeJSON(Str("\xff")); ok {
		t.Error("EncodeJSON of a string that is not UTF-8")
	}
	if obj, _ := DecodeJSON(`{}`, false); obj.K != Arr {
		t.Error("an empty object")
	}
	if s, _ := EncodeJSON(Str("\"\\\b\f\n\r\t\x01<")); s != `"\"\\\b\f\n\r\t\u0001<"` {
		t.Errorf("escapes: %s", s)
	}
}

func TestStrip(t *testing.T) {
	for in, want := range map[string]string{
		"<p>a</p><?php x ?>b<!-- c -->d":        "abd",
		"a < b":                                 "a < b",
		"x<br/>y":                               "xy",
		"a<b c='>'>d":                           "ad",
		"a<script>x</script>b<style>y</style>c": "abc",
		"<script>x</style>":                     "x",
		"<SCRIPT type=a>x</script>k":            "k",
		"<!DOCTYPE html>t":                      "t",
	} {
		if got := StripAllTags(in); got != want {
			t.Errorf("StripAllTags(%q) = %q, want %q", in, got, want)
		}
	}
	if got := StripAllTagsBreaks(" a\n\n b\t<i>c</i> "); got != "a b c" {
		t.Errorf("StripAllTagsBreaks = %q", got)
	}
}

func TestEscape(t *testing.T) {
	if got := EscHTML(`a & b &amp; <"'> &#039; &#x41;`); got != "a &amp; b &amp; &lt;&quot;&#039;&gt; &#039; &#x41;" {
		t.Errorf("EscHTML = %q", got)
	}
	if EscHTML("\xff") != "" {
		t.Error("EscHTML of text that is not UTF-8")
	}
}

func TestSanitizers(t *testing.T) {
	list := &Array{}
	list.Append(Str("a"))
	for _, c := range []struct {
		s    Sanitizer
		in   Value
		want string
		ok   bool
	}{
		{ValidateBoolean, Str("false"), "", true}, {ValidateBoolean, Str("FALSE"), "", true}, {ValidateBoolean, Str("0"), "", true},
		{ValidateBoolean, Str("1"), "1", true}, {ValidateBoolean, Str("yes"), "1", true},
		{IntvalS, Str("12px"), "12", true}, {IntvalS, Str("-4"), "-4", true},
		{Number, Str("1.50"), "1.5", true}, {Number, Str("abc"), "0", true},
		{TextField, Str(" a <b>x</b>\n "), "a x", true}, {TextField, ArrV(list), "", true},
		{HexColor, Str("#abc"), "#abc", true}, {HexColor, Str("zzz"), "", true}, {HexColor, ArrV(list), "", false},
		{ColorVal, ArrV(list), "", false}, {None, Str(" a "), " a ", true},
	} {
		got, ok := Sanitize(c.s, c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("Sanitize(%v, %#v) = %q %v, want %q %v", c.s, c.in, got, ok, c.want, c.ok)
		}
	}
}

func none(string) (Value, bool) { return Value{}, false }

func TestDebugVersions(t *testing.T) {
	p := Front(&Site{Opts: none, PluginURL: "http://x/", Debug: true, Time: 1767225600})
	found := false
	for _, a := range p.Assets {
		// DOMPurify is always its minified file.
		if strings.Contains(a.Src, ".min.") && a.Handle != "fancybox-purify" {
			t.Errorf("%s: a minified file under WP_DEBUG", a.Src)
		}
		if a.Ver != nil && *a.Ver == "1767225600" {
			found = true
		}
	}
	if !found {
		t.Error("no asset versioned with time() under WP_DEBUG")
	}
}

func TestSmallHelpers(t *testing.T) {
	opts := func(v string) Opts {
		return func(name string) (Value, bool) { return Str(v), name == "fancybox_scriptPriority" }
	}
	if Priority(opts("15")) != 15 || Priority(opts("abc")) != 10 || Priority(none) != 10 {
		t.Error("Priority")
	}
	if len(Uninstalled()) == 0 {
		t.Error("nothing to delete on uninstall")
	}
	if ucfirst("abc") != "Abc" || ucfirst("") != "" {
		t.Error("ucfirst")
	}
}

func TestStripTagsStates(t *testing.T) {
	for in, want := range map[string]string{
		"a<<b>>c":                   "ac",
		`<a href="x>y">z</a>`:       "z",
		`<a title='x"y'>t</a>`:      "t",
		"<?php f(a>b) ?>t":          "t",
		"<?xml version='1.0'?>t":    "t",
		"x<!-- a > b -->y":          "xy",
		"x<!DOCTYPE html>y":         "xy",
		"a\x00b":                    "ab",
		"a > b":                     "a > b",
		"<p>a</p":                   "a",
		"1 <2":                      "1 ",
		`x<!a "q>" b>y`:             "xy",
		"<?php echo \"a\\\"b\" ?>c": "c",
	} {
		if got := StripTags(in); got != want {
			t.Errorf("StripTags(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEntities(t *testing.T) {
	for in, want := range map[string]string{
		"&nbsp;": "&nbsp;", "&foo;": "&amp;foo;", "&#65;": "&#065;", "&#x41;": "&#x41;", "&#0;": "&amp;#0;",
		"&#xD800;": "&amp;#xD800;", "&#55296;": "&amp;#55296;", "&apos;": "&amp;apos;", "& x": "&amp; x", "&#12345678;": "&amp;#12345678;",
	} {
		if got := EscHTML(in); got != want {
			t.Errorf("EscHTML(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestJSONEdges(t *testing.T) {
	deep := func(n int) string { return strings.Repeat("[", n) + strings.Repeat("]", n) }
	// The depth counts a container's values as one more level, so 512
	// is already too deep, as json_decode()'s manual shows for depth 3.
	if _, ok := DecodeJSON(deep(511), true); !ok {
		t.Error("511 levels refused")
	}
	if _, ok := DecodeJSON(deep(512), true); ok {
		t.Error("512 levels decoded")
	}
	v, ok := DecodeJSON(`["\b\f\n\r\t\"\\\/", -0, 1E2, -1.5e-3, 12345678901234567890, {"a":{"b":[]}}]`, true)
	if !ok {
		t.Fatal("not decoded")
	}
	out, _ := EncodeJSON(v)
	if want := `["\b\f\n\r\t\"\\\/",0,100,-0.0015,1.2345678901234567e+19,{"a":{"b":[]}}]`; out != want {
		t.Errorf("EncodeJSON = %s, want %s", out, want)
	}
	if _, ok := DecodeJSON(`"\ud800"`, true); ok {
		t.Error("a lone surrogate decoded")
	}
	for f, want := range map[float64]string{1e20: "1.0e+20", 0.00001: "1.0e-5", 0.1: "0.1", -2.5: "-2.5"} {
		if got, _ := EncodeJSON(Value{K: Float, F: f}); got != want {
			t.Errorf("EncodeJSON(%v) = %s, want %s", f, got, want)
		}
	}
}

func TestStrings(t *testing.T) {
	for _, c := range []struct {
		v    Value
		s    string
		true bool
	}{
		{Str("0"), "0", false}, {Str(""), "", false}, {Str("0.0"), "0.0", true}, {Value{K: Float}, "0", false},
		{Value{K: Float, F: 0.1 + 0.2}, "0.3", true}, {Value{K: Float, F: 1e25}, "1.0E+25", true},
		{Value{K: Float, F: -1.5}, "-1.5", true}, {Value{K: Bool, B: true}, "1", true}, {Value{K: Bool}, "", false},
		{IntV(-7), "-7", true}, {ArrV(&Array{}), "Array", false}, {Value{}, "", false},
	} {
		if got := c.v.String(); got != c.s {
			t.Errorf("String(%#v) = %q, want %q", c.v, got, c.s)
		}
		if got := c.v.Truthy(); got != c.true {
			t.Errorf("Truthy(%#v) = %v", c.v, got)
		}
	}
	var nilArray *Array
	if nilArray.Len() != 0 || len(nilArray.Values()) != 0 {
		t.Error("a nil array")
	}
}
