# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The browser half of browser.sh, run with python3 -I in the pinned
# Playwright image. It drives the image's headless Chromium with the
# Browser class of the Contact Forms port's reference/browser.py, mounted
# at /cf7, and adds what a redirect needs:
#   browser.py scenarios                     the scenarios' names
#   browser.py activate <site> <out.json>    log in as the administrator and
#                                            activate HyScribe Contact Forms,
#                                            then this port, from the Plugins
#                                            screen
#   browser.py actions <scenario> <form id>  the SQL that stores the
#                                            scenario's redirect action as
#                                            Redirection stores it
#   browser.py run <site> <page> <scenario> <form id> <out.json>
#                                            the form's page: the fields
#                                            typed and the form sent, then
#                                            where the browser went
#   browser.py clear                         the SQL that removes the actions
#   browser.py stored <form id>              the SQL of the actions the
#                                            editor's stored part edits
#   browser.py editor <site> <admin path> <part> <out.json>
#                                            the form editor's Actions
#                                            panel as the administrator:
#                                            made, a redirect action added,
#                                            edited, copied and the copy
#                                            deleted, the form saved and
#                                            sent, then a honeypot added,
#                                            saved, and the form sent with
#                                            its fields empty and an
#                                            invalid email; stored, the
#                                            actions of
#                                            `stored` edited, one deleted,
#                                            saved and the form sent with
#                                            the honeypot empty and filled
#   browser.py site <port>                   the external test site: each
#                                            request's method, path and
#                                            body shown in the page
#   browser.py compare <folder>              exit 1 when the sides differ
#                                            beyond the known differences
# A run keeps the form page's tags of jQuery, Contact Forms and this
# port, the feedback answer the page received (its posted_data_hash left
# out), the main frame's navigations after the click, the final URL,
# its title and what the external site was sent, the windows opened, the
# delay between the answer and the redirect in whole seconds, the form's
# status, message and tips when the page stayed, the scripts a page
# posted back without JavaScript prints to redirect, and the console's
# errors.

import html
import http.server
import importlib.util
import json
import re
import sys
import time
import urllib.parse
import urllib.request

THANKS = '101'
PAGE = '/?page_id=100'
EXTERNAL = 'http://ext.test'
VALID = [('your-name', 'Ada Lovelace'), ('your-email', 'ada@example.test'),
         ('your-subject', 'Engines & more'), ('your-message', 'A note on the analytical engine.')]
INVALID = [('your-name', 'Ada Lovelace'), ('your-email', 'not-an-address'),
           ('your-subject', 'Engines')]
