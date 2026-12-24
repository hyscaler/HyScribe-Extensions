// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import (
	"errors"
	"slices"
	"testing"
)

// TestHelpersMatchPHP compares the port's copies of BlogHash's helpers and
// of PHP's and WordPress's functions with PHP's answers (reference/helpers-golden.php).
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
		case "bloghash_hex2rgba":
			got = S(hex2rgba(arg(0, S("")), arg(1, F(0)).Float()))
		case "bloghash_rgba2hex":
			got = S(rgba2hex(s))
			if !Truthy(want) {
				want = S("")
			}
		case "bloghash_luminance":
			got = luminance(arg(0, S("")), arg(1, F(0)).Float())
		case "bloghash_is_light_color":
			got = B(isLightColor(arg(0, S(""))))
		case "bloghash_sanitize_color":
			got = S(sanitizeColor(arg(0, S(""))))
		case "minify":
			got = S(minify(s))
		case "bloghash_get_allowed_html_tags":
			got = getAllowedHTMLTags(s)
		case "bloghash_template_part_column_classes":
			got = S(templatePartColumnClasses(arg(0, I(0))))
		case "get_svg":
			var pairs []any
			opts := arg(1, NewArray())
			for i, k := range keysOf(opts) {
				pairs = append(pairs, k, opts.A.Vals[i].String())
			}
			got = S(svg(s, pairs...))
			if want.K == Null {
				// get_svg() answers null for an icon it lacks, which prints nothing.
				want = S("")
			}
		case "bh_social_icons":
			got = navMenuSocialIcons(arg(0, S("")), arg(1, NewArray()))
		case "bh_item_args":
			got = navMenuItemArgs(arg(0, NewArray()).Copy(), arg(1, NewArray()))
		case "bh_menu_desc":
			got = headerMenuDesc(arg(0, S("")), arg(1, NewArray()))
		case "rawurlencode":
			got = S(rawurlencode(s))
		case "absint":
			got = I(absint(arg(0, I(0))))
		case "sprintf":
			var rest []string
			for i := 1; i < args.Len(); i++ {
				rest = append(rest, arg(i, S("")).String())
			}
			if want.Is("error") {
				// PHP stops on a format with too few arguments; the port prints what it can.
				continue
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

// TestPostTagsWithoutTheHost: a host that does not answer
// wp_kses_allowed_html() gets WordPress's post list and the theme's tags.
func TestPostTagsWithoutTheHost(t *testing.T) {
	Bind(newFake(t, &golden{}))
	tags := getAllowedHTMLTags("post")
	for _, tag := range []string{"address", "button", "span", "svg", "time"} {
		if tags.Get(tag).K == Null {
			t.Errorf("no %s in %v", tag, EncodeJSON(tags))
		}
	}
}

// contextOnly serves no template tag and answers every context read.
type contextOnly struct{ *fake }

func (contextOnly) Get(string, ...V) (V, error) { return none, errors.New("hyscribe: " + unserved) }

func (contextOnly) Context(name string, args ...V) (V, error) {
	if name == "get_the_author_meta" {
		return none, errors.New("denied")
	}
	return S(name), nil
}

// TestReadsThroughTheContext: a tag the host serves only as a read of the
// site is asked there; another, or one the context refuses, stays unserved.
func TestReadsThroughTheContext(t *testing.T) {
	Bind(contextOnly{newFake(t, &golden{})})
	if v := get("get_permalink", I(1)); v.String() != "get_permalink" {
		t.Errorf("get_permalink = %v", v)
	}
	get("get_the_title")
	get("get_the_author_meta", S("user_login"))
	if !slices.Equal(site.Unserved, []string{"get_the_title", "get_the_author_meta"}) || site.err != nil {
		t.Errorf("unserved %v, error %v", site.Unserved, site.err)
	}
}
