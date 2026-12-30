// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import (
	"math"
	"strings"
	"testing"
)

func decoded(t *testing.T, s string) Value {
	t.Helper()
	v, ok := DecodeJSON(s)
	if !ok {
		t.Fatalf("not JSON: %s", s)
	}
	return v
}

func identity(s string) string { return s }

func TestDefaultsAndSkipMail(t *testing.T) {
	want := `{"activate":"0","hook_url":[],"send_mail":"0","custom_method":"POST","files_send_content":"0","add_to_library":"0","delete_files_after":"0","special_mail_tags":"","custom_headers":"","custom_body":"","error_mails":["a@example.test"],"accepted_statuses":[200,201,202,204,205]}`
	if got := jsonOf(t, ArrV(Defaults("a@example.test"))); got != want {
		t.Errorf("defaults %s", got)
	}
	if got := jsonOf(t, ArrV(FormProperties(Str("x"), "a@example.test"))); got != want {
		t.Errorf("a stored scalar %s", got)
	}
	props := FormProperties(decoded(t, `{"activate":"1","hook_url":["http://h.test/"],"send_mail":null}`), "")
	if got := SkipMail(Value{K: Bool}, props); got.K != Bool || !got.B {
		t.Errorf("skip %v", got)
	}
	props.Set("send_mail", Str("1"))
	if got := SkipMail(Value{K: Bool, B: true}, props); got.B {
		t.Errorf("sent %v", got)
	}
	props.Set("activate", Str("0"))
	if got := SkipMail(Str("given"), props); got.S != "given" {
		t.Errorf("off %v", got)
	}
}

func TestSave(t *testing.T) {
	current := FormProperties(decoded(t, `{"delete_files_after":"4"}`), "a@example.test")
	posted := decoded(t, `{
		"ctz-webhook-activate":"1","ctz-webhook-send_mail":["1"],"ctz-webhook-add_to_library":"yes",
		"ctz-webhook-hook_url":"http://h.test/[a]?x=[b]\n\n0\nhttp://h.test/'q'",
		"ctz-webhook-delete_files_after":["x"],"ctz-webhook-custom_method":"PUT",
		"ctz-webhook-special_mail_tags":"a\\b","ctz-webhook-custom_body":"{\"a\":\"\\\"q\\\"\"}",
		"ctz-webhook-error_mails":"a@example.test, bad,a@example.test, b@example.test",
		"ctz-webhook-accepted_statuses":"0, x"}`).A
	escaped := []string{}
	s := Sanitizers{Text: identity, Textarea: identity, URL: func(u string) string {
		escaped = append(escaped, u)
		return strings.ReplaceAll(u, "'", "")
	}}
	got := Save(posted, current, true, s)
	want := `{"activate":"1","hook_url":{"0":"http:\/\/h.test\/[a]?x=[b]","3":"http:\/\/h.test\/\\q\\"},"send_mail":"0","custom_method":"PUT","files_send_content":"0","add_to_library":"0","delete_files_after":"1","special_mail_tags":"a\\\\b","custom_headers":"","custom_body":"{\"a\":\"\\\"q\\\"\"}","error_mails":{"0":"a@example.test","3":" b@example.test"},"accepted_statuses":[200,201,202,204,205]}`
	if j := jsonOf(t, ArrV(got)); j != want {
		t.Errorf("save\n got %s\nwant %s", j, want)
	}
	if escaped[0] != "http://h.test/_____a_____?x=_____b_____" {
		t.Errorf("placeholders kept from esc_url_raw: %q", escaped)
	}
	editor := Save(posted, current, false, s)
	if v, _ := editor.Get("delete_files_after"); v.S != "4" {
		t.Errorf("an editor's save keeps delete_files_after: %v", v)
	}
	if got := jsonOf(t, ArrV(codeList("201, 201 ,-5, 3.7, 0"))); got != `{"0":201,"2":-5,"3":3}` {
		t.Errorf("codes %s", got)
	}
	if got := jsonOf(t, Stored(decoded(t, `{"a":"x\r\ny\rz\\","b":[1,"\r"],"c":true}`))); got != `{"a":"x\ny\nz\\\\","b":[1,"\n"],"c":true}` {
		t.Errorf("stored %s", got)
	}
}

