// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import (
	"errors"
	"strings"
)

// Specials are the special mail-tags the Contact Forms port hands over with
// a submission, as wpcf7_special_mail_tags answers each without HTML.
type Specials struct{ Tags *Array }

// The names Contact Form 7's own wpcf7_special_mail_tag() answers.
var ownSpecial = []string{"_remote_ip", "_user_agent", "_url", "_date", "_time", "_invalid_fields", "_contact_form_title"}

var postSpecial = []string{"_post_id", "_post_name", "_post_title", "_post_url", "_post_author", "_post_author_email"}

var siteSpecial = []string{"_site_title", "_site_description", "_site_url", "_site_domain", "_site_admin_email"}

var userSpecial = []string{"_user_login", "_user_email", "_user_url", "_user_first_name", "_user_last_name",
	"_user_nickname", "_user_display_name"}

func in(name string, list []string) bool {
	for _, held := range list {
		if held == name {
			return true
		}
	}
	return false
}

// Value is what CF7's wpcf7_special_mail_tags callbacks answer for name; an
// error for a tag the port does not answer, so it is not sent empty.
func (sp Specials) Value(name string, given Value) (Value, error) {
	own := name
	if strings.HasPrefix(own, "wpcf7.") {
		own = "_" + own[len("wpcf7."):]
	}
	held := func(tag string) (Value, error) {
		if v, ok := sp.Tags.Get(tag); ok {
			return v, nil
		}
		return Value{}, errors.New("The special mail-tag [" + name + "] is not ported.")
	}
	switch {
	case in(own, ownSpecial):
		return held(own)
	case strings.HasPrefix(name, "_post_"):
		if _, none := sp.Tags.Get("_post_id"); none {
			return Str(""), nil
		}
		if in(name, postSpecial) {
			return held(name)
		}
	case in(name, siteSpecial), in(name, userSpecial):
		return held(name)
	}
	return given, nil
}

// SpecialFunc is wpcf7_special_mail_tags as the webhook applies it: the
// port's answers, then other extensions'.
type SpecialFunc func(name string, given Value) (Value, error)

// SpecialData is get_data_from_special_mail_tags() before its filter.
func SpecialData(props *Array, post *Array, special SpecialFunc) (*Array, error) {
	data := NewArray()
	setting, _ := props.Get("special_mail_tags")
	if !setting.Truthy() {
		return data, nil
	}
	for _, t := range SpecialTags(setting.String()) {
		value := Str("")
		if field, raw := rawField(t.Tag); raw {
			posted, _ := post.Get(field)
			value = slashDeep(posted)
			if posted.K == Null {
				value = Str("")
			}
		}
		v, err := special(t.Tag, value)
		if err != nil {
			return nil, err
		}
		data.SetKey(KeyOf(t.Key), v)
	}
	return data, nil
}

// rawField is the field a `_raw_` mail-tag reads $_POST of, as
// WPCF7_MailTag names it.
func rawField(tag string) (string, bool) {
	rest, ok := strings.CutPrefix(tag, "_raw_")
	body := strings.TrimSuffix(rest, "\n")
	if !ok || body == "" || strings.Contains(body, "\n") {
		return "", false
	}
	return strings.ReplaceAll(strings.Trim(body, phpTrim), ".", "_"), true
}

func slashDeep(v Value) Value {
	switch v.K {
	case String:
		return Str(Slash(v.S))
	case Arr:
		out := NewArray()
		for i := 0; i < v.A.Len(); i++ {
			k, item := v.A.At(i)
			out.SetKey(k, slashDeep(item))
		}
		return ArrV(out)
	}
	return v
}

// The form-tag types whose values may have pipes (`selectable-values`).
var selectable = []string{"select", "select*", "checkbox", "checkbox*", "radio", "acceptance"}

var errNested = errors.New("A posted field holds a list inside a list, which the plugin stops on.")

// FormData is get_data_from_contact_form() before its filter: each field's
// value through its pipes and free text, keyed by its `webhook:` option.
func FormData(tags []Tag, post *Array) (*Array, error) {
	data := NewArray()
	for _, tag := range tags {
		if !Str(tag.Name).Truthy() {
			continue
		}
		value, ok := post.Get(tag.Name)
		if !ok {
			value = Str("")
		}
		if err := flat(value); err != nil {
			return nil, err
		}
		value, err := pipe(value, tag)
		if err != nil {
			return nil, err
		}
		if value, err = freeText(value, tag, post); err != nil {
			return nil, err
		}
		key := tag.Name
		if named := tag.Option("webhook"); len(named) > 0 && Str(named[0]).Truthy() {
			key = named[0]
		}
		data.SetKey(KeyOf(key), value)
	}
	return data, nil
}

