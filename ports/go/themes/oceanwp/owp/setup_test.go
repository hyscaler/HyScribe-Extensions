// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import (
	"encoding/json"
	"slices"
	"sort"
	"strings"
	"testing"
)

// localized is wp_localize_script()'s data: scalars as strings, the rest as it is.
func localized(v V) V {
	out := NewArray()
	for i, k := range keysOf(v) {
		x := v.A.Vals[i]
		if x.K != Arr && x.K != Null {
			x = S(x.String())
		}
		out.Set(k, x)
	}
	return out
}

// TestAssetsMatchPHP compares the theme's styles and scripts with what PHP
// registered and queued on each page, and the data it localized.
func TestAssetsMatchPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h := newFake(t, &g)
		Bind(h)
		OwnAction("after_setup_theme")
		OwnAction("init")
		OwnAction("wp")
		OwnAction("wp_enqueue_scripts")
		uri := raw(g.facts.Page[key("get", "get_template_directory_uri", nil)]).String() + "/"
		seen := map[string]bool{}
		for _, want := range g.facts.Assets {
			if strings.HasPrefix(want.Handle, "oceanwp-google-font-") {
				// Printed on wp_head, as TestHeadMatchesPHP checks.
				continue
			}
			k := want.Kind + " " + want.Handle
			seen[k] = true
			got, ok := h.assets[k]
			if !ok {
				t.Errorf("%s: %s not registered", g, k)
				continue
			}
			src, _ := want.Src.(string)
			if uri+got.Src != src && got.Src != src {
				t.Errorf("%s: %s src %q, PHP's %q", g, k, got.Src, src)
			}
			ver, _ := want.Ver.(string)
			deps := got.Deps
			if deps == nil {
				deps = []string{}
			}
			if ver != got.Version || !slices.Equal(deps, want.Deps) {
				t.Errorf("%s: %s version %q deps %q, PHP's %q %q", g, k, got.Version, deps, ver, want.Deps)
			}
			extra := raw(want.Extra)
			if want.Kind == "style" {
				if args, _ := want.Args.(string); args != got.Placement {
					t.Errorf("%s: %s media %q, PHP's %q", g, k, got.Placement, args)
				}
			} else if footer := extra.Get("group").Int() == 1; footer != (got.Placement == "1") {
				t.Errorf("%s: %s in footer %v, PHP's %v", g, k, got.Placement == "1", footer)
			}
			if data := extra.Get("data"); data.K == Str {
				name, rest, _ := strings.Cut(strings.TrimPrefix(data.S, "var "), " = ")
				wantData := raw(json.RawMessage(strings.TrimSuffix(rest, ";")))
				gotData, ok := h.localized[want.Handle+" "+name]
				if !ok || !Same(localized(gotData), wantData) {
					t.Errorf("%s: %s localized %s, PHP's %s", g, k, EncodeJSON(localized(gotData)), EncodeJSON(wantData))
				}
			}
		}
		for k := range h.assets {
			if !seen[k] {
				t.Errorf("%s: %s registered, PHP has none", g, k)
			}
		}
		var queued, want []string
		for _, k := range h.enqueued {
			if !slices.Contains(queued, k) {
				queued = append(queued, k)
			}
		}
		for _, kind := range []string{"style", "script"} {
			for _, handle := range g.facts.Queue[kind] {
				k := kind + " " + handle
				if _, own := h.assets[k]; own || slices.Contains(queued, k) {
					want = append(want, k)
				}
			}
		}
		sort.Strings(queued)
		sort.Strings(want)
		if !slices.Equal(queued, want) {
			t.Errorf("%s: queued %q, PHP's %q", g, queued, want)
		}
	}
}

// coreSupports are the features WordPress adds itself, or for a call it makes.
var coreSupports = []string{"core-block-patterns", "widgets-block-editor", "menus", "widgets", "editor-style"}

// TestSetupMatchesPHP compares the theme's supports, menus and sidebars
// with PHP's, on the front page of each state where they were recorded.
func TestSetupMatchesPHP(t *testing.T) {
	checked := 0
	for _, g := range goldens(t) {
		if !only(g) || g.facts.Features == nil {
			continue
		}
		checked++
		h := newFake(t, &g)
		Bind(h)
		OwnAction("after_setup_theme")
		OwnAction("widgets_init")
		for name, want := range g.facts.Features {
			got, ok := h.supports[name]
			if !ok {
				if !slices.Contains(coreSupports, name) {
					t.Errorf("%s: no support %s", g, name)
				}
				continue
			}
			w := raw(want)
			if len(got) > 0 && w.K == Arr && w.Len() > 0 {
				first := w.Values()[0]
				for i, k := range keysOf(got[0]) {
					if !Loose(got[0].A.Vals[i], first.Get(k)) && k != "video-active-callback" {
						t.Errorf("%s: support %s %s %s, PHP's %s", g, name, k, EncodeJSON(got[0].A.Vals[i]), EncodeJSON(first.Get(k)))
					}
				}
			}
		}
		for _, loc := range h.menus {
			if g.facts.Menus[loc[0]] != loc[1] {
				t.Errorf("%s: menu %s %q, PHP's %q", g, loc[0], loc[1], g.facts.Menus[loc[0]])
			}
		}
		if len(h.menus) != len(g.facts.Menus) {
			t.Errorf("%s: %d menus, PHP %d", g, len(h.menus), len(g.facts.Menus))
		}
		if len(h.sidebars) != len(g.facts.Sidebars) {
			t.Fatalf("%s: %d sidebars, PHP %d", g, len(h.sidebars), len(g.facts.Sidebars))
		}
		for i, s := range h.sidebars {
			for _, k := range keysOf(s) {
				if want, _ := g.facts.Sidebars[i][k].(string); s.Get(k).String() != want {
					t.Errorf("%s: sidebar %d %s %q, PHP's %q", g, i, k, s.Get(k).String(), want)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no front page with the setup recorded")
	}
}