func TestSpecials(t *testing.T) {
	sp := Specials{Tags: decoded(t, `{"_remote_ip":"1.2.3.4","_site_title":"Site","_post_id":""}`).A}
	for _, c := range []struct{ name, given, want, err string }{
		{"_remote_ip", "", "1.2.3.4", ""},
		{"wpcf7.remote_ip", "", "1.2.3.4", ""},
		{"_url", "", "", "The special mail-tag [_url] is not ported."},
		{"_post_title", "", "", ""},
		{"_site_title", "", "Site", ""},
		{"_user_login", "", "", "The special mail-tag [_user_login] is not ported."},
		{"your-name", "Ada", "Ada", ""},
	} {
		got, err := sp.Value(c.name, Str(c.given))
		if got.String() != c.want || (err != nil) != (c.err != "") || err != nil && err.Error() != c.err {
			t.Errorf("%s: %v %v", c.name, got, err)
		}
	}
	noPost := Specials{Tags: NewArray()}
	if _, err := noPost.Value("_post_title", Str("")); err == nil {
		t.Error("a post tag without the post's id")
	}
	if got, err := noPost.Value("_post_other", Str("g")); err != nil || got.S != "g" {
		t.Errorf("an unknown post tag %v %v", got, err)
	}
}

func TestSpecialData(t *testing.T) {
	props := decoded(t, `{"special_mail_tags":"[_raw_a.b key] [_raw_list] [_raw_none] [_raw_\n] [_raw_] [x y]"}`).A
	post := decoded(t, `{"a_b":"it's","list":["q\"",1],"none":null}`).A
	seen := []string{}
	data, err := SpecialData(props, post, func(name string, given Value) (Value, error) {
		seen = append(seen, name)
		return given, nil
	})
	if err != nil || jsonOf(t, ArrV(data)) != `{"key":"it\\'s","_raw_list":["q\\\"",1],"_raw_none":"","_raw_\n":"","_raw_":"","y":""}` {
		t.Errorf("data %s %v %q", jsonOf(t, ArrV(data)), err, seen)
	}
	if _, err := SpecialData(props, post, func(string, Value) (Value, error) { return Value{}, errNested }); err == nil {
		t.Error("the error of a tag")
	}
	if data, _ := SpecialData(NewArray(), post, nil); data.Len() != 0 {
		t.Error("no tags")
	}
}

func TestFormData(t *testing.T) {
	tags := Scan(`[select s "A|1" "B|2"] [checkbox c free_text "x|X" "other"] [radio r free_text "a" "b"] [text t webhook:alias] [text u webhook:] [checkbox d "p|P"]`)
	post := decoded(t, `{"s":"B","c":["x","other"],"c_free_text":"mine","r":"b","_wpcf7_free_text_r":"typed","t":"a\\b","d":"q"}`).A
	data, err := FormData(tags, post)
	if err != nil || jsonOf(t, ArrV(data)) != `{"s":"2","c":["X","mine"],"r":"typed","alias":"a\\b","u":"","d":"q"}` {
		t.Errorf("data %s %v", jsonOf(t, ArrV(data)), err)
	}
	for _, bad := range []string{`{"s":[["x"]]}`, `{"c":["x"],"c_free_text":["y"]}`, `{"s":"&amp;"}`, `{"c":["&amp;"]}`} {
		if _, err := FormData(tags, decoded(t, bad).A); err == nil {
			t.Errorf("%s collected", bad)
		}
	}
	if _, err := FormData(Scan(`[select s "&amp;|1"]`), decoded(t, `{"s":"x"}`).A); err == nil {
		t.Error("a choice with an entity")
	}
	merged := ArrayMerge(decoded(t, `{"a":1,"0":"x"}`).A, decoded(t, `{"a":2,"5":"y"}`).A)
	if got := jsonOf(t, ArrV(merged)); got != `{"a":2,"0":"x","1":"y"}` {
		t.Errorf("merged %s", got)
	}
}

