// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// Form markup: the tag walker ends, and the tag replacement leaves no
// marker behind.
func FuzzFormMarkup(f *testing.F) {
	for _, s := range []string{`<p title="{email}">{data key="x"}</p>`, `<a href="javascript:{email}">`, `<!-- {email}`, `<script>{email}`,
		`<a b='{email}' c={email}>`, `<![CDATA[{email}]]>`, `<textarea>{email}</textarea>`, `<a href="&#x6A;avascript:{email}">`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, html string) {
		tp := NewTagProc(html)
		for n := 0; tp.NextTag(); n++ {
			if n > len(html) {
				t.Fatal("the walker does not advance")
			}
			for _, name := range tp.AttrNames() {
				tp.Attr(name)
			}
		}
		h := newScript(refused)
		p := h.plugin()
		out := p.replaceTags(tagScope{}, html)
		if !strings.Contains(html, markerPrefix) && strings.Contains(out, markerPrefix) {
			t.Fatalf("a marker is left in %q", out)
		}
		StripTags(html)
		StripAllTags(html)
	})
}

// Submitted fields: sanitizing keeps at most 1024 bytes of a string,
// and the mapper takes any data.
func FuzzSubmittedFields(f *testing.F) {
	for _, s := range []string{`{"EMAIL":"a@b.co","NAME":" A B "}`, `{"EMAIL":["x"],"INTERESTS":{"c1":"Red|i1"}}`,
		`{"EMAIL":"a@b.co","MARKETING_PERMISSIONS":"mp1, Email","BIRTHDAY":{"month":"2","day":"30"},"DATE":["2026","1","2"]}`,
		`{"x":"<b>\\'&amp;</b>"}`, `{"GROUPINGS":{"g":"a,b|c"}}`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		v, ok := DecodeJSON(raw, true)
		if !ok {
			return
		}
		s := SanitizeDeep(Addslashes(v))
		var check func(Value)
		check = func(x Value) {
			switch x.K {
			case String:
				if len(x.S) > 1024 {
					t.Fatalf("%d bytes kept", len(x.S))
				}
			case Arr:
				for _, y := range x.A.Values() {
					check(y)
				}
			}
		}
		check(s)
		h := newScript(answers(`{"merge_fields":[{"tag":"BIRTHDAY","type":"birthday"},{"tag":"ADDRESS","type":"address"},{"tag":"DATE","type":"date"}],"categories":[{"id":"c1"}],"interests":[{"id":"i1","name":"Red"}]}`))
		h.plugin().Map(castArray(s), []string{"l1"})
		IsEmail(raw)
	})
}

// API answers: decoding never panics, and what decodes encodes again.
func FuzzAPIAnswer(f *testing.F) {
	for _, s := range []string{`{"lists":[{"id":"a"}],"total_items":1}`, `{"title":"x","errors":[{"field":"F","message":"m"}]}`,
		`"\ud83d\ude00"`, `[1e400]`, `{"a":{"b":[]}}`, `nul`, ``} {
		f.Add(400, s)
	}
	f.Fuzz(func(t *testing.T, status int, body string) {
		got, err := parseResponse(Response{Status: status, Body: body})
		if e, ok := err.(*APIError); ok {
			e.ErrorString()
		}
		if v, ok := DecodeJSON(body, false); ok {
			if s, ok := EncodeJSON(v); ok && !utf8.ValidString(s) {
				t.Fatalf("encoded %q", s)
			}
		}
		_ = got
	})
}
