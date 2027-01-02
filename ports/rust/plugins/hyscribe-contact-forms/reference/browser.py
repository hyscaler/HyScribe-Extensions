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
#   browser.py fields <site> <page> <out.json> <file.json>
#                                           the form of quiz, count,
#                                           reflection, output and file
#                                           fields: its markup as the page
#                                           shows it, the count and the
#                                           reflections as a person types,
#                                           the quiz answered wrong and
#                                           right with no file chosen, and
#                                           into <file.json>, not compared,
#                                           the same with a file chosen
#   browser.py admin <site> <admin> <out.json> [check|save|save-tag]
#                                           the form editor as the
#                                           administrator, <admin> the path
#                                           of admin.php (/wp-admin/admin.php
#                                           or /hs-admin/admin): the admin
#                                           scripts and styles, the tabs, each
#                                           form-tag dialog and the text it
#                                           inserts, the unsaved changes
#                                           alert and the dry run; or a save
#                                           of the first form as it is, or
#                                           after a text field's tag
#   browser.py integration <site> <out.json>
#                                           the Integration page as the
#                                           administrator: reCAPTCHA and
#                                           Turnstile set up through their
#                                           forms, then the form sent with
#                                           passing and failing tokens, and
#                                           the page refused to an editor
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
import shutil
import socketserver
import subprocess
import sys
import tempfile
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
        # A profile of its own: one left by an earlier browser of the same
        # run would hand the new one over to it.
        self.profile = tempfile.mkdtemp(prefix='cf7-browser-')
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
        shutil.rmtree(self.profile, ignore_errors=True)


def fields(form, values):
    """Types each value into its field of the form, by name."""
    return [(f'{form} [name="{name}"]', value) for name, value in values]


def log_in(browser, site, user=ADMIN):
    browser.goto(f'{site}/wp-login.php')
    browser.type('#user_login', user[0])
    browser.type('#user_pass', user[1])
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


# What a person sees of the form's new fields.
SHOWN = ('(() => { const f = document.querySelector(".wpcf7 form");'
         ' const q = f.querySelector(".wpcf7-quiz-label");'
         ' return {enctype: f.enctype, question: q && q.textContent,'
         ' count: Array.from(f.querySelectorAll(".wpcf7-character-count"), c => [c.textContent, c.dataset.currentValue]),'
         ' reflection: Array.from(f.querySelectorAll("fieldset[data-reflection-of] output"), o => o.textContent),'
         ' output: Array.from(f.querySelectorAll("output[data-reflection-of]"), o => o.textContent),'
         ' file: Array.from(f.querySelectorAll("input[type=file]"), i => [i.name, i.accept, i.className])}; })()')


