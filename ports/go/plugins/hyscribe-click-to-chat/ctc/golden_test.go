// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

// golden is one line of tests/golden/cases.jsonl.gz.
type golden struct {
	Name string `json:"name"`
	Case struct {
		Options  obj[json.RawMessage] `json:"options"`
		User     int                  `json:"user"`
		URL      string               `json:"url"`
		Agent    string               `json:"agent"`
		Run      []json.RawMessage    `json:"run"`
		Store    bool                 `json:"store"`
		Activate bool                 `json:"activate"`
		Meta     obj[obj[json.RawMessage]]
	} `json:"case"`
	Host struct {
		Conds     obj[bool]                 `json:"conds"`
		ID        int64                     `json:"id"`
		Queried   json.RawMessage           `json:"queried"`
		Posts     obj[goldenPost]           `json:"posts"`
		Blogname  string                    `json:"blogname"`
		Permalink json.RawMessage           `json:"permalink"`
		Calls     obj[obj[json.RawMessage]] `json:"calls"`
		Kses      obj[obj[string]]          `json:"kses"`
	} `json:"host"`
	Out struct {
		Hook       *string           `json:"hook"`
		Chat       *string           `json:"chat"`
		Localize   json.RawMessage   `json:"localize"`
		Group      *string           `json:"group"`
		Share      *string           `json:"share"`
		Shortcodes []string          `json:"shortcodes"`
		Scripts    []json.RawMessage `json:"scripts"`
		Rest       []struct {
			Status  int                  `json:"status"`
			Data    json.RawMessage      `json:"data"`
			Options obj[json.RawMessage] `json:"options"`
		} `json:"rest"`
		Activate obj[json.RawMessage] `json:"activate"`
		Now      int64                `json:"now"`
	} `json:"out"`
}

// obj is a PHP array with string keys in JSON, which is [] when empty.
type obj[T any] map[string]T

func (o *obj[T]) UnmarshalJSON(b []byte) error {
	if string(b) == "[]" {
		*o = obj[T]{}
		return nil
	}
	m := map[string]T{}
	err := json.Unmarshal(b, &m)
	*o = m
	return err
}

type goldenPost struct {
	Permalink string          `json:"permalink"`
	Title     string          `json:"title"`
	Type      string          `json:"type"`
	Author    int64           `json:"author"`
	Pagelevel json.RawMessage `json:"pagelevel"`
	Terms     json.RawMessage `json:"terms"`
}

func raw(m json.RawMessage) Value {
	if len(m) == 0 {
		return Value{}
	}
	v, ok := DecodeJSON(string(m), true)
	if !ok {
		panic("bad JSON: " + string(m))
	}
	return v
}

