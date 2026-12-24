// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"bufio"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// record is one line of tests/golden/cases.jsonl.gz or ttd.jsonl.gz, as
// reference/case.php writes it.
type record struct {
	Name         string                     `json:"name"`
	Settings     json.RawMessage            `json:"settings"`
	Options      map[string]json.RawMessage `json:"options"`
	Posts        []recPost                  `json:"posts"`
	URI          string                     `json:"uri"`
	Agent        string                     `json:"agent"`
	Page         string                     `json:"page"`
	Theme        string                     `json:"theme"`
	Plugins      []string                   `json:"plugins"`
	Term         string                     `json:"term"`
	Calls        []recCall                  `json:"calls"`
	Renders      []recRender                `json:"renders"`
	Conditionals map[string]map[string]any  `json:"conditionals"`
	Terms        []struct{ In, Out string } `json:"terms"`
	Shortcodes   []recShortcode             `json:"shortcodes"`
	Enqueued     *recAssets                 `json:"enqueued"`
	Done         recAssets                  `json:"done"`
	Schema       string                     `json:"schema"`
	Footer       string                     `json:"wp_footer"`
}

type recPost struct {
	ID        int64                      `json:"id"`
	Type      string                     `json:"type"`
	Title     string                     `json:"title"`
	Content   string                     `json:"content"`
	Permalink string                     `json:"permalink"`
	Meta      map[string]json.RawMessage `json:"meta"`
}

type recCall struct {
	Phase        string         `json:"phase"`
	In10         string         `json:"in10"`
	In100        string         `json:"in100"`
	Out          string         `json:"out"`
	Shortcodes   []recShortcode `json:"shortcodes"`
	Conditionals map[string]any `json:"conditionals"`
}

type recShortcode struct {
	Tag          string            `json:"tag"`
	Atts         map[string]string `json:"atts"`
	Out          string            `json:"out"`
	Conditionals map[string]any    `json:"conditionals"`
}

type recRender struct {
	ID  int64  `json:"id"`
	Out string `json:"out"`
}

type recAsset struct {
	Src    string   `json:"src"`
	Deps   []string `json:"deps"`
	Ver    string   `json:"ver"`
	Footer bool     `json:"footer"`
	Data   string   `json:"data"`
	After  []string `json:"after"`
}

type recKind struct {
	Registered map[string]*recAsset `json:"registered"`
	Queue      []string             `json:"queue"`
}

type recAssets struct {
	Scripts recKind `json:"scripts"`
	Styles  recKind `json:"styles"`
}

// fake is the host as the record saw WordPress.
type fake struct {
	rec     *record
	cond    map[string]any
	renders []recRender
	assets  recAssets
}

func newFake(rec *record) *fake {
	f := &fake{rec: rec, cond: rec.Conditionals["head"], renders: rec.Renders}
	f.assets.Scripts.Registered = map[string]*recAsset{}
	f.assets.Styles.Registered = map[string]*recAsset{}
	return f
}

func (f *fake) Is(tag string) bool {
	v, ok := f.cond[tag]
	if !ok {
		panic("conditional not recorded: " + tag)
	}
	return v.(bool)
}

func (f *fake) TheID() int64     { return int64(f.cond["the_id"].(float64)) }
func (f *fake) QueriedID() int64 { return int64(f.cond["queried_id"].(float64)) }

func (f *fake) post(id int64) *recPost {
	for i := range f.rec.Posts {
		if f.rec.Posts[i].ID == id {
			return &f.rec.Posts[i]
		}
	}
	return nil
}

func (f *fake) Post(id int64) (Post, bool) {
	if p := f.post(id); p != nil {
		return Post{ID: p.ID, Type: p.Type, Title: p.Title, Content: p.Content}, true
	}
	return Post{}, false
}

func (f *fake) Meta(id int64, key string) any {
	if p := f.post(id); p != nil {
		if raw, ok := p.Meta[key]; ok {
			return DecodeJSON(string(raw))
		}
	}
	return ""
}

func (f *fake) Permalink(id int64) string {
	if p := f.post(id); p != nil {
		return p.Permalink
	}
	return ""
}

var urlBad = regexp.MustCompile(`[^a-zA-Z0-9\-~+_.?#=!&;,/:%@$|*'()\[\]\x80-\xff]`)

