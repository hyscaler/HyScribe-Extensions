// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// Part is the kind of a template part function.
type Part uint8

const (
	Header Part = iota
	Footer
	Sidebar
	TemplatePart
)

// Asset is a script or a style, as wp_register_script() and wp_register_style() take it.
type Asset struct {
	Script  bool
	Handle  string
	Src     string // a path inside the package's public/, a URL of another host, or "" for none
	Deps    []string
	Version string
	// Placement is `in_footer` ("1" or "") for a script, `media` for a style.
	Placement string
}

// Host is what the theme asks of HyScribe, by WordPress's names.
type Host interface {
	// Filter is apply_filters( $hook, $value, ...$args ): every callback of
	// the hook, the theme's own (Hooks) among them, in priority order.
	Filter(hook string, value V, args ...V) V
	// Do is do_action( $hook, ...$args ), the theme's own callbacks among the
	// others: what they print.
	Do(hook string, args ...V) string
	// Is is a conditional tag with its arguments.
	Is(name string, args ...V) (bool, error)
	// Print is a template tag that prints: the bytes PHP prints.
	Print(name string, args ...V) (string, error)
	// Get is a template tag that answers a value.
	Get(name string, args ...V) (V, error)
	// Context is a function of the request (wp_kses and the other text helpers).
	Context(name string, args ...V) (V, error)
	HavePosts() bool
	ThePost()
	RewindPosts()
	ResetPostdata()
	// Part is get_header(), get_footer(), get_sidebar() or get_template_part():
	// the theme file to render, "" for none.
	Part(kind Part, slug, name string, args V) string
	// Option is get_option(): ok is false when the option does not exist.
	Option(name string) (v V, ok bool, err error)
	UpdateOption(name string, v V) error
	// Meta is get_post_meta( $id, $key, true ).
	Meta(id int64, key string) (V, error)
	// Can is current_user_can( $capability ).
	Can(capability string) bool
	// Nonce is wp_create_nonce( $action ).
	Nonce(action string) string
	Translate(text, context string) string
	Plural(single, plural string, n int64, context string) string
	AddSupport(feature string, args ...V) error
	RegisterNavMenus(locations [][2]string) error
	// RegisterSidebar is register_sidebar( $args ): the sidebar's id.
	RegisterSidebar(args V) (string, error)
	AddImageSize(name string, width, height uint32, crop V) error
	AddEditorStyle(files ...string) error
	SetContentWidth(width uint32) error
	Register(a Asset) error
	Enqueue(script bool, handle string) error
	Deregister(script bool, handle string) error
	AddInline(script bool, handle, data string, before bool) error
	// Localize is wp_localize_script( $handle, $name, $l10n ).
	Localize(handle, name string, l10n V) error
	// RemoveCore is remove_action() or remove_filter() of a core callback.
	RemoveCore(hook, function string, priority int32) error
}
