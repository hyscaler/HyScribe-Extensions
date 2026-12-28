// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Subscriber is MC4WP_MailChimp_Subscriber.
type Subscriber struct {
	EmailAddress         string
	Interests            *Array
	MergeFields          *Array
	Status               string
	EmailType            Value
	IPSignup             Value
	Language             Value
	Tags                 []Tag
	MarketingPermissions []Value
}

// ToArray is to_array(): the properties in their order, nulls and empty
// marketing permissions left out.
func (s *Subscriber) ToArray() *Array {
	a := NewArray()
	a.Set("email_address", Str(s.EmailAddress))
	a.Set("interests", ArrV(s.Interests))
	a.Set("merge_fields", ArrV(s.MergeFields))
	a.Set("status", Str(s.Status))
	if s.EmailType.K != Null {
		a.Set("email_type", s.EmailType)
	}
	if s.IPSignup.K != Null {
		a.Set("ip_signup", s.IPSignup)
	}
	if s.Language.K != Null {
		a.Set("language", s.Language)
	}
	tags := NewArray()
	for _, t := range s.Tags {
		tags.Append(ArrV(pairs("name", t.Name, "status", t.Status)))
	}
	a.Set("tags", ArrV(tags))
	if len(s.MarketingPermissions) > 0 {
		a.Set("marketing_permissions", valuesArray(s.MarketingPermissions))
	}
	return a
}

// MapEntry is one list's subscriber.
type MapEntry struct {
	List       string
	Subscriber *Subscriber
}

// Map is MC4WP_List_Data_Mapper::map(). ok is false where PHP throws, for
// data without an EMAIL key.
func (p *Plugin) Map(data *Array, lists []string) ([]MapEntry, bool) {
	upper := NewArray()
	for i := 0; i < data.Len(); i++ {
		k, v := data.At(i)
		if k.IsInt {
			upper.SetKey(k, v)
		} else {
			upper.Set(strings.ToUpper(k.S), v)
		}
	}
	email, ok := upper.Get("EMAIL")
	if !ok || email.K == Null {
		return nil, false
	}
	var out []MapEntry
	for _, id := range lists {
		out = append(out, MapEntry{id, p.mapList(upper, email, id)})
	}
	return out, true
}

func (p *Plugin) mapList(data *Array, email Value, listID string) *Subscriber {
	s := &Subscriber{EmailAddress: email.String(), Interests: NewArray(), MergeFields: NewArray(), Status: "pending", EmailType: Str("html")}
	for _, field := range p.MergeFields(listID) {
		tag := prop(field, "tag").String()
		if tag == "EMAIL" {
			continue
		}
		v, ok := data.Get(tag)
		if !ok || !v.Truthy() {
			continue
		}
		s.MergeFields.Set(tag, p.formatField(field, v))
	}
	if interests, ok := data.Get("INTERESTS"); ok && interests.Truthy() {
		in := castArray(interests)
		for _, cat := range p.InterestCategories(listID) {
			catID := prop(cat, "id").String()
			names := castArray(prop(cat, "interests"))
			for i := 0; i < names.Len(); i++ {
				k, name := names.At(i)
				id := k.String()
				if v, ok := in.Get(id); ok && v.K != Null {
					s.Interests.Set(id, Value{K: Bool, B: Boolean(v)})
				}
				if inArrayLoose(Str(id), in.Values()) {
					s.Interests.Set(id, Value{K: Bool, B: true})
				}
				if v, ok := in.Get(catID); ok && v.K != Null {
					var values []Value
					if v.K == Arr {
						values = v.A.Values()
					} else {
						for _, part := range strings.Split(v.String(), "|") {
							values = append(values, Str(Trim(part)))
						}
					}
					if inArrayLoose(Str(id), values) {
						s.Interests.Set(id, Value{K: Bool, B: true})
					}
					for _, x := range values {
						if x.K == name.K && x.String() == name.String() {
							s.Interests.Set(id, Value{K: Bool, B: true})
						}
					}
				}
			}
		}
	}
	if mp, ok := data.Get("MARKETING_PERMISSIONS"); ok && mp.Truthy() {
		var values []string
		if mp.K == Arr {
			for _, x := range mp.A.Values() {
				values = append(values, Trim(x.String()))
			}
		} else {
			for _, x := range strings.Split(mp.String(), ",") {
				values = append(values, Trim(x))
			}
		}
		for _, perm := range p.MarketingPermissions(listID) {
			id, text := prop(perm, "marketing_permission_id"), prop(perm, "text")
			for _, v := range values {
				if id.K == String && id.S == v || text.K == String && text.S == v {
					o := NewArray()
					o.Set("marketing_permission_id", id)
					o.Set("enabled", Value{K: Bool, B: true})
					o.Object = true
					s.MarketingPermissions = append(s.MarketingPermissions, ArrV(o))
					break
				}
			}
		}
	}
	if lang, ok := data.Get("MC_LANGUAGE"); ok && lang.Truthy() {
		s.Language = Str(FormatLanguage(lang.String()))
	}
	return s
}

