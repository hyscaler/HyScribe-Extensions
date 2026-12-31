// SPDX-License-Identifier: AGPL-3.0-or-later

// Package pc implements Post Duplicator 3.0.20's duplication logic, its
// settings, its REST route handlers and its row actions as pure code over
// the WordPress calls the host must offer (the Wp interface). Nothing in
// this package imports the SDK or the generated bindings, so native go test
// runs every test.
package pc

// Wp is every WordPress call the plugin makes. Each method is named for
// its PHP function. A host that implements this interface serves the
// plugin's features; the SDK's calls wire them when available.
type Wp interface {
	// GetPost is get_post( $id ): nil for no post.
	GetPost(id int64) *Post
	// InsertPost is wp_insert_post( $postarr ): the new post's ID, or an
	// error message.
	InsertPost(post *NewPost) (int64, error)
	// GetPostMeta is get_post_meta( $id, $key, true ): a single meta value.
	GetPostMeta(id int64, key string) string
	// GetPostCustomKeys is get_post_custom_keys( $id ).
	GetPostCustomKeys(id int64) []string
	// GetPostMetaAll is get_post_meta( $id, $key, false ): all values.
	GetPostMetaAll(id int64, key string) []string
	// AddPostMeta is add_post_meta( $id, $key, $value ).
	AddPostMeta(id int64, key, value string) error
	// DeletePostMeta is delete_post_meta( $id, $key ).
	DeletePostMeta(id int64, key string)
	// GetObjectTaxonomies is get_object_taxonomies( $post_type ).
	GetObjectTaxonomies(postType string) []string
	// WpGetObjectTerms is wp_get_object_terms( $id, $taxonomy ).
	WpGetObjectTerms(id int64, taxonomy string) []Term
	// WpSetObjectTerms is wp_set_object_terms( $id, $term_ids, $taxonomy ).
	WpSetObjectTerms(id int64, termIDs []int64, taxonomy string) error
	// SetPostThumbnail is set_post_thumbnail( $id, $thumbnail_id ).
	SetPostThumbnail(id int64, thumbnailID int64)
	// GetPostThumbnailID is get_post_thumbnail_id( $id ).
	GetPostThumbnailID(id int64) int64

	// CurrentUserID is get_current_user_id().
	CurrentUserID() int64
	// Can is current_user_can( $cap, ...args ).
	Can(cap string, args ...int64) bool
	// GetPostTypeObject is get_post_type_object( $type ).
	GetPostTypeObject(postType string) *PostTypeInfo

	// SanitizeTitle is sanitize_title( $title ).
	SanitizeTitle(title string) string
	// WpKsesPost is wp_kses_post( $html ). Returns an error when the host
	// call fails so the caller does not proceed with unfiltered HTML.
	WpKsesPost(html string) (string, error)
	// CurrentTime is current_time( 'mysql' ).
	CurrentTime() string
	// CreateNonce is wp_create_nonce( $action ).
	CreateNonce(action string) string
}

// Post is the source post's fields, as WP_Post holds them.
type Post struct {
	ID            int64
	Author        int64
	Content       string
	Title         string
	Excerpt       string
	Status        string
	CommentStatus string
	PingStatus    string
	Password      string
	Name          string // post_name (slug)
	Parent        int64
	MenuOrder     int64
	PostType      string
	MimeType      string
	PostDate      string
}

// NewPost is what wp_insert_post() receives.
type NewPost struct {
	Author        int64
	Content       string
	Title         string
	Excerpt       string
	Status        string
	CommentStatus string
	PingStatus    string
	Password      string
	Name          string // slug
	Parent        int64
	MenuOrder     int64
	PostType      string
	MimeType      string
	PostDate      string
}

// Term is a taxonomy term.
type Term struct {
	ID       int64
	Name     string
	Slug     string
	Taxonomy string
}

// PostTypeInfo is what get_post_type_object() returns.
type PostTypeInfo struct {
	Name         string
	ShowUI       bool
	Hierarchical bool
	// Capabilities.
	CreatePosts  string
	PublishPosts string
	EditPosts    string
}

// DuplicateRequest holds the parameters for a single duplication from the
// REST API's POST body.
type DuplicateRequest struct {
	OriginalID      int64
	Title           string // full title override, or ""
	Slug            string // full slug override, or ""
	Status          string // draft, publish, pending, private, future, same
	PostType        string // target type, or "same"
	AuthorID        int64  // 0 for default from settings
	PostDate        string // "" for default from settings
	ParentID        int64  // -1 for same as original
	FeaturedImageID int64  // -1 for same, 0 for remove
	TaxonomyData    map[string][]int64
	MetaKeys        []string // keys to copy, nil for all
}
