#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# End to end: PHP WordPress with Table of Contents Plus 202609.1 and a
# HyScribe release with the package installed, over the same database.
# e2e-state.php adds the test posts and an editor, e2e.py activates the
# plugin from HyScribe's Plugins screen (the file the port replaces, so PHP
# runs the original from then on), compares each page in each state of the
# settings, and saves the settings. Needs db.sh up (fresh) and php.sh up from
# HYSCRIBE_SRC's reference/default-install (HYSCRIBE_DB_PORT,
# HYSCRIBE_PHP_CONTAINER and HYSCRIBE_PHP_PORT as given to them), unzip,
# sha256sum, curl and python3. With E2E_THEME=<slug>, E2E_THEME_DIR=<the
# classic theme's folder> and E2E_THEME_HYX=<its port's package>, the widget
# is also compared on that theme (recorded with Inspiro 2.3.8 and the port
# ports/go/themes/inspiro).
#   HYSCRIBE_BIN=<hyscribe for linux> reference/e2e.sh <package.hyx>
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
hyx=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
DOCKER="${DOCKER:-docker}"
PHP="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
PHP_PORT="${HYSCRIBE_PHP_PORT:-8081}"
DB_PORT="${HYSCRIBE_DB_PORT:-33061}"
PORT="${HS_PORT:-18302}"
slug=table-of-contents-plus
sha=e4c25acfe833803eae633bd668250791ec325b987cf937e0b1acea668041ad48
WP=/var/www/html
work=$(mktemp -d)
pid=
cleanup() {
  [ -z "$pid" ] || kill "$pid" 2>/dev/null || true
  [ -z "${HS_LOG:-}" ] || cp "$work/server.log" "$HS_LOG" || true
  "$DOCKER" exec -w "$WP" "$PHP" php /tmp/toc-e2e.php teardown || true
  "$DOCKER" exec "$PHP" rm -rf /tmp/toc-e2e.php "$WP/wp-content/plugins/$slug" || true
  rm -rf "$work"
}
trap cleanup EXIT

zip="${TOC_ZIP:-$work/$slug.zip}"
[ -n "${TOC_ZIP:-}" ] || curl -fsSL --proto =https --tlsv1.2 -o "$zip" "https://downloads.wordpress.org/plugin/$slug.202609.1.zip"
echo "$sha  $zip" | sha256sum --check --status || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
mkdir "$work/archive"
unzip -q -d "$work/archive" "$zip"
"$DOCKER" cp "$work/archive/$slug" "$PHP:$WP/wp-content/plugins/"
"$DOCKER" cp "$here/e2e-state.php" "$PHP:/tmp/toc-e2e.php"
"$DOCKER" exec -w "$WP" "$PHP" php /tmp/toc-e2e.php setup > "$work/setup.json"

site="$work/site"
mkdir -p "$site"
cp "$HYSCRIBE_BIN" "$site/hyscribe"
key() { head -c 48 /dev/urandom | base64 | tr -d '/+=\n'; }
{
  printf 'DB_HOST=127.0.0.1\nDB_PORT=%s\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n' "$DB_PORT"
  printf 'PORT=%s\nMODE=primary\nPAGE_CACHE=off\nOBJECT_CACHE=off\n' "$PORT"
  printf 'WP_HOME=http://127.0.0.1:%s\nWP_SITEURL=http://127.0.0.1:%s\n' "$PHP_PORT" "$PHP_PORT"
  for k in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=%s\n' "$k" "$(key)"
  done
} > "$site/.env"
chmod 600 "$site/.env"
(cd "$site" && ./hyscribe plugin install --unsigned "$hyx" && ./hyscribe plugin grants hyscribe-toc-plus --approve-all)
if [ -n "${E2E_THEME:-}" ]; then
  "$DOCKER" cp "$E2E_THEME_DIR" "$PHP:$WP/wp-content/themes/$E2E_THEME"
  (cd "$site" && ./hyscribe theme install --unsigned "$E2E_THEME_HYX")
fi
(cd "$site" && exec ./hyscribe > "$work/server.log" 2>&1) &
pid=$!
for _ in $(seq 60); do curl -s -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep 1; done
python3 -I "$here/e2e.py" "http://127.0.0.1:$PHP_PORT" "http://127.0.0.1:$PORT" "$work/setup.json" "$DOCKER" "$PHP"
