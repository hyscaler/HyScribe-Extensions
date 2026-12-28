// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// fuzzRestHost answers the settings routes' calls with fixed text work, so
// a fuzz run sees only the port's own code.
type fuzzRestHost struct{}

func (fuzzRestHost) Call(name string, args ...Value) Value {
	switch name {
	case "get_option":
		if len(args) > 1 {
			return args[1]
		}
		return Value{K: Bool}
	case "update_option", "current_user_can":
		return Value{K: Bool, B: true}
	}
	return Str(strings.TrimSpace(args[0].String()))
}

func (fuzzRestHost) Filter(_ string, v Value, _ ...Value) Value { return v }
func (fuzzRestHost) Action(string, ...Value) string             { return "" }

func FuzzSanitizePatch(f *testing.F) {
	for _, s := range []string{
		`{"ht_ctc_chat_options":{"number":"+1 234","display":{"home":"show","x":null},"side_1_value":"1.5em"}}`,
		`{"ht_ctc_othersettings":{"g_an_params":[{"key":"a","value":"b"},null,"x"],"hook_v":{"0":"a","b":"c"}}}`,
		`{"ht_ctc_greetings_options":{"header_content":"&lt;p&gt;\u00e9"},"nope":1,"5":[]}`,
		`[1,{"a":[[[[]]]]}]`,
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		patch, ok := DecodeJSON(s, true)
		if !ok {
			return
		}
		p := New(fuzzRestHost{})
		sanitized, rejected := p.SanitizePatch(patch)
		for i := 0; i < sanitized.Len(); i++ {
			k, v := sanitized.At(i)
			if !isGroup(k.String()) || !isArray(v) {
				t.Fatalf("kept %q as %v", k.String(), v)
			}
		}
		if _, ok := EncodeJSON(ArrV(rejected)); !ok {
			t.Fatal("rejections do not encode")
		}
		if status, _ := p.SaveSettings(func() *Array { a := NewArray(); a.Set("patch", patch); return a }()); status != 200 && status != 400 {
			t.Fatalf("save answered %d", status)
		}
	})
}

func FuzzRequestedGroups(f *testing.F) {
	for _, s := range []string{"chat-options", "a,b,,a", " X ,y-", "--a--,b..c", "\xff,\u212a"} {
		f.Add(s, false)
		f.Add(s, true)
	}
	f.Fuzz(func(t *testing.T, s string, batch bool) {
		params := NewArray()
		if batch {
			params.Set("groups", Str(s))
		} else {
			params.Set("group", Str(s))
		}
		p := New(fuzzRestHost{})
		groups := p.RequestedGroups(params)
		if len(groups) > maxGroupsPerRequest {
			t.Fatalf("%d groups", len(groups))
		}
		seen := map[string]bool{}
		for _, g := range groups {
			if g == "" || seen[g] || strings.Trim(g, "-_") != g {
				t.Fatalf("group %q", g)
			}
			for _, c := range []byte(g) {
				if !(c >= 'a' && c <= 'z' || isDigit(c) || c == '_' || c == '-') {
					t.Fatalf("group %q", g)
				}
			}
			seen[g] = true
		}
		p.GetFields(params, func(string) (string, bool) { return `[1]`, true })
	})
}

// textSeeds are inputs that reach the text parsers' edge cases.
var textSeeds = []string{"", "<b>x</b>", "a < b", "<!-- c", "<?php ?>", "&amp;&#x41;&#65;&nbsp;&bogus;", "\xff\xc3", "<pre>\n\n</pre>",
	"<blockquote>a\n\nb</blockquote>", "x\n\ny<br />\n", "%41%zz", "calc(1px + 2%);", "+1 (555) 000", "<script>a</script>", "1e3", " 0x1A "}

