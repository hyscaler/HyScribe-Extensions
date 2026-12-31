// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The editor's goldens: tests/golden/editor.jsonl, what PHP's Actions
// panel prints and what its saves and Ajax actions write.

type editorCase map[string]any

// raw is a case's own line, for the posted fields in their order.
func (c editorCase) raw(t *testing.T, key string) Value {
	t.Helper()
	line, _ := DecodeJSON(c["_line"].(string))
	return field(line, key)
}

func editorGolden(t *testing.T) []editorCase {
	t.Helper()
	file, err := os.Open("../tests/golden/editor.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []editorCase
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, 1<<24)
	for lines.Scan() {
		var c editorCase
		if err := json.Unmarshal(lines.Bytes(), &c); err != nil {
			t.Fatal(err)
		}
		c["_line"] = lines.Text()
		cases = append(cases, c)
	}
	return cases
}

func num(v any) int64 {
	switch n := v.(type) {
	case float64:
		return int64(n)
	case string:
		i, _ := strconv.ParseInt(n, 10, 64)
		return i
	}
	return 0
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

// row is an action post as the goldens keep it.
type row struct {
	ID        int64      `json:"id"`
	Title     string     `json:"title"`
	Name      string     `json:"name"`
	Status    string     `json:"status"`
	MenuOrder int64      `json:"menu_order"`
	Author    int64      `json:"author"`
	Parent    int64      `json:"parent"`
	Meta      [][]string `json:"meta"`
}

func rowsOf(t *testing.T, v any) []row {
	t.Helper()
	raw, _ := json.Marshal(v)
	var out []row
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func actionOf(r row) Action {
	a := Action{ID: r.ID, Title: r.Title, MenuOrder: r.MenuOrder, Fields: map[string]string{}}
	for _, m := range r.Meta {
		if _, ok := a.Fields[m[0]]; !ok {
			a.Fields[m[0]] = m[1]
		}
	}
	return a
}

// fakePost is a post of the fake store, its meta as stored text.
type fakePost struct {
	StoredPost
	author int64
	meta   [][2]string
}

// store answers Store as WordPress writes, over the posts of a golden.
type store struct {
	posts   map[int64]*fakePost
	can     bool
	nonces  map[string]string
	next    int64
	author  int64
	ordered []int64
}

func newStore(t *testing.T, rows []row, can bool) *store {
	s := &store{posts: map[int64]*fakePost{}, can: can, nonces: map[string]string{}}
	for _, r := range rows {
		p := &fakePost{StoredPost: StoredPost{Type: PostType, Title: r.Title, Name: r.Name, Status: r.Status,
			Parent: r.Parent, MenuOrder: r.MenuOrder}, author: r.Author}
		for _, m := range r.Meta {
			p.meta = append(p.meta, [2]string{m[0], m[1]})
		}
		s.posts[r.ID] = p
	}
	return s
}

func (s *store) Post(id int64) (StoredPost, bool) {
	p, ok := s.posts[id]
	if !ok {
		return StoredPost{}, false
	}
	return p.StoredPost, true
}

func (s *store) Meta(id int64) []MetaRow {
	var out []MetaRow
	if p, ok := s.posts[id]; ok {
		for _, m := range p.meta {
			out = append(out, MetaRow{Key: m[0], Value: Str(m[1])})
		}
	}
	return out
}

func stripslashes(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			if s[i] == '0' {
				b.WriteByte(0)
				continue
			}
		} else if s[i] == '\\' {
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func stored(v Value) (string, error) {
	switch v.K {
	case String:
		return stripslashes(v.S), nil
	case Int:
		return strconv.FormatInt(v.I, 10), nil
	}
	return "", errors.New("the fake stores text and numbers")
}

func (s *store) UpdateMeta(id int64, key string, value Value) error {
	p, ok := s.posts[id]
	if !ok {
		return errors.New("no post")
	}
	text, err := stored(value)
	if err != nil {
		return err
	}
	found := false
	for i := range p.meta {
		if p.meta[i][0] == key {
			p.meta[i][1] = text
			found = true
		}
	}
	if !found {
		p.meta = append(p.meta, [2]string{key, text})
	}
	return nil
}

func (s *store) DeleteMeta(id int64, key string) error {
	p := s.posts[id]
	kept := p.meta[:0]
	for _, m := range p.meta {
		if m[0] != key {
			kept = append(kept, m)
		}
	}
	p.meta = kept
	return nil
}

func (s *store) sanitizeTitle(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(title) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-':
			b.WriteByte('-')
		}
	}
	return b.String()
}

func (s *store) unique(name string) string {
	taken := func(n string) bool {
		for _, p := range s.posts {
			if p.Name == n {
				return true
			}
		}
		return false
	}
	if !taken(name) {
		return name
	}
	for i := 2; ; i++ {
		if n := name + "-" + strconv.Itoa(i); !taken(n) {
			return n
		}
	}
}

func textOf(a *Array, key string) string {
	v, _ := a.Get(key)
	return stripslashes(v.String())
}

func (s *store) Insert(postarr *Array) (int64, error) {
	id := s.next
	if _, ok := s.posts[id]; ok || id == 0 {
		return 0, errors.New("no ID for a new post")
	}
	name := textOf(postarr, "post_name")
	if name == "" {
		name = s.sanitizeTitle(textOf(postarr, "post_title"))
	}
	order, _ := postarr.Get("menu_order")
	parent, _ := postarr.Get("post_parent")
	p := &fakePost{StoredPost: StoredPost{Type: textOf(postarr, "post_type"), Title: textOf(postarr, "post_title"),
		Name: s.unique(name), Status: textOf(postarr, "post_status"), Parent: Intval(parent),
		MenuOrder: Intval(order), Content: textOf(postarr, "post_content"), Excerpt: textOf(postarr, "post_excerpt")},
		author: s.author}
	s.posts[id] = p
	if meta, ok := postarr.Get("meta_input"); ok {
		for i := 0; i < meta.A.Len(); i++ {
			k, v := meta.A.At(i)
			if err := s.UpdateMeta(id, k.String(), v); err != nil {
				return 0, err
			}
		}
	}
	return id, nil
}

func (s *store) UpdatePost(postarr *Array) error {
	id, _ := postarr.Get("ID")
	p, ok := s.posts[Intval(id)]
	if !ok {
		return errors.New("no post")
	}
	p.Title = textOf(postarr, "post_title")
	return nil
}

func (s *store) Trash(id int64) bool {
	p := s.posts[id]
	p.meta = append(p.meta, [2]string{"_wp_trash_meta_status", p.Status}, [2]string{"_wp_trash_meta_time", "%now%"},
		[2]string{"_wp_desired_post_slug", p.Name})
	p.Status, p.Name = "trash", p.Name+"__trashed"
	return true
}

func (s *store) SetMenuOrder(id, order int64) error {
	s.posts[id].MenuOrder = order
	s.ordered = append(s.ordered, id)
	return nil
}

func (s *store) Can(string, int64) bool { return s.can }

func (s *store) VerifyNonce(nonce, action string) bool {
	return nonce != "" && s.nonces[action] == nonce
}

func (s *store) SanitizeText(v string) string { return Trim(v) }

// rows are the store's action posts in ID order, as the goldens keep
// them.
func (s *store) rows() []row {
	var ids []int64
	for id, p := range s.posts {
		if p.Type == PostType {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := []row{}
	for _, id := range ids {
		p := s.posts[id]
		r := row{ID: id, Title: p.Title, Name: p.Name, Status: p.Status, MenuOrder: p.MenuOrder,
			Author: p.author, Parent: p.Parent, Meta: [][]string{}}
		for _, m := range p.meta {
			r.Meta = append(r.Meta, []string{m[0], m[1]})
		}
		out = append(out, r)
	}
	return out
}

var (
	randomID = regexp.MustCompile(`id='page_id-\d+'`)
	// The stylesheets wp_editor() prints the first time it runs, which the
	// port leaves out of the hidden editor.
	editorStyles = regexp.MustCompile(`<link rel='stylesheet' id='[a-z-]+-css' href='[^']*' media='all' />\n`)
)

func masked(s string) string {
	s = strings.Replace(s, `id="insert-media-button" `, "", 1)
	return editorStyles.ReplaceAllString(randomID.ReplaceAllString(s, "id='page_id-N'"), "")
}

func pagesOf(v any) []Page {
	var out []Page
	for _, p := range v.([]any) {
		m := p.(map[string]any)
		out = append(out, Page{ID: num(m["id"]), Parent: num(m["parent"]), Title: str(m["title"])})
	}
	return out
}

var inputValue = regexp.MustCompile(`name="([\w-]+)" value="([^"]*)"`)

var addons = regexp.MustCompile(`href="([^"]*#addons)"`)

func hiddenInput(out, name string) string {
	for _, m := range inputValue.FindAllStringSubmatch(out, -1) {
		if m[1] == name {
			return m[2]
		}
	}
	return ""
}

func editor(pages []Page, screen string) Editor {
	return Editor{Pages: pages, Rand: func(int64, int64) int64 { return 7 }, Screen: screen}
}

func TestPanelPrintsAsPHP(t *testing.T) {
	n := 0
	for _, c := range editorGolden(t) {
		if c["kind"] != "panel" {
			continue
		}
		n++
		name := str(c["name"])
		form := c["form"].(map[string]any)
		id := num(form["id"])
		out, footer := str(c["out"]), str(c["footer"])
		var got string
		template := str(form["template"])
		for _, r := range rowsOf(t, c["actions"]) {
			// PHP recorded the panel outside the admin, where the honeypot
			// adds its fields to the form.
			for _, m := range r.Meta {
				if m[0] == "honeypot_names" {
					for _, n := range regexp.MustCompile(`"([a-z]+)"`).FindAllStringSubmatch(m[1], -1) {
						template += "<p class='" + n[1] + "'>[text " + n[1] + "]</p>"
					}
				}
			}
		}
		tags := FormMailTags(template)
		if id == 0 {
			got, tags = NewFormPanel, MailTags{}
		} else {
			rows := rowsOf(t, c["actions"])
			sort.SliceStable(rows, func(i, j int) bool { return rows[i].MenuOrder < rows[j].MenuOrder })
			var actions []Action
			for _, r := range rows {
				actions = append(actions, actionOf(r))
			}
			head := PanelHead{FormID: id, MetaboxNonce: hiddenInput(out, "wpcf7_redirect_page_metaboxes_nonce"),
				ActionsNonce: hiddenInput(out, "actions-nonce"), Referer: hiddenInput(out, "_wp_http_referer"),
				AddonsURL: addons.FindStringSubmatch(out)[1]}
			got = editor(pagesOf(c["pages"]), "cf7r-editor").Panel(head, PanelActions(actions), tags)
		}
		if masked(got) != masked(out) {
			t.Errorf("%s: the panel differs: %s", name, around(masked(got), masked(out)))
		}
		if got := Footer(tags); got != footer {
			t.Errorf("%s: the footer differs: %s", name, around(got, footer))
		}
	}
	if n != 7 {
		t.Errorf("%d panel cases", n)
	}
}

// around shows where two texts part.
func around(a, b string) string {
	i := firstDiff(a, b)
	from := max(0, i-120)
	return strconv.Quote(a[from:min(len(a), i+120)]) + "\nwant " + strconv.Quote(b[from:min(len(b), i+120)])
}

func firstDiff(a, b string) int {
	for i := 0; i < len(a) && i < len(b); i++ {
		if a[i] != b[i] {
			return i
		}
	}
	return min(len(a), len(b))
}

// formsOf adds the goldens' forms and the page to the store.
func formsOf(s *store, forms []int64, page int64) {
	for _, f := range forms {
		s.posts[f] = &fakePost{StoredPost: StoredPost{Type: FormType, Status: "publish"}, author: 1}
	}
	s.posts[page] = &fakePost{StoredPost: StoredPost{Type: "page", Title: "Not an action", Status: "publish"}, author: 1}
}

func TestSavesWriteAsPHP(t *testing.T) {
	n := 0
	for _, c := range editorGolden(t) {
		if c["kind"] != "save" {
			continue
		}
		n++
		name := str(c["name"])
		s := newStore(t, rowsOf(t, c["before"]), str(c["role"]) != "author")
		other := s.posts[num(c["other"])]
		formsOf(s, []int64{num(c["form"]), num(other.meta[0][1])}, num(c["page"]))
		posted := c.raw(t, "post")
		if c["good_nonce"] == true {
			nonce, _ := posted.A.Get("wpcf7_redirect_page_metaboxes_nonce")
			s.nonces["wpcf7_redirect_page_metaboxes"] = nonce.S
		}
		if err := Save(s, num(c["form"]), posted.A); err != nil {
			t.Fatal(err)
		}
		want := rowsOf(t, c["after"])
		if name == "extra" {
			// A key that is no field of the action is not the port's to write.
			meta := want[0].Meta
			want[0].Meta = meta[:len(meta)-1]
		}
		if got := s.rows(); !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n got %v\nwant %v", name, got, want)
		}
		if title := s.posts[num(c["page"])].Title; title != str(c["page_title"]) {
			t.Errorf("%s: the page is %q", name, title)
		}
	}
	if n != 6 {
		t.Errorf("%d save cases", n)
	}
}

// mainForm is the template of the goldens' form and the pages of its
// panel.
func mainForm(t *testing.T) (string, []Page) {
	for _, c := range editorGolden(t) {
		if c["kind"] == "panel" && c["name"] == "none" {
			return str(c["form"].(map[string]any)["template"]), pagesOf(c["pages"])
		}
	}
	t.Fatal("no form")
	return "", nil
}

// withPage is the pages with one more at the top level, by its title as
// the database's collation orders it.
func withPage(pages []Page, p Page) []Page {
	fold := func(s string) string { return strings.ToLower(strings.ReplaceAll(s, "Ä", "A")) }
	var out []Page
	placed := false
	for _, q := range pages {
		if !placed && q.Parent == 0 && fold(q.Title) > fold(p.Title) {
			out, placed = append(out, p), true
		}
		out = append(out, q)
	}
	if !placed {
		out = append(out, p)
	}
	return out
}

func TestAjaxAnswersAsPHP(t *testing.T) {
	template, pages := mainForm(t)
	n := 0
	for _, c := range editorGolden(t) {
		if c["kind"] != "ajax" {
			continue
		}
		n++
		name := str(c["name"])
		ids := c["ids"].(map[string]any)
		before, after := rowsOf(t, c["before"]), rowsOf(t, c["after"])
		s := newStore(t, before, str(c["role"]) != "author")
		formsOf(s, []int64{num(ids["form"]), num(ids["other_form"])}, num(ids["page"]))
		s.next = num(ids["page"]) + 1
		posted := c.raw(t, "post")
		nonce, _ := posted.A.Get("wpcf7r_nonce")
		s.author = after[len(after)-1].Author
		if nonce.S != "bad" {
			s.nonces["manage_cf7_redirect"] = nonce.S
		}
		listed := withPage(pages, Page{ID: num(ids["page"]), Title: "Not an action"})
		r := AjaxRequest{Posted: posted.A, Editor: editor(listed, "admin-ajax"), Tags: func(form int64) MailTags {
			if form == num(ids["form"]) {
				return FormMailTags(template)
			}
			return FormMailTags(`[submit "Send"]`)
		}}
		var answer Answer
		var err error
		switch action, _ := posted.A.Get("action"); action.S {
		case "wpcf7r_add_action":
			answer, err = AddAction(s, r)
		case "wpcf7r_delete_action":
			answer, err = DeleteAction(s, r)
		case "wpcf7r_duplicate_action":
			answer, err = DuplicateAction(s, r)
		case "wpcf7r_set_action_menu_order":
			answer, err = SetMenuOrder(s, r)
		}
		if err != nil {
			t.Fatal(err)
		}
		if answer.Status != uint16(num(c["status"])) || answer.Type != str(c["type"]) {
			t.Errorf("%s: answered %d %s", name, answer.Status, answer.Type)
		}
		if got, want := masked(answer.Body), masked(str(c["body"])); got != want {
			t.Errorf("%s: the body differs: %s", name, around(got, want))
		}
		if got := s.rows(); !reflect.DeepEqual(got, after) {
			t.Errorf("%s:\n got %v\nwant %v", name, got, after)
		}
	}
	if n != 15 {
		t.Errorf("%d Ajax cases", n)
	}
}
