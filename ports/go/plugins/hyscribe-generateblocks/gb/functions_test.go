// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"math"
	"testing"
)

func arr(items ...V) V {
	out := NewArray()
	for _, v := range items {
		out.Push(v)
	}
	return out
}

// sameJSON compares two values as their JSON.
func sameJSON(a, b V) bool { return EncodeJSON(a) == EncodeJSON(b) }

func blocksPHP(list []*Block) V {
	out := NewArray()
	for _, b := range list {
		out.Push(b.PHP())
	}
	return out
}

func replayTagProc(in string, want V) (V, string) {
	p := NewTagProc(in, escURL)
	seen := NewArray()
	for _, tag := range want.Get("0").Values() {
		if !p.NextTag("", "") {
			break
		}
		attrs := NewArray()
		for _, n := range p.AttrNames() {
			attrs.Push(arr(S(n), p.Attr(n)))
		}
		op := tag.Get("2")
		switch op.Get("0").String() {
		case "set":
			p.SetAttr(op.Get("1").String(), op.Get("2"))
		case "remove":
			p.RemoveAttr(op.Get("1").String())
		case "router":
			p.SetAttr("data-gb-router-target", S("q"))
			p.SetAttr("data-gb-prefetch", B(true))
		}
		after := NewArray()
		for _, n := range []string{"data-x", "href", "src", "title", "class", "id", "data-gb-prefetch"} {
			after.Push(p.Attr(n))
		}
		seen.Push(arr(S(p.Tag()), attrs, op, after))
	}
	if p.NextTag("", "") {
		seen.Push(S("extra tag " + p.Tag()))
	}
	return seen, p.Updated()
}

func sameNumber(a float64, b V) bool {
	f := b.Float()
	return a == f || math.IsNaN(a) && math.IsNaN(f)
}

func TestFunctionsGolden(t *testing.T) {
	e := NewEnv(none, false, &fakeHost{})
	failed := map[string]int{}
	rows := golden(t, "functions.tsv.gz")
	for i, row := range rows {
		name, in, want := row[0], decode(t, row[1]), decode(t, row[2])
		var got V
		ok := true
		switch name {
		case "wp_strip_all_tags":
			got = S(StripAllTags(in.String()))
		case "strip_tags":
			got = S(StripTags(in.String()))
		case "html_entity_decode":
			got = S(DecodeEntities(in.String()))
		case "esc_html":
			got = S(EscHTML(in.String()))
		case "sanitize_html_class":
			got = S(sanitizeHTMLClass(in.String()))
		case "tag_processor":
			seen, html := replayTagProc(in.String(), want)
			got = arr(seen, S(html))
		case "next_tag":
			p := NewTagProc(in.Get("0").String(), escURL)
			found := NewArray()
			for p.NextTag(in.At("1", "0").String(), in.At("1", "1").String()) {
				found.Push(S(p.Tag()))
			}
			got = found
		case "parse_str":
			q := parseStr(in.String())
			got = arr(q, S(buildQuery(urlEncodeDeep(q))), S(addQueryArgs(Map("k", "v"), "/p/?"+in.String())))
		case "parse_blocks":
			got = blocksPHP(ParseBlocks(in.String()))
		case "json":
			if v, valid := DecodeJSON(in.String()); valid {
				got = S(EncodeJSON(v))
			} else {
				got = B(false)
			}
		case "parse_options":
			got = ParseTagOptions(in.Get("0").String(), in.Get("1").String())
		case "output":
			got = S(e.tagOutput(in.Get("0").String(), in.Get("1"), &Ctx{}))
		case "number_format_i18n":
			got = S(numberFormat(in.Int()))
		case "cast":
			ok = in.Int() == want.Get("0").Int() && sameNumber(in.Float(), want.Get("1")) &&
				in.String() == want.Get("2").String() && Truthy(in) == Truthy(want.Get("3")) &&
				in.IsNumeric() == Truthy(want.Get("4"))
			got = arr(I(in.Int()), F(in.Float()), S(in.String()), B(Truthy(in)), B(in.IsNumeric()))
		case "loose":
			got = B(Loose(in.Get("0"), in.Get("1")))
		case "compare":
			n := in.Get("1").Int()
			got = arr(B(lt(in.Get("0"), n)), B(gt(in.Get("0"), n)))
		default:
			t.Fatalf("row %d: unknown function %s", i, name)
		}
		if name != "cast" {
			ok = sameJSON(got, want)
		}
		if !ok {
			failed[name]++
			if failed[name] <= 3 {
				t.Errorf("%s(%s):\n got %s\nwant %s", name, row[1], EncodeJSON(got), row[2])
			}
		}
	}
	for name, n := range failed {
		t.Errorf("%s: %d rows differ", name, n)
	}
}
