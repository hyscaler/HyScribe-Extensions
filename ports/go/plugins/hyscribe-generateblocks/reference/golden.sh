#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records GenerateBlocks 2.5.2's PHP goldens in HyScribe's PHP oracle, with
# the pinned plugin active through the must-use plugin oracle.php:
# tests/golden/pages.tsv.gz holds, for each request of requests.list, what
# the port is given and what PHP printed (oracle.php, site.php);
# tests/golden/css.tsv.gz the CSS of random attributes of each legacy block,
# with the default options, a wider container, other breakpoints and a right-to-left locale (css-cases.php);
# tests/golden/functions.tsv.gz what the PHP functions the port redoes answer
# over random inputs (functions.php). The test
# content of content.sql, and before its request the long page of long-page.py, are added and deleted after. Needs php.sh up over a
# fresh db.sh up, unzip, sha256sum, gzip, curl and python3; GB_ZIP=<file>
# reads the pinned archive from there instead of
# target/original/generateblocks.2.5.2.zip.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
PORT="${HYSCRIBE_PHP_PORT:-8081}"
sha=6bca458aad4289f80342a9369686e646050b30b0a18086cac16575cf31737e29
zip="${GB_ZIP:-$root/target/original/generateblocks.2.5.2.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv '^generateblocks/'; then
  echo "$zip: an entry outside generateblocks/" >&2
  exit 1
fi
WP=/var/www/html
work=$(mktemp -d)
sql() { "$DOCKER" exec -i "$DB" mariadb -uwordpress -preference-only wordpress; }
cleanup() {
  sql < "$here/content-delete.sql" || true
  "$DOCKER" exec "$NAME" rm -rf /tmp/gb-states.json /tmp/gb-site.php /tmp/gb-css-cases.php /tmp/gb-functions.php \
    "$WP/wp-content/plugins/generateblocks" "$WP/wp-content/mu-plugins/gb-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/generateblocks" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/gb-states.json" < "$here/states.json"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/gb-site.php" < "$here/site.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/gb-css-cases.php" < "$here/css-cases.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/gb-functions.php" < "$here/functions.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/gb-golden-oracle.php" < "$here/oracle.php"
sql < "$here/content.sql"
out="$here/../tests/golden"
breakpoints='{"desktop":"(min-width: 1200px)","tablet":"(max-width: 900px)","tablet_only":"(min-width: 600px) and (max-width: 900px)","mobile":"(max-width: 599px)"}'
mkdir -p "$out"

{
  "$DOCKER" exec -w "$WP" "$NAME" php /tmp/gb-css-cases.php 1 300 | sed 's/^/default\t/'
  "$DOCKER" exec -w "$WP" "$NAME" php /tmp/gb-css-cases.php 2 60 '{"container_width":1240}' | sed 's/^/width\t/'
  "$DOCKER" exec -w "$WP" "$NAME" php /tmp/gb-css-cases.php 3 60 '' "$breakpoints" | sed 's/^/breakpoints\t/'
  "$DOCKER" exec -w "$WP" "$NAME" php /tmp/gb-css-cases.php 4 60 '' '' rtl | sed 's/^/rtl\t/'
} | gzip -n -9 > "$out/css.tsv.gz"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/gb-functions.php 1 400 | gzip -n -9 > "$out/functions.tsv.gz"

: > "$work/pages.tsv"
while read -r state path; do
  case "$state" in ''|'#'*) continue ;; esac
  # The long page is added for its own request, the last, so that the
  # queries of the other pages do not list it.
  [ "$path" != "/?page_id=125" ] || python3 -I "$here/long-page.py" | sql
  curl -sS -b "gb_golden_state=$state" "http://127.0.0.1:$PORT$path" > "$work/page.html"
  printf '%s\t%s\t%s\n' "$state" "$path" "$(python3 -I "$here/extract.py" < "$work/page.html")" >> "$work/pages.tsv"
done < "$here/requests.list"
gzip -n -9 < "$work/pages.tsv" > "$out/pages.tsv.gz"
ls -l "$out"
