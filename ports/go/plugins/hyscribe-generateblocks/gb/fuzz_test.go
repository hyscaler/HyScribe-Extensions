// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"strings"
	"testing"
)

// The fuzz targets read untrusted post content: none may panic or hang.

func FuzzParseBlocks(f *testing.F) {
	f.Add(`<!-- wp:generateblocks/text {"uniqueId":"a"} --><p>x</p><!-- /wp:generateblocks/text -->`)
	f.Add(`<!-- wp:a/b {"x":[1,{"y":"}"}]} /--><!-- wp:c -->`)
	f.Fuzz(func(t *testing.T, doc string) {
		for _, b := range ParseBlocks(doc) {
			if FromPHP(b.PHP()).Name != b.Name {
				t.Fatalf("round trip changed %q", b.Name)
			}
		}
	})
}

func FuzzLegacyCSS(f *testing.F) {
	f.Add("container", `{"uniqueId":"a","paddingTop":"10","bgImage":{"image":{"url":"x"}}}`)
	f.Add("headline", `{"uniqueId":"b","hasIcon":true,"typography":{"fontSize":"2em"}}`)
	f.Fuzz(func(t *testing.T, name, attrs string) {
		v, ok := DecodeJSON(attrs)
		if !ok || v.K != Arr {
			return
		}
		e := NewEnv(none, false, &fakeHost{})
		var d Data
		d.Group(e.LegacyCSS(name, v))
		css := d.Compiled(e.mediaQueries())
		if strings.Contains(StripAllTags(css), "<") {
			t.Fatalf("markup left in %q", css)
		}
	})
}

func FuzzDynamicTags(f *testing.F) {
	f.Add(`<p class="a" data-x="{{post_title}}">{{post_title id:1|trunc:3|case:upper}}</p>`)
	f.Add(`<a href="http://{{post_permalink}}" onclick="{{post_date}}">{{term_list tax:category|link|sep:, }}</a>`)
	f.Fuzz(func(t *testing.T, html string) {
		h := &fakeHost{calls: map[string]V{"the_title_attribute": S(`T"<x>`), "get_permalink": S("http://s.test/?p=1")}}
		h.site = Map("posts", Map("1", Map("ID", 1, "post_type", "post", "post_status", "publish")))
		e := NewEnv(none, false, h)
		b := &Block{Name: "generateblocks/text", Attrs: Map("uniqueId", "a", "tagName", "p"), InnerHTML: html}
		e.RenderBlock(html, b, &Ctx{PostID: 1, Source: 1})
		for _, m := range tagPattern.FindAllStringSubmatch(html, 4) {
			ParseTagOptions(m[0], "post_title")
		}
	})
}

func FuzzTagProc(f *testing.F) {
	f.Add(`<p class="a b" id=x data-a='q"'><script>x</script><img src="a&amp;b">`)
	f.Fuzz(func(t *testing.T, html string) {
		p := NewTagProc(html, escURL)
		for p.NextTag("", "") {
			for _, n := range p.AttrNames() {
				p.Attr(n)
			}
			p.SetAttr("data-x", S(`"&<`))
			p.RemoveAttr("class")
		}
		out := p.Updated()
		q := NewTagProc(out, escURL)
		for q.NextTag("", "") {
			if v := q.Attr("data-x"); v.K == Str && v.S != `"&<` {
				t.Fatalf("data-x read back as %q from %q", v.S, out)
			}
		}
		StripAllTags(html)
		DecodeEntities(html)
	})
}
