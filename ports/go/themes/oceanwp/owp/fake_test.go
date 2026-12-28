// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import (
	"bufio"
	"compress/gzip"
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

// rawMap is a JSON object, which PHP encodes as [] when it is empty.
type rawMap map[string]json.RawMessage

func (m *rawMap) UnmarshalJSON(b []byte) error {
	if string(b) == "[]" {
		*m = rawMap{}
		return nil
	}
	return json.Unmarshal(b, (*map[string]json.RawMessage)(m))
}

// facts are what reference/facts.php recorded on a page.
type facts struct {
	Page  rawMap `json:"page"`
	Posts []struct {
		ID    int64  `json:"id"`
		Facts rawMap `json:"facts"`
	} `json:"posts"`
	// Pre are the post calls before the loop.
	Pre      rawMap                       `json:"pre"`
	Mods     json.RawMessage              `json:"mods"`
	Meta     map[string]map[string][]any  `json:"meta"`
	BodyCore []string                     `json:"body_core"`
	Body     []string                     `json:"body"`
	Assets   []asset                      `json:"assets"`
	Queue    map[string][]string          `json:"queue"`
	Width    json.RawMessage              `json:"width"`
	Features rawMap                       `json:"features"`
	Menus    map[string]string            `json:"menus"`
	Sidebars []map[string]any             `json:"sidebars"`
	Template string                       `json:"template"`
	Filters  rawMap                       `json:"filters"`
	Time     int64                        `json:"time"`
	Nonce    string                       `json:"nonce"`
	Printed  map[string]string            `json:"printed"`
	Traces   map[string][]json.RawMessage `json:"traces"`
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
	// page is PHP's page, or "sha256:" and its hash.
	page string
}

func (g golden) String() string { return g.list + " " + g.fixture + " " + g.variant + " " + g.url }

func raw(r json.RawMessage) V {
	v, _ := DecodeJSON(string(r))
	return v
}

// fake answers the theme's calls from a page's facts: recorded calls,
// then traces (what core printed, in the order the theme asked for it); a
// tag neither answers is a placeholder that matches any text.
type fake struct {
	t     *testing.T
	g     *golden
	post  int
	holes []string
	// holed names the tags that printed a placeholder.
	holed []string
	// next is the next unread trace of each name.
	next map[string]int
	// What the theme handed WordPress.
	assets     map[string]Asset
	enqueued   []string
	deregister []string
	inline     map[string][]string
	localized  map[string]V
	supports   map[string][]V
	menus      [][2]string
	sidebars   []V
	sizes      map[string][3]V
	width      uint32
	editor     []string
	removed    []string
	updated    map[string]V
	missing    map[string]bool
}

func newFake(t *testing.T, g *golden) *fake {
	h := &fake{t: t, g: g, next: map[string]int{}, assets: map[string]Asset{}, inline: map[string][]string{},
		localized: map[string]V{}, supports: map[string][]V{}, sizes: map[string][3]V{}, updated: map[string]V{}, missing: map[string]bool{}}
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
	h.holes = append(h.holes, pattern)
	h.holed = append(h.holed, name)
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
	if h.post == 0 {
		if r, ok := h.g.facts.Pre[k]; ok {
			return r, true
		}
	} else if h.post <= len(h.g.facts.Posts) {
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
			h.t.Errorf("%s: not recorded, add to reference/calls/*.list: %s", h.g, k)
		}
		return json.RawMessage("null")
	}
	return r
}

// traceOf names the trace of a tag: what core printed for it in order.
var traceOf = map[string]string{
	"wp_nav_menu": "wp_nav_menu", "get_the_post_thumbnail": "get_the_post_thumbnail", "the_post_thumbnail": "get_the_post_thumbnail",
	"the_content": "the_content", "get_avatar": "get_avatar", "wp_get_attachment_image": "wp_get_attachment_image",
	"get_custom_logo": "get_custom_logo", "the_custom_logo": "get_custom_logo", "wp_link_pages": "wp_link_pages",
	"comment_form": "comment_form", "wp_unique_id": "wp_unique_id", "the_post_navigation": "the_post_navigation",
	"paginate_links": "paginate_links", "the_comments_navigation": "the_comments_navigation",
	"wp_list_comments": "wp_list_comments",
}

