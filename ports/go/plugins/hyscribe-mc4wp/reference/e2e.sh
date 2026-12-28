#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# End to end: installs the package into a HyScribe release over a fresh
# default install fixture and runs it in a container with outbound HTTP on,
# beside the fake Mailchimp server of fakemc/ under every API host name on
# an internal network, so nothing can reach Mailchimp. e2e.py then
# activates the plugin, stores the golden's forms and the settings, and
# compares pages, posted forms, the REST route, the settings page and the
# requests the fake server logged with the PHP golden. Needs db.sh up from
# HYSCRIBE_SRC's reference/default-install (fresh; HYSCRIBE_DB_CONTAINER and
# HYSCRIBE_REF_NETWORK as given to it), Go, curl and python3:
#   HYSCRIBE_BIN=<hyscribe for linux amd64> reference/e2e.sh <package.hyx>
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
hyx=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
DOCKER="${DOCKER:-docker}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
NETWORK="${HYSCRIBE_REF_NETWORK:-hyscribe-ref}"
IMAGE="${WORDPRESS_IMAGE:-wordpress:7.2-php8.4-apache}"
PUB="${MC_PUB_NETWORK:-hs-mc-pub}"
FAKE="${MC_FAKE_CONTAINER:-hs-mc-fake}"
SITE="${MC_SITE_CONTAINER:-hs-mc-site}"
PORT="${HS_PORT:-18462}"
# The address PHP's golden answered as: the site's home and the client's User-Agent.
HOME_URL="${MC_HOME:-http://127.0.0.1:18461}"
fake_ip=11.200.0.10
work=$(mktemp -d)
cleanup() {
  [ -z "${HS_LOG:-}" ] || "$DOCKER" logs "$SITE" > "$HS_LOG" 2>&1 || true
  "$DOCKER" rm -fv "$SITE" "$FAKE" >/dev/null 2>&1 || true
  [ ! -d "$work/site" ] || "$DOCKER" run --rm --user 0 -v "$work/site:/site" --entrypoint chown "$IMAGE" -R 0:0 /site || true
  "$DOCKER" network disconnect "$PUB" "$DB" >/dev/null 2>&1 || true
  "$DOCKER" network rm "$PUB" >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT

# What the run changes in the fixture is put back after: the Sample Page, the
# permalinks, the active plugins, the cron jobs, and MC4WP's own rows.
sql() { "$DOCKER" exec -i "$DB" mariadb -N -uwordpress -preference-only wordpress; }
"$DOCKER" exec "$DB" mariadb-dump -uwordpress -preference-only --no-create-info --skip-extended-insert wordpress wp_options \
  --where="option_name IN ('permalink_structure', 'active_plugins', 'cron', 'rewrite_rules')" > "$work/options.sql"
"$DOCKER" exec "$DB" mariadb-dump -uwordpress -preference-only --no-create-info --skip-extended-insert wordpress wp_posts --where="ID = 2" > "$work/page.sql"
restore() {
  { echo "DELETE FROM wp_options WHERE option_name IN ('permalink_structure', 'active_plugins', 'cron', 'rewrite_rules') OR option_name LIKE '%mc4wp%';"
    echo "DELETE FROM wp_posts WHERE ID = 2 OR ID BETWEEN 9001 AND 9009; DELETE FROM wp_postmeta WHERE post_id BETWEEN 9001 AND 9009;"
    cat "$work/options.sql" "$work/page.sql"; } | sql
}
trap 'restore || true; cleanup' EXIT

# An internal network has no route out; 11.200.0.0/24 counts as public to
# HyScribe's outbound check, as Mailchimp's addresses do.
"$DOCKER" network create --internal --subnet 11.200.0.0/24 "$PUB" >/dev/null
"$DOCKER" network connect "$PUB" "$DB"

mkdir "$work/fake"
(cd "$here/.." && CGO_ENABLED=0 go build -o "$work/fake/fakemc" ./reference/fakemc)
key="$(od -An -tx1 -N16 /dev/urandom | tr -d ' \n')-us1"
hosts=(api.mailchimp.com)
for n in $(seq 1 25); do hosts+=("us$n.api.mailchimp.com"); done
aliases=() adds=()
for h in "${hosts[@]}"; do aliases+=(--network-alias "$h"); adds+=(--add-host "$h:$fake_ip"); done
"$DOCKER" run -d --name "$FAKE" --network "$PUB" --ip "$fake_ip" "${aliases[@]}" -v "$work/fake:/fake" \
  --entrypoint /fake/fakemc "$IMAGE" -dir /fake -key "$key" >/dev/null
for _ in $(seq 30); do [ -s "$work/fake/ca.pem" ] && break; sleep 1; done

site="$work/site"
mkdir -p "$site"
cp "$HYSCRIBE_BIN" "$site/hyscribe"
rand() { head -c 48 /dev/urandom | base64 | tr -d '/+=\n'; }
{
  printf 'DB_HOST=%s\nDB_PORT=3306\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n' "$DB"
  printf 'BIND_HOST=0.0.0.0\nPORT=8080\nMODE=primary\nPAGE_CACHE=off\nOBJECT_CACHE=off\nHTTP_OUTBOUND=on\n'
  printf 'WP_HOME=%s\nWP_SITEURL=%s\n' "$HOME_URL" "$HOME_URL"
  for k in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=%s\n' "$k" "$(rand)"
  done
} > "$site/.env"
chmod 600 "$site/.env"
(cd "$site" && ./hyscribe plugin install --unsigned "$hyx")
chmod -R a+rX "$work/fake"
# HyScribe runs as an ordinary user and reads a .env only its owner can.
"$DOCKER" run --rm --user 0 -v "$site:/site" --entrypoint chown "$IMAGE" -R 33:33 /site
"$DOCKER" run -d --name "$SITE" --network "$NETWORK" --user 33:33 -p "127.0.0.1:$PORT:8080" "${adds[@]}" \
  -v "$site:/site" -v "$work/fake:/fake:ro" -w /site -e SSL_CERT_FILE=/fake/ca.pem --entrypoint /site/hyscribe "$IMAGE" >/dev/null
"$DOCKER" network connect "$PUB" "$SITE"
for _ in $(seq 60); do curl -s -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep 1; done
echo "UPDATE wp_options SET option_value = '/%postname%/' WHERE option_name = 'permalink_structure';" | sql

python3 -I "$here/e2e.py" "http://127.0.0.1:$PORT" "$HOME_URL" "$key" "$DOCKER" "$DB" "$FAKE"
