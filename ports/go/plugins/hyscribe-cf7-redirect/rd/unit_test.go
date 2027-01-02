// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import (
	"math"
	"strings"
	"testing"
)

func TestLegacyTypesAndPriorities(t *testing.T) {
	a := func(id int64, kind string) Action {
		return Action{ID: id, Fields: map[string]string{"action_type": kind}}
	}
	got := Ordered([]Action{a(1, "redirect"), a(2, "send_mail"), a(3, "save_lead"), a(4, "fire_script"), a(5, "send to api"), a(6, "")})
	var ids []int64
	for _, x := range got {
		ids = append(ids, x.ID)
	}
	if want := []int64{3, 1, 2, 4, 5}; len(ids) != len(want) || ids[0] != 3 || ids[4] != 5 {
		t.Errorf("order %v, want %v", ids, want)
	}
	if got[2].Type() != "SendMail" || got[3].Type() != "FireScript" {
		t.Errorf("types %q %q", got[2].Type(), got[3].Type())
	}
}

func TestUnportedActionsAreLeftOut(t *testing.T) {
	p := &Plugin{Host: &fake{actions: []Action{{Fields: map[string]string{"action_type": "SendMail"}}}}}
	p.BeforeSendMail(`{"id":5}`, `{"posted_data":"none"}`)
	if got := p.FeedbackResponse(`{"status":"mail_sent"}`); got != `{"status":"mail_sent"}` {
		t.Errorf("got %s", got)
	}
	for _, response := range []string{`"text"`, `{`} {
		if got := p.FeedbackResponse(response); got != response {
			t.Errorf("%s: got %s", response, got)
		}
	}
	if (&Plugin{}).FeedbackResponse("x") != "x" {
		t.Error("no submission changed the response")
	}
	if field(Str("x"), "id").K != Null {
		t.Error("a field of a string")
	}
}

func TestMergeRenumbers(t *testing.T) {
	a, b := NewArray(), NewArray()
	a.Append(Str("x"))
	a.Set("k", Str("a"))
	b.Set("k", Str("b"))
	b.Append(Str("y"))
	got, _ := EncodeJSON(ArrV(ArrayMerge(a, b)))
	if got != `{"0":"x","k":"b","1":"y"}` {
		t.Errorf("got %s", got)
	}
}

func TestSettingsPage(t *testing.T) {
	actions := []Action{
		{ID: 1, Title: "To <thanks>", Fields: map[string]string{"action_type": "redirect", "action_status": "on", "wpcf7_id": "9", "page_id": "4"}},
		{ID: 2, Title: "Later", Fields: map[string]string{"action_type": "redirect", "wpcf7_id": "3", "external_url": "https://e.test/?a=1&b=2"}},
		{ID: 3, Title: "Trap", Fields: map[string]string{"action_type": "honeypot", "wpcf7_id": "9"}},
	}
	page := SettingsPage(Forms(actions, func(id int64) string { return map[int64]string{9: "Contact & more"}[id] }))
	for _, want := range []string{
		"<h2> <small>(3)</small></h2>", "<h2>Contact &amp; more <small>(9)</small></h2>",
		"<td>To &lt;thanks&gt;</td><td>redirect</td><td>Enabled</td><td><code>page_id</code>: 4</td>",
		"<td>Later</td><td>redirect</td><td>Disabled</td><td><code>external_url</code>: https://e.test/?a=1&amp;b=2</td>",
		"<td>Trap</td><td>honeypot</td><td>Disabled</td><td></td>",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("no %q in\n%s", want, page)
		}
	}
	if strings.Index(page, "(3)") > strings.Index(page, "(9)") {
		t.Error("forms out of order")
	}
	if !strings.Contains(SettingsPage(nil), "No form has an action.") {
		t.Error("an empty page")
	}
}

func TestAllowedScheme(t *testing.T) {
	for url, want := range map[string]bool{
		"https://e.test": true, "HTTP://e.test": true, "/a:b": true, "a/b:c": true, "x": true,
		"ftp://e.test": false, "java\nscript:x": false, "&#106;avascript:x": false,
		"1x:y": true, "a+b.c-d:y": false, "a_b:y": true, ":y": true,
	} {
		if got := AllowedScheme(url); got != want {
			t.Errorf("%q: got %v", url, got)
		}
	}
}

