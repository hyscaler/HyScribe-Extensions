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
import urllib.request

THANKS = '101'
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
    sys.exit(1 if failed else 0)


if __name__ == '__main__':
    command, *args = sys.argv[1:]
    {'scenarios': scenarios, 'activate': activate, 'actions': actions, 'run': run, 'site': site, 'compare': compare}[command](*args)
