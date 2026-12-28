// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

// covBAnswers are PHP's answers of reference/covB-golden.php.
type covBAnswers struct {
	StripTags [][2]string `json:"strip_tags"`
	StripAll  [][2]string `json:"strip_all"`
	Split     [][3]json.RawMessage
	Number    [][2]json.RawMessage
	Version   [][3]json.RawMessage
	Arith     [][4]json.RawMessage
	Minify    [][2]json.RawMessage
	Global    []json.RawMessage
}

func covB(t *testing.T) covBAnswers {
	b, err := os.ReadFile("../tests/golden/covB.json")
	if err != nil {
		t.Fatal(err)
	}
	var a covBAnswers
	if err := json.Unmarshal(b, &a); err != nil {
		t.Fatal(err)
	}
	return a
}

// covBBind binds a fake host over the first golden page, for helpers that
// run a filter.
func covBBind(t *testing.T) {
	g := goldens(t)[0]
	Bind(newFake(t, &g))
}

func TestTextHelpersMatchPHP(t *testing.T) {
	a := covB(t)
	covBBind(t)
	for _, c := range a.StripTags {
		if got := bStripTags(c[0]); got != c[1] {
			t.Errorf("strip_tags(%q) = %q, PHP %q", c[0], got, c[1])
		}
	}
	for _, c := range a.StripAll {
		if got := bStripAllTags(c[0]); got != c[1] {
			t.Errorf("wp_strip_all_tags(%q) = %q, PHP %q", c[0], got, c[1])
		}
	}
	for _, c := range a.Split {
		var s string
		var limit int
		var want []string
		json.Unmarshal(c[0], &s)
		json.Unmarshal(c[1], &limit)
		json.Unmarshal(c[2], &want)
		if got := bSplitWords(s, limit, bWordSep); !slices.Equal(got, want) {
			t.Errorf("preg_split(%q, %d) = %q, PHP %q", s, limit, got, want)
		}
	}
	for _, c := range a.Number {
		var n int64
		var want string
		json.Unmarshal(c[0], &n)
		json.Unmarshal(c[1], &want)
		if got := bNumberFormatI18n(n); got != want {
			t.Errorf("number_format_i18n(%d) = %q, PHP %q", n, got, want)
		}
	}
}

func TestVersionCompareMatchesPHP(t *testing.T) {
	for _, c := range covB(t).Version {
		var x, y string
		var want int
		json.Unmarshal(c[0], &x)
		json.Unmarshal(c[1], &y)
		json.Unmarshal(c[2], &want)
		if got := versionCompare(x, y); got != want {
			t.Errorf("version_compare(%q, %q) = %d, PHP %d", x, y, got, want)
		}
	}
}

func TestArithmeticMatchesPHP(t *testing.T) {
	ops := map[string]func(a, b V) V{"-": cSub, "*": cMul, "/": cDiv}
	for _, c := range covB(t).Arith {
		var op, want string
		json.Unmarshal(c[0], &op)
		json.Unmarshal(c[3], &want)
		x, y := raw(c[1]), raw(c[2])
		if got := cat(ops[op](x, y)).String(); got != want {
			t.Errorf("%s %s %s = %q, PHP %q", c[1], op, c[2], got, want)
		}
	}
}

// The minifier, also as the theme's wp_get_custom_css filter.
func TestMinifyMatchesPHP(t *testing.T) {
	covBBind(t)
	for _, c := range covB(t).Minify {
		var in string
		json.Unmarshal(c[0], &in)
		want := raw(c[1])
		if got := OwnFilter("wp_get_custom_css", S(in)); !Same(got, want) {
			t.Errorf("oceanwp_minify_css(%q) = %s, PHP %s", in, EncodeJSON(got), EncodeJSON(want))
		}
	}
}

func TestGlobalAttributesMatchPHP(t *testing.T) {
	a := covB(t)
	for i, in := range []V{B(true), S("x"), Map("href", true)} {
		if got, want := bGlobalAttributes(in), raw(a.Global[i]); !Same(got, want) {
			t.Errorf("_wp_add_global_attributes(%s) = %s, PHP %s", EncodeJSON(in), EncodeJSON(got), EncodeJSON(want))
		}
	}
}

// TestCommentFieldsMatchPHP runs the theme's comment_form_default_fields
// filter on each page whose comment form PHP printed for a visitor: each
// field it makes is in that form.
func TestCommentFieldsMatchPHP(t *testing.T) {
	checked := 0
	for _, g := range goldens(t) {
		forms := g.facts.Traces["comment_form"]
		if !only(g) || len(forms) == 0 {
			continue
		}
		form := raw(forms[0]).String()
		if !strings.Contains(form, "comment-form-author") {
			continue
		}
		checked++
		Bind(newFake(t, &g))
		OwnAction("after_setup_theme")
		OwnAction("init")
		OwnAction("wp")
		fields := OwnFilter("comment_form_default_fields", none)
		for _, name := range []string{"author", "email", "url"} {
			if field := fields.Get(name).String(); !strings.Contains(form, field) {
				t.Errorf("%s: the %s field %q is not in PHP's comment form", g, name, field)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no page with a visitor's comment form")
	}
}