def fields_sent(browser, site, page, values, upload=None):
    """The form filled in and sent, a file chosen when `upload` is given."""
    since = len(browser.events)
    browser.goto(site + page)
    form = '.wpcf7 form'
    # The script reflects a field as it validates it on change, which it
    # does only once the schema request has answered.
    browser.until(f'document.querySelector({json.dumps(form)}).wpcf7?.schema')
    # The markup with the quiz's answer hash left out, which each side's
    # salt makes its own.
    markup = browser.js('document.querySelector(".wpcf7 form").outerHTML'
                        '.replace(/(_wpcf7_quiz_answer_q" value=")[0-9a-f]+/, "$1%hash%")')
    before = browser.js(SHOWN)
    for selector, value in fields(form, values):
        # Focused, not clicked: the theme scrolls smoothly, and a click at
        # where a field was before the scroll ended misses it.
        browser.js(f'document.querySelector({json.dumps(selector)}).focus()')
        browser.call('Input.insertText', {'text': value})
    # The script counts on input events and reflects on change, which
    # leaving the field fires.
    browser.js('document.activeElement.blur()')
    time.sleep(0.5)
    typed = browser.js(SHOWN)
    if upload:
        document = browser.call('DOM.getDocument')
        node = browser.call('DOM.querySelector', {'nodeId': document['root']['nodeId'],
                                                   'selector': f'{form} input[name="f"]'})
        browser.call('DOM.setFileInputFiles', {'nodeId': node['nodeId'], 'files': [upload]})
    sent = len(browser.events)
    browser.click(f'{form} .wpcf7-submit')
    try:
        browser.until(f'!["init", "submitting"].includes(document.querySelector({json.dumps(form)}).dataset.status)')
    except RuntimeError:
        # An answer the script cannot read, as a 501 is, leaves the form
        # as it was: its status is kept as it stands.
        if not upload:
            raise
    time.sleep(1)
    sent_requests = requests(browser, since, sent)
    for request in sent_requests:
        for item in request.get('answer', {}).get('quiz', {}).values():
            item[1] = '%hash%'
    return {'markup': markup, 'before': before, 'typed': typed,
            'after': {'status': browser.js(f'document.querySelector({json.dumps(form)}).dataset.status'),
                      'output': browser.js('document.querySelector(".wpcf7-response-output").textContent'),
                      'tips': browser.js('Array.from(document.querySelectorAll(".wpcf7-not-valid-tip"), '
                                         'tip => [tip.closest("[data-name]").dataset.name, tip.textContent])'),
                      'shown': browser.js(SHOWN)},
            'requests': sent_requests,
            'console': console(browser, since)}


def quiz_fields(site, page, out, file_out):
    wrong = [('q', '4'), ('m', 'Hello'), ('name', 'Ada')]
    right = [('q', ' 5 '), ('m', 'Hello there'), ('name', 'Ada Lovelace')]
    upload = '/tmp/cf7-upload.txt'
    with open(upload, 'w') as stream:
        stream.write('A note.\n')
    browser = Browser()
    try:
        browser.call('DOM.enable')
        # A headless page has no focus of its own: emulated, leaving a
        # field fires its change as on a person's screen.
        browser.call('Emulation.setFocusEmulationEnabled', {'enabled': True})
        browser.goto(site + page)
        result = {'form': browser.js('document.querySelector(".wpcf7").dataset.wpcf7Id'),
                  'wrong': fields_sent(browser, site, page, wrong),
                  'right': fields_sent(browser, site, page, right)}
        with_file = {'form': result['form'], 'right': fields_sent(browser, site, page, right, upload)}
    finally:
        browser.close()
    for path, value in ((out, result), (file_out, with_file)):
        with open(path, 'w') as stream:
            json.dump(value, stream, indent=1, sort_keys=True)


ADMIN_TAGS = ('link[id^="contact-form-7-admin"], script[id^="wpcf7-admin"]')
DEPENDENCIES = ('wp-hooks-js', 'wp-i18n-js', 'wp-url-js', 'wp-api-fetch-js', 'wpcf7-admin-js')
NONCES = re.compile(r'("(?:save|copy|delete)": ")[0-9a-f]+(")')


def screen(browser, url):
    """An admin screen: Contact Form 7's admin tags, the order its script's
    dependencies print in, whether the script read its settings, and the
    console's errors once it settled."""
    since = len(browser.events)
    browser.goto(url)
    time.sleep(1)
    tags = browser.js(f'Array.from(document.querySelectorAll({json.dumps(ADMIN_TAGS)}), '
                      'e => e.src || e.href ? e.outerHTML : e.textContent)')
    order = browser.js(f'Array.from(document.scripts, s => s.id).filter(id => {json.dumps(DEPENDENCIES)}.includes(id))')
    return {'tags': [NONCES.sub(r'\1%nonce%\2', tag) for tag in tags], 'dependencies': order,
            'settings': browser.js('typeof wpcf7 === "object" && wpcf7.apiSettings.namespace'),
            'console': console(browser, since)}


def unsaved(browser):
    """Whether leaving the page now asks first: the editor's beforeunload
    handler cancels the event when a field changed."""
    return browser.js('(() => { const e = new Event("beforeunload", {cancelable: true});'
                      ' window.dispatchEvent(e); return e.defaultPrevented; })()')


