// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"strings"
	"testing"
)

// The paths the goldens cannot reach: a classic theme's blocks rendered
// after wp_head, and filters other plugins add.

func TestRenderBlockLeavesOtherBlocks(t *testing.T) {
	e := NewEnv(none, false, &fakeHost{})
	if got := e.RenderBlock("<p>x</p>", &Block{Name: "core/paragraph", Attrs: NewArray()}, &Ctx{}); got != "<p>x</p>" {
		t.Errorf("got %q", got)
	}
	h := &fakeHost{calls: map[string]V{"the_title_attribute": S("Title")}}
	h.site = Map("posts", Map("1", Map("ID", 1, "post_type", "post", "post_status", "publish")))
	e = NewEnv(none, false, h)
	b := ParseBlocks(`<!-- wp:generateblocks/text {"uniqueId":"a","tagName":"p"} --><p class="gb-text">{{post_title id:1}}</p><!-- /wp:generateblocks/text -->`)[0]
	if got := e.RenderBlock(b.InnerHTML, b, &Ctx{PostID: 1, Source: 1}); got != `<p class="gb-text">Title</p>` {
		t.Errorf("got %q", got)
	}
}

func TestBlockCSSAfterHead(t *testing.T) {
	v2 := Map("uniqueId", "a1", "css", ".gb-text-a1{color:red}")
	e := NewEnv(none, false, &fakeHost{})
	if got := e.MaybeAddBlockCSS("<p></p>", "text", v2, true); got != "<p></p>" {
		t.Errorf("before start: %q", got)
	}
	e.Start()
	if got := e.MaybeAddBlockCSS("<p></p>", "text", v2, true); got != "<style>.gb-text-a1{color:red}</style><p></p>" {
		t.Errorf("after head: %q", got)
	}
	if got := e.MaybeAddBlockCSS("<p></p>", "text", v2, true); got != "<p></p>" {
		t.Errorf("printed twice: %q", got)
	}
	if got := e.MaybeAddBlockCSS("<p></p>", "text", Map("uniqueId", "a2", "css", "0"), true); got != "<p></p>" {
		t.Errorf("css 0: %q", got)
	}
	if got := e.MaybeAddBlockCSS("<p></p>", "text", Map("css", "x"), true); got != "<p></p>" {
		t.Errorf("no id: %q", got)
	}
	legacy := Map("uniqueId", "h1", "textColor", "#111111", "blockVersion", 3)
	got := e.MaybeAddBlockCSS("<h2></h2>", "headline", legacy, true)
	if !strings.HasPrefix(got, "<style>") || !strings.Contains(got, ".gb-headline-h1{color:#111111;}") {
		t.Errorf("legacy after head: %q", got)
	}
	if got := e.MaybeAddBlockCSS("<h2></h2>", "headline", Map("uniqueId", "h2", "query", NewArray()), true); got != "<h2></h2>" {
		t.Errorf("legacy query: %q", got)
	}
	if got := e.MaybeAddBlockCSS("<h2></h2>", "headline", NewArray(), true); got != "<h2></h2>" {
		t.Errorf("legacy no id: %q", got)
	}
	h := &fakeHost{filters: map[string]func(V) V{"generateblocks_do_inline_styles": func(V) V { return B(true) }}}
	e = NewEnv(none, false, h)
	e.MaybeAddBlockCSS("", "text", v2, false)
	if got := e.MaybeAddBlockCSS("<p></p>", "text", v2, false); got != "<style>.gb-text-a1{color:red}</style><p></p>" {
		t.Errorf("inline styles override: %q", got)
	}
}

func TestInlineCSSFilters(t *testing.T) {
	off := func(V) V { return B(false) }
	empty := func(V) V { return S("") }
	h := &fakeHost{filters: map[string]func(V) V{"generateblocks_should_set_container_width": off, "generateblocks_css_output": empty}}
	if got := NewEnv(none, false, h).InlineCSS(); got != "" {
		t.Errorf("got %q", got)
	}
	h.filters = map[string]func(V) V{"generateblocks_global_container_width": empty}
	if got := NewEnv(none, false, h).InlineCSS(); got != generalCSS {
		t.Errorf("got %q", got)
	}
}

func TestShortcodesInURLs(t *testing.T) {
	h := &fakeHost{calls: map[string]V{"do_shortcode": S("https://example.com/done")}}
	e := NewEnv(none, false, h)
	if got := e.Attr("button", Map("href", "[link]", "class", "b"), NewArray()); got != `class="b" href="https://example.com/done"` {
		t.Errorf("got %q", got)
	}
	h.calls["do_shortcode"] = none
	if got := e.Attr("button", Map("href", "/[x]"), NewArray()); got != `class="button" href="/[x]"` {
		t.Errorf("got %q", got)
	}
}

