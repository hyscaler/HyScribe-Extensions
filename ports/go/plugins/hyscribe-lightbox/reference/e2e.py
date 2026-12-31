# SPDX-License-Identifier: GPL-3.0-only
#
# The browser half of e2e.sh, run with python3 -I in the pinned Playwright
# image. It drives the image's headless Chromium with the Browser class of
# the Contact Forms port's reference/browser.py, mounted at /cf7, against a
# site that answers as http://wp.test:
#   e2e.py activate <out.json>          log in as the administrator and
#                                       activate the plugin from the
#                                       Plugins screen
#   e2e.py front <version> <out.json>   the test page: the plugin's tags,
#                                       the links' classes and groups, then
#                                       each lightbox opened by a click (the
#                                       image, the gallery with next and
#                                       previous, the video, the PDF) and
#                                       the console's errors
#   e2e.py admin <out.json>             the settings screen as the
#                                       administrator, the block editor's
#                                       panel data, a save of changed
#                                       fields and the screen it lands on,
#                                       then the screen as an editor
#   e2e.py compare <folder>             exit 1 where HyScribe's records
#                                       differ from PHP's
# Requests to YouTube are blocked, so the video's frame is not fetched.
import importlib.util
import json
import re
import sys
import time

URL = 'http://wp.test'
PAGE = URL + '/?page_id=9301'
PASSWORD = 'reference-only-password'
NAMES = ['front-legacy', 'front-classic', 'front-fancyBox2', 'admin']
# The parts of each lightbox, as each FancyBox version names them.
BOX = {
    'legacy': {'wrap': '#fancybox-wrap', 'content': '#fancybox-content', 'next': '#fancybox-right',
               'prev': '#fancybox-left', 'close': '#fancybox-close', 'title': '#fancybox-title'},
    'classic': {'wrap': '#fancybox-wrap', 'content': '#fancybox-content', 'next': '#fancybox-next',
                'prev': '#fancybox-prev', 'close': '#fancybox-close', 'title': '#fancybox-title'},
    'fancyBox2': {'wrap': '.fancybox-wrap', 'content': '.fancybox-inner', 'next': '.fancybox-next',
                  'prev': '.fancybox-prev', 'close': '.fancybox-close', 'title': '.fancybox-title'},
}
ASSETS = re.compile(r'fancybox|purify|easing|mousewheel|metadata|firelight')


def cf7():
    spec = importlib.util.spec_from_file_location('cf7_browser', '/cf7/browser.py')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def plain(s):
    # HyScribe serves the package's files from its own folder, and its
    # admin under /hs-admin/ with screen URLs without .php.
    s = s.replace('/plugins/hyscribe-lightbox/', '/plugins/easy-fancybox/').replace('/hs-admin/', '/wp-admin/')
    s = s.replace('/hs-login', '/wp-login.php').replace('action="options"', 'action="options.php"')
    return re.sub(r'(^|/wp-admin/)([a-z-]+)\.php', r'\1\2', s)


def start():
    module = cf7()
    b = module.Browser()
    b.call('Network.setBlockedURLs', {'urls': ['*youtube.com/*', '*youtube-nocookie.com/*', '*ytimg.com/*',
                                               '*googlevideo.com/*', '*google.com/*', '*gstatic.com/*']})
    return module, b


def login(b, user):
    b.goto(URL + '/wp-login.php')
    b.type('#user_login', user)
    b.type('#user_pass', PASSWORD)
    since = len(b.events)
    b.click('#wp-submit')
    b.wait_event('Page.loadEventFired', since)


def visit(b, url):
    """Navigates and answers the document's status."""
    since = len(b.events)
    b.goto(url)
    return status_since(b, since)


def status_since(b, since):
    status = None
    for event in b.events[since:]:
        p = event.get('params', {})
        if event.get('method') == 'Network.responseReceived' and p.get('type') == 'Document':
            status = p['response']['status']
    time.sleep(0.5)
    return status


def assets(b):
    found = b.js('Array.from(document.querySelectorAll("script[src], link[rel=stylesheet]"),'
                 ' e => e.getAttribute("src") || e.getAttribute("href"))')
    return [plain(t) for t in found if ASSETS.search(plain(t))]


def visible(selector):
    return ('(() => { const e = document.querySelector(%s); if (!e) return false;'
            ' const s = getComputedStyle(e); return s.display !== "none" && s.visibility !== "hidden"'
            ' && parseFloat(s.opacity) > 0.5; })()' % json.dumps(selector))


def shown(b, box):
    b.until(visible(box['wrap']))
    time.sleep(1.5)
    return b.js('''(() => {
        const c = document.querySelector(%s);
        const one = (sel, attr) => { const e = c && c.querySelector(sel); return e ? e.getAttribute(attr) : null; };
        const t = document.querySelector(%s);
        return {img: one('img', 'src'), iframe: one('iframe', 'src'), object: one('object', 'data'),
                embed: one('embed', 'src'), title: t ? t.textContent.trim() : null};
    })()''' % (json.dumps(box['content']), json.dumps(box['title'])))


