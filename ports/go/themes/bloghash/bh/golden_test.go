// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// only limits a run to the golden rows whose list, fixture, variant or URL
// is named in BH_ONLY, by commas.
func only(g golden) bool {
	names := os.Getenv("BH_ONLY")
	if names == "" {
		return true
	}
	for _, n := range strings.Split(names, ",") {
		if n == g.list || n == g.fixture || n == g.variant || n == g.url {
			return true
		}
	}
	return false
}

// dump keeps the port's page beside PHP's in BH_DUMP, when set.
func dump(g golden, out, page string) {
	dir := os.Getenv("BH_DUMP")
	if dir == "" {
		return
	}
	name := strings.NewReplacer("/", "_", "?", "_", "=", "_", "&", "_").Replace(g.fixture + "-" + g.variant + "-" + g.url)
	os.WriteFile(dir+"/"+name+".port", []byte(strings.ReplaceAll(out, "\x00", "|")), 0o644)
	os.WriteFile(dir+"/"+name+".php", []byte(page), 0o644)
}

// phpPage is a hashed page as golden.sh keeps it in BH_PAGES, when set.
func phpPage(g golden) string {
	dir := os.Getenv("BH_PAGES")
	if dir == "" {
		return ""
	}
	name := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return r
		}
		return '_'
	}, g.variant+g.url)
	b, _ := os.ReadFile(dir + "/" + name + ".html")
	return string(b)
}

// TestPagesMatchPHP renders each golden page and matches PHP's: a pattern
// over the page, or the SHA-256 of a hashed one, which no placeholder may be in.
func TestPagesMatchPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h := newFake(t, &g)
		Bind(h)
		OwnAction("wp")
		out, err := Render(g.facts.Template)
		if err != nil {
			t.Errorf("%s: %v", g, err)
			continue
		}
		out = normalize(out)
		if g.hashed() {
			if len(h.holes) > 0 {
				t.Errorf("%s: %d calls not recorded, the first %q", g, len(h.holes), h.named[0])
				continue
			}
			sum := sha256.Sum256([]byte(out))
			if got := "sha256:" + hex.EncodeToString(sum[:]); got != g.page {
				miss := "the hash differs (BH_PAGES names golden.sh's pages)"
				if page := phpPage(g); page != "" {
					miss = firstMiss(out, page)
					dump(g, out, page)
				}
				t.Errorf("%s: the page differs: %s", g, miss)
			}
			continue
		}
		if page := normalize(g.page); !pattern(out, h.holes).MatchString(page) {
			t.Errorf("%s: the page differs: %s", g, firstMiss(out, page))
			dump(g, out, page)
		}
	}
}

// TestCSSMatchesPHP compares the dynamic CSS the theme adds to bloghash-styles with PHP's.
func TestCSSMatchesPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h := newFake(t, &g)
		Bind(h)
		OwnAction("wp")
		OwnAction("wp_enqueue_scripts")
		got := strings.Join(h.inline["bloghash-styles"], "\n")
		want := strings.Join(g.facts.CSS, "\n")
		if got != want {
			t.Errorf("%s: the CSS differs: %s", g, firstMiss(got, want))
		}
	}
}

// TestBodyClassMatchesPHP runs the theme's body_class filter over core's classes.
func TestBodyClassMatchesPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		Bind(newFake(t, &g))
		OwnAction("wp")
		got := OwnFilter("body_class", List(g.facts.BodyCore...))
		if want := List(g.facts.Body...); !Same(got, want) {
			t.Errorf("%s: body classes %s, PHP's %s", g, EncodeJSON(got), EncodeJSON(want))
		}
	}
}

// ownOutput runs the theme's own callbacks of a hook: what they print is in
// PHP's recorded output of it, in that order.
func ownOutput(t *testing.T, g golden, hook string) {
	var recorded string
	if r, ok := g.facts.Page["print "+hook+" "]; ok {
		recorded = raw(r).String()
	}
	var own []Hook
	for _, h := range Hooks {
		if h.Name == hook {
			own = append(own, h)
		}
	}
	sort.SliceStable(own, func(i, j int) bool { return own[i].Priority < own[j].Priority })
	at := 0
	for _, h := range own {
		out := h.Fn(nil).String()
		if out == "" {
			continue
		}
		found := strings.Index(recorded[at:], out)
		if found < 0 {
			t.Errorf("%s: %s callback at %d: %s", g, hook, h.Priority, firstMiss(out, recorded[at:]))
			return
		}
		at += found + len(out)
	}
}

// TestHeadAndFooterMatchPHP checks the theme's own wp_head callbacks after
// its scripts and styles are enqueued, and its wp_footer callbacks after the
// page, which sets what they print.
func TestHeadAndFooterMatchPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		Bind(newFake(t, &g))
		OwnAction("wp")
		OwnAction("wp_enqueue_scripts")
		ownOutput(t, g, "wp_head")
		if _, err := Render(g.facts.Template); err != nil {
			t.Errorf("%s: %v", g, err)
		}
		ownOutput(t, g, "wp_footer")
	}
}