func TestMediaDimensions(t *testing.T) {
	src := Map("0", "http://s.test/a.jpg", "1", 800, "2", 600)
	h := &fakeHost{calls: map[string]V{"wp_get_attachment_image_src": src}}
	e := NewEnv(none, false, h)
	img := Map("tagName", "img", "mediaId", 5)
	cases := []struct{ in, want string }{
		{`<img src="http://s.test/a.jpg">`, `<img width="800" height="600" src="http://s.test/a.jpg">`},
		{`<img src="http://s.test/b.jpg">`, `<img src="http://s.test/b.jpg">`},
		{`<img alt="">`, `<img alt="">`},
		{`<img width="1" src="http://s.test/a.jpg">`, `<img width="1" src="http://s.test/a.jpg">`},
		{`<p>no image</p>`, `<p>no image</p>`},
	}
	for _, c := range cases {
		if got := e.mediaDimensions(c.in, img); got != c.want {
			t.Errorf("%s: got %q", c.in, got)
		}
	}
	h.calls["wp_get_attachment_image_src"] = Map("0", "http://s.test/a.jpg", "1", 0, "2", 0)
	if got := e.mediaDimensions(cases[0].in, img); got != cases[0].in {
		t.Errorf("no size: %q", got)
	}
	h.filters = map[string]func(V) V{"wp_img_tag_add_width_and_height_attr": func(V) V { return B(false) }}
	if got := e.mediaDimensions(cases[0].in, img); got != cases[0].in {
		t.Errorf("filtered off: %q", got)
	}
	if got := e.mediaDimensions(`<img data-media-id="0" src="x">`, Map("tagName", "img")); got != `<img data-media-id="0" src="x">` {
		t.Errorf("no id: %q", got)
	}
}

func TestEventHandlerFilter(t *testing.T) {
	h := &fakeHost{
		filters: map[string]func(V) V{"generateblocks_allow_dynamic_data_in_event_handlers": func(V) V { return B(true) }},
		calls:   map[string]V{"the_title_attribute": S("It's"), "esc_js": S(`It\'s`)},
	}
	h.site = Map("posts", Map("1", Map("ID", 1, "post_type", "post", "post_status", "publish")))
	e := NewEnv(none, false, h)
	b := ParseBlocks(`<!-- wp:generateblocks/text {"uniqueId":"a","tagName":"p"} --><p onclick="go('{{post_title id:1}}')">x</p><!-- /wp:generateblocks/text -->`)[0]
	if got := e.RenderBlock(b.InnerHTML, b, &Ctx{PostID: 1, Source: 1}); got != `<p onclick="go(&#039;It\&#039;s&#039;)">x</p>` {
		t.Errorf("got %q", got)
	}
}

// With no post, get_the_ID() is false: every tag answers nothing.
func TestTagsWithoutPost(t *testing.T) {
	e := NewEnv(none, false, &fakeHost{})
	for _, def := range tagDefs {
		b := ParseBlocks(`<!-- wp:generateblocks/text {"uniqueId":"a","tagName":"p"} --><p>[{{` + def.name + ` key:url|required:false}}]</p><!-- /wp:generateblocks/text -->`)[0]
		if got := e.RenderBlock(b.InnerHTML, b, &Ctx{}); got != "<p>[]</p>" {
			t.Errorf("%s: got %q", def.name, got)
		}
		b = ParseBlocks(`<!-- wp:generateblocks/text {"uniqueId":"a","tagName":"p"} --><p>{{` + def.name + `}}</p><!-- /wp:generateblocks/text -->`)[0]
		if got := e.RenderBlock(b.InnerHTML, b, &Ctx{}); got != "" {
			t.Errorf("%s required: got %q", def.name, got)
		}
	}
}

func TestPostClassTerms(t *testing.T) {
	term := func(slug string, id int) V { return Map("slug", slug, "term_id", id) }
	h := &fakeHost{site: Map(
		"posts", Map("7", Map("ID", 7, "post_type", "post", "post_status", "publish")),
		"options", Map("sticky_posts", Map("0", 7)),
		"is", Map("is_home", true, "is_paged", false),
		"calls", Map(
			`get_the_terms[7,"category"]`, Map("0", term("123", 5), "1", term("%%", 6), "2", term("", 7)),
			`get_the_terms[7,"post_tag"]`, Map("0", term("news", 8)),
			`get_the_terms[7,"post_format"]`, Map("0", term("post-format-aside", 9)),
			`get_post_thumbnail_id[7]`, 3,
		),
	)}
	e := NewEnv(none, false, h)
	want := "gb-query-loop-item post-7 post type-post status-publish format-aside has-post-thumbnail sticky hentry " +
		"category-5 category-6 tag-news post_format-post-format-aside"
	if got := strings.Join(e.postClass(7, "gb-query-loop-item"), " "); got != want {
		t.Errorf("got %q", got)
	}
	if got := e.postClass(8, ""); len(got) != 0 {
		t.Errorf("missing post: %q", got)
	}
}

