# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The checks of browser.sh, run with python3 -I in the pinned Playwright
# image, with the Contact Forms port's reference/browser.py at /cf7 and the
# Conditional Fields port's at /cf7cf for their helpers:
#   browser.py activate <site> <out.json>   log in as the administrator and
#                                           activate HyScribe Contact Forms,
#                                           then this port
#   browser.py forms <first form id>        the SQL of the forms of FORMS,
#                                           made from the first form
#   browser.py submit <site> <out.json>     each form of FORMS sent to the
#                                           feedback route, and its answer
#   browser.py editor <side> <site> <out.json>
#                                           the Webhook tab of a form, a
#                                           save of the tab's fields by a
#                                           plain POST, the tab after, a
#                                           copy's tab, the delete action's
#                                           checks, and in the browser the
#                                           tab's script and select2
#   browser.py receiver <port> <log>        the webhook receiver: keeps each
#                                           request and answers the status
#                                           its path names
#   browser.py compare <folder>             exit 1 when the sides differ
#   browser.py golden <folder> <out.jsonl>  PHP's side as tests/golden/requests.jsonl

import html
import importlib.util
import json
import re
import sys
import time
import http.server
import urllib.parse

FIRST = 9101
HOOK = 'http://hooks.test'
TEMPLATE = '''[text* your-name] [email* your-email] [textarea your-message]
[checkbox fruits use_label_element free_text "apple" "pear|PEAR" "other"]
[select size "Small|S" "Medium|M"] [radio color default:1 "red" "blue"]
[acceptance ok optional] [number count] [hidden code "x-1"] [text nick webhook:alias] [submit "Send"]'''
VALUES = [('your-name', 'Ada "the first" Lovelace'), ('your-email', 'ada@example.test'),
          ('your-message', 'Line one\r\nLine two & <b>bold</b> \\ back'),
          ('fruits[]', 'pear'), ('fruits[]', 'other'), ('_wpcf7_free_text_fruits', 'kiwi'),
          ('size', 'Medium'), ('color', 'blue'), ('count', '12'), ('code', 'x-1'), ('nick', 'ada ñ ✓'), ('ok', '1')]
BASE = {'activate': '1', 'send_mail': '0', 'special_mail_tags': '', 'custom_headers': '', 'custom_method': 'POST',
        'custom_body': '', 'error_mails': ['ops@example.test'], 'accepted_statuses': [200, 201, 202, 204, 205],
        'files_send_content': '0', 'add_to_library': '0', 'delete_files_after': '0'}
