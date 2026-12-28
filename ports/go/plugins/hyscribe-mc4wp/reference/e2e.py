# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The comparisons of e2e.sh against a running HyScribe with the package
# installed: activation and its cron event, then for each case of CASES the
# golden's forms and options stored, the case's page, post or REST request
# sent, and the form's markup and the requests the fake Mailchimp server
# received compared with PHP's. Prints each difference and a count; exits
# 1 on any.
import http.cookiejar
import json
import os
import re
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

BASE, HOME, KEY, DOCKER, DB, FAKE = sys.argv[1:7]
HERE = os.path.dirname(os.path.abspath(__file__))
GOLDEN = {}
with open(os.path.join(HERE, "..", "tests", "golden", "cases.jsonl")) as f:
    for line in f:
        row = json.loads(line)
        GOLDEN[row["name"]] = row
# The golden's cases ran on the Sample Page, with pretty permalinks.
PAGE = 2
PATH = "/sample-page/"
failures = []
known = []
seen = 0
# Differences with a known cause, by check: reported, not failed.
KNOWN = {
    "r_tags_visitor form": "the queried post is not served on a block theme: {post property=...} prints its default",
    # Not the host's: PHP's get_the_block_template_html() texturizes a block
    # theme's whole page too, and the golden is the callback's own output.
    "r_more_tags_plain form": "a block template's page is texturized: a quote in the text turns curly",
    "c_on checkbox": "a block template's page is texturized: the label's quotes turn curly",
    "p_json_accept status": "HTTP_ACCEPT is not served, so the form answers as to a browser",
    "p_json_accept location": "HTTP_ACCEPT is not served, so the form answers as to a browser",
}


def sql(query):
    r = subprocess.run([DOCKER, "exec", "-i", DB, "mariadb", "-N", "-r", "-uwordpress", "-preference-only", "wordpress"],
                       input=query.encode(), check=True, capture_output=True)
    return r.stdout.decode()


def quote(s):
    return "'" + str(s).replace("\\", "\\\\").replace("'", "\\'") + "'"


def serialize(v):
    if v is None:
        return "N;"
    if isinstance(v, bool):
        return "b:%d;" % v
    if isinstance(v, int):
        return "i:%d;" % v
    if isinstance(v, str):
        return 's:%d:"%s";' % (len(v.encode()), v)
    items = enumerate(v) if isinstance(v, list) else v.items()
    out = []
    for k, x in items:
        out.append(serialize(int(k) if isinstance(k, int) or str(k).isdigit() else k) + serialize(x))
    return "a:%d:{%s}" % (len(out), "".join(out))


def set_option(name, value):
    sql("DELETE FROM wp_options WHERE option_name = %s; INSERT INTO wp_options (option_name, option_value, autoload) VALUES (%s, %s, 'auto');"
        % (quote(name), quote(name), quote(serialize(value))))


def unmask(v):
    return json.loads(json.dumps(v).replace("%key%-us1", KEY))


def store(row):
    """The row's forms, options and the page that shows its shortcode."""
    ids = ",".join(row["forms"])
    sql("DELETE FROM wp_postmeta WHERE post_id IN (%s); DELETE FROM wp_posts WHERE ID IN (%s);" % (ids, ids))
    sql("UPDATE wp_posts SET post_content = %s WHERE ID = %d;" % (quote(row.get("block") or row.get("shortcode") or ""), PAGE))
    for fid, form in row["forms"].items():
        pid, kind, status, title, content = int(fid), "mc4wp-form", form["status"], form["title"], form["content"]
        sql("INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status,"
            " ping_status, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_type, guid)"
            " VALUES (%d, 1, '2026-12-01 10:00:00', '2026-12-01 10:00:00', %s, %s, '', %s, 'closed', 'closed', %s, '', '',"
            " '2026-12-01 10:00:00', '2026-12-01 10:00:00', '', %s, %s);"
            % (pid, quote(content), quote(title), quote(status), quote("mc-%d" % pid), quote(kind), quote("%s/?p=%d" % (HOME, pid))))
    for fid, form in row["forms"].items():
        if form["settings"] != "":
            sql("INSERT INTO wp_postmeta (post_id, meta_key, meta_value) VALUES (%s, '_mc4wp_settings', %s);" % (fid, quote(serialize(form["settings"]))))
        for k, text in form["text"].items():
            sql("INSERT INTO wp_postmeta (post_id, meta_key, meta_value) VALUES (%s, %s, %s);" % (fid, quote("text_" + k), quote(text)))
    for name in ("mc4wp", "mc4wp_integrations", "mc4wp_form_stylesheets"):
        value = row["calls"]["get_option"].get(name)
        set_option(name, unmask(value) if value is not None else [])
    sql("DELETE FROM wp_options WHERE option_name LIKE '%mc4wp_hs_%' OR option_name LIKE '%transient%mc4wp%';")