func flat(v Value) error {
	for _, item := range v.A.Values() {
		if item.K == Arr {
			return errNested
		}
	}
	return nil
}

// pipe is get_value_from_pipes(): wp_unslash() again, then each value's
// pipe.
func pipe(value Value, tag Tag) (Value, error) {
	if !in(tag.Type, selectable) || len(tag.Pipes) == 0 {
		return value, nil
	}
	if value.K != Arr {
		return doPipe(Unslash(value.String()), tag.Pipes)
	}
	out := NewArray()
	for _, v := range value.A.Values() {
		piped, err := doPipe(Unslash(v.String()), tag.Pipes)
		if err != nil {
			return Value{}, err
		}
		out.Append(piped)
	}
	return ArrV(out), nil
}

var errCanonical = errors.New("A choice with an entity or half width katakana is not ported.")

// doPipe is WPCF7_Pipes::do_pipe().
func doPipe(input string, pipes [][2]string) (Value, error) {
	given, ok := Canonical(input)
	if !ok {
		return Value{}, errCanonical
	}
	for _, p := range pipes {
		before, ok := Canonical(p[0])
		if !ok {
			return Value{}, errCanonical
		}
		if before == given {
			return Str(p[1]), nil
		}
	}
	return Str(input), nil
}

// freeText puts the text of a checkbox's or radio's free text field in
// place of its last option.
func freeText(value Value, tag Tag, post *Array) (Value, error) {
	if !tag.HasOption("free_text") || tag.Basetype != "checkbox" && tag.Basetype != "radio" || len(tag.Values) == 0 {
		return value, nil
	}
	label := tag.Values[len(tag.Values)-1]
	name := tag.Name + "_free_text"
	if _, ok := post.Get(name); !ok {
		name = "_wpcf7_free_text_" + tag.Name
	}
	free, _ := post.Get(name)
	if free.K == Arr {
		return Value{}, errNested
	}
	text := Str(free.String())
	if value.K == Arr {
		for i := 0; i < value.A.Len(); i++ {
			k, v := value.A.At(i)
			if v.K == String && v.S == label {
				value.A.SetKey(k, text)
			}
		}
		return value, nil
	}
	if value.K == String && value.S == label {
		return text, nil
	}
	return value, nil
}

// ArrayMerge is array_merge( $a, $b ): integer keys renumbered, a later
// string key's value in the earlier one's place.
func ArrayMerge(a, b *Array) *Array {
	out := NewArray()
	for _, from := range []*Array{a, b} {
		for i := 0; i < from.Len(); i++ {
			k, v := from.At(i)
			if k.IsInt {
				out.Append(v)
				continue
			}
			out.SetKey(k, v)
		}
	}
	return out
}

// Scrub is scrub_utf8() through wp_scrub_utf8(): each string's invalid
// sequences, each maximal subpart, become U+FFFD.
func Scrub(v Value) Value {
	switch v.K {
	case Arr:
		out := NewArray()
		for i := 0; i < v.A.Len(); i++ {
			k, item := v.A.At(i)
			out.SetKey(k, Scrub(item))
		}
		return ArrV(out)
	case String:
		return Str(scrubUTF8(v.S))
	}
	return v
}

func scrubUTF8(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		n, ok := sequence(s[i:])
		if ok {
			b.WriteString(s[i : i+n])
		} else {
			b.WriteString("\uFFFD")
		}
		i += n
	}
	return b.String()
}

// sequence is the length of the UTF-8 sequence s starts with and whether it
// is whole, or the length of its maximal subpart when it is not.
func sequence(s string) (int, bool) {
	c := s[0]
	need, lo, hi := 0, byte(0x80), byte(0xBF)
	switch {
	case c < 0x80:
		return 1, true
	case c >= 0xC2 && c <= 0xDF:
		need = 1
	case c >= 0xE0 && c <= 0xEF:
		need = 2
		if c == 0xE0 {
			lo = 0xA0
		} else if c == 0xED {
			hi = 0x9F
		}
	case c >= 0xF0 && c <= 0xF4:
		need = 3
		if c == 0xF0 {
			lo = 0x90
		} else if c == 0xF4 {
			hi = 0x8F
		}
	default:
		return 1, false
	}
	for i := 1; i <= need; i++ {
		if i >= len(s) || s[i] < lo || s[i] > hi {
			return i, false
		}
		lo, hi = 0x80, 0xBF
	}
	return need + 1, true
}
