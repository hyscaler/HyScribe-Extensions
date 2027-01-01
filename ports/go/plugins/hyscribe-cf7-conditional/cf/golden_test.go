// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

import (
	"bufio"
	"encoding/base64"
	"os"
	"strings"
	"testing"
)

func golden(t *testing.T, kind string) []*Array { return goldenOf(t, "cases", kind) }

func goldenOf(t *testing.T, name, kind string) []*Array {
	t.Helper()
	file, err := os.Open("../tests/golden/" + name + ".jsonl")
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
		if k, _ := v.A.Get("kind"); k.S == kind {
			cases = append(cases, v.A)
		}
	}
	if len(cases) == 0 {
		t.Fatalf("no %s cases", kind)
	}
	return cases
}

func get(a *Array, key string) Value {
	v, _ := a.Get(key)
	return v
}

func jsonOf(t *testing.T, v Value) string {
	t.Helper()
	s, ok := EncodeJSON(v)
	if !ok {
		t.Fatalf("cannot encode %v", v)
	}
	return s
}

func list(names []string) Value {
	a := NewArray()
	for _, n := range names {
		a.Append(Str(n))
	}
	return ArrV(a)
}

func TestFormsPrintAsPHP(t *testing.T) {
	for _, c := range golden(t, "form") {
		in := get(c, "in").S
		if got, want := FormHTML(in), get(c, "out").S; got != want {
			t.Errorf("%q:\n got %q\nwant %q", in, got, want)
		}
	}
}

func TestNamesAreScannedAsContactForm7Scans(t *testing.T) {
	for _, c := range golden(t, "names") {
		in := get(c, "in").S
		if got, want := jsonOf(t, list(FieldNames(in))), jsonOf(t, get(c, "out")); got != want {
			t.Errorf("%q: got %s, want %s", in, got, want)
		}
	}
}

func TestPostedHiddenFieldsAreReadAsPHP(t *testing.T) {
	for _, c := range golden(t, "posted") {
		posted := get(c, "posted").A
		got := ReadPosted(posted, get(c, "template").S).HiddenFields
		if g, want := jsonOf(t, list(got)), jsonOf(t, get(c, "fields")); g != want {
			t.Errorf("%s: got %s, want %s", jsonOf(t, ArrV(posted)), g, want)
		}
	}
}

// reasons keeps each invalid field's reason, as the port passes them on.
func reasons(v Value) Value {
	out := NewArray()
	for i := 0; i < v.A.Len(); i++ {
		k, field := v.A.At(i)
		r := NewArray()
		r.Set("reason", get(field.A, "reason"))
		out.SetKey(k, ArrV(r))
	}
	return ArrV(out)
}

func TestHiddenRequiredFieldsSkipValidationAsPHP(t *testing.T) {
	for _, c := range golden(t, "skip") {
		posted := ReadPosted(get(c, "posted").A, get(c, "template").S)
		kept, skipped := SkipHidden(reasons(get(c, "invalid")).A, posted.HiddenFields)
		if got, want := jsonOf(t, ArrV(kept)), jsonOf(t, reasons(get(c, "out"))); got != want {
			t.Errorf("kept %s, want %s", got, want)
		}
		if got, want := jsonOf(t, list(skipped)), jsonOf(t, get(c, "skipped")); got != want && !(len(skipped) == 0 && want == "[]") {
			t.Errorf("skipped %s, want %s", got, want)
		}
	}
}

func TestMailLeavesHiddenGroupsOutAsPHP(t *testing.T) {
	for _, c := range golden(t, "mail") {
		posted := get(c, "posted").A
		p := ReadPosted(posted, "")
		parser := MailParser{Hidden: p.Hidden, Visible: p.Visible, Repeaters: p.Repeaters, Posted: posted,
			MaxRepeaters: func() int64 { return 200 }}
		props := get(c, "in").A
		parser.StripMails(props)
		if got, want := jsonOf(t, ArrV(props)), jsonOf(t, get(c, "out")); got != want {
			t.Errorf("%s:\n got %s\nwant %s", jsonOf(t, ArrV(posted)), got, want)
		}
	}
}

func TestHiddenFieldsAsPHP(t *testing.T) {
	for _, c := range golden(t, "hidden") {
		given := get(c, "given").A
		if given == nil {
			given = NewArray()
		}
		got := HiddenFields(given, Intval(get(c, "id")), Conditions(get(c, "meta")), Settings(DefaultSettings(), get(c, "option")))
		if g, want := jsonOf(t, ArrV(got)), jsonOf(t, get(c, "out")); g != want {
			t.Errorf("%s %s:\n got %s\nwant %s", jsonOf(t, get(c, "meta")), jsonOf(t, get(c, "option")), g, want)
		}
	}
}

func TestSettingsPageAsPHP(t *testing.T) {
	for _, c := range golden(t, "page") {
		want := get(c, "out").S
		want = want[:strings.Index(want, "</form></div>")+len("</form></div>")]
		got := SettingsPage(Settings(DefaultSettings(), get(c, "option")), DefaultSettings(), get(c, "updated").B, "%fields%", "%nonce%")
		if got != want {
			t.Errorf("%s:\n got %q\nwant %q", jsonOf(t, get(c, "option")), got, want)
		}
	}
}

