// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

// restHost answers the routes' calls: the_title_attribute of post 105 and
// the filters a case sets.
type restHost struct {
	editorHost
	filtered map[string]V
}

func (h restHost) Apply(hook string, v V, args ...V) V {
	if f, ok := h.filtered[hook]; ok {
		return f
	}
	return h.editorHost.Apply(hook, v, args...)
}

func (h restHost) Call(name string, args ...V) V {
	switch name {
	case "the_title_attribute":
		return S("Title " + args[0].String())
	case "wp_kses_post":
		return S(strings.ReplaceAll(args[0].String(), "<script>", ""))
	}
	return h.editorHost.Call(name, args...)
}

func (h restHost) Post(id int64) (Post, bool) {
	return Post{ID: id, Type: "post", Status: "publish", Author: 1}, true
}

// sameReplacements is whether two answers of the tags route hold the same
// replacements, whatever the order of their keys.
func sameReplacements(a, b V) bool {
	if a.Len() != b.Len() {
		return false
	}
	for i, r := range a.Values() {
		w := b.Values()[i]
		for _, k := range []string{"original", "replacement", "fallback"} {
			if r.Get(k).String() != w.Get(k).String() {
				return false
			}
		}
	}
	return true
}

func newRest(filtered map[string]V) *Env {
	return NewEnv(NewArray(), false, restHost{editorHost{options: NewArray(), filters: NewArray()}, filtered})
}

func can(caps ...string) EditorSite {
	return EditorSite{Can: func(c string) bool {
		for _, have := range caps {
			if have == c {
				return true
			}
		}
		return false
	}}
}

// editorRest reads tests/golden/editor-rest.tsv: role and case to the
// answer PHP gave.
func editorRest(t *testing.T) map[string]V {
	t.Helper()
	f, err := os.Open("../tests/golden/editor-rest.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := map[string]V{}
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 1<<20), 16<<20)
	for s.Scan() {
		row := strings.Split(s.Text(), "\t")
		out[row[0]+" "+row[1]] = decode(t, row[3])
	}
	return out
}

// The settings route's answers of the golden, and what it stores.
func TestUpdateSettings(t *testing.T) {
	golden := editorRest(t)
	e := newRest(nil)
	for _, c := range []struct {
		name, sent, stored, store string
		write                     bool
	}{
		{"settings-same", `{"container_width":1100}`, ``, `{"container_width":1100}`, true},
		{"settings-save", `{"container_width":"1320","sync_responsive_previews":"","nope":1}`, ``,
			`{"container_width":1320,"sync_responsive_previews":false}`, true},
		{"settings-none", ``, ``, `[]`, false},
	} {
		sent, stored := V{}, V{}
		if c.sent != "" {
			sent = decode(t, c.sent)
		}
		if c.stored != "" {
			stored = decode(t, c.stored)
		}
		got, write, message := e.UpdateSettings(sent, stored)
		want := golden["admin "+c.name]
		if message != want.Get("response").String() || write != c.write || EncodeJSON(got) != c.store {
			t.Errorf("%s: %s %v %q, want %s", c.name, EncodeJSON(got), write, message, EncodeJSON(want))
		}
	}
	// Sent as stored: nothing to save, the stored option kept.
	stored := Map("container_width", 1100)
	if got, write, message := e.UpdateSettings(Map("container_width", 1100), stored); write || message != "No changes found." ||
		EncodeJSON(got) != `{"container_width":1100}` {
		t.Errorf("same: %s %v %q", EncodeJSON(got), write, message)
	}
	// A scalar sent is not empty: saved, with nothing changed.
	if _, write, message := e.UpdateSettings(S("x"), V{}); write || message != "Settings saved." {
		t.Errorf("scalar: %v %q", write, message)
	}
	// A stored option that is not an array is not merged.
	if got, write, _ := e.UpdateSettings(Map("disable_google_fonts", "1"), S("text")); write || got.String() != "text" {
		t.Errorf("stored text: %s %v", EncodeJSON(got), write)
	}
	// A key a filter adds is sanitized as text.
	f := newRest(map[string]V{"generateblocks_option_defaults": Map("label", "")})
	if got, _, _ := f.UpdateSettings(Map("label", " a "), V{}); got.Get("label").String() != " a " {
		t.Errorf("label: %s", EncodeJSON(got))
	}
	if got, _, _ := newRest(map[string]V{"generateblocks_option_defaults": S("")}).UpdateSettings(Map("label", "a"), V{}); got.Len() != 0 {
		t.Errorf("no defaults: %s", EncodeJSON(got))
	}
	if !Identical(F(1.5), F(1.5)) || Identical(I(1), S("1")) || !Identical(none, none) || !Identical(List("a"), List("a")) {
		t.Error("Identical")
	}
}