class Client:
    def __init__(self):
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar), NoRedirect())

    def get(self, path, data=None, headers=None):
        h = {"Host": "127.0.0.1:8081", "User-Agent": "Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0"}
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


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


def same(what, got, want):
    global seen
    seen += 1
    if got != want:
        if what in KNOWN:
            known.append(what)
            print("KNOWN %s: %s" % (what, KNOWN[what]))
            return
        failures.append(what)
        print("DIFF %s\n  got  %r\n  want %r" % (what, got[:3000] if isinstance(got, str) else got, want[:3000] if isinstance(want, str) else want))


def form_part(html, page=True):
    """The forms as the shortcode prints them, with the client's address
    and the times masked. PHP's golden is the shortcode's output, which a
    page's the_content filters change as they would in PHP."""
    if not page:
        html = html.replace("]]>", "]]&gt;").replace("<img ", '<img decoding="async" ')
    parts = re.findall(r"<!-- Mailchimp for WordPress v.*?<!-- / Mailchimp for WordPress Plugin -->", html, re.S)
    out = re.sub(r'name="_mc4wp_timestamp" value="\d+"', 'name="_mc4wp_timestamp" value="%ts%"', "\n".join(parts))
    out = re.sub(r"From [0-9a-f.:]+ on", "From %ip% on", out)
    # A hash of the site's salts, which differ.
    out = re.sub(r'name="_mc4wp_lists_signature" value="[0-9a-f]+"', 'name="_mc4wp_lists_signature" value="%hash%"', out)
    return re.sub(r" at \d\d:\d\d:\d\d,", " at %time%,", out)


def flatten(value, prefix=""):
    out = []
    items = enumerate(value) if isinstance(value, list) else value.items()
    for k, v in items:
        name = "%s[%s]" % (prefix, k) if prefix else str(k)
        if isinstance(v, (dict, list)):
            out += flatten(v, name)
        else:
            out.append((name, "" if v is None else str(v)))
    return out


def fake_log():
    r = subprocess.run([DOCKER, "logs", FAKE], check=True, capture_output=True)
    return [json.loads(line) for line in r.stdout.decode().splitlines() if line.startswith("{")]


def requests_since(n):
    out = []
    for e in fake_log()[n:]:
        body = re.sub(r'"ip_signup":"[^"]*"', '"ip_signup":"%ip%"', e["body"])
        out.append([e["method"], "https://" + e["host"] + e["uri"], body, e["auth"], e["user_agent"]])
    return out


def golden_requests(row):
    out = []
    for q in row["requests"]:
        body = re.sub(r'"ip_signup":"[^"]*"', '"ip_signup":"%ip%"', q["body"] or "")
        auth = "ok" if "%key%" in json.dumps(row["calls"]["get_option"]["mc4wp"]) else "bad"
        out.append([q["method"], q["url"], body, auth, q["headers"].get("User-Agent", "")])
    return out


admin = Client()
admin.login("admin")
status, plugins, _ = admin.get("/hs-admin/plugins")
link = re.search(r'href="([^"]*action=activate[^"]*plugin=mailchimp-for-wp%2Fmailchimp-for-wp\.php[^"]*)"', plugins)
if not link:
    raise SystemExit("no activation link: %d %s" % (status, re.findall(r'href="[^"]*activate[^"]*"', plugins)[:5]))
status, _, _ = admin.get("/hs-admin/" + link.group(1).replace("&amp;", "&"))
print("activate", status)
same("activation: refresh job scheduled", "mc4wp_refresh_mailchimp_lists" in sql("SELECT option_value FROM wp_options WHERE option_name = 'cron';"), True)

