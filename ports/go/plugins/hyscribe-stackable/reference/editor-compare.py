# SPDX-License-Identifier: GPL-3.0-only
#
# editor-e2e.sh's golden: "record <lines>" prints editor-browser.py's JSON
# lines as a TSV of post, mode, field and value; "compare <lines> <golden>"
# prints each field HyScribe answered otherwise and exits 1 when one
# differs, or when a block is missing or a save failed. HyScribe 0.2.15
# does not fire wp_kses_allowed_html to extensions, so a save takes out the
# <style> elements Stackable's blocks write for a changed style, which
# Stackable lets through kses (README): a stored content that differs only
# so is reported, as known.
import json
import os
import re
import sys

# The unique IDs of the fixture's blocks.
FIXTURE = set(re.findall(r'"uniqueId":"([0-9a-f]{7})"',
                         open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "editor-content.sql")).read()))
FIELDS = ["names", "missing", "invalid", "warned", "errors", "failed", "edited", "saved", "save_failed"]


def value(field, v):
    if field == "errors":
        # The browser prints a block's object as it is held, which differs
        # by when the console read it; the markup in the message is kept.
        v = [re.sub(r"\{apiVersion: .*?attributes: Object\}", "{block}", e) for e in v]
    if field in ("edited", "saved"):
        # A unique ID Stackable's editor makes anew is random; the
        # fixture's are kept.
        for made in set(re.findall(r'"uniqueId":"([0-9a-f]{7})"', v)) - FIXTURE:
            v = v.replace(made, "%random%")
    return json.dumps(v, sort_keys=True)


def rows(path):
    out = {}
    for line in open(path):
        line = line.strip()
        if not line.startswith("{"):
            continue
        r = json.loads(line)
        for f in FIELDS:
            out[(r["post"], r["mode"], f)] = value(f, r[f])
    return out


if sys.argv[1] == "record":
    for (post, mode, field), v in sorted(rows(sys.argv[2]).items()):
        print("%s\t%s\t%s\t%s" % (post, mode, field, v))
    sys.exit(0)

got = rows(sys.argv[2])
want = {}
for line in open(sys.argv[3]):
    post, mode, field, v = line.rstrip("\n").split("\t", 3)
    want[(post, mode, field)] = v
bad = 0
STYLE = re.compile(r"<style>.*?</style>")
for key in sorted(want):
    if key[2] == "saved" and got.get(key) != want[key] and json.dumps(STYLE.sub("", json.loads(want[key]))) == got.get(key):
        print("%s %s %s: differs, as known: no <style> elements" % key)
    elif got.get(key) != want[key]:
        bad += 1
        print("%s %s %s:\n  PHP:       %s\n  HyScribe:  %s" % (key + (want[key][:600], (got.get(key) or "")[:600])))
for key, v in sorted(got.items()):
    if key[2] == "missing" and v != "[]" or key[2] == "save_failed" and v != "false":
        bad += 1
        print("%s %s %s: %s" % (key + (v,)))
print("%d of %d differ" % (bad, len(want)))
sys.exit(1 if bad else 0)
