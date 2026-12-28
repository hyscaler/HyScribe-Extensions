// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"crypto/md5"
	"encoding/hex"
	"math"
	"strings"
	"testing"
)

// restHost answers the settings routes' calls from a map of options, and
// marks each WordPress sanitizer's work so a test sees which ran.
type restHost struct {
	opts       map[string]Value
	failUpdate map[string]bool
	denied     bool
	actions    []string
	keyFilter  func(string) string
}

func newRestHost() *restHost {
	return &restHost{opts: map[string]Value{}, failUpdate: map[string]bool{}}
}

func (h *restHost) Call(name string, args ...Value) Value {
	s := func(i int) string { return args[i].String() }
	switch name {
	case "get_option":
		if v, ok := h.opts[s(0)]; ok {
			return v
		}
		if len(args) > 1 {
			return args[1]
		}
		return Value{K: Bool}
	case "update_option":
		if h.failUpdate[s(0)] {
			return Value{K: Bool}
		}
		if old, ok := h.opts[s(0)]; ok && Serialize(old) == Serialize(args[1]) {
			return Value{K: Bool}
		}
		h.opts[s(0)] = args[1]
		return Value{K: Bool, B: true}
	case "current_user_can":
		return Value{K: Bool, B: !h.denied && s(0) == "manage_options"}
	case "wp_verify_nonce":
		if s(0) == "good" && s(1) == "wp_rest" {
			return IntV(1)
		}
		return Value{K: Bool}
	case "sanitize_text_field":
		return Str(strings.TrimSpace(strings.ReplaceAll(s(0), "\t", " ")))
	case "esc_url":
		return Str("url(" + s(0) + ")&#038;")
	case "wp_kses_post":
		return Str(strings.ReplaceAll(s(0), "<script>", ""))
	}
	panic("unexpected call " + name)
}

func (h *restHost) Filter(hook string, v Value, args ...Value) Value {
	if hook == "sanitize_key" && h.keyFilter != nil {
		return Str(h.keyFilter(v.S))
	}
	return v
}

func (h *restHost) Action(hook string, args ...Value) string {
	a, _ := EncodeJSON(args[0])
	b, _ := EncodeJSON(args[1])
	h.actions = append(h.actions, hook+" "+a+" "+b)
	return ""
}

// js is JSON as a PHP value, decoded as the REST server decodes a body.
func js(t *testing.T, s string) Value {
	t.Helper()
	v, ok := DecodeJSON(s, true)
	if !ok {
		t.Fatalf("bad JSON %s", s)
	}
	return v
}

func enc(t *testing.T, v Value) string {
	t.Helper()
	s, ok := EncodeJSON(v)
	if !ok {
		t.Fatal("cannot encode")
	}
	return s
}

