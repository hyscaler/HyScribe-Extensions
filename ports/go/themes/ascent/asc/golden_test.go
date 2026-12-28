// SPDX-License-Identifier: AGPL-3.0-or-later

package asc

import (
	"os"
	"sort"
	"strings"
	"testing"
)

// only limits a run to the rows whose list, fixture, variant or URL ASC_ONLY
// names (by commas, each as list:x, fixture:x, variant:x or url:x).
func only(g golden) bool {
	names := os.Getenv("ASC_ONLY")
	if names == "" {
		return true
	}
	for _, n := range strings.Split(names, ",") {
		k, v, _ := strings.Cut(n, ":")
		switch k {
		case "list":
			if g.list == v {
				return true
			}
		case "fixture":
			if g.fixture == v {
				return true
			}
		case "variant":
			if g.variant == v {
				return true
			}
		case "url":
			if g.url == v {
				return true
			}
		}
	}
	return false
}

// render prints a golden row's page as the theme does on the fake host.
func render(t *testing.T, g *golden) (*fake, string, error) {
	h := newFake(t, g)
	Bind(h)
	OwnAction("after_setup_theme")
	OwnAction("init")
	OwnAction("wp")
	OwnAction("wp_enqueue_scripts")
	if _, ok := templates[g.facts.Template]; ok || !partial {
		out, err := Render(g.facts.Template)
		return h, hoist(g, out), err
	}
	// The page's template is not ported yet: its header and footer where
	// they are, the rest any text.
	out := h.hole("")
	for _, file := range []string{"header.php", "footer.php"} {
		if _, ok := templates[file]; ok {
			part, err := Render(file)
			if err != nil {
				return h, "", err
			}
			out += part + h.hole("")
		}
	}
	return h, hoist(g, out), nil
}

// hoist moves the styles printed late to the end of the head, as WordPress does.
func hoist(g *golden, out string) string {
	return strings.Replace(out, "</head>", g.facts.Printed["late_styles"]+"</head>", 1)
}

// TestPagesMatchPHP renders each golden page and matches PHP's: the page
// itself, or its hash for a row that keeps only the hash.
func TestPagesMatchPHP(t *testing.T) {
	pages, holed := 0, 0
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		h, out, err := render(t, &g)
		if err != nil {
			t.Errorf("%s: %v", g, err)
			continue
		}
		pages++
		if strings.HasPrefix(g.page, "sha256:") {
			if len(h.holes) > 0 {
				holed++
				t.Errorf("%s: the port printed placeholders for %q on a page kept as its hash", g, h.holed)
			} else if hashOf(out) != g.page {
				t.Errorf("%s: the page differs from PHP's hash (set ASC_PAGES to see where)", g)
			}
			continue
		}
		if !pattern(out, h.holes).MatchString(g.page) {
			t.Errorf("%s: the page differs: %s", g, firstMiss(out, g.page))
			if dir := os.Getenv("ASC_DUMP"); dir != "" {
				name := strings.NewReplacer("/", "_", "?", "_", "=", "_", "&", "_").Replace(g.fixture + "-" + g.variant + "-" + g.url)
				os.WriteFile(dir+"/"+name+".port", []byte(strings.ReplaceAll(out, "\x00", "|")), 0o644)
				os.WriteFile(dir+"/"+name+".php", []byte(g.page), 0o644)
			}
		}
	}
	t.Logf("%d pages rendered, %d with placeholders on hashed rows", pages, holed)
}

// TestBodyClassMatchesPHP runs the theme's body_class filter over core's classes.
func TestBodyClassMatchesPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		Bind(newFake(t, &g))
		OwnAction("after_setup_theme")
		OwnAction("wp")
		got := OwnFilter("body_class", List(g.facts.BodyCore...))
		if want := List(g.facts.Body...); !Same(got, want) {
			t.Errorf("%s: body classes %s, PHP's %s", g, EncodeJSON(got), EncodeJSON(want))
		}
	}
}

// ownHead is what the theme's own callbacks of a hook print, in priority order.
func ownHead(hook string) []string {
	var mine []Hook
	for _, h := range Hooks {
		if h.Name == hook && !h.Filter {
			mine = append(mine, h)
		}
	}
	sort.SliceStable(mine, func(i, j int) bool { return mine[i].Priority < mine[j].Priority })
	var out []string
	for _, h := range mine {
		if s := h.Fn(nil).String(); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// TestHeadMatchesPHP runs the theme's own wp_head and wp_footer callbacks:
// what they print is in PHP's head and footer, in that order. Ascent's dynamic CSS is among them.
func TestHeadMatchesPHP(t *testing.T) {
	for _, g := range goldens(t) {
		if !only(g) {
			continue
		}
		Bind(newFake(t, &g))
		OwnAction("after_setup_theme")
		OwnAction("init")
		OwnAction("wp")
		OwnAction("wp_enqueue_scripts")
		for _, hook := range []string{"wp_head", "wp_footer"} {
			printed := g.facts.Printed[hook]
			at := 0
			for _, out := range ownHead(hook) {
				found := strings.Index(printed[at:], out)
				if found < 0 {
					t.Errorf("%s: %s callback: %s", g, hook, firstMiss(out, printed[at:]))
					break
				}
				at += found + len(out)
			}
		}
	}
}