func TestParseStr(t *testing.T) {
	got, _ := EncodeJSON(ArrV(ParseStr("a=1&&%20b.c=%41+%zz%4&d[x]=2&e[=3&[f]=4&g%00h=5&=6&k")))
	if got != `{"a":"1","b_c":"A %zz%4","d":[],"e_":"3","g":"5","k":""}` {
		t.Errorf("got %s", got)
	}
}

func TestMultiply(t *testing.T) {
	for _, c := range []struct{ a, b, want string }{
		{"5", "3", "15"}, {" 2.5", "4 ", "10"}, {"1e2", "2", "200"}, {"7", "1x", "7"},
		{"9223372036854775807", "2", "1.844674407371E+19"}, {"-1", "-9223372036854775808", "9.2233720368548E+18"},
		{"0", "9223372036854775807", "0"}, {".5", "2", "1"}, {"1e400", "1", "INF"}, {"-1e400", "1", "-INF"},
		{"1e", "3", "3"}, {"99999999999999999999", "1", "1.0E+20"},
	} {
		got, ok := Multiply(Str(c.a), Str(c.b))
		if !ok || got.String() != c.want {
			t.Errorf("%s * %s: got %s %v", c.a, c.b, got.String(), ok)
		}
	}
	for _, c := range [][2]Value{{Str("x"), Str("1")}, {Str("."), Str("1")}, {Str("-"), Str("1")}, {ArrV(NewArray()), Str("1")}} {
		if _, ok := Multiply(c[0], c[1]); ok {
			t.Errorf("%v * %v multiplied", c[0], c[1])
		}
	}
}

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
	if Addslashes("a'\"\\\x00b") != `a\'\"\\\0b` {
		t.Error(Addslashes("a'\"\\\x00b"))
	}
}

func TestRedirectEdges(t *testing.T) {
	posted := NewArray()
	posted.Set("n", Str("x y"))
	list := NewArray()
	list.Append(listOf(Str(" a ")))
	list.Append(Str(" b"))
	posted.Set("l", ArrV(list))
	if got, ok := ReplaceTags("[l]|[n.]|[[n]|[n]]|[_raw_n]", posted); ok || got != "" {
		t.Errorf("a special tag: %q", got)
	}
	if got, _ := ReplaceTags("[l]|[[n]|[n]]|[x \"q|[\t", posted); got != "a, b|x y|x y|[x \"q|[\t" {
		t.Errorf("got %q", got)
	}
	if got, _ := ReplaceTags("[n\n]\n[n]", posted); got != "[n\n]\nx y" {
		t.Errorf("got %q", got)
	}
	p := &Plugin{Host: &fake{answers: NewArray()}}
	a := Action{Fields: map[string]string{"use_external_url": "on", "external_url": "[_site_url]", "page_id": "4"}}
	if got, _ := EncodeJSON(p.redirect(a, posted)); got != "[]" {
		t.Errorf("got %s", got)
	}
	a.Fields["use_external_url"] = ""
	a.Fields["page_id"] = ""
	if got, _ := EncodeJSON(p.redirect(a, posted)); got != "[]" {
		t.Errorf("got %s", got)
	}
}

func TestGMTIsWrittenOut(t *testing.T) {
	if got := gmt(`T \T \\T D\`); got != `\G\M\T \T \\\G\M\T D\` {
		t.Errorf("got %s", got)
	}
}

func TestOrderIDs(t *testing.T) {
	got := orderIDs("post[]=3&post[]=1&x=9&y[k]=4&post[]=5&z[a][b]=6&w[=7&[]=8&post[0]=2")
	want := []Value{Str("2"), Str("1"), Str("5"), Str("4"), ArrV(NewArray())}
	if jsonOf(t, listOfValues(got)) != jsonOf(t, listOfValues(want)) {
		t.Errorf("%s", jsonOf(t, listOfValues(got)))
	}
}

func listOfValues(vs []Value) Value {
	a := NewArray()
	for _, v := range vs {
		a.Append(v)
	}
	return ArrV(a)
}
