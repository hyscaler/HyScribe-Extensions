# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The comparisons of e2e.sh against a running HyScribe with the theme
# active: for each golden page whose state only mods and options make, the
# mods PHP read and the options are stored, and the theme's parts of the
# page (body classes, the dynamic CSS block, the custom style block, and
# everything from the skip link to the footer's end) are compared with PHP's.
# Prints a count and each difference's first lines; exits 1 on any.
import difflib
import gzip
import json
import os
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request

BASE, HOST, PHP_BASE, FIXTURE, WORK, DOCKER, DB, NAME, FULL = sys.argv[1:10]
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
    m = re.search(r"<style type='text/css' id='ascent-dynamic-css'>(.*?)</style>", page, re.S)
    out["css"] = m.group(1) if m else None
    m = re.search(r'    <style type="text/css">\n(.*?)</style>', page, re.S)
    out["style"] = m.group(1) if m else None
    a = page.find('<a class="skip-link')
    b = page.find("</footer><!-- close #colophon -->", a) if a >= 0 else -1
    out["page"] = page[a:b] if a >= 0 and b >= 0 else None
    return out


def fetch(url):
    req = urllib.request.Request(BASE + url, headers={"Host": HOST})
    try:
        with urllib.request.urlopen(req) as r:
            return r.status, r.read().decode("utf-8", "surrogateescape")
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode("utf-8", "surrogateescape")


def read(path):
    with gzip.open(path, "rt", encoding="utf-8", errors="surrogateescape") as f:
        return [c for c in (line.rstrip("\n").split("\t") for line in f) if c[0] == FIXTURE]


full = {}
for name in sorted(os.listdir(FULL)) if FULL else []:
    for c in read(os.path.join(FULL, name)):
        full[(c[1], c[2])] = c[4]
rows = []
for name in sorted(os.listdir(GOLDEN)):
    if name.startswith("pages-"):
        rows += read(os.path.join(GOLDEN, name))
pages = same = skipped = 0
part_same = {}
differ = {}
for c in rows:
    variant, url = c[1], unescape(c[2])
    state = variants.get(variant) or {}
    if c[4].startswith("sha256:"):
        c[4] = full.get((c[1], c[2]), c[4])
    if state.get("filters") or state.get("meta") or c[4].startswith("sha256:"):
        skipped += 1
        continue
    facts = json.loads(unescape(c[3]))
    php = unescape(c[4]).replace(PHP_BASE.replace("/", "\\/"), "http:\\/\\/" + HOST).replace(PHP_BASE, "http://" + HOST)
    php = php.replace(urllib.parse.quote(PHP_BASE, safe=""), urllib.parse.quote("http://" + HOST, safe=""))
    option("theme_mods_ascent", facts["mods"])
    kept = {}
    for k, v in (state.get("options") or {}).items():
        was = sql("SELECT option_value FROM wp_options WHERE option_name = %s;" % quote(k))
        kept[k] = was[:-1] if was else None
        option(k, v)
    status, page = fetch(url)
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
        part_same[k] = part_same.get(k, 0) + (want[k] == got[k])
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
print("%s: parts that match PHP's: %s" % (FIXTURE, ", ".join("%s %d" % kv for kv in part_same.items())))
print("%s: %d of %d pages match PHP's theme parts (%d left out: filters, post meta or no full page)" % (FIXTURE, same, pages, skipped))
sys.exit(1 if same != pages else 0)
