// SPDX-License-Identifier: GPL-3.0-only

package lbx

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

// The goldens of reference/golden.sh: PHP's answers over the same options.

func lines(t *testing.T, name string) []map[string]any {
	t.Helper()
	f, err := os.Open("../tests/golden/" + name)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	s := bufio.NewScanner(z)
	s.Buffer(nil, 1<<24)
	for s.Scan() {
		var m map[string]any
		if err := json.Unmarshal(s.Bytes(), &m); err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

// stored is get_option() of a case's options, each stored as text.
func stored(m map[string]any) Opts {
	return func(name string) (Value, bool) {
		v, ok := m[name]
		if !ok {
			return Value{}, false
		}
		return Str(v.(string)), true
	}
}

// fakeFilters is oracle.php's filters: the plugin's own callback, then
// each case's text appended at 20.
type fakeFilters map[string]any

func (f fakeFilters) Filter(hook string, v Value, mine func(Value) Value) Value {
	if mine != nil {
		v = mine(v)
	}
	if add, ok := f[hook]; ok && v.K == String {
		v = Str(v.S + add.(string))
	}
	return v
}

// asJSON is a plan's asset as front.php records it.
func asJSON(a *Asset) map[string]any {
	kind := "script"
	var args any
	if a.Style {
		kind, args = "style", a.Media
	}
	var ver any = false
	if a.Ver != nil {
		ver = *a.Ver
		if *a.Ver == "" {
			ver = nil
		}
	}
	extra := map[string]any{}
	if !a.Style && a.Footer {
		extra["group"] = float64(1)
	}
	if len(a.After) > 0 {
		after := []any{}
		for _, s := range a.After {
			after = append(after, s)
		}
		extra["after"] = after
	}
	if a.L10nName != "" {
		extra["data"] = "var " + a.L10nName + " = " + a.L10n + ";"
	}
	if a.Conditional != "" {
		extra["conditional"] = a.Conditional
	}
	deps := []any{}
	for _, d := range a.Deps {
		deps = append(deps, d)
	}
	return map[string]any{"kind": kind, "handle": a.Handle, "src": "%plugin_url%" + a.Src, "deps": deps, "ver": ver, "args": args, "extra": extra}
}

func roundTrip(t *testing.T, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func TestFrontGolden(t *testing.T) {
	for _, c := range lines(t, "front.jsonl.gz") {
		name := c["case"].(string)
		t.Run(name, func(t *testing.T) {
			plan := Front(&Site{Opts: stored(c["options"].(map[string]any)), PluginURL: "%plugin_url%", Filters: fakeFilters(c["filters"].(map[string]any))})
			var scripts, styles []any
			for _, a := range plan.Assets {
				if a.Style {
					styles = append(styles, asJSON(a))
				} else {
					scripts = append(scripts, asJSON(a))
				}
			}
			assets := append(scripts, styles...)
			var queue []any
			for _, kind := range []string{"script:", "style:"} {
				for _, q := range plan.Queue {
					if strings.HasPrefix(q, kind) {
						queue = append(queue, q)
					}
				}
			}
			head, footer := []any{}, []any{}
			for _, p := range plan.Prints {
				e := map[string]any{"priority": float64(p.Priority), "html": p.HTML}
				if p.Footer {
					footer = append(footer, e)
				} else {
					head = append(head, e)
				}
			}
			got := roundTrip(t, map[string]any{"assets": orEmpty(assets), "queue": orEmpty(queue), "head": head, "footer": footer})
			want := map[string]any{"assets": c["assets"], "queue": c["queue"], "head": c["head"], "footer": c["footer"]}
			if !reflect.DeepEqual(got, roundTrip(t, want)) {
				g, _ := json.MarshalIndent(got, "", " ")
				w, _ := json.MarshalIndent(want, "", " ")
				t.Errorf("got\n%s\nwant\n%s", g, w)
			}
		})
	}
}

func orEmpty(v []any) []any {
	if v == nil {
		return []any{}
	}
	return v
}

func TestAdminGolden(t *testing.T) {
	for _, c := range lines(t, "admin.jsonl.gz") {
		t.Run(c["state"].(string), func(t *testing.T) {
			o := stored(c["options"].(map[string]any))
			page := c["page"].(string)
			form := `<form method="post" action="options.php">`
			from := strings.Index(page, form) + len(form)
			hidden := page[from:strings.Index(page, `<div class="general-settings-section`)]
			if got := Page(o, "%plugin_url%", "", hidden); got != page {
				at := 0
				for at < len(got) && at < len(page) && got[at] == page[at] {
					at++
				}
				t.Errorf("page differs at %d:\ngot  %q\nwant %q", at, clip(got, at), clip(page, at))
			}

			var screen []any
			for _, a := range ScreenAssets(0, "%admin_url%admin.php?page=firelight-pro") {
				screen = append(screen, adminJSON(a))
			}
			var want []any
			for _, a := range c["screen"].([]any) {
				if a.(map[string]any)["handle"] != "firelight-notice-js" {
					want = append(want, a)
				}
			}
			if !reflect.DeepEqual(roundTrip(t, byKind(screen)), roundTrip(t, byKind(want))) {
				t.Errorf("screen assets: got %v want %v", screen, want)
			}

			editor := []any{}
			for _, a := range EditorAssets(o, 0, "%admin_url%admin.php?page=firelight-settings") {
				editor = append(editor, adminJSON(a))
			}
			if !reflect.DeepEqual(roundTrip(t, byKind(editor)), roundTrip(t, byKind(c["editor"].([]any)))) {
				t.Errorf("editor assets: got %v want %v", editor, c["editor"])
			}

			links := c["links"].(map[string]any)
			url := strings.TrimSuffix(strings.TrimPrefix(links["0"].(string), `<a href="`), `">Settings</a>`)
			if ActionLink(url) != links["0"] {
				t.Errorf("action link")
			}

			var names []any
			for _, s := range Settings() {
				names = append(names, s.Name)
			}
			var wantNames []any
			for _, s := range c["settings"].([]any) {
				wantNames = append(wantNames, s.(map[string]any)["name"])
			}
			if !reflect.DeepEqual(names, wantNames) {
				t.Errorf("settings: got %v want %v", names, wantNames)
			}
			for i, s := range Settings() {
				w := c["settings"].([]any)[i].(map[string]any)
				name, _ := w["sanitize"].(string)
				if sanitizerNames[name] != s.Sanitize {
					t.Errorf("%s: sanitizer %d, PHP's %s", s.Name, s.Sanitize, name)
				}
			}
		})
	}
}

// byKind puts scripts before styles, as front.php and admin.php list them.
func byKind(list []any) []any {
	var scripts, styles []any
	for _, a := range list {
		if a.(map[string]any)["kind"] == "script" {
			scripts = append(scripts, a)
		} else {
			styles = append(styles, a)
		}
	}
	return orEmpty(append(scripts, styles...))
}

func adminJSON(a *Asset) map[string]any {
	m := asJSON(a)
	m["ver"] = "%time%"
	m["queued"] = a.Queued
	return m
}

func clip(s string, at int) string {
	end := at + 200
	if end > len(s) {
		end = len(s)
	}
	start := at - 100
	if start < 0 {
		start = 0
	}
	return s[start:end]
}

func TestSanitizeGolden(t *testing.T) {
	kinds := map[string]Sanitizer{}
	for _, s := range Settings() {
		kinds[s.Name] = s.Sanitize
	}
	for _, c := range lines(t, "sanitize.jsonl.gz") {
		name := c["name"].(string)
		var in Value
		switch x := c["input"].(type) {
		case nil:
		case string:
			in = Str(Trim(x))
		default:
			list := NewArray()
			for _, item := range x.([]any) {
				list.Append(Str(item.(string)))
			}
			in = ArrV(list)
		}
		kind := kinds[name]
		got, ok := Sanitize(kind, in)
		if c["type"] == "error" {
			if ok {
				t.Errorf("%s %v: PHP stops on a TypeError", name, c["input"])
			}
			continue
		}
		if kind == None && in.K == Arr {
			continue
		}
		if got != c["stored"] {
			t.Errorf("%s %q: got %q want %q", name, c["input"], got, c["stored"])
		}
	}
}
