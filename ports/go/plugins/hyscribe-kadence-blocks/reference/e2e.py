# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Pages of reference/pages.jsonl's documents as posts, with and without a
# stored palette: what Kadence Blocks adds to each, read from the page, the
# global variables' CSS as its SHA-256. Documents that need posts, filters or
# a right to left locale of their own are left out.
#   record <php url> <docker> <db>: PHP's pages into tests/golden/e2e.tsv.gz
#   compare <hyscribe url> <docker> <db>: activates the package as the
#     administrator, then compares HyScribe's pages with that file; prints
#     each difference and a count, exits 1 on any. E2E_GOT=<file> also
#     writes HyScribe's rows there.
# The posts are added (ids 9101 and up) and deleted after.
import gzip
import hashlib
import html.parser
import http.cookiejar
import json
import os
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request

MODE, BASE, DOCKER, DB = sys.argv[1:5]
HERE = os.path.dirname(os.path.abspath(__file__))
GOLDEN = os.path.join(HERE, "..", "tests", "golden", "e2e.tsv.gz")
HOST = "default-install.test"
PHP_OPTIONS = "active_plugins[]=kadence-blocks/kadence-blocks.php"
PALETTE = json.dumps({"palette": [
    {"color": "#3182CE", "name": "Brand Primary", "slug": "palette1"},
    {"color": "#ED8936", "name": "Complement", "slug": "palette10"},
    {"color": "#123456", "name": "Ink", "slug": "ink"},
], "override": False}, separators=(",", ":"))


def sql(query):
    r = subprocess.run([DOCKER, "exec", "-i", DB, "mariadb", "-N", "-r", "-uwordpress", "-preference-only", "wordpress"],
                       input=query.encode(), check=True, capture_output=True)
    return r.stdout.decode()


def quote(s):
    return "'" + s.replace("\\", "\\\\").replace("'", "\\'") + "'"


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


jar = http.cookiejar.CookieJar()
opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar), NoRedirect())


def get(path, data=None):
    req = urllib.request.Request(BASE + path, data=data)
    if MODE == "record":
        # The oracle's WP_HOME is its own address.
        req.add_header("X-HyScribe-Options", PHP_OPTIONS)
    else:
        req.add_header("Host", HOST)
    try:
        with opener.open(req) as r:
            return r.status, r.read().decode()
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()


class Content(html.parser.HTMLParser):
    """The post content's markup: the inside of its wp-block-post-content div."""

    def __init__(self, page):
        super().__init__(convert_charrefs=False)
        self.page, self.depth, self.start, self.end = page, 0, -1, -1
        self.lines = [0]
        for line in page.splitlines(keepends=True):
            self.lines.append(self.lines[-1] + len(line))
        self.feed(page)

    def where(self):
        line, col = self.getpos()
        return self.lines[line - 1] + col

    def handle_starttag(self, tag, attrs):
        if self.end >= 0 or tag != "div":
            return
        if self.start >= 0:
            self.depth += 1
        elif "wp-block-post-content" in (dict(attrs).get("class") or ""):
            self.start = self.where() + len(self.get_starttag_text())
            self.depth = 1

    def handle_endtag(self, tag):
        if self.start >= 0 and self.end < 0 and tag == "div":
            self.depth -= 1
            if self.depth == 0:
                self.end = self.where()

    def text(self):
        return self.page[self.start:self.end] if self.start >= 0 and self.end >= 0 else ""


def fragments(page):
    """What the plugin adds to a page, in the page's order."""
    found = []
    for pattern in (
        r"<style id='kadence[^']*-inline-css'>.*?</style>",
        r"<style id=\"kadence[^\"]*-inline-css\">.*?</style>",
        r"<style id=\"kadence_blocks_palette_css\">.*?</style>",
        r"<link rel='stylesheet' id='(?:kadence|kad-|jarallax)[^']*'[^>]*>",
        r"<link href=\"https://fonts\.googleapis\.com/[^\"]*\" rel=\"stylesheet\">",
        r"<script[^>]* id=\"(?:kadence|kad-|jarallax)[^\"]*\"[^>]*>.*?</script>",
        r"<script type=\"application/ld\+json\" class=\"kadence-faq-schema-graph[^\"]*\">.*?</script>",
    ):
        for m in re.finditer(pattern, page, re.S):
            found.append((m.start(), m.group(0)))
    out = []
    for _, f in sorted(found):
        if "kadence-blocks-global-variables-inline-css" in f:
            f = "global variables sha256:" + hashlib.sha256(f.encode()).hexdigest()
        out.append(f)
    return out


def norm(s):
    s = s.replace(BASE + "/", "http://%s/" % HOST)
    s = s.replace("/wp-content/plugins/kadence-blocks/", "/wp-content/plugins/hyscribe-kadence-blocks/")
    return s


