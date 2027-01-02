# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The comparisons of e2e.sh against a running HyScribe with the package
# installed: activation, then every request of the golden in its state. A
# page renders when each of the plugin's blocks PHP printed is in it (both
# taken past core's content filters), its
# inline CSS is PHP's and the scripts PHP enqueued are there. Prints why
# each other page differs and a count; exits 1 when none renders.
# E2E_PAGES=<folder> keeps the pages HyScribe answered, E2E_VERBOSE=1
# prints each difference.
import gzip
import http.cookiejar
import json
import os
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request

BASE, DOCKER, DB = sys.argv[1:4]
HERE = os.path.dirname(os.path.abspath(__file__))
GOLDEN = os.path.join(HERE, "..", "tests", "golden", "pages.tsv.gz")
HOST = "default-install.test"
VERBOSE = os.environ.get("E2E_VERBOSE")
STATES = json.load(open(os.path.join(HERE, "states.json")))


def sql(query):
    subprocess.run([DOCKER, "exec", "-i", DB, "mariadb", "-uwordpress", "-preference-only", "wordpress"],
                   input=query.encode(), check=True, capture_output=True)


def quote(s):
    return "'" + s.replace("\\", "\\\\").replace("'", "\\'") + "'"


def serialize(v):
    if v is None:
        return "N;"
    if isinstance(v, bool):
        return "b:%d;" % v
    if isinstance(v, int):
        return "i:%d;" % v
    if isinstance(v, str):
        return 's:%d:"%s";' % (len(v.encode()), v)
    items = v.items() if isinstance(v, dict) else enumerate(v)
    out = ""
    for k, x in items:
        k = int(k) if isinstance(k, str) and re.fullmatch(r"-?[1-9][0-9]*|0", k) else k
        out += serialize(k) + serialize(x)
    return "a:%d:{%s}" % (len(v), out)


def set_options(options):
    for name in ("generateblocks", "widget_block", "generate_settings"):
        sql("DELETE FROM wp_options WHERE option_name = %s;" % quote(name))
        if name in options:
            sql("INSERT INTO wp_options (option_name, option_value, autoload) VALUES (%s, %s, 'auto');"
                % (quote(name), quote(serialize(options[name]))))
    # The fixture's theme, unless the state names another.
    for name in ("template", "stylesheet"):
        sql("UPDATE wp_options SET option_value = %s WHERE option_name = %s;"
            % (quote(options.get(name, "twentytwentyfive")), quote(name)))


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


class Client:
    def __init__(self):
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar), NoRedirect())

    def get(self, path, data=None):
        req = urllib.request.Request(BASE + path, data=data, headers={"Host": HOST})
        try:
            with self.opener.open(req) as r:
                return r.status, r.read().decode()
        except urllib.error.HTTPError as e:
            return e.code, e.read().decode()


def norm(s):
    # PHP's oracle answered as 127.0.0.1 on its own port.
    return re.sub(r"http://127\.0\.0\.1:[0-9]+", "http://" + HOST, s)


TYPOGRAPHY = {"&#8230;": "...", "&#8220;": '"', "&#8221;": '"', "&#8216;": "'", "&#8217;": "'", "&#8211;": "-",
              "&#8212;": "-", "&#038;": "&", "&amp;": "&"}


def content(s):
    # The golden holds each block as render_block left it; the page has it
    # after the_content's wptexturize() and wp_filter_content_tags().
    s = re.sub(r' (?:decoding="async"|loading="lazy"|fetchpriority="high")', "", s)
    for k, v in TYPOGRAPHY.items():
        s = s.replace(k, v)
    return s


admin = Client()
admin.get("/hs-login")
status, _ = admin.get("/hs-login", urllib.parse.urlencode(
    {"log": "admin", "pwd": "reference-only-password", "testcookie": "1"}).encode())
if status != 302:
    raise SystemExit("login: %d" % status)
status, plugins = admin.get("/hs-admin/plugins")
link = re.search(r'href="([^"]*action=activate[^"]*plugin=generateblocks%2Fplugin\.php[^"]*)"', plugins)
if not link:
    raise SystemExit("no activation link: %d" % status)
