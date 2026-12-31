#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
#
# The block editor in a headless browser, PHP's and HyScribe's over the same
# database: editor-browser.py opens each page of editor-content.sql as the
# administrator and saves it unchanged, and the Columns, Text and mixed
# pages again with one change (the column gap, the text's color),
# editor-content.sql loaded again before each run. Then editor-rest.py
# answers the editor's routes as each role, and editor-page.py reads the
# plugin's tags on the editor's page. With "record" PHP's answers are
# written to tests/golden/editor-save.tsv, editor-rest.tsv and
# editor-page.tsv; without, HyScribe's are compared with them: the same
# blocks known, none missing (the "doesn't include support" warning), the
# same invalid ones and script errors, the same content edited and stored,
# and the same route answers and tags. PHP records with HyScribe's
# DISALLOW_UNFILTERED_HTML (editor-unfiltered.php). Needs db.sh up, php.sh
# up answering as http://127.0.0.1:$HYSCRIBE_PHP_PORT with Stackable 3.20.5
# active in its plugins folder (for record), HyScribe serving the
# package, active, on 127.0.0.1:$HS_PORT (to compare), over the database
# the record was made on or one PHP's Stackable has loaded on (it stores
# its default color schemes then), and the image of HyScribe's
# reference/screenshots/Dockerfile as $SHOTS_IMAGE:
#   reference/editor-e2e.sh [record]
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
golden="$here/../tests/golden"
DOCKER="${DOCKER:-docker}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
PHP="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
MU=/var/www/html/wp-content/mu-plugins
IMAGE="${SHOTS_IMAGE:-hyscribe-shots:1.49.1}"
PHP_BASE="http://127.0.0.1:${HYSCRIBE_PHP_PORT:-8081}"
HS_BASE="http://127.0.0.1:${HS_PORT:-18279}"
sql() { "$DOCKER" exec -i "$DB" mariadb -uwordpress -preference-only wordpress; }
reset() {
  sql < "$here/editor-content-delete.sql"
  sql < "$here/editor-content.sql"
}
cleanup() {
  sql < "$here/editor-content-delete.sql" || true
  [ "${1:-}" != record ] || "$DOCKER" exec "$PHP" rm -f "$MU/stk-editor-unfiltered.php"
}
trap 'cleanup "${1:-}"' EXIT
if [ "${1:-}" = record ]; then
  "$DOCKER" exec "$PHP" mkdir -p "$MU"
  "$DOCKER" cp "$here/editor-unfiltered.php" "$PHP:$MU/stk-editor-unfiltered.php"
fi
run() {
  reset
  "$DOCKER" run --rm --network host -e EDITOR_ADDRESS="127.0.0.1:${HS_PORT:-18279}" -v "$here:/r:ro" "$IMAGE" \
    python3 -I /r/editor-browser.py "$@"
}
out=$(mktemp)
for run in 200:keep 200:gap 201:keep 201:color 202:keep 203:keep 204:keep 205:keep 205:gap 205:color; do
  post=${run%:*} mode=${run#*:}
  if [ "${1:-}" = record ]; then
    run "$PHP_BASE" php "$post" "$mode"
  else
    run http://default-install.test hs "$post" "$mode"
  fi
done > "$out"
reset
status=0
if [ "${1:-}" = record ]; then
  python3 -I "$here/editor-compare.py" record "$out" > "$golden/editor-save.tsv"
  python3 -I "$here/editor-rest.py" "$PHP_BASE" php "$DOCKER" "$DB" record > "$golden/editor-rest.tsv"
  python3 -I "$here/editor-page.py" "$PHP_BASE" php record > "$golden/editor-page.tsv"
else
  python3 -I "$here/editor-compare.py" compare "$out" "$golden/editor-save.tsv" || status=$?
  python3 -I "$here/editor-rest.py" "$HS_BASE" hs "$DOCKER" "$DB" compare "$golden/editor-rest.tsv" || status=1
  python3 -I "$here/editor-page.py" "$HS_BASE" hs compare "$golden/editor-page.tsv" || status=1
fi
rm -f "$out"
exit "$status"
