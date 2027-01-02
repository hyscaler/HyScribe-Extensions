// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import (
	"errors"
	"strings"
	"testing"
)

func TestScanTags(t *testing.T) {
	tags := Scan("[text* your.name \"a|b\"] [[text escaped]] [select s \" One |1\" \"Two\"] [text] [text 9x] [submit \"Go\"] [textarea t][/textarea] [email e /] [text open")
	var got []string
	for _, tag := range tags {
		got = append(got, tag.Type+":"+tag.RawName+":"+tag.Name+":"+strings.Join(tag.Values, ","))
	}
	want := "text*:your.name:your_name:a select:s:s:One,Two submit:::Go textarea:t:t: email:e:e:"
	if strings.Join(got, " ") != want {
		t.Errorf("%q", strings.Join(got, " "))
	}
	if tags := Scan("[text a 'x' \"y]"); len(tags) != 0 {
		t.Errorf("%v", tags)
	}
	if !isName("a-1") || isName("1a") || isName("") {
		t.Error("isName")
	}
	tags = Scan("[text a\u00a0\"x\"\n] [text b x\"y\"] [text c 'q' \"r\"] [text d \"s] [text e 'u' v]")
	if len(tags) != 3 || tags[0].Values[0] != "x" || tags[1].Options[0] != "x" || strings.Join(tags[2].RawValues, ",") != "q,r" {
		t.Errorf("%v", tags)
	}
	if tags := FormMailTags("[text a] [submit] [response]"); len(tags.List) != 1 || !tags.Known {
		t.Errorf("%v", tags)
	}
}

func TestNumericIDs(t *testing.T) {
	for s, want := range map[string]bool{"12": true, " 12": true, "12 ": true, "-1.5": true, "1e3": true, ".5": true,
		"1e+3": true, "1e-": false, "1e": false, "": false, "x": false, "1x": false, "+": false, "1.": true} {
		if isNumeric(s) != want {
			t.Errorf("is_numeric(%q)", s)
		}
	}
	if numericID(IntV(4)) != 4 || numericID(Str("4.9")) != 4 || numericID(Str("a")) != 0 || numericID(Value{}) != 0 {
		t.Error("numericID")
	}
}

func TestSlash(t *testing.T) {
	a := NewArray()
	a.Set("k", Str(`a"b`))
	a.Set("n", IntV(3))
	if got := jsonOf(t, Slash(ArrV(a))); got != `{"k":"a\\\"b","n":3}` {
		t.Errorf("%s", got)
	}
	if Slash(Str("\x00")).S != `\0` {
		t.Error("NUL")
	}
}

// failing is a store whose writes fail: those named at, after skip of
// them.
type failing struct {
	*store
	at   string
	skip *int
}

var errWrite = errors.New("write failed")

func fails(s *store, at string, skip int) failing { return failing{s, at, &skip} }

func (f failing) UpdateMeta(id int64, key string, v Value) error {
	if f.at == "meta" || f.at == key {
		if *f.skip == 0 {
			return errWrite
		}
		*f.skip--
	}
	return f.store.UpdateMeta(id, key, v)
}
func (f failing) DeleteMeta(id int64, key string) error {
	if f.at == "delete" {
		return errWrite
	}
	return f.store.DeleteMeta(id, key)
}
func (f failing) UpdatePost(a *Array) error {
	if f.at == "post" {
		return errWrite
	}
	return f.store.UpdatePost(a)
}
func (f failing) Insert(a *Array) (int64, error) {
	if f.at == "insert" {
		return 0, errWrite
	}
	return f.store.Insert(a)
}
func (f failing) SetMenuOrder(id, order int64) error {
	if f.at == "order" {
		return errWrite
	}
	return f.store.SetMenuOrder(id, order)
}