# Each scenario: the redirect action's meta, the values typed and how the
# page runs: js, off (JavaScript disabled) or blocked (Contact Form 7's
# script refused, so the form posts back as without JavaScript while the
# page's own scripts run).
SCENARIOS = {
    'page': ({'page_id': THANKS}, VALID, 'js'),
    'page-query': ({'page_id': THANKS, 'http_build_query': 'on'}, VALID, 'js'),
    'external-query': ({'use_external_url': 'on', 'external_url': EXTERNAL + '/thanks?name=[your-name]',
                        'http_build_query_selectively': 'on',
                        'http_build_query_selectively_fields': 'your-email, your-subject',
                        'url_encode': 'on'}, VALID, 'js'),
    'external-post': ({'use_external_url': 'on', 'external_url': EXTERNAL + '/pay?sum=5&qty=2',
                       'redirect_as_x_form_encoded_url': 'on', 'http_build_query_selectively': 'on',
                       'http_build_query_selectively_fields': 'your-name'}, VALID, 'js'),
    'new-tab': ({'page_id': THANKS, 'open_in_new_tab': 'on'}, VALID, 'js'),
    'delay': ({'page_id': THANKS, 'delay_redirect_seconds': '2'}, VALID, 'js'),
    'invalid': ({'page_id': THANKS}, INVALID, 'js'),
    'no-js': ({'page_id': THANKS, 'http_build_query': 'on'}, VALID, 'off'),
    'no-cf7-script': ({'page_id': THANKS, 'http_build_query': 'on'}, VALID, 'blocked'),
}
# Differences with a known cause: reported, not failed.
KNOWN = {
    'no-js': 'the port leaves out the non-AJAX fallback: PHP prints a script that sets window.location in the head of the page posted back',
    'no-cf7-script': 'the port leaves out the non-AJAX fallback: the page posted back does not send the browser on',
}
# The editor's parts: actions made through the screen, and actions stored
# beforehand edited through it.
EDITOR = ('made', 'stored')
KNOWN_EDITOR = {
    'made': 'HyScribe 0.2.15 refuses an extension\'s post of the status private, which Redirection gives its actions: adding and copying an action answer 501',
    'stored': 'HyScribe 0.2.15 refuses to update an extension\'s private post, so a save keeps the action\'s post title while its fields'
              ' are saved; and the editor shows the form\'s use_html box ticked on both sides, so the save turns HTML mail on, which'
              ' HyScribe Contact Forms 6.2.6-9 does not send: the next submission answers 501',
}
# Records the answer each submission receives and each window.open() call
# as console.debug lines, which outlive the page's navigation.
WATCH = '''
document.addEventListener('wpcf7submit', e => console.debug('cf7r-answer', JSON.stringify(e.detail.apiResponse)));
const cf7rOpen = window.open;
window.open = function (url, ...rest) { console.debug('cf7r-open', String(url)); return cf7rOpen.call(this, url, ...rest); };
'''


def cf7():
    """The Contact Forms port's browser module."""
    spec = importlib.util.spec_from_file_location('cf7_browser', '/cf7/browser.py')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def scenarios():
    print('\n'.join(SCENARIOS))


def activate(site, out):
    module = cf7()
    steps = []
    for name in ('HyScribe Contact Forms', 'HyScribe CF7 Redirect'):
        module.ADMIN_NAME = name
        module.activate(site, out)
        with open(out) as stream:
            steps.append({name: json.load(stream)})
    with open(out, 'w') as stream:
        json.dump(steps, stream, indent=1)


def quote(value):
    return "'" + str(value).replace('\\', '\\\\').replace("'", "\\'") + "'"


def actions(scenario, form):
    """The SQL for the scenario's action, as WPCF7R_Action saves one: a
    private wpcf7r_action post and its meta, after removing the others."""
    meta = {'action_type': 'redirect', 'action_status': 'on', 'wpcf7_id': form,
            'wpcf7_rule_id': 'default', **SCENARIOS[scenario][0]}
    print("DELETE FROM wp_postmeta WHERE post_id IN (SELECT ID FROM wp_posts WHERE post_type = 'wpcf7r_action');"
          " DELETE FROM wp_posts WHERE post_type = 'wpcf7r_action';"
          " INSERT INTO wp_posts (post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt,"
          " post_status, comment_status, ping_status, post_name, to_ping, pinged, post_modified, post_modified_gmt,"
          " post_content_filtered, post_type, menu_order, guid) VALUES (1, '2026-12-01 10:00:00',"
          " '2026-12-01 10:00:00', '', 'Redirect', '', 'private', 'closed', 'closed', '', '', '',"
          " '2026-12-01 10:00:00', '2026-12-01 10:00:00', '', 'wpcf7r_action', 0, '');"
          " SET @id = LAST_INSERT_ID();"
          + ''.join(f' INSERT INTO wp_postmeta (post_id, meta_key, meta_value) VALUES (@id, {quote(k)}, {quote(v)});'
                    for k, v in meta.items()))


def clear():
    print("DELETE FROM wp_postmeta WHERE post_id IN (SELECT ID FROM wp_posts WHERE post_type = 'wpcf7r_action');"
          " DELETE FROM wp_posts WHERE post_type = 'wpcf7r_action';")


STORED = [('Redirect', 'redirect', {}), ('Honeypot', 'honeypot', {}), ('Spare', 'redirect', {'page_id': THANKS})]