def press(b, selector):
    # The navigation and close buttons, clicked as jQuery sees a click.
    b.js('document.querySelector(%s).click()' % json.dumps(selector))


def close(b, box):
    # FancyBox 2 adds its close button once the content is in; without it,
    # the API closes as Escape does.
    b.js('(() => { const e = document.querySelector(%s); e ? e.click() : jQuery.fancybox.close(); })()' % json.dumps(box['close']))
    b.until('!' + visible(box['wrap']))
    time.sleep(0.5)


def front(version, out):
    module, b = start()
    try:
        since = len(b.events)
        b.goto(PAGE)
        time.sleep(1)
        box = BOX[version]
        record = {
            'tags': assets(b),
            'links': b.js('Array.from(document.querySelectorAll(".wp-block-post-content a, .entry-content a"), e =>'
                          ' [e.getAttribute("href"), e.className, e.getAttribute("rel"), e.getAttribute("data-fancybox-group")])'),
            'opened': {},
        }
        steps = record['opened']
        b.click('a[href$="botany-flowers.webp"]')
        steps['image'] = shown(b, box)
        close(b, box)
        b.click('a[href$="category-cactus.webp"]')
        steps['gallery'] = shown(b, box)
        press(b, box['next'])
        steps['next'] = shown(b, box)
        press(b, box['prev'])
        steps['previous'] = shown(b, box)
        close(b, box)
        b.click('a[href*="youtube.com/watch"]')
        steps['video'] = shown(b, box)
        close(b, box)
        b.click('a[href$="sample.pdf"]')
        steps['pdf'] = shown(b, box)
        close(b, box)
        record['errors'] = [plain(e) for e in module.console(b, since) if 'ERR_BLOCKED_BY_CLIENT' not in e]
        json.dump(record, open(out, 'w'), indent=1)
    finally:
        b.close()


def activate(out):
    _, b = start()
    try:
        login(b, 'admin')
        b.goto(URL + '/wp-admin/plugins.php')
        href = b.js('(() => { const a = document.querySelector(\'a[href*="action=activate"][href*="easy-fancybox%2Feasy-fancybox.php"]\');'
                    ' return a ? a.href : null; })()')
        done = {'found': bool(href)}
        if href:
            b.goto(href)
            b.goto(URL + '/wp-admin/plugins.php')
            done['active'] = b.js('!!document.querySelector(\'a[href*="action=deactivate"][href*="easy-fancybox%2Feasy-fancybox.php"]\')')
        json.dump(done, open(out, 'w'))
        if not done.get('active'):
            raise SystemExit('not active: %s' % done)
    finally:
        b.close()


def form(b):
    html = b.js('(document.querySelector(\'form[action^="options"]\') || {}).outerHTML || null')
    if html is None:
        return None
    html = re.sub(r'(name="_wpnonce" value=")[^"]*', r'\1%nonce%', html)
    return plain(html)


def admin(out):
    module, b = start()
    record = {}
    try:
        login(b, 'admin')
        since = len(b.events)
        b.goto(URL + '/wp-admin/')
        record['menu'] = b.js('(() => { const a = document.querySelector(\'#adminmenu a[href*="page=firelight-settings"]\');'
                              ' return a ? [a.getAttribute("href"), a.textContent] : null; })()')
        if record['menu']:
            record['menu'][0] = plain(record['menu'][0])
        record['status'] = visit(b, URL + '/wp-admin/admin.php?page=firelight-settings')
        record['form'] = form(b)
        record['tags'] = assets(b)
        record['settings'] = b.js('typeof settings === "object" ? settings : null')
        if record['settings']:
            record['settings'] = json.loads(plain(json.dumps(record['settings'])))
        record['shown'] = b.js('Array.from(document.querySelectorAll(".sub-settings-section"))'
                               '.filter(e => getComputedStyle(e).display !== "none").map(e => e.id)')
        # A save: fields changed as a person changes them, and the form sent.
        # A field shown in more than one section is posted once for each,
        # and the last one counts, so every copy is changed.
        b.js('''(() => {
            const all = (name, f) => document.querySelectorAll('[name="' + name + '"]').forEach(f);
            all('fancybox_margin', e => { e.value = '30'; });
            all('fancybox_width', e => { e.value = '600'; });
            all('fancybox_autoScale', e => { e.checked = false; });
            all('fancybox_overlayColor', e => { e.value = ' <b>#112233</b> '; });
            all('fancybox_enableVimeo', e => { e.checked = true; });
            all('fancybox_overlayOpacity', e => { e.value = 'abc'; });
            all('fancybox_borderRadius', e => { e.value = '-4'; });
        })()''')
        mark = len(b.events)
        b.click('#submit')
        b.wait_event('Page.loadEventFired', mark)
        time.sleep(0.5)
        record['saved'] = {'status': status_since(b, mark), 'url': plain(b.js('location.href')), 'notice': b.js(
            '(() => { const n = document.querySelector("#setting-error-settings_updated"); return n ? n.textContent.trim() : null; })()'),
            'form': b.js('!!document.querySelector(\'form[action^="options"]\')')}
        record['errors'] = [plain(e) for e in module.console(b, since)]
        # The block editor's panel.
        b.goto(URL + '/wp-admin/post.php?post=9301&action=edit')
        time.sleep(3)
        record['editor'] = b.js('typeof firelight === "object" ? firelight : null')
        if record['editor']:
            record['editor'] = json.loads(plain(json.dumps(record['editor'])))
        record['editor_tags'] = sorted(t for t in assets(b) if 'easy-fancybox' in t)
    finally:
        b.close()
    # An editor may not see the screen.
    _, b = start()
    try:
        login(b, 'editor')
        status = visit(b, URL + '/wp-admin/admin.php?page=firelight-settings')
        record['editor_refused'] = {'status': status, 'form': form(b) is not None}
    finally:
        b.close()
    json.dump(record, open(out, 'w'), indent=1)


