# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The checks of browser.sh, run with python3 -I in the pinned Playwright
# image, with the Browser class of the Contact Forms port's
# reference/browser.py, mounted at /cf7:
#   browser.py activate <site> <out.json>   log in as the administrator and
#                                           activate HyScribe Contact Forms,
#                                           then this port
#   browser.py form <form id>               the SQL that gives the form its
#                                           template, mail and conditions
#   browser.py http <side> <site> <form id> <out.json>
#                                           without a browser: the form's
#                                           markup and tags, submissions to
#                                           the feedback route, the settings
#                                           page, its save and the notice's
#                                           dismissal
#   browser.py run <site> <page> <out.json> in the browser: the group shown
#                                           and hidden as the box is ticked,
#                                           and the form sent with the group
#                                           hidden, shown and empty, shown
#                                           and filled
#   browser.py editor <side> <site> <form id> <out.json>
#                                           the conditions editor: its panel,
#                                           the plugin's admin notices, a
#                                           save of new text by a plain POST
#                                           and one with a bad nonce, then in
#                                           the browser the rules the
#                                           original's script builds from the
#                                           text, one changed and saved, and
#                                           the Form tab's tag generator
#                                           buttons, the group's dialog
#                                           filled and its tag inserted
#   browser.py sink <port> <log>            a mail relay on 127.0.0.1 that
#                                           keeps each message's recipients,
#                                           subject and body
#   browser.py compare <folder> <check...>  exit 1 when the sides differ

import email
import email.header
import email.policy
import html.parser
import http.cookiejar
import importlib.util
import json
import re
import socketserver
import sys
import time
import urllib.error
import urllib.parse
import urllib.request

ADMIN = ('admin', 'reference-only-password')
TEMPLATE = '''<label> Your name
    [text* your-name] </label>

<label> Call me back
    [checkbox call "Yes"] </label>

[group phone-group clear_on_hide]
<label> Phone
    [tel* your-phone] </label>
[/group]

<label> Your email
    [email* your-email] </label>

[submit "Submit"]'''
MAIL = {'subject': '[_site_title] "[your-name]"', 'sender': '[_site_title] <wordpress@wp.test>',
        'recipient': '[_site_admin_email]',
        'body': 'From: [your-name] <[your-email]>\n[phone-group]Call back at [your-phone][/phone-group]'
                '[!phone-group]No call back wanted[/!phone-group]\n\n-- \nSent from [_site_title]',
        'additional_headers': 'Reply-To: [your-email]', 'attachments': '', 'use_html': False,
        'exclude_blank': False}
CONDITIONS = [{'then_field': 'phone-group',
               'and_rules': [{'if_field': 'call', 'operator': 'equals', 'if_value': 'Yes'}]}]
NAME = ('your-name', 'Ada Lovelace')
EMAIL = ('your-email', 'ada@example.test')
PHONE = ('your-phone', '+32 3 123 45 67')
# Each submission: the fields and what the client reports of the groups.
SUBMISSIONS = {
    'hidden-required': ([NAME, EMAIL], ['your-phone'], ['phone-group'], []),
    'visible-required': ([NAME, EMAIL, ('call[]', 'Yes')], [], [], ['phone-group']),
    'visible-filled': ([NAME, EMAIL, ('call[]', 'Yes'), PHONE], [], [], ['phone-group']),
    'tampered': ([NAME, ('your-email', '')], ['your-email', 'your-phone'], ['phone-group'], []),
    'claimed-hidden': ([NAME, EMAIL, ('call[]', 'Yes')], ['your-phone'], ['phone-group'], []),
}
SETTINGS = [('wpcf7cf_options[notice_dismissed]', ''), ('wpcf7cf_options[animation]', 'no'),
            ('wpcf7cf_options[animation_intime]', '300'), ('wpcf7cf_options[animation_outtime]', '150'),
            ('wpcf7cf_options[conditions_ui]', 'text_only')]