status, _ = admin.get("/hs-admin/" + link.group(1).replace("&amp;", "&"))
print("activate", status)

visitor = Client()
rendered, pages, reasons = 0, 0, {}
current = None
site_pages = {}
for line in gzip.open(GOLDEN, "rt"):
    state, path, record = line.rstrip("\n").split("\t")
    golden = json.loads(record)
    pages += 1
    options = STATES[state]
    if "_media_query" in options:
        reasons.setdefault("a filter of another plugin (generateblocks_media_query) sets the breakpoints", []).append(state + " " + path)
        continue
    if "template" in options and not os.environ.get("GP_HYX"):
        reasons.setdefault("GeneratePress's port is not installed (GP_HYX)", []).append(state + " " + path)
        continue
    if state != current:
        set_options(options)
        current = state
    # Added for their own requests, as golden.sh adds them.
    added = {"/?page_id=125": "long-page.py", "/?page_id=126": "site-pages.py"}.get(path)
    if added:
        sql(subprocess.run([sys.executable, "-I", os.path.join(HERE, added)], check=True,
                           capture_output=True, text=True).stdout)
    status, page = visitor.get(path)
    filtered = content(page)
    if state == "default" and path in ("/?page_id=126", "/?page_id=127"):
        site_pages[int(path.split("=")[1])] = golden
    if os.environ.get("E2E_PAGES"):
        name = re.sub(r"[^A-Za-z0-9]+", "_", state + path)
        with open(os.path.join(os.environ["E2E_PAGES"], name + ".html"), "w") as f:
            f.write(page)
    missing = []
    for block in golden["blocks"]:
        want = content(norm(block["output"]).strip())
        if want and want not in filtered:
            if VERBOSE:
                print("BLOCK %s %s\n  want %r" % (state, path, want[:600]))
            missing.append("%s %s" % (block["block"]["blockName"], block["block"]["attrs"].get("uniqueId", "")))
    css = re.search(r"<style id=[\"']generateblocks-inline-css[\"']>\n?(.*?)\n?</style>", page, re.S)
    # Core marks each inline style with its source.
    got_css = re.sub(r"\n/\*# sourceURL=generateblocks-inline-css \*/$", "", css.group(1)) if css else None
    if got_css != golden["css"]:
        missing.append("inline CSS")
        at = next((i for i, (a, b) in enumerate(zip(got_css or "", golden["css"] or "")) if a != b), 0)
        if VERBOSE:
            print("CSS %s %s at %d\n  got  %r\n  want %r" % (state, path, at, (got_css or "")[at:at + 200], (golden["css"] or "")[at:at + 200]))
    for handle in golden["scripts"]:
        if not re.search(r"<script[^>]* id=[\"']%s-js[\"']" % re.escape(handle), page):
            missing.append("script " + handle)
    if status == 200 and not missing:
        rendered += 1
        print("OK   %s %s" % (state, path))
        continue
    print("DIFF %s %s (%d): %s" % (state, path, status, ", ".join(missing)))
    reasons.setdefault("differs", []).append(state + " " + path)

# A REST collection of every page renders each one's content and excerpt in
# one request: the site's pages print the blocks PHP printed on their own.
status, body = visitor.get("/?rest_route=/wp/v2/pages&per_page=100&_fields=id,content,excerpt")
collection = {p["id"]: content(p["content"]["rendered"]) for p in json.loads(body)} if status == 200 else {}
missing = ["%d %s" % (pid, b["block"]["attrs"].get("uniqueId", "")) for pid, golden in sorted(site_pages.items())
           for b in golden["blocks"] if content(norm(b["output"]).strip()) not in collection.get(pid, "")]
rest = status == 200 and len(site_pages) == 2 and not missing
print("%s REST pages (%d, %d pages): %s" % ("OK  " if rest else "DIFF", status, len(collection), ", ".join(missing)))
set_options({})
print("%d of %d pages render as PHP's" % (rendered, pages))
for reason, which in reasons.items():
    print("%s: %d (%s)" % (reason, len(which), "; ".join(which)))
sys.exit(0 if rendered and rest else 1)
