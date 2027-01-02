#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# End to end: installs Contact Form 7's package and this one into a
# HyScribe release over the database PHP's golden was recorded on, after
# `golden.sh setup` has saved the same pages and form, and runs it in a
# container. e2e.py then activates both, stores each case's actions and
# compares the feedback answers (mail going to smtp-sink.php), the
# honeypot's fields on the form's page, the shortcodes and the settings
# page with the golden. Needs db.sh up and php.sh up from HYSCRIBE_SRC's
# reference/default-install (fresh, as for golden.sh; HYSCRIBE_DB_CONTAINER
# and HYSCRIBE_REF_NETWORK as given to them), curl and python3:
#   HYSCRIBE_BIN=<hyscribe for linux amd64> reference/e2e.sh <contact forms .hyx> <package.hyx>
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
abs() { echo "$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"; }
cf7=$(abs "$1")
hyx=$(abs "$2")
DOCKER="${DOCKER:-docker}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
NETWORK="${HYSCRIBE_REF_NETWORK:-hyscribe-ref}"
IMAGE="${WORDPRESS_IMAGE:-wordpress:7.2-php8.4-apache}"
SITE="${CF7R_SITE_CONTAINER:-hs-cf7r-site}"
SINK="${CF7R_SINK_CONTAINER:-hs-cf7r-sink}"
PORT="${HS_PORT:-18471}"
# The address PHP's golden answered as.
HOME_URL="${CF7R_HOME:-http://127.0.0.1:8081}"
work=$(mktemp -d)
cleanup() {
  [ -z "${HS_LOG:-}" ] || "$DOCKER" logs "$SITE" > "$HS_LOG" 2>&1 || true
  "$DOCKER" rm -fv "$SINK" "$SITE" >/dev/null 2>&1 || true
  [ ! -d "$work/site" ] || "$DOCKER" run --rm --user 0 -v "$work/site:/site" --entrypoint chown "$IMAGE" -R 0:0 /site || true
  rm -rf "$work"
}
trap cleanup EXIT

ids=$("$here/golden.sh" setup)
site="$work/site"
mkdir -p "$site"
cp "$HYSCRIBE_BIN" "$site/hyscribe"
rand() { head -c 48 /dev/urandom | base64 | tr -d '/+=\n'; }
{
  printf 'DB_HOST=%s\nDB_PORT=3306\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n' "$DB"
  printf 'BIND_HOST=0.0.0.0\nPORT=8080\nMODE=primary\nPAGE_CACHE=off\nOBJECT_CACHE=off\n'
  printf 'SMTP_HOST=127.0.0.1\nSMTP_PORT=2525\nSMTP_TLS=none\n'
  printf 'WP_HOME=%s\nWP_SITEURL=%s\n' "$HOME_URL" "$HOME_URL"
  for k in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=%s\n' "$k" "$(rand)"
  done
} > "$site/.env"
chmod 600 "$site/.env"
# Each package's permissions approved, as the administrator does on its
# Permissions screen.
(cd "$site" && ./hyscribe plugin install --unsigned "$cf7" && ./hyscribe plugin install --unsigned "$hyx" &&
  ./hyscribe plugin grants hyscribe-contact-forms --approve-all &&
  ./hyscribe plugin grants hyscribe-cf7-redirect --approve-all) >/dev/null
# HyScribe runs as an ordinary user and reads a .env only its owner can.
"$DOCKER" run --rm --user 0 -v "$site:/site" --entrypoint chown "$IMAGE" -R 33:33 /site
"$DOCKER" run -d --name "$SITE" --network "$NETWORK" --user 33:33 -p "127.0.0.1:$PORT:8080" \
  -v "$site:/site" -w /site --entrypoint /site/hyscribe "$IMAGE" >/dev/null
"$DOCKER" run -d --name "$SINK" --network "container:$SITE" -v "$here/smtp-sink.php:/sink.php:ro" --entrypoint php "$IMAGE" /sink.php >/dev/null
for _ in $(seq 60); do curl -s -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep 1; done

python3 -I "$here/e2e.py" "http://127.0.0.1:$PORT" "$ids" "$DOCKER" "$DB"