// The onboarding route's meta: the golden's for a user with none, and PHP's
// for the other stored values.
func TestOnboarded(t *testing.T) {
	if got := EncodeJSON(Onboarded(V{}, S("insert_inner_container"))); got != `{"insert_inner_container":true}` {
		t.Error(got)
	}
	if got := EncodeJSON(Onboarded(Map("a", true), B(true))); got != `{"a":true,"1":true}` {
		t.Error(got)
	}
	for key, want := range map[string]V{"": none, "0": B(false), "2": F(2.7), "k": S("k")} {
		if got := Onboarded(NewArray(), want); got.Len() != 1 || !got.Exists(key) {
			t.Errorf("%q: %s", key, EncodeJSON(got))
		}
	}
	if got := Onboarded(S("text"), S("k")); got.K != Null {
		t.Error(EncodeJSON(got))
	}
}

func TestAttachment(t *testing.T) {
	if got := AttachmentURL("/a/b-300x200.png"); got != "/a/b.png" {
		t.Error(got)
	}
	if got := AttachmentURL("/a/b-300x200.png.txt"); got != "/a/b-300x200.png.txt" {
		t.Error(got)
	}
	src := func(size string) []string {
		switch size {
		case "thumbnail":
			return []string{"/b-150x150.png", "150", "150"}
		case "large":
			return []string{"/b.png", "800", "600"}
		}
		return nil
	}
	got := EncodeJSON(AttachmentSizes("/b.png", []string{"thumbnail", "medium", "large"}, src))
	if got != `{"thumbnail":{"url":"/b-150x150.png","width":150,"height":150}}` {
		t.Error(got)
	}
}

// The tags route: PHP's answers of the golden for a user who may not author
// dynamic data, and for one who may, each tag given its post's ID.
func TestTagReplacements(t *testing.T) {
	golden := editorRest(t)
	e := newRest(nil)
	content := S("{{post_title}} {{post_date}} {{post_title|id:110}} {{author_meta key:display_name}} {{unknown_tag}} {{comments_count}}")
	got := e.TagReplacements(content, Map("postId", 105), can("edit_posts"), 2)
	if !sameReplacements(got, golden["editor tags"]) {
		t.Errorf("untrusted:\n got %s\nwant %s", EncodeJSON(got), EncodeJSON(golden["editor tags"]))
	}
	if got := e.TagReplacements(List("x"), V{}, can(), 0); EncodeJSON(got) != EncodeJSON(golden["admin tags-none"]) {
		t.Error(EncodeJSON(got))
	}
	trusted := e.TagReplacements(S("{{post_title}} {{post_title key:x}} {{post_title id:7}} {{author_meta key:display_name}}"),
		Map("postId", 105), can("manage_options"), 3)
	want := []string{"Title 105", "Title 105", "Title 7"}
	for i, w := range want {
		if r := trusted.Values()[i]; r.Get("replacement").String() != w || r.Get("fallback").String() != "Post Title" {
			t.Errorf("%d: %s", i, EncodeJSON(r))
		}
	}
	if n := trusted.Len(); n != 4 {
		t.Errorf("%d replacements", n)
	}
	// Markup in a replacement goes through wp_kses_post().
	if got := e.previewReplacement("<script>x"); got != "x" {
		t.Error(got)
	}
	if got := e.previewReplacement("plain"); got != "plain" {
		t.Error(got)
	}
}

