// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import (
	"bufio"
	"compress/bzip2"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// facts are what reference/facts.php recorded on a page.
type facts struct {
	Page  map[string]json.RawMessage `json:"page"`
	Posts []struct {
		ID      int64                      `json:"id"`
		Facts   map[string]json.RawMessage `json:"facts"`
		Classes []string                   `json:"classes"`
	} `json:"posts"`
	Others  map[string]map[string]json.RawMessage `json:"others"`
	Queries []struct {
		Query json.RawMessage `json:"query"`
		IDs   []int64         `json:"ids"`
	} `json:"queries"`
	Mods     json.RawMessage             `json:"mods"`
	Meta     map[string]map[string][]any `json:"meta"`
	BodyCore []string                    `json:"body_core"`
	Body     []string                    `json:"body"`
	Assets   []asset                     `json:"assets"`
	Width    json.RawMessage             `json:"width"`
	Features map[string]json.RawMessage  `json:"features"`
	Menus    map[string]string           `json:"menus"`
	Sidebars []map[string]any            `json:"sidebars"`
	Sizes    json.RawMessage             `json:"sizes"`
	CSS      []string                    `json:"css"`
	Template string                      `json:"template"`
	Filters  map[string]json.RawMessage  `json:"filters"`
	Hooked   map[string][]struct {
		In  json.RawMessage `json:"in"`
		ID  int64           `json:"id"`
		Out json.RawMessage `json:"out"`
	} `json:"hooked"`
	Time int64 `json:"time"`
}

type asset struct {
	Kind   string          `json:"kind"`
	Handle string          `json:"handle"`
	Src    any             `json:"src"`
	Deps   []string        `json:"deps"`
	Ver    any             `json:"ver"`
	Args   any             `json:"args"`
	Queued bool            `json:"queued"`
	Extra  json.RawMessage `json:"extra"`
}

type golden struct {
	list, fixture, variant, url string
	facts                       facts
	// page is PHP's page, or "sha256:" and the SHA-256 of it normalized.
	page string
}

func (g golden) String() string { return g.list + " " + g.fixture + " " + g.variant + " " + g.url }

func (g golden) hashed() bool { return strings.HasPrefix(g.page, "sha256:") }

func raw(r json.RawMessage) V {
	v, _ := DecodeJSON(string(r))
	return v
}

// fake answers the theme's calls from a page's facts; the tags whose markup
// is WordPress's own and was not recorded answer a placeholder that matches
// any text, which a hashed page does not allow.
type fake struct {
	t    *testing.T
	g    *golden
	post int
	// current is the post another loop of the theme is at, for a filter
	// PHP ran there: get_the_ID() answers it.
	current int64
	holes   []string
	named   []string
	query   int
	// What the theme handed WordPress.
	assets   map[string]Asset
	enqueued []string
	inline   map[string][]string
	data     map[string][][2]string
	l10n     map[string]V
	supports map[string][]V
	menus    [][2]string
	sidebars []V
	sizes    map[string][3]V
	width    uint32
	editor   []string
	missing  map[string]bool
}

func newFake(t *testing.T, g *golden) *fake {
	return &fake{t: t, g: g, assets: map[string]Asset{}, inline: map[string][]string{}, data: map[string][][2]string{},
		l10n: map[string]V{}, supports: map[string][]V{}, sizes: map[string][3]V{}, missing: map[string]bool{}}
}

// The tags that print inside an attribute.
var attrTags = []string{"language_attributes", "body_class", "bloginfo"}

func (h *fake) hole(name string) string {
	pattern := `(?s:.*?)`
	if slices.Contains(attrTags, name) {
		pattern = `[^<>]*`
	}
	h.holes = append(h.holes, pattern)
	h.named = append(h.named, name)
	return "\x00" + strconv.Itoa(len(h.holes)-1) + "\x00"
}

func key(kind, name string, args []V) string {
	a := ""
	if len(args) > 0 {
		l := NewArray()
		for _, v := range args {
			l.Push(v)
		}
		a = EncodeJSON(l)
	}
	return kind + " " + name + " " + a
}

// fact is a recorded answer: the current post's, else the page's, else
// that of a post another query found.
func (h *fake) fact(kind, name string, args []V) (json.RawMessage, bool) {
	k := key(kind, name, args)
	if h.post > 0 && h.post <= len(h.g.facts.Posts) {
		if r, ok := h.g.facts.Posts[h.post-1].Facts[k]; ok {
			return r, true
		}
	}
	if r, ok := h.g.facts.Page[k]; ok {
		return r, true
	}
	ids := make([]string, 0, len(h.g.facts.Others))
	for id := range h.g.facts.Others {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if r, ok := h.g.facts.Others[id][k]; ok {
			return r, true
		}
	}
	return nil, false
}

