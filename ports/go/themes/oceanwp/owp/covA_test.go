// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import (
	"regexp"
	"strings"
	"testing"
)

// bindGolden binds a golden row's fake host and runs the setup actions a page runs first.
func bindGolden(t *testing.T, g *golden) *fake {
	h := newFake(t, g)
	Bind(h)
	OwnAction("after_setup_theme")
	OwnAction("init")
	OwnAction("wp")
	return h
}

// TestMenuSearchToggleMatchesPHP runs the wp_nav_menu_items filter, which
// the host runs and the fake does not: the search toggle it appends to the
// main menu is in PHP's menus as printed, and nothing is appended when
// PHP's menus have no toggle.
func TestMenuSearchToggleMatchesPHP(t *testing.T) {
	checked := 0
	for _, g := range goldens(t) {
		var menus []string
		for _, r := range g.facts.Traces["wp_nav_menu"] {
			if m := raw(r).String(); strings.Contains(m, `class="main-menu`) {
				menus = append(menus, m)
			}
		}
		if len(menus) == 0 || !only(g) {
			continue
		}
		checked++
		bindGolden(t, &g)
		got := OwnFilter("wp_nav_menu_items", S("<li>x</li>"), Map("theme_location", "main_menu")).String()
		toggle := strings.TrimPrefix(got, "<li>x</li>")
		joined := strings.Join(menus, "\n")
		if toggle == "" {
			if strings.Contains(joined, "search-toggle-li") {
				t.Errorf("%s: no search toggle, PHP's menu has one", g)
			}
		} else if !strings.Contains(joined, toggle+"</ul>") {
			t.Errorf("%s: search toggle %q not in PHP's menu", g, toggle)
		}
		// Only the main menu location gains it.
		if other := OwnFilter("wp_nav_menu_items", S("<li>x</li>"), Map("theme_location", "footer_menu")).String(); other != "<li>x</li>" {
			t.Errorf("%s: footer menu items %q", g, other)
		}
	}
	if checked == 0 {
		t.Fatal("no page with the main menu recorded")
	}
}

var logoSrc = regexp.MustCompile(`src="([^"]+)"`)

// TestRetinaLogoMatchesPHP runs the wp_get_attachment_image_attributes
// filter the logo template adds around the_custom_logo(): the srcset it
// gives is the one in PHP's printed logo.
func TestRetinaLogoMatchesPHP(t *testing.T) {
	checked := 0
	for _, g := range goldens(t) {
		logos := g.facts.Traces["get_custom_logo"]
		if len(logos) == 0 || !only(g) {
			continue
		}
		logo := raw(logos[0]).String()
		m := logoSrc.FindStringSubmatch(logo)
		if m == nil {
			continue
		}
		bindGolden(t, &g)
		retina := mod("ocean_retina_logo", nil)
		if !Truthy(retina) {
			continue
		}
		checked++
		id := mod("custom_logo", nil).Int()
		attr := Map("src", m[1], "class", "custom-logo")
		if got := OwnFilter("wp_get_attachment_image_attributes", attr, Map("ID", I(id))); got.Exists("srcset") {
			t.Errorf("%s: srcset outside the logo: %s", g, EncodeJSON(got))
		}
		site.values["a_retina_logo"] = B(true)
		got := OwnFilter("wp_get_attachment_image_attributes", attr, Map("ID", I(id)))
		other := OwnFilter("wp_get_attachment_image_attributes", attr, Map("ID", I(id+1)))
		delete(site.values, "a_retina_logo")
		if srcset := `srcset="` + EscHTML(got.Get("srcset").String()) + `"`; !strings.Contains(logo, srcset) {
			t.Errorf("%s: %s not in PHP's logo %q", g, srcset, logo)
		}
		if other.Get("srcset").String() != "" {
			t.Errorf("%s: another attachment's srcset %q", g, other.Get("srcset").String())
		}
	}
	if checked == 0 {
		t.Fatal("no page with a retina logo recorded")
	}
}

// TestHeaderVideoSettingsMatchPHP runs the header_video_settings filter
// over PHP's settings, which already went through the theme's filter: the
// port's play and pause labels are PHP's.
func TestHeaderVideoSettingsMatchPHP(t *testing.T) {
	checked := 0
	for _, g := range goldens(t) {
		r, ok := g.facts.Page[key("get", "get_header_video_settings", nil)]
		if !ok || !only(g) {
			continue
		}
		checked++
		bindGolden(t, &g)
		want := raw(r)
		if got := OwnFilter("header_video_settings", want); !Same(got, want) {
			t.Errorf("%s: %s, PHP's %s", g, EncodeJSON(got), EncodeJSON(want))
		}
		// PHP sets the labels on a null value too, which becomes an array.
		labels := Map("play", want.Get("l10n").Get("play"), "pause", want.Get("l10n").Get("pause"))
		if got := OwnFilter("header_video_settings", none); !Same(got, Map("l10n", labels)) {
			t.Errorf("%s: of null %s", g, EncodeJSON(got))
		}
	}
	if checked == 0 {
		t.Fatal("no page with the header video settings recorded")
	}
}

// TestBreadcrumbPluginHooksMatchPHP runs the hooks inc/breadcrumbs.php adds
// for SEOPress and Rank Math, which only those plugins run. The answers are
// PHP's: sp_breadcrumbs_before(), sp_breadcrumbs_after() and
// rm_breadcrumbs() of OceanWP 4.3.0 run with ocean_breadcrumbs_position
// at under-title and unset.
func TestBreadcrumbPluginHooksMatchPHP(t *testing.T) {
	g := goldens(t)[0]
	bindGolden(t, &g)
	if got := OwnAction("seopress_breadcrumbs_before_html") + "|" + OwnAction("seopress_breadcrumbs_after_html"); got != `<div class="site-breadcrumbs clr">|</div>` {
		t.Errorf("SEOPress wrap %q", got)
	}
	sources := Map("x", "y")
	if got := OwnFilter("oceanwp_breadcrumbs_source_list", sources); !Same(got, sources) {
		t.Errorf("sources %s", EncodeJSON(got))
	}
	mods := raw(g.facts.Mods)
	if mods.K != Arr {
		mods = NewArray()
	}
	mods.Set("ocean_breadcrumbs_position", S("under-title"))
	g.facts.Mods = []byte(EncodeJSON(mods))
	bindGolden(t, &g)
	if got := OwnAction("seopress_breadcrumbs_before_html"); got != `<div class="site-breadcrumbs clr position-under-title">` {
		t.Errorf("SEOPress wrap %q", got)
	}
	want := `{"a":1,"wrap_before":"<div class=\"site-breadcrumbs clr position-under-title\">","wrap_after":"</div>"}`
	if got := EncodeJSON(OwnFilter("rank_math/frontend/breadcrumb/args", Map("a", 1))); got != want {
		t.Errorf("Rank Math args %s, PHP's %s", got, want)
	}
}
