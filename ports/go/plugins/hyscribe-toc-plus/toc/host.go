// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

// Host is what the plugin reads of the request and the site.
type Host interface {
	// Is answers a conditional tag such as is_singular.
	Is(tag string) bool
	// TheID is get_the_ID(), 0 for none.
	TheID() int64
	// QueriedID is get_queried_object_id().
	QueriedID() int64
	// Post is get_post( $id ).
	Post(id int64) (Post, bool)
	// Protected reports whether a post has a password.
	Protected(post Post) bool
	// Permalink is get_permalink( $id ).
	Permalink(id int64) string
	// EscURL is esc_url().
	EscURL(url string) string
	// KsesPost is wp_kses_post().
	KsesPost(html string) string
	// Server is $_SERVER[ $name ], "" when it is not set.
	Server(name string) string
	// HomeURL is home_url( '/' ).
	HomeURL() string
	// RestPath is the path of rest_url(), with its trailing slash.
	RestPath() string
	// PageForPosts is (int) get_option( 'page_for_posts' ).
	PageForPosts() int64
	// Published are the published posts of a type as WP_Query answers them
	// in the order given, all of them.
	Published(postType, order string, orderby any) []Post
	// Categories are get_categories()'s terms with posts, by name.
	Categories() []Term
	// Term is get_term( $id, 'category' ).
	Term(id int64) (Term, bool)
	// TermLink is get_term_link() of a category.
	TermLink(id int64) string
	// QueriedTaxonomy is the queried term's taxonomy, "" outside a term's
	// archive.
	QueriedTaxonomy() string
	// Assets are the script and style calls.
	Assets
}

// Assets are wp_register_script() and the calls after it, a src a path of
// the plugin's folder.
type Assets interface {
	RegisterScript(handle, src string, deps []string, version string, footer bool)
	DeregisterScript(handle string)
	RegisterStyle(handle, src string, version string)
	Enqueue(script bool, handle string)
	InlineStyle(handle, css string)
	Localize(handle, name string, vars *Map)
}

// Post is what the plugin reads of a post.
type Post struct {
	ID      int64
	Type    string
	Status  string
	Parent  int64
	Title   string
	Content string
}

// Term is what the plugin reads of a category.
type Term struct {
	ID     int64
	Name   string
	Parent int64
}

// shortcodeTags are the shortcodes registered on a site with the plugin,
// in their order, as wptexturize() leaves them alone.
var shortcodeTags = []string{
	"wp_caption", "caption", "gallery", "playlist", "audio", "video", "embed",
	"toc", "no_toc", "sitemap", "sitemap_pages", "sitemap_categories", "sitemap_posts",
}

// texturize is wptexturize() of a site with the plugin.
func texturize(s string) string { return Wptexturize(s, shortcodeTags) }