# The editor's save: a rule joined by `and`, a backslash, a quote inside
# the value, a value-less operator and a line that is no condition.
EDITOR_TEXT = ('show [phone-group] if [call] equals "Yes"\n    and if [your-name] not equals "a\\b"\n'
               'show [phone-group] if [your-email] equals "say "hi""\nnot a condition\n'
               'show [phone-group] if [your-name] is empty')
TAG_IDS = re.compile(r'^(wpcf7cf-scripts|cf7cf-style)(-js(-extra|-before|-after)?|-css)$')


def cf7():
    """The Contact Forms port's browser module."""
    spec = importlib.util.spec_from_file_location('cf7_browser', '/cf7/browser.py')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def activate(site, out):
    module = cf7()
    steps = []
    for name in ('HyScribe Contact Forms', 'HyScribe CF7 Conditional Fields'):
        module.ADMIN_NAME = name
        module.activate(site, out)
        with open(out) as stream:
            steps.append({name: json.load(stream)})
    with open(out, 'w') as stream:
        json.dump(steps, stream, indent=1)


def php(value):
    """serialize() of a value."""
    if isinstance(value, bool):
        return 'b:%d;' % value
    if isinstance(value, int):
        return 'i:%d;' % value
    if isinstance(value, str):
        return 's:%d:"%s";' % (len(value.encode()), value)
    items = enumerate(value) if isinstance(value, list) else value.items()
    pairs = list(items)
    return 'a:%d:{%s}' % (len(pairs), ''.join(php(k) + php(v) for k, v in pairs))


def quote(value):
    return "'" + value.replace('\\', '\\\\').replace("'", "\\'") + "'"


def form(ident):
    meta = {'_form': TEMPLATE, '_mail': php(MAIL), 'wpcf7cf_options': php(CONDITIONS)}
    for key, value in meta.items():
        print(f'DELETE FROM wp_postmeta WHERE post_id = {int(ident)} AND meta_key = {quote(key)};'
              f' INSERT INTO wp_postmeta (post_id, meta_key, meta_value) VALUES ({int(ident)}, {quote(key)}, {quote(value)});')


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        return None


class Client:
    def __init__(self, site):
        self.site = site
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()),
                                                  NoRedirect())

    def request(self, path, data=None, headers=None):
        if isinstance(data, list):
            data = urllib.parse.urlencode(data).encode()
        req = urllib.request.Request(self.site + path, data=data, headers=headers or {})
        try:
            with self.opener.open(req, timeout=30) as answer:
                return answer.status, answer.read().decode(), answer.headers
        except urllib.error.HTTPError as error:
            return error.code, error.read().decode(), error.headers

    def log_in(self):
        # HyScribe sends wp-login.php on to its own login page.
        status, _, headers = self.request('/wp-login.php')
        path = urllib.parse.urlsplit(headers.get('Location')).path if status == 307 else '/wp-login.php'
        self.request(path)
        status, _, _ = self.request(path, [('log', ADMIN[0]), ('pwd', ADMIN[1]), ('testcookie', '1')])
        if status != 302:
            raise SystemExit(f'login: {status}')


def admin_path(side, screen):
    return f'/wp-admin/{screen}.php' if side == 'php' else f'/hs-admin/{screen}'


def form_html(page):
    found = re.search(r'<form action="[^"]*" method="post" class="wpcf7-form.*?</form>', page, re.S)
    return found.group(0) if found else None


def hidden_inputs(html):
    return dict(re.findall(r'<input type="hidden" name="([^"]+)" value="([^"]*)" />', html or ''))


def tags(page):
    found = []
    for match in re.finditer(r'<(script|link)\b[^>]*>(?:.*?</script>)?', page, re.S):
        ident = re.search(r'\bid=["\']([^"\']+)["\']', match.group(0))
        if ident and TAG_IDS.match(ident.group(1)):
            found.append(match.group(0))
    return found


def settings_page(page):
    found = re.search(r'(<div id="message".*?)?<div class="wrap wpcf7cf-admin-wrap">.*?</form></div>', page, re.S)
    if not found:
        return None
    text = re.sub(r'(name="_wpnonce" value=|data-nonce=)"[0-9a-f]+"', r'\1"%nonce%"', found.group(0))
    return re.sub(r'name="_wp_http_referer" value="[^"]*"', 'name="_wp_http_referer" value="%referer%"', text)


