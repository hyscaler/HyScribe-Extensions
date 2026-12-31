#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Getwid's settings screen in a real browser, PHP and HyScribe side by side:
# PHP WordPress 7.2 with the pinned Getwid 3.0.4, then a HyScribe release
# with this port's package, over the same database (the default install
# fixture with the editor of HyScribe's reference/rest/users.sql, Getwid
# activated by PHP, a page with a Testimonial block, and the rows Getwid
# writes on a first view). The headless Chromium of HyScribe's pinned
# screenshot image (browser.py run) shows each tab, saves each form as a
# person does, a block turned off among them, then views the page as a
# visitor and the screen as an editor; browser.py compare then sets each
# side's answers and console errors against the other's.
#   reference/browser.sh <HyScribe checkout> <release archive> <package> [report folder]
# The checkout gives db.sh and php.sh (this script runs a fresh db.sh up and
# removes its containers after), the archive is a release's
# hyscribe_<version>_linux_amd64.tar.gz, the package this port's .hyx from
# build.sh. The report folder (target/browser by default) gets php.json,
# hyscribe.json, the getwid options at the start (start-rows.txt) and each
# side stored (php-rows.txt,
# hyscribe-rows.txt), what PHP reads of each side's stored token
# (php-token.txt, hyscribe-token.txt) and HyScribe's log, which must not
# hold the token or a key typed in. Exit 0 when the sides match, apart from
# the rows listed as known differences in the README, 1 otherwise. Takes
# HyScribe's HYSCRIBE_DB_CONTAINER, HYSCRIBE_REF_NETWORK and
# HYSCRIBE_DB_PORT; GETWID_BROWSER_NAME starts its own containers' names
# (hs-getwid-browser by default), HYSCRIBE_SHOTS_IMAGE names the browser's
# image and GETWID_ZIP the pinned archive (target/getwid.zip by default).
# Needs docker, and network to pull the images once.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
HYSCRIBE=$(cd "${1:?HyScribe checkout}" && pwd)
ARCHIVE=$(cd "$(dirname "${2:?release archive}")" && pwd)/$(basename "$2")
PACKAGE=$(cd "$(dirname "${3:?package}")" && pwd)/$(basename "$3")
OUT=${4:-$root/target/browser}
DOCKER="${DOCKER:-docker}"
IMAGE="${HYSCRIBE_SHOTS_IMAGE:-mcr.microsoft.com/playwright/python:v1.49.1-noble@sha256:42e251ec3238672c931be6c3565ff279690ae072c3e22058128d0412494f6866}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
NETWORK="${HYSCRIBE_REF_NETWORK:-hyscribe-ref}"
PORT="${HYSCRIBE_DB_PORT:-33061}"
NAME="${GETWID_BROWSER_NAME:-hs-getwid-browser}"
PHP_NAME="$NAME-php-$PORT"
HS_NAME="$NAME-hyscribe-$PORT"
SITE=wp.test
URL="http://$SITE"
WP=/var/www/html
sha=7198fa4653d50503fdc49cd4c5a923be7a6d7ba7f3ffd9c7bd5d052283b72864
zip="${GETWID_ZIP:-$root/target/getwid.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
export HYSCRIBE_DB_CONTAINER="$DB" HYSCRIBE_REF_NETWORK="$NETWORK" HYSCRIBE_DB_PORT="$PORT"

mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)
work=$(mktemp -d)
cleanup() {
  "$DOCKER" rm -fv "$PHP_NAME" "$HS_NAME" >/dev/null 2>&1 || true
  "$HYSCRIBE/reference/default-install/db.sh" down >/dev/null 2>&1 || true
  # Files the containers' root wrote.
  "$DOCKER" run --rm -v "$work:/work" "$IMAGE" rm -rf /work/hyscribe >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
rm -f "$OUT"/*.json "$OUT"/*.log "$OUT"/*.txt

# Rootless Docker maps the container's root to the caller.
AS_USER=(--user "$(id -u):$(id -g)")
if "$DOCKER" info --format '{{.SecurityOptions}}' 2>/dev/null | grep -q rootless; then AS_USER=(); fi
browser() {
  "$DOCKER" run --rm --init --ipc=host --network "$NETWORK" ${AS_USER[@]+"${AS_USER[@]}"} -e HOME=/tmp \
    -v "$here:/getwid:ro" -v "$OUT:/out" "$IMAGE" python3 -I /getwid/browser.py "$@"
}
wait_for() {
  local tries=0
  until "$DOCKER" run --rm --network "$NETWORK" "$IMAGE" python3 -I -c \
    "import urllib.request as u; u.urlopen('$URL/', timeout=5)" >/dev/null 2>&1; do
    tries=$((tries + 1))
    [ "$tries" -lt 60 ] || { echo "$1 did not answer at $URL" >&2; exit 1; }
    sleep 1
  done
}
sql() { "$DOCKER" exec -i "$DB" mariadb -uroot -preference-only -N --raw wordpress "$@"; }
rows() {
  sql -e "SELECT option_name, option_value, autoload FROM wp_options
    WHERE option_name LIKE 'getwid\\_%' OR option_name LIKE 'getwid/%' ORDER BY option_name"
}
php_up() {
  HYSCRIBE_PHP_CONTAINER="$PHP_NAME" HYSCRIBE_PHP_PORT="$((PORT + 1))" HYSCRIBE_PHP_HOME="$URL" HYSCRIBE_PHP_ALIAS="$1" \
    HYSCRIBE_PHP_EXTRA="define( 'DISABLE_WP_CRON', true ); define( 'AUTOMATIC_UPDATER_DISABLED', true ); define( 'WP_HTTP_BLOCK_EXTERNAL', true );" \
    "$HYSCRIBE/reference/default-install/php.sh" up >/dev/null
  "$DOCKER" cp "$work/getwid" "$PHP_NAME:$WP/wp-content/plugins/"
  "$DOCKER" exec "$PHP_NAME" chown -R www-data:www-data "$WP/wp-content/plugins/getwid"
}
php_cli() { "$DOCKER" exec -i -u www-data -w "$WP" "$PHP_NAME" php "$@"; }
# What PHP's settings screen reads of the stored token.
token() {
  php_cli -r "require 'wp-load.php'; \$t = get_option( 'getwid_instagram_token' );
    echo ( new Getwid\\StringEncryption() )->decrypt( \$t ) === 'test-instagram-token' ? 'reads test-instagram-token' : 'reads another token',
      \$t === 'test-instagram-token' ? ', stored as typed' : ( '' === \$t ? ', stored empty' : ', stored encrypted' ), \"\\n\";"
}

echo "PHP WordPress"
"$HYSCRIBE/reference/default-install/db.sh" up >/dev/null
sql < "$HYSCRIBE/reference/rest/users.sql"
php_up "$SITE"
"$DOCKER" cp "$here/activate.php" "$PHP_NAME:/tmp/activate.php"
php_cli /tmp/activate.php > "$OUT/php-activate.log"
page=$(php_cli -r "require 'wp-load.php'; wp_set_current_user( 1 ); echo wp_insert_post( array( 'post_title' => 'Testimonial', 'post_content' => file_get_contents( 'php://stdin' ), 'post_status' => 'publish', 'post_type' => 'page' ) );" < "$here/pages/testimonial.html")
wait_for PHP
# A visitor's first view, where Getwid adds its options.
"$DOCKER" run --rm --network "$NETWORK" "$IMAGE" python3 -I -c \
  "import urllib.request as u; u.urlopen('$URL/?page_id=$page', timeout=30).read()" >/dev/null
"$DOCKER" exec "$DB" sh -c "mariadb-dump -uroot -preference-only wordpress > /tmp/getwid-start.sql"
rows > "$OUT/start-rows.txt"
browser run "$URL" /wp-admin/options-general.php "/?page_id=$page" /out/php.json
rows > "$OUT/php-rows.txt"
token > "$OUT/php-token.txt"
"$DOCKER" rm -fv "$PHP_NAME" >/dev/null

echo "HyScribe"
"$DOCKER" exec "$DB" sh -c "mariadb -uroot -preference-only wordpress < /tmp/getwid-start.sql"
rows | diff "$OUT/start-rows.txt" - >/dev/null || { echo 'the start rows were not put back' >&2; exit 1; }
home="$work/hyscribe"
mkdir -p "$home"
tar xzf "$ARCHIVE" -C "$home" --strip-components=1
cp "$PACKAGE" "$home/package.hyx"
{
  printf 'DB_HOST=db\nDB_PORT=3306\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n'
  printf 'BIND_HOST=0.0.0.0\nPORT=80\nMODE=primary\nWP_HOME=%s\nWP_SITEURL=%s\n' "$URL" "$URL"
  for key in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=browser-%s\n' "$key" "$key"
  done
} > "$home/.env"
chmod 600 "$home/.env"
# HyScribe refuses root: the container copies the folder, gives it to user
# 1000 and drops to it, installs the package, approves its permissions as
# an administrator does on its Permissions screen and serves. Getwid is
# active already, as PHP activated it.
"$DOCKER" run -d --name "$HS_NAME" --network "$NETWORK" --network-alias "$SITE" \
  --sysctl net.ipv4.ip_unprivileged_port_start=0 -v "$home:/seed:ro" "$IMAGE" sh -c \
  'cp -r /seed /run/hyscribe && chown -R 1000:1000 /run/hyscribe && cd /run/hyscribe &&
   exec setpriv --reuid=1000 --regid=1000 --clear-groups sh -c "
     ./hyscribe plugin install --unsigned package.hyx &&
     ./hyscribe plugin grants hyscribe-block-kit --approve-all && exec ./hyscribe start"' >/dev/null
wait_for HyScribe
browser run "$URL" /hs-admin/options-general "/?page_id=$page" /out/hyscribe.json
rows > "$OUT/hyscribe-rows.txt"
"$DOCKER" logs "$HS_NAME" > "$OUT/hyscribe.log" 2>&1 || true
"$DOCKER" exec "$HS_NAME" sh -c 'cat /run/hyscribe/logs/*.log 2>/dev/null' >> "$OUT/hyscribe.log" || true
"$DOCKER" rm -fv "$HS_NAME" >/dev/null
# PHP over HyScribe's rows, as a site switched back reads them.
php_up "php.$SITE"
token > "$OUT/hyscribe-token.txt"

status=0
echo "the screens, the saves, the page and the editor"
browser compare /out/php.json /out/hyscribe.json || status=1
echo "the stored options"
# Known differences (README): the token PHP stores encrypted with the
# site's salt, which HyScribe never saves, so its row stays as it was at
# the start (checked below), and the autoload of a row
# whose stored value was the default Getwid registers for it, which PHP's
# update_option() adds again as `auto` where HyScribe updates it, keeping
# its `on`.
known() {
  grep -v '^getwid_instagram_token	' "$1" \
    | sed -E 's/^((getwid_google_api_key|getwid_section_content_width)	.*)	(on|auto)$/\1	%autoload%/'
}
if diff <(known "$OUT/php-rows.txt") <(known "$OUT/hyscribe-rows.txt"); then
  echo 'PHP and HyScribe match, apart from the known differences'
else
  status=1
fi
echo "the token, as PHP reads it"
echo "PHP's: $(cat "$OUT/php-token.txt"); HyScribe's: $(cat "$OUT/hyscribe-token.txt")"
grep -q '^reads test-instagram-token, stored encrypted' "$OUT/php-token.txt" || status=1
grep -q '^reads another token, stored empty' "$OUT/hyscribe-token.txt" || status=1
echo "the token row on HyScribe, against the start"
if diff <(grep '^getwid_instagram_token	' "$OUT/start-rows.txt") <(grep '^getwid_instagram_token	' "$OUT/hyscribe-rows.txt"); then
  echo 'unchanged'
else
  status=1
fi
echo "secrets in HyScribe's log"
if grep -q -e test-instagram-token -e test-recaptcha-secret-key -e test-google-maps-key -e test-mailchimp-key "$OUT/hyscribe.log"; then
  echo 'a token or key is logged'; status=1
else
  echo 'none'
fi
exit "$status"