TEMPLATE = 'document.querySelector("textarea#wpcf7-form")'


FORM_TAB = '#contact-form-editor > [role="tablist"] > [aria-controls="form-panel"]'


def at_end(browser):
    """The template's caret put at its end, where a tag is inserted."""
    browser.js(f'(() => {{ const t = {TEMPLATE}; t.selectionStart = t.selectionEnd = t.value.length; }})()')


def tag_dialog(browser, target):
    """A form-tag generator opened from its button on the Form tab, its
    required box ticked and its values filled where it has them, its tag
    inserted where its button allows it: what it showed and inserted."""
    dialog = f'document.getElementById({json.dumps(target)})'
    original = browser.js(f'{TEMPLATE}.value')
    browser.click(FORM_TAB)
    at_end(browser)
    browser.click(f'[data-target="{target}"]')
    opened = browser.js(f'{dialog}.open')
    browser.js(f'''(() => {{ const d = {dialog};
        const required = d.querySelector('[data-tag-part="type-suffix"][type="checkbox"]');
        if (required) {{ required.checked = true; required.dispatchEvent(new Event('change', {{bubbles: true}})); }}
        const values = d.querySelector('[data-tag-part="value"]');
        if (values) {{ values.value = 'One\\nTwo "quoted"'; values.dispatchEvent(new Event('change', {{bubbles: true}})); }}
    }})()''')
    tag = browser.js(f'{dialog}.querySelector(\'[data-tag-part="tag"]\')?.value')
    insert = json.dumps(f'#{target} [data-taggen="insert-tag"]')
    enabled = browser.js(f'!!document.querySelector({insert}) && !document.querySelector({insert}).disabled')
    browser.click(f'#{target} [data-taggen="{"insert-tag" if enabled else "close-dialog"}"]')
    # The dialog's close event, a task of its own, inserts the tag.
    browser.until(f'!{dialog}.open')
    time.sleep(0.3)
    inserted = browser.js(f'{TEMPLATE}.value').removeprefix(original)
    return {'dialog': target, 'opened': opened, 'tag': tag, 'insert_enabled': enabled, 'inserted': inserted,
            'closed': not browser.js(f'{dialog}.open'), 'unsaved': unsaved(browser)}


def tag_dialogs(browser):
    """Each form-tag generator, the template put back after each."""
    browser.js('Math.random = () => 0.5')
    original = browser.js(f'{TEMPLATE}.value')
    found = []
    buttons = browser.js('Array.from(document.querySelectorAll(\'[data-taggen="open-dialog"]\'), b => b.dataset.target)')
    for target in buttons:
        found.append(tag_dialog(browser, target))
        browser.js(f'{TEMPLATE}.value = {json.dumps(original)}')
    return found


def tabs(browser):
    """Each tab clicked: the panel shown, the tab selected and the
    active-tab field a save sends."""
    found = []
    panels = browser.js('Array.from(document.querySelectorAll(\'#contact-form-editor > [role="tablist"] > [role="tab"]\'),'
                        ' t => t.getAttribute("aria-controls"))')
    for panel in panels:
        browser.click(f'#contact-form-editor > [role="tablist"] > [aria-controls="{panel}"]')
        found.append(browser.js('''(() => ({
            shown: Array.from(document.querySelectorAll('#contact-form-editor > [role="tabpanel"]'))
                .filter(p => !p.hidden).map(p => p.id),
            selected: Array.from(document.querySelectorAll('#contact-form-editor [role="tab"][aria-selected="true"]'), t => t.textContent.trim()),
            active: Array.from(document.querySelectorAll('input[name="active-tab"]'), i => i.value),
        }))()'''))
    return found