class Fields(html.parser.HTMLParser):
    """The fields a browser sends from the form of a page with the given id,
    in order, without its submit buttons."""

    def __init__(self, ident):
        super().__init__(convert_charrefs=True)
        self.ident, self.inside, self.fields, self.textarea, self.select = ident, False, [], None, None

    def handle_starttag(self, tag, attrs):
        attrs = dict(attrs)
        if tag == 'form' and attrs.get('id') == self.ident:
            self.inside = True
        if not self.inside or 'name' not in attrs or 'disabled' in attrs:
            return
        if tag == 'input':
            kind = attrs.get('type', 'text')
            if kind in ('submit', 'button', 'image', 'file') or kind in ('checkbox', 'radio') and 'checked' not in attrs:
                return
            self.fields.append([attrs['name'], attrs.get('value', 'on' if kind in ('checkbox', 'radio') else '')])
        elif tag == 'textarea':
            self.textarea = [attrs['name'], '']
            self.fields.append(self.textarea)
        elif tag == 'select':
            self.select = [attrs['name'], None]
            self.fields.append(self.select)
        elif tag == 'option' and self.select is not None and (self.select[1] is None or 'selected' in attrs):
            self.select[1] = attrs.get('value', '')

    def handle_data(self, data):
        if self.textarea is not None:
            # A browser drops a textarea's first line end.
            self.textarea[1] += data[1:] if not self.textarea[1] and data.startswith('\n') else data

    def handle_endtag(self, tag):
        if tag == 'textarea':
            self.textarea = None
        elif tag == 'select':
            self.select = None
        elif tag == 'form':
            self.inside = False


def form_fields(page, ident):
    parser = Fields(ident)
    parser.feed(page)
    return [(name, value or '') for name, value in parser.fields]


def panel(page):
    """The Conditional fields tab as each side prints it."""
    found = re.search(r'<section [^>]*id="wpcf7cf-conditional-panel".*?</section>', page, re.S)
    return found.group(0) if found else None


def notices(page):
    """The plugin's admin notices on a screen, their nonce masked."""
    found = re.findall(r'<div class="wpcf7cf-admin-notice .*?</div>', page, re.S)
    return [re.sub(r'data-nonce="[0-9a-f]+"', 'data-nonce="%nonce%"', notice) for notice in found]


def group_dialog(module, browser):
    """The Conditional group tag generator opened from its button on the
    Form tab, named and given clear_on_hide, and its tag inserted at the end
    of the template: the dialog's markup, legends and controls, and what it
    showed and inserted."""
    target = 'tag-generator-panel-group'
    dialog = f'document.getElementById({json.dumps(target)})'
    original = browser.js(f'{module.TEMPLATE}.value')
    browser.click(module.FORM_TAB)
    module.at_end(browser)
    # The dialog as the page holds it, and its legends and controls.
    markup = browser.js(f'{dialog}.outerHTML')
    fields = browser.js(f'''(() => {{ const d = {dialog}; return {{
        legends: Array.from(d.querySelectorAll('legend'), l => l.textContent.trim()),
        controls: Array.from(d.querySelectorAll('input, select, textarea, button'), c => [c.tagName.toLowerCase(),
            c.type, c.dataset.tagPart || null, c.dataset.tagOption || null, c.dataset.taggen || null, c.value])}}; }})()''')
    browser.click(f'[data-target="{target}"]')
    opened = browser.js(f'{dialog}.open')
    browser.js(f'''(() => {{ const d = {dialog};
        const name = d.querySelector('[data-tag-part="name"]');
        name.value = 'call-group';
        ['input', 'keyup', 'change'].forEach(e => name.dispatchEvent(new Event(e, {{bubbles: true}})));
        const option = d.querySelector('[data-tag-option="clear_on_hide"]');
        option.checked = true; option.dispatchEvent(new Event('change', {{bubbles: true}}));
    }})()''')
    time.sleep(0.5)
    shown = browser.js(f'''(() => {{ const d = {dialog}; return {{
        heading: d.querySelector('h3')?.textContent,
        tag: d.querySelector('[data-tag-part="tag"]')?.value,
        mail: d.querySelector('[data-tag-part="mail-tag"]')?.textContent,
        closed: d.querySelector('[data-tag-part="mail-tag-closed"]')?.textContent,
        tip: d.querySelector('.mail-tag-tip')?.textContent}}; }})()''')
    browser.click(f'#{target} [data-taggen="insert-tag"]')
    browser.until(f'!{dialog}.open')
    time.sleep(0.3)
    inserted = browser.js(f'{module.TEMPLATE}.value').removeprefix(original)
    browser.js(f'{module.TEMPLATE}.value = {json.dumps(original)}')
    return {'markup': markup, 'fields': fields, 'opened': opened, **shown, 'inserted': inserted,
            'closed dialog': not browser.js(f'{dialog}.open')}


