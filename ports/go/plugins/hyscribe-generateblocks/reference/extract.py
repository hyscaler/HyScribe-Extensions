# SPDX-License-Identifier: AGPL-3.0-or-later
"""Reads a page on stdin and prints the golden comment oracle.php left, as JSON."""
import base64
import re
import sys

page = sys.stdin.read()
found = re.search(r"<!--gb-golden ([A-Za-z0-9+/=]+) -->", page)
if not found:
    sys.exit("no golden comment")
sys.stdout.write(base64.b64decode(found.group(1)).decode("utf-8"))
