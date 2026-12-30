#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
#
# End to end: Stackable active in PHP inserts the fixture pages of pages/
# (its save_post writes their optimized CSS), then is deactivated; the
# package is installed into a HyScribe release over the same database and
# activated as the administrator, and e2e.py compares the pages of each
# state as both answer them, then the optimized CSS the port saves through
# the REST API with what PHP saved. Needs php.sh up over a fresh db.sh up
# from HYSCRIBE_SRC's reference/default-install, curl, unzip and python3;
# STACKABLE_ZIP=<file> reads the pinned archive from there:
#   HYSCRIBE_BIN=<hyscribe> reference/e2e.sh <package.hyx>
# Reset the database after.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
hyx=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
DOCKER="${DOCKER:-docker}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
DB_PORT="${HYSCRIBE_DB_PORT:-3307}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
PHP_PORT="${HYSCRIBE_PHP_PORT:-8081}"
PORT="${HS_PORT:-18279}"
slug=stackable-ultimate-gutenberg-blocks
sha=e71698ff6f1af151981c3db7a5992e2f0a22e53011294edb49dbb95023b2afe9
zip="${STACKABLE_ZIP:?set STACKABLE_ZIP to the archive of Stackable 3.20.5}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
work=$(mktemp -d)
site="$work/site"
mkdir -p "$site"
pid=
cleanup() {
  [ -z "$pid" ] || kill "$pid" 2>/dev/null || true
  [ -z "${HS_LOG:-}" ] || cp "$work/server.log" "$HS_LOG"
  "$DOCKER" exec "$NAME" rm -rf /tmp/stk-pages /tmp/stk-states.php /tmp/stk-state.php /tmp/stk-insert.php \
    "$WP/wp-content/plugins/$slug"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/$slug" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" cp "$here/pages" "$NAME:/tmp/stk-pages"
"$DOCKER" cp "$here/states.php" "$NAME:/tmp/stk-states.php"
"$DOCKER" cp "$here/state.php" "$NAME:/tmp/stk-state.php"
"$DOCKER" cp "$here/insert.php" "$NAME:/tmp/stk-insert.php"
php() { "$DOCKER" exec -w "$WP" "$NAME" php "$@"; }
php -r 'require "wp-load.php"; require_once ABSPATH . "wp-admin/includes/plugin.php"; $r = activate_plugin( "'"$slug"'/plugin.php" ); if ( is_wp_error( $r ) ) { exit( 1 ); }'
php /tmp/stk-insert.php > "$work/pages"
host=$(php -r 'require "wp-load.php"; echo parse_url( home_url(), PHP_URL_HOST ) . ( parse_url( home_url(), PHP_URL_PORT ) ? ":" . parse_url( home_url(), PHP_URL_PORT ) : "" );')

cp "$HYSCRIBE_BIN" "$site/hyscribe"
key() { head -c 48 /dev/urandom | base64 | tr -d '/+=\n'; }
{
  printf 'DB_HOST=127.0.0.1\nDB_PORT=%s\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n' "$DB_PORT"
  printf 'PORT=%s\nMODE=primary\nPAGE_CACHE=off\nOBJECT_CACHE=off\n' "$PORT"
  for k in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=%s\n' "$k" "$(key)"
  done
} > "$site/.env"
chmod 600 "$site/.env"
(cd "$site" && ./hyscribe plugin install --unsigned "$hyx")
# HyScribe 0.2.9 and later run it once its permissions are decided (ADR 0032).
(cd "$site" && { ! ./hyscribe plugin grants hyscribe-stackable >/dev/null 2>&1 || ./hyscribe plugin grants hyscribe-stackable --approve-all; })
(cd "$site" && exec ./hyscribe > "$work/server.log" 2>&1) &
pid=$!
for _ in $(seq 60); do curl -s -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep 1; done
python3 -I "$here/e2e.py" "http://127.0.0.1:$PORT" "http://127.0.0.1:$PHP_PORT" "$host" "$work/pages" "$DOCKER" "$NAME" "$DB"
