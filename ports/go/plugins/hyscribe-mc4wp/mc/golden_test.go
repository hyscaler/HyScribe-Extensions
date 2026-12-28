// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

type goldenRow struct {
	Name, Kind, URI, Agent, Accept, Remote string
	Language                               string
	Cookie                                 map[string]string
	Shortcode, Block                       string
	Now                                    int64
	User                                   int
	Get, Post, Save, Queue                 json.RawMessage
	Forms                                  map[string]struct {
		Type, Status, Title, Content string
		Settings                     json.RawMessage
		Text                         map[string]string
	}
	Calls    map[string]map[string]json.RawMessage
	Out      json.RawMessage
	Requests []struct {
		Method, URL, Body, Error, Answer string
		Headers                          map[string]string
		Status                           int
	}
	Actions  []string
	Redirect []json.RawMessage
}

func readGolden(t testing.TB) []goldenRow {
	f, err := os.Open("../tests/golden/cases.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []goldenRow
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 8<<20)
	for sc.Scan() {
		var r goldenRow
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		t.Fatal("no golden rows")
	}
	return rows
}

func value(raw json.RawMessage) Value {
	if len(raw) == 0 {
		return Value{}
	}
	v, ok := DecodeJSON(string(raw), true)
	if !ok {
		panic("bad JSON in the golden: " + string(raw))
	}
	return v
}

// goldenHost answers as PHP did in the row's case: the recorded answers,
// the recorded requests in order, no other extension on the hooks.
type goldenHost struct {
	t          *testing.T
	row        *goldenRow
	next       int
	actions    []string
	transients map[string]Value
}

func (h *goldenHost) Call(name string, args ...Value) Value {
	key := ""
	if len(args) > 0 {
		key = args[0].String()
	}
	switch name {
	case "cookie":
		if c, ok := h.row.Cookie[key]; ok {
			return Str(c)
		}
		return Value{}
	case "date_i18n":
		key += "|" + args[1].String()
	}
	raw, ok := h.row.Calls[name][key]
	if !ok {
		h.t.Errorf("%s: %s(%q) was not recorded", h.row.Name, name, key)
		return Value{}
	}
	v := value(raw)
	if (name == "user_property" || name == "post_property") && v.K == Null {
		return args[1]
	}
	return v
}

func (h *goldenHost) Time() int64                                { return h.row.Now }
func (h *goldenHost) Filter(_ string, v Value, _ ...Value) Value { return v }
func (h *goldenHost) Action(hook string, _ ...Value)             { h.actions = append(h.actions, hook) }

func (h *goldenHost) Send(r Request) (Response, error) {
	if h.next >= len(h.row.Requests) {
		h.t.Errorf("%s: request %d %s %s that PHP did not send", h.row.Name, h.next, r.Method, r.URL)
		return Response{}, errors.New("unexpected")
	}
	want := h.row.Requests[h.next]
	h.next++
	got := map[string]string{}
	for _, kv := range r.Headers {
		got[kv[0]] = kv[1]
	}
	if a, ok := got["Authorization"]; ok {
		if a != "Basic "+b64("mc4wp:"+APIKey(h)) {
			h.t.Errorf("%s: authorization %q", h.row.Name, a)
		}
		got["Authorization"] = "Basic <redacted>"
	}
	if r.Method != want.Method || r.URL != want.URL || r.Body != want.Body || !sameMap(got, want.Headers) {
		h.t.Errorf("%s: request %d\n got %s %s %v\n%s\nwant %s %s %v\n%s", h.row.Name, h.next-1,
			r.Method, r.URL, got, r.Body, want.Method, want.URL, want.Headers, want.Body)
	}
	if want.Error != "" {
		return Response{}, errors.New(want.Error)
	}
	return Response{Status: want.Status, Body: want.Answer}, nil
}

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