def stored(form):
    """The SQL for the editor's second part: a redirect without a page, a
    honeypot and a spare redirect, stored as Redirection stores them."""
    sql = []
    for order, (title, kind, extra) in enumerate(STORED, 1):
        meta = {'wpcf7_id': form, 'wpcf7_rule_id': 'default', 'action_type': kind, 'action_status': 'on', **extra}
        sql.append("INSERT INTO wp_posts (post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt,"
                   " post_status, comment_status, ping_status, post_name, to_ping, pinged, post_modified, post_modified_gmt,"
                   f" post_content_filtered, post_type, menu_order, guid) VALUES (1, '2026-12-01 10:00:00',"
                   f" '2026-12-01 10:00:00', '', {quote(title)}, '', 'private', 'closed', 'closed', {quote(title.lower())},"
                   f" '', '', '2026-12-01 10:00:00', '2026-12-01 10:00:00', '', 'wpcf7r_action', {order}, '');"
                   " SET @id = LAST_INSERT_ID();"
                   + ''.join(f' INSERT INTO wp_postmeta (post_id, meta_key, meta_value) VALUES (@id, {quote(k)}, {quote(v)});'
                             for k, v in meta.items()))
    print(' '.join(sql))


ACTIONS_TAB = '#contact-form-editor > [role="tablist"] > [aria-controls="redirect-panel"]'
ROWS = 'Array.from(document.querySelectorAll("#the_list tr.drag"), r => r.dataset.actionid)'
PANEL = """Array.from(document.querySelectorAll("#the_list tr.drag"), r => {
    const id = r.dataset.actionid, f = n => document.querySelector(`[name="wpcf7-redirect[actions][${id}][${n}]"]`);
    return {title: r.querySelector(".column-post-title").textContent.trim(),
            type: r.querySelectorAll("td")[3].textContent.trim(),
            on: r.querySelector(".cf7r-rule-status").checked,
            fields: !!f("post_title"), page: f("page_id") && f("page_id").value,
            pages: f("page_id") && Array.from(f("page_id").options, o => o.textContent.trim()),
            url: f("external_url") && f("external_url").value}; })"""


def accept_dialogs(browser, since):
    """Accepts each confirmation the editor asked since."""
    for event in browser.events[since:]:
        if event.get('method') == 'Page.javascriptDialogOpening':
            try:
                browser.call('Page.handleJavaScriptDialog', {'accept': True})
            except RuntimeError:
                pass


def wait_rows(browser, count, since=None, timeout=20):
    deadline = time.time() + timeout
    while time.time() < deadline:
        if since is not None:
            accept_dialogs(browser, since)
        rows = browser.js(ROWS)
        if len(rows) == count:
            return rows
        time.sleep(0.2)
    raise RuntimeError(f'{count} rows expected: {browser.js(ROWS)}')


def add_action(browser, kind, count):
    """An action of the kind added from the panel's Add Action menu."""
    browser.click(ACTIONS_TAB)
    browser.click('#rcf7-add-action-btn')
    browser.click(f'.rcf7-dropdown__action-item[data-action="{kind}"]')
    return wait_rows(browser, count)[-1]


def row_action(browser, action, kind):
    """A row's action link: shown only while the pointer is on the row, so
    clicked from the page as the pointer would."""
    link = json.dumps(f'#the_list tr.drag[data-actionid="{action}"] .row-actions .{kind} a')
    browser.js(f'document.querySelector({link}).click()')


def set_field(browser, action, name, value):
    field = json.dumps(f'[name="wpcf7-redirect[actions][{action}][{name}]"]')
    browser.js(f'(() => {{ const e = document.querySelector({field}); e.value = {json.dumps(value)};'
               ' e.dispatchEvent(new Event("input", {bubbles: true}));'
               ' e.dispatchEvent(new Event("change", {bubbles: true})); })()')