func (h *fake) need(kind, name string, args []V) json.RawMessage {
	r, ok := h.fact(kind, name, args)
	if !ok && h.g.list == "" {
		// No page: the unit tests and the fuzz targets take nothing for an answer.
		return json.RawMessage("null")
	}
	if !ok {
		k := key(kind, name, args)
		if !h.missing[k] {
			h.missing[k] = true
			h.t.Errorf("%s: not recorded (BH_MISSING lists it for reference/calls/keys.tsv.gz): %s", h.g, k)
		}
		h.note(kind, name, args)
		return json.RawMessage("null")
	}
	return r
}

// note appends a call PHP's answer was not recorded for to BH_MISSING, as
// facts.php reads it from reference/calls/keys.tsv.gz: in the scope of the
// main query's post the theme was at, or of the page.
func (h *fake) note(kind, name string, args []V) {
	file := os.Getenv("BH_MISSING")
	if file == "" {
		return
	}
	scope := 0
	if h.post > 0 && h.post <= len(h.g.facts.Posts) {
		scope = h.post
	}
	_, a, _ := strings.Cut(strings.TrimPrefix(key(kind, name, args), kind+" "), " ")
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		h.t.Fatal(err)
	}
	defer f.Close()
	fmt.Fprintf(f, "%s\t%s\t%s\t%d\t%s\t%s\t%s\n", h.g.fixture, h.g.variant, h.g.url, scope, kind, name, a)
}

func (h *fake) Filter(hook string, value V, args ...V) V {
	if r, ok := h.g.facts.Filters[hook]; ok {
		OwnFilter(hook, value, args...)
		return raw(r)
	}
	return OwnFilter(hook, value, args...)
}

func (h *fake) Do(hook string, args ...V) string { return OwnAction(hook, args...) }

func (h *fake) Is(name string, args ...V) (bool, error) {
	return Truthy(raw(h.need("is", name, args))), nil
}

func (h *fake) Print(name string, args ...V) (string, error) {
	if name == "comment_form" {
		// Recorded as the page printed it, whatever its arguments.
		args = nil
	}
	if r, ok := h.fact("print", name, args); ok {
		return raw(r).String(), nil
	}
	if name == "dynamic_sidebar" && h.g.hashed() {
		// A sidebar PHP did not print is inactive.
		return "", nil
	}
	h.note("print", name, args)
	return h.hole(name), nil
}

// escURL is esc_url() of the URLs the fixtures and the variants hold.
func escURL(u string) string {
	return strings.NewReplacer("&", "&#038;", "'", "&#039;").Replace(u)
}

func (h *fake) Get(name string, args ...V) (V, error) {
	if name == "comments_template" {
		// The host names the theme's file, which the theme renders.
		return S("comments.php"), nil
	}
	if name == "get_the_ID" && h.current != 0 {
		return I(h.current), nil
	}
	return raw(h.need("get", name, args)), nil
}

// fakeSelf are the context functions the fake answers itself when PHP's answer
// was not recorded: esc_url() as it treats the fixtures' URLs, the others
// leaving the theme's text unchanged.
var fakeSelf = []string{"esc_url", "wp_kses", "wp_kses_post", "wp_strip_all_tags", "force_balance_tags", "strip_shortcodes", "sanitize_text_field"}

func (h *fake) Context(name string, args ...V) (V, error) {
	full := args
	if name == "wp_kses" && len(args) > 1 && len(args[1].String()) > 256 {
		// facts.php keys a long allowed list by its SHA-256.
		sum := sha256.Sum256([]byte(args[1].String()))
		args = []V{args[0], S("sha256:" + hex.EncodeToString(sum[:]))}
	}
	if r, ok := h.fact("context", name, args); ok {
		return raw(r), nil
	}
	if name == "esc_url" {
		h.note("context", name, args)
		return S(escURL(args[0].String())), nil
	}
	if slices.Contains(fakeSelf, name) {
		h.note("context", name, full)
		if strings.HasPrefix(name, "wp_kses") && strings.Contains(args[0].String(), "&") {
			// What kses makes of entities is its own.
			return S(h.hole("")), nil
		}
		if name == "wp_kses" && len(args) > 1 && !strings.HasPrefix(args[1].String(), "sha256:") {
			return S(fakeKses(args[0].String(), args[1].String())), nil
		}
		return args[0], nil
	}
	return raw(h.need("context", name, args)), nil
}

func (h *fake) HavePosts() bool { return h.post < len(h.g.facts.Posts) }
func (h *fake) ThePost()        { h.post++ }
func (h *fake) RewindPosts()    { h.post = 0 }
func (h *fake) ResetPostdata()  {}

