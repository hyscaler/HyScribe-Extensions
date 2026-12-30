// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import (
	"bufio"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The requests PHP sent for the forms of reference/browser.py, as its
// receiver kept them, replayed through the package.
func TestGoldenWebhooks(t *testing.T) {
	file, err := os.Open("../tests/golden/requests.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, 1<<22)
	forms := 0
	for lines.Scan() {
		row, ok := DecodeJSON(lines.Text())
		if !ok {
			t.Fatalf("not JSON: %s", lines.Text())
		}
		forms++
		replay(t, row.A)
	}
	if forms == 0 {
		t.Fatal("no forms")
	}
}

var statusPath = regexp.MustCompile(`^/status/([0-9]{3})`)

func replay(t *testing.T, row *Array) {
	title := get(row, "title").S
	props := FormProperties(get(row, "props"), "admin@default-install.test")
	post := get(row, "post").A
	special := func(name string, given Value) (Value, error) {
		answers := map[string]string{"_contact_form_title": title, "_site_title": "HyScribe Default Install",
			"_user_agent": "webhook-e2e/1"}
		if answer, ok := answers[name]; ok {
			return Str(answer), nil
		}
		return given, nil
	}
	sent := get(row, "requests").A.Values()
	status := "mail_sent"
	if CanSubmit(props) {
		tags := Scan(get(row, "template").S)
		smt, err := SpecialData(props, post, special)
		if err != nil {
			t.Fatalf("%s: %v", title, err)
		}
		fields, err := FormData(tags, post)
		if err != nil {
			t.Fatalf("%s: %v", title, err)
		}
		data := Scrub(ArrV(ArrayMerge(smt, fields))).A
		for _, hook := range get(props, "hook_url").A.Values() {
			url := HookURL(hook.S, data, func(value, _, _ string) string { return value })
			f, answer := send(t, title, url, data, props, tags, special, &sent)
			if f == nil {
				f = Check(answer.response, answer.args, get(props, "accepted_statuses"))
			}
			if f != nil {
				status = "mail_failed"
				break
			}
		}
	}
	if len(sent) > 0 {
		t.Errorf("%s: PHP sent %d more requests", title, len(sent))
	}
	if want := get(row, "status").S; status != want {
		t.Errorf("%s: status %s, want %s", title, status, want)
	}
}

type answered struct {
	args     *Array
	response *Response
}

func send(t *testing.T, title, hook string, data, props *Array, tags []Tag, special SpecialFunc,
	sent *[]Value) (*Failure, answered) {
	args, f := Args(data, props, tags, "UTF-8", special)
	if f != nil {
		return f, answered{}
	}
	url, ok := URL(hook, args)
	if !ok || !ValidURL(url, "http://wp.test") {
		return HTTPFailed("A valid URL was not provided.", args), answered{}
	}
	if len(*sent) == 0 {
		t.Errorf("%s: PHP sent nothing to %s", title, url)
		return failed("none"), answered{}
	}
	want := (*sent)[0].A
	*sent = (*sent)[1:]
	method, headers, body, _ := Outgoing(args)
	path, _, _ := strings.Cut(strings.TrimPrefix(url, "http://hooks.test"), "#")
	if method != get(want, "method").S || path != get(want, "path").S || body != get(want, "body").S {
		t.Errorf("%s: sent %s %s %q\nwant %s %s %q", title, method, path, body, get(want, "method").S,
			get(want, "path").S, get(want, "body").S)
	}
	var got, kept []string
	for _, h := range headers {
		got = append(got, strings.ToLower(h[0])+": "+h[1])
	}
	for _, h := range get(want, "headers").A.Values() {
		kept = append(kept, h.A.Values()[0].S+": "+h.A.Values()[1].S)
	}
	sort.Strings(got)
	sort.Strings(kept)
	if strings.Join(got, "\n") != strings.Join(kept, "\n") {
		t.Errorf("%s: headers %q, want %q", title, got, kept)
	}
	code := int64(200)
	if m := statusPath.FindStringSubmatch(path); m != nil {
		code = Intval(Str(m[1]))
	}
	return nil, answered{args, &Response{Code: code, Body: `{"received":true}`}}
}
