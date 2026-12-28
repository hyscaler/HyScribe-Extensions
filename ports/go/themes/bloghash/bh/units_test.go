// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func tsv(t *testing.T, file string) [][]string {
	f, err := os.Open("../tests/golden/" + file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var all [][]string
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<24)
	for lines.Scan() {
		all = append(all, strings.Split(lines.Text(), "\t"))
	}
	if err := lines.Err(); err != nil {
		// A row past the buffer would end the rows without a word.
		t.Fatal(err)
	}
	return all
}

func unhex(t *testing.T, s string) string {
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestEscHTMLMatchesPHP(t *testing.T) {
	for _, r := range tsv(t, "esc.tsv") {
		in := unhex(t, r[0])
		if got, want := EscHTML(in), unhex(t, r[1]); got != want {
			t.Errorf("esc_html(%q) = %q, PHP %q", in, got, want)
		}
		if got, want := EscHTML(in), unhex(t, r[2]); got != want {
			t.Errorf("esc_attr(%q) = %q, PHP %q", in, got, want)
		}
	}
}

func decoded(t *testing.T, s string) V {
	v, ok := DecodeJSON(s)
	if !ok {
		t.Fatalf("%s does not decode", s)
	}
	return v
}

func TestValuesMatchPHP(t *testing.T) {
	all := tsv(t, "php.tsv")
	if len(all) < 300 {
		t.Fatalf("only %d rows", len(all))
	}
	for _, r := range all {
		switch r[0] {
		case "loose":
			a, b := decoded(t, r[1]), decoded(t, r[2])
			if got := Loose(a, b); got != (r[3] == "1") {
				t.Errorf("%s == %s: %v, PHP %s", r[1], r[2], got, r[3])
			}
			continue
		case "strict":
			a, b := decoded(t, r[1]), decoded(t, r[2])
			if got := Same(a, b); got != (r[3] == "1") {
				t.Errorf("%s === %s: %v, PHP %s", r[1], r[2], got, r[3])
			}
			continue
		case "cmp":
			a, b := decoded(t, r[1]), decoded(t, r[2])
			if got := strconv.Itoa(max(-1, min(1, bcCmp(a, b)))); got != r[3] {
				t.Errorf("%s <=> %s: %s, PHP %s", r[1], r[2], got, r[3])
			}
			continue
		}
		v := decoded(t, r[0])
		if got, want := v.String(), unhex(t, r[1]); got != want {
			t.Errorf("(string) %s = %q, PHP %q", r[0], got, want)
		}
		if got := v.IsNumeric(); got != (r[2] == "1") {
			t.Errorf("is_numeric(%s) = %v, PHP %s", r[0], got, r[2])
		}
		if got := strconv.FormatInt(v.Int(), 10); got != r[3] {
			t.Errorf("intval(%s) = %s, PHP %s", r[0], got, r[3])
		}
		if got, want := F(v.Float()).String(), unhex(t, r[4]); got != want {
			t.Errorf("floatval(%s) = %s, PHP %s", r[0], got, want)
		}
		if got := Empty(v); got != (r[5] == "1") {
			t.Errorf("empty(%s) = %v, PHP %s", r[0], got, r[5])
		}
		if got := EncodeJSON(v); got != r[6] {
			t.Errorf("json_encode(%s) = %s, PHP %s", r[0], got, r[6])
		}
	}
}

func TestArrays(t *testing.T) {
	a := Map("a", 1, "b", "x", "c", true, "d", 1.5, "e", List("p", "q"))
	if a.Len() != 5 || !a.Get("e").IsArray() || a.At("e", "1").S != "q" || !a.Isset("a") || a.Isset("z") || a.Exists("z") {
		t.Fatalf("map: %s", EncodeJSON(a))
	}
	c := a.Copy()
	c.Set("a", I(2))
	c.Get("e").Set("0", S("changed"))
	c.Unset("b")
	c.Unset("missing")
	if a.Get("a").I != 1 || a.At("e", "0").S != "p" || c.Exists("b") {
		t.Fatalf("copy shares: %s %s", EncodeJSON(a), EncodeJSON(c))
	}
	l := NewArray()
	l.Set("5", S("five"))
	l.Push(S("six"))
	if EncodeJSON(l) != `{"5":"five","6":"six"}` {
		t.Fatalf("push: %s", EncodeJSON(l))
	}
	m := Merge(List("a"), Map("x", "1", "0", "b"), S("not an array"))
	if EncodeJSON(m) != `{"0":"a","x":"1","1":"b"}` {
		t.Fatalf("merge: %s", EncodeJSON(m))
	}
	p := ParseArgs(Map("a", "given"), Map("a", "default", "b", "kept"))
	if EncodeJSON(p) != `{"a":"given","b":"kept"}` || EncodeJSON(ParseArgs(none, S("x"))) != "[]" {
		t.Fatalf("parse args: %s", EncodeJSON(p))
	}
	if !InArray("q", List("p", "q")) || InArray("r", List("p")) {
		t.Fatal("in_array")
	}
	var scalar V
	scalar.Set("a", I(1))
	scalar.Push(I(1))
	if scalar.Len() != 0 || scalar.Values() != nil || Same(I(1), F(1)) || !Same(List("a"), List("a")) || Same(List("a"), List("b")) {
		t.Fatal("scalars")
	}
	if !I(3).Is("3") == I(3).Is("3") || !S("x").Is("x") {
		t.Fatal("is")
	}
}

func TestNum(t *testing.T) {
	cases := map[string]V{`"12"`: I(12), `"1.5"`: F(1.5), `null`: I(0), `true`: I(1), `"12px"`: F(12), `[1]`: I(1), `2.5`: F(2.5)}
	for in, want := range cases {
		if got := decoded(t, in).Num(); !Same(got, want) {
			t.Errorf("%s: %v, want %v", in, got, want)
		}
	}
	for _, f := range []float64{math.Inf(1), math.Inf(-1), math.NaN()} {
		if F(f).Int() != 0 {
			t.Errorf("intval(%v) is not 0", f)
		}
	}
	if leadingInt("99999999999999999999") != 9223372036854775807 || leadingInt("-99999999999999999999") != -9223372036854775808 {
		t.Error("intval of a string out of range")
	}
}

func FuzzDecodeJSON(f *testing.F) {
	for _, s := range []string{`{"a":true,"b":"0"}`, `["a",{"b":[1,2.5,null]}]`, `"\ud83d\ude00"`, `-0.5e-3`, `{"a":"\u0000"}`, `[[[[]]]]`, `1e400`} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			return
		}
		v, ok := DecodeJSON(s)
		valid := json.Valid([]byte(s))
		if ok != valid && strings.Count(s, "[")+strings.Count(s, "{") <= maxDepth && !strings.Contains(s, `\u`) {
			t.Fatalf("%q: decoded %v, encoding/json %v", s, ok, valid)
		}
		if !ok {
			return
		}
		// PHP prints -0.0 as -0, which reads back as the integer 0.
		first := EncodeJSON(v)
		again, ok := DecodeJSON(first)
		if !ok || (EncodeJSON(again) != first && EncodeJSON(again) != strings.ReplaceAll(first, "-0", "0")) {
			t.Fatalf("%q: %s does not read back", s, first)
		}
	})
}

