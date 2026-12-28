# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The browser half of browser.sh, run with python3 -I in the pinned
# Playwright image, whose headless Chromium it drives through the DevTools
# protocol over --remote-debugging-pipe, with Python's standard library
# only (the image carries the browsers, not Playwright's Python package):
#   browser.py activate <site> <out.json>   log in as the administrator and
#                                           activate HyScribe Contact Forms
#                                           from the Plugins screen
#   browser.py check <site> <page> <out.json>
#                                           the form's page: its script tags,
#                                           a valid submission, one with
#                                           errors and one with JavaScript off
#   browser.py sink <port> <log>            a mail relay on 127.0.0.1 that
#                                           keeps each message's envelope
#   browser.py compare <php.json> <hyscribe.json>
#                                           exit 1 when the sides differ
# The check types into the fields and clicks the submit button as a person
# does, then waits for the form's data-status to settle, and writes what a
# person and the network saw into <out.json>: the requests to
# contact-form-7/v1 with their status, each feedback answer (its
# posted_data_hash left out, as it is a keyed hash), the form's status,
# the response output, the tips under the fields and the console's errors.

import json
import os
import re
import socketserver
import subprocess
import sys
import threading
import time
import urllib.parse
import urllib.request

CHROME = '/ms-playwright/chromium-1148/chrome-linux/chrome'
ADMIN = ('admin', 'reference-only-password')
ADMIN_NAME = 'HyScribe Contact Forms'


class Browser:
    """One headless Chromium and one page, driven over the DevTools pipe."""

    def __init__(self):
        to_chrome, self.commands = os.pipe()
        self.answers, from_chrome = os.pipe()
        flags = ['--headless=new', '--no-sandbox', '--disable-gpu', '--no-first-run',
                 '--disable-background-networking', '--disable-extensions',
                 '--remote-debugging-pipe', '--user-data-dir=/tmp/cf7-browser', 'about:blank']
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

    def goto(self, url):
        since = len(self.events)
        self.call('Page.navigate', {'url': url})
        self.wait_event('Page.loadEventFired', since)

    def js(self, expression):
        answer = self.call('Runtime.evaluate', {'expression': expression, 'awaitPromise': True,
                                                'returnByValue': True})
        if 'exceptionDetails' in answer:
            raise RuntimeError(f'{expression}: {answer["exceptionDetails"]}')
        return answer['result'].get('value')

    def until(self, expression, timeout=20):
        deadline = time.time() + timeout
        while time.time() < deadline:
            value = self.js(expression)
            if value:
                return value
            time.sleep(0.1)
        raise RuntimeError(f'timed out: {expression}')

    def click(self, selector):
        box = self.js(f'(() => {{ const e = document.querySelector({json.dumps(selector)});'
                      ' e.scrollIntoView({block: "center"}); const r = e.getBoundingClientRect();'
                      ' return [r.left + r.width / 2, r.top + r.height / 2]; })()')
        for kind in ('mousePressed', 'mouseReleased'):
            self.call('Input.dispatchMouseEvent', {'type': kind, 'x': box[0], 'y': box[1],
                                                   'button': 'left', 'clickCount': 1})

    def type(self, selector, text):
        self.click(selector)
        self.call('Input.insertText', {'text': text})

    def close(self):
        self.process.kill()
        self.process.wait()


def fields(form, values):
    """Types each value into its field of the form, by name."""
    return [(f'{form} [name="{name}"]', value) for name, value in values]


def log_in(browser, site):
    browser.goto(f'{site}/wp-login.php')
    browser.type('#user_login', ADMIN[0])
    browser.type('#user_pass', ADMIN[1])
    since = len(browser.events)
    browser.click('#wp-submit')
    browser.wait_event('Page.loadEventFired', since)


def activate(site, out):
    """Activates the plugin from its row's Activate link, as the
    administrator does, and keeps the notice the screen answered with."""
    browser = Browser()
    try:
        log_in(browser, site)
        steps = []
        for _ in range(2):
            browser.goto(f'{site}/hs-admin/plugins')
            row = browser.js(
                '(() => { for (const row of document.querySelectorAll("#the-list tr")) {'
                f' if (!row.textContent.includes({json.dumps(ADMIN_NAME)})) continue;'
                ' const a = row.querySelector(".activate a");'
                ' return [row.className, a ? a.href : null]; } return null; })()')
            if not row or 'active' in row[0].split():
                steps.append({'row': row and row[0]})
                break
            browser.goto(row[1])
            notice = browser.js('Array.from(document.querySelectorAll(".notice p, .error p"),'
                                ' p => p.textContent.trim())')
            steps.append({'row': row[0], 'notices': notice})
        with open(out, 'w') as stream:
            json.dump(steps, stream, indent=1)
        if steps[-1].get('row') != 'active':
            raise SystemExit(f'{ADMIN_NAME} is not active: {steps}')
    finally:
        browser.close()


