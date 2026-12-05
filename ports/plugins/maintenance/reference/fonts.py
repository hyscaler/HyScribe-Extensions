# SPDX-License-Identifier: AGPL-3.0-or-later
# Writes src/fonts.rs from the archive's css/font/bunnyfonts.json: each font
# name with its variants joined by commas, as get_bunny_font() joins them.
# Usage: python3 -I reference/fonts.py <bunnyfonts.json> > src/fonts.rs
import json
import sys


def literal(text):
    out = ['"']
    for c in text:
        if c in '"\\':
            out.append("\\" + c)
        elif ord(c) < 0x20 or ord(c) > 0x7E:
            out.append("\\u{%x}" % ord(c))
        else:
            out.append(c)
    out.append('"')
    return "".join(out)


fonts = json.load(open(sys.argv[1], encoding="utf-8"))
rows = sorted(
    ((name, ",".join(v for v in data["variants"]).strip(",")) for name, data in fonts.items()),
    key=lambda row: row[0].encode("utf-8"),
)
print("// SPDX-License-Identifier: AGPL-3.0-or-later")
print()
print("//! The fonts of the plugin's `css/font/bunnyfonts.json` with their variants,")
print("//! sorted by name; written by `reference/fonts.py`.")
print()
print("/// Font names and their variants joined by commas.")
print("pub(crate) static FONTS: [(&str, &str); %d] = [" % len(rows))
for name, variants in rows:
    print("    (%s, %s)," % (literal(name), literal(variants)))
print("];")
