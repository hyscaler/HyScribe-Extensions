// SPDX-License-Identifier: AGPL-3.0-or-later

package hes

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// TestHelpersMatchPHP compares the port's copies of Hestia's helpers and of
// PHP's and WordPress's functions with PHP's answers (reference/helpers-golden.php).
func TestHelpersMatchPHP(t *testing.T) {
	Bind(newFake(t, &golden{}))
	for _, r := range tsv(t, "helpers.tsv") {
		fn, args, want := unhex(t, r[0]), decoded(t, unhex(t, r[1])), decoded(t, unhex(t, r[2]))
		arg := func(i int, def V) V {
			if i < args.Len() {
				return args.Get(itoa(int64(i)))
			}
			return def
		}
		s := arg(0, S("")).String()
		var got V
		switch fn {
		case "hestia_hex_rgba":
			got = S(hexRGBA(s, arg(1, I(1)).String()))
		case "hestia_generate_gradient_color":
			if want.Is("error") {
				// PHP stops on what is not a colour; the port prints no colour.
				want = S("")
			}
			got = S(gradientColor(s, arg(1, S(""))))
		case "sanitize_hex_color":
			got, want = S(hexColor(s)), S(want.String())
		case "hestia_minimize_css":
			got = S(minimizeCSS(s))
		case "hestia_display_fa_icon":
			got = S(displayFAIcon(s))
		case "human_time_diff":
			got = S(humanTimeDiff(arg(0, I(0)).Int(), arg(1, I(0)).Int()))
		case "html_entity_decode":
			got = S(htmlEntityDecode(s))
		case "rawurlencode":
			got = S(rawurlencode(s))
		case "urlencode":
			got = S(urlencode(s))
		case "absint":
			got = I(absint(arg(0, I(0))))
		case "wp_trim_words":
			if strings.Contains(s, "<") {
				// The tags are the host's wp_strip_all_tags() to take out.
				continue
			}
			got = S(trimWords(s, int(arg(1, I(55)).Int())))
		case "sprintf":
			var rest []string
			for i := 1; i < args.Len(); i++ {
				rest = append(rest, arg(i, S("")).String())
			}
			got = S(sprintf(s, rest...))
		default:
			t.Fatalf("no case for %s", fn)
		}
		if EncodeJSON(got) != EncodeJSON(want) {
			t.Errorf("%s(%s) = %s, PHP's %s", fn, EncodeJSON(args), EncodeJSON(got), EncodeJSON(want))
		}
	}
}

// TestCallKeepsItsOwnError runs a callback by its number: an error it met
// is its own, a function the host does not serve is no error.
func TestCallKeepsItsOwnError(t *testing.T) {
	Bind(newFake(t, &golden{}))
	n := len(Hooks)
	Hooks = append(Hooks, Hook{Name: "test", Fn: func([]V) V {
		site.fail("unserved_fn", errors.New("hyscribe: "+unserved))
		site.fail("first", errors.New("broken"))
		site.fail("second", errors.New("also broken"))
		return S("out")
	}})
	defer func() { Hooks = Hooks[:n] }()
	v, err := Call(n, nil)
	if v.String() != "out" || err == nil || err.Error() != "first: broken" {
		t.Errorf("Call = %v, %v", v, err)
	}
	if !slices.Equal(site.Unserved, []string{"unserved_fn"}) {
		t.Errorf("unserved %v", site.Unserved)
	}
	if _, err := Call(n, nil); err == nil || err.Error() != "first: broken" {
		t.Errorf("a second call keeps %v", err)
	}
}
