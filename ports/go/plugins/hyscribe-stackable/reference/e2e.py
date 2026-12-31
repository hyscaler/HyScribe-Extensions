# SPDX-License-Identifier: GPL-3.0-only
#
# The comparisons of e2e.sh: each state's pages as PHP answers them with
# Stackable active, then as HyScribe answers them with the package active,
# and the optimized CSS meta the port saves through the REST API against
# what Stackable computes from the same saved content. Prints each
# difference and the counts; exits 1 on any.
import http.cookiejar
import json
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request

HS, PHP, HOST, PAGES, DOCKER, NAME, DB = sys.argv[1:8]
# Classic themes the release does not hold.
SKIP = {"tt1", "hello"}
WP = "/var/www/html"
SLUG = "stackable-ultimate-gutenberg-blocks"
pages = [line.split() for line in open(PAGES) if line.strip()]
failures = []
compared = 0


def php(*args, stdin=None):
    r = subprocess.run([DOCKER, "exec", "-i", "-w", WP, NAME, "php", *args], input=stdin, check=True, capture_output=True)
    return r.stdout.decode()


def sql(query):
    r = subprocess.run([DOCKER, "exec", "-i", DB, "mariadb", "-N", "-r", "-uwordpress", "-preference-only", "wordpress"],
                       input=query.encode(), check=True, capture_output=True)
    return r.stdout.decode()


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


class Client:
    def __init__(self, base):
        self.base = base
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar), NoRedirect())

    def get(self, path, agent="", data=None, headers=None):
        req = urllib.request.Request(self.base + path, data=data, headers={"Host": HOST, "User-Agent": agent, **(headers or {})})
        try:
            with self.opener.open(req) as r:
                return r.status, r.read().decode()
        except urllib.error.HTTPError as e:
            return e.code, e.read().decode()


OURS = re.compile(r"""\bid=['"](?:ugb|stk|stackable)[^'"]*['"]""")


def extract(html, origin):
    """The parts of a page Stackable prints: its tags in the head and the
    footer, its block styles, schemas and variables, the body's classes of
    its own and the page's main content."""
    html = html.replace(origin, "%home%").replace(origin.replace("/", "\\/"), "%home%")
    html = html.replace("/wp-content/plugins/" + SLUG + "/", "/wp-content/plugins/hyscribe-stackable/")
    # A block saved with another block's unique id gets a random one.
    for unique in set(re.findall(r'data-block-id="([a-z0-9]{7})"', html)) - KNOWN:
        html = html.replace(unique, "%id%")
    tags = []
    for m in re.finditer(r"<(script|style)\b([^>]*)>(.*?)</\1>|<link\b[^>]*>", html, re.S):
        if OURS.search(m.group(0)) or "stk-block-styles" in m.group(0) or "application/ld+json" in m.group(0) \
                or (m.group(1) == "script" and m.group(3).startswith("stackable = ")):
            tags.append(m.group(0))
    body = re.search(r"<body[^>]*class=\"([^\"]*)\"", html)
    classes = sorted(c for c in (body.group(1).split() if body else []) if c.startswith(("stk", "stackable", "ugb")))
    main = re.search(r"<main\b.*?</main>", html, re.S)
    return {"tags": sorted(tags), "classes": classes, "main": main.group(0) if main else ""}


def same(what, got, want):
    global compared
    compared += 1
    if got == want:
        return
    failures.append(what)
    if isinstance(got, str) and isinstance(want, str):
        at = next((i for i, (a, b) in enumerate(zip(got, want)) if a != b), min(len(got), len(want)))
        got, want = got[max(0, at - 200):at + 600], want[max(0, at - 200):at + 600]
    elif isinstance(got, list) and isinstance(want, list):
        got, want = sorted(set(got) - set(want)), sorted(set(want) - set(got))
    print("DIFF %s\n  got  %r\n  want %r" % (what, got, want))


# What v0.2.8 does not do yet, counted apart: wp_footer is not fired on a
# block theme's pages (hyscaler/HyScribe#81), so the Google Fonts link,
# the schemas and the script variables Stackable prints there are missing
# (counted only where they are: v0.2.9 and later print them);
# a style registered without a file prints a link to the package's folder;
# a featured image's loading attributes are not counted from the content
# around the Posts block; a post's local date is not served, so the port
# rebuilds it from the GMT one in the zone now, which differs from the one
# stored once the zone changed (the zone state).
gaps = {"footer": 0, "no-file": 0, "loading": 0, "date": 0}


def times(html):
    return re.sub(r'<time datetime="[^"]*">', '<time datetime="%date%">', html)


def loading(html):
    """The featured images with their loading attributes taken out."""
    def strip(m):
        tag = re.sub(r' (?:decoding|loading|fetchpriority)="[^"]*"', "", m.group(0))
        return tag.replace('sizes="auto, ', 'sizes="')
    return re.sub(r'<img [^>]*wp-post-image[^>]*>', strip, html)


def footer_only(tag):
    return "stackable-google-fonts-css" in tag or "application/ld+json" in tag or tag.startswith("<script>stackable = ")


def no_file(tag):
    return re.search(r"href='%home%/wp-content/plugins/hyscribe-stackable/\?ver=", tag) is not None