def dry_run(browser):
    """A change typed into the template: the dry run the script posts and
    the configuration errors it shows after. The template is put back."""
    original = browser.js(f'{TEMPLATE}.value')
    browser.click(FORM_TAB)
    since = len(browser.events)
    browser.click('textarea#wpcf7-form')
    at_end(browser)
    browser.call('Input.insertText', {'text': ' [text* your-name]'})
    browser.click('input#title')
    time.sleep(2)
    sent = []
    for event in browser.events[since:]:
        params = event.get('params', {})
        if event.get('method') == 'Network.requestWillBeSent' and 'contact-forms' in urllib.parse.unquote(params['request']['url']):
            sent.append(params['requestId'])
    answers = []
    for ident in sent:
        status = next((e['params']['response']['status'] for e in browser.events[since:]
                       if e.get('method') == 'Network.responseReceived' and e['params']['requestId'] == ident), None)
        body = json.loads(browser.call('Network.getResponseBody', {'requestId': ident})['body'])
        answers.append({'status': status, 'config_errors': body.get('config_errors')})
    shown = browser.js('Array.from(document.querySelectorAll("#contact-form-editor ul.config-error li"), li => li.textContent)')
    browser.js(f'{TEMPLATE}.value = {json.dumps(original)}')
    return {'requests': answers, 'errors_shown': shown}


def save(browser, url):
    """The Save button: the page it leads to, its notice and the template
    it shows."""
    since = len(browser.events)
    browser.click('#publishing-action [name="wpcf7-save"]')
    # A leave-page prompt is accepted and kept: a save asks none in PHP.
    deadline = time.time() + 30
    asked = []
    while not any(e.get('method') == 'Page.loadEventFired' for e in browser.events[since:]):
        if time.time() > deadline:
            raise RuntimeError(f'the save did not load a page: {browser.js("location.href")}')
        for event in browser.events[since:]:
            if event.get('method') == 'Page.javascriptDialogOpening' and event not in asked:
                asked.append(event)
                browser.call('Page.handleJavaScriptDialog', {'accept': True})
        time.sleep(0.1)
    time.sleep(1)
    return {'asked': [event['params']['type'] for event in asked], 'url': browser.js('location.search'),
            'notice': browser.js('Array.from(document.querySelectorAll(".notice p"), p => p.textContent.trim())'),
            'template': browser.js(f'{TEMPLATE}.value'),
            'console': console(browser, since)}


def admin(site, path, out, phase='check'):
    browser = Browser()
    try:
        log_in(browser, site)
        browser.goto(f'{site}{path}?page=wpcf7')
        edit = browser.js('document.querySelector("#the-list a.row-title").href')
        form = urllib.parse.parse_qs(urllib.parse.urlsplit(edit).query)['post'][0]
        result = {'form': form}
        if phase == 'check':
            result['list'] = screen(browser, f'{site}{path}?page=wpcf7')
            result['dashboard'] = screen(browser, f'{site}{path}?page=wpcf7-dashboard')
            result['new'] = screen(browser, f'{site}{path}?page=wpcf7-new')
            result['edit'] = screen(browser, edit)
            since = len(browser.events)
            result['unsaved_at_load'] = unsaved(browser)
            browser.type('input#title', ' changed')
            result['unsaved_after_typing'] = unsaved(browser)
            browser.js('document.querySelector("input#title").value = document.querySelector("input#title").defaultValue')
            result['unsaved_after_undo'] = unsaved(browser)
            result['tabs'] = tabs(browser)
            result['dialogs'] = tag_dialogs(browser)
            result['unsaved_after_dialogs'] = unsaved(browser)
            result['dry_run'] = dry_run(browser)
            result['console'] = console(browser, since)
        else:
            browser.goto(edit)
            if phase == 'save-tag':
                browser.js('Math.random = () => 0.5')
                result['dialog'] = tag_dialog(browser, 'tag-generator-panel-text')
            result['save'] = save(browser, edit)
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
        value = value.replace('/hs-admin/admin?', '/wp-admin/admin.php?').replace('/hs-admin/', '/wp-admin/')
        value = re.sub(r'(?<=_wpnonce=)[0-9a-f]+', '%nonce%', value)
        return re.sub(rf'(?<=-f){form}(?=-)|(?<=/){form}(?=/)|(?<=post=){form}\b|(?<=_){form}\b', '%form%', value)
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