// The query route's arguments: the latest posts for a user who may not use
// Query blocks, the posts cap, and the page.
func TestEditorQueryArgs(t *testing.T) {
	e := newRest(nil)
	fixed := e.EditorQueryArgs(Map("args", Map("post_type", "page", "posts_per_page", 3)), can("edit_posts"))
	if fixed.Get("post_type").String() != "post" || fixed.Get("posts_per_page").Int() != 50 || !Truthy(fixed.Get("no_found_rows")) {
		t.Errorf("fixed: %s", EncodeJSON(fixed))
	}
	admin := can("manage_options", "read_private_posts")
	capped := e.EditorQueryArgs(Map("args", Map("post_type", "page", "posts_per_page", 500, "paged", 2)), admin)
	if capped.Get("posts_per_page").Int() != 50 || capped.Get("paged").Int() != 2 || capped.Get("offset").Int() != 50 {
		t.Errorf("capped: %s", EncodeJSON(capped))
	}
	paged := e.EditorQueryArgs(Map("args", S("x"), "page", S("3")), admin)
	if paged.Get("paged").Int() != 3 || paged.Get("posts_per_page").Int() != 50 {
		t.Errorf("page: %s", EncodeJSON(paged))
	}
	low := e.EditorQueryArgs(Map("args", Map("paged", List("x"), "posts_per_page", -2)), admin)
	if low.Get("paged").Int() != 1 || low.Get("posts_per_page").Int() != 50 {
		t.Errorf("low: %s", EncodeJSON(low))
	}
	// PHP pages from 1 but leaves the paged it was sent.
	if zero := e.EditorQueryArgs(Map("args", Map("paged", 0, "posts_per_page", 5)), admin); zero.Get("offset").Int() != 0 ||
		zero.Get("posts_per_page").Int() != 5 {
		t.Errorf("zero: %s", EncodeJSON(zero))
	}
	// A capability the filter names decides; a filter that answers no array
	// leaves no arguments.
	named := newRest(map[string]V{"generateblocks_query_block_capability": S("edit_posts"),
		"generateblocks_rest_get_wp_query_args": S("bad")})
	if got := named.EditorQueryArgs(Map("args", Map("post_type", "page")), can("edit_posts")); got.Isset("post_type") {
		t.Errorf("named: %s", EncodeJSON(got))
	}
}

// The query route's answer: the fields PHP's posts keep, without content
// and excerpt where the user may not read them.
func TestQueryAnswer(t *testing.T) {
	p := Post{ID: 5, Type: "post", Status: "publish", Name: "n", Title: "T", Content: "C", Excerpt: "E", Author: 2}
	posts := []QueryPost{
		{Post: p, Date: "d", CommentCount: "0", CanRead: true},
		{Post: p, CanRead: false},
		{Post: p, CanRead: true, Protected: true},
		{Post: p, CanRead: true, Protected: true, CanEdit: true},
		{Post: p, CanRead: true, Protected: true},
	}
	got := QueryAnswer(&Found{Total: 9, MaxPages: 3}, posts, 0)
	list := got.Get("posts").Values()
	for i, shown := range []bool{true, false, false, true, false} {
		if list[i].Isset("post_content") != shown || list[i].Isset("post_excerpt") != shown {
			t.Errorf("%d: %s", i, EncodeJSON(list[i]))
		}
	}
	if got.Get("post_count").Int() != 5 || got.Get("found_posts").Int() != 9 || got.Get("max_num_pages").Int() != 3 ||
		list[0].Get("post_author").String() != "2" || list[0].Get("filter").String() != "raw" {
		t.Error(EncodeJSON(got))
	}
	if own := QueryAnswer(&Found{}, posts[2:3], 2).Get("posts").Values()[0]; !own.Isset("post_content") {
		t.Error("the author's own protected post")
	}
}
