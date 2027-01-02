# SPDX-License-Identifier: GPL-3.0-only
#
# The plugin's tags on the post editor's page as the administrator: each
# <link>, <script> and <style> whose id names Stackable's handles, the
# stackable object on wp-blocks and the code editor's settings, in order,
# with its inline code, the site's address and the plugin's folder written
# alike, and the values the port answers otherwise (README) masked.
# "record" prints PHP's as tests/golden/editor-page.tsv; "compare" prints
# where HyScribe's differ and exits 1 when they do. Run by editor-e2e.sh:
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
# The welcome screens' script on the admin's menu, not ported (README).
LEFT_OUT = {"stk-documentation-set-target"}
OPEN = re.compile(r"<(link|script|style)\b[^>]*\bid=[\"']((?:ugb-|stk-|stackable)[^\"']*|wp-blocks-js-extra|code-editor-js-after|code-editor-css)[\"'][^>]*>")


def norm(s):
    host = re.escape(urllib.parse.urlsplit(BASE).netloc)
    s = re.sub(r"https?:(\\?/){2}(%s|default-install\.test)" % host, "%home%", s)
    # The nonces, and what the port answers otherwise: the global
    # stylesheet, and the design library's button, Premium's notices and
    # the image optimizer's offer, left out.
    s = re.sub(r'"nonce":"[0-9a-f]{10}"', '"nonce":"%nonce%"', s)
    s = re.sub(r'"wpGlobalStylesInlineCss":"(\\.|[^"\\])*"', '"wpGlobalStylesInlineCss":""', s)
    s = s.replace('"stackable_enable_design_library":true', '"stackable_enable_design_library":false').replace('"showProNotice":"1"', '"showProNotice":""')
    s = re.sub(r',"cimo":\{[^}]*\}', "", s)
    # hs-admin's addresses, without .php.
    s = re.sub(r"%home%(\\?/)hs-admin(\\?/)", r"%home%\1wp-admin\2", s)
    s = s.replace("wp-admin/admin?page=", "wp-admin/admin.php?page=").replace("wp-admin/admin-ajax\"", "wp-admin/admin-ajax.php\"")
    return s.replace("hyscribe-stackable", "stackable-ultimate-gutenberg-blocks").replace("&#038;", "&")


def once(body):
    """An inline style added again, as PHP's enqueue_block_assets adds the
    front end's after the editor's, printed once: the port adds it once.
    The source comment WordPress ends it with stays."""
    css, sep, source = body.rpartition("\n/*# sourceURL=")
    if not sep:
        css, source = body, ""
    for k in range(5, 1, -1):
        size = (len(css) - (k - 1)) // k
        if size > 0 and "\n".join([css[:size]] * k) == css:
            return css[:size] + sep + source
    return body


def tags(page):
    out = []
    for m in OPEN.finditer(page):
        kind, ident = m.group(1), m.group(2)
        if ident in LEFT_OUT:
            continue
        src = re.search(r"(?:src|href)=[\"']([^\"']*)", m.group(0))
        body = ""
        if kind != "link":
            body = page[m.end():page.index("</%s>" % kind, m.end())].strip()
            if kind == "style":
                body = once(body)
        out.append((ident, norm(src.group(1)) if src else "", norm(body).replace("\n", "\\n").replace("\t", "\\t")))
    return out


_, page = Client("admin").get(EDIT + "?post=205&action=edit")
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
