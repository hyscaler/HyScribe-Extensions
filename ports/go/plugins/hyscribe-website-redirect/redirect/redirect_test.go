// SPDX-License-Identifier: AGPL-3.0-or-later

package redirect

import (
	"strconv"
	"strings"
	"testing"
)

const home = "http://127.0.0.1:8090/"

// on is the plugin enabled with the other settings given.
func on(s Settings) Settings {
	s.Status = "1"
	return s
}

func TestOffSiteDestinationGetsTheRedirectPage(t *testing.T) {
	plan, ok := Decide(on(Settings{URL: "https://example.com"}), "/news/india?page=2", home)
	target := "https://example.com/news/india?page=2"
	if !ok || plan.OnSite || plan.Destination != target || plan.Status != 301 {
		t.Fatalf("got %+v %v", plan, ok)
	}
	page := Page(plan.Destination)
	for _, want := range []string{`content="0;url=` + target + `"`, `<a href="` + target + `">`, "window.location.replace("} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	headers := PageHeaders(plan.Destination, plan.Status)
	want := map[string]string{
		"Link":          "<" + target + `>; rel="canonical"`,
		"X-Redirect-By": RedirectBy,
		"Cache-Control": "public, max-age=3600",
	}
	for _, h := range headers {
		if h.Name == "Location" {
			t.Error("a Location header is sent")
		}
		if v, ok := want[h.Name]; ok && v != h.Value {
			t.Errorf("%s is %q, want %q", h.Name, h.Value, v)
		}
	}
	if PageHeaders(target, 302)[2].Value != "no-cache, no-store, must-revalidate, max-age=0" {
		t.Error("a 302 page may be cached")
	}
}

func TestOnSiteDestinationGetsARealRedirect(t *testing.T) {
	plan, ok := Decide(on(Settings{URL: "http://127.0.0.1:8090/new", Type: "302"}), "/old/post", home)
	if !ok || !plan.OnSite || plan.Destination != "http://127.0.0.1:8090/new/old/post" || plan.Status != 302 {
		t.Fatalf("got %+v %v", plan, ok)
	}
}

func TestDefaultsTo301AsThePHPPluginDoes(t *testing.T) {
	plan, _ := Decide(on(Settings{URL: "http://127.0.0.1:8090/x"}), "/", home)
	if plan.Status != 301 {
		t.Fatalf("status %d", plan.Status)
	}
}

func TestToRootDropsPathAndQuery(t *testing.T) {
	plan, _ := Decide(on(Settings{URL: "https://example.com/", ToRoot: "1"}), "/some/page?a=1", home)
	if plan.Destination != "https://example.com/" {
		t.Fatalf("got %q", plan.Destination)
	}
}

func TestRequestQueryReplacesTheDestinationsOwn(t *testing.T) {
	plan, _ := Decide(on(Settings{URL: "https://example.com/base?ignored=1#f"}), "/a?x=1", home)
	if plan.Destination != "https://example.com/base/a?x=1" {
		t.Fatalf("got %q", plan.Destination)
	}
}

func TestDisabledOrInvalidSettingsDoNothing(t *testing.T) {
	for _, s := range []Settings{
		{Status: "0", URL: "https://example.com"},
		{Status: "false", URL: "https://example.com"},
		{URL: "https://example.com"},
		on(Settings{URL: ""}),
		on(Settings{URL: "example.com"}),
		on(Settings{URL: "javascript://alert(1)"}),
	} {
		if _, ok := Decide(s, "/x", home); ok {
			t.Errorf("%+v redirected", s)
		}
	}
}

func TestSkipsBuiltInAndConfiguredPaths(t *testing.T) {
	s := on(Settings{URL: "https://example.com", ExcludePaths: "/contact-us, /about"})
	for _, uri := range []string{
		"/wp-admin/edit.php",
		"/wp-login.php?action=lostpassword",
		"/wp-json/wp/v2/posts",
		"/wp-cron.php",
		"/hs-admin/",
		"/hs-login",
		"/contact-us",
		"/about/team",
	} {
		if _, ok := Decide(s, uri, home); ok {
			t.Errorf("%s redirected", uri)
		}
	}
}

func TestExcludedPathMatchesWholeSegments(t *testing.T) {
	if _, ok := Decide(on(Settings{URL: "https://example.com", ExcludePaths: "/news"}), "/newsletter", home); !ok {
		t.Fatal("/newsletter was excluded by /news")
	}
}