func fixture() *store {
	s := newStore(nil, []row{
		{ID: 10, Title: "R", Name: "r", Status: "private", MenuOrder: 1, Author: 1,
			Meta: [][]string{{"wpcf7_id", "5"}, {"action_type", "redirect"}, {"action_status", "on"}, {"_wp_old_slug", "x"}}},
		{ID: 11, Title: "M", Name: "m", Status: "private", Author: 1,
			Meta: [][]string{{"wpcf7_id", "5"}, {"action_type", "SendMail"}}},
	}, true)
	formsOf(s, []int64{5}, 7)
	s.nonces["wpcf7_redirect_page_metaboxes"] = "good"
	s.nonces["manage_cf7_redirect"] = "good"
	s.next, s.author = 20, 1
	return s
}

func posted(t *testing.T, raw string) *Array {
	v, ok := DecodeJSON(raw)
	if !ok {
		t.Fatal(raw)
	}
	return v.A
}

func TestSaveEdges(t *testing.T) {
	s := fixture()
	for _, raw := range []string{`{}`, `{"wpcf7-redirect":""}`, `{"wpcf7-redirect":{"actions":{}},"wpcf7_redirect_page_metaboxes_nonce":"bad"}`,
		`{"wpcf7-redirect":"x","wpcf7_redirect_page_metaboxes_nonce":"good"}`,
		`{"wpcf7-redirect":{"actions":"x"},"wpcf7_redirect_page_metaboxes_nonce":"good"}`} {
		if err := Save(s, 5, posted(t, raw)); err != nil {
			t.Fatal(err)
		}
	}
	if len(s.posts[5].meta) != 0 {
		t.Errorf("%v", s.posts[5].meta)
	}
	// The form's fields, an action of a type the port does not draw and
	// fields that are no list.
	raw := `{"wpcf7_redirect_page_metaboxes_nonce":"good","wpcf7-redirect":{"redirect_type":" a ","actions":{"10":"x","11":{"post_title":"No"}}}}`
	if err := Save(s, 5, posted(t, raw)); err != nil {
		t.Fatal(err)
	}
	if got := s.posts[5].meta; len(got) != 2 || got[0] != [2]string{"_wpcf7_redirect_redirect_type", "a"} || got[1][1] != "" {
		t.Errorf("%v", got)
	}
	if s.posts[11].Title != "M" || len(s.posts[10].meta) != 3 {
		t.Errorf("%v %v", s.posts[11].Title, s.posts[10].meta)
	}
	if err := Save(s, 5, posted(t, `{"wpcf7_redirect_page_metaboxes_nonce":"good","wpcf7-redirect":{"redirect_type":["x"],"blocks":"a\\b"}}`)); err != nil {
		t.Fatal(err)
	}
	for _, at := range []string{"_wpcf7_redirect_redirect_type", "_wpcf7_redirect_blocks", "delete", "post_title", "post"} {
		raw := `{"wpcf7_redirect_page_metaboxes_nonce":"good","wpcf7-redirect":{"blocks":"","actions":{"10":{"post_title":"T"}}}}`
		if at == "_wpcf7_redirect_blocks" {
			raw = `{"wpcf7_redirect_page_metaboxes_nonce":"good","wpcf7-redirect":{"redirect_type":"x"}}`
		}
		if err := Save(fails(fixture(), at, 0), 5, posted(t, raw)); err == nil {
			t.Errorf("%s: no error", at)
		}
	}
	// A title the host refuses: the error kept, the next action saved.
	s = newStore(nil, []row{
		{ID: 10, Title: "R", Status: "private", Author: 1, Meta: [][]string{{"wpcf7_id", "5"}, {"action_type", "redirect"}}},
		{ID: 12, Title: "S", Status: "private", Author: 1, Meta: [][]string{{"wpcf7_id", "5"}, {"action_type", "redirect"}}},
	}, true)
	formsOf(s, []int64{5}, 7)
	s.nonces["wpcf7_redirect_page_metaboxes"] = "good"
	raw = `{"wpcf7_redirect_page_metaboxes_nonce":"good","wpcf7-redirect":{"actions":{"10":{"post_title":"T"},"12":{"post_title":"U","page_id":"2"}}}}`
	if err := Save(fails(s, "post", 0), 5, posted(t, raw)); err != errWrite {
		t.Errorf("%v", err)
	}
	if s.posts[10].Title != "R" || s.posts[12].Title != "S" || firstMeta(s, 12, "page_id").String() != "2" {
		t.Errorf("%v %v", s.posts[12].Title, s.posts[12].meta)
	}
}