# Each form's properties over BASE, its template and its values.
FORMS = [
    ('default body', {'hook_url': [f'{HOOK}/one?f=0&name=[your-name]&size=[size]&fruits=[fruits]'], 'send_mail': '1',
                      'special_mail_tags': '[_contact_form_title]\n[_site_title site]\n[_raw_size raw-size] [_raw_fruits raw-fruits] [_user_agent agent]'},
     TEMPLATE, VALUES),
    ('custom body', {'hook_url': [f'{HOOK}/two?f=1'], 'custom_method': 'PUT',
                     'custom_headers': 'X-Name: [your-name]\nAuthorization: Bearer secret\nX-Fruits: [fruits]\nX-Message: [your-message]\nbroken line',
                     'custom_body': '{"name": "[your-name]", "fruits": [fruits], "text": "[fruits] and [size]", "n": [count], "ok": [ok], "alias": "[alias]", "message": "[your-message]"}'},
     TEMPLATE, VALUES),
    ('get as query', {'hook_url': [f'{HOOK}/three?keep=1&f=2#part'], 'custom_method': 'GET',
                      'custom_body': '{"q": "[your-name]", "list": [fruits], "nested": {"a": "[size]"}, "none": null, "t": true}'},
     TEMPLATE, VALUES),
    ('text body', {'hook_url': [f'{HOOK}/four?f=3'], 'custom_method': 'PATCH',
                   'custom_body': 'Name: [your-name]\nFruits: [fruits]'}, TEMPLATE, VALUES),
    ('error status', {'hook_url': [f'{HOOK}/status/500?f=4&x=[nick]'], 'accepted_statuses': [200],
                      'error_mails': ['ops@example.test', 'second@example.test'],
                      'custom_headers': 'X-Api-Key: k-123\nCookie: c=1\nX-Other: [your-name]'},
     TEMPLATE, VALUES),
    ('get not json', {'hook_url': [f'{HOOK}/five?f=5'], 'custom_method': 'GET', 'custom_body': 'plain [your-name]'},
     TEMPLATE, VALUES),
    ('two hooks', {'hook_url': [f'{HOOK}/status/404?f=6', f'{HOOK}/six?f=6'], 'custom_method': 'DELETE'},
     TEMPLATE, VALUES),
    ('private address', {'hook_url': ['http://127.0.0.1/seven?f=7', f'{HOOK}/seven?f=7']}, TEMPLATE, VALUES),
    ('accepted 404', {'hook_url': [f'{HOOK}/status/404?f=8'], 'accepted_statuses': [404]}, TEMPLATE, VALUES),
    ('inactive', {'hook_url': [f'{HOOK}/eight?f=9'], 'activate': '0'}, TEMPLATE, VALUES),
    ('no url', {'hook_url': []}, TEMPLATE, VALUES),
]
# The tab's fields a save posts, over what the editor shows.
EDITOR_FIELDS = [
    ('ctz-webhook-activate', '1'),
    ('ctz-webhook-hook_url', f'{HOOK}/a?x=[your-name]&y=1\r\njavascript:alert(1)\r\n\r\n {HOOK}/b c\\d\r\n{HOOK}/[size]/[nick]'),
    ('ctz-webhook-send_mail', '0'),
    ('ctz-webhook-special_mail_tags', '[_site_title site]\r\n<b>[_contact_form_title]</b> 100%25 %41 back\\slash'),
    ('ctz-webhook-custom_headers', 'X-One: "quoted" \\ [your-name]\r\n<i>X-Two</i>: <script>x</script>2'),
    ('ctz-webhook-custom_method', 'PUT'),
    ('ctz-webhook-custom_body', '{"a": "\\"[your-name]\\"", "b": "<b>[size]</b>", "c": "back\\\\slash"}'),
    ('ctz-webhook-error_mails', 'one@example.test, bad address,two@example.test , one@example.test,"q"@example.test'),
    ('ctz-webhook-accepted_statuses', '201, abc, 0, 200 , 201, -5, 3.7'),
    ('ctz-webhook-files_send_content', '1'),
    ('ctz-webhook-add_to_library', 'yes'),
    ('ctz-webhook-delete_files_after', '7.9'),
]