func TestGeneratePressWidth(t *testing.T) {
	gp := func(settings V, filters map[string]func(V) V) *Env {
		options := Map("template", "generatepress")
		if settings.K != Null {
			options.Set("generate_settings", settings)
		}
		return NewEnv(none, false, &fakeHost{site: Map("options", options), filters: filters})
	}
	off := func(V) V { return B(false) }
	stored := Map("container_width", "1340")
	for _, c := range []struct {
		name        string
		env         *Env
		root, block string
	}{
		{"another theme", NewEnv(none, false, &fakeHost{site: Map("options", Map("template", "twentytwentyfive", "generate_settings", stored))}), "1100px", "1100"},
		{"the theme's default", gp(none, nil), "1200px", "1200"},
		{"the theme's setting", gp(stored, nil), "1340px", "1340"},
		{"a setting that is no array", gp(S("x"), nil), "1200px", "1200"},
		{"the customizer refused", gp(stored, map[string]func(V) V{"generateblocks_use_customizer_container_width": off}), "1100px", "1340"},
		{"no default in the theme", gp(stored, map[string]func(V) V{"generate_option_defaults": func(V) V { return NewArray() }}), "px", ""},
	} {
		if got, want := c.env.containerWidthCSS(), ":root{--gb-container-width:"+c.root+";}"; got != want {
			t.Errorf("%s: %s, want %s", c.name, got, want)
		}
		if got := c.env.Defaults().At("container", "containerWidth").String(); got != c.block {
			t.Errorf("%s: block width %q, want %q", c.name, got, c.block)
		}
	}
}

func TestAddExcerptBlocks(t *testing.T) {
	list, _ := DecodeJSON(`[null,"core/group"]`)
	got := AddExcerptBlocks(list, ExcerptWrapperBlocks).Values()
	if len(got) != 4 || got[0].K != Null || !got[1].Is("core/group") || !got[2].Is("generateblocks/container") ||
		!got[3].Is("generateblocks/element") {
		t.Errorf("wrappers: %v", got)
	}
	if n := len(list.Values()); n != 2 {
		t.Errorf("the list handed in has %d names", n)
	}
	for _, empty := range []V{none, B(false)} {
		got := AddExcerptBlocks(empty, ExcerptBlocks).Values()
		if len(got) != 4 || !got[0].Is("generateblocks/headline") || !got[1].Is("generateblocks/container") ||
			!got[2].Is("generateblocks/text") || !got[3].Is("generateblocks/element") {
			t.Errorf("no list: %v", got)
		}
	}
	if got := AddExcerptBlocks(S("x"), ExcerptBlocks); !got.Is("x") {
		t.Errorf("no array: %v", got)
	}
}

// A Container in a reusable block gets its CSS once however often the page
// places the block, and a reusable block that is not published adds none.
func TestReusableBlockCSS(t *testing.T) {
	site := decode(t, `{"posts":{
		"200":{"ID":200,"post_type":"wp_block","post_status":"publish","post_content":"<!-- wp:generateblocks/container {\"uniqueId\":\"rb200\",\"paddingTop\":\"14\",\"blockVersion\":3} --><div class=\"gb-container gb-container-rb200\"></div><!-- /wp:generateblocks/container -->"},
		"201":{"ID":201,"post_type":"wp_block","post_status":"draft","post_content":"<!-- wp:generateblocks/container {\"uniqueId\":\"rb201\",\"paddingTop\":\"15\",\"blockVersion\":3} --><div></div><!-- /wp:generateblocks/container -->"}}}`)
	e := NewEnv(none, false, &fakeHost{site: site})
	e.Start()
	e.DynamicCSS(ParseBlocks(`<!-- wp:block {"ref":200} /--><!-- wp:block {"ref":200} /--><!-- wp:block {"ref":201} /--><!-- wp:block {"ref":202} /-->`))
	css := e.InlineCSS()
	if strings.Count(css, ".gb-container-rb200{padding-top:14px;}") != 1 || strings.Contains(css, "rb201") {
		t.Errorf("CSS %s", css)
	}
}

// The filters around a Container's closing tag get the markup so far: the
// content and inner container, then the closing tag, then the grid item's.
func TestContainerCloseFilters(t *testing.T) {
	b := ParseBlocks(`<!-- wp:generateblocks/container {"uniqueId":"cf1","isDynamic":true,"blockVersion":2,"isGrid":true} --><p>x</p><!-- /wp:generateblocks/container -->`)[0]
	var before string
	h := &fakeHost{filters: map[string]func(V) V{
		"generateblocks_before_container_close": func(v V) V { before = v.String(); return S(v.String() + "[b]") },
		"generateblocks_after_container_close":  func(v V) V { return S(v.String() + "[a]") },
	}}
	got := NewEnv(none, false, h).RenderBlock("<p>x</p>", b, &Ctx{})
	plain := NewEnv(none, false, &fakeHost{}).RenderBlock("<p>x</p>", b, &Ctx{})
	if !strings.HasSuffix(before, `<div class="gb-inside-container"><p>x</p></div>`) || plain != before+"</div></div>" || got != before+"[b]</div>[a]</div>" {
		t.Errorf("before %q\nplain %q\ngot %q", before, plain, got)
	}
}
