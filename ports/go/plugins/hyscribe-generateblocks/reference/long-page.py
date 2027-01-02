# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Prints the SQL of page 125 for golden.sh and e2e.sh: a long home page as
# sites build them with GenerateBlocks 1, ten v1 Container blocks around
# deep blocks of another plugin (example/*, which no plugin registers, so
# both PHP and HyScribe print them as saved), with Headline, Button
# Container and Button blocks between them: 134 KB of content in 255
# blocks, seven deep. Each block's render_block filter is handed the block
# with all of its inner blocks, 1.7 MB of JSON over the page, which a port
# that copies it for every block runs out of memory over. content-delete.sql
# takes it out.
import json

WORDS = ("care team visit plan health record patient doctor online order delivery privacy notice "
         "secure support question answer review month refill clinic service account").split()


def text(seed, words):
    # The same words for the same seed, with markup and quotes in it, as
    # saved content has.
    out, x = [], seed
    for i in range(words):
        x = (x * 1103515245 + 12345) % 2147483648
        w = WORDS[x % len(WORDS)]
        if i % 17 == 5:
            w = "<strong>" + w + "</strong>"
        elif i % 23 == 7:
            w = '<a href="https://example.com/?p=%d&amp;x=1">%s</a>' % (x % 100, w)
        out.append(w)
    return " ".join(out).capitalize() + '. "Quoted" &amp; done.'


def block(name, attrs, inner):
    a = " " + json.dumps(attrs, separators=(",", ":")) if attrs else ""
    return "<!-- wp:%s%s -->\n%s\n<!-- /wp:%s -->" % (name, a, inner, name)


def section(n):
    columns = []
    for c in range(2):
        cards = []
        for k in range(2):
            leaves = [block("example/heading", {"uniqueId": "h%d%d%d" % (n, c, k)},
                            '<h3 class="example-heading">%s</h3>' % text(n * 100 + c * 10 + k, 6))]
            for t in range(2):
                seed = n * 1000 + c * 100 + k * 10 + t
                leaves.append(block("example/text", {"uniqueId": "t%d" % seed, "textAlign": "left"},
                                    '<div class="example-text"><p>%s</p></div>' % text(seed, 120)))
            content = block("example/content", {}, '<div class="example-content">%s</div>' % "\n".join(leaves))
            cards.append(block("example/card", {"uniqueId": "k%d%d%d" % (n, c, k), "hasShadow": True},
                               '<div class="example-card">%s</div>' % content))
        columns.append(block("example/column", {"uniqueId": "o%d%d" % (n, c), "columnWidth": 50},
                             '<div class="example-column">%s</div>' % "\n".join(cards)))
    row = block("example/columns", {"uniqueId": "r%d" % n}, '<div class="example-columns">%s</div>' % "\n".join(columns))
    wrap = block("example/section", {"uniqueId": "s%d" % n}, '<section class="example-section">%s</section>' % row)
    attrs = {"uniqueId": "lp125c%d" % n, "isDynamic": True, "blockVersion": 3, "useInnerContainer": True,
             "innerContainer": "full" if n % 2 else "contained", "paddingTop": str(20 + n * 4),
             "paddingBottom": "40", "paddingRightMobile": "20", "paddingLeftMobile": "20",
             "marginBottom": str(n * 8), "marginTopMobile": "-%d" % (n * 5)}
    if n % 3 == 0:
        attrs["backgroundColor"] = "#%02x2751" % (n * 16)
    if n == 1:
        attrs.update({"anchor": "top", "bgImage": {"id": 0, "image": {"url": "https://example.com/wide.png"}},
                      "bgOptions": {"selector": "pseudo-element", "opacity": 0.4, "overlay": False,
                                    "position": "center center", "size": "cover", "repeat": "repeat",
                                    "attachment": "fixed"}})
    return block("generateblocks/container", attrs, wrap)


parts = []
for n in range(1, 11):
    if n in (2, 5, 8):
        parts.append(block("generateblocks/headline",
                           {"uniqueId": "lp125h%d" % n, "element": "h2", "fontSize": 32, "textColor": "#0d2751"},
                           '<h2 class="gb-headline gb-headline-lp125h%d gb-headline-text">%s</h2>' % (n, text(n, 5))))
    parts.append(section(n))
button = block("generateblocks/button",
               {"uniqueId": "lp125b1", "hasUrl": True, "backgroundColor": "#0d2751", "textColor": "#ffffff",
                "paddingTop": "12", "paddingBottom": "12"},
               '<a class="gb-button gb-button-lp125b1 gb-button-text" href="https://example.com/order">Order now</a>')
parts.append(block("generateblocks/button-container", {"uniqueId": "lp125bc", "alignment": "center"}, button))
content = "\n\n".join(parts)


def quote(s):
    return "'" + s.replace("\\", "\\\\").replace("'", "\\'") + "'"


def insert(post_id, title, name, content):
    # The page's row, as golden.sh and e2e.py add it.
    print("INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, "
          "post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, "
          "post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, "
          "comment_count) VALUES (%d, 1, '2026-01-05 10:00:00', '2026-01-05 10:00:00', %s, '%s', '', "
          "'publish', 'closed', 'closed', '', '%s', '', '', '2026-01-05 10:00:00', '2026-01-05 10:00:00', '', "
          "0, 'http://default-install.test/?p=%d', 0, 'page', '', 0);" % (post_id, quote(content), title, name, post_id))


if __name__ == "__main__":
    insert(125, "Long home", "long-home", content)
