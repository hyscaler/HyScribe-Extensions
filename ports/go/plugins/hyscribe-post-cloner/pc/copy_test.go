// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

import (
	"errors"
	"testing"
)

// fakeWp is a test double for the Wp interface.
type fakeWp struct {
	posts       map[int64]*Post
	nextID      int64
	userID      int64
	caps        map[string]bool
	taxonomies  map[string][]string
	terms       map[string][]Term
	meta        map[int64]map[string][]string
	thumbnails  map[int64]int64
	inserted    []*NewPost
	setTerms    map[int64]map[string][]int64
	addedMeta   map[int64]map[string][]string
	typeObjects map[string]*PostTypeInfo
}

func newFakeWp() *fakeWp {
	return &fakeWp{
		posts:  map[int64]*Post{},
		nextID: 100,
		userID: 1,
		caps: map[string]bool{
			"duplicate_posts":        true,
			"duplicate_others_posts": true,
			"edit_others_posts":      true,
			"unfiltered_html":        true,
			"publish_posts":          true,
			"edit_posts":             true,
		},
		taxonomies: map[string][]string{
			"post": {"category", "post_tag"},
			"page": {},
		},
		terms:      map[string][]Term{},
		meta:       map[int64]map[string][]string{},
		thumbnails: map[int64]int64{},
		setTerms:   map[int64]map[string][]int64{},
		addedMeta:  map[int64]map[string][]string{},
		typeObjects: map[string]*PostTypeInfo{
			"post": {Name: "Post", ShowUI: true, CreatePosts: "edit_posts", PublishPosts: "publish_posts", EditPosts: "edit_posts"},
			"page": {Name: "Page", ShowUI: true, CreatePosts: "edit_pages", PublishPosts: "publish_pages", EditPosts: "edit_pages"},
		},
	}
}

