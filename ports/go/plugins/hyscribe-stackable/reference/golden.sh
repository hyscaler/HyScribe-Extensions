#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
#
# Records Stackable 3.20.5's PHP golden into tests/golden/pages.tsv: the
# fixture pages of pages/ inserted as the administrator, then viewed in
# every state of states.php (the long page, pages/long.html, in the
# defaults only) with the must-use plugin recorder.php, which
# keeps each block's render_block stages, the assets, body classes, head and
# footer, then helpers.php records the PHP the port reimplements into
# tests/golden/helpers.tsv. Needs php.sh up over a fresh db.sh up, unzip and sha256sum;
# STACKABLE_ZIP=<file> reads the pinned archive from there instead of
# target/original/. Reset the database after: the pages stay.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
PORT="${HYSCRIBE_PHP_PORT:-8081}"
slug=stackable-ultimate-gutenberg-blocks
sha=e71698ff6f1af151981c3db7a5992e2f0a22e53011294edb49dbb95023b2afe9
zip="${STACKABLE_ZIP:-$root/target/original/$slug.3.20.5.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
  echo "$zip: an entry outside $slug/" >&2
  exit 1
fi
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/stk-rec /tmp/stk-pages /tmp/stk-states.php /tmp/stk-state.php \
    /tmp/stk-insert.php "$WP/wp-content/plugins/$slug" "$WP/wp-content/mu-plugins/stk-recorder.php"
  "$DOCKER" exec "$NAME" rm -f /tmp/stk-helpers.php
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/$slug" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" cp "$here/pages" "$NAME:/tmp/stk-pages"
"$DOCKER" cp "$here/states.php" "$NAME:/tmp/stk-states.php"
"$DOCKER" cp "$here/state.php" "$NAME:/tmp/stk-state.php"
"$DOCKER" cp "$here/insert.php" "$NAME:/tmp/stk-insert.php"
"$DOCKER" exec -w "$WP" "$NAME" php -r 'require "wp-load.php"; require_once ABSPATH . "wp-admin/includes/plugin.php"; $r = activate_plugin( "'"$slug"'/plugin.php" ); if ( is_wp_error( $r ) ) { exit( 1 ); }'
pages=$("$DOCKER" exec -w "$WP" "$NAME" php /tmp/stk-insert.php)
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" cp "$here/recorder.php" "$NAME:$WP/wp-content/mu-plugins/stk-recorder.php"
host=$("$DOCKER" exec -w "$WP" "$NAME" php -r 'require "wp-load.php"; echo parse_url( home_url(), PHP_URL_HOST ) . ( parse_url( home_url(), PHP_URL_PORT ) ? ":" . parse_url( home_url(), PHP_URL_PORT ) : "" );')
out="$here/../tests/golden"
mkdir -p "$out"
: > "$out/pages.tsv"
states=$("$DOCKER" exec "$NAME" php -r '$s = require "/tmp/stk-states.php"; echo implode( " ", array_keys( $s ) );')
for state in $states; do
  ua=$("$DOCKER" exec -w "$WP" "$NAME" php /tmp/stk-state.php "$state")
  while read -r page id; do
    # The long page of long-page.py only in the defaults: it is there for
    # its length.
    [ "$page" != long ] || [ "$state" = default ] || continue
    curl -fsS -o /dev/null -A "$ua" -H "Host: $host" "http://127.0.0.1:$PORT/?page_id=$id&stk_rec=$state-$page"
    json=$("$DOCKER" exec "$NAME" php -r 'echo json_encode( json_decode( file_get_contents( "/tmp/stk-rec/'"$state-$page"'.json" ) ), JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );')
    printf '%s\t%s\t%s\t%s\n' "$state" "$page" "$ua" "$json" >> "$out/pages.tsv"
  done <<< "$pages"
done
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/stk-state.php default > /dev/null
"$DOCKER" cp "$here/helpers.php" "$NAME:/tmp/stk-helpers.php"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/stk-helpers.php > "$out/helpers.tsv"
wc -c "$out/pages.tsv" "$out/helpers.tsv"
