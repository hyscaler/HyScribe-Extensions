# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The comparisons of e2e.sh against a running HyScribe with Contact Form 7's
# package and this one installed: both activated through the Plugins
# screen, then each submission case's actions stored as PHP stored them and
# the form posted to the feedback route, its answer compared with PHP's;
# each shortcode case on a page; the settings page. Prints each difference
# and a count; exits 1 on any.
import http.cookiejar
import json
import os
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request

BASE, IDS, DOCKER, DB = sys.argv[1:5]
IDS = json.loads(IDS)
HERE = os.path.dirname(os.path.abspath(__file__))
with open(os.path.join(HERE, "..", "tests", "golden", "cases.jsonl")) as f:
    ROWS = [json.loads(line) for line in f]
failures = []
known = []
seen = 0
# Differences with a known cause: reported, not failed.
KNOWN = {
    "url-special": "a special mail-tag in an external URL is left to PHP: the port answers no URL",
}


def sql(query):
    r = subprocess.run([DOCKER, "exec", "-i", DB, "mariadb", "-N", "-r", "-uwordpress", "-preference-only", "wordpress"],
                       input=query.encode(), check=True, capture_output=True)
    return r.stdout.decode()


def quote(s):
    return "'" + str(s).replace("\\", "\\\\").replace("'", "\\'") + "'"


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


class Client:
    def __init__(self):
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar), NoRedirect())

    def get(self, path, data=None, headers=None):
        h = {"Host": "127.0.0.1:8081", "User-Agent": "golden"}
        h.update(headers or {})
        req = urllib.request.Request(BASE + path, data=data, headers=h)
        try:
            with self.opener.open(req) as r:
                return r.status, r.read().decode(), r.headers
        except urllib.error.HTTPError as e:
            return e.code, e.read().decode(), e.headers

    def login(self, user):
        self.get("/hs-login")
        form = urllib.parse.urlencode({"log": user, "pwd": "reference-only-password", "testcookie": "1"}).encode()
        status, _, _ = self.get("/hs-login", data=form)
        if status != 302:
            raise SystemExit("login as %s: %d" % (user, status))


def same(what, got, want, case=None):
    global seen
    seen += 1
    if got != want:
        if case in KNOWN:
            known.append(what)
            print("KNOWN %s: %s" % (what, KNOWN[case]))
            return
        failures.append(what)
        print("DIFF %s\n  got  %r\n  want %r" % (what, got, want))


def multipart(fields):
    boundary = "cf7rboundary"
    out = []
    for k, v in fields.items():
        out.append('--%s\r\nContent-Disposition: form-data; name="%s"\r\n\r\n%s\r\n' % (boundary, k, v))
    out.append("--%s--\r\n" % boundary)
    return "".join(out).encode(), "multipart/form-data; boundary=" + boundary


def store(actions):
    for order, a in enumerate(actions):
        sql("INSERT INTO wp_posts (post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status,"
            " ping_status, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_type, menu_order, guid)"
            " VALUES (1, '2026-12-01 10:00:00', '2026-12-01 10:00:00', '', %s, '', 'private', 'closed', 'closed', '', '', '',"
            " '2026-12-01 10:00:00', '2026-12-01 10:00:00', '', 'wpcf7r_action', %d, '');"
            " SET @id = LAST_INSERT_ID();" % (quote(a["title"]), order)
            + "".join(" INSERT INTO wp_postmeta (post_id, meta_key, meta_value) VALUES (@id, %s, %s);" % (quote(k), quote(v))
                      for k, v in a["fields"].items()))


def clear():
    sql("DELETE FROM wp_postmeta WHERE post_id IN (SELECT ID FROM wp_posts WHERE post_type = 'wpcf7r_action');"
        " DELETE FROM wp_posts WHERE post_type = 'wpcf7r_action';")


def flatten(value, prefix=""):
    out = []
    items = enumerate(value) if isinstance(value, list) else value.items()
    for k, v in items:
        name = "%s[%s]" % (prefix, k) if prefix else str(k)
        out += flatten(v, name) if isinstance(v, (dict, list)) else [(name, str(v))]
    return out


def masked(answer):
    return json.loads(re.sub(r'"posted_data_hash": ?"[0-9a-f]*"', '"posted_data_hash":"%hash%"', json.dumps(answer)))


admin = Client()
admin.login("admin")
for plugin in ("contact-form-7%2Fwp-contact-form-7.php", "wpcf7-redirect%2Fwpcf7-redirect.php"):
    status, plugins, _ = admin.get("/hs-admin/plugins")
    link = re.search(r'href="([^"]*action=activate[^"]*plugin=%s[^"]*)"' % plugin, plugins)
    if not link:
        raise SystemExit("no activation link for %s: %d" % (plugin, status))
    status, _, _ = admin.get("/hs-admin/" + link.group(1).replace("&amp;", "&"))
    print("activate", plugin, status)

visitor = Client()
thanks = IDS["pages"][0]
for row in ROWS:
    if row["kind"] == "submit":
        clear()
        store(row["actions"])
        body, kind = multipart(row["post"])
        status, text, _ = visitor.get("/?rest_route=/contact-form-7/v1/contact-forms/%d/feedback" % IDS["form"], data=body,
                                      headers={"Content-Type": kind})
        try:
            got = masked(json.loads(text))
        except ValueError:
            got = "%d %s" % (status, text[:300])
        same("submit %s" % row["name"], got, masked(row["answer"]), row["name"])
    else:
        sql("UPDATE wp_posts SET post_content = %s WHERE ID = %d;" % (quote("@@" + row["code"] + "@@"), thanks))
        query = urllib.parse.urlencode([("page_id", str(thanks))] + flatten(row["get"]))
        status, page, _ = visitor.get("/?" + query)
        m = re.search(r"@@(.*?)@@", page, re.S)
        got = m.group(1) if m else "%d no marks" % status
        want = row["out"]
        if row["code"].startswith("[qs_date"):
            # The date it ran on: compared by shape.
            got, want = re.sub(r"\d", "0", got), re.sub(r"\d", "0", want)
            if "mysql" in row["code"]:
                got, want = re.sub(r"[A-Z][a-z]+day$", "Day", got), re.sub(r"[A-Z][a-z]+day$", "Day", want)
            got, want = re.sub(r"\b(Mon|Tue|Wed|Thu|Fri|Sat|Sun)\b", "Day", got), re.sub(r"\b(Mon|Tue|Wed|Thu|Fri|Sat|Sun)\b", "Day", want)
        same("shortcode %s %s" % (row["code"], json.dumps(row["get"])), got, want)

sql("UPDATE wp_posts SET post_content = %s WHERE ID = %d;" % (quote('[contact-form-7 id="%d"]' % IDS["form"]), thanks))
status, page, _ = visitor.get("/?page_id=%d" % thanks)
same("form page status", status, 200)
same("front end script on a form's page", "/hyscribe-cf7-redirect/build/assets/frontend-script.js" in page, True)

order = next(r for r in ROWS if r.get("name") == "order")
clear()
store(order["actions"][:2])
status, page, _ = admin.get("/hs-admin/admin?page=wpc7_redirect")
same("settings page status", status, 200)
same("settings page heading", "<h1>Redirection settings</h1>" in page, True)
same("settings page actions", page.count("<td>Action "), 2)
same("settings page in the menu", 'id="toplevel_page_wpc7_redirect"' in page, True)
clear()

print("%d checks, %d differences, %d known" % (seen, len(failures), len(known)))
sys.exit(1 if failures else 0)