func (f *fakeWp) GetPost(id int64) *Post { return f.posts[id] }
func (f *fakeWp) InsertPost(p *NewPost) (int64, error) {
	f.inserted = append(f.inserted, p)
	id := f.nextID
	f.nextID++
	return id, nil
}
func (f *fakeWp) GetPostMeta(id int64, key string) string {
	if m, ok := f.meta[id]; ok {
		if vals, ok := m[key]; ok && len(vals) > 0 {
			return vals[0]
		}
	}
	return ""
}
func (f *fakeWp) GetPostCustomKeys(id int64) []string {
	m, ok := f.meta[id]
	if !ok {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
func (f *fakeWp) GetPostMetaAll(id int64, key string) []string {
	if m, ok := f.meta[id]; ok {
		return m[key]
	}
	return nil
}
func (f *fakeWp) AddPostMeta(id int64, key, value string) error {
	if f.addedMeta[id] == nil {
		f.addedMeta[id] = map[string][]string{}
	}
	f.addedMeta[id][key] = append(f.addedMeta[id][key], value)
	return nil
}
func (f *fakeWp) DeletePostMeta(int64, string)           {}
func (f *fakeWp) GetObjectTaxonomies(pt string) []string { return f.taxonomies[pt] }
func (f *fakeWp) WpGetObjectTerms(id int64, tax string) []Term {
	key := tax
	return f.terms[key]
}
func (f *fakeWp) WpSetObjectTerms(id int64, termIDs []int64, tax string) error {
	if f.setTerms[id] == nil {
		f.setTerms[id] = map[string][]int64{}
	}
	f.setTerms[id][tax] = termIDs
	return nil
}
func (f *fakeWp) SetPostThumbnail(id, thumbID int64)        { f.thumbnails[id] = thumbID }
func (f *fakeWp) GetPostThumbnailID(id int64) int64         { return f.thumbnails[id] }
func (f *fakeWp) CurrentUserID() int64                      { return f.userID }
func (f *fakeWp) Can(cap string, _ ...int64) bool           { return f.caps[cap] }
func (f *fakeWp) GetPostTypeObject(pt string) *PostTypeInfo { return f.typeObjects[pt] }
func (f *fakeWp) SanitizeTitle(t string) string             { return t }
func (f *fakeWp) WpKsesPost(h string) (string, error)       { return h, nil }
func (f *fakeWp) CurrentTime() string                       { return "2026-12-23 10:00:00" }
func (f *fakeWp) CreateNonce(action string) string          { return "test_nonce_" + action }

func TestDuplicateBasic(t *testing.T) {
	wp := newFakeWp()
	wp.posts[1] = &Post{
		ID: 1, Author: 1, Title: "Hello World", Name: "hello-world",
		Content: "Content here", Status: "publish", PostType: "post",
		CommentStatus: "open", PingStatus: "open",
	}
	settings := DefaultSettings()
	req := &DuplicateRequest{
		OriginalID:      1,
		FeaturedImageID: -1,
	}

	result := Duplicate(wp, &settings, req)
	if result.Error != "" {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if result.NewID != 100 {
		t.Fatalf("newID = %d, want 100", result.NewID)
	}
	if len(wp.inserted) != 1 {
		t.Fatalf("inserted %d posts, want 1", len(wp.inserted))
	}
	p := wp.inserted[0]
	if p.Title != "Hello World Copy" {
		t.Errorf("title = %q, want %q", p.Title, "Hello World Copy")
	}
	if p.Name != "hello-world-copy" {
		t.Errorf("slug = %q, want %q", p.Name, "hello-world-copy")
	}
	if p.Status != "draft" {
		t.Errorf("status = %q, want draft", p.Status)
	}
	if p.PostType != "post" {
		t.Errorf("type = %q, want post", p.PostType)
	}
}

func TestDuplicateWithOverrides(t *testing.T) {
	wp := newFakeWp()
	wp.posts[1] = &Post{
		ID: 1, Author: 1, Title: "Original", Name: "original",
		Content: "Content", Status: "publish", PostType: "post",
	}
	settings := DefaultSettings()
	req := &DuplicateRequest{
		OriginalID:      1,
		Title:           "Custom Title",
		Slug:            "custom-slug",
		Status:          "publish",
		FeaturedImageID: -1,
	}

	result := Duplicate(wp, &settings, req)
	if result.Error != "" {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	p := wp.inserted[0]
	if p.Title != "Custom Title" {
		t.Errorf("title = %q, want Custom Title", p.Title)
	}
	if p.Name != "custom-slug" {
		t.Errorf("slug = %q, want custom-slug", p.Name)
	}
	if p.Status != "publish" {
		t.Errorf("status = %q, want publish", p.Status)
	}
}

func TestDuplicateNoPermission(t *testing.T) {
	wp := newFakeWp()
	wp.caps["duplicate_posts"] = false
	wp.posts[1] = &Post{
		ID: 1, Author: 1, Title: "Test", PostType: "post",
	}
	settings := DefaultSettings()
	req := &DuplicateRequest{OriginalID: 1}
	result := Duplicate(wp, &settings, req)
	if result.Error == "" {
		t.Fatal("expected error for no permission")
	}
}

func TestDuplicateOthersDraftDisabled(t *testing.T) {
	wp := newFakeWp()
	wp.userID = 2
	wp.posts[1] = &Post{
		ID: 1, Author: 1, Title: "Draft Post", Status: "draft", PostType: "post",
	}
	settings := DefaultSettings()
	settings.DuplicateOtherDraft = "disabled"
	req := &DuplicateRequest{OriginalID: 1}
	result := Duplicate(wp, &settings, req)
	if result.Error == "" {
		t.Fatal("expected error when duplicating other's draft is disabled")
	}
}

func TestDuplicatePostNotFound(t *testing.T) {
	wp := newFakeWp()
	settings := DefaultSettings()
	req := &DuplicateRequest{OriginalID: 999}
	result := Duplicate(wp, &settings, req)
	if result.Error == "" {
		t.Fatal("expected error for missing post")
	}
}

func TestDuplicateEnforcesPublishCap(t *testing.T) {
	wp := newFakeWp()
	wp.caps["publish_posts"] = false
	wp.posts[1] = &Post{
		ID: 1, Author: 1, Title: "Test", PostType: "post", Status: "publish",
	}
	settings := DefaultSettings()
	settings.Status = "publish"
	req := &DuplicateRequest{OriginalID: 1, FeaturedImageID: -1}
	result := Duplicate(wp, &settings, req)
	if result.Error != "" {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if wp.inserted[0].Status != "pending" {
		t.Errorf("status = %q, want pending (forced by missing publish cap)", wp.inserted[0].Status)
	}
}

func TestDuplicateCopiesMeta(t *testing.T) {
	wp := newFakeWp()
	wp.posts[1] = &Post{
		ID: 1, Author: 1, Title: "Test", PostType: "post",
	}
	wp.meta[1] = map[string][]string{
		"custom_field": {"value1"},
		"_edit_lock":   {"12345"},
	}
	settings := DefaultSettings()
	req := &DuplicateRequest{OriginalID: 1, FeaturedImageID: -1}
	result := Duplicate(wp, &settings, req)
	if result.Error != "" {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	newID := result.NewID
	if _, ok := wp.addedMeta[newID]["custom_field"]; !ok {
		t.Error("custom_field was not copied")
	}
	if _, ok := wp.addedMeta[newID]["_edit_lock"]; ok {
		t.Error("_edit_lock should have been excluded")
	}
}

func TestDuplicateSkipsSerializedObjects(t *testing.T) {
	wp := newFakeWp()
	wp.posts[1] = &Post{
		ID: 1, Author: 1, Title: "Test", PostType: "post",
	}
	wp.meta[1] = map[string][]string{
		"safe_meta":   {"normal value"},
		"unsafe_meta": {`O:8:"stdClass":0:{}`},
	}
	settings := DefaultSettings()
	req := &DuplicateRequest{OriginalID: 1, FeaturedImageID: -1}
	result := Duplicate(wp, &settings, req)
	if result.Error != "" {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	newID := result.NewID
	if _, ok := wp.addedMeta[newID]["safe_meta"]; !ok {
		t.Error("safe_meta should have been copied")
	}
	if _, ok := wp.addedMeta[newID]["unsafe_meta"]; ok {
		t.Error("unsafe_meta (serialized object) should have been skipped")
	}
}

func TestIsSerializedObject(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{`O:8:"stdClass":0:{}`, true},
		{`C:16:"SplObjectStorage":0:{}`, true},
		{`a:2:{i:0;s:3:"foo";}`, false},
		{`s:5:"hello"`, false},
		{`normal string`, false},
		{``, false},
	}
	for _, tt := range tests {
		if got := isSerializedObject(tt.input); got != tt.want {
			t.Errorf("isSerializedObject(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestDuplicateTimestampCopiesSourceDate(t *testing.T) {
	wp := newFakeWp()
	wp.posts[1] = &Post{
		ID: 1, Author: 1, Title: "Dated Post", Name: "dated",
		Content: "Content", Status: "publish", PostType: "post",
		PostDate: "2025-06-15 14:30:00",
	}
	settings := DefaultSettings()
	settings.Timestamp = "duplicate"
	req := &DuplicateRequest{OriginalID: 1, FeaturedImageID: -1}
	result := Duplicate(wp, &settings, req)
	if result.Error != "" {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if wp.inserted[0].PostDate != "2025-06-15 14:30:00" {
		t.Errorf("PostDate = %q, want source date", wp.inserted[0].PostDate)
	}
}

func TestDuplicateInsertError(t *testing.T) {
	wp := newFakeWp()
	wp.posts[1] = &Post{
		ID: 1, Author: 1, Title: "Test", PostType: "post",
	}
	// Override InsertPost to return an error.
	failWp := &failingInsertWp{fakeWp: wp}
	settings := DefaultSettings()
	req := &DuplicateRequest{OriginalID: 1}
	result := Duplicate(failWp, &settings, req)
	if result.Error == "" {
		t.Fatal("expected error from InsertPost failure")
	}
}

type failingInsertWp struct {
	*fakeWp
}

func (f *failingInsertWp) InsertPost(*NewPost) (int64, error) {
	return 0, errors.New("database error")
}

func TestRowActionShown(t *testing.T) {
	wp := newFakeWp()
	settings := DefaultSettings()
	post := &Post{
		ID: 1, Author: 1, Title: "Test", PostType: "post", Status: "publish",
	}
	link := RowAction(wp, &settings, post)
	if link == "" {
		t.Fatal("expected a row action link")
	}
	if !contains(link, "admin-post.php") {
		t.Errorf("link does not contain admin-post.php: %s", link)
	}
	if !contains(link, "mtphr_quick_duplicate") {
		t.Errorf("link does not contain mtphr_quick_duplicate: %s", link)
	}
	if !contains(link, "Duplicate") {
		t.Errorf("link does not contain 'Duplicate': %s", link)
	}
}

func TestRowActionHiddenNoCap(t *testing.T) {
	wp := newFakeWp()
	wp.caps["duplicate_posts"] = false
	settings := DefaultSettings()
	post := &Post{
		ID: 1, Author: 1, Title: "Test", PostType: "post", Status: "publish",
	}
	link := RowAction(wp, &settings, post)
	if link != "" {
		t.Fatalf("expected empty link, got: %s", link)
	}
}

func TestDuplicateCopiesTaxonomies(t *testing.T) {
	wp := newFakeWp()
	wp.posts[1] = &Post{
		ID: 1, Author: 1, Title: "Test", PostType: "post",
	}
	wp.terms["category"] = []Term{
		{ID: 10, Name: "Cat A", Slug: "cat-a", Taxonomy: "category"},
		{ID: 20, Name: "Cat B", Slug: "cat-b", Taxonomy: "category"},
	}
	settings := DefaultSettings()
	req := &DuplicateRequest{OriginalID: 1, FeaturedImageID: -1}
	result := Duplicate(wp, &settings, req)
	if result.Error != "" {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	newID := result.NewID
	termIDs, ok := wp.setTerms[newID]["category"]
	if !ok {
		t.Fatal("category terms were not set on the new post")
	}
	if len(termIDs) != 2 {
		t.Errorf("expected 2 category terms, got %d", len(termIDs))
	}
}

func TestDuplicateCopiesThumbnail(t *testing.T) {
	wp := newFakeWp()
	wp.posts[1] = &Post{
		ID: 1, Author: 1, Title: "Test", PostType: "post",
	}
	wp.thumbnails[1] = 42
	settings := DefaultSettings()
	req := &DuplicateRequest{OriginalID: 1, FeaturedImageID: -1}
	result := Duplicate(wp, &settings, req)
	if result.Error != "" {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	newID := result.NewID
	if wp.thumbnails[newID] != 42 {
		t.Errorf("thumbnail = %d, want 42", wp.thumbnails[newID])
	}
}

func TestDuplicateOriginalAuthor(t *testing.T) {
	wp := newFakeWp()
	wp.userID = 2
	wp.posts[1] = &Post{
		ID: 1, Author: 5, Title: "Test", PostType: "post", Status: "publish",
	}
	settings := DefaultSettings()
	settings.PostAuthor = "original_user"
	req := &DuplicateRequest{OriginalID: 1, FeaturedImageID: -1}
	result := Duplicate(wp, &settings, req)
	if result.Error != "" {
		t.Fatalf("unexpected error: %s", result.Error)
	}
	if wp.inserted[0].Author != 5 {
		t.Errorf("author = %d, want 5 (original)", wp.inserted[0].Author)
	}
}

func TestUserCanDuplicateOthersFuture(t *testing.T) {
	wp := newFakeWp()
	wp.userID = 2
	post := &Post{ID: 1, Author: 1, Status: "future", PostType: "post"}
	settings := DefaultSettings()
	settings.DuplicateOtherFuture = "disabled"
	if UserCanDuplicate(wp, post, &settings) {
		t.Error("expected duplication to be denied for other's future post")
	}
	settings.DuplicateOtherFuture = "enabled"
	if !UserCanDuplicate(wp, post, &settings) {
		t.Error("expected duplication to be allowed for other's future post when enabled")
	}
}

func contains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