// EscHTML never panics, keeps no raw markup and is stable.
func FuzzEscHTML(f *testing.F) {
	for _, r := range []string{"a & b", "&#x41;", "&amp;", "<b>", "\xc3\x28", "&#0000065;"} {
		f.Add(r)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := EscHTML(s)
		if strings.ContainsAny(out, `<>"'`) {
			t.Fatalf("%q: %q keeps markup", s, out)
		}
		if EscHTML(out) != out {
			t.Fatalf("%q: %q is not stable", s, out)
		}
	})
}

// The conversions never panic, and a numeric string reads as a number.
func FuzzConversions(f *testing.F) {
	for _, s := range []string{"1.5", " 12px", "1e3", "-", ".5", "0x1A", "9999999999999999999999"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v := S(s)
		_, _, _ = v.Int(), v.Float(), v.Num()
		if v.IsNumeric() && v.Num().K == Str {
			t.Fatalf("%q is numeric but not a number", s)
		}
		_ = Loose(v, I(1)) || Loose(v, S("1")) || Loose(v, none)
		_ = F(v.Float()).String()
	})
}

// TestDecodeJSONEdges reads what json_decode() reads and refuses what it
// refuses: whitespace, escapes, surrogates, truncation and nesting.
func TestDecodeJSONEdges(t *testing.T) {
	for in, want := range map[string]string{
		" \t\n\r[ 1 ,\n\"a\" ] ":     `[1,"a"]`,
		`{ "k" : { } , "l" : [ ] }`:  `{"k":[],"l":[]}`,
		`"\u00e9\u0041\/\b\f\n\r\t"`: `"éA/\b\f\n\r\t"`,
		`"\ud83d\ude00"`:             `"😀"`,
		`"\u00E9"`:                   `"é"`,
		`[true,false,null]`:          `[true,false,null]`,
		`{"1":"a","b":2}`:            `{"1":"a","b":2}`,
		`"\u0001"`:                   `"\u0001"`,
	} {
		v, ok := DecodeJSON(in)
		if !ok || EncodeJSON(v) != want {
			t.Errorf("%q: %v %s, want %s", in, ok, EncodeJSON(v), want)
		}
	}
	for _, in := range []string{
		"", " ", "[", "[1", "[1,", "[1,]", "{", `{"a"`, `{"a":`, `{"a":1,}`, `{1:2}`, `{"a" 1}`, "[1 2]",
		`"abc`, `"\x"`, `"\u12"`, `"\u12g4"`, `"\ud83d"`, `"\ud83d\u0041"`, `"\ude00"`, "\"\x01\"", `"\`,
		"tru", "nul", "-", "01", "1.", "1e", "[1]x", strings.Repeat("[", maxDepth+1) + strings.Repeat("]", maxDepth+1),
	} {
		if v, ok := DecodeJSON(in); ok {
			t.Errorf("%q decodes to %s", in, EncodeJSON(v))
		}
	}
}
