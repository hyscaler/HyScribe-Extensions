// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"errors"
	"strings"
	"testing"
)

// scriptHost answers Mailchimp with send and WordPress with calls; its
// transients persist across the plugins made over it, as across requests.
type scriptHost struct {
	calls      map[string]Value
	admin      bool
	send       func(Request) (Response, error)
	sent       []Request
	transients map[string]Value
}

func newScript(send func(Request) (Response, error)) *scriptHost {
	return &scriptHost{send: send, transients: map[string]Value{}, calls: map[string]Value{
		"get_option": ArrV(pairs("api_key", "abc-us7")),
	}}
}

func (h *scriptHost) Call(name string, args ...Value) Value {
	if name == "current_user_can" {
		return Value{K: Bool, B: h.admin}
	}
	if name == "get_option" && args[0].String() != "mc4wp" {
		return Value{}
	}
	return h.calls[name]
}
func (h *scriptHost) Time() int64                                { return 1798000000 }
func (h *scriptHost) Filter(_ string, v Value, _ ...Value) Value { return v }
func (h *scriptHost) Action(string, ...Value)                    {}
func (h *scriptHost) Send(r Request) (Response, error) {
	h.sent = append(h.sent, r)
	return h.send(r)
}
func (h *scriptHost) Transient(name string) (Value, bool) {
	v, ok := h.transients[name]
	return v, ok
}
func (h *scriptHost) SetTransient(name string, v Value, _ int64) { h.transients[name] = v }
func (h *scriptHost) DeleteTransient(name string)                { delete(h.transients, name) }

func (h *scriptHost) plugin() *Plugin { return New(h, &Req{Post: NewArray(), Get: NewArray()}, nil) }

func answers(body string) func(Request) (Response, error) {
	return func(Request) (Response, error) { return Response{Status: 200, Body: body}, nil }
}

func refused(Request) (Response, error) {
	return Response{}, errors.New("cURL error 7: Failed to connect")
}

// A later request reads what an earlier one cached, sending nothing.
func TestCacheServesNextRequest(t *testing.T) {
	h := newScript(func(r Request) (Response, error) {
		switch {
		case strings.Contains(r.URL, "merge-fields"):
			return Response{Status: 200, Body: `{"merge_fields":[{"tag":"FNAME","type":"text","required":false}]}`}, nil
		case strings.Contains(r.URL, "interests"):
			return Response{Status: 200, Body: `{"interests":[{"id":"i1","name":"Red"}]}`}, nil
		case strings.Contains(r.URL, "interest-categories"):
			return Response{Status: 200, Body: `{"categories":[{"id":"c1","title":"Colour","type":"checkboxes"}]}`}, nil
		case strings.Contains(r.URL, "/members"):
			return Response{Status: 200, Body: `{"members":[{"marketing_permissions":[{"marketing_permission_id":"mp1","text":"Email"}]}]}`}, nil
		case strings.Contains(r.URL, "/campaigns"):
			return Response{Status: 200, Body: `{"campaigns":[{"long_archive_url":"https://x.test/c","settings":{"title":"T"}}]}`}, nil
		}
		return Response{Status: 200, Body: `{"lists":[{"id":"l1","name":"L","stats":{"member_count":3}}],"total_items":1}`}, nil
	})
	run := func(p *Plugin) string {
		var b strings.Builder
		for _, v := range []Value{valuesArray(p.MergeFields("l1")), valuesArray(p.InterestCategories("l1")),
			valuesArray(p.MarketingPermissions("l1")), ArrV(p.GetLists(false))} {
			s, _ := EncodeJSON(v)
			b.WriteString(s)
		}
		b.WriteString(p.Campaigns(NewArray()))
		return b.String()
	}
	first := run(h.plugin())
	n := len(h.sent)
	if n == 0 {
		t.Fatal("nothing was fetched")
	}
	if second := run(h.plugin()); second != first {
		t.Errorf("cached answers differ:\n%s\n%s", first, second)
	}
	if len(h.sent) != n {
		t.Errorf("the second request sent %d more", len(h.sent)-n)
	}
	if n := h.plugin().SubscriberCount([]string{"l1"}); n != 3 {
		t.Errorf("subscriber count %d", n)
	}
	if h.plugin().SubscriberCount(nil) != 0 {
		t.Error("no lists counts none")
	}
}