func (h *fake) Part(kind Part, slug, name string, _ V) string {
	switch kind {
	case Header:
		slug = "header"
	case Footer:
		slug = "footer"
	case Sidebar:
		slug = "sidebar"
	}
	files := Files()
	if name != "" && slices.Contains(files, slug+"-"+name+".php") {
		return slug + "-" + name + ".php"
	}
	if slices.Contains(files, slug+".php") {
		return slug + ".php"
	}
	return ""
}

func (h *fake) Option(name string) (V, bool, error) {
	if name == ModsOption {
		v := raw(h.g.facts.Mods)
		return v, v.K != Null, nil
	}
	v := raw(h.need("option", name, nil))
	return v, v.K != Null, nil
}

func (h *fake) Meta(id int64, k string) (V, error) {
	meta, ok := h.g.facts.Meta[strconv.FormatInt(id, 10)]
	if !ok && id > 0 {
		h.t.Errorf("%s: the meta of %d not recorded", h.g, id)
	}
	values := meta[k]
	if len(values) == 0 {
		return S(""), nil
	}
	return S(fmt.Sprint(values[0])), nil
}

func (h *fake) Can(capability string) bool { return Truthy(raw(h.need("can", capability, nil))) }

func (h *fake) Time() int64 { return h.g.facts.Time }

func (h *fake) Queued(_ bool, handle string) bool { return Truthy(raw(h.need("queued", handle, nil))) }

func (h *fake) RemoveSupport(feature string) { delete(h.supports, feature) }

func (h *fake) Translate(text, _ string) string { return text }

func (h *fake) Plural(single, plural string, n int64, _ string) string {
	if n == 1 {
		return single
	}
	return plural
}

func (h *fake) AddSupport(feature string, args ...V) error {
	h.supports[feature] = args
	return nil
}

func (h *fake) RegisterNavMenus(locations [][2]string) error {
	h.menus = append(h.menus, locations...)
	return nil
}

func (h *fake) RegisterSidebar(args V) (string, error) {
	h.sidebars = append(h.sidebars, args)
	return args.Get("id").String(), nil
}

func (h *fake) AddImageSize(name string, width, height uint32, crop V) error {
	h.sizes[name] = [3]V{I(int64(width)), I(int64(height)), crop}
	return nil
}

func (h *fake) AddEditorStyle(files ...string) error {
	h.editor = append(h.editor, files...)
	return nil
}

func (h *fake) SetContentWidth(width uint32) error {
	h.width = width
	return nil
}

func (h *fake) Register(a Asset) error {
	h.assets[a.Handle] = a
	return nil
}

func (h *fake) Enqueue(_ bool, handle string) error {
	h.enqueued = append(h.enqueued, handle)
	return nil
}

// AddInline keeps what wp_add_inline_style() keeps: not an empty text.
func (h *fake) AddInline(_ bool, handle, data string, _ bool) error {
	if data != "" {
		h.inline[handle] = append(h.inline[handle], data)
	}
	return nil
}

func (h *fake) AddData(_ bool, handle, k, value string) error {
	h.data[handle] = append(h.data[handle], [2]string{k, value})
	return nil
}

func (h *fake) Localize(handle, object string, l10n V) error {
	h.l10n[handle+" "+object] = l10n
	return nil
}

// Posts answers the theme's other queries in the order PHP ran them.
func (h *fake) Posts(args V) ([]int64, error) {
	if h.query >= len(h.g.facts.Queries) {
		h.t.Errorf("%s: a query PHP did not run: %s", h.g, EncodeJSON(args))
		return nil, nil
	}
	q := h.g.facts.Queries[h.query]
	h.query++
	if got, want := EncodeJSON(args), EncodeJSON(raw(q.Query)); got != want {
		h.t.Errorf("%s: query %s, PHP's %s", h.g, got, want)
	}
	return q.IDs, nil
}

func unescape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 == len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		b.WriteByte(map[byte]byte{'n': '\n', 't': '\t', 'r': '\r', '\\': '\\'}[s[i]])
	}
	return b.String()
}

