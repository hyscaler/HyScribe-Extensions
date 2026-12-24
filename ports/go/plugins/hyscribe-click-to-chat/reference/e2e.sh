#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# End to end: installs the package into a HyScribe release over a fresh
# default install fixture, answering as the address PHP's goldens were
# recorded at, then e2e.py activates it as the administrator and compares
# the stored options, the pages of the cases of tests/golden/cases.jsonl.gz,
# the settings routes and the settings screen with the goldens. Needs db.sh
# up from HYSCRIBE_SRC's reference/default-install (fresh), curl and
# python3:
#   HYSCRIBE_BIN=<hyscribe> reference/e2e.sh <package.hyx>
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
hyx=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
DOCKER="${DOCKER:-docker}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
DB_PORT="${HYSCRIBE_DB_PORT:-3307}"
PORT="${HS_PORT:-18496}"
# The address PHP's golden answered as.
HOME_URL="${CTC_HOME:-http://127.0.0.1:18096}"
work=$(mktemp -d)
site="$work/site"
mkdir -p "$site"
cp "$HYSCRIBE_BIN" "$site/hyscribe"
key() { head -c 48 /dev/urandom | base64 | tr -d '/+=\n'; }
{
  printf 'DB_HOST=127.0.0.1\nDB_PORT=%s\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n' "$DB_PORT"
  printf 'PORT=%s\nMODE=primary\nPAGE_CACHE=off\nOBJECT_CACHE=off\nAUTHOR_ARCHIVES=on\n' "$PORT"
  for k in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=%s\n' "$k" "$(key)"
  done
} > "$site/.env"
chmod 600 "$site/.env"

# What the run changes in the fixture is put back after: the site's
# address, the active plugins, post 1 and the plugin's own rows.
sql() { "$DOCKER" exec -i "$DB" mariadb -N -uwordpress -preference-only wordpress; }
"$DOCKER" exec "$DB" mariadb-dump -uwordpress -preference-only --no-create-info --skip-extended-insert wordpress wp_options \
  --where="option_name IN ('siteurl', 'home', 'active_plugins')" > "$work/options.sql"
"$DOCKER" exec "$DB" mariadb-dump -uwordpress -preference-only --no-create-info --skip-extended-insert wordpress wp_posts --where="ID = 1" > "$work/post.sql"
pid=
cleanup() {
  [ -z "$pid" ] || kill "$pid" 2>/dev/null || true
  [ -z "${HS_LOG:-}" ] || cp "$work/server.log" "$HS_LOG"
  { echo "DELETE FROM wp_options WHERE option_name IN ('siteurl', 'home', 'active_plugins') OR option_name LIKE 'ht\\_ctc\\_%' OR option_name = 'ccw_options';"
    echo "DELETE FROM wp_posts WHERE ID = 1; DELETE FROM wp_postmeta WHERE post_id = 1 AND meta_key = 'ht_ctc_pagelevel';"
    cat "$work/options.sql" "$work/post.sql"; } | sql || true
  rm -rf "$work"
}
trap cleanup EXIT
echo "UPDATE wp_options SET option_value = '$HOME_URL' WHERE option_name IN ('siteurl', 'home');" | sql

(cd "$site" && ./hyscribe plugin install --unsigned "$hyx")
(cd "$site" && exec ./hyscribe > "$work/server.log" 2>&1) &
pid=$!
for _ in $(seq 60); do curl -s -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep 1; done
python3 -I "$here/e2e.py" "http://127.0.0.1:$PORT" "$HOME_URL" "$DOCKER" "$DB"