// EscURL is esc_url() of the URLs the plugin makes.
func (f *fake) EscURL(url string) string {
	url = urlBad.ReplaceAllString(strings.ReplaceAll(url, " ", "%20"), "")
	return strings.NewReplacer("&", "&#038;", "'", "&#039;").Replace(url)
}

func (f *fake) Server(name string) string {
	switch name {
	case "REQUEST_URI":
		return f.rec.URI
	case "HTTP_USER_AGENT":
		return f.rec.Agent
	}
	return ""
}

func (f *fake) PageVar() string { return f.rec.Page }

func (f *fake) PluginActive(file string) bool {
	for _, p := range f.rec.Plugins {
		if p == file {
			return true
		}
	}
	return false
}

func (f *fake) ThemeName() string { return f.rec.Theme }

func (f *fake) Title() string {
	p, _ := f.Post(f.TheID())
	return TheTitle(p.Title)
}

func (f *fake) Render(id int64) (string, bool) {
	for i, r := range f.renders {
		if r.ID == id {
			f.renders = append(f.renders[:i:i], f.renders[i+1:]...)
			return r.Out, true
		}
	}
	return "", false
}

func (f *fake) TermDescription() string { return f.rec.Term }
func (f *fake) Uniqid() string          { return "UNIQID" }

func (f *fake) Option(name string) any {
	raw, ok := f.rec.Options[name]
	if !ok {
		panic("option not recorded: " + name)
	}
	return DecodeJSON(string(raw))
}

func (f *fake) kind(script bool) *recKind {
	if script {
		return &f.assets.Scripts
	}
	return &f.assets.Styles
}

func (f *fake) register(script bool, handle, src string, deps []string, version string, footer bool) {
	k := f.kind(script)
	if _, ok := k.Registered[handle]; ok {
		return
	}
	if deps == nil {
		deps = []string{}
	}
	k.Registered[handle] = &recAsset{Src: src, Deps: deps, Ver: version, Footer: footer, After: []string{}}
}

func (f *fake) RegisterScript(handle, src string, deps []string, version string, footer bool) {
	f.register(true, handle, src, deps, version, footer)
}

func (f *fake) RegisterStyle(handle, src string, deps []string, version string) {
	f.register(false, handle, src, deps, version, false)
}

func (f *fake) Enqueue(script bool, handle string) {
	k := f.kind(script)
	for _, h := range k.Queue {
		if h == handle {
			return
		}
	}
	k.Queue = append(k.Queue, handle)
}

func (f *fake) InlineStyle(handle, css string) {
	if a, ok := f.assets.Styles.Registered[handle]; ok && css != "" {
		a.After = append(a.After, css)
	}
}

// Localize keeps the variables as the host sends them to the page:
// scalars as strings.
func (f *fake) Localize(handle, name string, vars *Map) {
	a, ok := f.assets.Scripts.Registered[handle]
	if !ok {
		return
	}
	out := NewMap()
	for _, k := range vars.Keys() {
		v, _ := vars.Get(k)
		if _, isMap := v.(*Map); !isMap && !IsArray(v) {
			v = Decode(Str(v))
		}
		out.Set(k, v)
	}
	if a.Data != "" {
		a.Data += "\n"
	}
	a.Data += "var " + name + " = " + EncodeJSON(out) + ";"
}

var localized = regexp.MustCompile(`(?s)var (\w+) = (.*?);(\n|$)`)

// normalData is a script's localized data with its JSON re-encoded.
func normalData(data string) string {
	var b strings.Builder
	for _, m := range localized.FindAllStringSubmatch(data, -1) {
		b.WriteString(m[1] + "=" + EncodeJSON(DecodeJSON(m[2])) + "\n")
	}
	return b.String()
}