func bunzipLines(t *testing.T, name string, each func(string)) {
	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	lines := bufio.NewScanner(bzip2.NewReader(file))
	lines.Buffer(nil, 1<<26)
	for lines.Scan() {
		each(lines.Text())
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
}

var (
	ref    = regexp.MustCompile(`\{"\$ref":"[0-9a-f]{20}"\}`)
	keyRef = regexp.MustCompile(`"\$key:[0-9a-f]{20}"`)
)

// expandPage puts a compacted page's lines back (reference/compact.py).
func expandPage(t *testing.T, page string, values map[string]string) string {
	if strings.HasPrefix(page, "sha256:") {
		return page
	}
	var parts []any
	if err := json.Unmarshal([]byte(page), &parts); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, p := range parts {
		if m, ok := p.(map[string]any); ok {
			b.WriteString(values[m["$ref"].(string)])
		} else {
			b.WriteString(p.(string))
		}
	}
	return b.String()
}

var loaded []golden

// goldens are every row of tests/golden/pages-*.tsv.bz2, with the values
// and the long keys of facts pages-*.values.tsv.bz2 holds put back.
func goldens(t *testing.T) []golden {
	if loaded != nil {
		return loaded
	}
	files, _ := filepath.Glob("../tests/golden/pages-*.tsv.bz2")
	sort.Strings(files)
	for _, name := range files {
		if strings.HasSuffix(name, ".values.tsv.bz2") {
			continue
		}
		list := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(name), "pages-"), ".tsv.bz2")
		values := map[string]string{}
		bunzipLines(t, strings.TrimSuffix(name, ".tsv.bz2")+".values.tsv.bz2", func(line string) {
			h, v, _ := strings.Cut(line, "\t")
			values[h] = unescape(v)
		})
		bunzipLines(t, name, func(line string) {
			c := strings.Split(line, "\t")
			g := golden{list: list, fixture: c[0], variant: c[1], url: unescape(c[2]), page: expandPage(t, unescape(c[4]), values)}
			text := ref.ReplaceAllStringFunc(unescape(c[3]), func(m string) string { return values[m[9:29]] })
			text = keyRef.ReplaceAllStringFunc(text, func(m string) string {
				k, _ := json.Marshal(values[m[6:26]])
				return string(k)
			})
			if err := json.Unmarshal([]byte(text), &g.facts); err != nil {
				t.Fatalf("%s: %v", g, err)
			}
			loaded = append(loaded, g)
		})
	}
	if len(loaded) == 0 {
		t.Fatal("no golden pages")
	}
	return loaded
}

var (
	menuItemID = regexp.MustCompile(` id="menu-item-[0-9]+"`)
	menuID     = regexp.MustCompile(`<ul id="menu-[^"]*"`)
	loadAttrs  = regexp.MustCompile(` (?:loading="lazy"|decoding="async"|fetchpriority="high"|loading='lazy'|decoding='async'|fetchpriority='high')`)
)

// normalize takes out what WordPress numbers per print, as golden.sh does
// before hashing: the menus' ids and the images' loading attributes and
// the automatic sizes that go with them.
func normalize(s string) string {
	s = menuItemID.ReplaceAllString(s, "")
	s = menuID.ReplaceAllString(s, `<ul id="menu-"`)
	s = strings.ReplaceAll(s, `sizes="auto, `, `sizes="`)
	return loadAttrs.ReplaceAllString(s, "")
}

// pattern turns the theme's output with placeholders into an anchored regexp.
func pattern(out string, holes []string) *regexp.Regexp {
	var b strings.Builder
	b.WriteString(`^`)
	for i, part := range strings.Split(out, "\x00") {
		if i%2 == 0 {
			b.WriteString(regexp.QuoteMeta(part))
		} else {
			n, _ := strconv.Atoi(part)
			b.WriteString(holes[n])
		}
	}
	b.WriteString(`$`)
	return regexp.MustCompile(b.String())
}

// firstMiss names the first literal piece of the theme's output not found in order in the page.
func firstMiss(out, page string) string {
	at := 0
	for i, part := range strings.Split(out, "\x00") {
		if i%2 == 1 || part == "" {
			continue
		}
		found := strings.Index(page[at:], part)
		if found < 0 {
			// The longest prefix of the piece that is there.
			n := len(part)
			for n > 0 && !strings.Contains(page[at:], part[:n]) {
				n /= 2
			}
			for n < len(part) && strings.Contains(page[at:], part[:n+1]) {
				n++
			}
			where := at + strings.Index(page[at:], part[:n])
			return fmt.Sprintf("after %q\nPHP has %q\nport has %q", part[max(0, n-200):n], page[where+n:min(len(page), where+n+200)], part[n:min(len(part), n+200)])
		}
		at += found + len(part)
	}
	return "every piece is there; a placeholder's pattern does not fit"
}

var tagAttrs = regexp.MustCompile(`<([a-z]+)((?:\s+[a-z-]+="[^"]*")*)\s*(/?)>`)
var attr = regexp.MustCompile(`\s+([a-z-]+)="[^"]*"`)

// fakeKses is wp_kses() of the theme's own markup, plain tags with quoted
// attributes: the attributes the allowed list does not name are dropped.
func fakeKses(text, allowed string) string {
	list, _ := DecodeJSON(allowed)
	return tagAttrs.ReplaceAllStringFunc(text, func(tag string) string {
		m := tagAttrs.FindStringSubmatch(tag)
		keep := list.Get(m[1])
		out := "<" + m[1]
		for _, a := range attr.FindAllStringSubmatch(m[2], -1) {
			if keep.Exists(a[1]) {
				out += a[0]
			}
		}
		if m[3] != "" {
			out += " /"
		}
		return out + ">"
	})
}
