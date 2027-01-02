#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Conditional Fields for Contact Form 7, PHP and HyScribe side by side, as
# the Contact Forms port's reference/browser.sh checks Contact Form 7 and
# with its browser: the page of the first form, given a group, a condition
# and a mail with group tags, served by PHP WordPress with the pinned
# Contact Form 7 and Conditional Fields and then by a HyScribe release with
# the Contact Forms package and this one, each over a fresh fixture
# database. The checks of browser.py: `http` (the form's markup and tags,
# submissions to the feedback route with the group hidden, shown and
# empty, shown and filled, a tampered list of hidden fields and a group
# the client claims hidden, the settings page, its save through
# options.php and the notice's dismissal) and `browser` (in the headless
# Chromium of HyScribe's pinned screenshot image: the group shown and
# hidden as the box is ticked, and the form sent three ways) and `editor`
# (the conditions editor, Contact Form 7's Conditional fields tab on both
# sides, the Contact Forms port's editor in HyScribe: its panel, the
# plugin's admin notices, a save by a plain POST and one with a bad nonce,
# then in the browser the rules the original's script builds from the
# text, one changed and saved, the Form tab's tag generator buttons and
# the Conditional group's dialog where it is offered: its markup, legends
# and controls, the mail-tags and tip it shows and the tag it inserts) and
# `copy` (the form copied by the list's Duplicate link, the copy's tab, then its title, conditions and
# the original its stored messages name). Each side's mail is kept and
# compared too, and after `editor` the form's stored wpcf7cf_options meta.
#   reference/browser.sh <HyScribe checkout> <release archive> <contact forms .hyx> <package> [report folder]
# The checkout gives db.sh and php.sh (start nothing yourself; this script
# runs a fresh db.sh up for each side and removes its containers after),
# the archive is a release's hyscribe_<version>_linux_amd64.tar.gz
# (HYSCRIBE_BIN=<binary> serves another build of it), the packages are
# build.sh's of the Contact Forms port and of this one. CF7CF_CHECKS names
# the checks to run ("http browser editor copy" by default). The report folder
# (target/browser-conditional by default) gets <side>-<check>.json, each
# side's mail, form id and stored conditions and HyScribe's log. Exit 0 when both sides match, 1 otherwise.
# Both servers answer as http://wp.test on the database's network.
# CF7_ZIP=<file> and CF_ZIP=<file> read the pinned archives from there
# instead of target/original/. Takes HyScribe's HYSCRIBE_DB_CONTAINER,
# HYSCRIBE_REF_NETWORK and HYSCRIBE_DB_PORT; CF7CF_BROWSER_NAME starts its
# own containers' names (hs-cf7cf-browser by default) and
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
OUT=${5:-$root/target/browser-conditional}
CHECKS=${CF7CF_CHECKS:-http browser editor copy}
DOCKER="${DOCKER:-docker}"
IMAGE="${HYSCRIBE_SHOTS_IMAGE:-mcr.microsoft.com/playwright/python:v1.49.1-noble@sha256:42e251ec3238672c931be6c3565ff279690ae072c3e22058128d0412494f6866}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
NETWORK="${HYSCRIBE_REF_NETWORK:-hyscribe-ref}"
PORT="${HYSCRIBE_DB_PORT:-33061}"
NAME="${CF7CF_BROWSER_NAME:-hs-cf7cf-browser}"
PHP_NAME="$NAME-php-$PORT"
HS_NAME="$NAME-hyscribe-$PORT"
SITE=wp.test
URL="http://$SITE"
PAGE='/?page_id=100'
cf7_zip="${CF7_ZIP:-$root/target/original/contact-form-7.6.2.6.zip}"
cf_zip="${CF_ZIP:-$root/target/original/cf7-conditional-fields.2.8.11.zip}"
for pair in "888061ac9498860ea6576ef1f82548e2ecbf55bb8dfaa0631f16149605d1247a $cf7_zip" \
  "7993a13876b82a5bab50f343c0c4a0ec76dea6e66233e1df3cd8f822deac1123 $cf_zip"; do
  echo "${pair%% *}  ${pair#* }" | sha256sum --check --status \
    || { echo "${pair#* }: SHA-256 differs from the pinned one" >&2; exit 1; }
