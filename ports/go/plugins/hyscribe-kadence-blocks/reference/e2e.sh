#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# End to end: installs the package into a HyScribe release over the default
# install fixture of HYSCRIBE_SRC (7.2-twentytwentyfive, freshly up), then
# e2e.py activates it and compares the pages of reference/pages.jsonl's
# documents with tests/golden/e2e.tsv.gz. Needs db.sh up, curl and python3:
#   HYSCRIBE_BIN=<hyscribe> reference/e2e.sh <package.hyx>
# Recording the golden, with PHP's oracle up over the same fresh database:
#   python3 -I reference/e2e.py record http://127.0.0.1:<php port> docker <db container>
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
pid=
cleanup() {
  [ -z "$pid" ] || kill "$pid" 2>/dev/null || true
  [ -z "${HS_LOG:-}" ] || cp "$work/server.log" "$HS_LOG"
  rm -rf "$work"
}
trap cleanup EXIT
(cd "$site" && ./hyscribe plugin install --unsigned "$hyx")
(cd "$site" && exec ./hyscribe > "$work/server.log" 2>&1) &
pid=$!
for _ in $(seq 60); do curl -s -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep 1; done
python3 -I "$here/e2e.py" compare "http://127.0.0.1:$PORT" "$DOCKER" "$DB"