SCRIPT_IDS = re.compile(r'^(wp-hooks|wp-i18n|swv|contact-form-7)(-js(-before|-after)?|-css)$')


def tags(site, page):
    """The page's tags of Contact Form 7's scripts and stylesheet, and their
    dependencies, as served."""
    with urllib.request.urlopen(site + page, timeout=30) as answer:
        html = answer.read().decode()
    found = []
    for match in re.finditer(r'<(script|link)\b[^>]*>(?:.*?</script>)?', html, re.S):
        ident = re.search(r'\bid=["\']([^"\']+)["\']', match.group(0))
        if ident and SCRIPT_IDS.match(ident.group(1)):
            found.append(match.group(0))
    return found


def submission(browser, site, page, values):
    """Types the values into the form and sends it, then what came back."""
    since = len(browser.events)
    browser.goto(site + page)
    form = '.wpcf7 form'
    browser.until(f'document.querySelector({json.dumps(form)})')
    initial = browser.js(f'document.querySelector({json.dumps(form)}).dataset.status')
    js_class = browser.js('document.querySelector(".wpcf7").className')
    for selector, value in fields(form, values):
        browser.type(selector, value)
    sent = len(browser.events)
    browser.click(f'{form} .wpcf7-submit')
    browser.until(f'!["init", "submitting"].includes(document.querySelector({json.dumps(form)}).dataset.status)')
    # The answer's body and any request after it.
    time.sleep(1)
    status = browser.js(f'document.querySelector({json.dumps(form)}).dataset.status')
    output = browser.js('document.querySelector(".wpcf7-response-output").textContent')
    tips = browser.js('Array.from(document.querySelectorAll(".wpcf7-not-valid-tip"), '
                      'tip => [tip.closest("[data-name]").dataset.name, tip.textContent])')
    reader = browser.js('document.querySelector(".screen-reader-response").textContent')
    return {'before': {'status': initial, 'class': js_class},
            'after': {'status': status, 'output': output, 'tips': tips, 'screen_reader': reader},
            'requests': requests(browser, since, sent),
            'console': console(browser, since)}


def requests(browser, since, sent):
    """Requests to Contact Form 7's routes from `since`, the answers' bodies
    kept for those from `sent`."""
    seen, done = {}, []
    for at, event in enumerate(browser.events[since:], since):
        params = event.get('params', {})
        if event.get('method') == 'Network.requestWillBeSent':
            url = params['request']['url']
            if 'contact-form-7' in urllib.parse.unquote(url) and ('wp-json' in url or 'rest_route' in url):
                seen[params['requestId']] = {'method': params['request']['method'], 'route': route(url),
                                             'after_submit': at >= sent}
        elif event.get('method') == 'Network.responseReceived' and params['requestId'] in seen:
            seen[params['requestId']]['status'] = params['response']['status']
        elif event.get('method') == 'Network.loadingFinished' and params['requestId'] in seen:
            done.append(params['requestId'])
    for ident in done:
        request = seen[ident]
        if request['method'] == 'POST':
            body = browser.call('Network.getResponseBody', {'requestId': ident})['body']
            answer = json.loads(body)
            answer.pop('posted_data_hash', None)
            request['answer'] = answer
    return list(seen.values())


def route(url):
    """A REST URL's route, as either permalink form gives it."""
    parts = urllib.parse.urlsplit(url)
    query = urllib.parse.parse_qs(parts.query)
    if 'rest_route' in query:
        return query['rest_route'][0]
    return parts.path.split('/wp-json', 1)[1]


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


