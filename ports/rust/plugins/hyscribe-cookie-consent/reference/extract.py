# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Takes what CookieYes prints out of a front page: the script data (config.js),
# the head rule (head.html), the banner's template (template.html) and
# whether its script is loaded (script.txt).
import re
import sys

page = open(sys.argv[1], encoding="utf-8").read()
out = sys.argv[2]


def write(name, text):
    with open(f"{out}/{name}", "w", encoding="utf-8") as handle:
        handle.write(text)


extra = re.search(
    r'<script id="cookie-law-info-js-extra" nitro-exclude>\n(.*?)\n//# sourceURL=cookie-law-info-js-extra\n</script>',
    page,
    re.S,
)
write("config.js", extra.group(1) if extra else "")
head = re.search(r'<style id="cky-style-inline"[^>]*>.*?</style>', page, re.S)
write("head.html", head.group(0) if head else "")
template = re.search(r'<script id="ckyBannerTemplate"[^>]*>.*?</script>', page, re.S)
write("template.html", template.group(0) if template else "")
script = re.search(r'<script[^>]*id="cookie-law-info-js"[^>]*src="([^"]*)"', page)
write("script.txt", script.group(1).replace(f"127.0.0.1:{sys.argv[3]}", "hs.test") if script else "")
