// SPDX-License-Identifier: AGPL-3.0-or-later

package insp

import (
	"bufio"
	"compress/gzip"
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
	Time     int64                       `json:"time"`
	Head     string                      `json:"head"`
	Fonts    string                      `json:"fonts"`
}

type asset struct {
	Kind   string          `json:"kind"`
	Handle string          `json:"handle"`
	Src    any             `json:"src"`
	Deps   []string        `json:"deps"`
	Ver    any             `json:"ver"`
	Args   any             `json:"args"`
	Done   bool            `json:"done"`
	Extra  json.RawMessage `json:"extra"`
}

type golden struct {
	list, fixture, variant, url string
	facts                       facts
	page                        string
}

func (g golden) String() string { return g.list + " " + g.fixture + " " + g.variant + " " + g.url }

func raw(r json.RawMessage) V {
	v, _ := DecodeJSON(string(r))
	return v
}

// fake answers the theme's calls from a page's facts; the tags whose markup
// is WordPress's own answer a placeholder that matches any text.
type fake struct {
	t     *testing.T
	g     *golden
	post  int
	holes []string
	// What the theme handed WordPress.
	assets   map[string]Asset
	enqueued []string
	inline   map[string][]string
	supports map[string][]V
	menus    [][2]string
	sidebars []V
	sizes    map[string][3]V
	width    uint32
	editor   []string
	missing  map[string]bool
}

func newFake(t *testing.T, g *golden) *fake {
	h := &fake{t: t, g: g, assets: map[string]Asset{}, inline: map[string][]string{},
		supports: map[string][]V{}, sizes: map[string][3]V{}, missing: map[string]bool{}}
	unknownFile = func(string) string { return h.hole("") }
	return h
}

// The tags that print inside an attribute.
var attrTags = []string{"language_attributes", "body_class", "post_class", "bloginfo", "menu_id", "wp_unique_id"}

