# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Prints the SQL of pages 126 to 131 for golden.sh and e2e.sh: a site's
# pages as they are built with GenerateBlocks 1 and the blocks of other
# plugins (example/*, which no plugin registers, so both PHP and HyScribe
# print them as saved). Core's blocks are only outside the plugin's, as the
# port's tests print an inner block as saved and PHP's core blocks add their
# classes. Page 126 is a home page of 118 KB in 183 blocks, seven deep: ten
# v1 Containers, three Headlines and a Button Container around sliders,
# cards and accordions whose icons carry their SVG in an attribute. Page
# 127 holds twenty Headlines in columns and a Container, 128 to 131 are
# long pages of text. A REST collection of every page renders each one's
# content and excerpt in one request, which hands the plugin's render_block
# filters more than 16 MB of blocks: a port that keeps what each callback is
# handed runs out of memory over it. The helpers are long-page.py's;
# content-delete.sql takes the pages out.
import importlib.util
import os
import sys

# Loading long-page.py leaves no bytecode cache beside it.
sys.dont_write_bytecode = True
spec = importlib.util.spec_from_file_location("long_page", os.path.join(os.path.dirname(__file__), "long-page.py"))
lp = importlib.util.module_from_spec(spec)
spec.loader.exec_module(lp)
block, text = lp.block, lp.text


def plain(seed, words):
    # A few words with no markup or quotes, for attributes.
    return text(seed, words).split(".")[0]

# An icon's SVG as an attribute holds it, about 5 KB.
ICON = '<svg viewBox="0 0 512 512" xmlns="http://www.w3.org/2000/svg"><path d="%s"></path></svg>' % " ".join(
    "M%d %dc%d-%d %d-%d %d %dz" % (i * 7 % 512, i * 13 % 512, i % 9, i % 5, i % 11, i % 3, i % 17, i % 23)
    for i in range(200))


def ex(name, uid, inner, **attrs):
    attrs = dict({"uniqueId": uid}, **attrs)
    return block("example/" + name, attrs, '<div class="example-%s example-%s">%s</div>' % (name, uid, inner))


def para(seed, words):
    return block("core/paragraph", {}, "<p>%s</p>" % text(seed, words))


def txt(seed, words):
    return ex("text", "t%d" % seed, "<p>%s</p>" % text(seed, words), textAlign="left", fontSize=18)


def image(seed):
    return ex("image", "i%d" % seed, '<figure><img src="https://example.com/i%d.png" alt="%s" width="600" '
              'height="400"/></figure>' % (seed, plain(seed, 3)), imageId=seed, imageSize="large",
              imageUrl="https://example.com/i%d.png" % seed)


def button(seed):
    return ex("button", "b%d" % seed, '<a class="example-button-link" href="https://example.com/b%d">%s</a>'
              % (seed, plain(seed, 2)), linkHasLink=True, buttonBackgroundColor="#0d2751")