func sameMap(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func (h *goldenHost) Transient(name string) (Value, bool) {
	v, ok := h.transients[name]
	return v, ok
}
func (h *goldenHost) SetTransient(name string, v Value, _ int64) { h.transients[name] = v }
func (h *goldenHost) DeleteTransient(name string)                { delete(h.transients, name) }

type goldenStore struct{ row *goldenRow }

func (s goldenStore) FormPost(id int64) (Post, bool) {
	f, ok := s.row.Forms[strconv.FormatInt(id, 10)]
	if !ok {
		return Post{}, false
	}
	p := Post{ID: id, Type: f.Type, Status: f.Status, Title: f.Title, Content: f.Content, TextMeta: f.Text}
	if v := value(f.Settings); !(v.K == String && v.S == "") {
		p.SettingsMeta, p.HasSettings = v, true
	}
	return p, true
}

func (s goldenStore) FirstForm() int64 {
	var ids []int
	for k, f := range s.row.Forms {
		if f.Type == PostType && f.Status == "publish" {
			n, _ := strconv.Atoi(k)
			ids = append(ids, n)
		}
	}
	sort.Ints(ids)
	if len(ids) == 0 {
		return 0
	}
	return int64(ids[0])
}

var shortcodeRegex = regexp.MustCompile(`\[(mc4wp_form|mc4wp_campaigns)([^\]]*)\]`)
var blockRegex = regexp.MustCompile(`<!-- wp:mailchimp-for-wp/form (\{.*?\}) /-->`)

// render is do_shortcode() of the plugin's two shortcodes, or do_blocks()
// of its form block.
func render(p *Plugin, row *goldenRow) string {
	if row.Block != "" {
		m := blockRegex.FindStringSubmatch(row.Block)
		return p.Shortcode(castArray(value(json.RawMessage(m[1]))))
	}
	return shortcodeRegex.ReplaceAllStringFunc(row.Shortcode, func(s string) string {
		m := shortcodeRegex.FindStringSubmatch(s)
		atts := ShortcodeParseAtts(m[2])
		if m[1] == "mc4wp_campaigns" {
			return p.Campaigns(CampaignAtts(ArrV(atts)))
		}
		return p.Shortcode(atts)
	})
}

func newGolden(t *testing.T, row *goldenRow) (*Plugin, *goldenHost) {
	h := &goldenHost{t: t, row: row, transients: map[string]Value{}}
	req := &Req{Post: castArray(value(row.Post)), Get: castArray(value(row.Get)),
		Server: Server{UserAgent: row.Agent, RemoteAddr: row.Remote, RequestURI: row.URI, Accept: row.Accept,
			AcceptLanguage: row.Language}}
	return New(h, req, goldenStore{row}), h
}

func jsonOf(v Value) string {
	s, _ := EncodeJSON(v)
	return s
}

func TestGolden(t *testing.T) {
	css, err := os.ReadFile("checkbox-reset.css")
	if err != nil {
		t.Fatal(err)
	}
	for i := range readGolden(t) {
		row := readGolden(t)[i]
		t.Run(row.Name, func(t *testing.T) {
			p, h := newGolden(t, &row)
			out := castArray(value(row.Out))
			want := func(k string) Value { v, _ := out.Get(k); return v }
			check := func(what, got string, w Value) {
				t.Helper()
				if got != w.String() {
					t.Errorf("%s\n got %q\nwant %q", what, got, w.String())
				}
			}
			if row.Kind == "post" || row.Kind == "rest" {
				o, handled := p.Listen()
				if len(row.Redirect) > 0 {
					var loc string
					_ = json.Unmarshal(row.Redirect[0], &loc)
					if o.Redirect != loc {
						t.Errorf("redirect %q, want %q", o.Redirect, loc)
					}
				} else if o.Redirect != "" {
					t.Errorf("redirect %q, PHP did not", o.Redirect)
				}
				l := want("listener")
				if handled != (l.K == Arr) && len(row.Redirect) == 0 {
					t.Errorf("handled %v, PHP %v", handled, l.K == Arr)
				}
				if l.K == Arr {
					f := p.Submitted
					errs := NewArray()
					for _, e := range f.Errors {
						errs.Append(e)
					}
					e, _ := l.A.Get("errors")
					check("errors", jsonOf(ArrV(errs)), Str(jsonOf(e)))
					ev, _ := l.A.Get("event")
					check("event", f.LastEvent, ev)
					notices := NewArray()
					for _, n := range f.Notices {
						pair := NewArray()
						pair.Append(Str(n.Text))
						pair.Append(Str(n.Type))
						notices.Append(ArrV(pair))
					}
					n, _ := l.A.Get("notices")
					check("notices", jsonOf(ArrV(notices)), Str(jsonOf(n)))
				}
				if len(row.Redirect) > 0 {
					break0(t, h, row)
					return
				}
			}
			switch row.Kind {
			case "render", "post", "campaigns":
				check("html", render(p, &row), want("html"))
			case "rest":
				status, code, message := p.Endpoint()
				r := castArray(want("rest"))
				s, _ := r.Get("status")
				if int64(status) != Intval(s) {
					t.Errorf("status %d, want %d", status, Intval(s))
				}
				if status != 200 {
					c, _ := r.Get("code")
					m, _ := r.Get("message")
					check("code", jsonOf(code), Str(jsonOf(c)))
					check("message", message, m)
				}
			case "comment":
				check("submit field", p.CommentSubmitField(`<p class="form-submit"><input name="submit" type="submit" id="submit" class="submit" value="Post Comment" /></p>`), want("submit_field"))
				check("comment form", p.CommentForm(), want("comment_form"))
				head := ""
				if i := p.Integration("wp-comment-form"); i != nil {
					head = i.CSSReset(string(css))
				}
				check("head", head, want("head"))
			case "admin":
				page := p.SettingsPage("", "options.php")
				if key := APIKey(h); strings.Contains(key, "%key%") {
					page = strings.ReplaceAll(page, EscAttr(Obfuscate(key)), "%obfuscated%")
				}
				a := castArray(want("admin"))
				for _, k := range []string{"status", "input", "lists", "notice"} {
					v, _ := a.Get(k)
					if !strings.Contains(page, v.String()) {
						t.Errorf("admin %s: %q not in\n%s", k, v.String(), page)
					}
				}
			case "save":
				check("saved", jsonOf(ArrV(SaveSettings(h, value(row.Save)))), Str(jsonOf(want("saved"))))
			case "refresh":
				p.RefreshLists()
			case "queue":
				p.BackgroundSubscribe(castArray(value(row.Queue)))
			}
			if row.Kind == "render" || row.Kind == "post" {
				styles := p.Stylesheets()
				f := p.FooterScripts()
				w := castArray(want("footer"))
				get := func(k string) Value { v, _ := w.Get(k); return v }
				check("echo", f.Echo(), get("echo"))
				var scripts, sheets []Value
				if f.Load {
					scripts = append(scripts, Str("mc4wp-forms-api"))
					if f.TypoChecker != "" {
						scripts = append(scripts, Str("mc4wp-email-typo-checker"))
					}
					if f.SubmittedData != "" {
						scripts = append(scripts, Str("mc4wp-forms-submitted"))
					}
				}
				for _, s := range styles {
					sheets = append(sheets, Str(s[0]))
				}
				check("scripts", jsonOf(valuesArray(scripts)), Str(jsonOf(get("scripts"))))
				check("styles", jsonOf(valuesArray(sheets)), Str(jsonOf(get("styles"))))
				typo := ""
				if f.TypoChecker != "" {
					typo = "var mc4wp_email_typo_checker = " + f.TypoChecker + ";"
				}
				check("typo", typo, get("typo"))
				var submitted []Value
				if f.SubmittedData != "" {
					submitted = append(submitted, Str(f.SubmittedData))
				}
				check("submitted", jsonOf(valuesArray(submitted)), Str(jsonOf(get("submitted"))))
			}
			break0(t, h, row)
		})
	}
}

// break0 checks what every case ends with: each request PHP sent, and
// MC4WP's actions in order.
func break0(t *testing.T, h *goldenHost, row goldenRow) {
	t.Helper()
	if h.next != len(row.Requests) {
		t.Errorf("sent %d of PHP's %d requests", h.next, len(row.Requests))
	}
	var want []string
	for _, a := range row.Actions {
		if portActions[a] || strings.HasPrefix(a, "mc4wp_form_error_") {
			want = append(want, a)
		}
	}
	if strings.Join(h.actions, ",") != strings.Join(want, ",") {
		t.Errorf("actions\n got %v\nwant %v", h.actions, want)
	}
}

// portActions are the plugin's actions the port fires.
var portActions = map[string]bool{
	"mc4wp_output_form": true, "mc4wp_form_success": true, "mc4wp_form_error": true, "mc4wp_form_respond": true,
	"mc4wp_form_subscribed": true, "mc4wp_form_added_subscriber": true, "mc4wp_form_updated_subscriber": true,
	"mc4wp_form_api_error": true, "mc4wp_load_form_scripts": true, "mc4wp_load_form_stylesheets": true,
	"mc4wp_save_settings": true, "mc4wp_integration_subscribed": true,
}