def editor_screen(side, ident):
    admin = '/wp-admin/admin.php' if side == 'php' else '/hs-admin/admin'
    return f'{admin}?page=wpcf7&post={ident}&active-tab=wpcf7cf-conditional-panel'


def rules(browser):
    """The rules the original's script shows, with the fields it offers."""
    return browser.js('''(() => Array.from(document.querySelectorAll("#wpcf7cf-entries .entry"), entry => ({
        then: entry.querySelector(".then-field-select").value,
        groups: Array.from(entry.querySelectorAll(".then-field-select option"), o => o.value),
        rules: Array.from(entry.querySelectorAll(".wpcf7cf-and-rule"), rule => [
            rule.querySelector(".if-field-select").value, rule.querySelector(".operator").value,
            rule.querySelector(".if-value").value]),
        fields: Array.from(entry.querySelectorAll(".if-field-select option"), o => o.value)})))()''')


def editor(side, site, ident, out):
    admin, visitor = Client(site), Client(site)
    admin.log_in()
    screen = editor_screen(side, ident)
    status, page, _ = admin.request(screen)
    result = {'form': ident, 'page': status, 'panel': panel(page), 'notices': notices(page)}
    fields = form_fields(page, 'wpcf7-admin-form-element')
    sent = [(k, EDITOR_TEXT if k == 'wpcf7cf-settings-text' else v) for k, v in fields]
    sent.append(('wpcf7-save', 'Save'))
    status, _, headers = admin.request(screen, sent)
    result['save'] = {'status': status, 'redirects': bool(headers.get('Location'))}
    _, page, _ = admin.request(screen)
    result['save']['panel'] = panel(page)
    _, html, _ = visitor.request('/?page_id=100')
    result['save']['options'] = hidden_inputs(form_html(html)).get('_wpcf7cf_options')
    bad = [(k, 'bad' if k == '_wpnonce' else 'show [x] if [y] equals "z"' if k == 'wpcf7cf-settings-text' else v)
           for k, v in sent]
    status, text, _ = admin.request(screen, bad)
    result['bad nonce'] = {'status': status, 'expired': 'The link you followed has expired.' in text}
    _, page, _ = admin.request(screen)
    result['bad nonce']['panel'] = panel(page)

    module = cf7()
    browser = module.Browser()
    try:
        start = len(browser.events)
        module.log_in(browser, site)
        browser.goto(site + screen)
        browser.until('window.jQuery && jQuery("#wpcf7cf-text-only-checkbox").length')
        time.sleep(1)
        ui = {'text mode': browser.js('jQuery("#wpcf7cf-text-only-checkbox").is(":checked")')}
        browser.js('void jQuery("#wpcf7cf-text-only-checkbox").prop("checked", false).trigger("change")')
        time.sleep(1)
        ui['shown'] = browser.js('[jQuery("#wpcf7cf-entries-ui").is(":visible") || jQuery("#wpcf7cf-entries-ui").css("display"),'
                                 ' jQuery("#wpcf7cf-settings-text").css("display")]')
        ui['rules'] = rules(browser)
        browser.js('void jQuery("#wpcf7cf-entries .if-value").first().val("No").trigger("change")')
        time.sleep(1)
        ui['text'] = browser.js('jQuery("#wpcf7cf-settings-text").val()')
        since = len(browser.events)
        button = json.dumps(f'#wpcf7-admin-form-element [name="wpcf7-save"]')
        browser.js(f'window.onbeforeunload = null; document.querySelector("#wpcf7-admin-form-element")'
                   f'.requestSubmit(document.querySelector({button}))')
        browser.wait_event('Page.loadEventFired', since)
        browser.until('window.jQuery && jQuery("#wpcf7cf-text-only-checkbox").length')
        time.sleep(1)
        ui['saved text'] = browser.js('jQuery("#wpcf7cf-settings-text").val()')
        ui['saved rules'] = rules(browser)
        browser.js('Math.random = () => 0.5')
        ui['tag generators'] = browser.js(
            'Array.from(document.querySelectorAll(\'[data-taggen="open-dialog"]\'), b => [b.dataset.target, b.textContent.trim()])')
        if any(target == 'tag-generator-panel-group' for target, _ in ui['tag generators']):
            ui['group'] = group_dialog(module, browser)
        ui['console'] = module.console(browser, start)
        result['browser'] = ui
    finally:
        browser.close()
    with open(out, 'w') as stream:
        json.dump(result, stream, indent=1, sort_keys=True)