def load(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


cf7cf = load('/cf7cf/browser.py', 'cf7cf_browser')
cf7 = cf7cf.cf7


def activate(site, out):
    module = cf7()
    steps = []
    for name in ('HyScribe Contact Forms', 'HyScribe CF7 Webhook'):
        module.ADMIN_NAME = name
        module.activate(site, out)
        with open(out) as stream:
            steps.append({name: json.load(stream)})
    with open(out, 'w') as stream:
        json.dump(steps, stream, indent=1)


def forms(first):
    first = int(first)
    php, quote = cf7cf.php, cf7cf.quote
    for at, (title, props, template, _) in enumerate(FORMS):
        ident = FIRST + at
        print(f"INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt,"
              f" post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified,"
              f" post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type,"
              f" comment_count) VALUES ({ident}, 1, '2026-12-01 10:00:00', '2026-12-01 10:00:00', {quote(template)},"
              f" {quote(title)}, '', 'publish', 'closed', 'closed', '', 'form-{ident}', '', '', '2026-12-01 10:00:00',"
              f" '2026-12-01 10:00:00', '', 0, 'http://wp.test/?post_type=wpcf7_contact_form&p={ident}', 0,"
              f" 'wpcf7_contact_form', '', 0);")
        print(f"INSERT INTO wp_postmeta (post_id, meta_key, meta_value) SELECT {ident}, meta_key, meta_value"
              f" FROM wp_postmeta WHERE post_id = {first} AND meta_key IN ('_mail', '_mail_2', '_messages',"
              f" '_additional_settings', '_locale');")
        meta = {'_form': template, '_ctz_zapier': php(dict(BASE, **props))}
        for key, value in meta.items():
            print(f'INSERT INTO wp_postmeta (post_id, meta_key, meta_value) VALUES ({ident}, {quote(key)}, {quote(value)});')


BOUNDARY = 'webhook-e2e-boundary'


def multipart(fields):
    """The fields as a browser's FormData sends them."""
    parts = [f'--{BOUNDARY}\r\nContent-Disposition: form-data; name="{name}"\r\n\r\n{value}\r\n'
             for name, value in fields]
    return (''.join(parts) + f'--{BOUNDARY}--\r\n').encode()


def submit(site, out):
    visitor = cf7cf.Client(site)
    result = {}
    for at, (title, _, _, values) in enumerate(FORMS):
        ident = FIRST + at
        body = [('_wpcf7', str(ident)), ('_wpcf7_version', '6.2.6'), ('_wpcf7_locale', 'en_US'),
                ('_wpcf7_unit_tag', f'wpcf7-f{ident}-o1'), ('_wpcf7_container_post', '0')] + values
        status, text, _ = visitor.request(f'/?rest_route=/contact-form-7/v1/contact-forms/{ident}/feedback',
                                          multipart(body), {'User-Agent': 'webhook-e2e/1',
                                                            'Content-Type': f'multipart/form-data; boundary={BOUNDARY}'})
        answer = cf7cf.answer_of(status, text)
        if isinstance(answer, dict):
            answer.pop('into', None)
        result[title] = answer
        # The receiver keeps the requests in the order they came.
        time.sleep(0.2)
    with open(out, 'w') as stream:
        json.dump(result, stream, indent=1, sort_keys=True)


def panel(page):
    found = re.search(r'<section [^>]*id="webhook-panel".*?</section>', page or '', re.S)
    if not found:
        return None
    text = re.sub(r'data-nonce="[0-9a-f]+"', 'data-nonce="%nonce%"', found.group(0))
    return re.sub(r'data-form-id="[0-9]+"', 'data-form-id="%form%"', text)


def inline_tags(page):
    found = re.search(r'<script[^>]*id="ctz-admin-script-js-before"[^>]*>.*?</script>', page or '', re.S)
    return found.group(0) if found else None


def asset_tags(page):
    ids = re.compile(r'^ctz-(select2-style|admin-style|select2-script|admin-script)(-js(-extra|-before|-after)?|-css)$')
    found = []
    for match in re.finditer(r'<script\b[^>]*>.*?</script>|<link\b[^>]*>', page or '', re.S):
        ident = re.search(r'\bid=["\']([^"\']+)["\']', match.group(0))
        if ident and ids.match(ident.group(1)):
            found.append(match.group(0))
    return found


def editor(side, site, out):
    ident = FIRST + 1
    admin = cf7cf.Client(site)
    admin.log_in()
    screen = cf7cf.editor_screen(side, ident).replace('wpcf7cf-conditional-panel', 'webhook-panel')
    status, page, _ = admin.request(screen)
    result = {'form': str(ident), 'page': status, 'panel': panel(page), 'tags': inline_tags(page),
              'assets': asset_tags(page)}
    fields = cf7cf.form_fields(page, 'wpcf7-admin-form-element')
    edits = dict(EDITOR_FIELDS)
    sent = [(k, v) for k, v in fields if k not in edits and not k.startswith('ctz-webhook-')]
    sent += EDITOR_FIELDS + [('wpcf7-save', 'Save')]
    status, _, headers = admin.request(screen, sent)
    result['save'] = {'status': status, 'redirects': bool(headers.get('Location'))}
    _, page, _ = admin.request(screen)
    result['save']['panel'] = panel(page)
    # A save of the tab as shown, which PHP's save unslashes again.
    fields = cf7cf.form_fields(page, 'wpcf7-admin-form-element') + [('wpcf7-save', 'Save')]
    status, _, _ = admin.request(screen, fields)
    _, page, _ = admin.request(screen)
    result['resave'] = {'status': status, 'panel': panel(page)}
    listing = cf7cf.admin_path(side, 'admin') + '?page=wpcf7'
    _, page_list, _ = admin.request(listing)
    links = [html.unescape(link) for link in re.findall(r'href="([^"]*action=copy[^"]*)"', page_list)]
    link = next((link for link in links if re.search(rf'[?&]post={ident}(?:&|$)', link)), None)
    result['copy'] = {'link': bool(link)}
    if link:
        status, _, headers = admin.request(urllib.parse.urlsplit(link)._replace(scheme='', netloc='').geturl())
        made = re.search(r'[?&]post=([0-9]+)', headers.get('Location') or '')
        result['copy']['status'] = status
        if made:
            _, copied, _ = admin.request(screen.replace(f'post={ident}', f'post={made.group(1)}'))
            result['copy']['panel'] = panel(copied)
    ajax = cf7cf.admin_path(side, 'admin-ajax')
    nonce = re.search(r'data-nonce="([0-9a-f]+)"', page or '')
    result['delete'] = {}
    for name, data in (('bad nonce', [('action', 'ctz_delete_uploads'), ('form_id', str(ident)), ('nonce', 'bad')]),
                       ('no form', [('action', 'ctz_delete_uploads'), ('form_id', '0'), ('nonce', 'bad')])):
        status, text, _ = admin.request(ajax, data)
        result['delete'][name] = [status, text]
    if nonce:
        status, text, _ = admin.request(ajax, [('action', 'ctz_delete_uploads'), ('form_id', str(ident)),
                                               ('nonce', nonce.group(1))])
        result['delete']['nonce'] = status

    module = cf7()
    browser = module.Browser()
    try:
        start = len(browser.events)
        module.log_in(browser, site)
        browser.goto(site + screen)
        browser.until('!!(window.jQuery && jQuery("#webhook-panel").length)')
        time.sleep(1)
        result['browser'] = {
            'select2': browser.js('[typeof jQuery.fn.select2, jQuery("#webhook-panel .select2-container").length]'),
            'templates': browser.js('jQuery("#webhook-panel select option").map((i, o) => o.value).get()'),
            'preview': browser.js('jQuery("#ctz-webhook-preview").text()'),
            'accordions': browser.js('jQuery("#webhook-panel .ctz-accordion-trigger, #webhook-panel [aria-expanded]").length'),
            'tags': browser.js('JSON.stringify(window.CTZ_ADMIN_TAGS)'),
            'console': module.console(browser, start),
        }
    finally:
        browser.close()
    with open(out, 'w') as stream:
        json.dump(result, stream, indent=1, sort_keys=True)


class Receiver(http.server.BaseHTTPRequestHandler):
    """Keeps each request as a JSON line and answers the status of a
    /status/<code> path, 200 otherwise."""

    def answer(self):
        length = int(self.headers.get('Content-Length') or 0)
        body = self.rfile.read(length) if length else b''
        kept = {'method': self.command, 'path': self.path, 'headers': [[k.lower(), v] for k, v in self.headers.items()],
                'body': body.decode('utf-8', 'backslashreplace')}
        with open(self.server.log, 'a') as stream:
            stream.write(json.dumps(kept, ensure_ascii=False) + '\n')
        found = re.match(r'/status/([0-9]{3})', self.path)
        code = int(found.group(1)) if found else 200
        reply = b'{"received":true}'
        self.send_response(code)
        self.send_header('Content-Type', 'application/json')
        self.send_header('X-Receiver', 'kept')
        self.send_header('Content-Length', str(len(reply)))
        self.end_headers()
        if self.command != 'HEAD':
            self.wfile.write(reply)

    do_GET = do_POST = do_PUT = do_PATCH = do_DELETE = do_HEAD = do_OPTIONS = answer

    def log_message(self, *args):
        pass


def receiver(port, log):
    server = http.server.ThreadingHTTPServer(('0.0.0.0', int(port)), Receiver)
    server.log = log
    server.serve_forever()


# What the two clients send of their own: PHP's cURL and the host's client
# differ there by design, so these headers are kept apart.
TRANSPORT = {'accept', 'accept-encoding', 'connection', 'content-length', 'host', 'user-agent', 'referer'}


def requests(path):
    kept = []
    try:
        stream = open(path)
    except FileNotFoundError:
        return kept
    with stream:
        for line in stream:
            got = json.loads(line)
            got['transport'] = sorted(h for h in got['headers'] if h[0] in TRANSPORT)
            got['headers'] = [h for h in got['headers'] if h[0] not in TRANSPORT]
            kept.append(got)
    return kept


# The differences the port makes by design, each side's text made the same.
EXPECTED = [
    ('select2 bundled', r'https://cdnjs\.cloudflare\.com/ajax/libs/select2/4\.0\.9/(?:js|css)/', 'http://wp.test/wp-content/plugins/cf7-to-zapier/select2/'),
    ('templates bundled', r'https://cf7-to-webhook\.valney\.dev/templates\.json', 'http://wp.test/wp-content/plugins/cf7-to-zapier/templates.json'),
    ('no uploads to delete', r'data-nonce=\\"%nonce%\\" (?:disabled=\\"disabled\\" )?id=', 'data-nonce=\\"%nonce%\\" id='),
    ('no uploads summary', r'(uploads-summary\\">)(?:No files uploaded with this form\.|This port sends no files[^<]*)', r'\1%summary%'),
    ('delete refused', r'"nonce": (?:200|501)', '"nonce": "%deleted%"'),
]


def normalized(text):
    text = text.replace('/wp-content/plugins/hyscribe-contact-forms/', '/wp-content/plugins/contact-form-7/')
    text = text.replace('/wp-content/plugins/hyscribe-cf7-webhook/', '/wp-content/plugins/cf7-to-zapier/')
    for _, pattern, same in EXPECTED:
        text = re.sub(pattern, same, text)
    return text


def compare(folder):
    import difflib
    sides = {}
    for check in ('submit', 'editor'):
        for side in ('php', 'hyscribe'):
            with open(f'{folder}/{side}-{check}.json') as stream:
                sides.setdefault(check, []).append(normalized(stream.read()).splitlines())
    for kept in ('meta', 'copy-meta'):
        for side in ('php', 'hyscribe'):
            with open(f'{folder}/{side}-{kept}.txt') as stream:
                sides.setdefault(kept, []).append(stream.read().splitlines())
    both = [requests(f'{folder}/{side}-requests.jsonl') for side in ('php', 'hyscribe')]
    sides['requests'] = [json.dumps([{k: v for k, v in r.items() if k != 'transport'} for r in got], indent=1,
                                    ensure_ascii=False).splitlines() for got in both]
    sides['mail'] = [json.dumps(cf7cf.mails(f'{folder}/{side}-mail.jsonl'), indent=1, ensure_ascii=False).splitlines()
                     for side in ('php', 'hyscribe')]
    failed = False
    for what, (php_side, hs_side) in sides.items():
        if php_side == hs_side:
            print(f'SAME {what}')
            continue
        failed = True
        print(f'DIFF {what}')
        print('\n'.join(difflib.unified_diff(php_side, hs_side, 'php', 'hyscribe', lineterm='')))
    print('EXPECTED (made the same): ' + ', '.join(name for name, _, _ in EXPECTED))
    print('TRANSPORT (expected to differ)')
    for side, got in zip(('php', 'hyscribe'), both):
        print(f'  {side}: {json.dumps(got[0]["transport"] if got else None)}')
    sys.exit(1 if failed else 0)


def golden(folder, out):
    """PHP's side as the logic package's golden: each form, what PHP had in
    $_POST, its answer, and the requests PHP sent for it, in order."""
    answers = json.load(open(f'{folder}/php-submit.json'))
    sent = requests(f'{folder}/php-requests.jsonl')
    with open(out, 'w') as stream:
        for at, (title, props, template, values) in enumerate(FORMS):
            post = {}
            for name, value in values:
                if name.endswith('[]'):
                    post.setdefault(name[:-2], []).append(value)
                else:
                    post[name] = value
            mine = [r for r in sent if re.search(rf'[?&]f={at}(?:&|$)', r['path'])]
            answer = answers[title]
            stream.write(json.dumps({'title': title, 'id': FIRST + at, 'props': dict(BASE, **props), 'template': template,
                                     'post': post, 'status': answer.get('status'), 'message': answer.get('message'),
                                     'requests': [{k: v for k, v in r.items() if k != 'transport'} for r in mine]},
                                    ensure_ascii=False) + '\n')


if __name__ == '__main__':
    command, *args = sys.argv[1:]
    {'activate': activate, 'forms': forms, 'submit': submit, 'editor': editor, 'receiver': receiver,
     'compare': compare, 'golden': golden}[command](*args)
