# SPDX-License-Identifier: GPL-3.0-only
#
# Makes the pages of Stackable blocks editor-e2e.sh opens, as Stackable's
# editor writes them: in PHP's block editor in headless Chromium, as the
# administrator, it inserts each page's blocks, picks the variation the
# Columns and Card blocks ask for as a person does, and prints
# editor-content.sql with each page's content. Runs in the image of
# HyScribe's reference/screenshots/Dockerfile:
#   editor-fixture.py <PHP's base URL> > reference/editor-content.sql
import json
import sys

from playwright.sync_api import sync_playwright

BASE = sys.argv[1]

# Each page: its ID, title and blocks, a block given as [name, attributes,
# inner blocks] or, for a block with a variation picker, [name, variation
# label, blocks put in its inner blocks in turn].
TEXT = [
    ["stackable/heading", {"text": "A heading of the text page"}],
    ["stackable/subtitle", {"text": "A subtitle under it"}],
    ["stackable/text", {"text": "A paragraph of plain text."}],
]
COLUMNS = ["stackable/columns", "Two columns; equal split", [
    [["stackable/text", {"text": "The left column."}]],
    [["stackable/text", {"text": "The right column."}]],
]]
CARD = ["stackable/card", "Default Layout", None]
BUTTONS = ["stackable/button-group", {}, [
    ["stackable/button", {"text": "First button"}],
    ["stackable/button", {"text": "Second button"}],
]]
IMAGE = ["stackable/image", {}]
PAGES = [
    (200, "Stackable columns", [COLUMNS]),
    (201, "Stackable text", TEXT),
    (202, "Stackable image", [IMAGE]),
    (203, "Stackable card", [CARD]),
    (204, "Stackable buttons", [BUTTONS]),
    (205, "Stackable blocks together", TEXT + [COLUMNS, IMAGE, CARD, BUTTONS]),
]

INSERT = """( [ block, parent ] ) => {
  const make = ( [ name, attributes, inner ] ) => wp.blocks.createBlock( name, attributes || {}, ( inner || [] ).map( make ) );
  const b = make( block );
  const editor = wp.data.dispatch( 'core/block-editor' );
  if ( parent ) {
    editor.insertBlocks( b, undefined, parent );
  } else {
    editor.insertBlocks( b );
  }
  return b.clientId;
}"""


def main():
    pages = []
    with sync_playwright() as p:
        browser = p.chromium.launch()
        page = browser.new_page(viewport={"width": 1400, "height": 1000})
        errors = []
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.goto(BASE + "/wp-login.php")
        page.fill("#user_login", "admin")
        page.fill("#user_pass", "reference-only-password")
        page.click("#wp-submit")
        page.wait_for_load_state("networkidle")
        for post, title, blocks in PAGES:
            page.goto(BASE + "/wp-admin/post-new.php?post_type=page")
            page.wait_for_function("window.wp && wp.blocks && wp.blocks.getBlockType( 'stackable/text' )", timeout=60000)
            page.wait_for_timeout(1500)
            canvas = page.frame_locator("iframe[name=editor-canvas]")
            for block in blocks:
                name, second, inner = (block + [None])[:3]
                if isinstance(second, str):
                    parent = page.evaluate(INSERT, [[name, {}, []], None])
                    page.wait_for_timeout(800)
                    canvas.locator(".stk-variation-picker button[aria-label=%s]" % json.dumps(second)).first.click()
                    page.wait_for_timeout(1200)
                    if inner:
                        children = page.evaluate("( id ) => wp.data.select( 'core/block-editor' ).getBlockOrder( id )", parent)
                        for child, items in zip(children, inner):
                            for item in items:
                                page.evaluate(INSERT, [item, child])
                                page.wait_for_timeout(600)
                else:
                    page.evaluate(INSERT, [block, None])
                    page.wait_for_timeout(800)
            # Every block selected once, as a person editing does, so that
            # each one has made its unique ID.
            for client in page.evaluate("() => wp.data.select( 'core/block-editor' ).getClientIdsWithDescendants()"):
                page.evaluate("( id ) => wp.data.dispatch( 'core/block-editor' ).selectBlock( id )", client)
                page.wait_for_timeout(250)
            page.wait_for_timeout(1500)
            content = page.evaluate("() => wp.data.select( 'core/editor' ).getEditedPostContent()")
            pages.append({"id": post, "title": title, "content": content})
        browser.close()
    if errors:
        sys.exit("script errors: %s" % errors)
    print("-- SPDX-License-Identifier: GPL-3.0-only")
    print("-- The pages editor-e2e.sh opens in the block editor: Stackable 3.20.5's Columns, Column, Text, Heading, Subtitle, "
          "Image, Card, Button Group and Button blocks, each page alone and then together, as PHP's editor wrote them "
          "(written by editor-fixture.py). editor-content-delete.sql takes them out.")
    for entry in pages:
        print("INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, "
              "post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, "
              "post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, "
              "comment_count) VALUES (%d, 1, '2026-01-02 10:00:00', '2026-01-02 10:00:00', %s, %s, '', 'publish', "
              "'closed', 'closed', '', %s, '', '', '2026-01-02 10:00:00', '2026-01-02 10:00:00', '', 0, "
              "'http://default-install.test/?page_id=%d', 0, 'page', '', 0);"
              % (entry["id"], quote(entry["content"]), quote(entry["title"]),
                 quote(entry["title"].lower().replace(" ", "-")), entry["id"]))


def quote(s):
    return "'" + s.replace("\\", "\\\\").replace("'", "\\'").replace("\n", "\\n") + "'"


main()
