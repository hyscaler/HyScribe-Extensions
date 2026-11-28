# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Reads a page reference/facts.php marked on stdin and writes it with what
# wp_head() printed (from its mark to </head>, where WordPress hoists late
# styles) and what wp_footer() printed cut out, each left as the mark
# <!--tt1:wp_head--> or <!--tt1:wp_footer-->, then escaped for one TSV
# field: backslash, tab, newline and carriage return as \\, \t, \n and \r.
import sys

page = sys.stdin.buffer.read()
head = b"<!--tt1:wp_head-->"
foot = b"<!--tt1:wp_footer-->"
start = page.find(head)
if start >= 0:
    end = page.index(b"</head>", start)
    page = page[: start + len(head)] + page[end:]
start = page.find(foot)
if start >= 0:
    end = page.index(b"<!--/tt1:wp_footer-->", start)
    page = page[: start + len(foot)] + page[end + len(b"<!--/tt1:wp_footer-->") :]
for raw, escaped in ((b"\\", b"\\\\"), (b"\t", b"\\t"), (b"\n", b"\\n"), (b"\r", b"\\r")):
    page = page.replace(raw, escaped)
sys.stdout.buffer.write(page)