func (h *fake) hole(name string) string {
	pattern := `(?s:.*?)`
	if slices.Contains(attrTags, name) {
		pattern = `[^<>]*`
	}
	if name == "item_id" {
		pattern = `(?: id="menu-item-[0-9]+")?`
	}
	h.holes = append(h.holes, pattern)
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

// fact is a recorded answer: the current post's, else the page's.
func (h *fake) fact(kind, name string, args []V) (json.RawMessage, bool) {
	k := key(kind, name, args)
	if h.post > 0 && h.post <= len(h.g.facts.Posts) {
		if r, ok := h.g.facts.Posts[h.post-1].Facts[k]; ok {
			return r, true
		}
	}
	r, ok := h.g.facts.Page[k]
	return r, ok
}

func (h *fake) need(kind, name string, args []V) json.RawMessage {
	r, ok := h.fact(kind, name, args)
	if !ok {
		k := key(kind, name, args)
		if !h.missing[k] {
			h.missing[k] = true
			h.t.Errorf("%s: not recorded, add to reference/calls.list: %s", h.g, k)
		}
		return json.RawMessage("null")
	}
	return r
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
	if r, ok := h.fact("print", name, args); ok {
		return raw(r).String(), nil
	}
	if name == "esc_url" {
		return escURL(args[0].String()), nil
	}
	switch name {
	case "comment_form":
		// Core's form of the post, which the port rewrites: no placeholder.
		return raw(h.need("print", name, args)).String(), nil
	case "wp_body_open":
		// The theme's own callback, then what plugins and core add.
		return OwnAction(name) + h.hole(""), nil
	}
	return h.hole(name), nil
}

// escURL is esc_url() of the URLs the fixtures hold.
func escURL(u string) string {
	return strings.NewReplacer("&", "&#038;", "'", "&#039;").Replace(u)
}

func (h *fake) Get(name string, args ...V) (V, error) {
	switch name {
	case "comments_template":
		// The host names the theme's file, which the theme renders.
		return S("comments.php"), nil
	case "get_search_form":
		return Map("echo", true, "aria_label", ""), nil
	}
	if name == "wp_unique_id" {
		// Numbered by the forms printed before it.
		return S(h.hole(name)), nil
	}
	v := raw(h.need("get", name, args))
	if (name == "get_the_post_thumbnail" || name == "get_post_gallery") && Truthy(v) {
		// Their loading attributes and gallery ids count what printed before.
		return S(h.hole("")), nil
	}
	if name == "wp_nav_menu" && v.K == Str {
		// WordPress numbers a menu's id by the times it printed it.
		// and gives its items ids the first time only.
		out := v.S
		if m := menuID.FindStringSubmatchIndex(out); m != nil {
			out = out[:m[2]] + h.hole("menu_id") + out[m[3]:]
		}
		return S(itemID.ReplaceAllStringFunc(out, func(string) string { return "<li" + h.hole("item_id") })), nil
	}
	return v, nil
}

var menuID = regexp.MustCompile(`<ul id="(menu-[^"]*)"`)
var itemID = regexp.MustCompile(`<li(?: id="menu-item-[0-9]+")?`)

// granted are the context reads the host answers for this theme, by the
// manifest or with no grant of their own; it denies every other name.
var granted = []string{"admin_url", "esc_url", "get_post_field", "get_terms", "get_the_terms", "wp_kses", "wp_kses_post", "wp_strip_all_tags"}

// pure are the context functions the fake answers itself: esc_url() as it
// treats the fixtures' URLs, the others leaving the theme's text unchanged.
var pure = []string{"esc_url", "wp_kses", "wp_kses_post", "wp_strip_all_tags"}

func (h *fake) Context(name string, args ...V) (V, error) {
	if !slices.Contains(granted, name) {
		return V{}, fmt.Errorf("%s is not a context read an extension may make", name)
	}
	if r, ok := h.fact("context", name, args); ok {
		return raw(r), nil
	}
	if name == "esc_url" {
		return S(escURL(args[0].String())), nil
	}
	if slices.Contains(pure, name) {
		if strings.HasPrefix(name, "wp_kses") && strings.Contains(args[0].String(), "&") {
			// What kses makes of entities is its own.
			return S(h.hole("")), nil
		}
		if name == "wp_kses" && len(args) > 1 {
			return S(kses(args[0].String(), args[1].String())), nil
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
	if slices.Contains(files, slug+".php") || partial {
		// A part not ported in this tree is a placeholder (see unknownFile).
		return slug + ".php"
	}
	return ""
}

// partial is set while parts of the theme are ported in other trees: a
// template or part not here matches any text.
var partial = true

func (h *fake) Option(name string) (V, bool, error) {
	if name == ModsOption {
		v := raw(h.g.facts.Mods)
		return v, v.K != Null, nil
	}
	v := raw(h.need("option", name, nil))
	return v, v.K != Null, nil
}

func (h *fake) Meta(id int64, k string) (V, error) {
	values := h.g.facts.Meta[strconv.FormatInt(id, 10)][k]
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

func (h *fake) AddInline(_ bool, handle, data string, _ bool) error {
	h.inline[handle] = append(h.inline[handle], data)
	return nil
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

var loaded []golden

// goldens are every row of tests/golden/pages-*.tsv.gz.
func goldens(t *testing.T) []golden {
	if loaded != nil {
		return loaded
	}
	files, _ := filepath.Glob("../tests/golden/pages-*.tsv.gz")
	sort.Strings(files)
	for _, name := range files {
		list := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(name), "pages-"), ".tsv.gz")
		file, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		z, err := gzip.NewReader(file)
		if err != nil {
			t.Fatal(err)
		}
		lines := bufio.NewScanner(z)
		lines.Buffer(nil, 1<<26)
		for lines.Scan() {
			c := strings.Split(lines.Text(), "\t")
			g := golden{list: list, fixture: c[0], variant: c[1], url: unescape(c[2]), page: unescape(c[4])}
			if err := json.Unmarshal([]byte(unescape(c[3])), &g.facts); err != nil {
				t.Fatalf("%s: %v", g, err)
			}
			loaded = append(loaded, g)
		}
		file.Close()
	}
	if len(loaded) == 0 {
		t.Fatal("no golden pages")
	}
	return loaded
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
			return fmt.Sprintf("after %q\nPHP has %q\nport has %q", part[:n], page[where+n:min(len(page), where+n+200)], part[n:min(len(part), n+200)])
		}
		at += found + len(part)
	}
	return "every piece is there; a placeholder's pattern does not fit"
}

var tagAttrs = regexp.MustCompile(`<([a-z]+)((?:\s+[a-z-]+="[^"]*")*)\s*(/?)>`)
var attr = regexp.MustCompile(`\s+([a-z-]+)="[^"]*"`)

// kses is wp_kses() of the theme's own markup, plain tags with quoted
// attributes: the attributes the allowed list does not name are dropped.
func kses(text, allowed string) string {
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