def without_js(browser, site, page, values):
    """The same form sent with JavaScript off: a plain POST to the page."""
    browser.call('Emulation.setScriptExecutionDisabled', {'value': True})
    try:
        browser.goto(site + page)
        for selector, value in fields('.wpcf7 form', values):
            browser.type(selector, value)
        since = len(browser.events)
        browser.click('.wpcf7 form .wpcf7-submit')
        browser.wait_event('Page.loadEventFired', since)
        time.sleep(0.5)
        answered = [event['params']['response']['status'] for event in browser.events[since:]
                    if event.get('method') == 'Network.responseReceived'
                    and event['params'].get('type') == 'Document']
        if not browser.js('!!document.querySelector(".wpcf7 form")'):
            return {'status_code': answered, 'form': None, 'title': browser.js('document.title')}
        return {'url': browser.js('location.pathname + location.search + location.hash'),
                'status': browser.js('document.querySelector(".wpcf7 form").dataset.status'),
                'class': browser.js('document.querySelector(".wpcf7 form").className'),
                'output': browser.js('document.querySelector(".wpcf7-response-output").textContent'),
                'tips': browser.js('Array.from(document.querySelectorAll(".wpcf7-not-valid-tip"), '
                                   'tip => [tip.closest("[data-name]").dataset.name, tip.textContent])'),
                'values': browser.js('Array.from(document.querySelectorAll(".wpcf7 form [name^=your-]"), '
                                     'field => [field.name, field.value])')}
    finally:
        browser.call('Emulation.setScriptExecutionDisabled', {'value': False})


VALID = [('your-name', 'Ada Lovelace'), ('your-email', 'ada@example.test'),
         ('your-subject', 'Engines'), ('your-message', 'A note on the analytical engine.')]
INVALID = [('your-name', 'Ada Lovelace'), ('your-email', 'not-an-address'),
           ('your-subject', 'Engines')]


def check(site, page, out):
    browser = Browser()
    try:
        browser.goto(site + page)
        result = {'form': browser.js('document.querySelector(".wpcf7").dataset.wpcf7Id'),
                  'tags': tags(site, page),
                  'valid': submission(browser, site, page, VALID),
                  'invalid': submission(browser, site, page, INVALID),
                  'no_js_valid': without_js(browser, site, page, VALID),
                  'no_js_invalid': without_js(browser, site, page, INVALID)}
    finally:
        browser.close()
    with open(out, 'w') as stream:
        json.dump(result, stream, indent=1, sort_keys=True)


def normalized(value, form):
    """A side's result with what may differ by design made the same: the
    form's post id, which each side's activation gives the first form, and
    the plugin's folder in its files' URLs, which HyScribe names by the
    port's id rather than the replaced plugin's folder."""
    if isinstance(value, dict):
        return {key: '%form%' if key == 'contact_form_id' and str(item) == form
                else normalized(item, form) for key, item in value.items() if key != 'form'}
    if isinstance(value, list):
        return [normalized(item, form) for item in value]
    if isinstance(value, str):
        value = value.replace('/wp-content/plugins/hyscribe-contact-forms/', '/wp-content/plugins/contact-form-7/')
        return re.sub(rf'(?<=-f){form}(?=-)|(?<=/){form}(?=/)', '%form%', value)
    return value


def compare(php, hyscribe):
    sides = []
    for path in (php, hyscribe):
        with open(path) as stream:
            result = json.load(stream)
        sides.append(json.dumps(normalized(result, result['form']), indent=1, sort_keys=True).splitlines())
    if sides[0] == sides[1]:
        print('PHP and HyScribe match')
        return
    import difflib
    print('\n'.join(difflib.unified_diff(sides[0], sides[1], 'php', 'hyscribe', lineterm='')))
    sys.exit(1)


class Relay(socketserver.StreamRequestHandler):
    """Enough of SMTP to take a message: each one's sender and recipients
    are appended to the log as a JSON line."""

    def reply(self, line):
        self.wfile.write(line.encode() + b'\r\n')

    def handle(self):
        self.reply('220 sink')
        envelope = {'from': None, 'to': []}
        while True:
            line = self.rfile.readline().decode(errors='replace')
            if not line:
                return
            verb = line[:4].upper()
            if verb in ('EHLO', 'HELO'):
                self.reply('250 sink')
            elif verb == 'MAIL':
                envelope = {'from': line.split(':', 1)[1].strip(), 'to': []}
                self.reply('250 ok')
            elif verb == 'RCPT':
                envelope['to'].append(line.split(':', 1)[1].strip())
                self.reply('250 ok')
            elif verb == 'DATA':
                self.reply('354 go on')
                while self.rfile.readline() not in (b'.\r\n', b'.\n', b''):
                    pass
                with open(self.server.log, 'a') as stream:
                    stream.write(json.dumps(envelope) + '\n')
                self.reply('250 kept')
            elif verb == 'QUIT':
                self.reply('221 bye')
                return
            else:
                self.reply('250 ok')


def sink(port, log):
    socketserver.ThreadingTCPServer.allow_reuse_address = True
    server = socketserver.ThreadingTCPServer(('127.0.0.1', int(port)), Relay)
    server.log = log
    server.serve_forever()


if __name__ == '__main__':
    command, *args = sys.argv[1:]
    {'activate': activate, 'check': check, 'compare': compare, 'sink': sink}[command](*args)
