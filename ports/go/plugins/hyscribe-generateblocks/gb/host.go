// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

// Post is what get_post() answers of a post.
type Post struct {
	ID                                          int64
	Type, Status, Name, Title, Content, Excerpt string
	DateGMT, ModifiedGMT                        string
	Author, Parent                              int64
	MenuOrder                                   int64
}

// Host is what the plugin asks WordPress, so that the logic runs natively
// in tests against PHP's recorded answers.
type Host interface {
	// Apply and Do are apply_filters() and do_action() of the plugin's own
	// hooks over the other extensions' callbacks.
	Apply(hook string, value V, args ...V) V
	Do(hook string, args ...V)
	// Hooked is whether another extension has a callback on the hook, so
	// that a costly argument is made only for one.
	Hooked(hook string) bool
	// Current is current_filter().
	Current() V
	// Post is get_post( $id ) of a post the plugin may read.
	Post(id int64) (Post, bool)
	// Call answers a WordPress function by its name, null where the host
	// does not serve it.
	Call(name string, args ...V) V
	// DidAction is did_action().
	DidAction(hook string) int64
	// GetParam is $_GET[ $name ], null when absent.
	GetParam(name string) V
	// Query is new WP_Query( $args ): nil where the host refuses it.
	Query(args V) *Found
}

// Found is what a query found.
type Found struct {
	Posts           []Post
	Total, MaxPages int64
}

func (e *Env) escURL(s string) string { return e.Host.Call("esc_url", S(s)).String() }

// imageSrc is wp_get_attachment_image_src(): url, width, height, nil for none.
func (e *Env) imageSrc(id, size V) []string {
	v := e.Host.Call("wp_get_attachment_image_src", id, size)
	if v.K != Arr {
		return nil
	}
	out := []string{}
	for _, x := range v.Values() {
		out = append(out, x.String())
	}
	return out
}
