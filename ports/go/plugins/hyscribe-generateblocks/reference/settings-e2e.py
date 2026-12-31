# SPDX-License-Identifier: AGPL-3.0-or-later
#
# e2e.sh's checks of the Settings screen, after e2e.py has activated the
# plugin: the menu, a save of the screen's form through options.php as the
# administrator, the option stored and the front end's container width, and
# an editor refused. Exits 1 on any failure.
import html
import http.cookiejar
import re
import subprocess
import sys
import urllib.error
import urllib.parse
import urllib.request

BASE, DOCKER, DB = sys.argv[1:4]
HOST = "default-install.test"
PAGE = "/hs-admin/admin?page=generateblocks-settings"
failures = []


def sql(query):
    return subprocess.run([DOCKER, "exec", "-i", DB, "mariadb", "-N", "-r", "-uwordpress", "-preference-only", "wordpress"],
                          input=query.encode(), check=True, capture_output=True).stdout.decode().strip()


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


class Client:
    def __init__(self, user=None):
        self.opener = urllib.request.build_opener(
            urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()), NoRedirect())
        if user:
            self.get("/hs-login")
            status, _, _ = self.get("/hs-login", [("log", user), ("pwd", "reference-only-password"), ("testcookie", "1")])
            if status != 302:
                raise SystemExit("login as %s: %d" % (user, status))

    def get(self, path, form=None):
        data = urllib.parse.urlencode(form).encode() if form else None
        req = urllib.request.Request(BASE + path, data=data, headers={"Host": HOST, "Referer": "http://" + HOST + PAGE})
        try:
            with self.opener.open(req) as r:
                return r.status, r.read().decode(), r.headers
        except urllib.error.HTTPError as e:
            return e.code, e.read().decode(), e.headers


def check(what, ok, detail=""):
    print("%s %s" % ("OK  " if ok else "DIFF", what))
    if not ok:
        failures.append(what)
        print("     %s" % str(detail)[:1500])


def fields(page):
    out = []
    form = re.search(r'<form method="post" action="([^"]*)">(.*?)</form>', page, re.S)
    for tag in re.findall(r"<input ([^>]*?)/?>", form.group(2)):
        a = {m[0]: html.unescape(m[2]) for m in re.findall(r"""([a-z_-]+)=(["'])(.*?)\2""", tag)}
        if "name" not in a or "disabled" in a or (a.get("type") == "checkbox" and "checked" not in a):
            continue
        if a.get("type") != "submit":
            out.append((a["name"], a.get("value", "")))
    return html.unescape(form.group(1)), out


def width():
    _, page, _ = Client().get("/?page_id=100")
    found = re.search(r"--gb-container-width:([^;]*);", page)
    return found.group(1) if found else page[:300]


sql("DELETE FROM wp_options WHERE option_name = 'generateblocks';")
sql("""INSERT INTO wp_users (user_login, user_pass, user_nicename, user_email, user_registered, display_name)
  SELECT 'gb-editor', user_pass, 'gb-editor', 'gb-editor@example.test', user_registered, 'gb-editor' FROM wp_users WHERE ID = 1;
INSERT INTO wp_usermeta (user_id, meta_key, meta_value)
  SELECT ID, 'wp_capabilities', 'a:1:{s:6:"editor";b:1;}' FROM wp_users WHERE user_login = 'gb-editor';
INSERT INTO wp_usermeta (user_id, meta_key, meta_value)
  SELECT ID, 'wp_user_level', '7' FROM wp_users WHERE user_login = 'gb-editor';""")
try:
    admin = Client("admin")
    check("the front end's default width", width() == "1100px", width())
    status, page, _ = admin.get(PAGE)
    check("the administrator's screen", status == 200 and "Global max-width" in page, (status, page))
    menu = re.search(r"<li[^>]*id=\"toplevel_page_generateblocks\".*?</ul>", page, re.S)
    links = re.findall(r"<a href='([^']*)'[^>]*>", menu.group(0)) if menu else []
    check("the GenerateBlocks menu leads to the settings",
          bool(links) and links[0].endswith("admin?page=generateblocks-settings"), menu and menu.group(0))
    action, form = fields(page)
    form = [(n, "1320" if n == "generateblocks[container_width]" else v) for n, v in form]
    form = [(n, v) for n, v in form if not (n == "generateblocks[sync_responsive_previews]" and v == "1")]
    status, body, headers = admin.get(urllib.parse.urlsplit(action).path, form)
    check("options.php saves", status == 302, (status, body))
    stored = sql("SELECT option_value FROM wp_options WHERE option_name = 'generateblocks';")
    check("the option stored", stored == 'a:3:{s:15:"container_width";i:1320;s:24:"sync_responsive_previews";b:0;'
          's:20:"disable_google_fonts";b:1;}', stored)
    check("the front end's saved width", width() == "1320px", width())
    back = urllib.parse.urlsplit(headers.get("Location", ""))
    check("options.php sends back to the screen", back.query == "page=generateblocks-settings&settings-updated=true",
          headers.get("Location"))
    status, page, _ = admin.get(back.path + "?" + back.query)
    if status == 501:
        # HyScribe 0.2.14 answers an extension's page with settings-updated
        # only under Settings (README).
        print("HOST the page a save is sent back to: 501")
    else:
        check("the screen after the save", status == 200 and "Settings saved." in page, (status, page))
    status, page, _ = admin.get(PAGE)
    check("the saved values on the screen", status == 200 and ("generateblocks[container_width]", "1320") in fields(page)[1],
          (status, page))

    editor = Client("gb-editor")
    status, body, _ = editor.get(PAGE)
    check("an editor is refused the screen", status == 403 and "not allowed to access this page" in body, (status, body))
    status, body, _ = editor.get(urllib.parse.urlsplit(action).path,
                                 [(n, "700" if n == "generateblocks[container_width]" else v) for n, v in form])
    check("an editor is refused options.php", status == 403, (status, body))
    check("the option is kept", sql("SELECT option_value FROM wp_options WHERE option_name = 'generateblocks';") == stored)
finally:
    sql("DELETE u, m FROM wp_users u LEFT JOIN wp_usermeta m ON m.user_id = u.ID WHERE u.user_login = 'gb-editor';"
        "DELETE FROM wp_options WHERE option_name = 'generateblocks';")
sys.exit(1 if failures else 0)