def ajax_answers(browser, since, bodies=False):
    """Each of the panel's admin-ajax requests since: its action and its
    answer's status, with the start of its body when it failed or when
    asked."""
    sent = {}
    for event in browser.events[since:]:
        params = event.get('params', {})
        if event.get('method') == 'Network.requestWillBeSent' and 'admin-ajax' in params['request']['url']:
            action = re.search(r'(?:^|&)action=([^&]*)', params['request'].get('postData', ''))
            if action and action.group(1).startswith('wpcf7r_'):
                sent[params['requestId']] = action.group(1)
    answers = []
    for ident, action in sent.items():
        status = next((e['params']['response']['status'] for e in browser.events[since:]
                       if e.get('method') == 'Network.responseReceived' and e['params']['requestId'] == ident), None)
        answer = [action, status]
        if status != 200 or bodies:
            try:
                answer.append(browser.call('Network.getResponseBody', {'requestId': ident})['body'][:600])
            except RuntimeError:
                pass
        answers.append(answer)
    return answers


HONEYPOTS = ('Array.from(document.querySelectorAll(".wpcf7 form p[class] input[type=text]"), i => i.name)'
             '.filter(n => /^[a-z]{6}$/.test(n))')


def feedback(browser, since):
    """The status of each feedback answer since, with the start of its
    body when it failed."""
    sent = [e['params']['requestId'] for e in browser.events[since:] if e.get('method') == 'Network.requestWillBeSent'
            and e['params']['request']['url'].endswith('/feedback')]
    found = []
    for ident in sent:
        status = next((e['params']['response']['status'] for e in browser.events[since:]
                       if e.get('method') == 'Network.responseReceived' and e['params']['requestId'] == ident), None)
        found.append(status)
        if status != 200:
            try:
                found.append(browser.call('Network.getResponseBody', {'requestId': ident})['body'][:600])
            except RuntimeError:
                pass
    return found


def console(browser, since):
    """The Contact Forms port's console errors, an uncaught exception's
    with its message."""
    found = []
    for event in browser.events[since:]:
        if event.get('method') == 'Runtime.exceptionThrown':
            details = event['params']['exceptionDetails']
            found.append(details.get('exception', {}).get('description', details.get('text')).split('\n')[0])
    return found + [line for line in cf7().console(browser, since) if line != 'Uncaught']


def send(site, values, honeypot=None):
    """The form's page in a visitor's browser of its own: the honeypot's
    fields, whether its styles hide them, the values typed (the first
    honeypot filled when given) and the form sent, then where the browser
    is, what the form shows and the console's errors."""
    browser = cf7().Browser()
    try:
        browser.goto(site + PAGE)
        names = browser.js(HONEYPOTS)
        hidden = browser.js('Array.from(document.querySelectorAll(".wpcf7 form p[class]"), p => getComputedStyle(p).transform)')
        for selector, value in cf7().fields('.wpcf7 form', values):
            browser.type(selector, value)
        if honeypot and names:
            browser.js(f'document.querySelector(".wpcf7 form [name={names[0]}]").value = {json.dumps(honeypot)}')
        since = len(browser.events)
        browser.click('.wpcf7 form .wpcf7-submit')
        time.sleep(6)
        # The number of fields is random on each side: whether there are
        # any, and how each is hidden.
        result = {'honeypots': bool(names), 'hidden': sorted(set(hidden)), 'url': safe(browser, 'location.href'),
                  'title': safe(browser, 'document.title'), 'feedback': feedback(browser, since)}
        if safe(browser, '!!document.querySelector(".wpcf7 form")'):
            result['status'] = safe(browser, 'document.querySelector(".wpcf7 form").dataset.status')
            result['output'] = safe(browser, 'document.querySelector(".wpcf7-response-output").textContent')
            tips = safe(browser, 'Array.from(document.querySelectorAll(".wpcf7-not-valid-tip"), '
                                 'tip => [tip.closest("[data-name]").dataset.name, tip.textContent])') or []
            result['tips'] = sorted(['%honeypot%' if name in names else name, text] for name, text in tips)
        result['console'] = console(browser, 0)
    finally:
        browser.close()
    return result


