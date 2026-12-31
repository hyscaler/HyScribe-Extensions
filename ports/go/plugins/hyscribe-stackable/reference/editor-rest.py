# SPDX-License-Identifier: GPL-3.0-only
#
# The editor's routes of stackable/v3 as the administrator, an editor and a
# visitor: each case below answered, its status and JSON, the options of a
# case's SQL stored first and taken out after it. "record" prints PHP's
# answers as tests/golden/editor-rest.tsv; "compare" prints each row
# HyScribe answers otherwise and exits 1 when one differs. Run by
# editor-e2e.sh:
#   editor-rest.py <base URL> <php|hs> <docker> <db container> record|compare [golden]
import http.cookiejar
import json
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request

BASE, FLAVOR, DOCKER, DB, MODE = sys.argv[1:6]
LOGIN = "/wp-login.php" if FLAVOR == "php" else "/hs-login"
AJAX = "/wp-admin/admin-ajax.php" if FLAVOR == "php" else "/hs-admin/admin-ajax"
NS = "/stackable/v3"
STORED = """INSERT INTO wp_options (option_name, option_value, autoload) VALUES
('stackable_block_states', 'a:2:{s:14:"stackable/text";i:2;s:13:"stackable/map";s:1:"x";}', 'off'),
('stackable_global_colors', 'a:1:{i:0;a:1:{i:0;a:4:{s:4:"name";s:5:"Brand";s:4:"slug";s:22:"stk-global-color-brand";s:5:"color";s:7:"#0055aa";s:3:"rgb";s:10:"0, 85, 170";}}}', 'off'),
('stackable_enable_design_library', '', 'off'),
('stackable_guided_tour_states', 'blocks, design-library', 'off'),
('stackable_v2_frontend_detector_counter', '3', 'off');"""
CASES = [
    ("settings", "/settings", ""),
    ("settings-stored", "/settings", STORED),
    ("theme-fonts", "/get_theme_fonts", ""),
]
OPTIONS = ("stackable_block_states", "stackable_global_colors", "stackable_enable_design_library",
           "stackable_guided_tour_states", "stackable_v2_frontend_detector_counter")


def sql(query):
    out = subprocess.run([DOCKER, "exec", "-i", DB, "mariadb", "-uwordpress", "-preference-only", "wordpress", "-N"],
                         input=query.encode(), check=True, capture_output=True)
    return out.stdout.decode().strip()


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


class Client:
    def __init__(self, user):
        self.jar = http.cookiejar.CookieJar()
        self.op = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar), NoRedirect)
        self.nonce = None
        if user:
            self.get(LOGIN)
            form = urllib.parse.urlencode({"log": user, "pwd": "reference-only-password", "testcookie": "1"})
            status, _ = self.get(LOGIN, form.encode())
            if status != 302:
                raise SystemExit("login as %s: %d" % (user, status))
            status, self.nonce = self.get(AJAX + "?action=rest-nonce")
            if status != 200 or not re.fullmatch(r"[0-9a-f]{10}", self.nonce):
                raise SystemExit("rest-nonce as %s: %d %.200s" % (user, status, self.nonce))

    def get(self, path, data=None, headers=None):
        req = urllib.request.Request(BASE + path, data=data, headers=headers or {})
        try:
            r = self.op.open(req)
        except urllib.error.HTTPError as e:
            r = e
        return r.code, r.read().decode("utf-8", "replace")


def answer(client, route):
    headers = {}
    if client.nonce:
        headers["X-WP-Nonce"] = client.nonce
    status, text = client.get("/?rest_route=" + urllib.parse.quote(NS + route), None, headers)
    try:
        value = json.loads(text)
    except ValueError:
        value = text[:200]
    return status, value


def reset():
    sql("DELETE FROM wp_options WHERE option_name IN (%s);" % ", ".join("'%s'" % o for o in OPTIONS))


def rows():
    sql("""INSERT INTO wp_users (user_login, user_pass, user_nicename, user_email, user_registered, display_name)
  SELECT 'stk-editor', user_pass, 'stk-editor', 'stk-editor@example.test', user_registered, 'stk-editor' FROM wp_users WHERE ID = 1;
INSERT INTO wp_usermeta (user_id, meta_key, meta_value)
  SELECT ID, 'wp_capabilities', 'a:1:{s:6:"editor";b:1;}' FROM wp_users WHERE user_login = 'stk-editor';
INSERT INTO wp_usermeta (user_id, meta_key, meta_value)
  SELECT ID, 'wp_user_level', '7' FROM wp_users WHERE user_login = 'stk-editor';""")
    out = []
    try:
        for role, user in (("admin", "admin"), ("editor", "stk-editor"), ("visitor", None)):
            client = Client(user)
            for name, route, stored in CASES:
                reset()
                if stored:
                    sql(stored)
                status, value = answer(client, route)
                out.append((role, name, str(status), json.dumps(value, sort_keys=True)))
    finally:
        reset()
        sql("DELETE u, m FROM wp_users u LEFT JOIN wp_usermeta m ON m.user_id = u.ID WHERE u.user_login = 'stk-editor';")
    return out


def norm(s):
    # The site's address.
    return re.sub(r"https?:(\\\\?/){2}[^/\\\"]+", "%home%", s)


got = [tuple(norm(c) for c in r) for r in rows()]
if MODE == "record":
    for r in got:
        print("\t".join(r))
    sys.exit(0)
want = [tuple(line.rstrip("\n").split("\t")) for line in open(sys.argv[6])]
bad = 0
for g, w in zip(got, want):
    if g != w:
        bad += 1
        print("%s %s:\n  PHP:      %s\n  HyScribe: %s" % (w[0], w[1], " | ".join(w[2:])[:900], " | ".join(g[2:])[:900]))
if len(got) != len(want):
    bad += 1
print("%d of %d differ" % (bad, len(want)))
sys.exit(1 if bad else 0)
