// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import (
	"bufio"
	"encoding/base64"
	"os"
	"regexp"
	"testing"
)

func golden(t *testing.T, kind string) []*Array {
	t.Helper()
	file, err := os.Open("../tests/golden/cases.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []*Array
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, 1<<22)
	for lines.Scan() {
		v, ok := DecodeJSON(lines.Text())
		if !ok {
			t.Fatalf("not JSON: %s", lines.Text())
		}
		if get(v.A, "kind").S == kind {
			cases = append(cases, v.A)
		}
	}
	if len(cases) == 0 {
		t.Fatalf("no %s cases", kind)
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

// table answers what PHP answered inside a function for each input.
func table(t *testing.T, answers Value) func(string) string {
	return func(in string) string {
		out, ok := answers.A.Get(in)
		if !ok {
			t.Errorf("no recorded answer for %q", in)
		}
		return out.String()
	}
}

func TestGoldenEmail(t *testing.T) {
	for _, c := range golden(t, "email") {
		if got := ValidEmail(get(c, "in").S); got != get(c, "ok").B {
			t.Errorf("ValidEmail(%q) = %v", get(c, "in").S, got)
		}
	}
}

func TestGoldenStatus(t *testing.T) {
	cases := golden(t, "status")
	for _, c := range cases {
		if got := StatusDesc(get(c, "code").I); got != get(c, "desc").S {
			t.Errorf("StatusDesc(%d) = %q, want %q", get(c, "code").I, got, get(c, "desc").S)
		}
	}
	if len(statusDescs) != len(cases) {
		t.Errorf("%d texts, PHP has %d", len(statusDescs), len(cases))
	}
}

func TestGoldenValidURL(t *testing.T) {
	for _, c := range golden(t, "validurl") {
		url, home := get(c, "url").S, get(c, "home").S
		if got := ValidURL(url, home); got != get(c, "ok").B {
			t.Errorf("ValidURL(%q, %q) = %v", url, home, got)
		}
	}
}

func TestGoldenQuery(t *testing.T) {
	for _, c := range golden(t, "query") {
		if got := BuildQuery(get(c, "data").A); got != get(c, "query").S {
			t.Errorf("BuildQuery(%s) = %q, want %q", jsonOf(t, get(c, "data")), got, get(c, "query").S)
		}
	}
	for _, c := range golden(t, "formatget") {
		if got := FormatGet(get(c, "url").S, get(c, "data").A); got != get(c, "out").S {
			t.Errorf("FormatGet(%q, %s) = %q, want %q", get(c, "url").S, jsonOf(t, get(c, "data")), got, get(c, "out").S)
		}
	}
}

func TestGoldenDecode(t *testing.T) {
	for _, c := range golden(t, "decode") {
		if got := SpecialcharsDecode(get(c, "in").S); got != get(c, "out").S {
			t.Errorf("SpecialcharsDecode(%q) = %q, want %q", get(c, "in").S, got, get(c, "out").S)
		}
	}
}

func TestGoldenSanitizers(t *testing.T) {
	for _, c := range golden(t, "textarea") {
		raw, err := base64.StdEncoding.DecodeString(get(c, "in64").S)
		if err != nil {
			t.Fatal(err)
		}
		if got := SanitizeTextarea(string(raw), table(t, get(c, "strip"))); got != get(c, "out").S {
			t.Errorf("SanitizeTextarea(%q) = %q, want %q", raw, got, get(c, "out").S)
		}
	}
	for _, c := range golden(t, "escurlraw") {
		if got := EscURLRaw(get(c, "in").S, table(t, get(c, "esc"))); got != get(c, "out").S {
			t.Errorf("EscURLRaw(%q) = %q, want %q", get(c, "in").S, got, get(c, "out").S)
		}
	}
}

// siteTitle is wpcf7_special_mail_tags as Contact Form 7 answers it there.
func siteTitle(blogname string) SpecialFunc {
	return func(name string, given Value) (Value, error) {
		if name == "_site_title" {
			return Str(blogname), nil
		}
		return given, nil
	}
}

func TestGoldenRequests(t *testing.T) {
	for _, c := range golden(t, "request") {
		name := get(c, "name").S + "/" + get(c, "answer").S
		blogname := get(c, "blogname").S
		props := get(c, "props").A
		args, f := Args(get(c, "data").A, props, Scan(get(c, "template").S), get(c, "charset").S, siteTitle(blogname))
		if want := get(c, "args"); want.K != Null && (args == nil || jsonOf(t, ArrV(args)) != jsonOf(t, want)) {
			t.Errorf("%s: args\n got %s\nwant %s", name, jsonOf(t, ArrV(orEmpty(args))), jsonOf(t, want))
		}
		if f == nil {
			codes := map[string]int64{"ok": 200, "refused": 500, "loose": 201}
			f = Check(&Response{Code: codes[get(c, "answer").S], Headers: [][2]string{{"x-receiver", "kept"}},
				Body: `{"received":true}`}, args, get(props, "accepted_statuses"))
		}
		want := get(c, "failure")
		if (f == nil) != (want.K == Null) {
			t.Errorf("%s: failure %v, want %s", name, f, jsonOf(t, want))
			continue
		}
		if f == nil {
			continue
		}
		if jsonOf(t, f.Code) != jsonOf(t, get(want.A, "code")) || f.Message != get(want.A, "message").S {
			t.Errorf("%s: failure %s %q, want %s", name, jsonOf(t, f.Code), f.Message, jsonOf(t, want))
		}
		mail := get(c, "mails").A.Values()[0].A
		subject, body := Notification(jsonOf(t, get(c, "form_id")), "Golden", blogname, "http://hooks.test/x?keep=1", f)
		if subject != get(mail, "subject").S || body != get(mail, "body").S {
			t.Errorf("%s: mail\n got %q\n%s\nwant %q\n%s", name, subject, body, get(mail, "subject").S, get(mail, "body").S)
		}
	}
}

func orEmpty(a *Array) *Array {
	if a == nil {
		return NewArray()
	}
	return a
}

func TestGoldenNotify(t *testing.T) {
	c := golden(t, "notify")[0]
	mails := get(c, "mails").A.Values()
	request := NewArray()
	request.Set("method", Str("POST"))
	headers := NewArray()
	for _, h := range [][2]string{{"Authorization", "x"}, {"X-API-KEY", "y"}, {"Cookie", "z"}, {"Api-Key", "k"},
		{"X-Auth-Token", "t"}, {"X-Other", "o"}} {
		headers.Set(h[0], Str(h[1]))
	}
	request.Set("headers", ArrV(headers))
	request.Set("body", Str(`{"a":1}`))
	failures := []*Failure{
		Failed("Form data could not be encoded as JSON: Inf and NaN cannot be JSON encoded"),
		HTTPFailed("A valid URL was not provided.", request),
		HTTPFailed("A valid URL was not provided.", request),
	}
	hooks := []string{"http://hooks.test/x", "http://hooks.test/y", "http://hooks.test/z"}
	blognames := []string{"HyScribe Default Install", "HyScribe Default Install", "Tom &amp; Jerry&#039;s <Site>"}
	for i, f := range failures {
		subject, body := Notification(jsonOf(t, get(c, "form_id")), "Golden", blognames[i], hooks[i], f)
		if subject != get(mails[i].A, "subject").S || body != get(mails[i].A, "body").S {
			t.Errorf("mail %d\n got %q\n%s\nwant %q\n%s", i, subject, body, get(mails[i].A, "subject").S, get(mails[i].A, "body").S)
		}
	}
}

var (
	deleteButton = regexp.MustCompile(`<button[^>]*id="ctz-webhook-delete-uploads"[^>]*>`)
	summary      = regexp.MustCompile(`id="ctz-webhook-uploads-summary">([^<]*)</p>`)
)

func TestGoldenPanel(t *testing.T) {
	for _, c := range golden(t, "panel") {
		html := get(c, "html").S
		p := Panel{
			Props:          FormProperties(get(c, "props"), get(c, "admin_email").S),
			Tags:           Scan(get(c, "template").S),
			ID:             get(c, "id").I,
			CanManage:      get(c, "admin").B,
			Nonce:          get(c, "nonce").S,
			Donate:         get(c, "donate").B,
			DeleteDisabled: regexp.MustCompile(`\bdisabled\b`).MatchString(deleteButton.FindString(html)),
		}
		if m := summary.FindStringSubmatch(html); m != nil {
			p.Summary = m[1]
		}
		if got := p.HTML(); got != html {
			t.Errorf("%s: panel\n got %s\nwant %s", get(c, "name").S, got, html)
		}
		if inline := get(c, "inline"); inline.K != Arr || AdminTags(p.Tags) != inline.A.Values()[0].S {
			t.Errorf("%s: inline %q, want %s", get(c, "name").S, AdminTags(p.Tags), jsonOf(t, inline))
		}
	}
}
