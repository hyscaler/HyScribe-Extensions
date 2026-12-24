#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# End to end: unpacks the package into a HyScribe release's themes/bloghash/
# and approves it by hand (a release installs no theme package yet), makes
# it the active theme of a fixture database, then e2e.py stores each state of
# the goldens that only mods and options make and compares the theme's parts
# of each page with PHP's. Needs db.sh up from HYSCRIBE_SRC (fresh), the
# oracle's PHP container of golden.sh run with BH_KEEP=1 (for the
# variants), curl, unzip and python3. Theme Test Data rows keep only a hash,
# so for them BH_PAGES names the folder golden.sh wrote PHP's pages to:
#   HYSCRIBE_BIN=<hyscribe> [BH_PAGES=<folder>] reference/e2e.sh <package.hyx> default|ttd
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
hyx=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
fixture=$2
DOCKER="${DOCKER:-docker}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
DB_PORT="${HYSCRIBE_DB_PORT:-3307}"
PHP="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
PHP_PORT="${HYSCRIBE_PHP_PORT:-8081}"
PORT="${HS_PORT:-18297}"
case "$fixture" in
  default) name=wordpress host=default-install.test ;;
  ttd) name=wordpress_ttd host=theme-test-data.test ;;
  *) echo "fixture: default or ttd" >&2; exit 2 ;;
esac
work=$(mktemp -d)
site="$work/hyscribe"
mkdir -p "$site/themes/bloghash"
cp "$HYSCRIBE_BIN" "$site/hyscribe"
unzip -q -d "$site/themes/bloghash" "$hyx"
cp "$site/themes/bloghash/hyscribe.ext.toml" "$site/themes/bloghash/approved.ext.toml"
key() { head -c 48 /dev/urandom | base64 | tr -d '/+=\n'; }
{
  printf 'DB_HOST=127.0.0.1\nDB_PORT=%s\nDB_NAME=%s\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n' "$DB_PORT" "$name"
  printf 'PORT=%s\nMODE=primary\nPAGE_CACHE=off\nOBJECT_CACHE=off\n' "$PORT"
  for k in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=%s\n' "$k" "$(key)"
  done
} > "$site/.env"
chmod 600 "$site/.env"
"$DOCKER" exec "$DB" mariadb-dump -uwordpress -preference-only "$name" wp_options > "$work/options.sql"
"$DOCKER" exec -i "$PHP" php > "$work/variants.json" <<'PHP'
<?php
function wp_json_encode( $v, $f = 0 ) { return json_encode( $v, $f ); }
$all = array();
foreach ( glob( '/var/www/html/wp-content/mu-plugins/bloghash/variants-*.php' ) as $f ) {
	$all = array_merge( $all, require $f );
}
echo json_encode( $all );
PHP
pid=
cleanup() {
  [ -z "$pid" ] || kill "$pid" 2>/dev/null || true
  [ -z "${HS_LOG:-}" ] || cp "$work/server.log" "$HS_LOG"
  "$DOCKER" exec -i "$DB" mariadb -uwordpress -preference-only "$name" < "$work/options.sql" || true
  rm -rf "$work"
}
trap cleanup EXIT
echo "UPDATE wp_options SET option_value = 'bloghash' WHERE option_name IN ('stylesheet', 'template');" |
  "$DOCKER" exec -i "$DB" mariadb -uwordpress -preference-only "$name"
(cd "$site" && exec ./hyscribe > "$work/server.log" 2>&1) &
pid=$!
for _ in $(seq 60); do curl -s -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep 1; done
python3 -I "$here/e2e.py" "http://127.0.0.1:$PORT" "$host" "http://127.0.0.1:$PHP_PORT" "$fixture" "$work" "$DOCKER" "$DB" "$name"
