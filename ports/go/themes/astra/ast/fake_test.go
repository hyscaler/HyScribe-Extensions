// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

// fakeHost implements Host for tests with configurable state.
type fakeHost struct {
	conditionals map[string]bool
	options      map[string]V
	meta         map[string]V // key: "id:key"
	tags         map[string]V // template tags
	prints       map[string]string
	posts        []fakePost
	postIndex    int
	sidebars     map[string]bool
}

type fakePost struct {
	id    int64
	title string
	typ   string
}

func newFakeHost() *fakeHost {
	return &fakeHost{
		conditionals: map[string]bool{},
		options:      map[string]V{},
		meta:         map[string]V{},
		tags:         map[string]V{},
		prints:       map[string]string{},
		sidebars:     map[string]bool{},
	}
}

func (h *fakeHost) Filter(hook string, value V, args ...V) V { return value }
func (h *fakeHost) Do(hook string, args ...V) string         { return "" }
func (h *fakeHost) Is(name string, args ...V) (bool, error) {
	// Check sidebar-specific conditionals.
	if name == "is_active_sidebar" && len(args) > 0 {
		return h.sidebars[args[0].String()], nil
	}
	return h.conditionals[name], nil
}
func (h *fakeHost) Print(name string, args ...V) (string, error) {
	if v, ok := h.prints[name]; ok {
		return v, nil
	}
	return "", nil
}
func (h *fakeHost) Get(name string, args ...V) (V, error) {
	if name == "get_the_ID" && len(h.posts) > 0 && h.postIndex < len(h.posts) {
		return I(h.posts[h.postIndex].id), nil
	}
	if name == "get_post_type" && len(h.posts) > 0 && h.postIndex < len(h.posts) {
		return S(h.posts[h.postIndex].typ), nil
	}
	if name == "home_url" {
		return S("http://example.com/"), nil
	}
	if name == "get_template_directory_uri" {
		return S("http://example.com/wp-content/themes/astra"), nil
	}
	if name == "get_bloginfo" && len(args) > 0 {
		switch args[0].String() {
		case "charset":
			return S("UTF-8"), nil
		case "name":
			return S("Test Site"), nil
		case "pingback_url":
			return S("http://example.com/xmlrpc.php"), nil
		}
	}
	if name == "get_search_query" {
		return S("test"), nil
	}
	if name == "get_comments_number" {
		return I(0), nil
	}
	if v, ok := h.tags[name]; ok {
		return v, nil
	}
	return none, nil
}
func (h *fakeHost) Context(name string, args ...V) (V, error) {
	if name == "esc_url" && len(args) > 0 {
		return args[0], nil
	}
	if name == "wp_kses_post" && len(args) > 0 {
		return args[0], nil
	}
	return none, nil
}
func (h *fakeHost) HavePosts() bool {
	return h.postIndex < len(h.posts)
}
func (h *fakeHost) ThePost() {
	if h.postIndex < len(h.posts) {
		h.postIndex++
	}
}
func (h *fakeHost) RewindPosts()   { h.postIndex = 0 }
func (h *fakeHost) ResetPostdata() {}
func (h *fakeHost) Part(kind Part, slug, name string, args V) string {
	switch kind {
	case Header:
		return "header.php"
	case Footer:
		return "footer.php"
	case Sidebar:
		return "sidebar.php"
	case TemplatePart:
		// Return the file the host resolves from slug-name.
		if name != "" {
			f := slug + "-" + name + ".php"
			if _, ok := templates[f]; ok {
				return f
			}
		}
		f := slug + ".php"
		if _, ok := templates[f]; ok {
			return f
		}
	}
	return ""
}
func (h *fakeHost) Option(name string) (V, bool, error) {
	if v, ok := h.options[name]; ok {
		return v, true, nil
	}
	return none, false, nil
}
func (h *fakeHost) Meta(id int64, key string) (V, error) {
	k := itoa(id) + ":" + key
	if v, ok := h.meta[k]; ok {
		return v, nil
	}
	return S(""), nil
}
func (h *fakeHost) Can(capability string) bool        { return false }
func (h *fakeHost) Nonce(action string) string        { return "nonce" }
func (h *fakeHost) Translate(text, ctx string) string { return text }
func (h *fakeHost) Plural(s, p string, n int64, ctx string) string {
	if n == 1 {
		return s
	}
	return p
}
func (h *fakeHost) AddSupport(feature string, args ...V) error                { return nil }
func (h *fakeHost) RegisterNavMenus(locations [][2]string) error              { return nil }
func (h *fakeHost) RegisterSidebar(args V) (string, error)                    { return args.Get("id").String(), nil }
func (h *fakeHost) AddImageSize(n string, width, height uint32, crop V) error { return nil }
func (h *fakeHost) AddEditorStyle(files ...string) error                      { return nil }
func (h *fakeHost) SetContentWidth(width uint32) error                        { return nil }
func (h *fakeHost) Register(a Asset) error                                    { return nil }
func (h *fakeHost) Enqueue(script bool, handle string) error                  { return nil }
func (h *fakeHost) Deregister(script bool, handle string) error               { return nil }
func (h *fakeHost) AddInline(script bool, handle, data string, b bool) error  { return nil }
func (h *fakeHost) Localize(handle, name string, l10n V) error                { return nil }
func (h *fakeHost) RemoveCore(hook, fn string, priority int32) error          { return nil }