func compareAssets(t *testing.T, name, when string, want recAssets, got recAssets) {
	t.Helper()
	for _, kind := range []struct {
		name      string
		want, got recKind
	}{{"scripts", want.Scripts, got.Scripts}, {"styles", want.Styles, got.Styles}} {
		if strings.Join(kind.want.Queue, ",") != strings.Join(kind.got.Queue, ",") {
			t.Errorf("%s %s %s queue:\n got %v\nwant %v", name, when, kind.name, kind.got.Queue, kind.want.Queue)
		}
		for handle, w := range kind.want.Registered {
			if name == "inline-css" && handle == "eztoc-style" {
				// The port links the stylesheet PHP prints inline.
				continue
			}
			g, ok := kind.got.Registered[handle]
			if !ok {
				t.Errorf("%s %s %s %s not registered", name, when, kind.name, handle)
				continue
			}
			if w.Src != g.Src || strings.Join(w.Deps, ",") != strings.Join(g.Deps, ",") || w.Ver != g.Ver || w.Footer != g.Footer {
				t.Errorf("%s %s %s %s:\n got %+v\nwant %+v", name, when, kind.name, handle, *g, *w)
			}
			if normalData(w.Data) != normalData(g.Data) {
				t.Errorf("%s %s %s %s data:\n got %s\nwant %s", name, when, kind.name, handle, normalData(g.Data), normalData(w.Data))
			}
			if strings.Join(w.After, "\x00") != strings.Join(g.After, "\x00") {
				t.Errorf("%s %s %s %s inline:\n got %q\nwant %q", name, when, kind.name, handle, g.After, w.After)
			}
		}
		for handle := range kind.got.Registered {
			if _, ok := kind.want.Registered[handle]; !ok {
				t.Errorf("%s %s %s %s registered, not by PHP", name, when, kind.name, handle)
			}
		}
	}
}

// diff is where two texts part, for a failure's message.
func diff(got, want string) string {
	i := 0
	for i < len(got) && i < len(want) && got[i] == want[i] {
		i++
	}
	from := max(i-80, 0)
	return fmt.Sprintf("at byte %d:\n got %q\nwant %q", i, got[from:min(i+120, len(got))], want[from:min(i+120, len(want))])
}