// TestAssetsMatchPHP compares the theme's scripts and styles with those PHP
// registered: their files, dependencies and whether they were enqueued.
func TestAssetsMatchPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h := newFake(t, &g)
		Bind(h)
		OwnAction("wp")
		OwnAction("wp_enqueue_scripts")
		Render(g.facts.Template)
		OwnAction("wp_footer")
		for _, a := range g.facts.Assets {
			if src, _ := a.Src.(string); strings.HasPrefix(src, "http") || strings.HasPrefix(src, "//") {
				// Another host's styles: the theme prints their links itself (TestHeadAndFooterMatchPHP).
				continue
			}
			if a.Handle == "bloghash-marquee" {
				// Not in the package: vanilla-marquee's files state no licence.
				continue
			}
			mine, ok := h.assets[a.Handle]
			if !ok {
				t.Errorf("%s: %s %s not registered", g, a.Kind, a.Handle)
				continue
			}
			if want := assetSrc(a.Src); mine.Src != want {
				t.Errorf("%s: %s src %q, PHP's %q", g, a.Handle, mine.Src, want)
			}
			if got, want := strings.Join(mine.Deps, ","), strings.Join(a.Deps, ","); got != want {
				t.Errorf("%s: %s deps %q, PHP's %q", g, a.Handle, got, want)
			}
			if queued := slices.Contains(h.enqueued, a.Handle); queued != a.Queued {
				t.Errorf("%s: %s enqueued %v, PHP's %v", g, a.Handle, queued, a.Queued)
			}
		}
	}
}

// assetSrc is a source as the theme registers it: a path inside the
// package for the theme's own files, else the URL.
func assetSrc(src any) string {
	s, _ := src.(string)
	if i := strings.Index(s, "/themes/bloghash/"); i >= 0 {
		return s[i+len("/themes/bloghash/"):]
	}
	return s
}

// TestCoreFiltersMatchPHP runs the theme's callbacks of core's filters on
// the values PHP's ran on, at the post the page was at.
func TestCoreFiltersMatchPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		for hook, calls := range g.facts.Hooked {
			for _, c := range calls {
				h := newFake(t, &g)
				Bind(h)
				OwnAction("wp")
				for i, p := range g.facts.Posts {
					if p.ID == c.ID {
						h.post = i + 1
					}
				}
				if h.post == 0 && c.ID != 0 {
					// A theme loop's post, as the theme's loop leaves it for core's filters.
					h.current = c.ID
					setInPost(c.ID)
				}
				got := OwnFilter(hook, raw(c.In))
				setInPost(0)
				if want := raw(c.Out); EncodeJSON(got) != EncodeJSON(want) {
					t.Errorf("%s: %s gives %s, PHP's %s", g, hook, EncodeJSON(got), EncodeJSON(want))
				}
			}
		}
	}
}

// TestSetupMatchesPHP compares what the theme hands WordPress on
// after_setup_theme and widgets_init with what PHP registered: each of
// its arguments is PHP's.
func TestSetupMatchesPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h := newFake(t, &g)
		Bind(h)
		OwnAction("after_setup_theme")
		OwnAction("widgets_init")
		OwnAction("wp")
		for feature, args := range h.supports {
			php, ok := g.facts.Features[feature]
			if !ok {
				t.Errorf("%s: PHP lacks the feature %s", g, feature)
				continue
			}
			want := raw(php)
			for i, a := range args {
				subset(t, g, "feature "+feature, a, want.Get(strconv.Itoa(i)))
			}
		}
		if got, want := len(h.menus), len(g.facts.Menus); got != want {
			t.Errorf("%s: %d menus, PHP's %d", g, got, want)
		}
		for _, m := range h.menus {
			if g.facts.Menus[m[0]] != m[1] {
				t.Errorf("%s: menu %s %q, PHP's %q", g, m[0], m[1], g.facts.Menus[m[0]])
			}
		}
		if got, want := len(h.sidebars), len(g.facts.Sidebars); got != want {
			t.Errorf("%s: %d sidebars, PHP's %d", g, got, want)
		}
		for i, sb := range h.sidebars {
			if i < len(g.facts.Sidebars) {
				b, _ := json.Marshal(g.facts.Sidebars[i])
				subset(t, g, "sidebar "+sb.Get("id").String(), sb, raw(b))
			}
		}
		sizes := raw(g.facts.Sizes)
		for name, s := range h.sizes {
			want := sizes.Get(name)
			if !Loose(s[0], want.Get("width")) || !Loose(s[1], want.Get("height")) || !Loose(s[2], want.Get("crop")) {
				t.Errorf("%s: image size %s %v, PHP's %s", g, name, s, EncodeJSON(want))
			}
		}
		if got := raw(g.facts.Width); !Loose(I(int64(h.width)), got) {
			t.Errorf("%s: content width %d, PHP's %s", g, h.width, EncodeJSON(got))
		}
	}
}

// subset checks that every value the theme gave is PHP's: a map's keys one
// by one, anything else as a whole.
func subset(t *testing.T, g golden, what string, got, want V) {
	t.Helper()
	if got.K == Arr && want.K == Arr {
		for _, k := range keysOf(got) {
			subset(t, g, what+" "+k, got.Get(k), want.Get(k))
		}
		return
	}
	if !Loose(got, want) {
		t.Errorf("%s: %s %s, PHP's %s", g, what, EncodeJSON(got), EncodeJSON(want))
	}
}
