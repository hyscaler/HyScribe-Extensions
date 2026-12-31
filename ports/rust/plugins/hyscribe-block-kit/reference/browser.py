# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The browser half of browser.sh, run with python3 -I in the pinned
# Playwright image, whose headless Chromium it drives through the DevTools
# protocol over --remote-debugging-pipe, with Python's standard library
# only (the image carries the browsers, not Playwright's Python package):
#   browser.py run <site> <screen> <page> <out.json>
#       Getwid's settings screen as the administrator, <screen> the path of
#       options-general.php (/wp-admin/options-general.php or
#       /hs-admin/options-general): each tab, then each form changed and
#       saved as a person does (with values the browser would not send
#       typed into fields made to take them), the screen after each save,
#       the page <page> of the site as a visitor after the saves, and the
#       screen as an editor
#   browser.py compare <php.json> <hyscribe.json>
#       exit 1 when the sides differ, apart from the token field: HyScribe
#       shows its note under it and never saves it, so after the General
#       save PHP shows the typed token and HyScribe the stored one; the
#       field's value on each screen is kept apart as `token` and checked
#       for that
# What a person saw is written into <out.json>: each screen's .wrap, its
# notices, its status and address, and the console's errors.

import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import threading
import time
import urllib.request

CHROME = '/ms-playwright/chromium-1148/chrome-linux/chrome'
ADMIN = ('admin', 'reference-only-password')
EDITOR = ('editor', 'reference-only-password')

# The values typed into the General tab; test values, no real keys.
GENERAL = {
    '#getwid_instagram_token': 'test-instagram-token',
    '#getwid_instagram_cache_timeout': '15',
    '#getwid_google_api_key': 'test-google-maps-key',
    '#getwid_mailchimp_api_key': 'test-mailchimp-key-us1',
    '#getwid_contact_form_recipient_email': ' owner@example.test ',
    '#getwid_recaptcha_v2_site_key': 'test-recaptcha-site-key',
    '#getwid_recaptcha_v2_secret_key': 'test-recaptcha-secret-key',
}