func md5hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestRestSanitizePatch(t *testing.T) {
	h := newRestHost()
	p := New(h)
	patch := js(t, `{
		"ht_ctc_chat_options": {
			"number": "+54 (0)11 2345", "pre_filled": "Hi", "call_to_action": " Chat ",
			"side_1": "middle", "side_2": "left", "side_1_value": "12", "cc": 5, "num": true,
			"nope": "x", "custom_url_d": null, "num_x": null, "url_target_d": ["a"],
			"display": {"home": "bad"}, "": "empty"
		},
		"ht_ctc_othersettings": {
			"hook_url": "http://e.test/a", "g_an_params": [null, {"key": "k", "value": 1}, "s", {"bad": 1}],
			"hook_v": {"x": "1", "-1": "2", "3": "c"}, "amp": 1.5, "aria": false, "zindex": {}
		},
		"ht_ctc_code_blocks": {"custom_css": "<script>a"},
		"ht_ctc_greetings_options": {"header_content": "&lt;b&gt;caf\u00e9 \u00a9<script>", "main_content": "", "g_header_image": 7},
		"ht_ctc_woo_options": {"woo_pre_filled": "x"},
		"ht_ctc_s1": "flat",
		"nope": {"a": 1},
		"5": {}
	}`)
	sanitized, rejected := p.SanitizePatch(patch)
	want := `{"ht_ctc_chat_options":{"number":"5490112345","pre_filled":"Hi","call_to_action":"Chat",` +
		`"side_2":"left","side_1_value":"12px","cc":"5","num":"1","custom_url_d":null},` +
		`"ht_ctc_othersettings":{"hook_url":"url(http:\/\/e.test\/a)&","g_an_params":{"1":{"key":"k","value":"1"}},` +
		`"hook_v":{"3":"c"},"amp":"1.5","aria":""},` +
		`"ht_ctc_code_blocks":{"custom_css":"a"},` +
		`"ht_ctc_greetings_options":{"header_content":"&lt;b&gt;caf&eacute; &copy;","main_content":"","g_header_image":""},` +
		`"ht_ctc_woo_options":{"woo_pre_filled":"x"}}`
	if got := enc(t, ArrV(sanitized)); got != want {
		t.Errorf("sanitized\n got %s\nwant %s", got, want)
	}
	wantRejected := `{"ht_ctc_chat_options":[{"path":["side_1"],"reason":"enum"},{"path":["nope"],"reason":"unknown"},` +
		`{"path":["num_x"],"reason":"unknown"},{"path":["url_target_d"],"reason":"type"},` +
		`{"path":["display","home"],"reason":"enum"},{"path":[""],"reason":"unknown"}],` +
		`"ht_ctc_othersettings":[{"path":["g_an_params","0"],"reason":"type"},{"path":["g_an_params","2"],"reason":"type"},` +
		`{"path":["g_an_params","3","bad"],"reason":"unknown"},{"path":["hook_v","x"],"reason":"unknown"},` +
		`{"path":["hook_v","-1"],"reason":"unknown"},{"path":["zindex"],"reason":"type"}],` +
		`"ht_ctc_s1":[{"path":[],"reason":"type"}],"nope":[{"path":[],"reason":"unknown"}],"5":[{"path":[],"reason":"unknown"}]}`
	if got := enc(t, ArrV(rejected)); got != wantRejected {
		t.Errorf("rejected\n got %s\nwant %s", got, wantRejected)
	}

	// A patch that is no array gives nothing.
	s, _ := p.SanitizePatch(js(t, `{"ht_ctc_group":{"call_to_action":"Hi","display":{}}}`))
	if got := enc(t, ArrV(s)); got != `{"ht_ctc_group":{"call_to_action":"Hi","display":[]}}` {
		t.Errorf("group: %s", got)
	}
	if s, r := p.SanitizePatch(Str("x")); s.Len() != 0 || r.Len() != 0 {
		t.Error("a string patch sanitized to something")
	}
	obj, _ := DecodeJSON(`{"ht_ctc_s1":{}}`, false)
	if s, r := p.SanitizePatch(obj); s.Len() != 0 || r.Len() != 0 {
		t.Error("an object patch sanitized to something")
	}
}

func TestRestSanitizeDepth(t *testing.T) {
	p := New(newRestHost())
	n := plain()
	value := Str("x")
	for i := 0; i < 14; i++ {
		n = list(n, nil)
		a := NewArray()
		a.Append(value)
		value = ArrV(a)
	}
	refs := NewArray()
	if _, kept := p.sanitizeNode(value, n, "k", nil, 1, refs); kept {
		t.Error("a value past the depth was kept")
	}
	if got := enc(t, ArrV(refs)); got != `[{"path":["0","0","0","0","0","0","0","0","0","0","0","0"],"reason":"depth"}]` {
		t.Errorf("depth: %s", got)
	}
}

