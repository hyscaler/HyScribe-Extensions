// SPDX-License-Identifier: AGPL-3.0-or-later

package insp

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// stub is a host outside any page: every conditional false, no values,
// the theme mods it holds, and what the theme handed it.
type stub struct {
	mods     V
	filters  map[string]V
	gets     map[string]V
	is       map[string]bool
	can      map[string]bool
	queued   bool
	unserved map[string]bool
	fail     error
	supports map[string][]V
	removed  []string
	menus    [][2]string
	sidebars []V
	sizes    map[string][3]V
	width    uint32
	editor   []string
	assets   []Asset
	enqueued []string
	inline   map[string][]string
}

func newStub(mods V) *stub {
	return &stub{mods: mods, filters: map[string]V{}, gets: map[string]V{}, is: map[string]bool{}, can: map[string]bool{}, unserved: map[string]bool{},
		supports: map[string][]V{}, sizes: map[string][3]V{}, inline: map[string][]string{}}
}

func (h *stub) err(name string) error {
	if h.unserved[name] {
		return errors.New("failed: " + unserved)
	}
	return h.fail
}

func (h *stub) Filter(hook string, value V, args ...V) V {
	if v, ok := h.filters[hook]; ok {
		return v
	}
	return OwnFilter(hook, value, args...)
}
func (h *stub) Do(hook string, args ...V) string { return OwnAction(hook, args...) }
func (h *stub) Is(name string, args ...V) (bool, error) {
	return h.is[key("is", name, args)], h.err(name)
}
func (h *stub) Print(name string, args ...V) (string, error) {
	if err := h.err(name); err != nil {
		return "", err
	}
	return "[" + name + "]", nil
}
func (h *stub) Get(name string, args ...V) (V, error) {
	if v, ok := h.gets[key("get", name, args)]; ok {
		return v, h.err(name)
	}
	if v, ok := h.gets[name]; ok {
		return v, h.err(name)
	}
	return none, h.err(name)
}
func (h *stub) Context(name string, args ...V) (V, error) {
	if !slices.Contains(granted, name) {
		return V{}, fmt.Errorf("%s is not a context read an extension may make", name)
	}
	if v, ok := h.gets[key("context", name, args)]; ok {
		return v, h.err(name)
	}
	if name == "esc_url" {
		return S(escURL(args[0].String())), h.err(name)
	}
	return args[0], h.err(name)
}
func (h *stub) HavePosts() bool { return false }
func (h *stub) ThePost()        {}
func (h *stub) RewindPosts()    {}
func (h *stub) ResetPostdata()  {}
func (h *stub) Part(_ Part, slug, name string, _ V) string {
	if name != "" {
		return slug + "-" + name + ".php"
	}
	return slug + ".php"
}
func (h *stub) Option(name string) (V, bool, error) {
	if name == ModsOption {
		return h.mods, h.mods.K != Null, nil
	}
	v, ok := h.gets["option "+name]
	return v, ok, nil
}
func (h *stub) Meta(int64, string) (V, error)    { return S(""), nil }
func (h *stub) Can(c string) bool                { return h.can[c] }
func (h *stub) Time() int64                      { return 1798761600 }
func (h *stub) Translate(text, _ string) string  { return text }
func (h *stub) Queued(bool, string) bool         { return h.queued }
func (h *stub) RemoveSupport(feature string)     { h.removed = append(h.removed, feature) }
func (h *stub) SetContentWidth(w uint32) error   { h.width = w; return h.fail }
func (h *stub) AddEditorStyle(f ...string) error { h.editor = append(h.editor, f...); return h.fail }
func (h *stub) AddSupport(feature string, args ...V) error {
	h.supports[feature] = args
	return h.fail
}
func (h *stub) RegisterNavMenus(l [][2]string) error { h.menus = append(h.menus, l...); return h.fail }
func (h *stub) RegisterSidebar(args V) (string, error) {
	h.sidebars = append(h.sidebars, args)
	return args.Get("id").String(), h.fail
}
func (h *stub) AddImageSize(name string, width, height uint32, crop V) error {
	h.sizes[name] = [3]V{I(int64(width)), I(int64(height)), crop}
	return h.fail
}
func (h *stub) Register(a Asset) error { h.assets = append(h.assets, a); return h.fail }
func (h *stub) Enqueue(_ bool, handle string) error {
	h.enqueued = append(h.enqueued, handle)
	return h.fail
}
func (h *stub) AddInline(_ bool, handle, data string, _ bool) error {
	h.inline[handle] = append(h.inline[handle], data)
	return h.fail
}