# The services' test keys; integration-browser.sh's verify server answers
# for them, and no real key is used.
KEYS = {'recaptcha': ('test-recaptcha-site-key', 'test-recaptcha-secret-key-0123'),
        'turnstile': ('test-turnstile-site-key', 'test-turnstile-secret-key-4567')}

# The services' API scripts, which load from their own hosts, are blocked;
# these stand in for them: reCAPTCHA's execute() answers the run's token and
# each Turnstile widget gets the hidden field the real one adds.
STUBS = """
window.grecaptcha = {ready: f => f(), execute: () => Promise.resolve(window.cf7Tokens.recaptcha)};
window.turnstile = {reset: () => {}};
document.addEventListener('DOMContentLoaded', () => {
  for (const box of document.querySelectorAll('.cf-turnstile')) {
    const input = document.createElement('input');
    input.type = 'hidden';
    input.name = box.dataset.responseFieldName;
    input.value = window.cf7Tokens.turnstile;
    box.appendChild(input);
  }
});
"""

SERVICE_TAGS = re.compile(r'<script\b[^>]*\bid=["\'](google-recaptcha-js|wpcf7-recaptcha-js(?:-before)?|cloudflare-turnstile-js(?:-after)?)["\']')


def loaded(browser, since):
    """The status of the document a navigation from `since` loaded."""
    try:
        browser.wait_event('Page.loadEventFired', since)
    except RuntimeError:
        state = browser.js('[location.href, document.readyState, document.body.innerText.slice(0, 600)]')
        raise RuntimeError(f'no page loaded: {state}')
    answered = [event['params']['response']['status'] for event in browser.events[since:]
                if event.get('method') == 'Network.responseReceived'
                and event['params'].get('type') == 'Document']
    return answered[-1] if answered else None


def setup(browser, admin, service):
    """A service set up from its card, then its setup form again."""
    sitekey, secret = KEYS[service]
    # The card's link is followed by address: a page the admin's own link
    # opens starts a cross-document view transition, which headless
    # Chromium leaves running, so the page under it takes no clicks.
    browser.goto(f'{admin}?page=wpcf7-integration')
    link = browser.js(f'document.querySelector("#{service} .inside a.button").href')
    since = len(browser.events)
    browser.call('Page.navigate', {'url': link})
    done = {'form_status': loaded(browser, since),
            'form_url': browser.js('location.search')}
    browser.type('#sitekey', sitekey)
    browser.type('#secret', secret)
    since = len(browser.events)
    browser.click('#submit')
    done['saved_status'] = loaded(browser, since)
    done['saved_url'] = browser.js('location.search')
    done['notices'] = browser.js('Array.from(document.querySelectorAll(".notice p"), p => p.textContent.trim())')
    done['card'] = browser.js(f'document.querySelector("#{service}").className')
    browser.goto(f'{admin}?page=wpcf7-integration&service={service}&action=setup')
    done['shown'] = browser.js('Array.from(document.querySelectorAll(".form-table td"), td => td.textContent.trim())')
    done['secret_in_page'] = secret in browser.js('document.documentElement.outerHTML')
    done['reset'] = browser.js('!!document.querySelector("#reset")')
    return done


