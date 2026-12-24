# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The comparisons of e2e.sh: each page of the setup in each state of the
# plugin's settings, from PHP and from HyScribe, as a visitor. A page
# matches when the whole page is PHP's; its parts match when the table of
# contents, the sticky toggle, the schema and the plugin's script and style
# tags and inline data are. A toggle's uniqid() and the plugin's folder are
# masked, and core's own differences (CORE) left out of the whole page. Prints each
# page's result and a count; exits 1 when a part differs.
# E2E_PAGES=<folder> keeps both answers of each page that differs,
# E2E_VERBOSE=1 prints where each part differs.
import hashlib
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
KEEP = os.environ.get("E2E_PAGES")

PARTS = {
    "toc": r'<div id="ez-toc-container".*?</nav></div>',
    "sticky": r'<div class="ez-toc-sticky.*?</nav>\s*</div>\s*</div>\s*</div>',
    "schema": r'<script type="application/ld\+json" class="ez-toc-schema-markup-output">.*?</script>',
    "tags": r"<link\b[^>]*\bid='eztoc[^>]*>|<(script|style)\b[^>]*\bid=[\"']eztoc[^>]*>.*?</\1>",
    "widget": r'<div class="widget ez-toc-widget-sticky">.*?</nav>',
}


def fetch(base, path):
    req = urllib.request.Request(base + path, headers={"Host": HOST})
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, r.read().decode()
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode()


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


def activate():
    opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()), NoRedirect())

    def get(path, data=None):
        req = urllib.request.Request(HS + path, data=data, headers={"Host": HOST})
        try:
            with opener.open(req) as r:
                return r.status, r.read().decode()
        except urllib.error.HTTPError as e:
            return e.code, e.read().decode()

    get("/hs-login")
    status, _ = get("/hs-login", urllib.parse.urlencode(
        {"log": "admin", "pwd": "reference-only-password", "testcookie": "1"}).encode())
    if status != 302:
        raise SystemExit("login: %d" % status)
    status, plugins = get("/hs-admin/plugins")
    link = re.search(r'href="([^"]*action=activate[^"]*plugin=easy-table-of-contents%2Feasy-table-of-contents\.php[^"]*)"', plugins)
    if not link:
        raise SystemExit("no activation link: %d" % status)
    status, _ = get("/hs-admin/" + link.group(1).replace("&amp;", "&"))
    print("activate", status)
    status, page = get("/hs-admin/admin?page=table-of-contents")
    fields = len(set(re.findall(r'name="ez-toc-settings\[([^\]]+)\]', page)))
    print("settings page", status, "with", fields, "settings")
    if status != 200 or not fields:
        failed.append(("admin", "settings page", [str(status)]))


# Core's own differences, the same with or without the plugin: HyScribe
# serves no XML-RPC, names itself as the generator and in the theme's
# credit line.
CORE = [
    (r'<link rel="EditURI" type="application/rsd\+xml" title="RSD" href="[^"]*" />\n', ""),
    (r'<meta name="generator" content="[^"]*" />', '<meta name="generator" />'),
    (r'<a href="https://github.com/hyscaler/HyScribe" rel="nofollow">HyScribe</a>', '<a href="https://wordpress.org" rel="nofollow">WordPress</a>'),
]
# Known differences, by part and the pages they are on (None for any):
# reported, not failed.
KNOWN = {
    "sticky": (None, "HyScribe 0.2.8 runs no extension's wp_footer on a block theme's page (its development branch does), so the sticky toggle is missing"),
    "schema": ("/?p=9109", "PHP's schema lists the headings of a password protected post, read past its password; the port's comes from the content as the host renders it, the password form, and lists none"),
}


def core(page):
    for rx, to in CORE:
        page = re.sub(rx, to, page)
    return page


def mask(page):
    return re.sub(r"toggle-item-(count-)?[0-9a-f]{13}", r"toggle-item-\1UNIQID", page)


def parts(page):
    return {name: [m.group(0) for m in re.finditer(rx, page, re.S)] for name, rx in PARTS.items()}


failed = []
activate()
seen_known = {}
pages = whole = reordered = same_parts = 0
for state in setup["states"]:
    subprocess.run([DOCKER, "exec", "-w", "/var/www/html", CONTAINER, "php", "/tmp/toc-e2e.php", state], check=True)
    for path in setup["pages"]:
        pages += 1
        ps, php = fetch(PHP, path)
        hs_status, hs = fetch(HS, path)
        # HyScribe serves the package's files from its own folder.
        php, hs = mask(php), mask(hs.replace("/plugins/hyscribe-table-of-contents/", "/plugins/easy-table-of-contents/"))
        a, b = parts(php), parts(hs)
        diff = [n for n in PARTS if a[n] != b[n]]
        if ps != hs_status:
            diff.append("status %d %d" % (ps, hs_status))
        same = core(php) == core(hs)
        known = [n for n in diff if n in KNOWN and KNOWN[n][0] in (None, path) and a[n] and not b[n]]
        diff = [n for n in diff if n not in known]
        for n in known:
            seen_known.setdefault(n, []).append(state + " " + path)
            # The part's absence is the page's only other difference.
            same = core(php).replace("".join(a[n]), "") == core(hs) or same
        # HyScribe prints an extension's styles after core's and its
        # footer scripts after the blocks', where PHP keeps the order they
        # were enqueued in while the block template rendered.
        order = not same and sorted(core(php).split("\n")) == sorted(core(hs).split("\n"))
        whole += same
        reordered += order
        same_parts += not diff
        digest = hashlib.sha256(php.encode()).hexdigest()[:12]
        found = ",".join("%s:%d" % (n, len(a[n])) for n in PARTS if a[n])
        print("%-5s %-9s %-26s whole %-5s %s [%s]%s" % ("OK" if not diff else "DIFF", state, path, "same" if same else "order" if order else "diff",
                                                        digest, found, (" " + ", ".join(diff)) if diff else (" known: " + ", ".join(known)) if known else ""))
        if diff and os.environ.get("E2E_VERBOSE"):
            for n in PARTS:
                for x, y in zip(a[n], b[n]):
                    if x != y:
                        at = next(i for i in range(min(len(x), len(y)) + 1) if i == min(len(x), len(y)) or x[i] != y[i])
                        print("  %s at %d\n    php %r\n    hs  %r" % (n, at, x[max(0, at - 80):at + 160], y[max(0, at - 80):at + 160]))
        if diff:
            failed.append((state, path, diff))
        if KEEP and (diff or not same):
            name = re.sub(r"[^A-Za-z0-9]+", "_", state + path)
            open(os.path.join(KEEP, name + ".php.html"), "w").write(php)
            open(os.path.join(KEEP, name + ".hs.html"), "w").write(hs)
print("%d pages: %d whole pages as PHP's but for core's own differences, %d more but for the order of the assets the block template enqueued, %d with the plugin's parts as PHP's"
      % (pages, whole, reordered, same_parts))
for n, which in seen_known.items():
    print("known, %s: %d pages (%s)" % (KNOWN[n][1], len(which), "; ".join(which)))
sys.exit(1 if failed else 0)