def columns(uid, cols, **attrs):
    return ex("columns", uid, "\n".join(ex("column", "%s%d" % (uid, i), "\n".join(c), columnWidth=100 // len(cols))
                                        for i, c in enumerate(cols)), **attrs)


def slider(uid, slides):
    return ex("slider", uid, "\n".join(
        ex("slide", "%s%d" % (uid, n), ex("slide-content", "%sc%d" % (uid, n), "\n".join(
            [image(n * 31 + len(uid))] + [txt(n * 7 + k, 90) for k in range(1 + n % 2)])), slideTitle=plain(n, 4))
        for n in range(slides)), autoplay=True, speed=600)


def accordion(n):
    head = ex("column", "ah%d" % n, ex("icon-label", "al%d" % n, "\n".join([
        ex("heading", "ae%d" % n, "<h3>%s</h3>" % text(n, 8)),
        block("example/icon", {"uniqueId": "ai%d" % n, "icon": ICON, "iconSize": 24},
              '<span class="example-icon">%s</span>' % ICON)])))
    body = ex("column", "ab%d" % n, "\n".join(txt(n * 5 + k, 70) for k in range(2 + n % 3)))
    return ex("accordion", "ac%d" % n, head + "\n" + body, startOpen=n == 0)


def card(n, texts):
    return ex("card", "cd%d" % n, "\n".join(txt(n * 10 + k, 110) for k in range(texts)), hasShadow=True)


def container(n, inner, **attrs):
    a = {"uniqueId": "sp126c%d" % n, "isDynamic": True, "blockVersion": 3, "useInnerContainer": True,
         "innerContainer": "contained", "paddingTop": str(30 + n * 2), "paddingBottom": "30",
         "paddingRightMobile": "15", "paddingLeftMobile": "15"}
    a.update(attrs)
    return block("generateblocks/container", a, inner)


def headline(uid, words, **attrs):
    a = {"uniqueId": uid, "element": "h2", "fontSize": 30, "textColor": "#0d2751"}
    a.update(attrs)
    return block("generateblocks/headline", a, '<h2 class="gb-headline gb-headline-%s gb-headline-text">%s</h2>'
                 % (uid, text(len(uid) * 3 + words, words)))


home = [
    container(1, columns("r1", [[txt(1, 80), txt(2, 90), ex("button-group", "g1", button(1)), txt(3, 60),
                                  txt(4, 70), image(1)], [image(2)]]),
              anchor="top", backgroundColor="#f4f7fb", bgImage={"id": 0, "image": {"url": "https://example.com/hero.png"}},
              bgOptions={"selector": "element", "opacity": 1, "overlay": False, "position": "center center",
                         "size": "cover", "repeat": "no-repeat", "attachment": ""},
              gradient=True, gradientDirection=90, gradientColorOne="#ffffff", gradientColorTwo="#e6eef8",
              minHeight=520, minHeightUnit="px", verticalAlignment="center", zindex=1),
    container(2, txt(5, 120)),
    container(3, slider("sl1", 3)),
    columns("r2", [[image(3), columns("r2a%d" % i, [[image(4 + i), para(20 + i, 40)]])] for i in range(3)]),
    columns("r3", [[ex("heading", "h1", "<h2>%s</h2>" % text(9, 7)), txt(6, 70),
                    ex("button-group", "g2", button(2) + button(3))], [image(7)]]),
    container(4, txt(7, 90)),
    container(5, columns("r4", [[card(n, 3 + n % 3)] for n in range(4)])),
    container(6, columns("r5", [[accordion(n) for n in range(4)]])),
    container(7, headline("sp126h1", 6) + "\n" + container(8, columns("r6", [[txt(30 + i, 220), image(30 + i)]
                                                                            for i in range(2)]))),
    headline("sp126h2", 5, element="h3", fontSize=24),
    columns("r7", [[image(40 + i), txt(40 + i, 50), txt(50 + i, 30)] for i in range(4)]),
    container(9, columns("r8", [[slider("sl2", 4)]])),
    container(10, headline("sp126h3", 4) + "\n" + columns("r9", [[txt(60 + i, 30)] for i in range(3)])
        + "\n" + block("generateblocks/button-container", {"uniqueId": "sp126bc", "alignment": "center"},
                       block("generateblocks/button", {"uniqueId": "sp126b1", "hasUrl": True, "backgroundColor": "#0d2751",
                                                       "textColor": "#ffffff", "paddingTop": "12", "paddingBottom": "12"},
                             '<a class="gb-button gb-button-sp126b1 gb-button-text" href="https://example.com/start">'
                             'Get started</a>'))),
]

reviews = [headline("sp127h%d" % i, 8, element="h4", fontSize=18) for i in range(20)]
reviews = [block("core/columns", {}, '<div class="wp-block-columns">%s</div>' % "\n".join(
    block("core/column", {}, '<div class="wp-block-column">%s</div>' % "\n".join(reviews[i * 4 + j * 2:i * 4 + j * 2 + 2]))
    for j in range(2))) for i in range(5)]
reviews.append(block("generateblocks/container", {"uniqueId": "sp127c1", "isDynamic": True, "blockVersion": 3,
                                                  "paddingTop": "20", "paddingBottom": "20"}, txt(127, 60)))


def prose(seed, sections):
    out = []
    for s in range(sections):
        out.append(block("core/heading", {}, '<h2 class="wp-block-heading">%s</h2>' % text(seed + s, 6)))
        out += [para(seed * 100 + s * 10 + k, 70) for k in range(3)]
        out.append(block("core/list", {}, '<ul class="wp-block-list">%s</ul>' % "".join(
            block("core/list-item", {}, "<li>%s</li>" % text(seed + s * 3 + i, 12)) for i in range(4))))
    return out


pages = [(126, "Site home", "site-home", home), (127, "Site reviews", "site-reviews", reviews),
         (128, "Site terms", "site-terms", prose(128, 14)), (129, "Site policy", "site-policy", prose(129, 10)),
         (130, "Site notice", "site-notice", prose(130, 10)), (131, "Site shipping", "site-shipping", prose(131, 4))]
for post_id, title, name, parts in pages:
    lp.insert(post_id, title, name, "\n\n".join(parts))
