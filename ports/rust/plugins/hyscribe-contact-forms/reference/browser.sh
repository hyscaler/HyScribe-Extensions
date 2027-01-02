#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Contact Form 7 in a real browser, PHP and HyScribe side by side: a page
# with the first form, served by PHP WordPress with the pinned plugin and
# then by a HyScribe release with this port's package, each opened in the
# headless Chromium of HyScribe's pinned screenshot image (browser.py),
# which types into the form and submits it, valid and with errors, with
# JavaScript on and off. The tags of the scripts and the stylesheet, the
# requests to the feedback route, the answers, the form's status, the
# messages shown and the console's errors must be the same on both sides.
# Then the form of quiz, count, reflection, output and file fields of
# browser-tags.sql on its own page: its markup, the count and reflections
# as a person types and the quiz answered wrong and right
# (<side>-fields.json, compared), and the same right answer with a file
# chosen (<side>-fields-file.json, kept for the report: HyScribe answers
# a submission that uploads a file 501).
# Then the form editor as the administrator: the admin scripts and styles,
# each tab, each form-tag dialog and the text it inserts, the unsaved
# changes alert and the dry run (php-admin.json, hyscribe-admin.json), and
# the `_form` meta after a save of the form as it is and after a save with
# a text field's tag inserted (<side>-form-save.txt, <side>-form-save-tag.txt).
#   reference/browser.sh <HyScribe checkout> <release archive> <package> [report folder]
# The checkout gives db.sh and php.sh (start nothing yourself; this script
# runs a fresh db.sh up for each side and removes its containers after),
# the archive is a release's hyscribe_<version>_linux_amd64.tar.gz, the
# package this port's .hyx from build.sh. The report folder
# (target/browser by default) gets php.json, hyscribe.json, the
# activation's steps, the mail each side sent and HyScribe's log. Exit 0
# when both sides match, 1 when they differ.
# Both servers answer as http://wp.test on the database's network; PHP keeps
# its mail through a must-use plugin, HyScribe sends it to a relay of
# browser.py in its own container. CF7_ZIP=<file> reads the pinned archive
# from there instead of target/original/contact-form-7.6.2.6.zip. Takes
# HyScribe's HYSCRIBE_DB_CONTAINER, HYSCRIBE_REF_NETWORK and
# HYSCRIBE_DB_PORT; CF7_BROWSER_NAME starts its own containers' names
# (hs-cf7-browser by default) and HYSCRIBE_SHOTS_IMAGE names the browser's
# image (the pinned one by default). Needs docker, unzip and sha256sum, and network
# to pull the images once.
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
NAME="${CF7_BROWSER_NAME:-hs-cf7-browser}"
PHP_NAME="$NAME-php-$PORT"
HS_NAME="$NAME-hyscribe-$PORT"
SITE=wp.test
URL="http://$SITE"
PAGE='/?page_id=100'
TAGS_PAGE='/?page_id=9102'
sha=888061ac9498860ea6576ef1f82548e2ecbf55bb8dfaa0631f16149605d1247a
zip="${CF7_ZIP:-$root/target/original/contact-form-7.6.2.6.zip}"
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
  "$DOCKER" run --rm -v "$work:/work" "$IMAGE" rm -rf /work/hyscribe /work/uploads >/dev/null 2>&1 || true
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
    -v "$here:/cf7:ro" -v "$OUT:/out" "$IMAGE" python3 -I /cf7/browser.py "$@"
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
# The first form's `_form` meta as the database holds it.
stored_form() {
  "$DOCKER" exec -i "$DB" mariadb -uroot -preference-only -N --raw wordpress -e \
    "SELECT m.meta_value FROM wp_postmeta m JOIN wp_posts p ON p.ID = m.post_id
     WHERE p.post_type = 'wpcf7_contact_form' AND m.meta_key = '_form' ORDER BY p.ID LIMIT 1"
}
# The form editor on a side: <side> <admin.php's path>.
editor() {
  browser admin "$URL" "$2" "/out/$1-admin.json" check
  for phase in save save-tag; do
    browser admin "$URL" "$2" "/out/$1-admin-$phase.json" "$phase"
    stored_form > "$OUT/$1-form-$phase.txt"
  done
}
# A fresh fixture with the page of the form, the same rows on both sides.
fresh() {
  "$HYSCRIBE/reference/default-install/db.sh" up >/dev/null
  "$DOCKER" exec -i "$DB" mariadb -uroot -preference-only wordpress < "$here/browser-page.sql"
}

