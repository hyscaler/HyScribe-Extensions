# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The comparisons of e2e.sh against a running HyScribe with the theme
# active: for each golden page whose state only mods and options make, the
# mods PHP read and the options are stored, and the theme's parts of the
# page (body classes, its inline CSS and fonts link, and everything from
# <div id="page"> to its end) are compared with PHP's. Then every published
# post is asked of both, as a visitor and as a returning commenter: the status
# and the comment form. Prints a count and each difference's first lines;
# exits 1 on any.
import difflib
import gzip
import hashlib
import json
import os
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request

BASE, HOST, PHP_BASE, FIXTURE, WORK, DOCKER, DB, NAME = sys.argv[1:9]
HERE = os.path.dirname(os.path.abspath(__file__))
GOLDEN = os.path.join(HERE, "..", "tests", "golden")
variants = json.load(open(os.path.join(WORK, "variants.json")))


def sql(query):
    r = subprocess.run([DOCKER, "exec", "-i", DB, "mariadb", "-N", "-r", "-uwordpress", "-preference-only", NAME],
                       input=query.encode(), check=True, capture_output=True)
    return r.stdout.decode()


def quote(s):
    return "'" + s.replace("\\", "\\\\").replace("'", "\\'") + "'"


def serialize(v):
    if v is None:
        return "N;"
    if isinstance(v, bool):
        return "b:%d;" % v
    if isinstance(v, int):
        return "i:%d;" % v
    if isinstance(v, float):
        return "d:%s;" % repr(v)
    if isinstance(v, str):
        return 's:%d:"%s";' % (len(v.encode()), v)
    items = list(enumerate(v)) if isinstance(v, list) else list(v.items())
    body = ""
    for k, x in items:
        body += serialize(int(k) if isinstance(k, int) or (isinstance(k, str) and re.fullmatch(r"-?[1-9][0-9]*|0", k)) else k) + serialize(x)
    return "a:%d:{%s}" % (len(items), body)


def option(name, value):
    if value is None:
        sql("DELETE FROM wp_options WHERE option_name = %s;" % quote(name))
        return
    text = value if isinstance(value, str) else serialize(value)
    sql("INSERT INTO wp_options (option_name, option_value, autoload) VALUES (%s, %s, 'auto') "
        "ON DUPLICATE KEY UPDATE option_value = VALUES(option_value);" % (quote(name), quote(text)))


def unescape(s):
    return re.sub(r"\\(.)", lambda m: {"t": "\t", "n": "\n", "r": "\r"}.get(m.group(1), m.group(1)), s)


def parts(page):
    out = {}
    m = re.search(r'<body class="([^"]*)"', page)
    out["body"] = m.group(1) if m else None
    m = re.search(r"<style id='inspiro-style-inline-css'>(.*?)</style>", page, re.S)
    out["css"] = m.group(1) if m else None
    m = re.search(r"<link rel='stylesheet' id='inspiro-google-fonts-css'[^>]*>", page)
    out["fonts"] = m.group(0) if m else None
    a, b = page.find('<div id="page" class="site">'), page.find("</div><!-- #page -->")
    out["page"] = page[a:b] if a >= 0 and b >= 0 else None
    return out


def fetch(url, base=BASE, headers=None):
    req = urllib.request.Request(base + url, headers=headers or {"Host": HOST})
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, r.read().decode("utf-8", "surrogateescape")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", "surrogateescape")


def cookie_header(site, cookies):
    cookie_hash = hashlib.md5(site.encode()).hexdigest()
    return "; ".join("%s_%s=%s" % (name, cookie_hash, urllib.parse.quote(value, safe="")) for name, value in cookies.items())


SITE = sql("SELECT option_value FROM wp_options WHERE option_name = 'siteurl';").rstrip("\n")


def localize(page):
    page = page.replace(urllib.parse.quote(PHP_BASE, safe=""), urllib.parse.quote("http://" + HOST, safe=""))
    return page.replace(PHP_BASE.replace("/", "\\/"), "http:\\/\\/" + HOST).replace(PHP_BASE, "http://" + HOST)


def respond(page):
    """The last comment form: comments.php's, after any form in the content."""
    page = page.split("<!--inspiro-facts ")[0]
    a, b = page.rfind('<div id="respond"'), page.rfind("</div><!-- #respond -->")
    return page[a:b] if a >= 0 and b >= 0 else ""