def copy(side, site, ident, out):
    """The form copied by the list's Duplicate link, as a person clicks it:
    the redirect and the copy's Conditional fields tab, its id masked."""
    admin = Client(site)
    admin.log_in()
    listing = admin_path(side, 'admin') + '?page=wpcf7'
    status, page, _ = admin.request(listing)
    result = {'form': ident, 'list': status}
    links = [html.unescape(link) for link in re.findall(r'href="([^"]*action=copy[^"]*)"', page)]
    link = next((link for link in links if re.search(rf'[?&]post={ident}(?:&|$)', link)), None)
    result['link'] = bool(link)
    if link:
        path = urllib.parse.urlsplit(link)._replace(scheme='', netloc='').geturl()
        status, _, headers = admin.request(path)
        location = headers.get('Location') or ''
        made = re.search(r'[?&]post=([0-9]+)', location)
        result['copy'] = {'status': status, 'new form': bool(made) and made.group(1) != ident}
        if made:
            location = location.replace(made.group(1), '%copy%').replace(site, '')
            result['copy']['location'] = location.replace(admin_path(side, 'admin'), '%admin%')
            _, page, _ = admin.request(editor_screen(side, made.group(1)))
            result['copy']['panel'] = panel(page)
    with open(out, 'w') as stream:
        json.dump(result, stream, indent=1, sort_keys=True)


def answer_of(status, text):
    try:
        answer = json.loads(text)
    except ValueError:
        return f'{status} {text[:300]}'
    if isinstance(answer, dict):
        answer.pop('posted_data_hash', None)
    return answer