// inArrayLoose is in_array( $needle, $haystack ) with PHP 8's loose
// comparison of a string needle.
func inArrayLoose(needle Value, hay []Value) bool {
	for _, h := range hay {
		if looseEqualString(needle.S, h) {
			return true
		}
	}
	return false
}

func looseEqualString(s string, v Value) bool {
	switch v.K {
	case String:
		a, aok := numeric(s)
		b, bok := numeric(v.S)
		if aok && bok {
			return a == b
		}
		return s == v.S
	case Int, Float:
		f, ok := numeric(s)
		n := float64(v.I)
		if v.K == Float {
			n = v.F
		}
		if ok {
			return f == n
		}
		return s == v.String()
	case Bool:
		return v.B == (s != "" && s != "0")
	case Null:
		return s == ""
	}
	return false
}

// formatField is format_merge_field_value().
func (p *Plugin) formatField(field, v Value) Value {
	kind := strings.ToLower(prop(field, "type").String())
	if v.K == Arr && kind == "text" {
		var parts []string
		for _, x := range v.A.Values() {
			parts = append(parts, x.String())
		}
		v = Str(strings.Join(parts, ", "))
	}
	switch kind {
	case "address":
		v = FormatAddress(v)
	case "birthday":
		v = Str(FormatBirthday(v, prop(field, "options"), p.now()))
	case "date":
		v = Str(FormatDate(v, p.now()))
	case "language":
		v = Str(FormatLanguage(v.String()))
	case "boolean":
		v = Value{K: Bool, B: Boolean(v)}
	}
	return p.H.Filter("mc4wp_format_field_value", v, Str(kind))
}

func (p *Plugin) now() time.Time { return time.Unix(p.H.Time(), 0).UTC() }

// FormatAddress is MC4WP_Field_Formatter::address().
func FormatAddress(v Value) Value {
	switch v.K {
	case String:
		var pieces []string
		for _, s := range strings.Split(v.S, ",") {
			if s != "" && s != "0" {
				pieces = append(pieces, s)
			}
		}
		at := func(i int) string {
			if i < len(pieces) {
				return pieces[i]
			}
			return ""
		}
		a := pairs("addr1", at(0), "city", at(1), "state", at(2), "zip", at(3))
		if len(pieces) > 0 {
			a.Set("addr1", Str(pieces[0]))
		} else {
			a.Set("addr1", Value{})
		}
		if c := at(4); c != "" && c != "0" {
			a.Set("country", Str(c))
		}
		return ArrV(a)
	case Arr:
		return ArrV(ArrayMerge(pairs("addr1", "", "city", "", "state", "", "zip", ""), v.A))
	}
	return v
}

// FormatBirthday is MC4WP_Field_Formatter::birthday(): mm/dd.
func FormatBirthday(v, options Value, now time.Time) string {
	format := "MM/DD"
	if f := prop(options, "date_format"); options.K == Arr && options.A.Object && f.K != Null {
		format = f.String()
	}
	if v.K == Arr {
		month, mok := v.A.Get("month")
		day, dok := v.A.Get("day")
		if mok && dok && month.K != Null && day.K != Null {
			v = Str(month.String() + "/" + day.String())
		} else {
			var parts []string
			for _, x := range v.A.Values() {
				parts = append(parts, x.String())
			}
			v = Str(strings.Join(parts, "/"))
		}
	}
	s := Trim(v.String())
	if s == "" || s == "0" {
		return s
	}
	s = strings.NewReplacer(".", "/", "-", "/").Replace(s)
	values := strings.Split(s, "/")
	if format == "DD/MM" || len(values) > 1 && compareStr(values[0], 12) > 0 && compareStr(values[0], 31) <= 0 && compareStr(values[1], 12) <= 0 {
		for i, j := 0, len(values)-1; i < j; i, j = i+1, j-1 {
			values[i], values[j] = values[j], values[i]
		}
		s = strings.Join(values, "/")
	}
	return Strtotime(s, now).Format("01/02")
}

func compareStr(s string, n int64) int { return compareInt(Str(s), n) }

// FormatDate is MC4WP_Field_Formatter::date(): Y-m-d.
func FormatDate(v Value, now time.Time) string {
	if v.K == Arr {
		y, yok := v.A.Get("year")
		m, mok := v.A.Get("month")
		d, dok := v.A.Get("day")
		if yok && mok && dok && y.K != Null && m.K != Null && d.K != Null {
			v = Str(y.String() + "/" + m.String() + "/" + d.String())
		} else {
			var parts []string
			for _, x := range v.A.Values() {
				parts = append(parts, x.String())
			}
			v = Str(strings.Join(parts, "/"))
		}
	}
	s := Trim(v.String())
	if s == "" || s == "0" {
		return s
	}
	return Strtotime(s, now).Format("2006-01-02")
}