def edit_stored(browser, site, edit, since, result):
    """The stored actions edited through the screen: the redirect given a
    title and the Thanks page, the spare one deleted, the form saved and
    sent with the honeypot's fields empty and with one filled."""
    module = cf7()
    browser.click(ACTIONS_TAB)
    result['stored'] = browser.js(PANEL)
    rows = browser.js(ROWS)
    row_action(browser, rows[0], 'edit')
    set_field(browser, rows[0], 'post_title', 'To the thanks page')
    set_field(browser, rows[0], 'page_id', THANKS)
    mark = len(browser.events)
    row_action(browser, rows[2], 'trash')
    wait_rows(browser, 2, mark)
    time.sleep(1)
    result['ajax'] = ajax_answers(browser, since)
    # The form's mail boxes the save sends, which decide whether its mail
    # is sent after it.
    result['mail_boxes'] = browser.js('Array.from(document.querySelectorAll("#wpcf7-mail-use-html, #wpcf7-mail-exclude-blank"),'
                                      ' b => [b.id, b.checked])')
    saved = module.save(browser, edit)
    saved.pop('template', None)
    result['saved'] = saved
    browser.click(ACTIONS_TAB)
    result['after_save'] = browser.js(PANEL)
    result['honeypot_empty'] = send(site, VALID)
    result['honeypot_filled'] = send(site, VALID, 'I am a bot')


def edit_made(browser, site, edit, since, result):
    """A redirect action added, edited, copied and the copy deleted, the
    form saved and sent; then a honeypot added, saved, and the form sent
    with its fields empty and an invalid email (the stored part fills
    one)."""
    module = cf7()
    result['empty'] = browser.js(PANEL)
    action = add_action(browser, 'redirect', 1)
    result['added'] = browser.js(PANEL)
    row_action(browser, action, 'edit')
    set_field(browser, action, 'post_title', 'To the thanks page')
    set_field(browser, action, 'page_id', THANKS)
    row_action(browser, action, 'duplicate')
    rows = wait_rows(browser, 2)
    result['copied'] = browser.js(PANEL)
    mark = len(browser.events)
    row_action(browser, rows[1], 'trash')
    wait_rows(browser, 1, mark)
    time.sleep(1)
    result['ajax'] = ajax_answers(browser, since)
    saved = module.save(browser, edit)
    saved.pop('template', None)
    result['saved'] = saved
    browser.click(ACTIONS_TAB)
    result['after_save'] = browser.js(PANEL)
    result['redirect'] = send(site, VALID)
    browser.goto(edit)
    add_action(browser, 'honeypot', 2)
    module.save(browser, edit)
    browser.click(ACTIONS_TAB)
    result['with_honeypot'] = browser.js(PANEL)
    result['honeypot_empty'] = send(site, INVALID)


def editor(site, path, part, out):
    module = cf7()
    browser = module.Browser()
    result = {}
    start = len(browser.events)
    try:
        module.log_in(browser, site)
        browser.goto(f'{site}{path}?page=wpcf7')
        edit = browser.js('document.querySelector("#the-list a.row-title").href')
        result['form'] = urllib.parse.parse_qs(urllib.parse.urlsplit(edit).query)['post'][0]
        browser.goto(edit)
        since = len(browser.events)
        # The referer beside the panel's nonces, its form's ID masked.
        result['referers'] = browser.js('Array.from(document.querySelectorAll("#redirect-panel [name=_wp_http_referer]"),'
                                        ' i => i.value)')
        if part == 'stored':
            edit_stored(browser, site, edit, since, result)
        else:
            edit_made(browser, site, edit, since, result)
    except RuntimeError as error:
        # Kept with what the screen asked and was answered, for the report.
        result['error'] = str(error)
        result['ajax'] = ajax_answers(browser, start, True)
    finally:
        result['console'] = console(browser, start)
        browser.close()
    with open(out, 'w') as stream:
        json.dump(result, stream, indent=1, sort_keys=True)