def without_time(tags):
    return [re.sub(r'([?&]ver=)\d{9,}', r'\1%time%', t) for t in tags]


# Differences with a known cause: shown, not failed.
KNOWN = {
    # The opt-in modal is left out, so the screen never asks to open it.
    'admin.settings': lambda php, hs: dict(php, openModal='') == hs,
    # HyScribe 0.2.15 answers 501 for a top level page sent back with
    # settings-updated (only a page under Settings is served then).
    'admin.saved': lambda php, hs: hs['status'] == 501 and php['status'] == 200 and php['notice'],
    # The opt-in and review notices' script is left out with the notices.
    'admin.tags': lambda php, hs: [t for t in without_time(php) if 'admin-notice' not in t] == without_time(hs),
    'admin.editor_tags': lambda php, hs: without_time(php) == without_time(hs),
}


def defaults(tree, found):
    if isinstance(tree, dict):
        if tree.get('id'):
            found[tree['id']] = tree.get('default', '')
        for value in tree.values():
            defaults(value, found)
    elif isinstance(tree, list):
        for value in tree:
            defaults(value, found)
    return found


def options(php, hs, tree):
    """The fancybox_* rows each side stored: the same, but for rows
    HyScribe stores where PHP does not, as the value equals the setting's
    default (WordPress compares a save with register_setting's default,
    which the SDK cannot give, and writes nothing when it is the same)."""
    read = lambda f: dict(line.rstrip('\n').split('\t', 1) for line in open(f) if line.strip())
    a, b = read(php), read(hs)
    known = defaults(json.load(open(tree))['tree'], {'fancybox_scriptVersion': 'classic'})
    failed = [n for n in sorted(set(a) | set(b)) if a.get(n) != b.get(n)
              and not (n not in a and isinstance(known.get(n), str) and known[n] == b[n])]
    extra = [n for n in b if n not in a]
    for n in failed:
        print('FAIL stored option %s: php %r hs %r' % (n, a.get(n), b.get(n)))
    print('%s  stored options: %d rows alike, %d more on HyScribe equal to their default' % (
        'FAIL' if failed else 'OK  ', len(a), len(extra)))
    sys.exit(1 if failed else 0)


def compare(folder):
    failed = []
    for name in NAMES:
        php = json.load(open('%s/php-%s.json' % (folder, name)))
        hs = json.load(open('%s/hyscribe-%s.json' % (folder, name)))
        for key in php:
            if key == 'errors':
                continue
            a, b = php[key], hs.get(key)
            if a == b:
                print('OK   %s %s' % (name, key))
                continue
            known = KNOWN.get('%s.%s' % (name.split('-')[0], key))
            if known and known(a, b):
                print('OK   %s %s (known difference)' % (name, key))
                continue
            failed.append('%s %s' % (name, key))
            print('FAIL %s %s\n  php %s\n  hs  %s' % (name, key, json.dumps(a)[:3000], json.dumps(b)[:3000]))
        errors = hs['errors']
        if name == 'admin' and not php['errors']:
            # The 501 page of the save above.
            errors = [e for e in errors if 'status of 501' not in e]
        if errors != php['errors']:
            failed.append('%s errors' % name)
            print('FAIL %s console errors\n  php %s\n  hs  %s' % (name, php['errors'], hs['errors']))
        else:
            print('OK   %s console errors %s' % (name, hs['errors']))
    sys.exit(1 if failed else 0)


if __name__ == '__main__':
    command = sys.argv[1]
    if command == 'front':
        front(sys.argv[2], sys.argv[3])
    elif command == 'activate':
        activate(sys.argv[2])
    elif command == 'admin':
        admin(sys.argv[2])
    elif command == 'compare':
        compare(sys.argv[2])
    elif command == 'options':
        options(sys.argv[2], sys.argv[3], sys.argv[4])