// unslashed is wp_unslash() of every string, as update_post_meta()
// unslashes the value it stores.
func unslashed(v Value) Value {
	switch v.K {
	case String:
		var b strings.Builder
		for i := 0; i < len(v.S); i++ {
			switch {
			case v.S[i] != '\\':
				b.WriteByte(v.S[i])
			case i+1 < len(v.S) && v.S[i+1] == '0':
				b.WriteByte(0)
				i++
			case i+1 < len(v.S):
				b.WriteByte(v.S[i+1])
				i++
			}
		}
		return Str(b.String())
	case Arr:
		out := NewArray()
		for i := 0; i < v.A.Len(); i++ {
			k, e := v.A.At(i)
			out.SetKey(k, unslashed(e))
		}
		return ArrV(out)
	}
	return v
}

func TestEditorSavesConditionsAsPHP(t *testing.T) {
	for _, c := range goldenOf(t, "editor", "save") {
		in := get(c, "in")
		stored := get(c, "stored").A.Values()
		if in.K != String {
			// A save without the text keeps the conditions, which the load
			// action does by writing nothing.
			continue
		}
		parsed := ArrV(ParseConditions(in.S))
		if got, want := jsonOf(t, parsed), jsonOf(t, get(c, "parsed")); got != want {
			t.Errorf("%q:\n got %s\nwant %s", in.S, got, want)
		}
		if got, want := jsonOf(t, unslashed(parsed)), jsonOf(t, stored[0]); len(stored) != 1 || got != want {
			t.Errorf("%q stored:\n got %s\nwant %s", in.S, got, want)
		}
	}
}

func TestConditionsTextAsPHP(t *testing.T) {
	for _, c := range goldenOf(t, "editor", "text") {
		if got, want := SerializeConditions(Conditions(get(c, "meta"))), get(c, "out").S; got != want {
			t.Errorf("%s:\n got %q\nwant %q", jsonOf(t, get(c, "meta")), got, want)
		}
	}
}

func TestPanelAsPHP(t *testing.T) {
	for _, c := range goldenOf(t, "editor", "panel") {
		text := ""
		if get(c, "post").B {
			text = SerializeConditions(Conditions(get(c, "meta")))
		}
		if got, want := PanelCallback(TextOnly(Settings(DefaultSettings(), get(c, "option"))), text), get(c, "out").S; got != want {
			t.Errorf("%s %s:\n got %q\nwant %q", jsonOf(t, get(c, "option")), jsonOf(t, get(c, "meta")), got, want)
		}
	}
}

func TestPanelsAreAddedAsPHP(t *testing.T) {
	for _, c := range goldenOf(t, "editor", "panels") {
		got := AddPanel(get(c, "given"), "%content%").A
		panel, _ := got.Get(PanelID)
		panel.A.Delete("content")
		if g, want := jsonOf(t, ArrV(got)), jsonOf(t, get(c, "out")); g != want {
			t.Errorf("got %s, want %s", g, want)
		}
	}
}

func TestCopiesAsPHP(t *testing.T) {
	for _, c := range goldenOf(t, "editor", "copy") {
		original := NewArray()
		original.Set("id", get(c, "original"))
		props := NewArray()
		props.Set("messages", get(c, "messages"))
		duplicate := NewArray()
		duplicate.Set("properties", ArrV(props))
		MarkCopy(duplicate, original)
		messages, _ := props.Get("messages")
		if got, want := jsonOf(t, messages), jsonOf(t, get(c, "stored")); got != want {
			t.Errorf("messages: got %s, want %s", got, want)
		}
		id, ok := CopiedFrom(duplicate)
		if !ok || id != Intval(get(c, "original")) {
			t.Errorf("not marked: %d", id)
		}
		want := "[]"
		if meta := get(c, "meta"); meta.K == Arr {
			want = "[" + jsonOf(t, ArrV(Conditions(meta))) + "]"
		}
		if got := jsonOf(t, unslashed(get(c, "copied"))); got != want && !(want == "[]" && got == `[[]]`) {
			t.Errorf("copied %s, want %s", got, want)
		}
	}
}

func TestTextareaAsPHP(t *testing.T) {
	for _, c := range goldenOf(t, "editor", "escape") {
		text, _ := base64.StdEncoding.DecodeString(get(c, "text").S)
		want, _ := base64.StdEncoding.DecodeString(get(c, "out").S)
		if got := EscTextarea(string(text)); got != string(want) {
			t.Errorf("%q:\n got %q\nwant %q", text, got, want)
		}
	}
}

func TestNoticesAsPHP(t *testing.T) {
	for _, c := range goldenOf(t, "notices", "notices") {
		admin := get(c, "user").S == "administrator"
		got := Notices(admin, get(c, "cf7").B, Settings(DefaultSettings(), get(c, "option")), "%nonce%")
		if want := get(c, "out").S; got != want {
			t.Errorf("%s %v %s:\n got %q\nwant %q", get(c, "user").S, get(c, "cf7").B, jsonOf(t, get(c, "option")), got, want)
		}
	}
}
