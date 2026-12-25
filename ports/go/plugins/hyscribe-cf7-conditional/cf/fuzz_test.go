// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// The parsers of what a visitor posts or a site stores: none panics, and
// each answer keeps the shape PHP's has.

func FuzzJSON(f *testing.F) {
	for _, s := range []string{`{"a":[1,2.5,"\u00e9"]}`, `[]`, `"\ud83d\ude00"`, `["g1",7,true]`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v, ok := DecodeJSON(s)
		if !ok {
			return
		}
		out, ok := EncodeJSON(v)
		if !ok {
			// A number past a float's range decodes to INF, which
			// json_encode() refuses, as in PHP.
			return
		}
		if !utf8.ValidString(out) {
			t.Fatalf("%q: %q", s, out)
		}
		again, _ := DecodeJSON(out)
		second, _ := EncodeJSON(again)
		third, _ := DecodeJSON(second)
		if back, _ := EncodeJSON(third); back != second {
			t.Errorf("%q: %s then %s", s, second, back)
		}
	})
}

func FuzzFormHTML(f *testing.F) {
	for _, s := range []string{"[group g inline clear_on_hide class:x]a[/group]", "[group a", "[/group][group\nb]", "[group <b>]"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := FormHTML(s)
		if !strings.Contains(s, "[group ") && !strings.Contains(s, "[/group") && out != s {
			t.Errorf("%q: changed to %q", s, out)
		}
	})
}

func FuzzFieldNames(f *testing.F) {
	for _, s := range []string{"[text a][[text b]][email* c.d]", "[select s \"a|b\"]", "[text\u3000u]", "[textarea t]x[/textarea]"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		for _, name := range FieldNames(s) {
			if !isName(name) && !isName(strings.ReplaceAll(name, "_", ".")) || strings.Contains(name, ".") {
				t.Errorf("%q: name %q", s, name)
			}
		}
	})
}

func FuzzMailParser(f *testing.F) {
	for _, s := range []string{"[g1]a[/g1] [!g2]b[/!g2]", "[r]x [r:index] [a][/r]", "[/a]\n [b]", "[ ! g ]x[ / ! g ]"} {
		f.Add(s, `["g1","r"]`, `["g2"]`, `["r"]`, "3")
	}
	f.Fuzz(func(t *testing.T, s, visible, hidden, repeaters, count string) {
		posted := NewArray()
		posted.Set("_wpcf7cf_visible_groups", Str(visible))
		posted.Set("_wpcf7cf_hidden_groups", Str(hidden))
		posted.Set("_wpcf7cf_repeaters", Str(repeaters))
		posted.Set("r_count", Str(count))
		p := ReadPosted(posted, "")
		parser := MailParser{Hidden: p.Hidden, Visible: p.Visible, Repeaters: p.Repeaters, Posted: posted,
			MaxRepeaters: func() int64 { return 5 }}
		props := NewArray()
		mail := NewArray()
		mail.Set("body", Str(s))
		props.Set("mail", ArrV(mail))
		parser.StripMails(props)
		if utf8.ValidString(s) && !utf8.ValidString(get(get(props, "mail").A, "body").S) {
			t.Errorf("%q: invalid UTF-8 out", s)
		}
	})
}

func FuzzReadPosted(f *testing.F) {
	for _, s := range []string{"[group g1][text a][/group]", "[repeater r][group g][text a][/group][/repeater]"} {
		f.Add(s, `["a","a[]","a__1"]`, `["g1","g__1"]`, `[]`)
	}
	f.Fuzz(func(t *testing.T, template, fields, hidden, visible string) {
		posted := NewArray()
		posted.Set("_wpcf7cf_hidden_group_fields", Str(fields))
		posted.Set("_wpcf7cf_hidden_groups", Str(hidden))
		posted.Set("_wpcf7cf_visible_groups", Str(visible))
		listed, _ := DecodeJSON(fields)
		for _, name := range ReadPosted(posted, template).HiddenFields {
			// Only a reported field, or its name without "[]", is skipped.
			if !among(name, listed) && !among(name+"[]", listed) {
				t.Errorf("%q skipped, not reported in %s", name, fields)
			}
		}
	})
}

// conditionsRegex is WPCF7CF_REGEX_CONDITIONS. Go's regexp takes Perl's
// leftmost-first choices, which PCRE makes for a pattern with no
// backreference or lookaround, so its matches are preg_match_all()'s.
var conditionsRegex = regexp.MustCompile(`(?m)(?:show \[([^\]]*?)\]|and) if \[([^\]]*?)\] (?:(equals \(regex\)|not equals \(regex\)|equals|not equals|greater than or equals|greater than|less than or equals|less than|is empty|not empty|function)(?: "(.*)")?)`)

func FuzzConditions(f *testing.F) {
	for _, s := range []string{`show [g] if [a] equals "1"`, "and if [a] not equals (regex) \"x\"y\"\nshow [] if [b] is empty",
		`show [g] if [a] equals "say "hi" now" and more"`, "show [g\n1] if [a] equals\"1\" show [h] if [b] function \"f\""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		var want []rule
		for _, m := range conditionsRegex.FindAllStringSubmatch(s, -1) {
			want = append(want, rule{m[1], m[2], m[3], m[4]})
		}
		got := conditionMatches(s)
		if len(got) != len(want) {
			t.Fatalf("%q: %d matches, want %d", s, len(got), len(want))
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("%q: %#v, want %#v", s, got[i], want[i])
			}
		}
		// The text the conditions print reads back as the same conditions
		// once a rule without a group has joined the one before it. The
		// host takes only UTF-8.
		if !utf8.ValidString(s) {
			return
		}
		parsed := ParseConditions(s)
		again := ParseConditions(SerializeConditions(parsed))
		if a, b := jsonOf(t, ArrV(again)), jsonOf(t, ArrV(ParseConditions(SerializeConditions(again)))); a != b {
			t.Errorf("%q: %s then %s", s, a, b)
		}
	})
}
