# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The comparisons of e2e.sh against a running HyScribe with the package
# installed: the options activation stores, the chat, group, share and
# shortcode markup and the localized settings of each page case, the
# settings routes and the settings screen. Prints each difference and a
# count; exits 1 on any.
import gzip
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

BASE, HOME, DOCKER, DB = sys.argv[1:5]
HOST = urllib.parse.urlparse(HOME).netloc
HERE = os.path.dirname(os.path.abspath(__file__))
GOLDEN = os.path.join(HERE, "..", "tests", "golden")
NAMES = ["ht_ctc_chat_options", "ht_ctc_othersettings", "ht_ctc_plugin_details", "ht_ctc_admin_settings", "ht_ctc_code_blocks",
         "ht_ctc_cs_options", "ht_ctc_woo_options", "ht_ctc_group", "ht_ctc_share", "ht_ctc_switch", "ht_ctc_greetings_options",
         "ht_ctc_greetings_settings", "ht_ctc_greetings_1", "ht_ctc_greetings_2", "ht_ctc_s1", "ht_ctc_s2", "ht_ctc_s3", "ht_ctc_s3_1",
         "ht_ctc_s4", "ht_ctc_s5", "ht_ctc_s6", "ht_ctc_s7", "ht_ctc_s7_1", "ht_ctc_s8", "ht_ctc_s99", "ccw_options"]
failures, skipped, known = [], [], []
# What a case's PHP answer becomes where the host serves less than PHP, as
# in the Go test: get_the_archive_title() of a date archive.
DIVERGES = {"archive-date": ("Year: 2026", "Archives")}


def sql(query):
    r = subprocess.run([DOCKER, "exec", "-i", DB, "mariadb", "-N", "-r", "-uwordpress", "-preference-only", "wordpress"],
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
        return "d:%r;" % v
    if isinstance(v, str):
        return 's:%d:"%s";' % (len(v.encode()), v)
    items = enumerate(v) if isinstance(v, list) else v.items()
    out = []
    for k, x in items:
        key = k if isinstance(k, int) or not re.fullmatch(r"-?[1-9][0-9]*|0", k) else int(k)
        out.append(serialize(key) + serialize(x))
    return "a:%d:{%s}" % (len(out), "".join(out))


def unserialize(s):
    pos = 0
    data = s.encode()

    def val():
        nonlocal pos
        t = data[pos:pos + 1]
        if t == b"N":
            pos += 2
            return None
        if t in (b"i", b"b", b"d"):
            j = data.index(b";", pos)
            v = data[pos + 2:j]
            pos = j + 1
            return int(v) if t == b"i" else (v == b"1" if t == b"b" else float(v))
        if t == b"s":
            j = data.index(b":", pos + 2)
            n = int(data[pos + 2:j])
            v = data[j + 2:j + 2 + n]
            pos = j + 2 + n + 2
            return v.decode()
        if t == b"a":
            j = data.index(b":", pos + 2)
            n = int(data[pos + 2:j])
            pos = j + 2
            items = [(val(), val()) for _ in range(n)]
            pos += 1
            if all(k == i for i, (k, _) in enumerate(items)):
                return [v for _, v in items]
            return {str(k): v for k, v in items}
        raise ValueError("unserialize: %r" % t)
    return val()


def set_option(name, value):
    sql("DELETE FROM wp_options WHERE option_name = %s;" % quote(name) +
        ("" if value is None else " INSERT INTO wp_options (option_name, option_value, autoload) VALUES (%s, %s, 'off');" % (quote(name), quote(value))))


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


class Client:
    def __init__(self):
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar), NoRedirect())

    def get(self, path, agent="Mozilla/5.0 (X11; Linux x86_64)", data=None, headers=None):
        req = urllib.request.Request(BASE + path, data=data, headers={"Host": HOST, "User-Agent": agent, **(headers or {})})
        try:
            with self.opener.open(req) as r:
                return r.status, r.read().decode()
        except urllib.error.HTTPError as e:
            return e.code, e.read().decode()

    def login(self, user):
        self.get("/hs-login")
        form = urllib.parse.urlencode({"log": user, "pwd": "reference-only-password", "testcookie": "1"}).encode()
        status, _ = self.get("/hs-login", data=form)
        if status != 302:
            raise SystemExit("login as %s: %d" % (user, status))


def norm(s):
    # PHP's plugin folder and wp-admin's file names, as HyScribe serves them.
    for a, b in (("plugins/click-to-chat-for-whatsapp/", "plugins/hyscribe-click-to-chat/"),
                 ("wp-admin/admin-ajax.php", "hs-admin/admin-ajax"), ("wp-admin/upload.php", "hs-admin/upload"),
                 ("wp-admin/admin.php", "hs-admin/admin")):
        s = s.replace(a, b).replace(a.replace("/", "\\/"), b.replace("/", "\\/"))
    return s


