// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

import (
	"strings"
	"testing"
)

func TestNumericZeroIsPHPsLooseComparison(t *testing.T) {
	for s, want := range map[string]bool{
		"0": true, " 0 ": true, "\t-0\n": true, "+0.0": true, "0.": true, ".0": true, "00": true,
		"0e5": true, "0E-3": true, "0e+1": true,
		"": false, ".": false, "+": false, "-.": false, "1": false, "0.1": false, "0e": false,
		"0e+": false, "0x0": false, "0abc": false, "abc": false, "1e5": false, " ": false,
	} {
		if got := numericZero(s); got != want {
			t.Errorf("%q: %v", s, got)
		}
	}
}

func TestSerializeReadsKeysAsPHPComparesThem(t *testing.T) {
	rules := NewArray()
	rules.Set(" 0", ArrV(NewArray()))
	rules.Set("x", Str("no array"))
	entry := NewArray()
	entry.Set("then_field", Str("g"))
	entry.Set("and_rules", ArrV(rules))
	list := NewArray()
	list.Append(Str("no array"))
	list.Append(ArrV(entry))
	want := "show [g] if []  \"\"\n     and if []  \"\""
	if got := SerializeConditions(list); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTextOnly(t *testing.T) {
	s := NewArray()
	if TextOnly(s) {
		t.Error("no setting")
	}
	s.Set("conditions_ui", Str("text_only"))
	if !TextOnly(s) {
		t.Error("text_only")
	}
}

func TestAddPanel(t *testing.T) {
	got := AddPanel(Str("not panels"), "<p>x</p>")
	want := `{"wpcf7cf-conditional-panel":{"title":"Conditional fields","callback":"wpcf7cf_editor_panel_conditional","content":"<p>x<\/p>"}}`
	if s, _ := EncodeJSON(got); s != want {
		t.Errorf("got %s", s)
	}
	given := NewArray()
	given.Set("form-panel", Str("kept"))
	if s, _ := EncodeJSON(AddPanel(ArrV(given), "")); !strings.HasPrefix(s, `{"form-panel":"kept","wpcf7cf-conditional-panel":`) {
		t.Errorf("given panels: %s", s)
	}
}

func TestSavedConditions(t *testing.T) {
	posted := NewArray()
	if _, sent := SavedConditions(posted); sent {
		t.Error("no text")
	}
	posted.Set("wpcf7cf-settings-text", ArrV(NewArray()))
	if _, sent := SavedConditions(posted); sent {
		t.Error("a list")
	}
	posted.Set("wpcf7cf-settings-text", Str(`show [g] if [a] equals "1"`))
	if got, sent := SavedConditions(posted); !sent || got.Len() != 1 {
		t.Errorf("text: %v %v", got, sent)
	}
}

func TestCopiesAreMarkedAndRead(t *testing.T) {
	original := NewArray()
	original.Set("id", IntV(7))
	none := NewArray()
	MarkCopy(none, original)
	if _, ok := CopiedFrom(none); ok || none.Len() != 0 {
		t.Error("a copy without properties")
	}
	props := NewArray()
	props.Set("messages", Str("not a list"))
	duplicate := NewArray()
	duplicate.Set("properties", ArrV(props))
	MarkCopy(duplicate, original)
	if id, ok := CopiedFrom(duplicate); !ok || id != 7 {
		t.Errorf("marked: %d %v", id, ok)
	}
	for _, v := range []Value{IntV(0), {}} {
		props.Set("messages", ArrV(NewArray()))
		m, _ := props.Get("messages")
		m.A.Set(copiedKey, v)
		if _, ok := CopiedFrom(duplicate); ok {
			t.Errorf("%v names no original", v)
		}
	}
	props.Set("messages", ArrV(NewArray()))
	m, _ := props.Get("messages")
	m.A.Set(copiedKey, Str("0"))
	if id, ok := CopiedFrom(duplicate); !ok || id != 0 {
		t.Error(`"0" is not 0 to !==`)
	}
	props.Set("messages", Str("x"))
	if _, ok := CopiedFrom(duplicate); ok {
		t.Error("messages that are not a list")
	}
	props.Set("messages", ArrV(NewArray()))
	if _, ok := CopiedFrom(duplicate); ok {
		t.Error("no mark")
	}
}

func TestAbsint(t *testing.T) {
	for in, want := range map[string]int64{"5": 5, "-5": 5, "x": 0, "-9223372036854775808": 0} {
		if got := Absint(Str(in)); got != want {
			t.Errorf("%s: %d", in, got)
		}
	}
}

func TestEditsForm(t *testing.T) {
	for query, want := range map[string]bool{
		`{}`: false, `{"page":["wpcf7"]}`: false, `{"page":"wpcf7"}`: false, `{"page":"wpcf7","post":"1"}`: true,
		`{"page":"wpcf7-new"}`: true, `{"page":"wpcf7cf","post":"1"}`: false,
	} {
		v, _ := DecodeJSON(query)
		if got := EditsForm(v.A); got != want {
			t.Errorf("%s: %v", query, got)
		}
	}
}

func TestConditionsThatDoNotMatch(t *testing.T) {
	for _, s := range []string{"show ", "show [g", "show [g] if", "and", "and if [a", "and if [a]", "and if [a]x",
		"and if [a] equal", "show x and if [a]"} {
		if got := conditionMatches(s); len(got) != 0 {
			t.Errorf("%q: %v", s, got)
		}
	}
	if got := conditionMatches(`show [g] if [a] equals "x" "y`); len(got) != 1 || got[0].value != `x" ` {
		t.Errorf("last quote: %v", got)
	}
	if EscTextarea("\xff") != "" {
		t.Error("text that is not UTF-8")
	}
}
