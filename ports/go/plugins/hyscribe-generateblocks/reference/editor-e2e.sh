#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# The block editor in a headless browser, PHP's and HyScribe's over the same
# database: editor-browser.py opens each page of the list below as the
# administrator and saves it unchanged, and a page with a Container again
# with the first one's top padding changed, content.sql loaded again before
# each run. Then editor-rest.py answers the editor's routes as each role,
# and editor-page.py reads the plugin's tags on the editor's page.
# With "record" PHP's answers are written to tests/golden/editor-save.tsv,
# editor-rest.tsv and editor-page.tsv; without, HyScribe's are compared with them: the same
# blocks known, none missing (the "doesn't include support" warning), the
# same invalid ones and script errors, the same content edited and stored,
# and the same route answers and tags. Needs db.sh up, php.sh up answering as
# http://127.0.0.1:$HYSCRIBE_PHP_PORT with GenerateBlocks 2.5.2 in its
# plugins folder (for record), HyScribe serving the package, active, on
# 127.0.0.1:$HS_PORT (to compare), and the image of HyScribe's
# reference/screenshots/Dockerfile as $SHOTS_IMAGE:
#   reference/editor-e2e.sh [record]
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
golden="$here/../tests/golden/editor-save.tsv"
DOCKER="${DOCKER:-docker}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
IMAGE="${SHOTS_IMAGE:-hyscribe-shots:1.49.1}"
sql() { "$DOCKER" exec -i "$DB" mariadb -uwordpress -preference-only wordpress; }
reset() {
  sql < "$here/content-delete.sql"
  echo "DELETE FROM wp_posts WHERE post_type = 'revision' AND post_parent BETWEEN 100 AND 199;" | sql
  sql < "$here/content.sql"
}
trap 'sql < "$here/content-delete.sql" || true' EXIT
run() {
  reset
  "$DOCKER" run --rm --network host -e EDITOR_ADDRESS="127.0.0.1:${HS_PORT:-18279}" -v "$here:/r:ro" "$IMAGE" \
    python3 -I /r/editor-browser.py "$@"
}
out=$(mktemp)
# Pages with a Container are saved twice, the others unchanged only.
for run in 100:keep 102:keep 105:keep 105:padding 124:keep 124:padding; do
  post=${run%:*} mode=${run#*:}
  {
    if [ "${1:-}" = record ]; then
      run "http://127.0.0.1:${HYSCRIBE_PHP_PORT:-8081}" php "$post" "$mode"
    else
      run http://default-install.test hs "$post" "$mode"
    fi
  }
done > "$out"
reset
status=0
if [ "${1:-}" = record ]; then
  python3 -I "$here/editor-compare.py" record "$out" > "$golden"
  python3 -I "$here/editor-rest.py" "http://127.0.0.1:${HYSCRIBE_PHP_PORT:-8081}" php "$DOCKER" "$DB" record \
    > "$here/../tests/golden/editor-rest.tsv"
  python3 -I "$here/editor-page.py" "http://127.0.0.1:${HYSCRIBE_PHP_PORT:-8081}" php record > "$here/../tests/golden/editor-page.tsv"
else
  python3 -I "$here/editor-compare.py" compare "$out" "$golden" || status=$?
  python3 -I "$here/editor-rest.py" "http://127.0.0.1:${HS_PORT:-18279}" hs "$DOCKER" "$DB" compare \
    "$here/../tests/golden/editor-rest.tsv" || status=1
  python3 -I "$here/editor-page.py" "http://127.0.0.1:${HS_PORT:-18279}" hs compare "$here/../tests/golden/editor-page.tsv" || status=1
fi
rm -f "$out"
exit "$status"