func TestSkipsBuiltInAndConfiguredQueryParams(t *testing.T) {
	s := on(Settings{URL: "https://example.com", ExcludeQuery: "utm_source,mode=app,mode[]"})
	for _, uri := range []string{
		"/?rest_route=/wp/v2/posts",
		"/x?preview_id=4",
		"/?customize_changeset_uuid=a",
		"/?utm_source=x",
		"/?mode=app",
		"/?mode%5B%5D=app",
		"/?page=simple-website-redirect",
	} {
		if _, ok := Decide(s, uri, home); ok {
			t.Errorf("%s redirected", uri)
		}
	}
	if _, ok := Decide(on(Settings{URL: "https://example.com", ExcludeQuery: "mode=app"}), "/?mode=web", home); !ok {
		t.Error("mode=web was excluded by mode=app")
	}
}

func TestRedirectPageEscapesTheDestination(t *testing.T) {
	page := Page(`https://x.test/a"b<script>?q='1'&r=2`)
	if strings.Contains(page, `a"b`) || strings.Contains(page, "<script>?") {
		t.Error("the destination is not escaped")
	}
	for _, want := range []string{
		"a&quot;b&lt;script&gt;?q=&#039;1&#039;&amp;r=2",
		`\u0022b\u003cscript\u003e?q=\u00271\u0027\u0026r=2`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
}

func TestParsesURLsLikePHP(t *testing.T) {
	u, ok := ParseURL("https://user:pw@Example.com:8443/p/a?q#f")
	if !ok || u.Scheme != "https" || u.Host != "Example.com" || u.Path != "/p/a" || u.Authority != "Example.com:8443" {
		t.Errorf("got %+v", u)
	}
	if u, _ := ParseURL("http://[::1]:80/x"); u.Host != "[::1]" {
		t.Errorf("IPv6 host %q", u.Host)
	}
	for _, bad := range []string{"no-scheme.com/x", "http:///x"} {
		if _, ok := ParseURL(bad); ok {
			t.Errorf("%s parsed", bad)
		}
	}
	if got := SanitizeDestination("https://u@example.org:444/a?b=1"); got != "https://example.org:444/a" {
		t.Errorf("got %q", got)
	}
}

func TestFieldsShowTheSavedValues(t *testing.T) {
	url := Input(OptURL, "url", `https://a.test/"x`, "https://", "")
	for _, want := range []string{`name="simple_website_redirect_url"`, `value="https://a.test/&quot;x"`} {
		if !strings.Contains(url, want) {
			t.Errorf("url field lacks %q", want)
		}
	}
	if kind := Select(OptType, TypeChoices, "302", TypeHelp); !strings.Contains(kind, `<option value="302" selected='selected'>Temporary`) {
		t.Errorf("type field: %s", kind)
	}
	if root := Select(OptToRoot, ToRootChoices, "", ""); !strings.Contains(root, `<option value="0" selected='selected'>Yes (Recommended)`) {
		t.Errorf("to root field: %s", root)
	}
}

func TestSavingSanitizesAsPHPDoes(t *testing.T) {
	for _, c := range []struct{ got, want string }{
		{SanitizeDestination("https://dush.in/a?b=1"), "https://dush.in/a"},
		{SanitizeDestination("not a url"), ""},
		{strconv.Itoa(RedirectStatus("302")), "302"},
		{strconv.Itoa(RedirectStatus("307")), "301"},
		{SanitizeBool("1"), "1"},
		{SanitizeBool("0"), ""},
		{SanitizeTextField(" /a,\n<b>/c</b> "), "/a, /c"},
		{SanitizeQueryParams("utm source, mode=app!,,x[]"), "utmsource,mode=app,x[]"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

func TestEscHTMLKeepsEntitiesAsWordPressDoes(t *testing.T) {
	for in, want := range map[string]string{
		"a & b":        "a &amp; b",
		"&amp; &copy;": "&amp; &copy;",
		"&#39; &#x27;": "&#039; &#x27;",
		"&apos;":       "&amp;apos;",
		"&bogus;":      "&amp;bogus;",
		"&#xD800;":     "&amp;#xD800;",
		`<'">`:         "&lt;&#039;&quot;&gt;",
	} {
		if got := EscHTML(in); got != want {
			t.Errorf("EscHTML(%q) = %q, want %q", in, got, want)
		}
	}
}
