// SPDX-License-Identifier: AGPL-3.0-or-later

package insp

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// A function the host does not serve degrades to WordPress's form
// without arguments, or to the port's own fallback, and is named.
func TestUnservedDegrades(t *testing.T) {
	h := newStub(NewArray())
	h.unserved["single_post_title"] = true
	h.unserved["the_content"] = true
	h.gets[`context get_post_field ["post_title",null]`] = S("A & B")
	Bind(h)
	out := capture(func() {
		singlePostTitle()
		try("the_content", S("more"))
		try("wp_link_pages")
	})
	if out != "A &amp; B[wp_link_pages]" {
		t.Errorf("printed %q", out)
	}
	if !slices.Equal(site.Unserved, []string{"single_post_title", "the_content", "the_content"}) || Err() != nil {
		t.Errorf("unserved %q, error %v", site.Unserved, Err())
	}
}

// Any other error fails its callback, named, and the request goes on.
func TestHostErrorsAreKept(t *testing.T) {
	h := newStub(NewArray())
	h.fail = errors.New("refused")
	Bind(h)
	if _, err := Call(2, nil); err == nil || err.Error() != "register_sidebar: refused" {
		t.Fatalf("error %v", err)
	}
	h.fail = nil
	h.unserved["get_bloginfo"] = true
	if _, err := Call(2, nil); err != nil || get("get_bloginfo", S("name")).K != Null || Err() != nil {
		t.Errorf("a later callback fails: %v", Err())
	}
	if _, err := Render("missing.php"); err == nil {
		t.Error("an unknown template renders")
	}
	include("missing.php")
}

// Outside a page the default header image keeps WordPress's %s for the theme's URI.
func TestHeaderImageOutsideAPage(t *testing.T) {
	h := newStub(NewArray())
	h.unserved["get_template_directory_uri"] = true
	Bind(h)
	if _, err := Call(1, nil); err != nil {
		t.Fatal(err)
	}
	if got := h.supports["custom-header"][0].Get("default-image").String(); got != "%s/assets/images/StockSnap_M6D1GS9PSL.jpg" {
		t.Errorf("default image %q", got)
	}
}

func TestSmallParts(t *testing.T) {
	h := newStub(Map("show_tagline", true, "custom_logo_text", "Logo"))
	h.is[key("is", "has_custom_logo", nil)] = true
	h.gets[`get get_bloginfo ["description","display"]`] = S("Tag <line>")
	Bind(h)
	if out := capture(customLogo); out != `[the_custom_logo]<p class="header-tagline">Tag &lt;line&gt;</p>` {
		t.Errorf("logo %q", out)
	}
	for n, want := range map[int64]string{0: "No Comments", 1: "One Comment", 7: "7 Comments"} {
		h.gets["get_comments_number"] = I(n)
		if got := commentsNumber(); got != want {
			t.Errorf("%d comments: %q", n, got)
		}
	}
	if styleAttr("") != "" || styleAttr(`a:"b"`) != `style="a:&quot;b&quot;"` {
		t.Error("style attribute")
	}
	if autop(" \r\n") != "" || autop("a\r\nb\n\n\nc") != "<p>a<br />\nb</p>\n<p>c</p>\n" {
		t.Errorf("autop %q", autop("a\r\nb\n\n\nc"))
	}
	Bind(newStub(Map("body-font-family", "Serif", "logo-font-family", "Serif",
		"headings-font-family", "System Font Stack (sans-serif)", "slider-title-font-family", "inherit", "slider-text-font-family", "inherit",
		"slider-button-font-family", "inherit", "mainmenu-font-family", "inherit", "mobilemenu-font-family", "inherit")))
	if out := capture(fontsLink); out != "" || googleFontsURL(S("x"), nil) != "" {
		t.Errorf("system fonts link %q", out)
	}
	if !strings.Contains(googleFontsURL(Map("Roboto", "", "Lato", List("400", "700")), nil), "family=Roboto|Lato:400%2C700&") {
		t.Error("fonts URL")
	}
}

// The theme.json filters leave what is not theirs as it is.
func TestThemeJSONOddData(t *testing.T) {
	Bind(newStub(NewArray()))
	for _, v := range []V{S("x"), Map("settings", "x"), Map("settings", Map("layout", "x")), Map("settings", Map("color", "x"))} {
		if got := themeJSONWidths(v); !Same(got, v) {
			t.Errorf("widths of %s: %s", EncodeJSON(v), EncodeJSON(got))
		}
		_ = themeJSONSecondary(v)
	}
	if !Same(videoControls(S("x")), S("x")) || absint(S("-3")) != 3 {
		t.Error("odd values")
	}
}

// The host answers the form itself for a theme without searchform.php, and
// an echo of false prints nothing; comments_template() of no file prints nothing.
func TestSearchFormAnswers(t *testing.T) {
	h := newStub(NewArray())
	h.gets["get_search_form"] = S("<form></form>")
	Bind(h)
	if out := capture(func() { searchForm(); commentsTemplate() }); out != "<form></form>" {
		t.Errorf("form %q", out)
	}
	h.gets["get_search_form"] = Map("echo", false)
	if out := capture(searchForm); out != "" {
		t.Errorf("no echo printed %q", out)
	}
}

// A single post renders although the host denies the theme the commenter's
// cookies, and a host serving no comment_form leaves the page without it.
func TestCommentFormNeedsNoContextRead(t *testing.T) {
	h := newStub(NewArray())
	h.gets["option require_name_email"] = S("1")
	Bind(h)
	if out := capture(commentForm); Err() != nil || out != "[comment_form]" {
		t.Errorf("printed %q, error %v", out, Err())
	}
}

// Core's greeting of a logged in user becomes Inspiro's, the cancel link takes
// its label and a field another extension changed stays.
func TestInspiroForm(t *testing.T) {
	h := newStub(NewArray())
	h.gets[`context admin_url ["profile.php"]`] = S("http://a.test/hs-admin/profile")
	Bind(h)
	form := `<a rel="nofollow" id="cancel-comment-reply-link" href="#respond">Cancel reply</a>` +
		`<p class="logged-in-as">Logged in as Ann B. Cee. <a href="http://a.test/p">Edit your profile</a>. <a href="http://a.test/out">Log out?</a> <span class="required-field-message">x</span></p>` +
		`<p class="comment-form-author">changed</p>`
	want := `<a rel="nofollow" id="cancel-comment-reply-link" href="#respond">Cancel</a>` +
		`<p class="logged-in-as">Logged in as <a href="http://a.test/hs-admin/profile">Ann B. Cee</a>. <a href="http://a.test/out">Log out?</a></p>` +
		`<p class="comment-form-author">changed</p>`
	if got := inspiroForm(form); got != want || Err() != nil {
		t.Errorf("form %q, error %v", got, Err())
	}
	for _, other := range []string{`<p class="logged-in-as">Signed in</p>`, `<p class="logged-in-as">Logged in as Ann`} {
		if got := inspiroForm(other); got != other {
			t.Errorf("form %q became %q", other, got)
		}
	}
}
