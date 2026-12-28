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
	// Meta is get_post_meta( $id, $key, true ): "" when there is none.
	Meta(id int64, key string) any
	// Permalink is get_permalink( $id ).
	Permalink(id int64) string
	// EscURL is esc_url().
	EscURL(url string) string
	// Server is $_SERVER[ $name ], "" when it is not set.
	Server(name string) string
	// PageVar is get_query_var( 'page' ).
	PageVar() string
	// PluginActive is is_plugin_active( $file ).
	PluginActive(file string) bool
	// ThemeName is wp_get_theme()->get( 'Name' ).
	ThemeName() string
	// Title is get_the_title() of the current post.
	Title() string
	// Render is the content of a post through the_content, for a post
	// the current filter has not captured.
	Render(id int64) (string, bool)
	// TermDescription is the queried term's description.
	TermDescription() string
	// Uniqid is uniqid().
	Uniqid() string
	// Option is get_option( $name ) of the options the plugin reads besides
	// its own: nil when it does not exist.
	Option(name string) any
	// Assets are the script and style calls.
	Assets
}

// Assets are wp_register_script() and the calls after it, a src a path of
// the plugin's folder or "" for none.
type Assets interface {
	RegisterScript(handle, src string, deps []string, version string, footer bool)
	RegisterStyle(handle, src string, deps []string, version string)
	Enqueue(script bool, handle string)
	InlineStyle(handle, css string)
	Localize(handle, name string, vars *Map)
}

// Post is what the plugin reads of a post.
type Post struct {
	ID      int64
	Type    string
	Title   string
	Content string
}

// shortcodeTags are the shortcodes registered on a site with the plugin,
// in their order, as wptexturize() leaves them alone.
var shortcodeTags = []string{
	"wp_caption", "caption", "gallery", "playlist", "audio", "video", "embed",
	"ez-toc", "toc", "ez-toc-widget-sticky", "no-ez-toc", "no-toc",
}

// texturize is wptexturize() of a site with the plugin.
func texturize(s string) string { return Wptexturize(s, shortcodeTags) }