def integration(site, out):
    """reCAPTCHA and Turnstile set up through the Integration page, the form
    sent with each pair of tokens, and the page as an editor; exit 1 when
    what the browser saw is not what Contact Form 7 shows."""
    result = {}
    # One browser for the whole run, its cookies cleared between the
    # administrator, the visitor and the editor.
    browser = Browser()
    admin = f'{site}/hs-admin/admin'
    try:
        log_in(browser, site)
        browser.goto(f'{admin}?page=wpcf7-integration')
        result['cards'] = browser.js('Array.from(document.querySelectorAll(".card"), c => [c.id, c.className])')
        for service in KEYS:
            result[service] = setup(browser, admin, service)
        browser.goto(f'{admin}?page=wpcf7-integration')
        result['cards_after'] = browser.js('Array.from(document.querySelectorAll(".card"), c => [c.id, c.className])')
        result['warnings'] = browser.js('Array.from(document.querySelectorAll(".notice-warning p"), p => p.textContent.trim())')
        with urllib.request.urlopen(site + '/?page_id=100', timeout=30) as answer:
            result['tags'] = SERVICE_TAGS.findall(answer.read().decode())
        browser.call('Network.clearBrowserCookies')
        blocked = ['*www.google.com/recaptcha/api.js*', '*challenges.cloudflare.com/turnstile/v0/api.js*']
        browser.call('Network.setBlockedURLs', {'urls': blocked})
        result['submissions'] = []
        for recaptcha, turnstile in (('pass', 'pass'), ('low', 'pass'), ('pass', 'fail')):
            tokens = json.dumps({'recaptcha': recaptcha, 'turnstile': turnstile})
            script = browser.call('Page.addScriptToEvaluateOnNewDocument',
                                  {'source': f'window.cf7Tokens = {tokens};' + STUBS})['identifier']
            sent = submission(browser, site, '/?page_id=100', VALID)
            sent['tokens'] = [recaptcha, turnstile]
            result['submissions'].append(sent)
            browser.call('Page.removeScriptToEvaluateOnNewDocument', {'identifier': script})
        log_in(browser, site, ('editor', ADMIN[1]))
        since = len(browser.events)
        browser.call('Page.navigate', {'url': f'{admin}?page=wpcf7-integration'})
        result['editor'] = {'status': loaded(browser, since),
                            'text': browser.js('document.body.textContent.trim()')}
    finally:
        browser.close()
    with open(out, 'w') as stream:
        json.dump(result, stream, indent=1)
    # The saves send back to `message=success`, which the admin's canonical
    # URL then takes out of the address bar, as in WordPress.
    expected = {
        'recaptcha': {'form_status': 200, 'form_url': '?page=wpcf7-integration&service=recaptcha&action=setup',
                      'saved_status': 200, 'saved_url': '?page=wpcf7-integration&service=recaptcha',
                      'saved': True, 'card': 'card active',
                      'shown': ['test-recaptcha-site-key', 'test**********************0123'],
                      'secret_in_page': False, 'reset': True},
        'turnstile': {'form_status': 200, 'form_url': '?page=wpcf7-integration&service=turnstile&action=setup',
                      'saved_status': 200, 'saved_url': '?page=wpcf7-integration&service=turnstile',
                      'saved': True, 'card': 'card active',
                      'shown': ['test-turnstile-site-key', 'test**********************4567'],
                      'secret_in_page': False, 'reset': True},
    }
    failed = []
    for service, want in expected.items():
        seen = dict(result[service], saved='Settings saved.' in result[service]['notices'])
        seen.pop('notices')
        if seen != want:
            failed.append(service)
    statuses = [sent['after']['status'] for sent in result['submissions']]
    if statuses != ['sent', 'spam', 'spam']:
        failed.append(f'submissions {statuses}')
    tags = ['cloudflare-turnstile-js', 'cloudflare-turnstile-js-after', 'google-recaptcha-js',
            'wpcf7-recaptcha-js-before', 'wpcf7-recaptcha-js']
    if result['tags'] != tags:
        failed.append(f'tags {result["tags"]}')
    editor = result['editor']
    if editor['status'] != 403 or 'Sorry, you are not allowed to access this page.' not in editor['text']:
        failed.append(f'editor {editor}')
    if failed:
        print('differs:', ', '.join(failed))
        sys.exit(1)
    print('the Integration page, both services and the editor\'s refusal are as Contact Form 7 shows them')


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
    commands = {'activate': activate, 'check': check, 'fields': quiz_fields, 'admin': admin, 'compare': compare,
                'integration': integration, 'sink': sink}
    commands[command](*args)
