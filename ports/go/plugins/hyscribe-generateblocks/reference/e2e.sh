#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# End to end: installs the package into a HyScribe release over a fresh
# default install fixture, activates it as the administrator and adds the
# test content of content.sql (and long-page.py's and site-pages.py's before
# their requests), then e2e.py replays requests.list in each state and
# compares the plugin's blocks, its inline CSS and its scripts with the PHP
# golden, and the site's pages in a REST collection of every page. Then
# settings-e2e.py saves the Settings screen. A fault
# of the plugin in the server's log fails it. Needs db.sh up from HYSCRIBE_SRC's reference/default-install
# (fresh), curl and python3:
#   HYSCRIBE_BIN=<hyscribe> reference/e2e.sh <package.hyx>
# GP_HYX=<generatepress.hyx> installs GeneratePress's port too and compares
# the states with that theme active, which are left out without it.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
hyx=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
DOCKER="${DOCKER:-docker}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
DB_PORT="${HYSCRIBE_DB_PORT:-3307}"
PORT="${HS_PORT:-18279}"
work=$(mktemp -d)
site="$work/site"
mkdir -p "$site"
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
sql() { "$DOCKER" exec -i "$DB" mariadb -uwordpress -preference-only wordpress; }
pid=
cleanup() {
  [ -z "$pid" ] || kill "$pid" 2>/dev/null || true
  [ -z "${HS_LOG:-}" ] || cp "$work/server.log" "$HS_LOG"
  sql < "$here/content-delete.sql" || true
  rm -rf "$work"
}
trap cleanup EXIT
(cd "$site" && ./hyscribe plugin install --unsigned "$hyx")
# GeneratePress's port, for the states with that theme active.
if [ -n "${GP_HYX:-}" ]; then
  (cd "$site" && ./hyscribe theme install --unsigned "$GP_HYX")
  (cd "$site" && { ! ./hyscribe theme grants generatepress >/dev/null 2>&1 || ./hyscribe theme grants generatepress --approve-all; })
fi
# HyScribe 0.2.9 and later run it once its permissions are decided (ADR 0032).
(cd "$site" && { ! ./hyscribe plugin grants hyscribe-generateblocks >/dev/null 2>&1 || ./hyscribe plugin grants hyscribe-generateblocks --approve-all; })
(cd "$site" && exec ./hyscribe > "$work/server.log" 2>&1) &
pid=$!
for _ in $(seq 60); do curl -s -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep 1; done
sql < "$here/content.sql"
python3 -I "$here/e2e.py" "http://127.0.0.1:$PORT" "$DOCKER" "$DB"
python3 -I "$here/settings-e2e.py" "http://127.0.0.1:$PORT" "$DOCKER" "$DB"
# A request that ran the plugin out of its memory, or trapped, logged it.
if grep "extension hyscribe-generateblocks: " "$work/server.log"; then
  exit 1
fi
