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

func TestFormsList(t *testing.T) {
	empty := FormsList(nil)
	if !strings.Contains(empty, `<tr class="no-items"><td class="colspanchange" colspan="2">No contact forms found.</td></tr>`) {
		t.Errorf("no forms: %s", empty)
	}
	got := FormsList([]FormRow{
		{Title: `<b>"A"</b>`, Conditions: 2, Link: `/hs-admin/options-general?page=wpcf7cf-conditions&form=7`},
		{Title: "", Conditions: 0},
	})
	for _, part := range []string{
		`<a class="row-title" href="/hs-admin/options-general?page=wpcf7cf-conditions&amp;form=7">&lt;b&gt;&quot;A&quot;&lt;/b&gt;</a></strong></td><td>2</td>`,
		`<strong>(no title)</strong></td><td>0</td>`,
	} {
		if !strings.Contains(got, part) {
			t.Errorf("missing %s in %s", part, got)
		}
	}
	if strings.Contains(got, "no-items") {
		t.Error("no-items with forms")
	}
}

func TestEditorPage(t *testing.T) {
	e := Editor{Title: "Form & <x>", Template: "[group g]\r\n[/group]", Text: `show [g] if [a] equals "1"`,
		Action: "/hs-admin/options-general?page=wpcf7cf-conditions&form=3", Back: "/hs-admin/options-general?page=wpcf7cf-conditions",
		Nonce: "abc", TextOnly: true}
	got := e.Page()
	for _, part := range []string{
		`<strong>Form &amp; &lt;x&gt;</strong>`,
		`<form method="post" action="/hs-admin/options-general?page=wpcf7cf-conditions&amp;form=3" id="wpcf7-admin-form-element">`,
		`<input type="hidden" id="_wpnonce" name="_wpnonce" value="abc" />`,
		`<textarea id="wpcf7-form" hidden readonly>[group g]&#xD;` + "\n" + `[/group]</textarea>`,
		`<div id="contact-form-editor">` + Panel(true, e.Text) + `</div>`,
		`name="wpcf7cf-save"`,
	} {
		if !strings.Contains(got, part) {
			t.Errorf("missing %s in %s", part, got)
		}
	}
	if strings.Contains(got, "Conditions saved.") {
		t.Error("notice before a save")
	}
	e.Saved = true
	if !strings.Contains(e.Page(), `<div id="message" class="notice notice-success is-dismissible"><p>Conditions saved.</p></div>`) {
		t.Error("no notice after a save")
	}
	if NonceAction(12) != "wpcf7cf-save-conditions_12" {
		t.Error(NonceAction(12))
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