func TestScrub(t *testing.T) {
	for in, want := range map[string]string{
		"ok é":             "ok é",
		"\xff\xc0\x80":     "\uFFFD\uFFFD\uFFFD",
		"\xe2\x82a":        "\uFFFDa",
		"\xe0\x80\x80":     "\uFFFD\uFFFD\uFFFD",
		"\xed\xa0\x80":     "\uFFFD\uFFFD\uFFFD",
		"\xf0\x9f\x98":     "\uFFFD",
		"\xf0\x80":         "\uFFFD\uFFFD",
		"\xf4\x90\x80\x80": "\uFFFD\uFFFD\uFFFD\uFFFD",
		"\xf0\x9f\x98\x80": "\U0001F600",
		"\xc2":             "\uFFFD",
	} {
		if got := Scrub(Str(in)).S; got != want {
			t.Errorf("%q: %q", in, got)
		}
	}
	a := decoded(t, `{"a":[1,"x"]}`)
	a.A.Values()[0].A.Append(Str("\xff"))
	if got := jsonOf(t, Scrub(a)); got != `{"a":[1,"x","\ufffd"]}` {
		t.Errorf("deep %s", got)
	}
}

func TestRequestEdges(t *testing.T) {
	data := decoded(t, `{"a":"x y","l":["1","2"],"n":null}`).A
	got := HookURL("http://h.test/[a]/[l]/[n]/[missing]/[a]", data, func(value, placeholder, key string) string {
		return value + "." + key
	})
	if got != "http://h.test/x+y.a/1%7C2.l/.n/.missing/x+y.a" {
		t.Errorf("hook %s", got)
	}
	inf := NewArray()
	inf.Set("x", Value{K: Float, F: math.Inf(1)})
	if _, f := Args(inf, Defaults(""), nil, "", nil); f == nil || f.Message != "Form data could not be encoded as JSON: Inf and NaN cannot be JSON encoded" {
		t.Errorf("INF encoded: %v", f)
	}
	body := Defaults("")
	body.Set("custom_body", Str(`{"x": [x]}`))
	if _, f := Args(inf, body, nil, "", nil); f == nil {
		t.Error("INF replaced")
	}
	body.Set("custom_headers", Str("X: [x]"))
	body.Set("custom_body", Str(""))
	if _, f := Args(data, body, nil, "", func(string, Value) (Value, error) { return Value{}, errNested }); f == nil || f.Message != errNested.Error() {
		t.Errorf("a refused tag in a header: %v", f)
	}
	args := NewArray()
	args.Set("method", Str("GET"))
	args.Set("body", Str("x"))
	if _, ok := URL("http://h.test/", args); ok {
		t.Error("a GET with a scalar body")
	}
	args.Set("body", Str(""))
	if u, ok := URL("http://h.test/", args); !ok || u != "http://h.test/" {
		t.Error("a GET with no body")
	}
	args.Set("method", Str("POST"))
	args.Set("body", ArrV(data))
	args.Set("timeout", IntV(99))
	args.Set("headers", decoded(t, `{"A":"1","B":" ","C":""}`))
	method, headers, sent, timeout := Outgoing(args)
	if method != "POST" || len(headers) != 1 || sent != "a=x+y&l%5B0%5D=1&l%5B1%5D=2" || timeout != 30 {
		t.Errorf("outgoing %s %v %q %d", method, headers, sent, timeout)
	}
	for _, c := range []struct {
		code     int64
		statuses string
		ok       bool
	}{{200, `[200]`, true}, {201, `["201"]`, true}, {404, `["x"]`, false}, {0, `["0x"]`, false}, {200, `"200"`, false}, {200, `[" 200"]`, true}, {200, `[200.0]`, true}, {200, `[true]`, true}} {
		if Accepted(c.code, decoded(t, c.statuses)) != c.ok {
			t.Errorf("%d in %s", c.code, c.statuses)
		}
	}
}

