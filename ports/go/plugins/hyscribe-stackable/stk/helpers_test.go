// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type helperRow struct {
	kind          string
	input, output json.RawMessage
}

func readHelpers(t *testing.T) []helperRow {
	f, err := os.Open("../tests/golden/helpers.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []helperRow
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		cols := strings.SplitN(sc.Text(), "\t", 3)
		if len(cols) != 3 {
			t.Fatalf("bad row %q", sc.Text())
		}
		rows = append(rows, helperRow{cols[0], json.RawMessage(cols[1]), json.RawMessage(cols[2])})
	}
	return rows
}

func text(t *testing.T, raw json.RawMessage) string {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("%s: %v", raw, err)
	}
	return s
}

func value(raw json.RawMessage) Value {
	v, _ := DecodeJSON(string(raw), true)
	return v
}

func encoded(v Value) string {
	s, _ := EncodeJSONFlags(v, UnescapedSlashes|UnescapedUnicode)
	return s
}

// TestHelpers compares each reimplemented function with PHP's answer.
func TestHelpers(t *testing.T) {
	counts := map[string]int{}
	for _, row := range readHelpers(t) {
		counts[row.kind]++
		var got, want string
		switch row.kind {
		case "parse":
			list := NewArray()
			for _, b := range ParseBlocks(text(t, row.input)) {
				list.Append(b.Value())
			}
			got, want = encoded(ArrV(list)), encoded(value(row.output))
		case "striptags-br":
			got, want = StripTags(text(t, row.input), []string{"<br>"}), text(t, row.output)
		case "striptags":
			got, want = StripTags(text(t, row.input), nil), text(t, row.output)
		case "strip-all":
			got, want = StripAllTags(text(t, row.input), false), text(t, row.output)
		case "strip-all-breaks":
			got, want = StripAllTags(text(t, row.input), true), text(t, row.output)
		case "stylesheet":
			got, want = Stylesheet(rulesOf(value(row.input))), text(t, row.output)
		case "layouts":
			got, want = BlockLayoutsCSS(value(row.input), "Case"), text(t, row.output)
		case "optimize":
			css, raw := OptimizedCSS(text(t, row.input))
			pair := NewArray()
			pair.Append(Str(css))
			pair.Append(ArrV(raw))
			got, want = encoded(ArrV(pair)), encoded(value(row.output))
		case "json":
			got, want = jsonCase(text(t, row.input)), encoded(value(row.output))
		case "zone":
			in := value(row.input).A.Values()
			got, want = UploadDateZone(in[0], in[1]), text(t, row.output)
		case "excerpt":
			got, want = TheExcerpt(text(t, row.input)), text(t, row.output)
		case "typography":
			styles := value(row.input)
			got, want = (&Typography{}).generate(".x h2", styles.A), text(t, row.output)
		case "intval":
			got, want = encoded(IntV(Intval(value(row.input)))), encoded(value(row.output))
		case "esc_html":
			got, want = EscHTML(text(t, row.input)), text(t, row.output)
		case "esc_attr":
			got, want = EscAttr(text(t, row.input)), text(t, row.output)
		case "postsquery":
			in := value(row.input)
			got, want = encoded(ArrV(PostsQuery(PostsDefaults(in.A)))), encoded(value(row.output))
		case "detect":
			c := value(row.input).A.Values()
			ty := &Typography{CSS: "x", Heading: c[2].Truthy(), Body: c[3].Truthy()}
			got, want = ty.DetectNativeBlock(c[0].String(), c[1].String()), text(t, row.output)
		case "margin":
			got, want = marginPolyfill(text(t, row.input)), text(t, row.output)
		default:
			t.Fatalf("unknown kind %s", row.kind)
		}
		if got != want {
			t.Errorf("%s %s:\n got %q\nwant %q", row.kind, row.input, got, want)
		}
	}
	for _, kind := range []string{"parse", "striptags", "stylesheet", "layouts", "optimize", "json", "zone", "excerpt", "typography", "intval", "esc_html", "postsquery", "detect", "margin"} {
		if counts[kind] == 0 {
			t.Errorf("no %s rows", kind)
		}
	}
}

func rulesOf(v Value) []Rule {
	var rules []Rule
	for _, r := range v.A.Values() {
		var rule Rule
		if g, ok := r.A.Get("rules_group"); ok {
			rule.Group = g.String()
		}
		sel, _ := r.A.Get("selector")
		rule.Selector = sel.String()
		decls, _ := r.A.Get("declarations")
		for i := 0; i < decls.A.Len(); i++ {
			k, val := decls.A.At(i)
			rule.Decl(k.String(), val)
		}
		rules = append(rules, rule)
	}
	return rules
}

// jsonCase is what helpers.php records of a JSON text: whether it decodes,
// then wp_json_encode() and json_encode() with unescaped slashes and
// Unicode of the decoded value.
func jsonCase(s string) string {
	v, ok := DecodeJSON(s, true)
	status := "ok"
	if !ok {
		status = "invalid"
	}
	plain, _ := EncodeJSON(v)
	flagged, _ := EncodeJSONFlags(v, UnescapedSlashes|UnescapedUnicode)
	out := NewArray()
	out.Append(Str(status))
	out.Append(Str(plain))
	out.Append(Str(flagged))
	return encoded(ArrV(out))
}