def debug_lines(browser, since, mark):
    found = []
    for event in browser.events[since:]:
        params = event.get('params', {})
        if event.get('method') == 'Runtime.consoleAPICalled' and params['type'] == 'debug':
            args = [arg.get('value') for arg in params['args']]
            if args and args[0] == mark:
                found.append(args[1])
    return found


def delay(browser, since):
    """Whole seconds from the feedback answer to the main frame's next
    document request, or None without one."""
    feedback, answered = set(), None
    for event in browser.events[since:]:
        params = event.get('params', {})
        method = event.get('method')
        if method == 'Network.requestWillBeSent':
            if params['request']['method'] == 'POST' and params['request']['url'].endswith('/feedback'):
                feedback.add(params['requestId'])
            elif answered is not None and params.get('type') == 'Document':
                return round(params['timestamp'] - answered)
        elif method == 'Network.loadingFinished' and params['requestId'] in feedback:
            answered = params['timestamp']
    return None


def safe(browser, expression):
    """An expression on whatever page the browser is on, None while it
    navigates."""
    for _ in range(50):
        try:
            return browser.js(expression)
        except RuntimeError:
            time.sleep(0.1)
    return None


def run(site, page, scenario, form, out):
    module = cf7()
    _, values, mode = SCENARIOS[scenario]
    browser = module.Browser()
    try:
        browser.send('Target.setDiscoverTargets', {'discover': True})
        browser.call('Page.addScriptToEvaluateOnNewDocument', {'source': WATCH})
        if mode == 'off':
            browser.call('Emulation.setScriptExecutionDisabled', {'value': True})
        if mode == 'blocked':
            browser.call('Network.setBlockedURLs', {'urls': ['*/includes/js/index.js*']})
        start = len(browser.events)
        browser.goto(site + page)
        for selector, value in module.fields('.wpcf7 form', values):
            browser.type(selector, value)
        since = len(browser.events)
        browser.click('.wpcf7 form .wpcf7-submit')
        # Long enough for the answer, a delay of two seconds and the page
        # after it.
        time.sleep(6)
        result = {'form': form, 'mode': mode}
        result['answers'] = [answer_without_hash(text) for text in debug_lines(browser, since, 'cf7r-answer')]
        result['tags'] = tags(site + page)
        result['navigations'] = [event['params']['frame']['url'] for event in browser.events[since:]
                                 if event.get('method') == 'Page.frameNavigated'
                                 and not event['params']['frame'].get('parentId')]
        result['url'] = safe(browser, 'location.href')
        result['title'] = safe(browser, 'document.title')
        result['external'] = safe(browser, '(document.querySelector("#got") || {}).textContent || null')
        result['opened'] = debug_lines(browser, since, 'cf7r-open')
        created = [event['params']['targetInfo']['targetId'] for event in browser.events[since:]
                   if event.get('method') == 'Target.targetCreated'
                   and event['params']['targetInfo']['type'] == 'page']
        infos = {info['targetId']: info['url'] for info in browser.send('Target.getTargets')['targetInfos']}
        result['tabs'] = [infos.get(target) for target in created]
        result['delay'] = delay(browser, since)
        if safe(browser, '!!document.querySelector(".wpcf7 form")'):
            result['status'] = safe(browser, 'document.querySelector(".wpcf7 form").dataset.status')
            result['output'] = safe(browser, 'document.querySelector(".wpcf7-response-output").textContent')
            result['tips'] = safe(browser, 'Array.from(document.querySelectorAll(".wpcf7-not-valid-tip"), '
                                           'tip => [tip.closest("[data-name]").dataset.name, tip.textContent])')
            result['scripts'] = safe(browser, 'Array.from(document.scripts, s => s.textContent)'
                                              '.filter(t => /window\\.(location|open)/.test(t))')
        result['console'] = module.console(browser, start)
    finally:
        browser.close()
    with open(out, 'w') as stream:
        json.dump(result, stream, indent=1, sort_keys=True)


def answer_without_hash(text):
    answer = json.loads(text)
    answer.pop('posted_data_hash', None)
    # A string, so that the Contact Forms port's normalized() keeps the
    # redirect's own form key.
    return json.dumps(answer, sort_keys=True)