# The accordion's and tabs' CSS is not ported, so the pages holding them
# lack those blocks' rules in kadence_blocks_css.
UNPORTED_CSS = ("page-faq", "page-faq-off", "page-faq-two", "page-unported")
# A style registered without a file prints a link to the package's folder on
# HyScribe 0.2.8, where PHP prints only the inline style.
EMPTY_LINK = re.compile(r"<link rel='stylesheet' id='[^']*' href='[^']*/wp-content/plugins/hyscribe-kadence-blocks/\?ver=[^']*' media='all' />(?:\\n)?")
CSS_INLINE = re.compile(r'<style id="kadence_blocks_css-inline-css">.*?</style>(?:\\n)?')


def known(name, fragments, php=False):
    """The fragments without the differences explained above."""
    if not php:
        fragments = EMPTY_LINK.sub("", fragments)
    if name.split(":", 1)[1] in UNPORTED_CSS:
        fragments = CSS_INLINE.sub("", fragments)
    return fragments


def field(s):
    return s.replace("\\", "\\\\").replace("\t", "\\t").replace("\n", "\\n").replace("\r", "\\r")


docs = [json.loads(line) for line in open(os.path.join(HERE, "pages.jsonl"), encoding="utf-8") if line.strip()]
docs = [d for d in docs if not ({"posts", "filters", "rtl"} & set(d))]
posts = []
for i, d in enumerate(docs):
    pid = 9101 + i
    posts.append((pid, d["id"]))
    sql("INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, guid, post_type) VALUES "
        "(%d, 1, '2026-12-01 10:00:00', '2026-12-01 10:00:00', %s, %s, '', 'publish', 'closed', 'closed', %s, '', '', '2026-12-01 10:00:00', '2026-12-01 10:00:00', '', %s, 'post');"
        % (pid, quote(d["doc"]), quote(d["id"]), quote("kb-" + d["id"]), quote("http://%s/?p=%d" % (HOST, pid))))
try:
    if MODE == "compare":
        get("/hs-login")
        status, _ = get("/hs-login", urllib.parse.urlencode({"log": "admin", "pwd": "reference-only-password", "testcookie": "1"}).encode())
        if status != 302:
            raise SystemExit("login: %d" % status)
        status, plugins = get("/hs-admin/plugins")
        link = re.search(r'href="([^"]*action=activate[^"]*plugin=kadence-blocks%2Fkadence-blocks\.php[^"]*)"', plugins)
        if not link:
            raise SystemExit("no activation link: %d" % status)
        status, _ = get("/hs-admin/" + link.group(1).replace("&amp;", "&"))
        print("activate", status)
        jar.clear()
    rows = []
    for state in ("none", "palette"):
        sql("DELETE FROM wp_options WHERE option_name = 'kadence_blocks_colors';")
        if state == "palette":
            sql("INSERT INTO wp_options (option_name, option_value, autoload) VALUES ('kadence_blocks_colors', %s, 'auto');" % quote(PALETTE))
        for pid, name in posts:
            if state == "none":
                # PHP stores the palette on a page view; each view here starts without it.
                sql("DELETE FROM wp_options WHERE option_name = 'kadence_blocks_colors';")
            status, page = get("/?p=%d" % pid)
            rows.append([state + ":" + name, str(status), "\n".join(fragments(page)), Content(page).text()])
    if MODE == "record":
        text = "".join("\t".join(field(norm(x)) for x in r) + "\n" for r in rows)
        with gzip.GzipFile(GOLDEN, "wb", mtime=0) as out:
            out.write(text.encode("utf-8"))
        print("recorded %d pages" % len(rows))
        sys.exit(0)
    if os.environ.get("E2E_GOT"):
        with open(os.environ["E2E_GOT"], "w", encoding="utf-8") as out:
            for r in rows:
                out.write("\t".join(field(norm(x)) for x in r) + "\n")
    want = {}
    for line in gzip.open(GOLDEN, "rt", encoding="utf-8"):
        cols = line.rstrip("\n").split("\t")
        want[cols[0]] = cols
    failures = 0
    for r in rows:
        got = [field(norm(x)) for x in r]
        w = want.get(r[0])
        if w is not None:
            got[2], w = known(r[0], got[2]), list(w)
            w[2] = known(r[0], w[2], php=True)
        for what, i in (("status", 1), ("fragments", 2), ("content", 3)):
            if w is None or got[i] != w[i]:
                failures += 1
                print("DIFF %s %s\n  got  %r\n  want %r" % (r[0], what, got[i][:3000], (w[i] if w else "")[:3000]))
    print("pages %d, differences %d" % (len(rows), failures))
    sys.exit(1 if failures else 0)
finally:
    sql("DELETE FROM wp_posts WHERE ID BETWEEN 9101 AND %d; DELETE FROM wp_options WHERE option_name = 'kadence_blocks_colors';" % (9100 + len(posts)))
