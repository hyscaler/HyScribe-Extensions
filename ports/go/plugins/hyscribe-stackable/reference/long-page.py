# SPDX-License-Identifier: GPL-3.0-only
#
# Writes pages/long.html: a long home page as sites build them with
# Stackable, ten sections of Columns three levels deep around Heading and
# Text blocks, each block with the style Stackable saves in it. 290 blocks,
# seven deep: each block's render_block filters are handed the block with
# all of its inner blocks, which a port that decodes them whole for every
# filter runs out of memory over. Run it after changing it:
#   python3 -I reference/long-page.py
import json
import os

WORDS = ("care team visit plan health record patient doctor online order delivery privacy notice "
         "secure support question answer review month refill clinic service account").split()
count = 0


def uid():
    global count
    count += 1
    return "l%06d" % count


def text(seed, words):
    out, x = [], seed
    for i in range(words):
        x = (x * 1103515245 + 12345) % 2147483648
        w = WORDS[x % len(WORDS)]
        if i % 17 == 5:
            w = "<strong>" + w + "</strong>"
        out.append(w)
    return " ".join(out).capitalize() + '. "Quoted" &amp; done.'


def style(i, part):
    return ("<style>.stk-%s{margin-bottom:12px !important}.stk-%s .stk-block-%s__text{color:#333}"
            "@media screen and (max-width:767px){.stk-%s{margin-bottom:8px !important}}</style>" % (i, i, part, i))


def block(name, attrs, html):
    return "<!-- wp:stackable/%s %s -->\n%s\n<!-- /wp:stackable/%s -->" % (
        name, json.dumps(attrs, separators=(",", ":")), html, name)


def leaf(kind, seed, words):
    i = uid()
    tag = "h3" if kind == "heading" else "p"
    return block(kind, {"uniqueId": i}, '<div class="wp-block-stackable-%s stk-block-%s stk-block stk-%s" data-block-id="%s">%s'
                 '<%s class="stk-block-%s__text">%s</%s></div>' % (kind, kind, i, i, style(i, kind), tag, kind,
                                                                   text(seed, words), tag))


def column(inner):
    i = uid()
    return block("column", {"uniqueId": i}, '<div class="wp-block-stackable-column stk-block-column stk-block stk-%s" '
                 'data-block-id="%s">%s<div class="stk-column-wrapper stk-block-column__container stk-container '
                 'stk-%s-container stk--no-background stk--no-padding"><div class="stk-block-content '
                 'stk-inner-blocks stk-%s-inner-blocks">%s</div></div></div>' % (i, i, style(i, "column"), i, i,
                                                                                  "\n".join(inner)))


def columns(inner):
    i = uid()
    return block("columns", {"uniqueId": i}, '<div class="wp-block-stackable-columns stk-block-columns stk-block '
                 'stk-%s" data-block-id="%s">%s<div class="stk-row stk-inner-blocks stk-block-content '
                 'stk-content-align stk-%s-column">%s</div></div>' % (i, i, style(i, "columns"), i, "\n\n".join(inner)))


sections = []
for n in range(10):
    outer = []
    for a in range(2):
        middle = []
        for b in range(2):
            seed = n * 100 + a * 10 + b
            cell = [leaf("heading", seed, 6), leaf("text", seed + 1, 55), leaf("text", seed + 2, 55)]
            middle.append(column([columns([column(cell)])]))
        outer.append(column([columns(middle)]))
    sections.append(columns(outer))

with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "pages", "long.html"), "w") as f:
    f.write("\n\n".join(sections) + "\n")
