# SPDX-License-Identifier: GPL-3.0-only
#
# Opens a page in the block editor in headless Chromium as the
# administrator and prints one JSON line: the blocks the editor knows (a
# block it does not know is core/missing, the "doesn't include support"
# warning), the blocks it found invalid, the script errors and failed
# requests, the content the editor would save, and after savePost() the
# content stored. With "gap" the first Columns block's column gap is
# changed before the save, with "color" the first Text block's color.
# Runs in the image of HyScribe's reference/screenshots/Dockerfile:
#   editor-browser.py <base URL> <php|hs> <post ID> <keep|gap|color>
# A base URL's host other than 127.0.0.1 is sent to EDITOR_ADDRESS.
import json
import os
import sys
import urllib.parse

from playwright.sync_api import sync_playwright

BASE, FLAVOR, POST, MODE = sys.argv[1:5]
LOGIN = "/wp-login.php" if FLAVOR == "php" else "/hs-login"
EDIT = ("/wp-admin/post.php" if FLAVOR == "php" else "/hs-admin/post") + "?post=%s&action=edit" % POST

WALK = """() => {
  const walk = ( blocks ) => blocks.flatMap( ( b ) => [
    { name: b.name, valid: b.isValid, original: b.attributes.originalName || '' },
    ...walk( b.innerBlocks ),
  ] );
  return walk( wp.data.select( 'core/block-editor' ).getBlocks() );
}"""

CHANGE = """( [ name, change ] ) => {
  const find = ( blocks ) => {
    for ( const b of blocks ) {
      if ( b.name === name ) return b;
      const inner = find( b.innerBlocks );
      if ( inner ) return inner;
    }
  };
  const b = find( wp.data.select( 'core/block-editor' ).getBlocks() );
  wp.data.dispatch( 'core/block-editor' ).selectBlock( b.clientId );
  wp.data.dispatch( 'core/block-editor' ).updateBlockAttributes( b.clientId, change );
}"""
CHANGES = {"gap": ["stackable/columns", {"columnGap": 40}], "color": ["stackable/text", {"textColor1": "#cc0000"}]}

SAVE = """async () => {
  await wp.data.dispatch( 'core/editor' ).savePost();
  const post = wp.data.select( 'core/editor' ).getCurrentPost();
  const type = wp.data.select( 'core' ).getPostType( post.type );
  const stored = await wp.apiFetch( { path: '/wp/v2/' + type.rest_base + '/' + post.id + '?context=edit&_fields=content' } );
  return { error: wp.data.select( 'core/editor' ).didPostSaveRequestFail(), content: stored.content.raw };
}"""


def main():
    args = []
    host = urllib.parse.urlsplit(BASE).hostname
    if host != "127.0.0.1":
        args.append("--host-resolver-rules=MAP %s %s" % (host, os.environ["EDITOR_ADDRESS"]))
    errors, failed = [], []
    with sync_playwright() as p:
        browser = p.chromium.launch(args=args)
        page = browser.new_page(viewport={"width": 1400, "height": 1000})
        page.on("console", lambda m: m.type == "error" and errors.append(m.text))
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.on("response", lambda r: r.status >= 400 and failed.append("%d %s" % (r.status, r.url)))
        page.goto(BASE + LOGIN)
        page.fill("#user_login", "admin")
        page.fill("#user_pass", "reference-only-password")
        page.click("#wp-submit")
        page.wait_for_load_state("networkidle")
        page.goto(BASE + EDIT)
        page.wait_for_function("window.wp && wp.data && wp.data.select( 'core/block-editor' ).getBlocks().length > 0",
                               timeout=60000)
        page.wait_for_load_state("networkidle")
        page.wait_for_timeout(1500)
        blocks = page.evaluate(WALK)
        warned = "doesn\u2019t include support" in page.content() or "doesn't include support" in page.content()
        if MODE in CHANGES:
            page.evaluate(CHANGE, CHANGES[MODE])
            page.wait_for_timeout(1500)
        edited = page.evaluate("() => wp.data.select( 'core/editor' ).getEditedPostContent()")
        saved = page.evaluate(SAVE)
        browser.close()
    origin = urllib.parse.urlsplit(BASE)
    norm = lambda s: s.replace(origin.scheme + "://" + origin.netloc, "%home%")
    print(json.dumps({
        "post": POST, "mode": MODE,
        "names": sorted({b["name"] for b in blocks}),
        "missing": sorted({b["original"] for b in blocks if b["name"] == "core/missing"}),
        "invalid": sorted({b["name"] for b in blocks if not b["valid"]}),
        "warned": warned,
        "errors": [norm(e) for e in errors],
        "failed": [norm(f) for f in failed],
        "edited": norm(edited),
        "saved": norm(saved["content"]), "save_failed": saved["error"],
    }))


main()
