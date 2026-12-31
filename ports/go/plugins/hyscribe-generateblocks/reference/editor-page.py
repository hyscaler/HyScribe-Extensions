# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The plugin's tags on the post editor's page as the administrator: each
# <link>, <script> and <style> whose id names generateblocks, in order,
# with its inline code, the site's address and the plugin's folder written
# alike. "record" prints PHP's as tests/golden/editor-page.tsv; "compare"
# prints where HyScribe's differ and exits 1 when they do, the tags of
# LEFT_OUT and ADDED aside. Run by editor-e2e.sh:
#   editor-page.py <base URL> <php|hs> record|compare [golden]
import http.cookiejar
import os
import re
import sys
import urllib.error
import urllib.parse
import urllib.request

BASE, FLAVOR, MODE = sys.argv[1:4]
GOLDEN = sys.argv[4] if len(sys.argv) > 4 else ""
here = os.path.dirname(os.path.abspath(__file__))
# The login client of editor-rest.py.
shared = open(os.path.join(here, "editor-rest.py")).read()
exec(shared[shared.index("class NoRedirect"):shared.index("def answer(")].replace("AJAX + ", "AJAX_PATH + "))
LOGIN = "/wp-login.php" if FLAVOR == "php" else "/hs-login"
AJAX_PATH = "/wp-admin/admin-ajax.php" if FLAVOR == "php" else "/hs-admin/admin-ajax"
EDIT = "/wp-admin/post.php" if FLAVOR == "php" else "/hs-admin/post"
# The pattern library and the dashboard's style, which the port leaves out
# (README).
LEFT_OUT = re.compile(r"generateblocks-(pattern-library|dashboard-global)")
# What the port adds where HyScribe fires no block_editor_settings_all or
# block_categories_all and shows no onboarding meta (README): the editor's
# styles, the category and the meta.
ADDED = {"generateblocks-editor-settings-css", "generateblocks-editor-settings-inline-css",
         "generateblocks-text-editor-script-js-before", "generateblocks-js-before"}
OPEN = re.compile(r"<(link|script|style)\b[^>]*\bid=[\"']([^\"']*generateblocks[^\"']*)[\"'][^>]*>")


def norm(s):
    host = re.escape(urllib.parse.urlsplit(BASE).netloc)
    s = re.sub(r"https?:(\\?/){2}(%s|default-install\.test)" % host, "%home%", s)
    # The oracle's site filters the excerpt's length, which HyScribe's does not.
    s = re.sub(r'"excerptLength":"\d+"', '"excerptLength":"%length%"', s)
    return s.replace("hyscribe-generateblocks", "generateblocks").replace("&#038;", "&")


def tags(page):
    out = []
    for m in OPEN.finditer(page):
        kind, ident = m.group(1), m.group(2)
        if LEFT_OUT.search(ident) or ident in ADDED:
            continue
        src = re.search(r"(?:src|href)=[\"']([^\"']*)", m.group(0))
        body = ""
        if kind != "link":
            body = page[m.end():page.index("</%s>" % kind, m.end())].strip()
        out.append((ident, norm(src.group(1)) if src else "", norm(body).replace("\n", "\\n").replace("\t", "\\t")))
    return out


_, page = Client("admin").get(EDIT + "?post=105&action=edit")
got = tags(page)
if MODE == "record":
    for row in got:
        print("\t".join(row))
    sys.exit(0)
want = [tuple(line.rstrip("\n").split("\t")) for line in open(GOLDEN)]
bad = 0
for i in range(max(len(got), len(want))):
    g = got[i] if i < len(got) else ("", "", "")
    w = want[i] if i < len(want) else ("", "", "")
    if g != w:
        bad += 1
        at = next((j for j in range(min(len(g[2]), len(w[2]))) if g[2][j] != w[2][j]), 0)
        print("%d at %d: %s" % (i, at, w[2][max(0, at - 150):at + 150]))
        print("%d:\n  PHP:      %s\n  HyScribe: %s" % (i, " | ".join(w)[:700], " | ".join(g)[:700]))
print("%d of %d tags differ" % (bad, len(want)))
sys.exit(1 if bad else 0)