func readGoldens(t *testing.T) []golden {
	t.Helper()
	f, err := os.Open("../tests/golden/cases.jsonl.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var out []golden
	s := bufio.NewScanner(z)
	s.Buffer(nil, 1<<24)
	for s.Scan() {
		var g golden
		if err := json.Unmarshal(s.Bytes(), &g); err != nil {
			t.Fatal(err)
		}
		out = append(out, g)
	}
	return out
}

// goldenHost answers the port from what PHP recorded; an unrecorded call
// fails the case. The oracle's pre_option filters give the case's options
// (fixed); an option it gives as null reads the database (written), where
// the plugin stored its defaults on its first load.
type goldenHost struct {
	t         *testing.T
	g         *golden
	fixed     map[string]Value
	localized []string
	written   map[string]Value
}

func newGoldenHost(t *testing.T, g *golden) *goldenHost {
	h := &goldenHost{t: t, g: g, fixed: map[string]Value{}, written: map[string]Value{}}
	for k, v := range g.Case.Options {
		if g.Case.Store || g.Case.Activate {
			h.written[k] = raw(v)
		} else if v := raw(v); v.K != Null {
			h.fixed[k] = v
		}
	}
	return h
}

func (h *goldenHost) recorded(fn, key string) Value {
	if v, ok := h.g.Host.Calls[fn][key]; ok {
		return raw(v)
	}
	h.t.Errorf("%s: %s(%q) not recorded", h.g.Name, fn, key)
	return Str("")
}

func (h *goldenHost) post(args []Value) goldenPost {
	id := strconv.FormatInt(Intval(args[0]), 10)
	p, ok := h.g.Host.Posts[id]
	if !ok && id != "0" {
		h.t.Errorf("%s: post %s not recorded", h.g.Name, id)
	}
	return p
}

func (h *goldenHost) Call(name string, args ...Value) Value {
	str := func(i int) string {
		if i < len(args) {
			return args[i].String()
		}
		return ""
	}
	if v, ok := h.g.Host.Conds[name]; ok {
		return Value{K: Bool, B: v}
	}
	switch name {
	case "get_option":
		if v, ok := h.fixed[str(0)]; ok {
			return v
		}
		if v, ok := h.written[str(0)]; ok {
			return v
		}
		switch str(0) {
		case "permalink_structure":
			return raw(h.g.Host.Permalink)
		}
		if len(args) > 1 {
			return args[1]
		}
		return Value{K: Bool}
	case "update_option":
		old := h.Call("get_option", args[0])
		if identical(old, args[1]) {
			return Value{K: Bool}
		}
		h.written[str(0)] = args[1]
		return Value{K: Bool, B: true}
	case "current_user_can":
		return Value{K: Bool, B: h.g.Case.User == 1}
	case "server":
		switch str(0) {
		case "HTTP_USER_AGENT":
			return Str(h.g.Case.Agent)
		case "REQUEST_URI":
			return Str(h.g.Case.URL)
		}
		return Str("")
	case "get":
		out := NewArray()
		if i := strings.Index(h.g.Case.URL, "?"); i >= 0 {
			for _, kv := range strings.Split(h.g.Case.URL[i+1:], "&") {
				k, v, _ := strings.Cut(kv, "=")
				out.Set(k, Str(v))
			}
		}
		return ArrV(out)
	case "localize":
		raw, _ := EncodeJSON(localized(args[2]))
		raw = strings.NewReplacer(`\/`, "/", "<", `\u003C`, ">", `\u003E`).Replace(raw)
		h.localized = append(h.localized, "var "+str(1)+" = "+raw+";")
		return Value{}
	case "get_the_ID":
		return IntV(h.g.Host.ID)
	case "get_queried_object":
		return raw(h.g.Host.Queried)
	case "get_permalink":
		return Str(h.post(args).Permalink)
	case "the_title_attribute":
		return Str(h.post(args).Title)
	case "get_post_meta":
		return raw(h.post(args).Pagelevel)
	case "get_the_terms":
		return raw(h.post(args).Terms)
	case "get_post_field":
		if str(0) == "post_type" {
			return Str(h.post(args[1:]).Type)
		}
		return IntV(h.post(args[1:]).Author)
	case "get_bloginfo":
		return Str(h.g.Host.Blogname)
	case "wp_kses_post":
		return h.kses("post", str(0))
	case "wp_kses":
		return h.kses(str(1), str(0))
	case "get_term":
		return raw(h.g.Host.Queried)
	case "get_the_author_meta":
		v, _ := castArray(raw(h.g.Host.Queried)).Get("display_name")
		return v
	case "esc_url":
		// esc_url( '' ) answers before its filter.
		if str(0) == "" {
			return Str("")
		}
		return h.recorded(name, str(0))
	case "rest_url":
		return h.recorded(name, "/"+strings.TrimLeft(str(0), "/"))
	case "home_url", "admin_url", "plugins_url", "esc_js", "sanitize_text_field":
		return h.recorded(name, str(0))
	}
	h.t.Errorf("%s: unexpected call %s%v", h.g.Name, name, args)
	return Value{}
}

func (h *goldenHost) kses(context, s string) Value {
	if v, ok := h.g.Host.Kses[context][s]; ok {
		return Str(v)
	}
	if !strings.ContainsAny(s, "<>&") {
		return Str(s)
	}
	h.t.Errorf("%s: wp_kses %s of %q not recorded", h.g.Name, context, s)
	return Str(s)
}

// localized is wp_localize_script()'s data: its scalars decoded as strings.
func localized(v Value) Value {
	out := NewArray()
	for i := 0; i < v.A.Len(); i++ {
		k, x := v.A.At(i)
		if x.K != Arr && x.K != Null {
			x = Str(Decode(x.String(), false))
		}
		out.SetKey(k, x)
	}
	return ArrV(out)
}

func (h *goldenHost) Filter(_ string, v Value, _ ...Value) Value { return v }
func (h *goldenHost) Action(string, ...Value) string             { return "" }

func same(t *testing.T, name, what, got, want string) {
	t.Helper()
	if got == want {
		return
	}
	i := 0
	for i < len(got) && i < len(want) && got[i] == want[i] {
		i++
	}
	from := max(0, i-80)
	t.Errorf("%s: %s differs at %d\n got: %q\nwant: %q", name, what, i, got[from:min(len(got), i+120)], want[from:min(len(want), i+120)])
}

func TestGoldenCases(t *testing.T) {
	for _, g := range readGoldens(t) {
		g := g
		t.Run(g.Name, func(t *testing.T) {
			h := newGoldenHost(t, &g)
			p := New(h)
			if g.Case.Activate {
				p.Activate(g.Out.Now)
				for name, want := range g.Out.Activate {
					got, _ := EncodeJSON(h.written[name])
					w, _ := EncodeJSON(raw(want))
					same(t, g.Name, name, got, w)
				}
				return
			}
			if !g.Case.Store {
				p.Activate(0)
				p = New(h)
			}
			goldenRun(t, &g, h, p)
		})
	}
}

// diverges is what a case's PHP answer becomes where the host serves less
// than PHP: get_the_archive_title() of a date archive is not served.
var diverges = map[string][2]string{"archive-date": {"Year: 2026", "Archives"}}

func goldenRun(t *testing.T, g *golden, h *goldenHost, p *Plugin) {
	if d, ok := diverges[g.Name]; ok {
		chat, local := strings.ReplaceAll(*g.Out.Chat, d[0], d[1]), strings.ReplaceAll(string(g.Out.Localize), d[0], d[1])
		g.Out.Chat, g.Out.Localize = &chat, json.RawMessage(local)
	}
	shortcodes, rest := 0, 0
	for _, r := range g.Case.Run {
		var what string
		if json.Unmarshal(r, &what) != nil {
			goldenRest(t, g, h, p, rest)
			rest++
			continue
		}
		switch what {
		case "scripts":
			a := p.Scripts()
			var got []string
			for _, f := range a.Files {
				kind := "script"
				if f.Style {
					kind = "style"
				}
				got = append(got, kind+" "+f.Handle+" "+f.Src+" "+strings.Join(f.Deps, ","))
			}
			var want []string
			for _, s := range g.Out.Scripts {
				var row []json.RawMessage
				_ = json.Unmarshal(s, &row)
				var kind, handle, src string
				var deps []string
				_ = json.Unmarshal(row[0], &kind)
				_ = json.Unmarshal(row[1], &handle)
				_ = json.Unmarshal(row[2], &src)
				_ = json.Unmarshal(row[3], &deps)
				want = append(want, kind+" "+handle+" "+src[strings.Index(src, "/new/")+1:]+" "+strings.Join(deps, ","))
				extra := raw(row[5])
				if strat, ok := castArray(extra).Get("strategy"); ok {
					for _, f := range a.Files {
						if f.Handle == handle && f.Strategy != strat.String() {
							t.Errorf("%s: %s strategy %q, want %q", g.Name, handle, f.Strategy, strat.String())
						}
					}
				}
				if after, ok := castArray(extra).Get("after"); ok {
					var inl []string
					for _, x := range after.A.Values() {
						if x.K == String {
							inl = append(inl, x.S)
						}
					}
					same(t, g.Name, "inline", strings.Join(a.Inline, "\n"), strings.Join(inl, "\n"))
				}
			}
			same(t, g.Name, "scripts", strings.Join(got, "\n"), strings.Join(want, "\n"))
		case "chat":
			hook := p.LoadHook()
			if g.Out.Hook == nil || *g.Out.Hook != hook {
				t.Errorf("%s: hook %q, want %v", g.Name, hook, g.Out.Hook)
			}
			same(t, g.Name, "chat", p.Chat(), *g.Out.Chat)
			// false where nothing was localized.
			var want string
			_ = json.Unmarshal(g.Out.Localize, &want)
			same(t, g.Name, "localize", strings.Join(h.localized, "\n"), want)
		case "group":
			same(t, g.Name, "group", p.Group(), *g.Out.Group)
		case "share":
			same(t, g.Name, "share", p.Share(), *g.Out.Share)
		default:
			got := shortcode(p, what)
			same(t, g.Name, what, got, g.Out.Shortcodes[shortcodes])
			shortcodes++
		}
	}
}

// shortcode runs a shortcode of the cases as do_shortcode() calls it.
func shortcode(p *Plugin, text string) string {
	body := strings.TrimSuffix(strings.TrimPrefix(text, "["), "]")
	tag, rest, _ := strings.Cut(body, " ")
	atts := NewArray()
	for rest != "" {
		k, v, ok := strings.Cut(rest, `="`)
		if !ok {
			break
		}
		val, more, _ := strings.Cut(v, `"`)
		atts.Set(strings.ToLower(strings.TrimSpace(k)), Str(val))
		rest = strings.TrimSpace(more)
	}
	switch tag {
	case "ht-ctc-chat":
		return p.ChatShortcode(atts, tag)
	case "ht-ctc-group":
		return p.GroupShortcode(atts, tag)
	case "ht-ctc-share":
		return p.ShareShortcode(atts, tag)
	case "chat":
		if p.LegacyName() == "chat" {
			return p.LegacyShortcode(atts)
		}
	}
	return text
}

func goldenRest(t *testing.T, g *golden, h *goldenHost, p *Plugin, i int) {
	var req []json.RawMessage
	_ = json.Unmarshal(g.Case.Run[len(g.Case.Run)-len(g.Out.Rest)+i], &req)
	var method string
	_ = json.Unmarshal(req[0], &method)
	params := castArray(raw(req[2]))
	if params == nil {
		params = NewArray()
	}
	var status int
	var body string
	switch {
	case !p.can():
		status, body = forbidden().Response()
	case method == "GET":
		status, body = p.GetFields(p.FieldsParams(params), p.Fields)
	default:
		ok := false
		if ok, status, body = ValidateSaveParams(params); ok {
			status, body = p.SaveSettings(params)
		}
	}
	want := g.Out.Rest[i]
	if status != want.Status {
		t.Errorf("%s: REST %d status %d, want %d", g.Name, i, status, want.Status)
	}
	w, _ := EncodeJSON(raw(want.Data))
	b, _ := EncodeJSON(raw(json.RawMessage(body)))
	same(t, g.Name, fmt.Sprintf("REST %d", i), b, w)
	for name, v := range want.Options {
		if name == "ht_ctc_plugin_details" {
			continue // dated by the clock
		}
		got, _ := EncodeJSON(h.Call("get_option", Str(name)))
		ww, _ := EncodeJSON(raw(v))
		same(t, g.Name, "option "+name, got, ww)
	}
}

// adminGolden is a line of tests/golden/admin.jsonl.gz.
type adminGolden struct {
	State   string                    `json:"state"`
	Options obj[json.RawMessage]      `json:"options"`
	Page    struct{ Sha256 string }   `json:"page"`
	Theme   string                    `json:"theme"`
	Var     struct{ Sha256 string }   `json:"var"`
	Site    obj[json.RawMessage]      `json:"site"`
	Calls   obj[obj[json.RawMessage]] `json:"calls"`
}

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func TestGoldenAdmin(t *testing.T) {
	f, err := os.Open("../tests/golden/admin.jsonl.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(z)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var a adminGolden
		if err := json.Unmarshal([]byte(line), &a); err != nil {
			t.Fatal(err)
		}
		g := &golden{Name: "admin-" + a.State}
		g.Case.Options = a.Options
		g.Case.User = 1
		g.Host.Calls = a.Calls
		h := newGoldenHost(t, g)
		h.fixed["gmt_offset"] = raw(a.Site["gmt_offset"])
		g.Host.Blogname = "HyScribe Default Install"
		host := &adminHost{h, raw(a.Site["locale"]).String()}
		New(host).Activate(0)
		p := New(host)
		page := p.AdminPage()
		if sum(page) != a.Page.Sha256 {
			t.Errorf("%s: page differs", g.Name)
		}
		same(t, g.Name, "theme", p.ThemeScript(), a.Theme)
		v := AdminData(p.AdminVar("%nonce:wp_rest%", "%nonce:ht_ctc_admin_nonce%"))
		if got := strings.TrimSuffix(strings.TrimPrefix(v, "var ht_ctc_admin_var = "), ";"); sum(got) != a.Var.Sha256 {
			t.Errorf("%s: localized data differs", g.Name)
			if dump := os.Getenv("CTC_DUMP"); dump != "" {
				_ = os.WriteFile(dump+"/var-"+a.State+".json", []byte(got), 0o644)
			}
		}
	}
}

type adminHost struct {
	*goldenHost
	locale string
}

func (h *adminHost) Call(name string, args ...Value) Value {
	if name == "get_user_locale" {
		return Str(h.locale)
	}
	return h.goldenHost.Call(name, args...)
}