func readGolden(t *testing.T, file string) []record {
	t.Helper()
	f, err := os.Open("../tests/golden/" + file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	var out []record
	s := bufio.NewScanner(z)
	s.Buffer(nil, 64<<20)
	for s.Scan() {
		var r record
		if err := json.Unmarshal(s.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func (pl *Plugin) shortcode(t *testing.T, name string, sc recShortcode) {
	t.Helper()
	var got string
	switch sc.Tag {
	case "ez-toc", "toc":
		got = pl.Shortcode(Atts(sc.Atts), "")
	case "ez-toc-widget-sticky":
		got = pl.StickyWidget(Atts(sc.Atts))
	default:
		got = pl.NoTOC("")
	}
	if got != sc.Out {
		t.Errorf("%s [%s %v] %s", name, sc.Tag, sc.Atts, diff(got, sc.Out))
	}
}

// replay runs a recorded page view through the port, phase by phase.
func replay(t *testing.T, rec *record) {
	t.Helper()
	f := newFake(rec)
	pl := New(f, NewOptions(string(rec.Settings), string(rec.Settings) != "null"))
	pl.CaptureListing()
	pl.Enqueue()
	if rec.Enqueued != nil {
		compareAssets(t, rec.Name, "after wp_enqueue_scripts", *rec.Enqueued, f.assets)
	}
	if got := pl.Schema(); got != rec.Schema {
		t.Errorf("%s schema %s", rec.Name, diff(got, rec.Schema))
	}
	for i, call := range rec.Calls {
		f.cond = call.Conditionals
		if got := pl.Capture(call.In10); got != call.In10 {
			t.Errorf("%s call %d: capture changed the content", rec.Name, i)
		}
		for _, sc := range call.Shortcodes {
			pl.shortcode(t, rec.Name, sc)
		}
		if got := pl.TheContent(call.In100); got != call.Out {
			t.Errorf("%s call %d the_content %s", rec.Name, i, diff(got, call.Out))
		}
	}
	f.cond = rec.Conditionals["head"]
	for _, term := range rec.Terms {
		if got := pl.TermDescription(term.In); got != term.Out {
			t.Errorf("%s term_description:\n got %q\nwant %q", rec.Name, got, term.Out)
		}
	}
	for _, sc := range rec.Shortcodes {
		f.cond = sc.Conditionals
		pl.shortcode(t, rec.Name, sc)
	}
	f.cond = rec.Conditionals["head"]
	if got := pl.Footer(); got != rec.Footer {
		t.Errorf("%s wp_footer %s", rec.Name, diff(got, rec.Footer))
	}
	compareAssets(t, rec.Name, "at the end", rec.Done, f.assets)
}

func TestGoldenCases(t *testing.T) {
	for _, rec := range readGolden(t, "cases.jsonl.gz") {
		replay(t, &rec)
	}
}

func TestGoldenTTD(t *testing.T) {
	for _, rec := range readGolden(t, "ttd.jsonl.gz") {
		replay(t, &rec)
	}
}

// jsonable is a Go answer as EncodeJSON takes it.
func jsonable(v any) any {
	switch x := v.(type) {
	case int64:
		return json.Number(strconv.FormatInt(x, 10))
	case []any:
		for i := range x {
			x[i] = jsonable(x[i])
		}
	}
	return v
}

func TestGoldenHelpers(t *testing.T) {
	f, err := os.Open("../tests/golden/helpers.jsonl.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defaults := OptionsFrom(Defaults())
	s := bufio.NewScanner(z)
	for s.Scan() {
		var line struct {
			Fn    string          `json:"fn"`
			In    json.RawMessage `json:"in"`
			In64  string          `json:"in64"`
			Out   json.RawMessage `json:"out"`
			Out64 string          `json:"out64"`
		}
		if err := json.Unmarshal(s.Bytes(), &line); err != nil {
			t.Fatal(err)
		}
		value := DecodeJSON(string(line.In))
		in, _ := value.(string)
		if line.In64 != "" {
			raw, err := base64.StdEncoding.DecodeString(line.In64)
			if err != nil {
				t.Fatal(err)
			}
			in, value = string(raw), string(raw)
		}
		var got any
		fn, arg, _ := strings.Cut(line.Fn, ":")
		switch fn {
		case "wptexturize":
			got = texturize(in)
		case "sanitize_text_field":
			got = SanitizeTextField(in)
		case "esc_html":
			got = EscHTML(in)
		case "esc_js":
			got = EscJS(in)
		case "decode":
			got = Decode(in)
		case "remove_accents":
			got = RemoveAccents(in)
		case "wp_strip_all_tags":
			got = StripAllTags(in)
		case "strip_tags":
			got = StripTags(in)
		case "htmlentities2":
			got = Htmlentities2(in)
		case "sanitize_html_class":
			got = SanitizeHTMLClass(in)
		case "convert_chars":
			got = ConvertChars(in)
		case "get_the_title":
			got = TheTitle(in)
		case "heading_id":
			got = ""
			if Truthy(in) {
				got = GenerateID(in, defaults)
			}
		case "wp_trim_words":
			got = TrimWords(in, 3)
		case "str_word_count":
			got = strWordCount(in)
		case "sanitize_css_color":
			got = SanitizeCSSColor(in)
		case "sanitize_css_unit":
			got = SanitizeCSSUnit(in, "%")
		case "sanitize_css_font_weight":
			got = SanitizeFontWeight(in, "500")
		case "wp_json_encode":
			got = EncodeJSON(in)
		case "has_shortcode":
			got = HasShortcode(in, arg)
		case "wp_is_mobile":
			got = IsMobile(&fake{rec: &record{Agent: in}})
		case "string":
			got = Str(value)
		case "int":
			got = Int(value)
		case "bool":
			got = Truthy(value)
		case "absint":
			got = Absint(value)
		case "le":
			got = lessOrEqual(Int(arg), value)
		case "eq":
			got = LooseEqual(value, DecodeJSON(arg))
		case "gt":
			got = false
			switch b := DecodeJSON(arg).(type) {
			case string:
				f, _ := leadingNumber(b)
				got = Greater(value, f)
			case json.Number:
				f, _ := number(b)
				got = Greater(value, f)
			}
		case "in_array":
			list := []any{"post", json.Number("1"), "2"}
			got = []any{InArray(value, list, false), InArray(value, list, true)}
		case "json":
			got = EncodeJSON(value)
		case "sanitize":
			c := value.(*Map)
			stored, _ := c.Get("stored")
			input, _ := c.Get("input")
			posted, _ := c.Get("posted")
			opts := NewOptions("", false)
			if m, ok := stored.(*Map); ok {
				opts = OptionsFrom(m)
			}
			got = Sanitize(input, opts, posted == true)
		default:
			t.Fatalf("unknown function %s", line.Fn)
		}
		if line.Out64 != "" {
			raw, err := base64.StdEncoding.DecodeString(line.Out64)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(raw) {
				t.Errorf("%s(%q):\n got %q\nwant %q", line.Fn, in, got, raw)
			}
			continue
		}
		if g, w := EncodeJSON(jsonable(got)), EncodeJSON(DecodeJSON(string(line.Out))); g != w {
			t.Errorf("%s(%s %q):\n got %s\nwant %s", line.Fn, line.In, in, g, w)
		}
	}
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}
}
