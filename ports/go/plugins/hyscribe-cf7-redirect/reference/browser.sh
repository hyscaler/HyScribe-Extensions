#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Redirection for Contact Form 7 in a real browser, PHP and HyScribe side
# by side, as the Contact Forms port's reference/browser.sh checks Contact
# Form 7 and with its browser and mail relay: the page of the first form,
# served by PHP WordPress with the pinned Contact Form 7 and Redirection
# and then by a HyScribe release with the Contact Forms package and this
# one, each opened in the headless Chromium of HyScribe's pinned
# screenshot image (browser.py). For each scenario of browser.py the
# form's redirect action is stored as Redirection stores it, the fields
# are typed and the form sent, and where the browser went is kept: to a
# page of the site, to an external test site on the same network with
# the fields as a query or posted, in a new tab, after a delay, nowhere
# for an invalid submission, and without JavaScript. Then the form
# editor's Actions panel on each side (browser.py editor): a redirect
# action made and edited through the screen, the form sent, and a
# honeypot added and the form sent with an invalid email; then actions
# stored beforehand edited, one deleted and the form sent with the
# honeypot empty and filled. The actions' rows each part leaves are kept
# as <side>-editor-<part>-rows.tsv.
#   reference/browser.sh <HyScribe checkout> <release archive> <contact forms .hyx> <package> [report folder]
# The checkout gives db.sh and php.sh (start nothing yourself; this script
# runs a fresh db.sh up for each side and removes its containers after),
# the archive is a release's hyscribe_<version>_linux_amd64.tar.gz, the
# packages are build.sh's of the Contact Forms port and of this one. The
# report folder (target/browser-redirect by default) gets
# php-<scenario>.json and hyscribe-<scenario>.json, the activation's steps,
# the mail each side sent and HyScribe's log. Exit 0 when both sides match
# but for browser.py's known differences, 1 otherwise.
# Both servers answer as http://wp.test and the test site as
# http://ext.test on the database's network. CF7_ZIP=<file> and
# RED_ZIP=<file> read the pinned archives from there instead of
# target/original/. Takes HyScribe's HYSCRIBE_DB_CONTAINER,
# HYSCRIBE_REF_NETWORK and HYSCRIBE_DB_PORT; CF7R_BROWSER_NAME starts its
# own containers' names (hs-cf7r-browser by default) and
# HYSCRIBE_SHOTS_IMAGE names the browser's image (the pinned one by
# default). Needs docker, unzip and sha256sum, and network to pull the
# images once.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
cf7=$root/ports/rust/plugins/hyscribe-contact-forms/reference
HYSCRIBE=$(cd "${1:?HyScribe checkout}" && pwd)
abs() { echo "$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"; }
ARCHIVE=$(abs "${2:?release archive}")
CF7_PACKAGE=$(abs "${3:?contact forms package}")
PACKAGE=$(abs "${4:?package}")
OUT=${5:-$root/target/browser-redirect}
DOCKER="${DOCKER:-docker}"
IMAGE="${HYSCRIBE_SHOTS_IMAGE:-mcr.microsoft.com/playwright/python:v1.49.1-noble@sha256:42e251ec3238672c931be6c3565ff279690ae072c3e22058128d0412494f6866}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
NETWORK="${HYSCRIBE_REF_NETWORK:-hyscribe-ref}"
PORT="${HYSCRIBE_DB_PORT:-33061}"
NAME="${CF7R_BROWSER_NAME:-hs-cf7r-browser}"
PHP_NAME="$NAME-php-$PORT"
HS_NAME="$NAME-hyscribe-$PORT"
EXT_NAME="$NAME-ext-$PORT"
SITE=wp.test
URL="http://$SITE"
PAGE='/?page_id=100'
cf7_zip="${CF7_ZIP:-$root/target/original/contact-form-7.6.2.6.zip}"
red_zip="${RED_ZIP:-$root/target/original/wpcf7-redirect.3.2.21.zip}"
for pair in "888061ac9498860ea6576ef1f82548e2ecbf55bb8dfaa0631f16149605d1247a $cf7_zip" \
  "d4c405861f4e1ed617b78fb4ccd64dc98745d6c658b1e143f555bffa5d561b65 $red_zip"; do
  echo "${pair%% *}  ${pair#* }" | sha256sum --check --status \
    || { echo "${pair#* }: SHA-256 differs from the pinned one" >&2; exit 1; }
