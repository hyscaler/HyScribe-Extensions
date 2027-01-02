# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The comparisons of e2e.sh: the plugin activated on HyScribe, each page of
# the setup in each state of the settings from PHP and from HyScribe as a
# visitor, the widget on a classic theme when E2E_THEME names one, then the settings page: a save by
# the administrator changes the pages, an editor is refused. A page's parts
# match when the table of contents, the sitemaps, the widget and the
# plugin's script and style tags are PHP's. Exits 1 on any failure.
# E2E_VERBOSE=1 prints where each part differs.
import html
import http.cookiejar
import json
import os
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request

PHP, HS, SETUP, DOCKER, CONTAINER = sys.argv[1:6]
setup = json.load(open(SETUP))
HOST = PHP.split("://", 1)[1]

PARTS = {
    "toc": r'<div id="toc_container".*?</ul></div>\n',
    "sitemap": r'<div class="toc_sitemap(?:_posts_section)?">.*?(?=</div>\s*</div>)',
    "lists": r'<ul class="toc_sitemap_\w+_list">.*?</ul>',
    "widget": r'<(?:section|div|aside)\b[^<>]*\btoc_widget\b[^<>]*>(?:(?!</ul>).){0,200}?<ul class="toc_widget_list.*?</ul>(?=\s*(?:<div class="clear"></div>)?</(?:section|div|aside)>)',
    "tags": r"<(?:link|script|style)\b[^>]*\bid=[\"']toc-[^>]*>(?:(?<=<link)|[^<]*(?:</(?:script|style)>)?)",
    "anchors": r'<h[1-6][^>]*><span id="[^"]*">',
}


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


def client(base):
    opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()), NoRedirect())

    def request(path, data=None):
        body = urllib.parse.urlencode(data).encode() if data is not None else None
        req = urllib.request.Request(base + path, data=body, headers={"Host": HOST, "Referer": base + path})
        try:
            with opener.open(req) as r:
                return r.status, r.read().decode(), r.headers.get("Location", "")
        except urllib.error.HTTPError as e:
            return e.code, e.read().decode(), e.headers.get("Location", "")

    return request


visitor_php, visitor_hs = client(PHP), client(HS)
failed = []


def check(name, ok, detail=""):
    print("%-4s %s %s" % ("OK" if ok else "FAIL", name, detail))
    if not ok:
        failed.append(name)


def state(*args):
    "Runs e2e-state.php in the PHP container."
    return subprocess.run([DOCKER, "exec", "-w", "/var/www/html", CONTAINER, "php", "/tmp/toc-e2e.php", *args],
                          check=True, capture_output=True, text=True).stdout


def login(user):
    c = client(HS)
    c("/hs-login")
    status, _, _ = c("/hs-login", {"log": user, "pwd": "reference-only-password", "testcookie": "1"})
    check("login " + user, status == 302, str(status))
    return c


def plain(page):
    # HyScribe serves the package's files from its own folder.
    return page.replace("/plugins/hyscribe-toc-plus/", "/plugins/table-of-contents-plus/")


def parts(page):
    return {name: [m.group(0) for m in re.finditer(rx, page, re.S)] for name, rx in PARTS.items()}


def compare(label, path):
    ps, php, _ = visitor_php(path)
    hs_status, hs, _ = visitor_hs(path)
    hs = plain(hs)
    if "rest_route" in path:
        check("%s %s REST content" % (label, path), ps == hs_status == 200 and "toc_container" not in hs
              and json.loads(php)["content"]["rendered"] == json.loads(hs)["content"]["rendered"], "%d %d" % (ps, hs_status))
        return
    a, b = parts(php), parts(hs)
    diff = [n for n in PARTS if a[n] != b[n]]
    # A known difference: the widget's headings come from the post's content
    # with its shortcodes expanded, which an extension cannot ask for, so
    # headings only a shortcode prints are missing from the widget.
    known = diff == ["widget"] and "page_id=9208" in path and not b["widget"]
    if known:
        diff = []
        print("     known: no widget for headings only a shortcode prints, %s" % path)
    found = ",".join("%s:%d" % (n, len(a[n])) for n in PARTS if a[n])
    check("%s %s" % (label, path), ps == hs_status and not diff, "%d %d [%s] %s" % (ps, hs_status, found, " ".join(diff)))
    if diff and os.environ.get("E2E_VERBOSE"):
        for n in diff:
            x, y = "\n".join(a[n]), "\n".join(b[n])
            at = next((i for i in range(min(len(x), len(y))) if x[i] != y[i]), min(len(x), len(y)))
            print("  %s at %d\n    php %r\n    hs  %r" % (n, at, x[max(0, at - 80):at + 160], y[max(0, at - 80):at + 160]))