func request(t *testing.T, raw string) AjaxRequest {
	return AjaxRequest{Posted: posted(t, raw), Editor: editor(nil, "admin-ajax"),
		Tags: func(int64) MailTags { return MailTags{} }}
}

func TestAjaxEdges(t *testing.T) {
	notHandled := func(a Answer, err error) {
		t.Helper()
		if err != nil || !a.NotHandled || !a.Done() {
			t.Errorf("%v %v", a, err)
		}
	}
	notHandled(AddAction(fixture(), request(t, `{"wpcf7r_nonce":"good","data":{"post_id":"5","action_type":"SendMail"}}`)))
	notHandled(DuplicateAction(fixture(), request(t, `{"wpcf7r_nonce":"good","data":{"post_id":"11","form_id":"5"}}`)))
	if a, _ := DeleteAction(fixture(), request(t, `{"wpcf7r_nonce":"good","data":[]}`)); a.Done() {
		t.Errorf("%v", a)
	}
	if a, _ := SetMenuOrder(fixture(), request(t, `{"wpcf7r_nonce":"good","data":{}}`)); a.Done() {
		t.Errorf("%v", a)
	}
	for _, f := range []func(Store, AjaxRequest) (Answer, error){AddAction, DeleteAction, DuplicateAction, SetMenuOrder} {
		if a, _ := f(fixture(), request(t, `{"wpcf7r_nonce":"bad"}`)); a.Status != 403 {
			t.Errorf("%v", a)
		}
	}
	if a, _ := DuplicateAction(fixture(), request(t, `{"wpcf7r_nonce":"good","data":"x"}`)); a.Body != `{"action_row":""}` {
		t.Errorf("%v", a)
	}
	for _, c := range []struct {
		at   string
		skip int
		f    func(Store, AjaxRequest) (Answer, error)
		raw  string
	}{
		{"insert", 0, AddAction, `{"wpcf7r_nonce":"good","data":{"post_id":"5","action_type":"redirect"}}`},
		{"insert", 0, DuplicateAction, `{"wpcf7r_nonce":"good","data":{"post_id":"10","form_id":"5"}}`},
		{"meta", 0, DuplicateAction, `{"wpcf7r_nonce":"good","data":{"post_id":"10","form_id":"5"}}`},
		{"wpcf7_id", 1, DuplicateAction, `{"wpcf7r_nonce":"good","data":{"post_id":"10","form_id":"5"}}`},
		{"order", 0, SetMenuOrder, `{"wpcf7r_nonce":"good","data":{"order":"post[]=10"}}`},
	} {
		if _, err := c.f(fails(fixture(), c.at, c.skip), request(t, c.raw)); err == nil {
			t.Errorf("%s: no error", c.at)
		}
	}
	s := fixture()
	if a, _ := rowAnswer(s, request(t, `{}`), 99, MailTags{}); a.Body != `{"action_row":""}` {
		t.Errorf("%v", a)
	}
	if _, ok := LoadAction(s, 5); ok {
		t.Error("a form loaded as an action")
	}
	if canPost(s, 0, FormType, "x") {
		t.Error("post 0")
	}
	s.posts[12] = &fakePost{StoredPost: StoredPost{Type: PostType}}
	if canAction(s, IntV(12), "edit_post") {
		t.Error("an action of no form")
	}
	if hasKey(Str("x"), "a") {
		t.Error("hasKey")
	}
	// A copy leaves the old slugs out.
	if _, err := DuplicateAction(s, request(t, `{"wpcf7r_nonce":"good","data":{"post_id":"10","form_id":"5"}}`)); err != nil {
		t.Fatal(err)
	}
	for _, m := range s.posts[20].meta {
		if m[0] == "_wp_old_slug" {
			t.Error("old slug copied")
		}
	}
}

