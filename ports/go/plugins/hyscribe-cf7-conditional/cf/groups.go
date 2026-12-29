// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

import "strings"

// group is a group around a field: its name and the repeater depth it
// opened at.
type group struct {
	name  string
	depth int
}

// occurrence is one place of a field in the template: its repeater depth
// and the groups around it.
type occurrence struct {
	depth  int
	groups []group
}

// FieldGroups is CF7CF::get_field_groups(): each field name of the stored
// template, in order, with the groups around each of its occurrences.
type FieldGroups struct {
	names []string
	at    map[string][]occurrence
}

// opening is preg_match( '/^\[(group|repeater)\s+([^\s\]]+)/', $part ).
func opening(part string) (kind, name string, ok bool) {
	for _, kind = range []string{"group", "repeater"} {
		if !strings.HasPrefix(part, "["+kind) {
			continue
		}
		i := len(kind) + 1
		j := i
		for j < len(part) && isSpace(part[j]) {
			j++
		}
		k := j
		for k < len(part) && !isSpace(part[k]) && part[k] != ']' {
			k++
		}
		if j > i && k > j {
			return kind, part[j:k], true
		}
	}
	return "", "", false
}

// GroupsOf reads the template as get_field_groups() does.
func GroupsOf(template string) FieldGroups {
	fg := FieldGroups{at: map[string][]occurrence{}}
	var open []string
	var groups []group
	depth := 0
	for _, part := range splitTags(template, []string{"group", "repeater"}) {
		if kind, name, ok := opening(part); ok {
			open = append(open, kind)
			if kind == "group" {
				groups = append(groups, group{name, depth})
			} else {
				depth++
			}
			continue
		}
		if part == "[/group]" || part == "[/repeater]" {
			last := ""
			if n := len(open); n > 0 {
				last, open = open[n-1], open[:n-1]
			}
			if last == "group" {
				groups = groups[:len(groups)-1]
			} else {
				depth = max(0, depth-1)
			}
			continue
		}
		for _, name := range FieldNames(part) {
			if _, seen := fg.at[name]; !seen {
				fg.names = append(fg.names, name)
			}
			fg.at[name] = append(fg.at[name], occurrence{depth, append([]group(nil), groups...)})
		}
	}
	return fg
}

// endAnchors are the parts of s a pattern ending in `$` must match: s, or s
// without a final line feed.
func endAnchors(s string) []string {
	if strings.HasSuffix(s, "\n") {
		return []string{s, s[:len(s)-1]}
	}
	return []string{s}
}

// suffixes matches `((?:__\d+){depth})$` against rest: the numbers.
func suffixes(rest string, depth int) ([]string, bool) {
	for _, s := range endAnchors(rest) {
		if depth == 0 {
			if s == "" {
				return nil, true
			}
			continue
		}
		if !strings.HasPrefix(s, "__") {
			continue
		}
		numbers := strings.Split(s[2:], "__")
		ok := len(numbers) == depth
		for _, n := range numbers {
			ok = ok && n != "" && strings.Trim(n, "0123456789") == ""
		}
		if ok {
			return numbers, true
		}
	}
	return nil, false
}

// InHiddenGroup is CF7CF::is_in_hidden_group(): whether every occurrence
// of field sits in a group of hidden.
func (fg FieldGroups) InHiddenGroup(field string, hidden map[string]bool) bool {
	switch {
	case strings.HasSuffix(field, "[]"):
		field = field[:len(field)-2]
	case strings.HasSuffix(field, "[]\n"):
		field = field[:len(field)-3] + "\n"
	}
	found := false
	for _, name := range fg.names {
		if !strings.HasPrefix(field, name) {
			continue
		}
		for _, o := range fg.at[name] {
			numbers, ok := suffixes(field[len(name):], o.depth)
			if !ok {
				continue
			}
			found = true
			inHidden := false
			for _, g := range o.groups {
				id := g.name
				if g.depth > 0 {
					id += "__" + strings.Join(numbers[:g.depth], "__")
				}
				inHidden = inHidden || hidden[id]
			}
			if !inHidden {
				return false
			}
		}
	}
	return found
}

// Posted is what set_hidden_fields_arrays() reads of a submission.
type Posted struct {
	// Hidden and Visible are the groups the client reports, Repeaters
	// the repeaters, each as json_decode() answers.
	Hidden, Visible, Repeaters Value
	// HiddenFields are the reported fields that do sit in hidden groups.
	HiddenFields []string
}

// decodeList is json_decode() of a posted list; isList is whether it is a
// JSON array rather than an object.
func decodeList(posted *Array, key, missing string) (v Value, isList bool) {
	raw := missing
	if p, ok := posted.Get(key); ok && p.K != Null {
		raw = p.String()
	}
	v, _ = DecodeJSON(raw)
	return v, strings.HasPrefix(strings.TrimLeft(raw, " \t\n\r"), "[")
}

// stringValues are (array) $v's string values.
func stringValues(v Value) []string {
	var out []string
	values := []Value{v}
	if v.K == Arr {
		values = v.A.Values()
	}
	for _, x := range values {
		if x.K == String {
			out = append(out, x.S)
		}
	}
	return out
}

// ReadPosted is set_hidden_fields_arrays() over the posted fields and the
// submitted form's stored template.
func ReadPosted(posted *Array, template string) Posted {
	p := Posted{}
	p.Hidden, _ = decodeList(posted, "_wpcf7cf_hidden_groups", "[]")
	p.Visible, _ = decodeList(posted, "_wpcf7cf_visible_groups", "[]")
	p.Repeaters, _ = decodeList(posted, "_wpcf7cf_repeaters", "[]")
	visible := map[string]bool{}
	for _, name := range stringValues(p.Visible) {
		visible[name] = true
	}
	hidden := map[string]bool{}
	for _, name := range stringValues(p.Hidden) {
		hidden[name] = !visible[name]
	}
	fields, isList := decodeList(posted, "_wpcf7cf_hidden_group_fields", "[]")
	if fields.K != Arr || !isList {
		return p
	}
	fg := GroupsOf(template)
	for _, field := range fields.A.Values() {
		if field.K != String || !fg.InHiddenGroup(field.S, hidden) {
			continue
		}
		p.HiddenFields = append(p.HiddenFields, field.S)
		if strings.HasSuffix(field.S, "[]") {
			p.HiddenFields = append(p.HiddenFields, field.S[:len(field.S)-2])
		}
	}
	return p
}

// SkipHidden is skip_validation_for_hidden_fields() over the invalid fields
// as the Contact Form 7 port passes them: the invalid fields kept, each
// with its reason, and the names whose errors were dropped. The port
// finds each kept field's form-tag again, as invalidate() does.
func SkipHidden(invalid *Array, hiddenFields []string) (*Array, []string) {
	if len(hiddenFields) == 0 || invalid.Len() == 0 {
		return invalid, nil
	}
	hidden := map[string]bool{}
	for _, f := range hiddenFields {
		hidden[f] = true
	}
	kept := NewArray()
	var skipped []string
	for i := 0; i < invalid.Len(); i++ {
		key, field := invalid.At(i)
		if name := key.String(); hidden[name] {
			skipped = append(skipped, name)
			continue
		}
		reason := NewArray()
		if field.K == Arr {
			r, _ := field.A.Get("reason")
			reason.Set("reason", r)
		}
		kept.SetKey(key, ArrV(reason))
	}
	return kept, skipped
}