def singles():
    ids = sql("SELECT ID FROM wp_posts WHERE post_type = 'post' AND post_status = 'publish' ORDER BY ID;").split()
    forms = same = 0
    failed = []
    for cookies in ({}, variants["commenter"]["cookies"]):
        for post in ids:
            url = "/?p=" + post
            headers = {"Host": HOST}
            php_headers = {"X-HyScribe-Options": "template=inspiro&stylesheet=inspiro"}
            if cookies:
                headers["Cookie"] = cookie_header(SITE, cookies)
                php_headers["Cookie"] = cookie_header(PHP_BASE, cookies)
            status, page = fetch(url, headers=headers)
            php_status, php = fetch(url, PHP_BASE, php_headers)
            want, got = respond(localize(php)), respond(page)
            forms += bool(want)
            if status == 200 and php_status == 200 and want == got:
                same += 1
                continue
            failed.append("%s%s: status %d, PHP's %d" % (url, " commenter" if cookies else "", status, php_status))
            failed.extend(list(difflib.unified_diff(want.splitlines(), got.splitlines(), "PHP", "host", lineterm="", n=0))[:12])
    print("\n".join(failed[:60]))
    print("%s: %d of %d single post views answer 200 with PHP's comment form (%d with a form)" % (FIXTURE, same, 2 * len(ids), forms))
    return bool(ids) and same == 2 * len(ids)


rows = []
for name in ("pages-base.tsv.gz", "pages-random.tsv.gz"):
    with gzip.open(os.path.join(GOLDEN, name), "rt", encoding="utf-8", errors="surrogateescape") as f:
        for line in f:
            c = line.rstrip("\n").split("\t")
            if c[0] == FIXTURE:
                rows.append(c)
pages = same = skipped = 0
differ = {}
for c in rows:
    variant, url = c[1], unescape(c[2])
    state = variants.get(variant) or {}
    if state.get("filters") or state.get("meta"):
        skipped += 1
        continue
    facts = json.loads(unescape(c[3]))
    php = localize(unescape(c[4]))
    option("theme_mods_inspiro", facts["mods"])
    kept = {}
    for k, v in (state.get("options") or {}).items():
        was = sql("SELECT option_value FROM wp_options WHERE option_name = %s;" % quote(k))
        kept[k] = was[:-1] if was else None
        option(k, v)
    headers = {"Host": HOST}
    if state.get("cookies"):
        headers["Cookie"] = cookie_header(SITE, state["cookies"])
    status, page = fetch(url, headers=headers)
    for k, v in kept.items():
        option(k, v)
    pages += 1
    want, got = parts(php), parts(page)
    if status != (404 if "error404" in (want["body"] or "") else 200):
        differ.setdefault("status %d" % status, []).append((variant, url, "", ""))
        continue
    seen = False
    if os.environ.get("E2E_DUMP"):
        base = os.path.join(os.environ["E2E_DUMP"], re.sub(r"[^a-z0-9-]", "_", variant + url))
        for side, page_parts in (("php", want), ("host", got)):
            with open(base + "." + side, "w", encoding="utf-8", errors="surrogateescape") as f:
                f.write("\n".join("== %s\n%s" % kv for kv in page_parts.items()))
    for k in want:
        w, g = (want[k] or "").splitlines(), (got[k] or "").splitlines()
        if want[k] is None or got[k] is None:
            w, g = [str(want[k] is not None)], [str(got[k] is not None)]
        for op, i1, i2, j1, j2 in difflib.SequenceMatcher(None, w, g, autojunk=False).get_opcodes():
            if op == "equal":
                continue
            seen = True
            first = (w[i1] if i1 < i2 else g[j1] if j1 < j2 else "").strip()
            sig = k + ": " + re.sub(r"[0-9]+", "N", first)[:100]
            differ.setdefault(sig, []).append((variant, url, "\n".join(w[i1:i2])[:300], "\n".join(g[j1:j2])[:300]))
    same += not seen
for sig, cases in sorted(differ.items(), key=lambda x: -len(x[1])):
    variant, url, w, g = cases[0]
    if sig.startswith("status"):
        print("%d pages: %s: %s" % (len(cases), sig, " ".join(sorted({c[1] for c in cases}))))
        continue
    print("%d pages: %s\n    e.g. %s %s\n      PHP:  %s\n      host: %s" % (len(cases), sig, variant, url, w, g))
print("%s: %d of %d pages match PHP's theme parts (%d states left out: filters or post meta)" % (FIXTURE, same, pages, skipped))
posts = singles()
sys.exit(1 if same != pages or not posts else 0)