def unnorm(s):
    """norm() undone, for what the goldens keep as hashes."""
    for a, b in (("plugins/click-to-chat-for-whatsapp/", "plugins/hyscribe-click-to-chat/"),
                 ("wp-admin/admin-ajax.php", "hs-admin/admin-ajax"), ("wp-admin/upload.php", "hs-admin/upload"),
                 ("wp-admin/admin.php", "hs-admin/admin"), ('action="options.php"', 'action="options"')):
        s = s.replace(b, a).replace(b.replace("/", "\\/"), a.replace("/", "\\/"))
    return s


def same(what, got, want):
    if got != want:
        failures.append(what)
        print("DIFF %s\n  got  %r\n  want %r" % (what, got[:2000] if isinstance(got, str) else got, want[:2000] if isinstance(want, str) else want))


def contains(what, html, want):
    want = norm(want)
    if want in html:
        return
    failures.append(what)
    # The longest start of the golden the page has, to show where it parts.
    lo, hi = 0, len(want)
    while lo < hi:
        mid = (lo + hi + 1) // 2
        if want[:mid] in html:
            lo = mid
        else:
            hi = mid - 1
    at = html.find(want[:lo])
    print("DIFF %s at %d of %d\n  got  %r\n  want %r" % (what, lo, len(want), html[at + lo - 80:at + lo + 200] if lo else "", want[max(0, lo - 80):lo + 200]))


admin = Client()
admin.login("admin")
status, plugins = admin.get("/hs-admin/plugins")
link = re.search(r'href="([^"]*action=activate[^"]*plugin=click-to-chat-for-whatsapp%2Fclick-to-chat\.php[^"]*)"', plugins)
if not link:
    raise SystemExit("no activation link: %d %s" % (status, re.findall(r'href="[^"]*activate[^"]*"', plugins)[:5] or plugins[:2000]))
status, _ = admin.get("/hs-admin/" + link.group(1).replace("&amp;", "&"))
print("activate", status)

cases = [json.loads(line) for line in gzip.open(os.path.join(GOLDEN, "cases.jsonl.gz"), "rt")]
activated = dict(row.split("\t", 1) for row in sql(
    "SELECT option_name, option_value FROM wp_options WHERE option_name LIKE 'ht\\_ctc\\_%';").splitlines())
stored = {name: unserialize(value) for name, value in activated.items()}
fresh = next(c for c in cases if c["name"] == "activate-fresh")
for name, value in fresh["out"]["activate"].items():
    got = stored.get(name)
    if name == "ht_ctc_plugin_details":
        # Its times are the clock's.
        got = {k: 0 if isinstance(v, int) else v for k, v in (got or {}).items()}
        value = {k: 0 if isinstance(v, int) else v for k, v in value.items()}
    same("activation " + name, json.dumps(got), json.dumps(value))


def state(options, store=False, head=False):
    """The case's options over what activation stored, as the oracle gives
    them; head moves the chat to wp_head."""
    options = options if isinstance(options, dict) else {}
    for name in ("permalink_structure", "posts_per_page"):
        if name in options:
            raise ValueError(name)
    for name in NAMES:
        value = options.get(name)
        if value is None and not store:
            value = stored.get(name)
        if head and name == "ht_ctc_othersettings":
            value = dict(value or {}, chat_load_hook="wp_head")
        set_option(name, None if value is None else serialize(value))


hook = None
pages = 0
for case in cases:
    c, out = case["case"], case["out"]
    name = case["name"]
    if c.get("activate") or c.get("store") or c.get("rtl") or c.get("posts") or any(isinstance(r, list) for r in c["run"]):
        continue
    try:
        state(c["options"])
    except ValueError as e:
        skipped.append("%s (%s)" % (name, e))
        continue
    for post, meta in (c.get("meta") or {}).items():
        for key, value in meta.items():
            sql("INSERT INTO wp_postmeta (post_id, meta_key, meta_value) VALUES (%d, %s, %s);" % (int(post), quote(key), quote(serialize(value))))
    codes = [r for r in c["run"] if r.startswith("[")]
    if codes:
        sql("UPDATE wp_posts SET post_content = %s WHERE ID = 1;" % quote("\n\n".join("<!-- wp:shortcode -->\n%s\n<!-- /wp:shortcode -->" % s for s in codes)))
    client = admin if c["user"] == 1 else Client()
    status, html = client.get(c["url"], c["agent"])
    if hook is None and "chat" in c["run"]:
        # A block theme's wp_footer is not fired to extensions in every
        # release: the chat is printed on wp_head then, as chat_load_hook
        # allows, which changes nothing else the plugin prints.
        hook = "wp_footer" if out["chat"] and out["chat"].strip()[:40] in html else "wp_head"
        print("chat on", hook)
    if hook == "wp_head" and "chat" in c["run"] and out.get("hook") != "wp_head":
        state(c["options"], head=True)
        status, html = client.get(c["url"], c["agent"])
    sql("DELETE FROM wp_postmeta WHERE post_id = 1 AND meta_key = 'ht_ctc_pagelevel';")
    pages += 1
    # Core adds this to the images of post content; the goldens ran the
    # shortcodes outside it.
    html = html.replace(' decoding="async"', "")
    if name in DIVERGES:
        a, b = DIVERGES[name]
        out = {k: v.replace(a, b) if isinstance(v, str) else v for k, v in out.items()}
    same("%s status" % name, status, 404 if name == "not-found" else 200)
    if "chat" in c["run"]:
        if out["chat"]:
            contains("%s chat" % name, html, out["chat"])
        elif "ht-ctc-chat" in html:
            failures.append("%s chat printed" % name)
        if isinstance(out.get("localize"), str):
            contains("%s localize" % name, html, out["localize"])
    for part in ("group", "share"):
        if part in c["run"] and hook == "wp_head":
            # Printed on wp_footer only, which a block theme's page does not
            # fire to extensions.
            known.append("%s %s" % (name, part))
        elif part in c["run"]:
            contains("%s %s" % (name, part), html, out[part])
    for i, code in enumerate(codes):
        contains("%s %s" % (name, code), html, out["shortcodes"][i])
    if "scripts" in c["run"]:
        for asset in out["scripts"]:
            contains("%s %s" % (name, asset[1]), html, asset[2].split("/wp-content/")[1])