func TestRestCSSSuffix(t *testing.T) {
	p := New(newRestHost())
	for _, c := range [][3]string{
		{"", "s5_img_width", "70px"}, {"", "other", ""}, {" ", "side_1_value", "0px"},
		{"12", "", "12px"}, {"1 0", "", "10px"}, {"1.5EM", "", "1.5em"}, {"-2.5%", "", "-2.5%"},
		{"3pt", "", "3px"}, {"abc", "", "0px"}, {"1.e", "", "0px"},
	} {
		if got := p.cssSuffix(c[0], c[1]); got != c[2] {
			t.Errorf("cssSuffix(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}

func TestRestIsNumeric(t *testing.T) {
	for s, want := range map[string]bool{
		"1": true, " 1 ": true, "+1": true, "-1.5": true, ".5": true, "5.": true, "1e5": true, "1E-5": true,
		"\v\f2\n": true, "": false, ".": false, "-": false, "1e": false, "1e+": false, "e5": false,
		"1x": false, "0x1A": false, "1 2": false,
	} {
		if IsNumeric(s) != want {
			t.Errorf("IsNumeric(%q) = %v", s, !want)
		}
	}
}

func TestRestHtmlentities(t *testing.T) {
	for in, want := range map[string]string{
		`<a href='x' title="y">é & © ∑ ☃</a>`: `&lt;a href=&#039;x&#039; title=&quot;y&quot;&gt;&eacute; &amp; &copy; &sum; ☃&lt;/a&gt;`,
		"\xff":             "\uFFFD",
		"\x80A":            "\uFFFDA",
		"\xc3":             "\uFFFD",
		"\xc3A":            "\uFFFDA",
		"\xc3\xc0":         "\uFFFD",
		"\xe2\x82":         "\uFFFD",
		"\xe2\x82A":        "\uFFFDA",
		"\xe2A":            "\uFFFDA",
		"\xe2\xc0\xc0":     "\uFFFD",
		"\xe0\x80\x80":     "\uFFFD",
		"\xed\xa0\x80":     "\uFFFD",
		"\xf0\x9f\x98\x80": "\xf0\x9f\x98\x80",
		"\xf0\x9f\x98":     "\uFFFD",
		"\xf0\x9f\x98A":    "\uFFFDA",
		"\xf0\x9fA":        "\uFFFDA",
		"\xf0A":            "\uFFFDA",
		"\xf4\x90\x80\x80": "\uFFFD",
		"\xf5":             "\uFFFD",
	} {
		if got := Htmlentities(in); got != want {
			t.Errorf("Htmlentities(%q) = %q, want %q", in, got, want)
		}
	}
	// The table is one to one, so every character has one name.
	names := map[string]bool{}
	for name, char := range html401 {
		if name[0] != '#' && names[char] {
			t.Errorf("two names for %q", char)
		}
		names[char] = true
	}
}

func TestRestSanitizeKey(t *testing.T) {
	h := newRestHost()
	p := New(h)
	if got := p.SanitizeKey(Str("Chat-Options_2!é\u212a")); got != "chat-options_2" {
		t.Errorf("key: %q", got)
	}
	if got := p.SanitizeKey(ArrV(NewArray())); got != "" {
		t.Errorf("array key: %q", got)
	}
	h.keyFilter = func(s string) string { return s + "-f" }
	if got := p.SanitizeKey(IntV(7)); got != "7-f" {
		t.Errorf("filtered key: %q", got)
	}
}

func TestRestCheckAccess(t *testing.T) {
	h := newRestHost()
	p := New(h)
	for _, c := range []struct {
		nonce  string
		ok     bool
		status int
		body   string
	}{
		{"good", true, 0, ""},
		{HostNonce, true, 0, ""},
		{"", false, 403, `{"code":"invalid_nonce","message":"Invalid or missing nonce.","data":{"status":403}}`},
		{"0", false, 403, `{"code":"invalid_nonce","message":"Invalid or missing nonce.","data":{"status":403}}`},
		{"bad", false, 403, `{"code":"invalid_nonce","message":"Invalid or missing nonce.","data":{"status":403}}`},
	} {
		ok, status, body := p.CheckAccess(c.nonce)
		if ok != c.ok || status != c.status || body != c.body {
			t.Errorf("CheckAccess(%q) = %v %d %s", c.nonce, ok, status, body)
		}
	}
	h.denied = true
	if ok, status, body := p.CheckAccess("good"); ok || status != 403 ||
		body != `{"code":"forbidden","message":"You do not have permission.","data":{"status":403}}` {
		t.Errorf("denied: %v %d %s", ok, status, body)
	}
}

func TestRestValidateSaveParams(t *testing.T) {
	for _, c := range []struct{ params, status, body string }{
		{`{"patch":{"ht_ctc_s1":{}},"base":{"ht_ctc_s1":"x"}}`, "", ""},
		{`{"patch":{"ht_ctc_s1":{}}}`, "", ""},
		{`{"base":{}}`, "400", `{"code":"rest_missing_callback_param","message":"Missing parameter(s): patch","data":{"status":400,"params":["patch"]}}`},
		{`{"patch":null}`, "400", `{"code":"rest_missing_callback_param","message":"Missing parameter(s): patch","data":{"status":400,"params":["patch"]}}`},
		{`{"patch":"x"}`, "400", `{"code":"rest_invalid_param","message":"Invalid parameter(s): patch","data":{"status":400,` +
			`"params":{"patch":"The settings payload must be an object\/array."},` +
			`"details":{"patch":{"code":"invalid_data","message":"The settings payload must be an object\/array.","data":null}}}}`},
		{`{"patch":{"ht_ctc_s1":{},"<b>":{}},"base":"x"}`, "400", `{"code":"rest_invalid_param","message":"Invalid parameter(s): patch, base","data":{"status":400,` +
			`"params":{"patch":"Invalid settings group: &lt;b&gt;","base":"Invalid parameter."},` +
			`"details":{"patch":{"code":"invalid_group","message":"Invalid settings group: &lt;b&gt;","data":{"status":400}}}}}`},
		{`{"patch":[1],"base":3}`, "400", `{"code":"rest_invalid_param","message":"Invalid parameter(s): patch, base","data":{"status":400,` +
			`"params":{"patch":"Invalid settings group: 0","base":"Invalid parameter."},` +
			`"details":{"patch":{"code":"invalid_group","message":"Invalid settings group: 0","data":{"status":400}}}}}`},
		{`{"patch":{},"base":3}`, "400", `{"code":"rest_invalid_param","message":"Invalid parameter(s): base","data":{"status":400,` +
			`"params":{"base":"Invalid parameter."},"details":[]}}`},
	} {
		ok, status, body := ValidateSaveParams(js(t, c.params).A)
		if ok != (c.status == "") || body != c.body || c.status != "" && itoa(status) != c.status {
			t.Errorf("%s: %v %d\n got %s\nwant %s", c.params, ok, status, body, c.body)
		}
	}
}

func TestRestSaveRefusals(t *testing.T) {
	h := newRestHost()
	p := New(h)
	if status, body := p.SaveSettings(js(t, `{"patch":"x"}`).A); status != 400 ||
		body != `{"code":"invalid_data","message":"The patch must be an object\/array.","data":{"status":400}}` {
		t.Errorf("not an array: %d %s", status, body)
	}
	h.denied = true
	if status, body := p.SaveSettings(js(t, `{"patch":{}}`).A); status != 403 ||
		body != `{"code":"forbidden","message":"You do not have permission.","data":{"status":403}}` {
		t.Errorf("denied: %d %s", status, body)
	}
}

func TestRestSaveSeedsDefaults(t *testing.T) {
	h := newRestHost()
	p := New(h)
	status, body := p.SaveSettings(js(t, `{"patch":{"ht_ctc_s2":{"cta_type":"show"}},"base":"x"}`).A)
	stored := `{"s2_img_size":"50px","cta_type":"show","cta_textcolor":"#ffffff","cta_bgcolor":"#25D366","cta_font_size":"15px"}`
	want := `{"success":true,"message":"Settings saved successfully.","saved_groups":["ht_ctc_s2"],"removed":[],` +
		`"settings":{"ht_ctc_s2":` + stored + `},"rejected":[],"revisions":{"ht_ctc_s2":"` + p.Revision("ht_ctc_s2") + `"}}`
	if status != 200 || body != want {
		t.Errorf("save: %d\n got %s\nwant %s", status, body, want)
	}
	defaults := strings.Replace(stored, `"show"`, `"hover"`, 1)
	if len(h.actions) != 1 || h.actions[0] != `ht_ctc_ah_admin_after_save_settings {"ht_ctc_s2":`+stored+`} {"ht_ctc_s2":`+defaults+`}` {
		t.Errorf("actions: %q", h.actions)
	}

	// The same patch again changes nothing: saved, and no action.
	status, body = p.SaveSettings(js(t, `{"patch":{"ht_ctc_s2":{"cta_type":"show"}}}`).A)
	if status != 200 || !strings.Contains(body, `"saved_groups":["ht_ctc_s2"]`) || len(h.actions) != 1 {
		t.Errorf("unchanged: %d %s %q", status, body, h.actions)
	}
}

func TestRestSaveEmptyGroupsAndDeletions(t *testing.T) {
	h := newRestHost()
	h.opts["ht_ctc_chat_options"] = js(t, `{"cc":"1","display":{"home":"show","posts":"hide"},"x":"kept"}`)
	h.opts["ht_ctc_othersettings"] = js(t, `{"g_an_params":[{"key":"a","value":"b"},{"key":"c","value":"d"}],"amp":"1"}`)
	h.opts["ht_ctc_s1"] = js(t, `{"s1_add_icon":"1"}`)
	p := New(h)
	_, body := p.SaveSettings(js(t, `{"patch":{
		"ht_ctc_chat_options":{"cc":null,"display":{"home":null,"pages":"g"},"num":"2"},
		"ht_ctc_othersettings":{"g_an_params":[{"key":"z","value":"y"}],"amp":null,"aria":null},
		"ht_ctc_code_blocks":{"nope":"x"},
		"ht_ctc_s1":{"nope":"x"}
	},"base":{"ht_ctc_chat_options":3}}`).A)
	got := js(t, body).A
	check := func(key, want string) {
		t.Helper()
		v, _ := got.Get(key)
		if s := enc(t, v); s != want {
			t.Errorf("%s\n got %s\nwant %s", key, s, want)
		}
	}
	check("saved_groups", `["ht_ctc_chat_options","ht_ctc_othersettings"]`)
	check("removed", `{"ht_ctc_chat_options":["cc","display[home]"],"ht_ctc_othersettings":["amp"]}`)
	check("settings", `{"ht_ctc_chat_options":{"display":{"posts":"hide","pages":"g"},"x":"kept","num":"2"},`+
		`"ht_ctc_othersettings":{"g_an_params":[{"key":"z","value":"y"}]},"ht_ctc_code_blocks":[],"ht_ctc_s1":{"s1_add_icon":"1"}}`)
	check("rejected", `{"ht_ctc_code_blocks":[{"path":["nope"],"reason":"unknown"}],"ht_ctc_s1":[{"path":["nope"],"reason":"unknown"}]}`)
	revisions, _ := got.Get("revisions")
	for _, g := range []string{"ht_ctc_chat_options", "ht_ctc_othersettings", "ht_ctc_code_blocks", "ht_ctc_s1"} {
		if r, _ := revisions.A.Get(g); r.S != p.Revision(g) {
			t.Errorf("revision of %s: %q", g, r.S)
		}
	}
	if r, _ := revisions.A.Get("ht_ctc_code_blocks"); r.S != md5hex("N;") {
		t.Errorf("revision of an option not stored: %s", r.S)
	}
}

func TestRestSaveConflict(t *testing.T) {
	h := newRestHost()
	h.opts["ht_ctc_s1"] = js(t, `{"s1_add_icon":"1"}`)
	h.opts["ht_ctc_s4"] = Str("junk")
	p := New(h)
	r1, r4 := p.Revision("ht_ctc_s1"), p.Revision("ht_ctc_s4")
	if r1 != md5hex(`a:1:{s:11:"s1_add_icon";s:1:"1";}`) {
		t.Errorf("revision: %s", r1)
	}
	params := js(t, `{"patch":{"ht_ctc_s1":{"s1_add_icon":"2"},"ht_ctc_s4":{"s4_img_size":"3"},"ht_ctc_s5":{"s5_line_1":"a"}},`+
		`"base":{"ht_ctc_s1":"old","ht_ctc_s4":"old","ht_ctc_s5":"`+p.Revision("ht_ctc_s5")+`"}}`).A
	status, body := p.SaveSettings(params)
	want := `{"code":"settings_conflict","message":"These settings were changed somewhere else since this page loaded.",` +
		`"data":{"status":409,"conflicts":["ht_ctc_s1","ht_ctc_s4"],"settings":{"ht_ctc_s1":{"s1_add_icon":"1"},"ht_ctc_s4":[]},` +
		`"revisions":{"ht_ctc_s1":"` + r1 + `","ht_ctc_s4":"` + r4 + `"}}}`
	if status != 409 || body != want {
		t.Errorf("conflict: %d\n got %s\nwant %s", status, body, want)
	}
	if _, ok := h.opts["ht_ctc_s5"]; ok {
		t.Error("a conflict saved a group")
	}

	// With the revisions the page has now, it saves.
	params.Set("base", js(t, `{"ht_ctc_s1":"`+r1+`","ht_ctc_s4":"`+r4+`"}`))
	if status, _ := p.SaveSettings(params); status != 200 {
		t.Errorf("after the conflict: %d", status)
	}
}

func TestRestSaveFailures(t *testing.T) {
	// A group that cannot be seeded stops the save.
	h := newRestHost()
	h.failUpdate["ht_ctc_s1"] = true
	h.failUpdate["ht_ctc_s2"] = true
	p := New(h)
	status, body := p.SaveSettings(js(t, `{"patch":{"ht_ctc_s1":{"s1_add_icon":"2"},"ht_ctc_code_blocks":{"custom_css":"a"},"ht_ctc_s2":{"cta_type":"show"}}}`).A)
	if status != 500 || body != `{"code":"save_failed","message":"Could not save settings for: ht_ctc_s1, ht_ctc_s2","data":{"status":500}}` {
		t.Errorf("unseeded: %d %s", status, body)
	}
	if _, ok := h.opts["ht_ctc_code_blocks"]; ok {
		t.Error("a group without defaults was seeded")
	}

	// A stored group whose update fails is reported with those saved.
	h = newRestHost()
	h.opts["ht_ctc_s1"] = Str("junk")
	h.failUpdate["ht_ctc_s1"] = true
	p = New(h)
	status, body = p.SaveSettings(js(t, `{"patch":{"ht_ctc_s1":{"s1_add_icon":"2"},"ht_ctc_s2":{"cta_type":"show"},"x":1}}`).A)
	want := `{"code":"save_failed","message":"Could not save settings for: ht_ctc_s1","data":{"status":500,` +
		`"failed":["ht_ctc_s1"],"saved_groups":["ht_ctc_s2"],"settings":{"ht_ctc_s2":` + enc(t, h.opts["ht_ctc_s2"]) + `},` +
		`"rejected":{"x":[{"path":[],"reason":"unknown"}]},"revisions":{"ht_ctc_s2":"` + p.Revision("ht_ctc_s2") + `"}}}`
	if status != 500 || body != want {
		t.Errorf("failed with saved: %d\n got %s\nwant %s", status, body, want)
	}

	// With nothing saved, the error has no rejections.
	status, body = p.SaveSettings(js(t, `{"patch":{"ht_ctc_s1":{"s1_add_icon":"2"},"x":1}}`).A)
	if status != 500 || body != `{"code":"save_failed","message":"Could not save settings for: ht_ctc_s1","data":{"status":500,`+
		`"failed":["ht_ctc_s1"],"saved_groups":[],"settings":[]}}` {
		t.Errorf("all failed: %d %s", status, body)
	}
}

func TestRestUpdateGroupUnchanged(t *testing.T) {
	h := newRestHost()
	h.opts["g"] = js(t, `{"a":"1"}`)
	h.failUpdate["g"] = true
	p := New(h)
	if !p.updateGroup("g", js(t, `{"a":"1"}`)) {
		t.Error("an unchanged value did not count as saved")
	}
	if p.updateGroup("g", js(t, `{"a":"2"}`)) {
		t.Error("a failed update counted as saved")
	}
	h.opts["g"] = Value{K: Float, F: math.NaN()}
	if p.updateGroup("g", ArrV(NewArray())) {
		t.Error("an array equalled a float")
	}
}

func TestRestMergeDepth(t *testing.T) {
	deep := func(leaf Value) *Array {
		v := leaf
		for i := 0; i < 18; i++ {
			a := NewArray()
			a.Set("k", v)
			v = ArrV(a)
		}
		return v.A
	}
	existing := deep(Str("old"))
	var applied []string
	merged := applyPatch(existing, deep(Value{}), nil, &applied)
	if len(applied) != 0 || enc(t, ArrV(merged)) != enc(t, ArrV(existing)) {
		t.Errorf("a deletion past the depth applied: %q", applied)
	}
	merged = applyPatch(NewArray(), deep(Str("new")), nil, &applied)
	if got := enc(t, ArrV(merged)); got != `[]` {
		t.Errorf("a merge past the depth: %s", got)
	}
	if got := mergeRecursive(Str("x"), deep(Str("v")), nil, make([]string, 16)); got.Len() != 0 {
		t.Error("a merge past the depth merged")
	}
	// A scalar where the patch has an array is replaced.
	got := applyPatch(js(t, `{"a":"x","b":[1]}`).A, js(t, `{"a":{"c":"d"},"b":{"0":null}}`).A, nil, &applied)
	if s := enc(t, ArrV(got)); s != `{"a":{"c":"d"},"b":[]}` {
		t.Errorf("replace: %s %q", s, applied)
	}
}

func TestRestGetFields(t *testing.T) {
	recorded := map[string]string{
		"chat-options": `[{"id":"a"}]`, "share": `{"k":1}`, "empty": `[]`, "broken": `[`, "flat": `"x"`,
	}
	fields := func(g string) (string, bool) { s, ok := recorded[g]; return s, ok }
	h := newRestHost()
	p := New(h)
	invalid := `{"code":"invalid_group","message":"Invalid group","data":{"status":400}}`
	for _, c := range []struct{ params, body string }{
		{`{"group":"Chat-Options"}`, `{"success":true,"fields":[{"id":"a"}]}`},
		{`{"group":"chat-options,share"}`, `{"success":true,"fields":[{"id":"a"}]}`},
		{`{"group":"share","groups":""}`, `{"success":true,"fields":{"k":1}}`},
		{`{}`, invalid},
		{`{"group":"!!"}`, invalid},
		{`{"group":"empty"}`, invalid},
		{`{"group":"broken"}`, invalid},
		{`{"group":"flat"}`, invalid},
		{`{"group":"unknown,chat-options"}`, invalid},
		{`{"groups":"chat-options,unknown,share,chat-options,empty"}`, `{"success":true,"groups":{"chat_options":[{"id":"a"}],"share":{"k":1}}}`},
		{`{"groups":["share",["x"],null,"--chat--options--"]}`, `{"success":true,"groups":{"share":{"k":1},"chat_options":[{"id":"a"}]}}`},
		{`{"groups":"unknown,empty"}`, invalid},
		{`{"groups":false}`, invalid},
	} {
		status, body := p.GetFields(js(t, c.params).A, fields)
		if body != c.body || status != map[bool]int{true: 200, false: 400}[c.body != invalid] {
			t.Errorf("%s: %d\n got %s\nwant %s", c.params, status, body, c.body)
		}
	}
	h.denied = true
	if status, body := p.GetFields(NewArray(), fields); status != 403 || !strings.Contains(body, `"forbidden"`) {
		t.Errorf("denied: %d %s", status, body)
	}
}

func TestRestRequestedGroups(t *testing.T) {
	p := New(newRestHost())
	var names []string
	for i := 0; i < 30; i++ {
		names = append(names, "g"+itoa(i))
	}
	params := NewArray()
	params.Set("groups", Str(strings.Join(names, ",")))
	if got := p.RequestedGroups(params); len(got) != 25 || got[24] != "g24" {
		t.Errorf("cap: %q", got)
	}
	params = js(t, `{"group":["a"]}`).A
	if got := p.RequestedGroups(params); len(got) != 1 || got[0] != "array" {
		t.Errorf("array group: %q", got)
	}
	params = js(t, `{"groups":12}`).A
	if got := p.RequestedGroups(params); len(got) != 1 || got[0] != "12" {
		t.Errorf("number groups: %q", got)
	}
}

func TestRestFieldsParams(t *testing.T) {
	p := New(newRestHost())
	in := js(t, `{"group":" a\tb ","groups":["x"],"other":[1]}`).A
	if got := enc(t, ArrV(p.FieldsParams(in))); got != `{"group":"a b","groups":"","other":[1]}` {
		t.Errorf("params: %s", got)
	}
	in = js(t, `{"groups":null,"group":7}`).A
	if got := enc(t, ArrV(p.FieldsParams(in))); got != `{"groups":null,"group":"7"}` {
		t.Errorf("params: %s", got)
	}
}

func TestRestHelpers(t *testing.T) {
	if g := GroupNames(); len(g) != 23 || g[0] != "ht_ctc_chat_options" || g[22] != "ht_ctc_share" {
		t.Errorf("groups: %q", g)
	}
	g := GroupNames()
	g[0] = "x"
	if GroupNames()[0] != "ht_ctc_chat_options" {
		t.Error("GroupNames shares its slice")
	}
	if got := enc(t, ArrV(ListPaths("ht_ctc_othersettings"))); got != `[["g_an_params"],["gtm_params"],["pixel_params"],["hook_v"]]` {
		t.Errorf("list paths: %s", got)
	}
	if got := enc(t, ArrV(ListPaths("nope"))); got != `[]` {
		t.Errorf("list paths of no group: %s", got)
	}
	if got := enc(t, ArrV(ListPaths("ht_ctc_s1"))); got != `[]` {
		t.Errorf("list paths of a group without lists: %s", got)
	}
	if got := New(newRestHost()).Option("ht_ctc_code_blocks"); enc(t, got) != `[]` {
		t.Errorf("defaults of a group without any: %s", enc(t, got))
	}

	obj, _ := DecodeJSON(`{"k":"v","5":[true,false,null,1,-0.0,0.1,1e25]}`, false)
	for _, c := range []struct {
		v    Value
		want string
	}{
		{obj, `O:8:"stdClass":2:{s:1:"k";s:1:"v";s:1:"5";a:7:{i:0;b:1;i:1;b:0;i:2;N;i:3;i:1;i:4;d:-0;i:5;d:0.1;i:6;d:1.0E+25;}}`},
		{Value{K: Float, F: math.Inf(1)}, "d:INF;"},
		{Value{K: Float, F: math.Inf(-1)}, "d:-INF;"},
		{Value{K: Float, F: math.NaN()}, "d:NAN;"},
		{Str("é"), `s:2:"é";`},
	} {
		if got := Serialize(c.v); got != c.want {
			t.Errorf("Serialize = %s, want %s", got, c.want)
		}
	}

	if got := enc(t, normalize(obj)); got != `{"k":"v","5":[true,false,null,1,-0,0.1,1.0e+25]}` {
		t.Errorf("normalize: %s", got)
	}
	if n := normalize(obj); n.A.Object || !n.A.entries[1].key.IsInt {
		t.Error("normalize kept the object")
	}

	for _, c := range []struct {
		a, b string
		same bool
	}{
		{`{"a":[1,"2"]}`, `{"a":[1,"2"]}`, true},
		{`{"a":1,"b":2}`, `{"b":2,"a":1}`, false},
		{`{"a":1}`, `{"a":1,"b":2}`, false},
		{`[1]`, `[1.0]`, false},
		{`[1.5]`, `[1.5]`, true},
		{`[true]`, `[true]`, true},
		{`[null]`, `[null]`, true},
		{`["a"]`, `["b"]`, false},
	} {
		if identical(js(t, c.a), js(t, c.b)) != c.same {
			t.Errorf("identical(%s, %s) = %v", c.a, c.b, !c.same)
		}
	}
	if identical(obj, obj) {
		t.Error("an object was identical")
	}

	// Text that is not UTF-8 goes out with each bad sequence a `?`.
	bad := NewArray()
	bad.Set("k\xff", Str("a\xe2\x82b"))
	bad.Append(Str("ok"))
	bad.Append(IntV(2))
	bad.Object = true
	if got := restJSON(ArrV(bad)); got != `{"k?":"a?b","0":"ok","1":2}` {
		t.Errorf("restJSON: %s", got)
	}

	if status, body := (&WPError{Code: "c", Message: "m"}).Response(); status != 500 || body != `{"code":"c","message":"m","data":null}` {
		t.Errorf("no status: %d %s", status, body)
	}
	own := js(t, `{"success":false,"a":1}`).A
	if _, body := success(own); body != `{"success":false,"a":1}` {
		t.Errorf("own success: %s", body)
	}
}