// FormatLanguage is MC4WP_Field_Formatter::language().
func FormatLanguage(s string) string {
	s = Trim(s)
	if s == "pt_PT" || s == "es_ES" || s == "fr_CA" {
		return s
	}
	if len(s) > 2 {
		return s[:2]
	}
	return s
}

// Boolean is MC4WP_Field_Formatter::boolean().
func Boolean(v Value) bool {
	if v.K == String && (v.S == "false" || v.S == "0") {
		return false
	}
	return v.Truthy()
}

var (
	ymd = regexp.MustCompile(`^(\d{4})[/-](\d{1,2})[/-](\d{1,2})$`)
	mdy = regexp.MustCompile(`^(\d{1,2})/(\d{1,2})(?:/(\d{2}|\d{4}))?$`)
	dmy = regexp.MustCompile(`^(\d{1,2})[-.](\d{1,2})[-.](\d{4})$`)
)

// Strtotime is strtotime() in UTC for the numeric dates the formatter
// meets: Y-m-d and Y/m/d, m/d, m/d/y and m/d/Y, and d-m-Y and d.m.Y;
// anything else is false, which gmdate() prints as 1970-01-01.
func Strtotime(s string, now time.Time) time.Time {
	s = Trim(s)
	num := func(x string) int { n, _ := strconv.Atoi(x); return n }
	var y, m, d int
	switch {
	case ymd.MatchString(s):
		g := ymd.FindStringSubmatch(s)
		y, m, d = num(g[1]), num(g[2]), num(g[3])
	case mdy.MatchString(s):
		g := mdy.FindStringSubmatch(s)
		m, d, y = num(g[1]), num(g[2]), now.Year()
		if g[3] != "" {
			y = num(g[3])
			if len(g[3]) == 2 {
				if y < 70 {
					y += 2000
				} else {
					y += 1900
				}
			}
		}
	case dmy.MatchString(s):
		g := dmy.FindStringSubmatch(s)
		d, m, y = num(g[1]), num(g[2]), num(g[3])
	default:
		return time.Unix(0, 0).UTC()
	}
	if m < 0 || m > 12 || d < 0 || d > 31 {
		return time.Unix(0, 0).UTC()
	}
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
}

// AddNameData is mc4wp_add_name_data().
func AddNameData(data *Array) *Array {
	get := func(k string) Value { v, _ := data.Get(k); return v }
	if get("NAME").Truthy() && !get("FNAME").Truthy() && !get("LNAME").Truthy() {
		name := Trim(get("NAME").String())
		data.Set("NAME", Str(name))
		if sp := strings.IndexByte(name, ' '); sp >= 0 {
			data.Set("FNAME", Str(Trim(name[:sp])))
			data.Set("LNAME", Str(Trim(name[sp:])))
		} else {
			data.Set("FNAME", Str(name))
		}
	}
	if !get("NAME").Truthy() && get("FNAME").Truthy() && get("LNAME").Truthy() {
		data.Set("NAME", Str(get("FNAME").String()+" "+get("LNAME").String()))
	}
	return data
}

// updateGroupings is _mc4wp_update_groupings_data(): GROUPINGS of 3.x
// forms moved to INTERESTS through the mc4wp_groupings_map option.
func (p *Plugin) updateGroupings(data *Array) *Array {
	groupings, _ := data.Get("GROUPINGS")
	if !groupings.Truthy() {
		return data
	}
	if !data.Isset("INTERESTS") {
		data.Set("INTERESTS", ArrV(NewArray()))
	}
	interests := castArray(func() Value { v, _ := data.Get("INTERESTS"); return v }())
	m := castArray(p.H.Call("get_option", Str("mc4wp_groupings_map")))
	g := castArray(groupings)
	for i := 0; i < g.Len(); i++ {
		key, groups := g.At(i)
		id := key.String()
		if groups.K == Arr && groups.A.Isset("id") && groups.A.Isset("groups") {
			x, _ := groups.A.Get("id")
			id = x.String()
			groups, _ = groups.A.Get("groups")
		}
		entry, ok := m.Get(id)
		if !ok || entry.K == Null {
			continue
		}
		var list []Value
		if groups.K == String {
			for _, s := range strings.Split(strings.Join(strings.Split(groups.S, ","), "|"), "|") {
				list = append(list, Str(s))
			}
		} else {
			list = castArray(groups).Values()
		}
		migrated := 0
		known := castArray(prop(entry, "groups"))
		for _, name := range list {
			interest, _ := known.Get(name.String())
			if !interest.Truthy() {
				continue
			}
			if !inArrayLoose(Str(interest.String()), interests.Values()) {
				migrated++
				interests.Append(interest)
			}
		}
		if migrated == len(list) {
			g.Delete(key.String())
			i--
		}
	}
	if g.Len() == 0 {
		data.Delete("GROUPINGS")
	} else {
		data.Set("GROUPINGS", ArrV(g))
	}
	if interests.Len() == 0 {
		data.Delete("INTERESTS")
	} else {
		data.Set("INTERESTS", ArrV(interests))
	}
	return data
}