# The unique ids the fixture pages save: any other is a random one.
KNOWN = set(re.findall(r'"uniqueId":"([a-z0-9]{7})"', sql("SELECT post_content FROM wp_posts WHERE post_type IN ('post', 'page');")))
states = php("-r", '$s = require "/tmp/stk-states.php"; echo implode( " ", array_keys( $s ) );').split()
states = [s for s in states if s not in SKIP]
want = {}
oracle = Client(PHP)
for state in states:
    ua = php("/tmp/stk-state.php", state)
    for page, pid in pages:
        status, html = oracle.get("/?page_id=" + pid, ua)
        want[state, page] = (status, extract(html, PHP))
php("-r", 'require "wp-load.php"; require_once ABSPATH . "wp-admin/includes/plugin.php"; deactivate_plugins( "%s/plugin.php" );' % SLUG)

HOME = sql("SELECT option_value FROM wp_options WHERE option_name = 'home';").strip()
admin = Client(HS)
admin.get("/hs-login")
status, _ = admin.get("/hs-login", data=urllib.parse.urlencode({"log": "admin", "pwd": "reference-only-password", "testcookie": "1"}).encode())
if status != 302:
    raise SystemExit("login: %d" % status)
status, plugins = admin.get("/hs-admin/plugins")
link = re.search(r'href="([^"]*action=activate[^"]*plugin=%s%%2Fplugin\.php[^"]*)"' % SLUG, plugins)
if not link:
    raise SystemExit("no activation link: %d" % status)
status, _ = admin.get("/hs-admin/" + link.group(1).replace("&amp;", "&"))
print("activate", status)

visitor = Client(HS)
for state in states:
    ua = php("/tmp/stk-state.php", state)
    for page, pid in pages:
        status, html = visitor.get("/?page_id=" + pid, ua)
        got = extract(html, HOME)
        wstatus, wanted = want[state, page]
        same("%s %s status" % (state, page), status, wstatus)
        missing = [t for t in wanted["tags"] if footer_only(t) and t not in got["tags"]]
        extra = [t for t in got["tags"] if no_file(t)]
        gaps["footer"] += len(missing)
        gaps["no-file"] += len(extra)
        got["tags"] = [t for t in got["tags"] if not no_file(t)]
        wanted = dict(wanted, tags=[t for t in wanted["tags"] if t not in missing])
        if got["main"] != wanted["main"] and loading(got["main"]) == loading(wanted["main"]):
            gaps["loading"] += 1
            got["main"] = wanted["main"]
        if state == "zone" and got["main"] != wanted["main"] and times(loading(got["main"])) == times(loading(wanted["main"])):
            gaps["date"] += 1
            got["main"] = wanted["main"]
        for part in ("tags", "classes", "main"):
            same("%s %s %s" % (state, page, part), got[part], wanted[part])
php("/tmp/stk-state.php", "default")

# The save: the port's save_post against Stackable's own over the content
# HyScribe saved.
status, nonce = admin.get("/hs-admin/admin-ajax?action=rest-nonce")
saved = 0
for page, pid in pages:
    kind, content = sql("SELECT post_type, post_content FROM wp_posts WHERE ID = %d;" % int(pid)).split("\t", 1)
    route = {"page": "pages", "post": "posts"}[kind]
    sql("DELETE FROM wp_postmeta WHERE post_id = %d AND meta_key LIKE 'stackable\\_optimized\\_css%%';" % int(pid))
    body = json.dumps({"content": content.rstrip("\n")}).encode()
    status, _ = admin.get("/?rest_route=/wp/v2/%s/%s" % (route, pid), data=body,
                          headers={"Content-Type": "application/json", "X-WP-Nonce": nonce.strip()})
    same("save %s status" % page, status, 200)
    got = sql("SELECT meta_key, meta_value FROM wp_postmeta WHERE post_id = %d AND meta_key LIKE 'stackable\\_optimized\\_css%%' ORDER BY meta_key;" % int(pid))
    expected = php("-r", """require "wp-load.php"; require_once WP_PLUGIN_DIR . "/%s/src/css-optimize.php";
$post = get_post( %d ); $styles = array(); Stackable_CSS_Optimize::parse_blocks( parse_blocks( $post->post_content ), $styles );
$only = array(); foreach ( $styles as $b ) { foreach ( $b as $s ) { $only[] = $s[1]; } }
if ( $post->post_content !== '' ) { echo "stackable_optimized_css\\t", count( $only ) ? Stackable_CSS_Optimize::generate_css( $only ) : '', "\\n", "stackable_optimized_css_raw\\t", maybe_serialize( $styles ), "\\n"; }""" % (SLUG, int(pid)))
    same("save %s meta" % page, got, expected)
    saved += 1

status, _ = visitor.get("/wp-content/plugins/hyscribe-stackable/dist/frontend_blocks.css")
print("the package's stylesheet answers", status)
print("%d comparisons over %d states, %d pages and %d saves; %d differ" % (compared, len(states), len(pages), saved, len(failures)))
print("left out as host gaps: %d tags PHP prints in wp_footer, %d links of styles without a file, %d pages whose featured images differ only in their"
      " loading attributes, %d pages whose post dates differ only in the hour after the zone changed" % (gaps["footer"], gaps["no-file"], gaps["loading"], gaps["date"]))
sys.exit(1 if failures else 0)