func TestFailures(t *testing.T) {
	r := &Response{Code: 500, Headers: [][2]string{{"x", "y"}}, Body: "b\xff"}
	f := Check(r, decoded(t, `{"method":"POST"}`).A, decoded(t, `[200]`))
	if got := jsonOf(t, ArrV(f.JSON())); got != `{"code":500,"message":"Webhook returned a error code.","data":{"request":{"method":"POST"},"result":{"headers":{"x":"y"},"body":"b?","response":{"code":500,"message":"Internal Server Error"}}}}` {
		t.Errorf("failure %s", got)
	}
	if got := jsonOf(t, ArrV(Failed("x").JSON())); got != `{"code":0,"message":"x","data":[]}` {
		t.Errorf("failure %s", got)
	}
	request := decoded(t, `{"headers":"x"}`).A
	_, body := Notification("1", "F", "S", "h", HTTPFailed("m", request))
	if !strings.Contains(body, "Request Headers:\n[\"x\"]\n") || !strings.Contains(body, "Request Body:\n[]\n") {
		t.Errorf("a request without a method %s", body)
	}
	if got := redacted(Value{}); got.A.Len() != 0 {
		t.Error("no headers")
	}
}

func TestHookHelpers(t *testing.T) {
	if FailureMessage(NewArray()) != "There was an error trying to send your message. Please try again later." {
		t.Error("default message")
	}
	if FailureMessage(decoded(t, `{"messages":{"mail_sent_ng":"Own"}}`).A) != "Own" {
		t.Error("the form's message")
	}
	if Absint(Str("-7")) != 7 || Absint(Str("x")) != 0 {
		t.Error("absint")
	}
	for in, want := range map[string]string{`{"nonce":"a","_ajax_nonce":"b"}`: "a", `{"_ajax_nonce":"b","_wpnonce":"c"}`: "b", `{"_wpnonce":"c"}`: "c", `{}`: ""} {
		if got := AjaxNonce(decoded(t, in).A, "nonce"); got != want {
			t.Errorf("%s: %s", in, got)
		}
	}
	if got := Notice(true, "x"); !strings.HasSuffix(got, "</strong>.</p></div>") {
		t.Error(got)
	}
	if got := Notice(false, "http://wp.test/wp-admin/plugins.php"); !strings.HasSuffix(got, `. <a href="http://wp.test/wp-admin/plugins.php">Do it now?</a></p></div>`) {
		t.Error(got)
	}
	if got := AdminL10n("http://t/"); !strings.HasPrefix(got, `{"templates_url":"http:\/\/t\/","groups":{"default":"Default"},"messages":{"open_docs":"This template has documentation.<br>Open in another tab?"`) {
		t.Error(got)
	}
}

func TestTextHelpers(t *testing.T) {
	if Slash("a'b\"c\\d\x00") != `a\'b\"c\\d\0` || Unslash(`a\'b\"c\\d\0e\`) != "a'b\"c\\d\x00e" {
		t.Errorf("%q %q", Slash("a'b\"c\\d\x00"), Unslash(`a\'b\"c\\d\0e\`))
	}
	for in, want := range map[string]string{
		"ＡＢＣ　 x\u00a0": "ABC x", "&amp;": "", "ｱ": "", "plain": "plain",
	} {
		got, ok := Canonical(in)
		if want == "" && ok || want != "" && got != want {
			t.Errorf("%q: %q %v", in, got, ok)
		}
	}
	if got := ControlsToSpace("a\r\n\tb\x7fc"); got != "a b c" {
		t.Errorf("%q", got)
	}
	if got := EscTextarea("<a>&amp;\xff"); got != "" {
		t.Errorf("%q", got)
	}
	if got := EscTextarea(`<a href="x">'&amp;`); got != "&lt;a href=&quot;x&quot;&gt;&#039;&amp;amp;" {
		t.Errorf("%q", got)
	}
	if !Scan(`[text a free_text]`)[0].HasOption("free_text") || Scan(`[text a]`)[0].HasOption("x") {
		t.Error("options")
	}
}