done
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
unzip -q -d "$work" "$cf7_zip"
unzip -q -d "$work" "$cf_zip"
rm -f "$OUT"/*.json "$OUT"/*.jsonl "$OUT"/*.log "$OUT"/*.txt

# Rootless Docker maps the container's root to the caller.
AS_USER=(--user "$(id -u):$(id -g)")
if "$DOCKER" info --format '{{.SecurityOptions}}' 2>/dev/null | grep -q rootless; then AS_USER=(); fi
browser() {
  "$DOCKER" run --rm --init --ipc=host --network "$NETWORK" ${AS_USER[@]+"${AS_USER[@]}"} -e HOME=/tmp \
    -v "$cf7:/cf7:ro" -v "$here:/cf7cf:ro" -v "$OUT:/out" "$IMAGE" python3 -I /cf7cf/browser.py "$@"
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
sql() { "$DOCKER" exec -i "$DB" mariadb -N -uroot -preference-only wordpress; }
fresh() {
  "$HYSCRIBE/reference/default-install/db.sh" up >/dev/null
  sql < "$cf7/browser-page.sql"
}
# The checks on one side, after its activation saved the first form.
checks() {
  local form
  form=$(echo "SELECT ID FROM wp_posts WHERE post_type = 'wpcf7_contact_form' ORDER BY ID LIMIT 1;" | sql)
  [ -n "$form" ] || { echo "$1: no contact form" >&2; exit 1; }
  echo "$form" > "$OUT/$1-form.txt"
  browser form "$form" | sql
  for check in $CHECKS; do
    case "$check" in
      http) browser http "$1" "$URL" "$form" "/out/$1-http.json" ;;
      browser) browser run "$URL" "$PAGE" "/out/$1-browser.json" ;;
      editor)
        browser editor "$1" "$URL" "$form" "/out/$1-editor.json"
        echo "SELECT meta_value FROM wp_postmeta WHERE post_id = $form AND meta_key = 'wpcf7cf_options';" | sql > "$OUT/$1-meta.txt"
        ;;
      copy)
        browser copy "$1" "$URL" "$form" "/out/$1-copy.json"
        # The copy's title, its conditions and the original its messages name.
        echo "SELECT p.post_title, (SELECT meta_value FROM wp_postmeta WHERE post_id = p.ID AND meta_key = 'wpcf7cf_options'),
          (SELECT meta_value LIKE CONCAT('%s:14:\"wpcf7cf_copied\";i:', $form, ';%') FROM wp_postmeta WHERE post_id = p.ID AND meta_key = '_messages')
          FROM wp_posts p WHERE p.post_type = 'wpcf7_contact_form' AND p.ID > $form ORDER BY p.ID;" | sql > "$OUT/$1-copy-meta.txt"
        ;;
    esac
    echo "  $check"
  done
}

echo "PHP WordPress"
fresh
HYSCRIBE_PHP_CONTAINER="$PHP_NAME" HYSCRIBE_PHP_PORT="$((PORT + 1))" HYSCRIBE_PHP_HOME="$URL" HYSCRIBE_PHP_ALIAS="$SITE" \
  HYSCRIBE_PHP_EXTRA="define( 'DISABLE_WP_CRON', true ); define( 'AUTOMATIC_UPDATER_DISABLED', true ); define( 'WP_HTTP_BLOCK_EXTERNAL', true );" \
  "$HYSCRIBE/reference/default-install/php.sh" up >/dev/null
WP=/var/www/html
"$DOCKER" cp "$work/contact-form-7" "$PHP_NAME:$WP/wp-content/plugins/"
"$DOCKER" cp "$work/cf7-conditional-fields" "$PHP_NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$PHP_NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$PHP_NAME" sh -c "cat > $WP/wp-content/mu-plugins/cf7cf-browser-mail.php" < "$here/browser-mail.php"
# Activated as the administrator does it from the Plugins screen, which
# saves the first form.
"$DOCKER" exec -i -w "$WP" "$PHP_NAME" php -r \
  "require 'wp-load.php'; wp_set_current_user( 1 ); var_dump( activate_plugin( 'contact-form-7/wp-contact-form-7.php' ), activate_plugin( 'cf7-conditional-fields/conditional-fields.php' ) );" > "$OUT/php-activate.log"
wait_for PHP
checks php
"$DOCKER" exec "$PHP_NAME" sh -c 'cat /tmp/cf7cf-mail.jsonl 2>/dev/null' > "$OUT/php-mail.jsonl" || true
"$DOCKER" rm -fv "$PHP_NAME" >/dev/null

echo "HyScribe"
fresh
home="$work/hyscribe"
mkdir -p "$home"
tar xzf "$ARCHIVE" -C "$home" --strip-components=1
[ -z "${HYSCRIBE_BIN:-}" ] || cp "$HYSCRIBE_BIN" "$home/hyscribe"
cp "$CF7_PACKAGE" "$home/contact-forms.hyx"
cp "$PACKAGE" "$home/package.hyx"
cp "$here/browser.py" "$home/browser.py"
{
  printf 'DB_HOST=db\nDB_PORT=3306\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n'
  printf 'BIND_HOST=0.0.0.0\nPORT=80\nMODE=primary\nWP_HOME=%s\nWP_SITEURL=%s\n' "$URL" "$URL"
  # The checks change the form's rows under the running site.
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
     python3 -I browser.py sink 2525 /run/hyscribe/mail.jsonl &
     ./hyscribe plugin install --unsigned contact-forms.hyx &&
     ./hyscribe plugin install --unsigned package.hyx &&
     ./hyscribe plugin grants hyscribe-contact-forms --approve-all &&
     ./hyscribe plugin grants hyscribe-cf7-conditional --approve-all && exec ./hyscribe start"' >/dev/null
wait_for HyScribe
browser activate "$URL" /out/hyscribe-activate.json
checks hyscribe
"$DOCKER" exec "$HS_NAME" sh -c 'cat /run/hyscribe/mail.jsonl 2>/dev/null' > "$OUT/hyscribe-mail.jsonl" || true
"$DOCKER" logs "$HS_NAME" > "$OUT/hyscribe.log" 2>&1 || true
"$DOCKER" exec "$HS_NAME" sh -c 'cat /run/hyscribe/logs/*.log 2>/dev/null' >> "$OUT/hyscribe.log" || true
"$DOCKER" rm -fv "$HS_NAME" >/dev/null

# shellcheck disable=SC2086
browser compare /out $CHECKS
