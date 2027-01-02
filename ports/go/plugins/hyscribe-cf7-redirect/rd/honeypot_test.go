// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import (
	"regexp"
	"strings"
	"testing"
)

// honeypots answers Honeypots from a golden case's actions, rand from a
// list of draws.
type honeypots struct {
	names map[int64]Value
	saved map[int64][]string
	draws []int64
}

func (h *honeypots) Names(id int64) Value {
	if v, ok := h.names[id]; ok {
		return v
	}
	return Str("")
}

func (h *honeypots) SaveNames(id int64, names []string) error {
	if h.saved == nil {
		h.saved = map[int64][]string{}
	}
	h.saved[id] = names
	list := NewArray()
	for _, n := range names {
		list.Append(Str(n))
	}
	h.names[id] = ArrV(list)
	return nil
}

func (h *honeypots) Rand(min, max int64) int64 {
	if len(h.draws) == 0 {
		return min
	}
	d := h.draws[0]
	h.draws = h.draws[1:]
	return d
}

func honeypotsOf(c Value) *honeypots {
	h := &honeypots{names: map[int64]Value{}}
	if list := field(c, "actions"); list.K == Arr {
		for _, a := range list.A.Values() {
			if names := field(a, "honeypot_names"); names.K == Arr {
				h.names[Intval(field(a, "id"))] = names
			}
		}
	}
	return h
}

var generated = regexp.MustCompile(`^(<p class='([bcdfghjklmnprstvwxyz][aeiou]){3}'>\[text ([bcdfghjklmnprstvwxyz][aeiou]){3}\]</p>){1,4}$`)

func TestHoneypotFieldsAsPHP(t *testing.T) {
	n := 0
	for _, c := range golden(t) {
		kind := field(c, "kind").S
		if kind != "submit" && kind != "page" {
			continue
		}
		name := field(c, "name").S
		before, after := field(c, "properties_before").S, field(c, "properties_after").S
		p := &Plugin{Host: &fake{actions: goldenActions(field(c, "actions"))}}
		h := honeypotsOf(c)
		props := NewArray()
		props.Set("form", Str(before))
		if err := p.Properties(h, props, 6); err != nil {
			t.Fatal(err)
		}
		got := field(ArrV(props), "form").S
		if h.saved != nil {
			// Names PHP drew at random: the port draws its own, of the
			// same form.
			if !strings.HasPrefix(got, before) || !generated.MatchString(got[len(before):]) ||
				!strings.HasPrefix(after, before) || !generated.MatchString(after[len(before):]) {
				t.Errorf("%s: %q", name, got[len(before):])
			}
		} else if got != after {
			t.Errorf("%s:\n got %q\nwant %q", name, got, after)
		}
		if kind == "page" {
			var want strings.Builder
			for _, s := range field(c, "styles").A.Values() {
				want.WriteString(s.S)
			}
			if styles := p.FooterStyles(h); styles != want.String() {
				t.Errorf("%s: styles %q", name, styles)
			}
		}
		n++
	}
	if n != 32 {
		t.Errorf("%d cases", n)
	}
}

func TestHoneypotValidationAsPHP(t *testing.T) {
	n := 0
	for _, c := range golden(t) {
		if field(c, "kind").S != "submit" {
			continue
		}
		name := field(c, "name").S
		p := &Plugin{Host: &fake{actions: goldenActions(field(c, "actions"))}}
		invalid := NewArray()
		if v := field(c, "invalid_before"); v.K == Arr {
			invalid = v.A
		}
		posted := field(c, "post")
		got := p.Validate(honeypotsOf(c), invalid, 6, posted.A)
		if g, want := jsonOf(t, ArrV(got)), jsonOf(t, field(c, "invalid_after")); g != want && !(g == "[]" && want == "{}") {
			t.Errorf("%s:\n got %s\nwant %s", name, g, want)
		}
		n++
	}
	if n != 29 {
		t.Errorf("%d submission cases", n)
	}
}

func TestHoneypotNamesAreDrawnAsPHP(t *testing.T) {
	p := &Plugin{Host: &fake{actions: []Action{{ID: 3, Fields: map[string]string{"action_type": "honeypot"}}}}}
	// rand( 1, 4 ) names, each three consonants and vowels.
	h := &honeypots{names: map[int64]Value{}, draws: []int64{2, 19, 0, 0, 4, 5, 1, 1, 2, 3, 3, 4, 0}}
	props := NewArray()
	if err := p.Properties(h, props, 1); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(h.saved[3], " "); got != "zabuhe cifoga" {
		t.Errorf("drew %q", got)
	}
	if _, ok := props.Get("form"); ok {
		t.Error("a form was added")
	}
	if got := p.FooterStyles(h); !strings.Contains(got, "<style>.cifoga{") {
		t.Errorf("styles %q", got)
	}
	if got := Kses("<style>a<b>c</style>"); got != "<style>a&lt;b&gt;c</style>" {
		t.Errorf("kses %q", got)
	}
}
