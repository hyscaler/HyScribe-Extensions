# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The comparisons of e2e.sh against a running HyScribe with the theme
# active: for each golden page whose state only mods and options make, the
# mods PHP read and the options are stored, and the theme's parts of the
# page (body classes, its inline CSS, and the body from the header to the
# last </footer>) are compared with PHP's. Prints a count and each
# difference's first lines; exits 1 on any.
import difflib
import json
import os
import re
import subprocess
import sys
import urllib.error
import urllib.request

BASE, HOST, PHP_BASE, FIXTURE, WORK, DOCKER, DB, NAME = sys.argv[1:9]
HERE = os.path.dirname(os.path.abspath(__file__))
GOLDEN = os.path.join(HERE, "..", "tests", "golden")
PAGES = os.environ.get("BH_PAGES")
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


def normalize(page):
    # As golden.sh and bh/fake_test.go take them out.
    page = re.sub(r' id="menu-item-[0-9]+"', "", page)
    page = re.sub(r'<ul id="menu-[^"]*"', '<ul id="menu-"', page)
    page = page.replace('sizes="auto, ', 'sizes="')
    return re.sub(r""" (?:loading|decoding|fetchpriority)=(["'])(?:lazy|async|high)\1""", "", page)


def parts(page):
    out = {}
    m = re.search(r'<body class="([^"]*)"', page)
    out["body"] = m.group(1) if m else None
    m = re.search(r"<style id='bloghash-styles-inline-css'[^>]*>(.*?)</style>", page, re.S)
    out["css"] = m.group(1) if m else None
    a = page.find(">", m.end()) if (m := re.search(r"<body ", page)) else -1
    b = page.rfind("</footer>")
    out["page"] = page[a + 1:b] if a >= 0 and b >= 0 else None
    return out


def fetch(url):
    req = urllib.request.Request(BASE + url, headers={"Host": HOST})
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, r.read().decode("utf-8", "surrogateescape")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", "surrogateescape")


rows = []
for name in ("pages-base.tsv.bz2",):
    out = subprocess.run([sys.executable, "-I", os.path.join(HERE, "compact.py"), "expand", os.path.join(GOLDEN, name)],
                         check=True, capture_output=True).stdout.decode("utf-8", "surrogateescape")
    for line in out.splitlines():
        c = line.split("\t")
        if c[0] == FIXTURE:
            rows.append(c)
pages = same = skipped = 0
differ = {}
for c in rows:
    variant, url = c[1], unescape(c[2])
    if os.environ.get("E2E_ONLY") not in (None, "", variant):
        continue
    state = variants.get(variant) or {}
    if state.get("filters") or state.get("meta") or state.get("types") or state.get("taxonomies"):
        skipped += 1
        continue
    php = unescape(c[4])
    if php.startswith("sha256:"):
        path = os.path.join(PAGES or "", re.sub(r"[^A-Za-z0-9]", "_", variant + url) + ".html")
        if not PAGES or not os.path.exists(path):
            skipped += 1
            continue
        php = open(path, encoding="utf-8", errors="surrogateescape").read()
    php = php.replace(PHP_BASE.replace("/", "\\/"), "http:\\/\\/" + HOST).replace(PHP_BASE, "http://" + HOST)
    facts = json.loads(unescape(c[3]))
    option("theme_mods_bloghash", facts["mods"])
    kept = {}
    for k, v in (state.get("options") or {}).items():
        was = sql("SELECT option_value FROM wp_options WHERE option_name = %s;" % quote(k))
        kept[k] = was[:-1] if was else None
        option(k, v)
    status, page = fetch(url)
    for k, v in kept.items():
        option(k, v)
    pages += 1
    want, got = parts(normalize(php)), parts(normalize(page))
    if status != (404 if "error404" in (want["body"] or "") else 200):
        differ.setdefault("status %d" % status, []).append((variant, url, "", ""))
        continue
    seen = False
    if os.environ.get("E2E_DUMP"):
        base = os.path.join(os.environ["E2E_DUMP"], re.sub(r"[^a-z0-9-]", "_", variant + url))
        with open(base + ".raw", "w", encoding="utf-8", errors="surrogateescape") as f:
            f.write(page)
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
        print("%d pages: %s: %s" % (len(cases), sig, " ".join(sorted({c[0] + " " + c[1] for c in cases}))))
        continue
    print("%d pages: %s\n    e.g. %s %s\n      PHP:  %s\n      host: %s" % (len(cases), sig, variant, url, w, g))
print("%s: %d of %d pages match PHP's theme parts (%d states left out: filters, post meta, registration arguments or no PHP page)" % (FIXTURE, same, pages, skipped))
sys.exit(1 if same != pages else 0)