# The settings routes, with the REST nonce of the administrator's session.
_, nonce = admin.get("/hs-admin/admin-ajax?action=rest-nonce")
rest = 0
for case in cases:
    c, out = case["case"], case["out"]
    if not any(isinstance(r, list) for r in c["run"]):
        continue
    if c.get("store"):
        state(c["options"], store=True)
    else:
        state(c["options"])
    client = admin if c["user"] == 1 else Client()
    # A visitor sends no nonce, as WordPress then checks none.
    headers = {"X-WP-Nonce": nonce} if c["user"] == 1 else {}
    for i, (method, route, params) in enumerate(r for r in c["run"] if isinstance(r, list)):
        if method == "GET":
            status, body = client.get("/?rest_route=" + urllib.parse.quote(route) + ("&" + urllib.parse.urlencode(params) if params else ""),
                                      headers=headers)
        else:
            status, body = client.get("/?rest_route=" + urllib.parse.quote(route), data=json.dumps(params).encode(),
                                      headers={**headers, "Content-Type": "application/json"})
        want = out["rest"][i]
        rest += 1
        same("%s %d status" % (case["name"], i), status, want["status"])
        try:
            got = json.loads(body)
        except ValueError:
            got = body
        same("%s %d body" % (case["name"], i), json.dumps(got, sort_keys=True), json.dumps(want["data"], sort_keys=True))
        for name, value in want["options"].items():
            if name == "ht_ctc_plugin_details":
                continue
            row = sql("SELECT option_value FROM wp_options WHERE option_name = %s;" % quote(name)).strip()
            same("%s %d option %s" % (case["name"], i, name), row or "false", serialize(value) if value is not False else "false")

# The settings screen as each state stored it: the page, its theme script
# and the localized data, nonces masked.
screens = 0
for line in gzip.open(os.path.join(GOLDEN, "admin.jsonl.gz"), "rt"):
    a = json.loads(line)
    state(a["options"])
    status, html = admin.get("/hs-admin/admin?page=click-to-chat")
    same("settings %s status" % a["state"], status, 200)
    html = unnorm(html)
    start = html.find('<svg style="display: none;" aria-hidden="true"')
    # The golden's length is in bytes.
    page = html[start:].encode()[:a["page"]["length"]].decode(errors="replace")
    if hashlib.sha256(page.encode()).hexdigest() != a["page"]["sha256"]:
        failures.append("settings %s page" % a["state"])
        print("DIFF settings %s page" % a["state"])
        if os.environ.get("CTC_E2E_DUMP"):
            with open(os.environ["CTC_E2E_DUMP"] + ".page-" + a["state"], "w") as f:
                f.write(page)
    contains("settings %s theme" % a["state"], html, a["theme"])
    m = re.search(r"var ht_ctc_admin_var = (\{.*?\});\n", html)
    data = m.group(1) if m else ""
    data = re.sub(r'"wprest_nonce":"[0-9a-f]+"', '"wprest_nonce":"%nonce:wp_rest%"', data)
    data = re.sub(r'"nonce":"[0-9a-f]+"', '"nonce":"%nonce:ht_ctc_admin_nonce%"', data)
    if hashlib.sha256(unnorm(data).encode()).hexdigest() != a["var"]["sha256"]:
        failures.append("settings %s data" % a["state"])
        if os.environ.get("CTC_E2E_DUMP"):
            with open(os.environ["CTC_E2E_DUMP"], "a") as f:
                f.write(a["state"] + "\t" + data + "\n")
        print("DIFF settings %s data" % a["state"])
    screens += 1

print("pages %d, routes %d, settings %d, skipped %s, not compared on a block theme %s, differences %d" % (pages, rest, screens, skipped, known, len(failures)))
sys.exit(1 if failures else 0)