class Browser:
    """One headless Chromium and one page, driven over the DevTools pipe."""

    def __init__(self):
        self.profile = tempfile.mkdtemp(prefix='getwid-browser-')
        to_chrome, self.commands = os.pipe()
        self.answers, from_chrome = os.pipe()
        flags = ['--headless=new', '--no-sandbox', '--disable-gpu', '--no-first-run',
                 '--disable-background-networking', '--disable-extensions',
                 '--remote-debugging-pipe', f'--user-data-dir={self.profile}', 'about:blank']
        # Chromium reads the protocol from descriptor 3 and writes to 4.
        line = f'exec "$0" "$@" 3<&{to_chrome} 4>&{from_chrome}'
        self.process = subprocess.Popen(['sh', '-c', line, CHROME, *flags],
                                        pass_fds=(to_chrome, from_chrome),
                                        stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        os.close(to_chrome)
        os.close(from_chrome)
        self.next = 0
        self.lock = threading.Lock()
        self.replies = {}
        self.events = []
        self.cond = threading.Condition(self.lock)
        threading.Thread(target=self.read, daemon=True).start()
        target = self.send('Target.createTarget', {'url': 'about:blank'})['targetId']
        attached = self.send('Target.attachToTarget', {'targetId': target, 'flatten': True})
        self.session = attached['sessionId']
        for domain in ('Page', 'Network', 'Runtime', 'Log'):
            self.call(f'{domain}.enable')

    def read(self):
        pending = b''
        with os.fdopen(self.answers, 'rb', buffering=0) as stream:
            while True:
                chunk = stream.read(65536)
                if not chunk:
                    return
                pending += chunk
                while b'\0' in pending:
                    message, pending = pending.split(b'\0', 1)
                    message = json.loads(message)
                    with self.cond:
                        if 'id' in message:
                            self.replies[message['id']] = message
                        else:
                            self.events.append(message)
                        self.cond.notify_all()

    def send(self, method, params=None, session=None):
        with self.lock:
            self.next += 1
            ident = self.next
        message = {'id': ident, 'method': method, 'params': params or {}}
        if session:
            message['sessionId'] = session
        os.write(self.commands, json.dumps(message).encode() + b'\0')
        deadline = time.time() + 30
        with self.cond:
            while ident not in self.replies:
                if not self.cond.wait(deadline - time.time()):
                    raise RuntimeError(f'{method}: no answer')
            reply = self.replies.pop(ident)
        if 'error' in reply:
            raise RuntimeError(f'{method}: {reply["error"]}')
        return reply.get('result', {})

    def call(self, method, params=None):
        return self.send(method, params, self.session)

    def wait_event(self, method, since, timeout=30):
        deadline = time.time() + timeout
        with self.cond:
            while True:
                for event in self.events[since:]:
                    if event.get('method') == method:
                        return event
                if not self.cond.wait(max(0, deadline - time.time())) and time.time() > deadline:
                    raise RuntimeError(f'no {method}')

    def js(self, expression):
        answer = self.call('Runtime.evaluate', {'expression': expression, 'awaitPromise': True,
                                                'returnByValue': True})
        if 'exceptionDetails' in answer:
            raise RuntimeError(f'{expression}: {answer["exceptionDetails"]}')
        return answer['result'].get('value')

    def click(self, selector):
        box = self.js(f'(() => {{ const e = document.querySelector({json.dumps(selector)});'
                      ' e.scrollIntoView({block: "center"}); const r = e.getBoundingClientRect();'
                      ' return [r.left + r.width / 2, r.top + r.height / 2]; })()')
        for kind in ('mousePressed', 'mouseReleased'):
            self.call('Input.dispatchMouseEvent', {'type': kind, 'x': box[0], 'y': box[1],
                                                   'button': 'left', 'clickCount': 1})

    def type(self, selector, text):
        """Clears the field and types the text into it."""
        self.js(f'document.querySelector({json.dumps(selector)}).value = ""')
        self.click(selector)
        self.call('Input.insertText', {'text': text})

    def close(self):
        self.process.kill()
        self.process.wait()
        shutil.rmtree(self.profile, ignore_errors=True)


def loaded(browser, since):
    """The status of the document a navigation from `since` loaded."""
    browser.wait_event('Page.loadEventFired', since)
    answered = [event['params']['response']['status'] for event in browser.events[since:]
                if event.get('method') == 'Network.responseReceived'
                and event['params'].get('type') == 'Document']
    return answered[-1] if answered else None


def console(browser, since):
    """The console's errors and the page's uncaught exceptions."""
    found = []
    for event in browser.events[since:]:
        params = event.get('params', {})
        if event.get('method') == 'Runtime.exceptionThrown':
            found.append(params['exceptionDetails'].get('text'))
        elif event.get('method') == 'Log.entryAdded' and params['entry']['level'] == 'error':
            found.append(params['entry']['text'])
        elif event.get('method') == 'Runtime.consoleAPICalled' and params['type'] == 'error':
            found.append(' '.join(str(arg.get('value', arg.get('description'))) for arg in params['args']))
    return found


def log_in(browser, site, user):
    browser.call('Network.clearBrowserCookies')
    since = len(browser.events)
    browser.call('Page.navigate', {'url': f'{site}/wp-login.php'})
    loaded(browser, since)
    browser.type('#user_login', user[0])
    browser.type('#user_pass', user[1])
    since = len(browser.events)
    browser.click('#wp-submit')
    loaded(browser, since)


def seen(browser, since, status):
    """What the screen shows once it settled."""
    time.sleep(0.3)
    return {
        'status': status,
        'url': browser.js('location.pathname.replace(/\\.php$/, "") + location.search'),
        'wrap': browser.js('(document.querySelector(".wrap") || {}).outerHTML || null'),
        'token': browser.js('(document.querySelector("#getwid_instagram_token") || {}).value ?? null'),
        'notices': browser.js('Array.from(document.querySelectorAll("#wpbody-content .notice p,'
                              ' #wpbody-content .updated p, #wpbody-content .error p"),'
                              ' p => p.textContent.trim())'),
        'console': console(browser, since),
    }


def visit(browser, url):
    since = len(browser.events)
    browser.call('Page.navigate', {'url': url})
    return seen(browser, since, loaded(browser, since))


def submit(browser):
    since = len(browser.events)
    browser.click('#submit')
    return seen(browser, since, loaded(browser, since))


def front(site, page):
    """The lines of the page that are Getwid's, as extract.awk keeps them."""
    with urllib.request.urlopen(site + page, timeout=30) as answer:
        html = answer.read().decode()
    kept = []
    patterns = [r"<style id=\"(getwid|slick|animate)", r"<link rel='stylesheet' id='(getwid|slick|animate)",
                r'<script[^>]* id="(getwid|slick)[^"]*-js"', r'block is disabled', r'max-width: \d']
    keep = False
    for line in html.splitlines():
        if keep:
            kept.append(line)
            keep = '</style>' not in line
            continue
        if any(re.search(pattern, line) for pattern in patterns):
            kept.append(line)
            keep = line.startswith('<style') and '</style>' not in line
    return kept


def run(site, screen, page, out):
    result = {}
    browser = Browser()
    tab = f'{site}{screen}?page=getwid&active_tab='
    try:
        log_in(browser, site, ADMIN)
        for name in ('general', 'appearance', 'blocks', 'post_templates', 'nope'):
            result[f'tab-{name}'] = visit(browser, tab + name)
        result['plain'] = visit(browser, f'{site}{screen}?page=getwid')
        # General: every field typed, the email with spaces options.php trims.
        visit(browser, tab + 'general')
        for selector, text in GENERAL.items():
            browser.type(selector, text)
        result['save-general'] = submit(browser)
        # Appearance: a width that is no number and a checked box sending
        # `false`, then a width with spaces and the box as it is.
        visit(browser, tab + 'appearance')
        browser.js('(() => { const w = document.querySelector("#getwid_section_content_width");'
                   ' w.type = "text"; const s = document.querySelector("#getwid_smooth_animation");'
                   ' s.value = "false"; s.checked = true; })()')
        browser.type('#getwid_section_content_width', '12px')
        result['save-appearance-odd'] = submit(browser)
        browser.js('document.querySelector("#getwid_section_content_width").type = "text"')
        browser.type('#getwid_section_content_width', ' 900 ')
        browser.click('#getwid_smooth_animation')
        result['save-appearance'] = submit(browser)
        # Blocks: all selected with Getwid's own button and back, then two
        # checked, one sending `off`, and a post template part's setting,
        # which the tab does not list, sent beside them.
        visit(browser, tab + 'blocks')
        browser.click('#getwid-disabled-blocks-select-all')
        result['select-all'] = browser.js('document.querySelectorAll("#getwid-disabled-blocks input:checked").length')
        browser.click('#getwid-disabled-blocks-deselect-all')
        result['deselect-all'] = browser.js('document.querySelectorAll("#getwid-disabled-blocks input:checked").length')
        browser.click('[id="getwid/testimonial::disabled"]')
        browser.js('(() => { const a = document.querySelector(\'[id="getwid/accordion::disabled"]\');'
                   ' a.value = "off"; a.checked = true; const h = document.createElement("input");'
                   ' h.type = "hidden"; h.name = "getwid/template-post-title::disabled"; h.value = "yes";'
                   ' document.querySelector("#getwid-disabled-blocks").appendChild(h); })()')
        result['save-blocks'] = submit(browser)
        result['after-general'] = visit(browser, tab + 'general')
        result['after-appearance'] = visit(browser, tab + 'appearance')
        result['front'] = front(site, page)
        log_in(browser, site, EDITOR)
        since = len(browser.events)
        browser.call('Page.navigate', {'url': tab + 'general'})
        result['editor'] = {'status': loaded(browser, since),
                            'text': browser.js('document.body.textContent.trim()')}
    finally:
        browser.close()
    with open(out, 'w') as stream:
        json.dump(result, stream, indent=1, sort_keys=True)


# HyScribe's note under the token field, and the refresh link the field
# shows for a token that is not empty.
NOTE = re.compile(r'<p class="description">The Instagram access token can only be changed on a WordPress site for now\.</p>\n\t\t')
TOKEN = re.compile(r'(id="getwid_instagram_token" name="getwid_instagram_token" class="regular-text" value=")[^"]*')
REFRESH = re.compile(r'\t\t\t<a href="[^"]*refresh_instagram_token2[^"]*" class="button button-default">Refresh Access Token</a>\n\t\t\t')


def normalized(value):
    """A side's result with what differs by design made the same: hs-admin's
    addresses (its folder, and its screens without `.php`, the form's
    `options.php` among them), nonces, the referer settings_fields() keeps,
    and the plugin's folder in its files' URLs."""
    if isinstance(value, dict):
        return {key: normalized(item) for key, item in value.items() if key != 'token'}
    if isinstance(value, list):
        return [normalized(item) for item in value]
    if isinstance(value, str):
        value = value.replace('/wp-content/plugins/hyscribe-block-kit/', '/wp-content/plugins/getwid/')
        value = re.sub(r'/wp-admin/([a-z-]+)\.php', r'/hs-admin/\1', value).replace('/wp-admin/', '/hs-admin/')
        value = value.replace('<form action="options.php"', '<form action="options"')
        value = re.sub(r'nonce=[0-9a-f]{10}', 'nonce=%nonce%', value)
        value = re.sub(r'(name="_wpnonce" value=")[0-9a-f]{10}', r'\1%nonce%', value)
        value = REFRESH.sub('', TOKEN.sub(r'\1%token%', NOTE.sub('', value)))
        return re.sub(r'(name="_wp_http_referer" value=")[^"]*', r'\1%referer%', value)
    return value


def tokens(result):
    return {key: item['token'] for key, item in result.items() if isinstance(item, dict) and 'token' in item}


def compare(php, hyscribe):
    sides, results = [], []
    for path in (php, hyscribe):
        with open(path) as stream:
            results.append(json.load(stream))
        sides.append(json.dumps(normalized(results[-1]), indent=1, sort_keys=True).splitlines())
    # The token field: the same before the General save (empty, as stored
    # at the start), then the typed token on PHP and the stored one, left
    # unchanged, on HyScribe; HyScribe's note on each screen of the tab.
    php_tokens, hs_tokens = tokens(results[0]), tokens(results[1])
    saved = {'save-general', 'save-appearance-odd', 'save-appearance', 'save-blocks', 'after-general', 'after-appearance'}
    expected = {key: ('' if key in saved and item is not None else item) for key, item in php_tokens.items()}
    general = [key for key, item in results[0].items() if isinstance(item, dict) and item.get('token') is not None]
    notes = all(NOTE.search(results[1][key]['wrap'] or '') for key in general)
    typed = all(php_tokens[key] == 'test-instagram-token' for key in saved if php_tokens.get(key) is not None)
    if hs_tokens != expected or not notes or not typed or not general:
        print(f'token field: PHP {php_tokens}, HyScribe {hs_tokens}, note on every General screen: {notes}')
        sys.exit(1)
    print('token field: HyScribe shows the stored token with its note, PHP the typed one after its save')
    if sides[0] == sides[1]:
        print('PHP and HyScribe match')
        return
    import difflib
    print('\n'.join(difflib.unified_diff(sides[0], sides[1], 'php', 'hyscribe', lineterm='')))
    sys.exit(1)


if __name__ == '__main__':
    if sys.argv[1] == 'run':
        run(*sys.argv[2:6])
    elif sys.argv[1] == 'compare':
        compare(sys.argv[2], sys.argv[3])
    else:
        sys.exit(f'unknown command {sys.argv[1]}')
