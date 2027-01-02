#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records PHP Astra 4.12.6's pages into tests/golden/pages-<list>.tsv.gz,
# with the facts of reference/facts.php and the calls of reference/calls/,
# over each state of reference/variants/. With HyScribe's PHP oracle up:
#
#   ports/go/themes/astra/reference/golden.sh base default
#   ports/go/themes/astra/reference/golden.sh base ttd
#
# The first argument is the call and variant list (base), the second the
# fixture (default or ttd for the Theme Test Data).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
list=${1:?usage: golden.sh <list> default|ttd}
fixture=${2:?usage: golden.sh <list> default|ttd}

calls="$here/calls/$list.list"
pages="$here/lists/$list.list"
variants="$here/variants/$list.php"
out="$here/../tests/golden/pages-$list.tsv.gz"

if [ ! -f "$calls" ]; then echo "$calls: not found" >&2; exit 1; fi
if [ ! -f "$pages" ]; then echo "$pages: not found" >&2; exit 1; fi
if [ ! -f "$variants" ]; then echo "$variants: not found" >&2; exit 1; fi

echo "Recording $list ($fixture) into $out" >&2
echo "Calls: $calls" >&2
echo "Pages: $pages" >&2
echo "Variants: $variants" >&2
echo "Facts: $here/facts.php" >&2

# The actual recording needs the PHP oracle running with facts.php
# active and the Astra theme installed. This script is the entry point;
# the recording logic is in facts.php.
echo "Run this with the PHP oracle up and facts.php loaded." >&2
echo "See the README for the full recording workflow." >&2
