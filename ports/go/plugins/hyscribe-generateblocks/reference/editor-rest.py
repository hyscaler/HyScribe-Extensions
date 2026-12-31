# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The editor's routes of generateblocks/v1 as the administrator, an editor
# and a visitor: each case below answered, its status and JSON, with the
# rows a write leaves (the option, the user's tips) after it; each case
# starts from the same database. "record" prints PHP's answers as
# tests/golden/editor-rest.tsv; "compare" prints each row HyScribe answers
# otherwise and exits 1 when one differs. get-wp-query's posts are compared
# by the fields the port answers (README); the rows of KNOWN may differ.
# Run by editor-e2e.sh:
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
NS = "/generateblocks/v1"
TAGS = "{{post_title}} {{post_date}} {{post_title|id:110}} {{author_meta key:display_name}} {{unknown_tag}} {{comments_count}}"
CASES = [
    ("settings-same", "POST", "/settings", {"settings": {"container_width": 1100}}),
    ("settings-save", "POST", "/settings", {"settings": {"container_width": "1320", "sync_responsive_previews": "", "nope": 1}}),
    ("settings-none", "POST", "/settings", {}),
    ("onboarding", "POST", "/onboarding", {"key": "insert_inner_container"}),
    ("attachment-none", "GET", "/get-attachment-by-url", None),
    ("attachment-unknown", "GET", "/get-attachment-by-url?url=%2Fwp-content%2Fuploads%2Fnone-300x200.png", None),
    ("tags", "POST", "/dynamic-tag-replacements", {"content": TAGS, "context": {"postId": 105}, "clientId": "c1"}),
    ("tags-none", "POST", "/dynamic-tag-replacements", {"content": ["x"]}),
    ("query", "POST", "/get-wp-query", {"args": {"post_type": "post", "posts_per_page": 2, "orderby": "title", "order": "ASC"}}),
    ("query-page", "POST", "/get-wp-query", {"args": {"post_type": ["post"], "posts_per_page": 1, "paged": 2,
                                                     "orderby": "title", "order": "ASC"}, "postId": 105}),
    ("query-cap", "POST", "/get-wp-query", {"args": {"post_type": "page", "posts_per_page": 500, "orderby": "ID", "order": "ASC"}}),
    ("tags-gaps", "POST", "/dynamic-tag-replacements", {"content": "{{author_meta key:nickname}} {{post_excerpt length:3}}",
                                                       "context": {"postId": 105}}),
    ("query-not-in", "POST", "/get-wp-query", {"args": {"post_type": "post", "posts_per_page": 150, "post__not_in": [105],
                                                       "paged": 1, "ignore_sticky_posts": True}}),
]
# The rows HyScribe 0.2.14 answers otherwise, for what its host does not
# serve (README): an author's meta other than the safe fields and an
# excerpt made from the content in a REST request, and WP_Query's
# post__in and post__not_in, which the editor's post picker sends.
KNOWN = {("admin", "tags-gaps"), ("admin", "query-not-in")}
POST_FIELDS = ["ID", "post_author", "post_date", "post_date_gmt", "post_content", "post_title", "post_excerpt",
               "post_status", "comment_status", "post_name", "post_modified", "post_modified_gmt", "post_parent",
               "menu_order", "post_type", "post_mime_type", "comment_count", "filter"]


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


def answer(client, method, route, body):
    headers = {"Content-Type": "application/json"}
    if client.nonce:
        headers["X-WP-Nonce"] = client.nonce
    path, _, query = route.partition("?")
    url = "/?rest_route=" + urllib.parse.quote(NS + path) + ("&" + query if query else "")
    data = json.dumps(body).encode() if method == "POST" else None
    status, text = client.get(url, data, headers)
    try:
        value = json.loads(text)
    except ValueError:
        value = text[:200]
    if isinstance(value, dict) and isinstance(value.get("posts"), list):
        value = {k: value.get(k) for k in ("posts", "post_count", "found_posts", "max_num_pages")}
        value["posts"] = [{k: p.get(k) for k in POST_FIELDS if k in p} for p in value["posts"]]
    return status, value


def after():
    option = sql("SELECT option_value FROM wp_options WHERE option_name = 'generateblocks';")
    tips = sql("SELECT user_id, meta_value FROM wp_usermeta WHERE meta_key = 'generateblocks_onboarding' ORDER BY user_id;")
    return {"option": option, "tips": tips}


def reset():
    sql("DELETE FROM wp_options WHERE option_name = 'generateblocks';"
        "DELETE FROM wp_usermeta WHERE meta_key = 'generateblocks_onboarding';")


def rows():
    sql("""INSERT INTO wp_users (user_login, user_pass, user_nicename, user_email, user_registered, display_name)
  SELECT 'gb-editor', user_pass, 'gb-editor', 'gb-editor@example.test', user_registered, 'gb-editor' FROM wp_users WHERE ID = 1;
INSERT INTO wp_usermeta (user_id, meta_key, meta_value)
  SELECT ID, 'wp_capabilities', 'a:1:{s:6:"editor";b:1;}' FROM wp_users WHERE user_login = 'gb-editor';
INSERT INTO wp_usermeta (user_id, meta_key, meta_value)
  SELECT ID, 'wp_user_level', '7' FROM wp_users WHERE user_login = 'gb-editor';""")
    editor_id = sql("SELECT ID FROM wp_users WHERE user_login = 'gb-editor';")
    out = []
    try:
        for role, user in (("admin", "admin"), ("editor", "gb-editor"), ("visitor", None)):
            client = Client(user)
            for name, method, route, body in CASES:
                reset()
                status, value = answer(client, method, route, body)
                state = after()
                state["tips"] = state["tips"].replace(editor_id + "\t", "editor\t")
                out.append((role, name, str(status), json.dumps(value, sort_keys=True), json.dumps(state, sort_keys=True)))
    finally:
        reset()
        sql("DELETE u, m FROM wp_users u LEFT JOIN wp_usermeta m ON m.user_id = u.ID WHERE u.user_login = 'gb-editor';")
    return out


def norm(s):
    # The site's address, and the times a save stamps.
    return re.sub(r"https?:(\\\\?/){2}[^/\\\"]+", "%home%", s)


got = [tuple(norm(c) for c in r) for r in rows()]
if MODE == "record":
    for r in got:
        print("\t".join(r))
    sys.exit(0)
want = [tuple(line.rstrip("\n").split("\t")) for line in open(sys.argv[6])]
bad = 0
for g, w in zip(got, want):
    if g != w and (w[0], w[1]) in KNOWN:
        print("%s %s: differs, as known" % (w[0], w[1]))
    elif g != w:
        bad += 1
        print("%s %s:\n  PHP:      %s\n  HyScribe: %s" % (w[0], w[1], " | ".join(w[2:])[:900], " | ".join(g[2:])[:900]))
if len(got) != len(want):
    bad += 1
print("%d of %d differ" % (bad, len(want)))
sys.exit(1 if bad else 0)