echo "PHP WordPress"
fresh
# A writable uploads folder of the run's own, for the file field's upload.
mkdir -p "$work/uploads"
chmod 777 "$work/uploads"
HYSCRIBE_PHP_UPLOADS="$work/uploads" HYSCRIBE_PHP_CONTAINER="$PHP_NAME" HYSCRIBE_PHP_PORT="$((PORT + 1))" HYSCRIBE_PHP_HOME="$URL" HYSCRIBE_PHP_ALIAS="$SITE" \
  HYSCRIBE_PHP_EXTRA="define( 'DISABLE_WP_CRON', true ); define( 'AUTOMATIC_UPDATER_DISABLED', true ); define( 'WP_HTTP_BLOCK_EXTERNAL', true );" \
  "$HYSCRIBE/reference/default-install/php.sh" up >/dev/null
WP=/var/www/html
"$DOCKER" cp "$work/contact-form-7" "$PHP_NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$PHP_NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$PHP_NAME" sh -c "cat > $WP/wp-content/mu-plugins/cf7-browser-mail.php" < "$here/browser-mail.php"
# Activated as the administrator does it from the Plugins screen, which
# saves the first form.
"$DOCKER" exec -i -w "$WP" "$PHP_NAME" php -r \
  "require 'wp-load.php'; wp_set_current_user( 1 ); var_dump( activate_plugin( 'contact-form-7/wp-contact-form-7.php' ) );" > "$OUT/php-activate.log"
wait_for PHP
"$DOCKER" exec -i "$DB" mariadb -uroot -preference-only wordpress < "$here/browser-tags.sql"
browser check "$URL" "$PAGE" /out/php.json
browser fields "$URL" "$TAGS_PAGE" /out/php-fields.json /out/php-fields-file.json
editor php /wp-admin/admin.php
"$DOCKER" exec "$PHP_NAME" sh -c 'cat /tmp/cf7-browser-mail.log 2>/dev/null' > "$OUT/php-mail.log" || true
"$DOCKER" rm -fv "$PHP_NAME" >/dev/null

echo "HyScribe"
fresh
home="$work/hyscribe"
mkdir -p "$home"
tar xzf "$ARCHIVE" -C "$home" --strip-components=1
cp "$PACKAGE" "$home/package.hyx"
cp "$here/browser.py" "$home/browser.py"
{
  printf 'DB_HOST=db\nDB_PORT=3306\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n'
  printf 'BIND_HOST=0.0.0.0\nPORT=80\nMODE=primary\nWP_HOME=%s\nWP_SITEURL=%s\n' "$URL" "$URL"
  printf 'SMTP_HOST=127.0.0.1\nSMTP_PORT=2525\nSMTP_TLS=none\n'
  for key in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=browser-%s\n' "$key" "$key"
  done
} > "$home/.env"
chmod 600 "$home/.env"
# HyScribe refuses root: the container copies the folder, gives it to user
# 1000 and drops to it, starts the relay, installs the package, approves
# its permissions as an administrator does on its Permissions screen and
# serves.
"$DOCKER" run -d --name "$HS_NAME" --network "$NETWORK" --network-alias "$SITE" \
  --sysctl net.ipv4.ip_unprivileged_port_start=0 -v "$home:/seed:ro" "$IMAGE" sh -c \
  'cp -r /seed /run/hyscribe && chown -R 1000:1000 /run/hyscribe && cd /run/hyscribe &&
   exec setpriv --reuid=1000 --regid=1000 --clear-groups sh -c "
     python3 -I browser.py sink 2525 /run/hyscribe/mail.log &
     ./hyscribe plugin install --unsigned package.hyx &&
     ./hyscribe plugin grants hyscribe-contact-forms --approve-all && exec ./hyscribe start"' >/dev/null
wait_for HyScribe
browser activate "$URL" /out/hyscribe-activate.json
"$DOCKER" exec -i "$DB" mariadb -uroot -preference-only wordpress < "$here/browser-tags.sql"
browser check "$URL" "$PAGE" /out/hyscribe.json
browser fields "$URL" "$TAGS_PAGE" /out/hyscribe-fields.json /out/hyscribe-fields-file.json
editor hyscribe /hs-admin/admin
"$DOCKER" exec "$HS_NAME" sh -c 'cat /run/hyscribe/mail.log 2>/dev/null' > "$OUT/hyscribe-mail.log" || true
"$DOCKER" logs "$HS_NAME" > "$OUT/hyscribe.log" 2>&1 || true
"$DOCKER" exec "$HS_NAME" sh -c 'cat /run/hyscribe/logs/*.log 2>/dev/null' >> "$OUT/hyscribe.log" || true
"$DOCKER" rm -fv "$HS_NAME" >/dev/null

status=0
for result in '' -fields -admin -admin-save -admin-save-tag; do
  echo "compare$result"
  browser compare "/out/php$result.json" "/out/hyscribe$result.json" || status=1
done
for phase in save save-tag; do
  echo "_form after $phase"
  diff "$OUT/php-form-$phase.txt" "$OUT/hyscribe-form-$phase.txt" && echo 'PHP and HyScribe match' || status=1
done
exit "$status"