def http_checks(side, site, ident, out):
    visitor, admin = Client(site), Client(site)
    page = '/?page_id=100'
    status, html, _ = visitor.request(page)
    markup = form_html(html)
    result = {'form': ident, 'page': status, 'markup': markup, 'tags': tags(html), 'submissions': {}}
    fields = hidden_inputs(markup)
    for name, (values, hidden_fields, hidden, visible) in SUBMISSIONS.items():
        body = [(k, v) for k, v in fields.items() if k.startswith('_wpcf7') and not k.startswith('_wpcf7cf')]
        body += values + [('_wpcf7cf_hidden_group_fields', json.dumps(hidden_fields)),
                          ('_wpcf7cf_hidden_groups', json.dumps(hidden)),
                          ('_wpcf7cf_visible_groups', json.dumps(visible)), ('_wpcf7cf_repeaters', '[]'),
                          ('_wpcf7cf_steps', '{}'), ('_wpcf7cf_options', fields.get('_wpcf7cf_options', ''))]
        status, text, _ = visitor.request(f'/?rest_route=/contact-form-7/v1/contact-forms/{ident}/feedback', body)
        result['submissions'][name] = answer_of(status, text)
    admin.log_in()
    # PHP's page is under Contact Form 7's menu, the port's under Settings.
    screen = admin_path(side, 'admin' if side == 'php' else 'options-general') + '?page=wpcf7cf'
    status, html, _ = admin.request(screen)
    result['settings'] = {'status': status, 'page': settings_page(html)}
    nonce = re.search(r'name="_wpnonce" value="([0-9a-f]+)"', html)
    status, _, headers = admin.request(admin_path(side, 'options'), [
        ('option_page', 'wpcf7cf_options'), ('action', 'update'), ('_wpnonce', nonce.group(1) if nonce else ''),
        ('_wp_http_referer', screen)] + SETTINGS)
    location = headers.get('Location') or ''
    result['save'] = {'status': status, 'location': location.replace(screen, '%screen%')}
    if location:
        _, html, _ = admin.request(urllib.parse.urlsplit(location)._replace(scheme='', netloc='').geturl())
        result['save']['page'] = settings_page(html)
    dismiss = re.search(r'data-nonce="([0-9a-f]+)"', html)
    ajax = admin_path(side, 'admin-ajax')
    status, text, _ = admin.request(ajax, [('action', 'wpcf7cf_dismiss_notice'), ('nonce', 'bad'), ('noticeId', '')])
    result['dismiss'] = {'bad nonce': [status, text]}
    status, text, _ = admin.request(ajax, [('action', 'wpcf7cf_dismiss_notice'),
                                           ('nonce', dismiss.group(1) if dismiss else ''), ('noticeId', '')])
    result['dismiss']['nonce'] = [status, text]
    _, html, _ = admin.request(screen)
    result['dismiss']['page'] = settings_page(html)
    _, html, _ = visitor.request(page)
    result['options after'] = hidden_inputs(form_html(html)).get('_wpcf7cf_options')
    with open(out, 'w') as stream:
        json.dump(result, stream, indent=1, sort_keys=True)


def group(browser):
    return browser.js('(() => { const g = document.querySelector(\'[data-id="phone-group"]\');'
                      ' return g && [g.className, getComputedStyle(g).display,'
                      ' document.querySelector(\'[name="_wpcf7cf_hidden_groups"]\').value,'
                      ' document.querySelector(\'[name="_wpcf7cf_visible_groups"]\').value]; })()')


def send(module, browser, site, page, values, tick):
    """The form typed into as a person does and sent: what came back."""
    since = len(browser.events)
    browser.goto(site + page)
    selector = '.wpcf7 form'
    browser.until(f'!!document.querySelector({json.dumps(selector)})')
    if tick:
        browser.click(f'{selector} input[name="call[]"]')
        time.sleep(1)
    for field, value in module.fields(selector, values):
        browser.type(field, value)
    # The last field's change, which shows or hides groups and checks the
    # field, moves the button: it settles before the click, as a person
    # sees it.
    browser.js('void document.activeElement.blur()')
    time.sleep(1)
    sent = len(browser.events)
    browser.click(f'{selector} .wpcf7-submit')
    browser.until(f'!["init", "submitting"].includes(document.querySelector({json.dumps(selector)}).dataset.status)')
    time.sleep(1)
    return {'status': browser.js(f'document.querySelector({json.dumps(selector)}).dataset.status'),
            'output': browser.js('document.querySelector(".wpcf7-response-output").textContent'),
            'tips': browser.js('Array.from(document.querySelectorAll(".wpcf7-not-valid-tip"), '
                               'tip => [tip.closest("[data-name]").dataset.name, tip.textContent])'),
            'group': group(browser),
            'requests': module.requests(browser, since, sent)}


def run(site, page, out):
    module = cf7()
    browser = module.Browser()
    try:
        start = len(browser.events)
        browser.goto(site + page)
        browser.until('!!document.querySelector(\'[data-id="phone-group"]\')')
        time.sleep(1)
        toggle = [group(browser)]
        for _ in range(2):
            browser.click('.wpcf7 form input[name="call[]"]')
            time.sleep(1)
            toggle.append(group(browser))
        result = {'toggle': toggle,
                  'hidden-required': send(module, browser, site, page, [NAME, EMAIL], False),
                  'visible-required': send(module, browser, site, page, [NAME, EMAIL], True),
                  'visible-filled': send(module, browser, site, page, [NAME, EMAIL, PHONE], True),
                  'console': module.console(browser, start)}
    finally:
        browser.close()
    with open(out, 'w') as stream:
        json.dump(result, stream, indent=1, sort_keys=True)