func FuzzText(f *testing.F) {
	for _, s := range textSeeds {
		f.Add(s)
	}
	p := New(fuzzRestHost{})
	f.Fuzz(func(t *testing.T, s string) {
		if out := StripTags(s); len(out) > len(s) {
			t.Fatalf("strip_tags grew %q to %q", s, out)
		}
		StripAllTags(s)
		if out := p.textarea(s); out != "" && !utf8.ValidString(out) {
			t.Fatalf("textarea of %q is not UTF-8", s)
		}
		if out := preKsesLessThan(s); strings.Count(out, "<") > strings.Count(s, "<") {
			t.Fatalf("wp_pre_kses_less_than added a tag opener to %q", s)
		}
		Wpautop(s)
		Decode(s, false)
		Decode(s, true)
		if out := Htmlentities(s); strings.ContainsAny(out, "<>\"'") {
			t.Fatalf("htmlentities left markup in %q", out)
		}
		if out := EscHTML(s); strings.ContainsAny(out, "<>\"'") {
			t.Fatalf("esc_html left markup in %q", out)
		}
		if out := specialcharsCompat(s); strings.ContainsAny(out, "<>\"") {
			t.Fatalf("htmlspecialchars left markup in %q", out)
		}
		Rawurlencode(s)
	})
}

func FuzzCSS(f *testing.F) {
	for _, s := range []string{"a{color:red}", "</style><script>x</script>", "a{b:expression(1)}", "/* c */ @import url(x);", "calc(1px + 2%)", "10px;", "1px}"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if out := CustomCSS(s); strings.Contains(strings.ToLower(out), "</style") || strings.Contains(out, "<") {
			t.Fatalf("custom CSS %q can close its style element: %q", s, out)
		}
		if out := CSSOffset(Str(s)); strings.ContainsAny(out, ";:<>\"'{}") {
			t.Fatalf("offset %q gives %q", s, out)
		}
	})
}

func FuzzNumbers(f *testing.F) {
	for _, s := range []string{"+91 (612) 345-6789", "0091", "1e3", ".5", "-0", " 12 ", "9223372036854775808", "0x1A"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if out := WaNumber(s); strings.Trim(out, "0123456789") != "" {
			t.Fatalf("WhatsApp number %q gives %q", s, out)
		}
		if IsNumeric(s) != isNumeric(s) {
			t.Fatalf("the two is_numeric() of %q differ", s)
		}
		Intval(Str(s))
		if IsNumeric(s) {
			if _, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err != nil && !strings.Contains(err.Error(), "range") {
				t.Fatalf("%q is numeric but no number", s)
			}
		}
	})
}

func FuzzNames(f *testing.F) {
	for _, s := range []string{"greetings-1", "../x", "Ab Cd", "en_US", "zh_Hant_TW", "sr-Latn-RS-x", "", "ckb"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if out := sanitizeFileName(s); strings.ContainsAny(out, "/\\ ") || strings.Contains(out, "..") && out != "" && strings.HasPrefix(out, ".") {
			t.Fatalf("file name %q gives %q", s, out)
		}
		tag, code := PhoneLocale(s)
		if tag == "" || strings.ContainsAny(tag+code, "_ <>\"") {
			t.Fatalf("locale %q gives %q, %q", s, tag, code)
		}
		IsMobile(s, s)
	})
}

func FuzzJSON(f *testing.F) {
	for _, s := range []string{`{"a":[1,2.5,"\u00e9\ud83d\ude00"]}`, `"\ud83d"`, `[`, `{"a":1,"a":2}`, `1E400`, `"\u0000"`, "\"\xff\""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v, ok := DecodeJSON(s, true)
		if !ok {
			return
		}
		out, ok := EncodeJSON(v)
		if !ok {
			return
		}
		again, ok := DecodeJSON(out, true)
		if !ok {
			t.Fatalf("%q encodes to %q, which does not decode", s, out)
		}
		if out2, _ := EncodeJSON(again); out2 != out {
			t.Fatalf("%q does not round trip: %q then %q", s, out, out2)
		}
		if hex, ok := EncodeJSONHex(v); ok && strings.ContainsAny(hex, "<>&'") {
			t.Fatalf("hex encoding left %q", hex)
		}
	})
}