done
export HYSCRIBE_DB_CONTAINER="$DB" HYSCRIBE_REF_NETWORK="$NETWORK" HYSCRIBE_DB_PORT="$PORT"

mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)
work=$(mktemp -d)
cleanup() {
  "$DOCKER" rm -fv "$PHP_NAME" "$HS_NAME" "$EXT_NAME" >/dev/null 2>&1 || true
  "$HYSCRIBE/reference/default-install/db.sh" down >/dev/null 2>&1 || true
  # Files the containers' root wrote.
  "$DOCKER" run --rm -v "$work:/work" "$IMAGE" rm -rf /work/hyscribe >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$cf7_zip"
unzip -q -d "$work" "$red_zip"
rm -f "$OUT"/*.json "$OUT"/*.log "$OUT"/*.tsv

# Rootless Docker maps the container's root to the caller.
AS_USER=(--user "$(id -u):$(id -g)")
if "$DOCKER" info --format '{{.SecurityOptions}}' 2>/dev/null | grep -q rootless; then AS_USER=(); fi
browser() {
  "$DOCKER" run --rm --init --ipc=host --network "$NETWORK" ${AS_USER[@]+"${AS_USER[@]}"} -e HOME=/tmp \
    -v "$cf7:/cf7:ro" -v "$here:/cf7r:ro" -v "$OUT:/out" "$IMAGE" python3 -I /cf7r/browser.py "$@"
}
wait_for() {
  local tries=0
  until "$DOCKER" run --rm --network "$NETWORK" "$IMAGE" python3 -I -c \
    "import urllib.request as u; u.urlopen('$2', timeout=5)" >/dev/null 2>&1; do
    tries=$((tries + 1))
    [ "$tries" -lt 60 ] || { echo "$1 did not answer at $2" >&2; exit 1; }
    sleep 1
  done
}
sql() { "$DOCKER" exec -i "$DB" mariadb -N -uroot -preference-only wordpress; }
# A fresh fixture with the page of the form and the page to redirect to,
# the same rows on both sides.
fresh() {
  "$HYSCRIBE/reference/default-install/db.sh" up >/dev/null
  sql < "$cf7/browser-page.sql"
  sql < "$here/browser.sql"
}
# Each scenario on one side: its action stored, then the browser's run.
scenarios() {
  local form
  form=$(echo "SELECT ID FROM wp_posts WHERE post_type = 'wpcf7_contact_form' ORDER BY ID LIMIT 1;" | sql)
  [ -n "$form" ] || { echo "$1: no contact form" >&2; exit 1; }
  for scenario in $(browser scenarios); do
    browser actions "$scenario" "$form" | sql
    browser run "$URL" "$PAGE" "$scenario" "$form" "/out/$1-$scenario.json"
    echo "  $scenario"
  done
  for part in made stored; do
    browser clear | sql
    [ "$part" = made ] || browser stored "$form" | sql
    browser editor "$URL" "$2" "$part" "/out/$1-editor-$part.json"
    echo "  editor $part"
    # The rows the editor wrote, without their IDs, the form's, the
    # honeypot's random names and the time of a trash.
    echo "SELECT p.post_title, p.post_name, p.post_status, p.menu_order, m.meta_key,
        IF(m.meta_key IN ('wpcf7_id', 'honeypot_names', '_wp_trash_meta_time'), '%', m.meta_value)
      FROM wp_posts p JOIN wp_postmeta m ON m.post_id = p.ID
      WHERE p.post_type = 'wpcf7r_action' ORDER BY p.ID, m.meta_id;" | sql > "$OUT/$1-editor-$part-rows.tsv"
  done
}

"$DOCKER" rm -fv "$EXT_NAME" >/dev/null 2>&1 || true
fresh
"$DOCKER" run -d --name "$EXT_NAME" --network "$NETWORK" --network-alias ext.test \
  --sysctl net.ipv4.ip_unprivileged_port_start=0 -v "$here:/cf7r:ro" "$IMAGE" \
  python3 -I /cf7r/browser.py site 80 >/dev/null
wait_for "the test site" http://ext.test/

echo "PHP WordPress"
HYSCRIBE_PHP_CONTAINER="$PHP_NAME" HYSCRIBE_PHP_PORT="$((PORT + 1))" HYSCRIBE_PHP_HOME="$URL" HYSCRIBE_PHP_ALIAS="$SITE" \
  HYSCRIBE_PHP_EXTRA="define( 'DISABLE_WP_CRON', true ); define( 'AUTOMATIC_UPDATER_DISABLED', true ); define( 'WP_HTTP_BLOCK_EXTERNAL', true );" \
  "$HYSCRIBE/reference/default-install/php.sh" up >/dev/null
WP=/var/www/html
"$DOCKER" cp "$work/contact-form-7" "$PHP_NAME:$WP/wp-content/plugins/"
"$DOCKER" cp "$work/wpcf7-redirect" "$PHP_NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$PHP_NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$PHP_NAME" sh -c "cat > $WP/wp-content/mu-plugins/cf7-browser-mail.php" < "$cf7/browser-mail.php"
# Activated as the administrator does it from the Plugins screen, which
# saves the first form.
"$DOCKER" exec -i -w "$WP" "$PHP_NAME" php -r \
  "require 'wp-load.php'; wp_set_current_user( 1 ); var_dump( activate_plugin( 'contact-form-7/wp-contact-form-7.php' ), activate_plugin( 'wpcf7-redirect/wpcf7-redirect.php' ) );" > "$OUT/php-activate.log"
wait_for PHP "$URL/"
scenarios php /wp-admin/admin.php
"$DOCKER" exec "$PHP_NAME" sh -c 'cat /tmp/cf7-browser-mail.log 2>/dev/null' > "$OUT/php-mail.log" || true
"$DOCKER" rm -fv "$PHP_NAME" >/dev/null

echo "HyScribe"
fresh
home="$work/hyscribe"
mkdir -p "$home"
tar xzf "$ARCHIVE" -C "$home" --strip-components=1
cp "$CF7_PACKAGE" "$home/contact-forms.hyx"
cp "$PACKAGE" "$home/package.hyx"
cp "$cf7/browser.py" "$home/browser.py"
{
  printf 'DB_HOST=db\nDB_PORT=3306\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n'
  printf 'BIND_HOST=0.0.0.0\nPORT=80\nMODE=primary\nWP_HOME=%s\nWP_SITEURL=%s\n' "$URL" "$URL"
  # Each scenario changes the action's rows under the running site.
  printf 'PAGE_CACHE=off\nOBJECT_CACHE=off\n'
  printf 'SMTP_HOST=127.0.0.1\nSMTP_PORT=2525\nSMTP_TLS=none\n'
  for key in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=browser-%s\n' "$key" "$key"
  done
} > "$home/.env"
chmod 600 "$home/.env"
# HyScribe refuses root: the container copies the folder, gives it to user
# 1000 and drops to it, starts the relay, installs the packages and serves.
"$DOCKER" run -d --name "$HS_NAME" --network "$NETWORK" --network-alias "$SITE" \
  --sysctl net.ipv4.ip_unprivileged_port_start=0 -v "$home:/seed:ro" "$IMAGE" sh -c \
  'cp -r /seed /run/hyscribe && chown -R 1000:1000 /run/hyscribe && cd /run/hyscribe &&
   exec setpriv --reuid=1000 --regid=1000 --clear-groups sh -c "
     python3 -I browser.py sink 2525 /run/hyscribe/mail.log &
     ./hyscribe plugin install --unsigned contact-forms.hyx &&
     ./hyscribe plugin install --unsigned package.hyx &&
     ./hyscribe plugin grants hyscribe-contact-forms --approve-all &&
     ./hyscribe plugin grants hyscribe-cf7-redirect --approve-all && exec ./hyscribe start"' >/dev/null
wait_for HyScribe "$URL/"
browser activate "$URL" /out/hyscribe-activate.json
scenarios hyscribe /hs-admin/admin
"$DOCKER" exec "$HS_NAME" sh -c 'cat /run/hyscribe/mail.log 2>/dev/null' > "$OUT/hyscribe-mail.log" || true
"$DOCKER" logs "$HS_NAME" > "$OUT/hyscribe.log" 2>&1 || true
"$DOCKER" exec "$HS_NAME" sh -c 'cat /run/hyscribe/logs/*.log 2>/dev/null' >> "$OUT/hyscribe.log" || true
"$DOCKER" rm -fv "$HS_NAME" >/dev/null

# The rows each side's editor left; what differs shows in the panels
# browser.py compares, and fails there unless it is known.
for part in made stored; do
  diff "$OUT/php-editor-$part-rows.tsv" "$OUT/hyscribe-editor-$part-rows.tsv" || echo "rows of editor-$part differ"
done
browser compare /out
