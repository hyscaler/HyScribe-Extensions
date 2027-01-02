// SPDX-License-Identifier: GPL-3.0-only

package stk

import (
	"bufio"
	"compress/gzip"
	"html"
	"os"
	"reflect"
	"strings"
	"testing"
)

// golden decodes JSON of the golden rows.
func golden(t *testing.T, s string) Value {
	t.Helper()
	v, ok := DecodeJSON(s, true)
	if !ok {
		t.Fatalf("bad JSON: %.80s", s)
	}
	return v
}

func get(v Value, keys ...string) Value {
	for _, k := range keys {
		if v.K != Arr {
			return Value{}
		}
		v, _ = v.A.Get(k)
	}
	return v
}

// around is a from where it first differs from b.
func around(a, b string) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	if i > 40 {
		a = a[i-40:]
	}
	if len(a) > 200 {
		a = a[:200]
	}
	return a
}

// registry is what the calls leave in WordPress's registry.
type registry struct {
	handles map[string]map[string]Value
	queue   map[bool][]string
	data    map[string]string
}

func replayCalls(calls []AssetCall) registry {
	r := registry{handles: map[string]map[string]Value{}, queue: map[bool][]string{}, data: map[string]string{}}
	key := func(style bool, h string) string {
		if style {
			return "style " + h
		}
		return "script " + h
	}
	for _, c := range calls {
		k := key(c.Style, c.Handle)
		switch c.Op {
		case OpRegister:
			r.handles[k] = map[string]Value{
				"src": Str(c.Src), "deps": ArrV(List(c.Deps...)), "ver": Str(c.Version),
				"after": ArrV(NewArray()), "domain": Str(""),
			}
		case OpTranslations:
			r.handles[k]["domain"] = Str(I18N)
		case OpInline:
			h, ok := r.handles[k]
			if !ok {
				h = map[string]Value{"after": ArrV(NewArray())}
				r.handles[k] = h
			}
			h["after"].A.Append(Str(c.Data))
		case OpLocalize:
			r.data[c.Handle] = c.Data
		case OpEnqueue:
			for _, q := range r.queue[c.Style] {
				if q == c.Handle {
					goto done
				}
			}
			r.queue[c.Style] = append(r.queue[c.Style], c.Handle)
		done:
		}
	}
	return r
}

// localizedAsHost is the object as wp_localize_script() prints it: its
// scalars of the top level as decoded strings.
func localizedAsHost(t *testing.T, data string) Value {
	v := golden(t, data)
	out := NewArray()
	for i := 0; i < v.A.Len(); i++ {
		k, item := v.A.At(i)
		if item.K != Arr {
			item = Str(html.UnescapeString(item.String()))
		}
		out.SetKey(k, item)
	}
	return ArrV(out)
}

// known are the differences of the port's object from PHP's: the nonce,
// the global stylesheet, and the design library's button, Premium's
// notices and the image optimizer's offer, which the port leaves out.
func known(v Value) Value {
	v.A.Set("nonce", Str("N"))
	v.A.Set("wpGlobalStylesInlineCss", Str(""))
	v.A.Set("showProNotice", Str(""))
	get(v, "settings").A.Set("stackable_enable_design_library", Value{K: Bool})
	out := NewArray()
	for i := 0; i < v.A.Len(); i++ {
		if k, item := v.A.At(i); k.S != "cimo" {
			out.SetKey(k, item)
		}
	}
	return ArrV(out)
}

