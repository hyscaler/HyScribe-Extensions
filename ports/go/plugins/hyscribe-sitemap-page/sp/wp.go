// SPDX-License-Identifier: AGPL-3.0-or-later

package sp

// Wp abstracts the WordPress host calls the sitemap generation needs. This
// lets native go test run the logic with a fakeWp.
type Wp interface {
	// ListPages returns HTML from wp_list_pages(). exclude is a comma-separated
	// list of page IDs to exclude. sort overrides sort_column if non-empty.
	ListPages(exclude, sort string, privateOnly bool) string

	// GetCategories returns all categories, optionally sorted by orderby.
	GetCategories(orderby string) []Category

	// GetPostsByCategory returns published posts in a category.
	GetPostsByCategory(catID int, exclude, sort, order string) []Post

	// GetPermalink returns a post's permalink.
	GetPermalink(postID int) string

	// GetTitle returns a post's title.
	GetTitle(postID int) string

	// GetTime returns formatted date/time of a post.
	GetTime(format string, postID int) string

	// GetPostCategory returns the first category name of a post.
	GetPostCategory(postID int) string

	// GetCategoryLink returns the URL of a category.
	GetCategoryLink(catID int) string

	// GetArchives returns HTML from wp_get_archives().
	GetArchives() string

	// GetAuthors returns HTML from wp_list_authors(). sort overrides orderby.
	GetAuthors(sort string) string

	// GetTags returns all tags.
	GetTags() []Tag

	// GetTagLink returns the URL of a tag.
	GetTagLink(tagID int) string

	// GetCustomPostTypes returns public, non-builtin post types.
	GetCustomPostTypes() []PostTypeInfo

	// GetPostsByType returns posts of a specific post type.
	GetPostsByType(postType, exclude, sort string) []Post

	// GetCustomTaxonomies returns public, non-builtin taxonomies.
	GetCustomTaxonomies() []TaxonomyInfo

	// GetTerms returns terms of a taxonomy.
	GetTerms(taxonomy string) []Term

	// GetTermLink returns the URL of a term.
	GetTermLink(termID int, taxonomy string) string

	// GetOption returns an option value as a string, or "" if not set.
	GetOption(name string) string
}

// Category represents a WordPress category.
type Category struct {
	CatID  int
	Name   string
	Parent int
}

// Post represents a WordPress post.
type Post struct {
	ID       int
	Title    string
	Password string
}

// Tag represents a WordPress tag.
type Tag struct {
	TermID int
	Name   string
}

// PostTypeInfo describes a custom post type.
type PostTypeInfo struct {
	Name  string
	Label string
}

// TaxonomyInfo describes a custom taxonomy.
type TaxonomyInfo struct {
	Name  string
	Label string
}

// Term represents a taxonomy term.
type Term struct {
	TermID int
	Name   string
}
