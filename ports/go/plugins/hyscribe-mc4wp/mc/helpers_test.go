// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"
)

// unhex turns the golden's {"hex": ...} back into the bytes PHP had.
func unhex(v Value) Value {
	if v.K != Arr {
		return v
	}
	if h, ok := v.A.Get("hex"); ok && v.A.Len() == 1 {
		b, err := hex.DecodeString(h.S)
		if err != nil {
			panic(err)
		}
		return Str(string(b))
	}
	out := &Array{Object: v.A.Object}
	for i := 0; i < v.A.Len(); i++ {
		k, x := v.A.At(i)
		out.SetKey(k, unhex(x))
	}
	return ArrV(out)
}

// optionHost answers get_option from a map and nothing else.
type optionHost struct{ options map[string]Value }

func (h optionHost) Call(name string, args ...Value) Value {
	if name == "get_option" {
		return h.options[args[0].String()]
	}
	return Value{}
}
func (optionHost) Time() int64                                { return 0 }
func (optionHost) Filter(_ string, v Value, _ ...Value) Value { return v }
func (optionHost) Action(string, ...Value)                    {}
func (optionHost) Send(Request) (Response, error)             { return Response{}, nil }
func (optionHost) Transient(string) (Value, bool)             { return Value{}, false }
func (optionHost) SetTransient(string, Value, int64)          {}
func (optionHost) DeleteTransient(string)                     {}

func helper(t *testing.T, f string, in []Value) Value {
	s := func(i int) string { return in[i].S }
	switch f {
	case "trim":
		return Str(Trim(s(0)))
	case "stripslashes":
		return Str(Stripslashes(s(0)))
	case "addslashes":
		return Addslashes(in[0])
	case "html_entity_decode":
		return Str(DecodeNoQuotes(s(0)))
	case "htmlspecialchars":
		return Str(Specialchars(s(0)))
	case "esc_html":
		return Str(EscHTML(s(0)))
	case "esc_attr":
		return Str(EscAttr(s(0)))
	case "urlencode":
		return Str(Urlencode(s(0)))
	case "rawurlencode":
		return Str(Rawurlencode(s(0)))
	case "strip_tags":
		return Str(StripTags(s(0)))
	case "wp_strip_all_tags":
		return Str(StripAllTags(s(0)))
	case "mc4wp_sanitize_deep":
		return SanitizeDeep(in[0])
	case "decode_attribute":
		return Str(DecodeAttribute(s(0)))
	case "md5":
		return Str(Md5(s(0)))
	case "mc4wp_obfuscate_string":
		return Str(Obfuscate(s(0)))
	case "mc4wp_is_email":
		return Value{K: Bool, B: IsEmail(s(0))}
	case "is_ip":
		return Value{K: Bool, B: IsIP(s(0))}
	case "number_format":
		return Str(NumberFormat(in[0].I))
	case "shortcode_parse_atts":
		return ArrV(ShortcodeParseAtts(s(0)))
	case "intval":
		return Value{K: Int, I: Intval(in[0])}
	case "strval":
		return Str(in[0].String())
	case "address":
		return FormatAddress(in[0])
	case "birthday", "birthday_array":
		return Str(FormatBirthday(in[0], in[1], time.Unix(in[2].I, 0).UTC()))
	case "date":
		return Str(FormatDate(in[0], time.Unix(in[1].I, 0).UTC()))
	case "language":
		return Str(FormatLanguage(s(0)))
	case "boolean":
		return Value{K: Bool, B: Boolean(in[0])}
	case "mc4wp_add_name_data":
		return ArrV(AddNameData(castArray(in[0])))
	case "groupings":
		p := New(optionHost{map[string]Value{"mc4wp_groupings_map": in[1]}}, &Req{}, nil)
		return ArrV(p.updateGroupings(castArray(in[0])))
	case "json_assoc", "json_object", "json_invalid":
		v, ok := DecodeJSON(s(0), f != "json_object")
		if !ok && f == "json_invalid" {
			return Value{}
		}
		out, ok := EncodeJSON(v)
		if !ok {
			return Value{K: Bool}
		}
		return Str(out)
	case "tag_processor":
		tags := NewArray()
		tp := NewTagProc(s(0))
		for tp.NextTag() {
			attrs := NewArray()
			for _, name := range tp.AttrNames() {
				pair := NewArray()
				pair.Append(Str(name))
				if v, _ := tp.Attr(name); tp.attrs[name].boolean {
					pair.Append(Value{K: Bool, B: true})
				} else {
					pair.Append(Str(v))
				}
				attrs.Append(ArrV(pair))
			}
			tag := NewArray()
			tag.Append(Str(tp.Tag()))
			tag.Append(ArrV(attrs))
			tags.Append(ArrV(tag))
		}
		return ArrV(tags)
	case "in_array":
		return Value{K: Bool, B: inArrayLoose(in[0], castArray(in[1]).Values())}
	case "compare":
		return Value{K: Int, I: int64(compareInt(in[0], in[1].I))}
	case "mc4wp_array_get":
		return arrayGet(castArray(in[0]), s(1))
	case "only_empty":
		existing, _ := DecodeJSON(s(0), false)
		return ArrV(onlyEmptyFields(castArray(prop(existing, "merge_fields")), castArray(in[1])))
	case "add_query_arg":
		return Str(BuildQuery(s(0), castArray(in[1])))
	}
	t.Fatalf("no helper %s", f)
	return Value{}
}

func same(a, b Value) bool {
	if a.K != b.K {
		return false
	}
	switch a.K {
	case Arr:
		if a.A.Len() != b.A.Len() {
			return false
		}
		for i := 0; i < a.A.Len(); i++ {
			ka, va := a.A.At(i)
			kb, vb := b.A.At(i)
			if ka != kb || !same(va, vb) {
				return false
			}
		}
		return true
	case Float:
		return a.F == b.F
	}
	return a.String() == b.String()
}

func debug(v Value) string {
	if v.K != Arr {
		return v.String()
	}
	s := "["
	for i := 0; i < v.A.Len(); i++ {
		k, x := v.A.At(i)
		s += k.String() + "=>" + debug(x) + " "
	}
	return s + "]"
}

func TestHelpers(t *testing.T) {
	file, err := os.Open("../tests/golden/helpers.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	sc := bufio.NewScanner(file)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	n := 0
	for sc.Scan() {
		var row struct {
			F       string
			In, Out json.RawMessage
		}
		if err := json.Unmarshal(sc.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		n++
		in, _ := DecodeJSON(string(row.In), row.F != "birthday")
		got := helper(t, row.F, unhex(in).A.Values())
		if want := unhex(value(row.Out)); !same(got, want) {
			t.Errorf("%s(%s)\n got %#v\nwant %s", row.F, row.In, debug(got), row.Out)
		}
	}
	if n == 0 {
		t.Fatal("no helper rows")
	}
}