// TestFiltersMatchPHP runs the theme's filters over the cases of
// reference/filters-golden.php.
func TestFiltersMatchPHP(t *testing.T) {
	all := tsv(t, "filters.tsv")
	if len(all) < 30 {
		t.Fatalf("only %d rows", len(all))
	}
	for _, r := range all {
		h := newStub(decoded(t, r[1]))
		Bind(h)
		args := decoded(t, r[2]).Values()
		want := decoded(t, r[3])
		var got V
		switch r[0] {
		case "media":
			var types []string
			for _, v := range args[1].Values() {
				types = append(types, v.String())
			}
			got = List(mediaIn(args[0].String(), types...)...)
		case "sanitize_html_class":
			got = S(sanitizeHTMLClass(args[0].String()))
		case "sanitize_hex_color":
			got = S(hexColor(args[0].String()))
		case "maybe_hash_hex_color":
			got = S(hashHex(args[0]))
		case "absint":
			got = I(absint(args[0]))
		case "rawurlencode":
			got = S(rawurlencode(args[0].String()))
		case "sprintf":
			var rest []string
			for _, a := range args[1:] {
				rest = append(rest, a.String())
			}
			got = S(sprintf(args[0].String(), rest...))
		case "year":
			got = S(yearOf(args[0].Int()))
		case "header_layout":
			got = headerLayout()
		case "footer_layout":
			got = footerLayout()
		case "excerpt_more":
			h.gets["get_permalink"], h.gets["get_the_title"] = args[1], args[2]
			got = OwnFilter(r[0], args[0])
		case "svg":
			// Unfiltered, the icon PHP printed; filtered, what it hands wp_kses().
			if args[1].String() == "" {
				got, want = S(svg(args[0].String())), want.Get("1")
			} else {
				h.filters["inspiro_svg_icon_color"] = args[1]
				got, want = S(svg(args[0].String())), want.Get("0")
			}
		default:
			got = OwnFilter(r[0], args[0], args[1:]...)
		}
		if strings.HasPrefix(r[0], "wp_theme_json") {
			// PHP answers WP_Theme_JSON's raw data, presets by origin and
			// appearance tools expanded: compare the parts the theme writes.
			origin := "theme"
			if strings.HasSuffix(r[0], "_user") {
				origin = "custom"
			}
			got = Map("palette", got.At("settings", "color", "palette"), "layout", got.At("settings", "layout"))
			want = Map("palette", want.At("settings", "color", "palette", origin), "layout", want.At("settings", "layout"))
		}
		if !Same(got, want) {
			t.Errorf("%s %s: %s", r[0], r[1], difference("", got, want))
		}
	}
}

// difference names the first place two values differ.
func difference(path string, a, b V) string {
	if a.K == Arr && b.K == Arr && a.Len() == b.Len() {
		for i, k := range a.A.Keys {
			if !Same(a.A.Vals[i], b.Get(k)) {
				return difference(path+"/"+k, a.A.Vals[i], b.Get(k))
			}
		}
	}
	if a.K == Arr && b.K == Arr {
		return path + ": keys " + EncodeJSON(List(a.A.Keys...)) + ", PHP " + EncodeJSON(List(b.A.Keys...))
	}
	return path + ": " + EncodeJSON(a) + ", PHP " + EncodeJSON(b)
}
