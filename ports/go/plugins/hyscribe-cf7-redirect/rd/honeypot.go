// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import "strings"

// The honeypot action: render_actions_elements() on
// wpcf7_contact_form_properties adds its text fields to the form, its
// style hides them in the footer and handle_validation_actions() on
// wpcf7_validate marks a submission that filled one invalid.

// Honeypots is what the honeypot asks of WordPress beside the actions.
type Honeypots interface {
	// Names is get_post_meta( $id, 'honeypot_names', true ).
	Names(id int64) Value
	// SaveNames is update_post_meta( $id, 'honeypot_names', $names ).
	SaveNames(id int64, names []string) error
	// Rand is rand( $min, $max ).
	Rand(min, max int64) int64
}

var (
	vowels     = []string{"a", "e", "i", "o", "u"}
	consonants = []string{"b", "c", "d", "f", "g", "h", "j", "k", "l", "m", "n", "p", "r", "s", "t", "v", "w", "x", "y", "z"}
)

// randomName is readable_random_string(): three consonants each followed
// by a vowel.
func randomName(h Honeypots) string {
	var b strings.Builder
	for i := 0; i < 3; i++ {
		b.WriteString(consonants[h.Rand(0, 19)])
		b.WriteString(vowels[h.Rand(0, 4)])
	}
	return b.String()
}

// names are an honeypot's names as foreach takes the stored value: an
// array's values as text, nothing for anything else.
func names(v Value) []string {
	if v.K != Arr {
		return nil
	}
	var out []string
	for _, x := range v.A.Values() {
		out = append(out, x.String())
	}
	return out
}

// Properties is render_actions_elements(): each active action of the
// form's default rule in the query's order, an honeypot's names made and
// kept where it has none and its fields added to the form. The names of
// each honeypot met for the first time in the request are kept for the
// footer's styles.
func (p *Plugin) Properties(h Honeypots, props *Array, form int64) error {
	for _, a := range p.Host.Actions(form) {
		if class(a.Type()) != "honeypot" {
			continue
		}
		if p.rendered == nil {
			p.rendered = map[int64]bool{}
		}
		if !p.rendered[a.ID] {
			p.rendered[a.ID] = true
			p.styled = append(p.styled, a.ID)
		}
		stored := h.Names(a.ID)
		list := names(stored)
		if !stored.Truthy() {
			list = nil
			for i, n := int64(1), h.Rand(1, 4); i <= n; i++ {
				list = append(list, randomName(h))
			}
			if err := h.SaveNames(a.ID, list); err != nil {
				return err
			}
		}
		if f, ok := props.Get("form"); ok && f.K != Null {
			text := f.String()
			for _, name := range list {
				text += "<p class='" + name + "'>[text " + name + "]</p>"
			}
			props.Set("form", Str(text))
		}
	}
	return nil
}

// FooterStyles is what render_callback_once()'s wp_footer prints: for
// each honeypot the form showed, a style hiding each of its fields.
func (p *Plugin) FooterStyles(h Honeypots) string {
	var b strings.Builder
	for _, id := range p.styled {
		for _, name := range names(h.Names(id)) {
			b.WriteString(Kses("<style>." + name + "{transform:scale(0);position: absolute;z-index: -10;}</style>"))
		}
	}
	return b.String()
}

// Kses is wp_kses( $html, array( 'style' => array() ) ) of a style tag
// around a rule: its text kept, anything that is not the tag taken off.
func Kses(html string) string {
	inner := strings.TrimSuffix(strings.TrimPrefix(html, "<style>"), "</style>")
	if strings.ContainsAny(inner, "<>") {
		inner = strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace(inner)
	}
	return "<style>" + inner + "</style>"
}

// Validate is handle_validation_actions() over the invalid fields as
// the Contact Forms port gives them and the posted data: each active
// honeypot's filled fields, of the first type of action with results,
// made invalid after those already invalid, a field already invalid kept
// as it is.
func (p *Plugin) Validate(h Honeypots, invalid *Array, form int64, posted *Array) *Array {
	var filled []string
	any := false
	for _, a := range Ordered(p.Host.Actions(form)) {
		if class(a.Type()) != "honeypot" {
			continue
		}
		list := names(h.Names(a.ID))
		if len(list) == 0 {
			continue
		}
		any = true
		for _, name := range list {
			if v, ok := posted.Get(name); ok && v.Truthy() {
				filled = append(filled, name)
			}
		}
	}
	if !any {
		return invalid
	}
	for _, name := range filled {
		if _, ok := invalid.Get(name); ok {
			continue
		}
		reason := NewArray()
		reason.Set("reason", Str("Something went wrong"))
		reason.Set("idref", Value{})
		invalid.Set(name, ArrV(reason))
	}
	return invalid
}
