// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"strings"
	"testing"
)

// TestHidden follows conditionally_render_block() for a logged in user,
// which the oracle, logged out, does not record.
func TestHidden(t *testing.T) {
	role := func(r string) V { a := NewArray(); a.Set("value", S(r)); return a }
	list := func(r string) V { a := NewArray(); a.Push(role(r)); return a }
	for _, c := range []struct {
		name  string
		roles map[string]bool
		set   map[string]V
		want  bool
	}{
		{"logged in, no roles", map[string]bool{"editor": true}, map[string]V{"loggedIn": B(true)}, true},
		{"logged out, loggedIn", nil, map[string]V{"loggedIn": B(true)}, false},
		{"hidden role", map[string]bool{"editor": true}, map[string]V{"loggedIn": B(true), "loggedInUser": list("editor")}, true},
		{"other role", map[string]bool{"author": true}, map[string]V{"loggedIn": B(true), "loggedInUser": list("editor")}, false},
		{"shown role", map[string]bool{"editor": true}, map[string]V{"loggedIn": B(true), "loggedInShow": list("editor")}, false},
		{"not shown", map[string]bool{"author": true}, map[string]V{"loggedIn": B(true), "loggedInShow": list("editor")}, true},
		{"loggedOut, logged in", map[string]bool{"author": true}, map[string]V{"loggedOut": B(true)}, false},
		{"loggedOut, logged out", nil, map[string]V{"loggedOut": B(true)}, true},
	} {
		a := NewArray()
		for k, v := range c.set {
			a.Set(k, v)
		}
		p := NewPage(&fake{blockTheme: true, roles: c.roles})
		if got := p.hidden(a); got != c.want {
			t.Errorf("%s: hidden %v", c.name, got)
		}
		if got := p.RenderBlock("kadence/rowlayout", a, "<div>x</div>"); (got == "") != c.want {
			t.Errorf("%s: rendered %q", c.name, got)
		}
	}
}

// TestDependencies checks that an asset's dependencies come before it,
// theirs first, and that the handles are those of the plugin's map.
func TestDependencies(t *testing.T) {
	deps := Dependencies(scripts["style:kadence-blocks-splide"])
	if len(deps) != 1 || deps[0].Handle != "kadence-kb-splide" || deps[0].Script {
		t.Errorf("style dependencies %+v", deps)
	}
	deps = Dependencies(scripts["kadence-blocks-tippy"])
	if len(deps) != 1 || deps[0].Handle != "kadence-blocks-popper" || !deps[0].Script {
		t.Errorf("script dependencies %+v", deps)
	}
	for handle, a := range scripts {
		for _, d := range Dependencies(a) {
			if d.Src == "" {
				t.Errorf("%s: dependency %s has no file", handle, d.Handle)
			}
		}
	}
}

// TestStylesInFooter is kadence_blocks_render_styles_footer answering true:
// the CSS goes to the footer, not before the markup.
func TestStylesInFooter(t *testing.T) {
	host := &fake{blockTheme: false, filters: map[string]func(V, []V) V{
		"kadence_blocks_render_styles_footer": func(V, []V) V { return B(true) },
	}}
	p := NewPage(host)
	a := NewArray()
	a.Set("uniqueID", S("_f1"))
	a.Set("height", S("40"))
	out := p.RenderBlock("kadence/spacer", a, `<div class="wp-block-kadence-spacer aligncenter kt-block-spacer-_f1"></div>`)
	if strings.Contains(out, "<style>") || len(p.Footer) != 1 || !strings.HasPrefix(p.Footer[0].Handle, "kb-spacer") {
		t.Errorf("footer %+v, markup %q", p.Footer, out)
	}
}

// TestLocalized checks the localized objects as wp_localize_script() makes
// them: the top level scalars strings, the nested ones kept.
func TestLocalized(t *testing.T) {
	p := NewPage(&fake{blockTheme: true})
	for handle, want := range map[string]string{
		"kadence-blocks-parallax-js": `kadence_blocks_parallax {"speed":"-0.1"}`,
		"kadence-blocks-navigation":  `kadenceNavigationConfig {"screenReader":{"expand":"Child menu","expandOf":"Child menu of","collapse":"Child menu","collapseOf":"Child menu of"},"breakPoints":{"desktop":1024,"tablet":768},"scrollOffset":"0"}`,
		"kadence-blocks-header":      `kadenceHeaderConfig {"screenReader":{"expand":"Child menu","expandOf":"Child menu of","collapse":"Child menu","collapseOf":"Child menu of"},"breakPoints":{"desktop":1024,"tablet":768},"scrollOffset":"0"}`,
		"kadence-blocks-show-more":   `kbShowMore {"contentCollapsed":"Content is collapsed.","contentContinues":"Content continues.","activateButton":"Activate the","buttonToReveal":"button to reveal the full content.","showMoreDefault":"Show More"}`,
	} {
		object, l10n, ok := p.Localized(handle)
		if got := object + " " + EncodeJSON(l10n); !ok || got != want {
			t.Errorf("%s: %s", handle, got)
		}
	}
	if _, l10n, ok := p.Localized("kadence-blocks-splide-init"); !ok || l10n.Get("i18n").Get("slideLabel").S != "%s of %s" {
		t.Errorf("splide %v", EncodeJSON(l10n))
	}
	if _, _, ok := p.Localized("kadence-blocks-accordion"); ok {
		t.Errorf("accordion localized")
	}
}

// TestVideoPopLocalized checks that each video button's render_scripts()
// localizes the popup's script again, as PHP prints it once a call.
func TestVideoPopLocalized(t *testing.T) {
	host := &fake{blockTheme: true}
	p := NewPage(host)
	a := NewArray()
	a.Set("target", S("video"))
	singlebtnScripts(p, a)
	singlebtnScripts(p, a)
	want := `kadence-blocks-glight-video-init kadence_video_pop {"plyr_js":"https://x/p/includes/assets/js/plyr.min.js","plyr_css":"https://x/p/includes/assets/css/plyr.min.css"}`
	if len(host.localized) != 2 || host.localized[1] != want {
		t.Errorf("%q", host.localized)
	}
}