func TestEditorGolden(t *testing.T) {
	f, err := os.Open("../tests/golden/editor.tsv.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(z)
	sc.Buffer(nil, 1<<24)
	rows := 0
	for sc.Scan() {
		cols := strings.Split(sc.Text(), "\t")
		if len(cols) != 6 {
			t.Fatalf("row has %d columns", len(cols))
		}
		rows++
		name := cols[0]
		site := golden(t, cols[2])
		opts := Options{}
		for _, src := range []Value{get(site, "stored"), golden(t, golden(t, cols[1]).S)} {
			for i := 0; i < src.A.Len(); i++ {
				k, v := src.A.At(i)
				opts[k.String()] = v
			}
		}
		theme, ok := Themes[get(site, "stylesheet").S]
		if !ok {
			t.Fatalf("%s: no theme %s", name, get(site, "stylesheet").S)
		}
		if w := get(site, "content_width"); Intval(w) != theme.ContentWidth {
			t.Errorf("%s: content width %d, PHP's %s", name, theme.ContentWidth, w.String())
		}
		postType := "post"
		if name == "page" {
			postType = "page"
		}
		p := &Page{Opts: opts, Theme: theme}
		r := replayCalls(p.EditorAssets(EditorSite{
			PluginURL: get(site, "plugin_url").S, HomeURL: get(site, "home_url").S, AdminURL: get(site, "admin_url").S,
			SiteURL: get(site, "site_url").S, Template: get(site, "template").S, Locale: get(site, "locale").S,
			WPVersion: get(site, "wp_version").S, PostType: postType, Nonce: "nonce",
		}))
		for _, a := range golden(t, cols[4]).A.Values() {
			kind := get(a, "kind").S
			if q := get(a, "queue"); q.K == Arr {
				if want, got := stringList(q), r.queue[kind == "style"]; !reflect.DeepEqual(want, got) {
					t.Errorf("%s: %s queue %q, PHP's %q", name, kind, got, want)
				}
				continue
			}
			handle := get(a, "handle").S
			switch handle {
			case "wp-blocks":
				want := known(localizedAsHost(t, strings.TrimSuffix(strings.TrimPrefix(get(a, "data").S, "var stackable = "), ";")))
				host := localizedAsHost(t, r.data["wp-blocks"])
				hidden := get(host, "cimo", "hideNotice").Truthy()
				if got := known(host); encoded(want) != encoded(got) || !hidden {
					t.Errorf("%s: stackable\n got %s\nwant %s", name, encoded(got), encoded(want))
				}
				continue
			case "code-editor":
				if got := r.handles["script code-editor"]["after"]; encoded(got) != encoded(get(a, "after")) {
					t.Errorf("%s: code editor %s", name, encoded(got))
				}
				continue
			}
			h := r.handles[kind+" "+handle]
			if h == nil {
				t.Errorf("%s: %s %s not registered", name, kind, handle)
				continue
			}
			// enqueue_block_assets registers the front end's styles again,
			// and PHP adds their inline CSS a second time, the same.
			if after := get(a, "after").A; after.Len() == 2 && encoded(after.Values()[0]) == encoded(after.Values()[1]) {
				a.A.Set("after", ArrV(List(after.Values()[0].S)))
			}
			for _, field := range []string{"src", "deps", "ver", "after", "domain"} {
				if got, want := encoded(h[field]), encoded(get(a, field)); got != want {
					t.Errorf("%s: %s %s %s\n got %s\nwant %s", name, kind, handle, field, around(got, want), around(want, got))
				}
			}
			if get(a, "group").I != 0 || get(a, "data").S != "" || len(get(a, "before").A.Values()) != 0 {
				t.Errorf("%s: %s %s has data the port does not make", name, kind, handle)
			}
		}
		rest := golden(t, cols[5])
		for route, got := range map[string]Value{
			"/stackable/v3/settings":        p.SettingsAnswer(),
			"/stackable/v3/get_theme_fonts": p.ThemeFonts(),
		} {
			want := get(rest, route)
			if get(want, "0").I != 200 || encoded(got) != encoded(get(want, "1")) {
				t.Errorf("%s: %s\n got %s\nwant %s", name, route, encoded(got), encoded(get(want, "1")))
			}
		}
	}
	if rows < 13 {
		t.Fatalf("%d rows", rows)
	}
}

// Another plugin's callbacks on Stackable's editor filters.
func TestEditorFilters(t *testing.T) {
	var hooks []string
	p := &Page{Opts: Options{}, Theme: Themes["twentytwentyfive"], Filter: func(hook string, v Value, args ...Value) Value {
		hooks = append(hooks, hook)
		if hook == "stackable_editor_js_dependencies" {
			v.A.Append(Str("other"))
		}
		return v
	}, Action: func(hook string, args ...Value) { hooks = append(hooks, hook) }}
	r := replayCalls(p.EditorAssets(EditorSite{}))
	if got := encoded(r.handles["script ugb-block-js"]["deps"]); got != `["ugb-stk","other","wp-i18n"]` {
		t.Errorf("deps %s", got)
	}
	want := "stackable_frontend_css stackable_inline_styles_nodep stackable_frontend_css stackable_block_style_inheritance_inline_styles_nodep " +
		"stackable_block_enqueue_frontend_assets stackable_editor_js_dependencies stackable_frontend_css stackable_inline_editor_styles " +
		"stackable_search_fontawesome_pro_icons stackable_js_settings stackable_editor_role_is_content_only stackable_block_category_index stackable_localize_script"
	if got := strings.Join(hooks, " "); got != want {
		t.Errorf("hooks %s", got)
	}
	if stringList(Str("x")) != nil || wpVersion("7.2-beta1") != "7.2" || p.setting("stackable_none").Truthy() {
		t.Error("helpers")
	}
	if names := SettingNames(); len(names) != 1+len(Settings()) || names[0] != "stackable_global_custom_preset_controls" || names[3] != "stackable_block_states" {
		t.Errorf("setting names %q", names)
	}
}

// The schema checks on values PHP's settings route is not shown in the
// golden rows.
func TestSettingValue(t *testing.T) {
	schema := func(s string) Value { return golden(t, s) }
	for _, c := range []struct{ schema, in, want string }{
		{`{"type":"array","items":{"type":"string"}}`, `{"a":"x"}`, `null`},
		{`{"type":"array","items":{"type":"string"}}`, `true`, `["1"]`},
		{`{"type":"array"}`, `[1,2]`, `[1,2]`},
		{`{"type":"array","items":{"type":"number"}}`, `["x"]`, `null`},
		{`{"type":"object","additionalProperties":false}`, `{"a":1}`, `null`},
		{`{"type":"object","properties":{"a":{"type":"string"}},"additionalProperties":false}`, `{"a":"x"}`, `{"a":"x"}`},
		{`{"type":"object","additionalProperties":true}`, `{"a":1}`, `{"a":1}`},
		{`{"type":"object"}`, `""`, `[]`},
		{`{"type":"object"}`, `5`, `null`},
		{`{"type":"boolean"}`, `"FALSE"`, `false`},
		{`{"type":"boolean"}`, `1`, `true`},
		{`{"type":"boolean"}`, `2`, `null`},
		{`{"type":"boolean"}`, `1.0`, `null`},
		{`{"type":"number"}`, `"1.5"`, `1.5`},
		{`{"type":"number"}`, `"x"`, `null`},
		{`{"type":"number"}`, `true`, `null`},
		{`{"type":"number"}`, `3`, `3`},
		{`{"type":"string"}`, `1`, `null`},
		{`{"type":"integer"}`, `1`, `1`},
		{`{}`, `1`, `1`},
		{`5`, `1`, `1`},
	} {
		if got := encoded(SettingValue(golden(t, c.in), schema(c.schema))); got != c.want {
			t.Errorf("%s of %s: %s, want %s", c.in, c.schema, got, c.want)
		}
	}
	if _, ok := schemaChild(Value{}, "properties", "a"); ok {
		t.Error("child of no schema")
	}
	if set, _, _ := additional(Value{}); set {
		t.Error("additional of no schema")
	}
}
