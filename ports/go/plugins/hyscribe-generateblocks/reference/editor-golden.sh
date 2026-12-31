#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records tests/golden/editor.tsv.gz: editor-golden.php's row for each case
# below, a state of states.json as the administrator or as no user. Needs
# php.sh up with GenerateBlocks 2.5.2 in the oracle's plugins folder and,
# for the gp cases, GeneratePress 3.6.1 in its themes folder (as golden.sh
# puts them there); it writes nothing. The site's address is written as
# default-install.test:
#   reference/editor-golden.sh
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
DOCKER="${DOCKER:-docker}"
PHP="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
state() { python3 -I -c 'import json,sys; print(json.dumps(json.load(open(sys.argv[1]))[sys.argv[2]]))' "$here/states.json" "$1"; }
row() { "$DOCKER" exec -i -w /var/www/html "$PHP" php /dev/stdin "$1" "$2" "$3" < "$here/editor-golden.php"; }
{
  row admin 1 "$(state default)"
  row visitor 0 "$(state default)"
  row width 1 "$(state width)"
  row nosync 1 '{"generateblocks":{"sync_responsive_previews":false,"disable_google_fonts":true}}'
  row v1 1 '{"gb_use_v1_blocks":true}'
  row gp 1 "$(state gp)"
  row gpset 1 "$(state gpset)"
} | sed -E 's#http:(\\?/){2}127\.0\.0\.1:[0-9]+#http:\\/\\/default-install.test#g' | gzip -n9 > "$here/../tests/golden/editor.tsv.gz"
