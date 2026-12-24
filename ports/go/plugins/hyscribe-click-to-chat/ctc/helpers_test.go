// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"bufio"
	"compress/gzip"
	"encoding/hex"
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

// helperLine is a line of tests/golden/helpers.jsonl.gz: a PHP function's
// answer for an input, strings as hex.
type helperLine struct {
	Fn  string          `json:"fn"`
	In  json.RawMessage `json:"in"`
	Out json.RawMessage `json:"out"`
}

func unhex(t *testing.T, m json.RawMessage) string {
	t.Helper()
	var s string
	if err := json.Unmarshal(m, &s); err != nil {
		t.Fatal(err)
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestGoldenHelpers(t *testing.T) {
	f, err := os.Open("../tests/golden/helpers.jsonl.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	p := New(fuzzRestHost{})
	s := bufio.NewScanner(z)
	s.Buffer(nil, 1<<20)
	n := 0
	for s.Scan() {
		var l helperLine
		if err := json.Unmarshal(s.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		n++
		var got, want string
		switch l.Fn {
		case "intval_value", "css_offset_value":
			v := raw(l.In)
			if l.Fn == "intval_value" {
				got = strconv.FormatInt(Intval(v), 10)
			} else {
				got, _ = EncodeJSON(Str(CSSOffset(v)))
			}
			want = string(l.Out)
		case "wp_is_mobile":
			var in []*string
			_ = json.Unmarshal(l.In, &in)
			hint := ""
			if in[0] != nil {
				hint = *in[0]
			}
			got, want = strconv.FormatBool(IsMobile(hint, *in[1])), string(l.Out)
		case "phone_locale":
			var in string
			var out struct{ Tag, Strings string }
			_ = json.Unmarshal(l.In, &in)
			_ = json.Unmarshal(l.Out, &out)
			tag, code := PhoneLocale(in)
			got, want = tag+" "+code, out.Tag+" "+out.Strings
		case "json", "json_hex", "json_encode":
			in := unhex(t, l.In)
			want = "false"
			if string(l.Out) != "false" {
				want = unhex(t, l.Out)
			}
			v, ok := Str(in), true
			if l.Fn != "json_encode" {
				v, ok = DecodeJSON(in, true)
			}
			got = "false"
			if ok {
				enc := EncodeJSON
				if l.Fn == "json_hex" {
					enc = EncodeJSONHex
				}
				if out, ok := enc(v); ok {
					got = out
				}
			}
		case "intval":
			got, want = strconv.FormatInt(Intval(Str(unhex(t, l.In))), 10), string(l.Out)
		case "is_numeric":
			in := unhex(t, l.In)
			want = string(l.Out)
			got = strconv.FormatBool(IsNumeric(in))
			if other := strconv.FormatBool(isNumeric(in)); other != want {
				t.Errorf("isNumeric(%q) = %s, want %s", in, other, want)
			}
		default:
			in := unhex(t, l.In)
			want = unhex(t, l.Out)
			fn, ok := map[string]func(string) string{
				"rawurlencode":            Rawurlencode,
				"decode":                  func(s string) string { return Decode(s, false) },
				"decode5":                 func(s string) string { return Decode(s, true) },
				"htmlentities":            Htmlentities,
				"specialchars_compat":     specialcharsCompat,
				"esc_html":                EscHTML,
				"strip_tags":              StripTags,
				"wp_strip_all_tags":       StripAllTags,
				"sanitize_textarea_field": p.textarea,
				"wp_pre_kses_less_than":   preKsesLessThan,
				"wa_number":               WaNumber,
				"css_offset":              func(s string) string { return CSSOffset(Str(s)) },
				"sanitize_file_name":      sanitizeFileName,
				"wpautop":                 Wpautop,
			}[l.Fn]
			if !ok {
				t.Fatalf("no function %s", l.Fn)
			}
			got = fn(in)
			if got != want {
				t.Errorf("%s(%q)\n got %q\nwant %q", l.Fn, in, got, want)
			}
			continue
		}
		if got != want {
			t.Errorf("%s(%s) = %s, want %s", l.Fn, l.In, got, want)
		}
	}
	if n < 800 {
		t.Errorf("only %d helper lines", n)
	}
}