TAG_IDS = re.compile(r'^(jquery-core|jquery-migrate|contact-form-7|wpcf7-redirect-script(-frontend)?)'
                     r'(-js(-extra|-before|-after)?|-css)$')


def tags(url):
    """The form page's tags of jQuery, Contact Forms' script and style and
    this port's, as served."""
    with urllib.request.urlopen(url, timeout=30) as answer:
        page = answer.read().decode()
    found = []
    for match in re.finditer(r'<(script|link)\b[^>]*>(?:.*?</script>)?', page, re.S):
        ident = re.search(r'\bid=["\']([^"\']+)["\']', match.group(0))
        if ident and TAG_IDS.match(ident.group(1)):
            found.append(match.group(0))
    return found


class Site(http.server.BaseHTTPRequestHandler):
    def answer(self):
        length = int(self.headers.get('Content-Length') or 0)
        body = self.rfile.read(length).decode(errors='replace')
        page = ('<!DOCTYPE html><html><head><title>External</title></head><body><pre id="got">'
                + html.escape(f'{self.command} {self.path}\n{body}') + '</pre></body></html>').encode()
        self.send_response(200)
        self.send_header('Content-Type', 'text/html; charset=utf-8')
        self.send_header('Content-Length', str(len(page)))
        self.end_headers()
        self.wfile.write(page)

    do_GET = do_POST = answer

    def log_message(self, *args):
        pass


def site(port):
    http.server.ThreadingHTTPServer(('0.0.0.0', int(port)), Site).serve_forever()


def compare(folder):
    module = cf7()
    failed = False
    for scenario in SCENARIOS:
        sides = []
        for side in ('php', 'hyscribe'):
            with open(f'{folder}/{side}-{scenario}.json') as stream:
                # The form's id inside the answers, the folder HyScribe
                # names by the port's id and its admin's address of
                # admin-ajax.php (HyScribe's ADR 0008).
                text = stream.read().replace('/wp-content/plugins/hyscribe-cf7-redirect/',
                                             '/wp-content/plugins/wpcf7-redirect/')
                text = text.replace('/hs-admin/admin-ajax\\"', '/wp-admin/admin-ajax.php\\"')
                result = json.loads(text)
                result['answers'] = [answer.replace(f'"contact_form_id": {result["form"]},', '"contact_form_id": "%form%",')
                                     for answer in result['answers']]
            sides.append(json.dumps(module.normalized(result, result['form']), indent=1, sort_keys=True).splitlines())
        if sides[0] == sides[1]:
            print(f'SAME {scenario}')
            continue
        import difflib
        print(f'KNOWN {scenario}: {KNOWN[scenario]}' if scenario in KNOWN else f'DIFF {scenario}')
        print('\n'.join(difflib.unified_diff(sides[0], sides[1], 'php', 'hyscribe', lineterm='')))
        failed = failed or scenario not in KNOWN
    for part in EDITOR:
        sides = []
        for side in ('php', 'hyscribe'):
            with open(f'{folder}/{side}-editor-{part}.json') as stream:
                result = json.load(stream)
            sides.append(json.dumps(module.normalized(result, result['form']), indent=1, sort_keys=True).splitlines())
        if sides[0] == sides[1]:
            print(f'SAME editor-{part}')
            continue
        import difflib
        print(f'KNOWN editor-{part}: {KNOWN_EDITOR[part]}' if part in KNOWN_EDITOR else f'DIFF editor-{part}')
        print('\n'.join(difflib.unified_diff(sides[0], sides[1], 'php', 'hyscribe', lineterm='')))
        failed = failed or part not in KNOWN_EDITOR
    sys.exit(1 if failed else 0)


if __name__ == '__main__':
    command, *args = sys.argv[1:]
    {'scenarios': scenarios, 'activate': activate, 'actions': actions, 'clear': clear, 'stored': stored, 'editor': editor,
     'run': run, 'site': site, 'compare': compare}[command](*args)