// trace is the next recorded output of a tag that has a trace.
func (h *fake) trace(name string) (V, bool) {
	t, ok := traceOf[name]
	if !ok {
		return none, false
	}
	list := h.g.facts.Traces[t]
	i := h.next[t]
	if i >= len(list) {
		// No trace is kept of what printed nothing: a location with no
		// menu, closed comments, a single page of comments.
		return S(""), true
	}
	h.next[t]++
	return raw(list[i]), true
}

func (h *fake) Filter(hook string, value V, args ...V) V {
	if hook == "the_content" {
		if v, ok := h.trace(hook); ok {
			OwnFilter(hook, value, args...)
			return v
		}
	}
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

// printedOf are the tags whose output facts.php kept whole.
var printedOf = map[string]string{"wp_head": "wp_head", "wp_footer": "wp_footer", "wp_body_open": "wp_body_open"}

func (h *fake) Print(name string, args ...V) (string, error) {
	if r, ok := h.fact("print", name, args); ok {
		return raw(r).String(), nil
	}
	if name == "body_class" && len(args) == 0 {
		// Core's classes through the theme's filter, as body_class() prints them.
		var classes []string
		for _, c := range OwnFilter("body_class", List(h.g.facts.BodyCore...), NewArray()).Values() {
			if c := escAttr(c.String()); !slices.Contains(classes, c) {
				classes = append(classes, c)
			}
		}
		return `class="` + escAttr(strings.Join(classes, " ")) + `"`, nil
	}
	if name == "post_class" {
		return h.postClass(args), nil
	}
	if name == "edit_post_link" {
		// The goldens are a visitor's pages, who may edit nothing.
		return "", nil
	}
	if p, ok := printedOf[name]; ok {
		if out, ok := h.g.facts.Printed[p]; ok {
			return out, nil
		}
	}
	if v, ok := h.trace(name); ok {
		return v.String(), nil
	}
	return h.hole(name), nil
}

// postClass is post_class( $class, $post ): the extra classes, then core's
// recorded ones, through the theme's filter.
func (h *fake) postClass(args []V) string {
	id := arg(args, 1)
	if id.K == Null {
		switch {
		case h.post > 0 && h.post <= len(h.g.facts.Posts):
			id = I(h.g.facts.Posts[h.post-1].ID)
		case len(h.g.facts.Posts) > 0:
			id = I(h.g.facts.Posts[0].ID)
		}
	}
	extra := arg(args, 0)
	classes := NewArray()
	if extra.K == Arr {
		for _, c := range extra.Values() {
			classes.Push(c)
		}
	} else if extra.String() != "" {
		for _, c := range strings.Fields(extra.String()) {
			classes.Push(S(c))
		}
	}
	for _, c := range raw(h.need("get", "owp_core_post_class", []V{id})).Values() {
		classes.Push(c)
	}
	var out []string
	for _, c := range OwnFilter("post_class", classes, extra, id).Values() {
		if c := escAttr(c.String()); !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	return `class="` + escAttr(strings.Join(out, " ")) + `"`
}

// fakeEscURL is esc_url() of the URLs the fixtures hold.
// fakeEscURL is esc_url()'s entity step: an entity stays one, "&amp;" and a
// bare "&" print as "&#038;".
func fakeEscURL(u string) string {
	var b strings.Builder
	for i := 0; i < len(u); i++ {
		switch {
		case strings.HasPrefix(u[i:], "&amp;"):
			b.WriteString("&#038;")
			i += len("&amp;") - 1
		case u[i] == '&' && entityAt.MatchString(u[i+1:]):
			b.WriteByte('&')
		case u[i] == '&':
			b.WriteString("&#038;")
		case u[i] == '\'':
			b.WriteString("&#039;")
		default:
			b.WriteByte(u[i])
		}
	}
	return b.String()
}

func (h *fake) Get(name string, args ...V) (V, error) {
	if r, ok := h.fact("get", name, args); ok {
		return raw(r), nil
	}
	if v, ok := h.trace(name); ok {
		return v, nil
	}
	if name == "comments_template" {
		// The host names the theme's file, which the theme renders.
		return S("comments.php"), nil
	}
	return raw(h.need("get", name, args)), nil
}

var (
	startTag   = regexp.MustCompile(`<([a-zA-Z][a-zA-Z0-9-]*)((?:\s+[^\s=/>]+(?:\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+))?)*)\s*(/?)>`)
	zeroEntity = regexp.MustCompile(`&#0+([0-9]+);`)
	entityAt   = regexp.MustCompile(`^(?:[a-zA-Z][a-zA-Z0-9]*|#[0-9]+|#[xX][0-9a-fA-F]+);`)
	tagAttr    = regexp.MustCompile(`([^\s=/>]+)(?:\s*=\s*("[^"]*"|'[^']*'|[^\s>]+))?`)
)

var voidTags = []string{"area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "source", "track", "wbr"}

// imgAttrs are the img attributes wp_kses_allowed_html( 'post' ) allows in WordPress 7.2.
var imgAttrs = []string{"alt", "align", "border", "height", "hspace", "loading", "longdesc", "vspace", "src", "usemap", "width",
	"aria-controls", "aria-current", "aria-describedby", "aria-details", "aria-expanded", "aria-hidden", "aria-label",
	"aria-labelledby", "aria-live", "class", "dir", "hidden", "id", "lang", "style", "tabindex", "title", "role", "xml:lang"}

// ksesTags writes each start tag as WordPress 7.2's kses does for allowed
// markup: its attributes sorted by name, each in double quotes, an img's
// attributes it does not allow left out, no slash closing a void element,
// numeric entities without leading zeros and a bare ampersand as &amp;.
func ksesTags(s string) string {
	s = zeroEntity.ReplaceAllString(s, "&#$1;")
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		b.WriteByte(s[i])
		if s[i] == '&' && !entityAt.MatchString(s[i+1:]) {
			b.WriteString("amp;")
		}
	}
	s = b.String()
	return startTag.ReplaceAllStringFunc(s, func(tag string) string {
		m := startTag.FindStringSubmatch(tag)
		type attr struct{ name, value string }
		var attrs []attr
		for _, a := range tagAttr.FindAllStringSubmatch(m[2], -1) {
			if strings.EqualFold(m[1], "img") && !slices.Contains(imgAttrs, strings.ToLower(a[1])) && !strings.HasPrefix(a[1], "data-") {
				continue
			}
			if slices.Contains([]string{"itemprop", "itemscope", "itemtype"}, strings.ToLower(a[1])) {
				// No tag of wp_kses_allowed_html( 'post' ) allows the schema attributes.
				continue
			}
			v := a[2]
			if len(v) > 1 && (v[0] == '"' || v[0] == '\'') {
				v = v[1 : len(v)-1]
			}
			attrs = append(attrs, attr{strings.ToLower(a[1]), strings.ReplaceAll(v, `"`, "&quot;")})
		}
		sort.SliceStable(attrs, func(i, j int) bool { return attrs[i].name < attrs[j].name })
		out := "<" + m[1]
		for _, a := range attrs {
			out += " " + a.name + `="` + a.value + `"`
		}
		if m[3] != "" && !slices.Contains(voidTags, strings.ToLower(m[1])) {
			out += " /"
		}
		return out + ">"
	})
}

// pure are the context functions the fake answers itself: esc_url() as it
// treats the fixtures' URLs, the others leaving the theme's text unchanged.
var pure = []string{"esc_url", "wp_kses", "wp_kses_post", "wp_strip_all_tags"}

func (h *fake) Context(name string, args ...V) (V, error) {
	if r, ok := h.fact("context", name, args); ok {
		return raw(r), nil
	}
	if name == "esc_url" {
		return S(fakeEscURL(args[0].String())), nil
	}
	if slices.Contains(pure, name) {
		if strings.HasPrefix(name, "wp_kses") {
			return S(ksesTags(args[0].String())), nil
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
		// A part not ported yet is a placeholder (see unknownFile).
		return slug + ".php"
	}
	return ""
}

// partial is set while parts of the theme are not ported yet: a template
// or part missing matches any text.
var partial = os.Getenv("OWP_PARTIAL") != ""

func (h *fake) Option(name string) (V, bool, error) {
	if name == ModsOption {
		v := raw(h.g.facts.Mods)
		return v, v.K != Null, nil
	}
	v := raw(h.need("option", name, nil))
	return v, v.K != Null, nil
}

func (h *fake) UpdateOption(name string, v V) error {
	h.updated[name] = v
	return nil
}

func (h *fake) Meta(id int64, k string) (V, error) {
	values := h.g.facts.Meta[strconv.FormatInt(id, 10)][k]
	if len(values) == 0 {
		return S(""), nil
	}
	if s, ok := values[0].(string); ok {
		return S(s), nil
	}
	b, _ := json.Marshal(values[0])
	return raw(b), nil
}

func (h *fake) Can(capability string) bool { return Truthy(raw(h.need("can", capability, nil))) }

func (h *fake) Nonce(string) string { return h.g.facts.Nonce }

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
	h.assets[kindName(a.Script)+" "+a.Handle] = a
	return nil
}

func kindName(script bool) string {
	if script {
		return "script"
	}
	return "style"
}

func (h *fake) Enqueue(script bool, handle string) error {
	h.enqueued = append(h.enqueued, kindName(script)+" "+handle)
	return nil
}

func (h *fake) Deregister(script bool, handle string) error {
	h.deregister = append(h.deregister, kindName(script)+" "+handle)
	return nil
}

func (h *fake) AddInline(script bool, handle, data string, _ bool) error {
	k := kindName(script) + " " + handle
	h.inline[k] = append(h.inline[k], data)
	return nil
}

func (h *fake) Localize(handle, name string, l10n V) error {
	h.localized[handle+" "+name] = l10n
	return nil
}

func (h *fake) RemoveCore(hook, function string, priority int32) error {
	h.removed = append(h.removed, hook+" "+function+" "+strconv.Itoa(int(priority)))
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

// readRows reads a gzipped golden file of rows.
func readRows(t *testing.T, name, list string) []golden {
	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	z, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	var rows []golden
	lines := bufio.NewScanner(z)
	lines.Buffer(nil, 1<<27)
	for lines.Scan() {
		c := strings.Split(lines.Text(), "\t")
		g := golden{list: list, fixture: c[0], variant: c[1], url: unescape(c[2]), page: unescape(c[4])}
		if err := json.Unmarshal([]byte(unescape(c[3])), &g.facts); err != nil {
			t.Fatalf("%s: %v", g, err)
		}
		rows = append(rows, g)
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	return rows
}

// goldens are every row of tests/golden/pages-*.tsv.gz; with OWP_PAGES set
// to a folder of the recorder's full pages, a hashed page is read from there.
func goldens(t *testing.T) []golden {
	if loaded != nil {
		return loaded
	}
	files, _ := filepath.Glob("../tests/golden/pages-*.tsv.gz")
	sort.Strings(files)
	full := map[string]string{}
	if dir := os.Getenv("OWP_PAGES"); dir != "" {
		more, _ := filepath.Glob(dir + "/pages-*.tsv.gz")
		for _, name := range more {
			for _, g := range readRows(t, name, "") {
				full[g.fixture+" "+g.variant+" "+g.url] = g.page
			}
		}
	}
	for _, name := range files {
		list := strings.TrimSuffix(strings.TrimPrefix(filepath.Base(name), "pages-"), ".tsv.gz")
		for _, g := range readRows(t, name, list) {
			if page, ok := full[g.fixture+" "+g.variant+" "+g.url]; ok && hashOf(page) == g.page {
				g.page = page
			}
			loaded = append(loaded, g)
		}
	}
	if len(loaded) == 0 {
		t.Fatal("no golden pages")
	}
	return loaded
}

func hashOf(page string) string {
	sum := sha256.Sum256([]byte(page))
	return "sha256:" + hex.EncodeToString(sum[:])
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
			return fmt.Sprintf("after %q\nPHP has %q\nport has %q", part[max(0, n-120):n], page[where+n:min(len(page), where+n+300)], part[n:min(len(part), n+300)])
		}
		at += found + len(part)
	}
	return "every piece is there; a placeholder's pattern does not fit"
}
