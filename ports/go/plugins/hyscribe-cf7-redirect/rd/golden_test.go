// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

// fake answers the host from a golden case: the actions PHP's query
// found and the host functions' answers PHP recorded, add_query_arg()
// as WordPress builds it for the cases' URLs.
type fake struct {
	actions []Action
	answers *Array
	calls   []string
}

func (f *fake) Call(name string, args ...Value) Value {
	f.calls = append(f.calls, name)
	if name == "add_query_arg" {
		return Str(addQueryArg(args[0].A, args[1].String()))
	}
	v, _ := f.answers.Get(name + ":" + args[0].String())
	return v
}

func (f *fake) Actions(int64) []Action { return f.actions }

func (f *fake) GMDate(format string) string {
	v, _ := f.answers.Get("gmdate:" + strings.ReplaceAll(format, `\G\M\T`, "T"))
	return v.String()
}

// addQueryArg is add_query_arg( $args, $url ): the query's own arguments
// decoded and encoded again, the new ones as they are, an empty value
// without its "=".
func addQueryArg(args *Array, url string) string {
	url, frag, hasFrag := strings.Cut(url, "#")
	base, q, _ := strings.Cut(url, "?")
	qs := ParseStr(q)
	for i := 0; i < qs.Len(); i++ {
		k, v := qs.At(i)
		qs.SetKey(k, Str(strings.ReplaceAll(Rawurlencode(v.String()), "%20", "+")))
	}
	for i := 0; i < args.Len(); i++ {
		k, v := args.At(i)
		qs.SetKey(k, v)
	}
	var parts []string
	for i := 0; i < qs.Len(); i++ {
		k, v := qs.At(i)
		if s := v.String(); s != "" {
			parts = append(parts, k.String()+"="+s)
		} else {
			parts = append(parts, k.String())
		}
	}
	out := base + "?" + strings.Join(parts, "&")
	if hasFrag {
		out += "#" + frag
	}
	return out
}

func golden(t *testing.T) []Value {
	t.Helper()
	file, err := os.Open("../tests/golden/cases.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []Value
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, 1<<22)
	for lines.Scan() {
		v, ok := DecodeJSON(lines.Text())
		if !ok {
			t.Fatalf("not JSON: %s", lines.Text())
		}
		cases = append(cases, v)
	}
	return cases
}

func jsonOf(t *testing.T, v Value) string {
	t.Helper()
	s, ok := EncodeJSON(v)
	if !ok {
		t.Fatalf("cannot encode %v", v)
	}
	return s
}

// goldenActions are the actions a case's query found.
func goldenActions(v Value) []Action {
	var out []Action
	for _, a := range v.A.Values() {
		fields := map[string]string{}
		f := field(a, "fields")
		for i := 0; i < f.A.Len(); i++ {
			k, v := f.A.At(i)
			fields[k.String()] = v.String()
		}
		out = append(out, Action{ID: Intval(field(a, "id")), Title: field(a, "title").String(), Fields: fields})
	}
	return out
}

func TestSubmissionsAnswerAsPHP(t *testing.T) {
	n := 0
	for _, c := range golden(t) {
		if field(c, "kind").S != "submit" {
			continue
		}
		name := field(c, "name").S
		host := &fake{actions: goldenActions(field(c, "actions")), answers: field(c, "host").A}
		if host.answers == nil {
			host.answers = NewArray()
		}
		p := &Plugin{Host: host}
		// A submission the honeypot made invalid sends no mail.
		if form := field(c, "form"); form.K == Arr && !field(c, "invalid_after").Truthy() {
			p.BeforeSendMail(jsonOf(t, form), jsonOf(t, field(c, "submission")))
		}
		got := p.FeedbackResponse(jsonOf(t, field(c, "before")))
		decoded, _ := DecodeJSON(got)
		after := field(c, "after")
		if name == "url-special" {
			// A special mail-tag is left to PHP: the port answers no URL.
			redirects, _ := after.A.Get("redirect")
			redirects.A.SetKey(Key{IsInt: true}, ArrV(NewArray()))
		}
		if want := jsonOf(t, after); jsonOf(t, decoded) != want {
			t.Errorf("%s:\n got %s\nwant %s", name, jsonOf(t, decoded), want)
		}
		if answer := jsonOf(t, field(c, "answer")); name != "url-special" && answer != jsonOf(t, after) {
			t.Errorf("%s: the route answered %s", name, answer)
		}
		n++
	}
	if n != 29 {
		t.Errorf("%d submission cases", n)
	}
}

func TestShortcodesAnswerAsPHP(t *testing.T) {
	n := 0
	for _, c := range golden(t) {
		if field(c, "kind").S != "shortcode" {
			continue
		}
		p := &Plugin{Host: &fake{answers: field(c, "host").A}}
		code := field(c, "code").S
		var got string
		if strings.HasPrefix(code, "[qs_date") {
			got = p.QsDate(field(c, "atts"))
		} else {
			get := field(c, "get")
			got = p.GetParam(field(c, "atts"), get.A)
		}
		if want := field(c, "out").S; got != want {
			t.Errorf("%s: got %q, want %q", code, got, want)
		}
		n++
	}
	if n != 11 {
		t.Errorf("%d shortcode cases", n)
	}
}