func TestDropdownPages(t *testing.T) {
	if DropdownPages(nil, "n", "i", "c", "None", "") != "" {
		t.Error("a menu of no pages")
	}
	pages := []Page{{ID: 1, Title: "A"}, {ID: 2, Parent: 1, Title: ""}, {ID: 3, Parent: 9, Title: "Orphan"}, {ID: 4, Parent: 4, Title: "Self"}}
	got := DropdownPages(pages, "n", "i", "c", "None", " 2")
	for _, want := range []string{`value="2" selected="selected">&nbsp;&nbsp;&nbsp;#2 (no title)`, `class="level-0" value="3">Orphan`, `value="4">Self`} {
		if !strings.Contains(got, want) {
			t.Errorf("%s: %s", want, got)
		}
	}
	if got := pageTree([]Page{{ID: 5, Parent: 8, Title: "B"}, {ID: 6, Parent: 8, Title: "C"}, {ID: 7, Parent: 5}}); len(got) != 3 || got[1].depth != 1 || got[2].page.ID != 6 {
		t.Errorf("%v", got)
	}
	if looseEqual(2, "x") || !looseEqual(2, "2.0") {
		t.Error("looseEqual")
	}
}

func TestConditionValues(t *testing.T) {
	got := ConditionRow("b", "g", "0", "[p]", FormMailTags(`[select s "A|a" "B|" "|0"] [text x]`), true)
	for _, want := range []string{`<option value="a"`, `<option value="B"`, `<option value=""` + "\n\t\t\t\t\t\t\t\t\t\t selected='selected'", `name="wpcf7-redirect[p][blocks][b][groups][g][0][if]" required`} {
		if !strings.Contains(got, want) {
			t.Errorf("%s", want)
		}
	}
}

func TestHoneypotEdges(t *testing.T) {
	p := &Plugin{Host: &fake{actions: []Action{{ID: 3, Fields: map[string]string{"action_type": "redirect"}},
		{ID: 4, Fields: map[string]string{"action_type": "honeypot"}}}}}
	h := &honeypots{names: map[int64]Value{4: Str("not a list")}}
	props := NewArray()
	props.Set("form", Value{})
	if err := p.Properties(h, props, 1); err != nil {
		t.Fatal(err)
	}
	if v, _ := props.Get("form"); v.K != Null {
		t.Errorf("%v", v)
	}
	if got := p.Validate(h, NewArray(), 1, NewArray()); got.Len() != 0 {
		t.Error("an invalid field")
	}
	list := NewArray()
	list.Append(Str("abc"))
	h.names[4] = ArrV(list)
	invalid := NewArray()
	invalid.Set("abc", Str("kept"))
	data := NewArray()
	data.Set("abc", Str("x"))
	if got := jsonOf(t, ArrV(p.Validate(h, invalid, 1, data))); got != `{"abc":"kept"}` {
		t.Errorf("%s", got)
	}
}

type refusing struct{ *honeypots }

func (refusing) SaveNames(int64, []string) error { return errWrite }

func TestHoneypotNamesNotSaved(t *testing.T) {
	p := &Plugin{Host: &fake{actions: []Action{{ID: 4, Fields: map[string]string{"action_type": "honeypot"}}}}}
	if err := p.Properties(refusing{&honeypots{names: map[int64]Value{}}}, NewArray(), 1); err == nil {
		t.Error("no error")
	}
}
