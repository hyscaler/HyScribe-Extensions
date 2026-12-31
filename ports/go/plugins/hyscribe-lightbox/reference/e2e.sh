#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
#
# End to end in a real browser: PHP WordPress with the pinned Firelight
# Lightbox 2.3.27, then a HyScribe release with this port's package, each
# over a fresh fixture database with the page of e2e.sql and the users of
# HyScribe's reference/rest/users.sql, opened in the headless Chromium of
# HyScribe's pinned Playwright image (e2e.py). For each FancyBox version
# the test page's tags and links, and the image, gallery (next and
# previous), video and PDF lightboxes as clicks open them; then the
# settings screen as the administrator and an editor, the block editor's
# panel data, and a save, with the fancybox_* rows it leaves.
#   reference/e2e.sh <HyScribe checkout> <release archive> <package.hyx> [report folder]
# The checkout gives db.sh and php.sh (start nothing yourself: this script
# runs a fresh db.sh up for each side and removes its containers after);
# the archive is a release's hyscribe_<version>_linux_amd64.tar.gz or its
# unpacked folder. The report folder (target/e2e-lightbox by default) gets
# php-*.json, hyscribe-*.json, the stored rows of each side and HyScribe's
# log. Exit 0 when both sides match but for e2e.py's known differences.
# Both servers answer as http://wp.test on the database's network.
# LIGHTBOX_ZIP=<file> reads the pinned archive from there. Takes
# HyScribe's HYSCRIBE_DB_CONTAINER, HYSCRIBE_REF_NETWORK and
# HYSCRIBE_DB_PORT; LBX_E2E_NAME starts its own containers' names.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
cf7=$root/ports/rust/plugins/hyscribe-contact-forms/reference
HYSCRIBE=$(cd "${1:?HyScribe checkout}" && pwd)
abs() { echo "$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"; }
ARCHIVE=$(abs "${2:?release archive}")
PACKAGE=$(abs "${3:?package}")
OUT=${4:-$root/target/e2e-lightbox}
DOCKER="${DOCKER:-docker}"
IMAGE="${HYSCRIBE_SHOTS_IMAGE:-mcr.microsoft.com/playwright/python:v1.49.1-noble@sha256:42e251ec3238672c931be6c3565ff279690ae072c3e22058128d0412494f6866}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
NETWORK="${HYSCRIBE_REF_NETWORK:-hyscribe-ref}"
PORT="${HYSCRIBE_DB_PORT:-33061}"
NAME="${LBX_E2E_NAME:-hs-lbx-e2e}"
PHP_NAME="$NAME-php-$PORT"
HS_NAME="$NAME-hyscribe-$PORT"
SITE=wp.test
URL="http://$SITE"
WP=/var/www/html
VERSIONS="legacy classic fancyBox2"
zip="${LIGHTBOX_ZIP:-$root/target/original/easy-fancybox.2.3.27.zip}"
echo "e7090c0180974aa5c9bd4dbcfa79cd2971b569daf0308f4a28508e8762bd657b  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
export HYSCRIBE_DB_CONTAINER="$DB" HYSCRIBE_REF_NETWORK="$NETWORK" HYSCRIBE_DB_PORT="$PORT"

mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)
work=$(mktemp -d)
cleanup() {
  "$DOCKER" rm -fv "$PHP_NAME" "$HS_NAME" >/dev/null 2>&1 || true
  "$HYSCRIBE/reference/default-install/db.sh" down >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
rm -f "$OUT"/*.json "$OUT"/*.tsv "$OUT"/*.log
# The PDF the test page links to.
printf '%s\n' '%PDF-1.4' '1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj' '2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj' \
  '3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 200 200]>>endobj' 'trailer<</Root 1 0 R>>' '%%EOF' > "$work/sample.pdf"

AS_USER=(--user "$(id -u):$(id -g)")
if "$DOCKER" info --format '{{.SecurityOptions}}' 2>/dev/null | grep -q rootless; then AS_USER=(); fi
browser() {
  "$DOCKER" run --rm --init --ipc=host --network "$NETWORK" ${AS_USER[@]+"${AS_USER[@]}"} -e HOME=/tmp \
    -v "$cf7:/cf7:ro" -v "$here:/lbx:ro" -v "$here/../lbx:/data:ro" -v "$OUT:/out" "$IMAGE" python3 -I /lbx/e2e.py "$@"
}
wait_for() {
  local tries=0
  until "$DOCKER" run --rm --network "$NETWORK" "$IMAGE" python3 -I -c \
    "import urllib.request as u; u.urlopen('$2', timeout=5)" >/dev/null 2>&1; do
    tries=$((tries + 1))
    [ "$tries" -lt 90 ] || { echo "$1 did not answer at $2" >&2; exit 1; }
    sleep 1
  done
}
sql() { "$DOCKER" exec -i "$DB" mariadb -N -uroot -preference-only wordpress; }
fresh() {
  "$HYSCRIBE/reference/default-install/db.sh" up >/dev/null
  sql < "$HYSCRIBE/reference/rest/users.sql"
  sql < "$here/e2e.sql"
}
run() {
  browser activate "/out/$1-activate.json"
  for v in $VERSIONS; do
    echo "INSERT INTO wp_options (option_name, option_value, autoload) VALUES ('fancybox_scriptVersion', '$v', 'auto')
      ON DUPLICATE KEY UPDATE option_value = VALUES(option_value);" | sql
    browser front "$v" "/out/$1-front-$v.json"
    echo "  $v"
  done
  # The settings screen with the default version, Classic Reloaded.
  echo "DELETE FROM wp_options WHERE option_name = 'fancybox_scriptVersion';" | sql
  browser admin "/out/$1-admin.json"
  echo "SELECT option_name, option_value FROM wp_options WHERE option_name LIKE 'fancybox%' ORDER BY option_name;" | sql > "$OUT/$1-options.tsv"
}

echo "PHP WordPress"
fresh
HYSCRIBE_PHP_CONTAINER="$PHP_NAME" HYSCRIBE_PHP_PORT="$((PORT + 1))" HYSCRIBE_PHP_HOME="$URL" HYSCRIBE_PHP_ALIAS="$SITE" \
  HYSCRIBE_PHP_EXTRA="define( 'DISABLE_WP_CRON', true ); define( 'AUTOMATIC_UPDATER_DISABLED', true ); define( 'WP_HTTP_BLOCK_EXTERNAL', true );" \
  "$HYSCRIBE/reference/default-install/php.sh" up >/dev/null
"$DOCKER" cp "$work/easy-fancybox" "$PHP_NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$PHP_NAME" mkdir -p "$WP/wp-content/uploads/2026/12"
"$DOCKER" cp "$work/sample.pdf" "$PHP_NAME:$WP/wp-content/uploads/2026/12/sample.pdf"
"$DOCKER" exec "$PHP_NAME" chown -R www-data:www-data "$WP/wp-content/plugins/easy-fancybox" "$WP/wp-content/uploads"
wait_for PHP "$URL/"
run php
"$DOCKER" rm -fv "$PHP_NAME" >/dev/null

echo "HyScribe"
fresh
home="$work/hyscribe"
mkdir -p "$home/uploads/2026/12"
if [ -d "$ARCHIVE" ]; then cp -r "$ARCHIVE/." "$home/"; else tar xzf "$ARCHIVE" -C "$home" --strip-components=1; fi
cp "$PACKAGE" "$home/package.hyx"
cp "$work/sample.pdf" "$home/uploads/2026/12/sample.pdf"
{
  printf 'DB_HOST=db\nDB_PORT=3306\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n'
  printf 'BIND_HOST=0.0.0.0\nPORT=80\nMODE=primary\nWP_HOME=%s\nWP_SITEURL=%s\n' "$URL" "$URL"
  # Each version is set under the running site.
  printf 'PAGE_CACHE=off\nOBJECT_CACHE=off\n'
  for key in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=e2e-%s\n' "$key" "$key"
  done
} > "$home/.env"
chmod 600 "$home/.env"
# HyScribe refuses root: the container copies the folder, gives it to user
# 1000 and drops to it, installs the package, approves its grants and serves.
"$DOCKER" run -d --name "$HS_NAME" --network "$NETWORK" --network-alias "$SITE" \
  --sysctl net.ipv4.ip_unprivileged_port_start=0 -v "$home:/seed:ro" "$IMAGE" sh -c \
  'cp -r /seed /run/hyscribe && chown -R 1000:1000 /run/hyscribe && cd /run/hyscribe &&
   exec setpriv --reuid=1000 --regid=1000 --clear-groups sh -c "
     ./hyscribe plugin install --unsigned package.hyx &&
     ./hyscribe plugin grants hyscribe-lightbox --approve-all && exec ./hyscribe start"' >/dev/null
wait_for HyScribe "$URL/"
run hyscribe
"$DOCKER" logs "$HS_NAME" > "$OUT/hyscribe.log" 2>&1 || true
"$DOCKER" exec "$HS_NAME" sh -c 'cat /run/hyscribe/logs/*.log 2>/dev/null' >> "$OUT/hyscribe.log" || true
"$DOCKER" rm -fv "$HS_NAME" >/dev/null

status=0
browser options /out/php-options.tsv /out/hyscribe-options.tsv /data/options.json || status=1
browser compare /out || status=1
exit "$status"
