// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"html"
	"strings"
	"testing"
)

// leftOut are the handles PHP registers that the port leaves out: the
// pattern library, whose patterns are fetched from GenerateBlocks' site
// (README).
var leftOut = map[string]bool{"generateblocks-pattern-library": true}

// editorHost answers as the oracle's site of a golden row: its options,
// and no other plugin.
type editorHost struct {
	Host
	options V
	filters V
}

func (h editorHost) Apply(hook string, v V, _ ...V) V {
	if h.filters.Exists(hook) {
		return h.filters.Get(hook)
	}
	return v
}
func (h editorHost) Hooked(string) bool { return false }

func (h editorHost) Call(name string, args ...V) V {
	switch name {
	case "get_option":
		if h.options.Exists(args[0].String()) {
			return h.options.Get(args[0].String())
		}
		return B(false)
	case "sanitize_text_field":
		return args[0]
	}
	return B(false)
}

// registry is what WP_Scripts and WP_Styles keep of the calls, as
// editor-golden.php prints it.
type registry struct {
	assets map[string]V
	order  []string
	queue  map[bool][]string
}

func kindOf(style bool) string {
	if style {
		return "style"
	}
	return "script"
}

// localized is the data wp_localize_script() keeps: each top-level scalar
// a string, its entities decoded.
func localized(t *testing.T, object, data string) string {
	l10n := decode(t, data)
	for i, v := range l10n.A.Vals {
		if v.K != Arr {
			l10n.A.Vals[i] = S(html.UnescapeString(v.String()))
		}
	}
	return "var " + object + " = " + EncodeJSON(l10n) + ";"
}

// dataJSON is localized data with its JSON decoded, as PHP encodes it
// with JSON_HEX_TAG.
func dataJSON(t *testing.T, data string) string {
	var out []string
	for _, line := range strings.Split(data, "\n") {
		name, raw, ok := strings.Cut(line, " = ")
		if !ok {
			return data
		}
		out = append(out, name+" = "+EncodeJSON(decode(t, strings.TrimSuffix(raw, ";"))))
	}
	return strings.Join(out, "\n")
}

func replay(t *testing.T, calls []AssetCall) registry {
	r := registry{assets: map[string]V{}, queue: map[bool][]string{}}
	for _, c := range calls {
		key := kindOf(c.Style) + " " + c.Handle
		a := r.assets[key]
		switch c.Op {
		case OpRegister:
			if a.K == Arr {
				continue
			}
			deps := List(c.Deps...)
			group := 0
			if c.Footer {
				group = 1
			}
			a = Map("kind", kindOf(c.Style), "handle", c.Handle, "src", c.Src, "deps", deps, "ver", c.Version,
				"group", group, "before", NewArray(), "after", NewArray(), "data", "", "domain", "")
			r.assets[key] = a
			r.order = append(r.order, key)
		case OpEnqueue:
			found := false
			for _, h := range r.queue[c.Style] {
				found = found || h == c.Handle
			}
			if !found {
				r.queue[c.Style] = append(r.queue[c.Style], c.Handle)
			}
		case OpInline:
			where := "after"
			if c.Before {
				where = "before"
			}
			a.Get(where).Push(S(c.Data))
		case OpLocalize:
			data := localized(t, c.Object, c.Data)
			if old := a.Get("data").String(); old != "" {
				data = old + "\n" + data
			}
			a.Set("data", S(data))
		case OpTranslations:
			a.Set("domain", S("generateblocks"))
		}
	}
	return r
}

// The editor's scripts and styles of each case of the golden: each handle
// PHP registered with its source, dependencies, version, group, inline
// code, data and text domain, and the queues.
func TestEditorGolden(t *testing.T) {
	rows := golden(t, "editor.tsv.gz")
	if len(rows) < 7 {
		t.Fatalf("%d rows", len(rows))
	}
	for _, row := range rows {
		name, options, site, want := row[0], decode(t, decode(t, row[1]).String()), decode(t, row[2]), decode(t, row[3])
		caps := site.Get("caps")
		s := EditorSite{PluginURL: site.Get("plugin_url").String(), ContentURL: site.Get("content_url").String(),
			DateFormat: site.Get("date_format").String(), V1Blocks: site.Get("v1"),
			Can: func(c string) bool { return Truthy(caps.Get(c)) }}
		for _, size := range site.Get("sizes").Values() {
			s.ImageSizes = append(s.ImageSizes, size.String())
		}
		e := NewEnv(options.Get("generateblocks"), false, editorHost{options: options, filters: site.Get("filters")})
		got := replay(t, append(e.EditorPermissions(s), e.EditorAssets(s)...))
		seen := map[string]bool{}
		for _, w := range want.Values() {
			kind := w.Get("kind").String()
			if w.Exists("queue") {
				queue := []string{}
				for _, h := range w.Get("queue").Values() {
					if !leftOut[h.String()] {
						queue = append(queue, h.String())
					}
				}
				if q, wq := EncodeJSON(List(got.queue[kind == "style"]...)), EncodeJSON(List(queue...)); q != wq {
					t.Errorf("%s: the %s queue\n got %s\nwant %s", name, kind, q, wq)
				}
				continue
			}
			key := kind + " " + w.Get("handle").String()
			seen[key] = true
			if leftOut[w.Get("handle").String()] {
				continue
			}
			g, ok := got.assets[key]
			if !ok {
				t.Errorf("%s: %s not registered", name, key)
				continue
			}
			for _, field := range w.A.Keys {
				gv, wv := EncodeJSON(g.Get(field)), EncodeJSON(w.Get(field))
				if field == "data" {
					gv, wv = dataJSON(t, g.Get(field).String()), dataJSON(t, w.Get(field).String())
				}
				if gv != wv {
					i := 0
					for i < len(gv) && i < len(wv) && gv[i] == wv[i] {
						i++
					}
					gv, wv = gv[max(0, i-200):], wv[max(0, i-200):]
					t.Errorf("%s: %s %s\n got %.600s\nwant %.600s", name, key, field, gv, wv)
				}
			}
		}
		for _, key := range got.order {
			if !seen[key] {
				t.Errorf("%s: %s registered, which PHP does not", name, key)
			}
		}
	}
}

// The editor's styles of generateblocks_do_block_css_reset() and
// generateblocks_do_block_editor_styles(), as PHP's editor settings hold
// them, and the category first.
func TestEditorSettings(t *testing.T) {
	e := NewEnv(Map("container_width", 1240), false, editorHost{options: NewArray()})
	css := e.EditorSettingsCSS()
	if len(css) != 4 || css[2] != ":where(:root){--gb-container-width:1240px;}" || css[3] != ".gb-shape{line-height:0;}" ||
		!strings.HasPrefix(css[1], ".editor-styles-wrapper .wp-block-generateblocks-text:where(:not(h1, h2, h3, h4, h5, h6, p))") {
		t.Errorf("%q", css)
	}
	if got := EncodeJSON(EditorCategory()); got != `{"slug":"generateblocks","title":"GenerateBlocks"}` {
		t.Error(got)
	}
}