class Relay(socketserver.StreamRequestHandler):
    """Enough of SMTP to take a message, kept as a JSON line."""

    def reply(self, line):
        self.wfile.write(line.encode() + b'\r\n')

    def handle(self):
        self.reply('220 sink')
        while True:
            line = self.rfile.readline().decode(errors='replace')
            if not line:
                return
            verb = line[:4].upper()
            if verb == 'DATA':
                self.reply('354 go on')
                data = b''
                while (chunk := self.rfile.readline()) not in (b'.\r\n', b'.\n', b''):
                    data += chunk[1:] if chunk.startswith(b'..') else chunk
                message = email.message_from_bytes(data, policy=email.policy.default)
                kept = {'to': [str(a) for a in message.get_all('To', [])], 'subject': str(message['Subject']),
                        'body': message.get_content()}
                with open(self.server.log, 'a') as stream:
                    stream.write(json.dumps(kept) + '\n')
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


def mails(path):
    """Each mail's subject and body, line ends as PHP's wp_mail() gets them."""
    kept = []
    with open(path) as stream:
        for line in stream:
            mail = json.loads(line)
            body = mail['body'].replace('\r\n', '\n').rstrip('\n')
            kept.append({'subject': mail['subject'], 'body': body})
    return kept


def normalized(text, ident):
    """A side's result with what differs by design made the same: the
    form's post id, the plugins' folders, which HyScribe names by the
    ports' ids, and hs-admin's addresses without `.php` (ADR 0008)."""
    text = text.replace('/wp-content/plugins/hyscribe-contact-forms/', '/wp-content/plugins/contact-form-7/')
    text = text.replace('/wp-content/plugins/hyscribe-cf7-conditional/', '/wp-content/plugins/cf7-conditional-fields/')
    text = text.replace('\\\\/hs-admin\\\\/admin-ajax\\"', '\\\\/wp-admin\\\\/admin-ajax.php\\"')
    text = text.replace('/hs-admin/admin-ajax\\"', '/wp-admin/admin-ajax.php\\"')
    text = text.replace('<form action=\\"options\\"', '<form action=\\"options.php\\"')
    return re.sub(rf'(?<![0-9]){ident}(?![0-9])', '%form%', text)


def compare(folder, *checks):
    import difflib
    sides = {}
    for check in checks:
        for side in ('php', 'hyscribe'):
            with open(f'{folder}/{side}-{check}.json') as stream:
                text = stream.read()
            ident = json.loads(text).get('form')
            if not ident:
                # The browser's checks see the form through its page: its
                # id is the one the side's activation saved.
                with open(f'{folder}/{side}-form.txt') as stream:
                    ident = stream.read().strip()
            sides.setdefault(check, []).append((normalized(text, ident) if ident else text).splitlines())
    sides['mail'] = [json.dumps(mails(f'{folder}/{side}-mail.jsonl'), indent=1).splitlines() for side in ('php', 'hyscribe')]
    for check, kept in (('editor', 'meta'), ('copy', 'copy-meta')):
        if check in checks:
            sides[kept] = []
            for side in ('php', 'hyscribe'):
                with open(f'{folder}/{side}-{kept}.txt') as stream:
                    sides[kept].append(stream.read().splitlines())
    failed = False
    for what, (php_side, hs_side) in sides.items():
        if php_side == hs_side:
            print(f'SAME {what}')
            continue
        failed = True
        print(f'DIFF {what}')
        print('\n'.join(difflib.unified_diff(php_side, hs_side, 'php', 'hyscribe', lineterm='')))
    sys.exit(1 if failed else 0)


if __name__ == '__main__':
    command, *args = sys.argv[1:]
    {'activate': activate, 'form': form, 'http': http_checks, 'run': run, 'editor': editor, 'copy': copy, 'sink': sink,
     'compare': compare}[command](*args)