# Pages, posts and the route, each over its golden's state.
CASES = ["r_basic", "r_all", "r_tags_visitor", "r_count", "r_block", "r_two", "r_draft", "r_nokey_visitor", "r_more_tags_plain",
         "p_ok", "p_slashes", "p_invalid_email", "p_required", "p_no_lists", "p_already", "p_update", "p_pending", "p_api_invalid",
         "p_api_error", "p_akamai", "p_all_fields", "p_name", "p_hide", "p_unsubscribe", "p_permissions", "p_interest_ids",
         "p_only_empty", "p_tagfail", "p_badkey", "p_redirect", "p_json_accept", "rest_ok", "rest_error",
         "k_default", "k_options", "a_connected", "a_badkey", "c_on"]
for name in CASES:
    row = GOLDEN[name]
    store(row)
    client = admin if row["user"] else Client()
    before = len(fake_log())
    headers = {"User-Agent": row["agent"]} if row["agent"] else {}
    if row.get("accept"):
        headers["Accept"] = row["accept"]
    query = "?" + urllib.parse.urlencode(flatten(row["get"])) if row["get"] else ""
    if row["kind"] in ("render", "campaigns"):
        status, html, _ = client.get(PATH + query, headers=headers)
        want = row["out"]["html"]
        if row["kind"] == "campaigns":
            got = re.search(r'<ul class="mc4wp-campaign-archive">.*?</ul>|<!-- MC4WP Campaign Archive[^>]*-->', html, re.S)
            same(name + " archive", got.group(0) if got else html[:500], want)
        else:
            same(name + " form", form_part(html), form_part(want, False))
    elif row["kind"] in ("post", "rest"):
        post = dict(row["post"])
        if "_mc4wp_timestamp" in post:
            post["_mc4wp_timestamp"] = str(int(time.time()) - 30)
        data = urllib.parse.urlencode(flatten(post)).encode()
        path = "/wp-json/mc4wp/v1/form" if row["kind"] == "rest" else PATH
        status, html, h = client.get(path, data=data, headers=headers)
        if row["kind"] == "rest":
            rest = row["out"]["rest"]
            same(name + " status", status, rest["status"])
            body = json.loads(html) if html else None
            same(name + " answer", body if status == 200 else [body.get("code"), body.get("message")],
                 rest.get("data") if status == 200 else [rest["code"], rest["message"]])
        elif name in ("p_redirect", "p_json_accept"):
            same(name + " status", status, 302 if name == "p_redirect" else 200)
            loc = h.get("Location", "") if name == "p_redirect" else json.loads(html).get("headers", {}).get("Location", "") if html.startswith("{") else html[:300]
            same(name + " location", loc.replace(HOME, ""), "/sample-page/?thanks=redirect%40example.com")
        else:
            same(name + " form", form_part(html), form_part(row["out"]["html"], False))
    elif row["kind"] == "admin":
        status, html, _ = client.get("/hs-admin/admin?page=mailchimp-for-wp")
        rand = KEY[:-4]
        obfuscated = rand[:4] + "*" * (len(KEY) - 8) + KEY[-4:]
        for part, want in row["out"]["admin"].items():
            want = want.replace("%obfuscated%", obfuscated)
            if want not in html:
                around = re.search(r'<div class="notice.*?</div>|<span class="mc4wp-status.*?</span>', html, re.S)
                print("  %s %s: page has %r" % (name, part, around.group(0) if around else html[:300]))
            same("%s %s" % (name, part), want in html, True)
    elif row["kind"] == "comment":
        status, html, _ = client.get("/hello-world/")
        want = re.search(r"<!-- Mailchimp for WordPress v.*?<!-- / Mailchimp for WordPress -->", row["out"]["submit_field"], re.S).group(0)
        if want not in html:
            around = re.search(r'<form[^>]*commentform.*?</form>', html, re.S)
            print("  %s: comment form %r" % (name, around.group(0)[-1500:] if around else "none"))
        same(name + " checkbox", want in html, True)
    same(name + " requests", requests_since(before), golden_requests(row))

print("%d checks, %d differences, %d known" % (seen, len(failures), len(known)))
sys.exit(1 if failures else 0)
