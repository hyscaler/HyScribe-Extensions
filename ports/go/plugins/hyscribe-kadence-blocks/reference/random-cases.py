# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Random cases for the block oracle: for each ported block, attributes picked
# from its registered schema (php reference/cases.php --schema ...) with
# values of the shapes its defaults have, of other types, and the strings the
# CSS generator treats apart (palette colours, design token aliases, preset
# sizes, units, markup). Seeded, so the same schema gives the same cases.
#   python3 reference/random-cases.py <schema.json> [count] > cases-random.jsonl
import json
import random
import sys

STRINGS = [
    "", "0", "1", "palette1", "palette3", "palette9", "#ff0000", "#abc", "#12345678",
    "rgba(0,0,0,0.5)", "var(--x)", "transparent", "{semantic.spacing.md}",
    "{primitive.color.brand.primary}", "{semantic.radius.heading}", "{nope.token}",
    "sm", "md", "lg", "xl", "xxl", "3xl", "xs", "none", "left", "center", "right",
    "space-between", "stacked", "default", "stripe", "solid", "dashed", "dotted",
    "px", "em", "%", "rem", "vw", "Roboto", "Open Sans", "Arial, sans-serif",
    "inherit", "regular", "700", "400", "italic", "normal", "uppercase", "h1",
    "heading", "p", "span", "div", "fe_aperture", "fe_checkCircle", "fas_star",
    "fa_facebook", "ic_home", "kb-custom-1", "horizontal", "stacked", "sideways-up",
    "land169", "square", "always", "hover", "hover_underline", "underline",
    "reveal-left", "fade-up", "<b>x</b>", "a\"b", "10", "-5", "1.5", "true",
    "linear-gradient(90deg,#000 0%,#fff 100%)", "latin", "flex-end", "top",
    "_blank", "#", "column-reverse", "column", "row", "row-reverse", "cover",
    "custom", "fixed", "full", "gradient", "horizontal-reverse", "vertical",
    "vertical-reverse", "left-to-right", "local", "parallax", "radial", "slider",
    "video", "image", "theme-base", "theme-outline", "theme-secondary", "outline",
    "fill", "inherit-secondary", "{semantic.shadow.md}", "{semantic.color.text}",
    "https://example.org/a.jpg", "contain", "auto", "multiply", "1/2", "grid",
    "first-row", "last-row", "middle", "bottom", "inline", "block", "light",
    "dark", "lightbox", "link", "tooltip", "%2F", "javascript:x",
]
NUMBERS = [0, 1, 2, 3, 5, 10, 11, -5, 12.5, 100, 0.5, 60, 99]
SPECIAL_KEYS = {
    "top": "side", "right": "side", "bottom": "side", "left": "side",
}


def scalar(rng):
    pick = rng.random()
    if pick < 0.55:
        return rng.choice(STRINGS)
    if pick < 0.9:
        return rng.choice(NUMBERS)
    return rng.choice([True, False, None])


def like(rng, default, depth=0):
    if depth > 3:
        return scalar(rng)
    if isinstance(default, list):
        if default and isinstance(default[0], dict):
            return [like(rng, default[0], depth + 1)]
        n = len(default) if default and rng.random() < 0.7 else rng.randint(1, 4)
        return [scalar(rng) for _ in range(n)]
    if isinstance(default, dict):
        out = {}
        for k, v in default.items():
            if rng.random() < 0.6:
                if SPECIAL_KEYS.get(k) == "side":
                    out[k] = [rng.choice(STRINGS), rng.choice(STRINGS), rng.choice(NUMBERS + [""])]
                else:
                    out[k] = like(rng, v, depth + 1)
            elif rng.random() < 0.3:
                out[k] = v
        return out
    if isinstance(default, bool):
        return rng.random() < 0.6
    if isinstance(default, (int, float)):
        return rng.choice(NUMBERS) if rng.random() < 0.8 else scalar(rng)
    return scalar(rng)


def value(rng, schema):
    kind = schema.get("type")
    default = schema.get("default")
    if default is not None and rng.random() < 0.8:
        return like(rng, default)
    if rng.random() < 0.15:
        return scalar(rng)
    if kind == "array":
        return [scalar(rng) for _ in range(rng.randint(1, 4))]
    if kind == "object":
        return {}
    if kind == "boolean":
        return rng.random() < 0.6
    if kind in ("number", "integer"):
        return rng.choice(NUMBERS)
    return rng.choice(STRINGS)


def main():
    schemas = json.load(open(sys.argv[1]))
    count = int(sys.argv[2]) if len(sys.argv) > 2 else 120
    rng = random.Random(395)
    for block in sorted(schemas):
        attributes = schemas[block]
        names = sorted(attributes)
        for n in range(count):
            attrs = {"uniqueID": rng.choice(["_r%d" % n, "_r%d" % n, "a/b c%d" % n])}
            many = rng.randint(1, 14) if n % 2 else rng.randint(20, 80)
            for name in rng.sample(names, min(len(names), many)):
                if name == "uniqueID":
                    continue
                attrs[name] = value(rng, attributes[name])
            line = {"id": "%s-r%03d" % (block, n), "block": block, "attrs": attrs}
            print(json.dumps(line, separators=(",", ":"), ensure_ascii=False))


main()