// Without an answer every fetch falls back to nothing, and the archive
// tells only an administrator why.
func TestTransportErrors(t *testing.T) {
	h := newScript(refused)
	p := h.plugin()
	if len(p.MergeFields("l1")) != 0 || len(p.InterestCategories("l1")) != 0 || p.MarketingPermissions("l1") != nil {
		t.Error("a refused fetch gave data")
	}
	if p.GetLists(true).Len() != 0 {
		t.Error("lists without an answer")
	}
	if got := p.Campaigns(NewArray()); got != "" {
		t.Errorf("visitor sees %q", got)
	}
	h.admin = true
	if got := h.plugin().Campaigns(NewArray()); got != "<!-- MC4WP Campaign Archive Error: cURL error 7: Failed to connect -->" {
		t.Errorf("admin sees %q", got)
	}
	res, done := h.plugin().ListSubscribe("l1", "a@b.co", NewArray(), false, false, false)
	if done || res.APIErrorObject == nil || !res.APIErrorObject.Connection {
		t.Errorf("subscribe without an answer: %+v", res)
	}
}

func TestCampaignAnswers(t *testing.T) {
	for _, c := range []struct{ body, admin, visitor string }{
		{`{"campaigns":{"a":1}}`, "<!-- MC4WP Campaign Archive: Invalid API response format -->", ""},
		{`[]`, "<!-- MC4WP Campaign Archive: Invalid API response format -->", ""},
		{`{"campaigns":[]}`, "<!-- MC4WP Campaign Archive: Zero campaigns returned from Mailchimp. -->", ""},
		{`{"campaigns":[{"settings":{"title":"No URL"}},{"long_archive_url":"https://x.test/a","settings":{"title":"","subject_line":"S"}}]}`,
			`<ul class="mc4wp-campaign-archive"></ul>`, `<ul class="mc4wp-campaign-archive"></ul>`},
	} {
		for _, admin := range []bool{true, false} {
			h := newScript(answers(c.body))
			h.admin = admin
			got := h.plugin().Campaigns(pairs("count", "-2", "title_type", "bogus", "show_date", "no"))
			want := c.visitor
			if admin {
				want = c.admin
			}
			if got != want {
				t.Errorf("%s admin=%v\n got %q\nwant %q", c.body, admin, got, want)
			}
			if !strings.Contains(h.sent[0].URL, "count=2") {
				t.Errorf("count of %s", h.sent[0].URL)
			}
		}
	}
}

func TestErrorString(t *testing.T) {
	data, _ := DecodeJSON(`{"title":"Invalid Resource","detail":"Bad. For field-specific details, see the 'errors' array.",
		"errors":[{"field":"FNAME","message":"Too long"},{"field":"","message":"Other"}]}`, false)
	e := &APIError{Message: "Bad Request", Data: data, Request: Request{Method: "POST", URL: "https://x.test/", Body: `{"a":1}`},
		Status: 400, Body: `{"x":1}`, answered: true}
	want := "Bad Request. Invalid Resource. Bad.  \n- FNAME : Too long\n- Other\n\nRequest: \nPOST https://x.test/\n\n{\"a\":1}\n\nResponse: \n400 Bad Request\n{\"x\":1}"
	if got := e.ErrorString(); got != want {
		t.Errorf("\n got %q\nwant %q", got, want)
	}
	if got := (&APIError{Message: "Gone"}).ErrorString(); got != "Gone." {
		t.Errorf("bare error %q", got)
	}
	if e.Error() != "Bad Request" {
		t.Errorf("Error() %q", e.Error())
	}
}

func TestParseResponse(t *testing.T) {
	for _, c := range []struct {
		r    Response
		want string
	}{
		{Response{Status: 200, Body: "not json"}, "invalid"},
		{Response{Status: 204}, ""},
		{Response{Status: 404, Body: `{"title":"Resource Not Found"}`}, "Not Found"},
		{Response{Status: 418, Body: "teapot"}, "error"},
	} {
		_, err := parseResponse(c.r)
		if c.want == "" && err != nil || c.want != "" && err == nil {
			t.Errorf("%+v: %v", c.r, err)
		}
	}
}