admin = login("admin")
status, plugins, _ = admin("/hs-admin/plugins")
link = re.search(r'href="([^"]*action=activate[^"]*plugin=table-of-contents-plus%2Ftoc\.php[^"]*)"', plugins)
check("activation link", bool(link), str(status))
status, _, _ = admin("/hs-admin/" + html.unescape(link.group(1)))
check("activate", status == 302, str(status))

for name in setup["states"]:
    state(name)
    for path in setup["pages"]:
        compare(name, path)


# The settings form's fields as a browser submits them.
def form_of(page):
    form = re.search(r'<form method="post" action="[^"]*options(?:\.php)?">(.*?)</form>', page, re.S)
    if not form:
        return None
    data = []
    for m in re.finditer(r'<input\b([^>]*)>|<select name="([^"]+)"[^>]*>(.*?)</select>', form.group(1), re.S):
        if m.group(2):
            picked = re.search(r'<option value="([^"]*)" selected', m.group(3))
            data.append((html.unescape(m.group(2)), html.unescape(picked.group(1))))
            continue
        attrs = {k: html.unescape(v if v else w) for k, v, w in re.findall(r"""(\w+)=(?:"([^"]*)"|'([^']*)')""", m.group(1))}
        if "name" not in attrs or attrs.get("type") == "submit" or attrs.get("type") == "checkbox" and "checked" not in attrs:
            continue
        data.append((attrs["name"], attrs.get("value", "")))
    return data


state("defaults")
screen = "/hs-admin/options-general?page=toc"
status, page, _ = admin(screen)
data = form_of(page)
check("settings page", status == 200 and data is not None, str(status))
status, menu, _ = admin("/hs-admin/")
check("menu link under Settings", "options-general?page=toc" in menu)
changed = [(k, "Saved title" if k == "toc-options[heading_text]" else "2" if k == "toc-options[position]" else v) for k, v in data]
status, _, location = admin("/hs-admin/options", changed)
check("save", status == 302 and "settings-updated=true" in location, "%d %s" % (status, location))
status, page, _ = admin("/hs-admin/" + location.split("/hs-admin/", 1)[-1])
check("page after save", status == 200 and "Settings saved." in page and 'value="Saved title"' in page, str(status))
saved = json.loads(state("option"))
check("saved option", saved.get("heading_text") == "Saved title" and saved.get("position") == 2 and saved.get("heading_levels") == [1, 2, 3, 4, 5, 6]
      and saved.get("smooth_scroll") is True, json.dumps(saved)[:200])
path = setup["pages"][1]
_, hs, _ = visitor_hs(path)
check("the save changes the page", '<p class="toc_title">Saved title</p>' in hs)
compare("saved", path)

editor = login("toc-editor")
status, page, _ = editor(screen)
check("editor refused the page", status == 403 and "toc-options[" not in page, str(status))
status, _, _ = editor("/hs-admin/options", [(k, "Editor was here" if k == "toc-options[heading_text]" else v) for k, v in data])
check("editor refused the save", status == 403 and json.loads(state("option")) == saved, str(status))

theme = os.environ.get("E2E_THEME")
if theme:
    # The Themes screen's activation approves what the theme's package asks.
    status, themes, _ = admin("/hs-admin/themes")
    link = re.search(r'"(?:[^"\\]*\\?/)?(themes(?:\.php)?\?action=activate[^"]*stylesheet=%s[^"]*)"' % theme, themes)
    if link:
        status, _, _ = admin("/hs-admin/" + html.unescape(link.group(1).replace("\\/", "/").replace("\\u0026", "&")))
    check("theme activated", bool(link) and status == 302, str(status))
    state("classic")
    # The pages only: a theme's port may not serve every template.
    pages = [p for p in setup["pages"] if "page_id=" in p]
    for name in ("defaults", "plain"):
        state(name)
        for path in pages:
            compare("classic " + name, path)
    _, page, _ = visitor_hs(pages[0])
    check("theme served", "/themes/%s/" % theme in page)
    check("widget shown", "toc_widget_list" in page)

print("failed: %d" % len(failed))
sys.exit(1 if failed else 0)
