#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# CF7 to Webhook, PHP and HyScribe side by side: the forms of browser.py's
# FORMS sent to the feedback route, served by PHP WordPress with the
# pinned Contact Form 7 and CF7 to Webhook and then by a HyScribe release
# with the Contact Forms package and this one, each over a fresh fixture
# database, both sending their webhooks to the receiver of browser.py on
# an internal network as hooks.test (11.200.0.0/24 counts as public to
# both, and nothing there reaches out). Then the Webhook tab of a form, its
# save, a second save, a copy and the delete action's checks, and the tab
# in the headless Chromium of HyScribe's pinned screenshot image. Each
# side's answers, webhook requests, mail and stored _ctz_zapier meta are
# compared.
#   reference/browser.sh <HyScribe checkout> <release archive> <contact forms .hyx> <package> [report folder]
# The checkout gives db.sh and php.sh (start nothing yourself; this script
# runs a fresh db.sh up for each side and removes its containers after),
# the archive is a release's hyscribe_<version>_linux_amd64.tar.gz
# (HYSCRIBE_BIN=<binary> serves another build of it), the packages are
# build.sh's of the Contact Forms port and of this one. The report folder
# (target/browser-webhook by default) gets <side>-<check>.json, each side's
# requests, mail and meta and HyScribe's log, and PHP's side is written to
# tests/golden/requests.jsonl for the logic package. Exit 0 when both sides match,
# 1 otherwise. Both servers answer as http://wp.test on the database's
# network. CF7_ZIP=<file> and WH_ZIP=<file> read the pinned archives from
# there instead of target/original/. Takes HyScribe's HYSCRIBE_DB_CONTAINER,
# HYSCRIBE_REF_NETWORK and HYSCRIBE_DB_PORT; WH_BROWSER_NAME starts its own
# containers' names (hs-cf7wh-browser by default) and HYSCRIBE_SHOTS_IMAGE
# names the browser's image (the pinned one by default). Needs docker,
# unzip and sha256sum, and network to pull the images once.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
cf7=$root/ports/rust/plugins/hyscribe-contact-forms/reference
cf7cf=$root/ports/go/plugins/hyscribe-cf7-conditional/reference
HYSCRIBE=$(cd "${1:?HyScribe checkout}" && pwd)
abs() { echo "$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"; }
ARCHIVE=$(abs "${2:?release archive}")
CF7_PACKAGE=$(abs "${3:?contact forms package}")
PACKAGE=$(abs "${4:?package}")
OUT=${5:-$root/target/browser-webhook}
DOCKER="${DOCKER:-docker}"
IMAGE="${HYSCRIBE_SHOTS_IMAGE:-mcr.microsoft.com/playwright/python:v1.49.1-noble@sha256:42e251ec3238672c931be6c3565ff279690ae072c3e22058128d0412494f6866}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
NETWORK="${HYSCRIBE_REF_NETWORK:-hyscribe-ref}"
PORT="${HYSCRIBE_DB_PORT:-33061}"
NAME="${WH_BROWSER_NAME:-hs-cf7wh-browser}"
PHP_NAME="$NAME-php-$PORT"
HS_NAME="$NAME-hyscribe-$PORT"
HOOKS_NAME="$NAME-hooks-$PORT"
HOOKS_NET="$NAME-hooks-net-$PORT"
SITE=wp.test
URL="http://$SITE"
cf7_zip="${CF7_ZIP:-$root/target/original/contact-form-7.6.2.6.zip}"
wh_zip="${WH_ZIP:-$root/target/original/cf7-to-zapier.5.3.1.zip}"
for pair in "888061ac9498860ea6576ef1f82548e2ecbf55bb8dfaa0631f16149605d1247a $cf7_zip" \
  "2148e19012646372378a677f0d99a157971e6dcdb8655cefeb3e47782344928d $wh_zip"; do
  echo "${pair%% *}  ${pair#* }" | sha256sum --check --status \
    || { echo "${pair#* }: SHA-256 differs from the pinned one" >&2; exit 1; }
done
export HYSCRIBE_DB_CONTAINER="$DB" HYSCRIBE_REF_NETWORK="$NETWORK" HYSCRIBE_DB_PORT="$PORT"

mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)
work=$(mktemp -d)
cleanup() {
  "$DOCKER" rm -fv "$PHP_NAME" "$HS_NAME" "$HOOKS_NAME" >/dev/null 2>&1 || true
  "$DOCKER" network rm "$HOOKS_NET" >/dev/null 2>&1 || true
  "$HYSCRIBE/reference/default-install/db.sh" down >/dev/null 2>&1 || true
  # Files the containers' root wrote.
  "$DOCKER" run --rm -v "$work:/work" "$IMAGE" rm -rf /work/hyscribe /work/hooks >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$cf7_zip"
unzip -q -d "$work" "$wh_zip"
rm -f "$OUT"/*.json "$OUT"/*.jsonl "$OUT"/*.log "$OUT"/*.txt

AS_USER=(--user "$(id -u):$(id -g)")
if "$DOCKER" info --format '{{.SecurityOptions}}' 2>/dev/null | grep -q rootless; then AS_USER=(); fi
browser() {
  "$DOCKER" run --rm --init --ipc=host --network "$NETWORK" ${AS_USER[@]+"${AS_USER[@]}"} -e HOME=/tmp \
    -v "$cf7:/cf7:ro" -v "$cf7cf:/cf7cf:ro" -v "$here:/cf7wh:ro" -v "$OUT:/out" "$IMAGE" python3 -I /cf7wh/browser.py "$@"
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
fresh() { "$HYSCRIBE/reference/default-install/db.sh" up >/dev/null; }
# The receiver of one side, its log in the report folder.
receiver() {
  mkdir -p "$work/hooks"
  : > "$work/hooks/requests.jsonl"
  "$DOCKER" run -d --name "$HOOKS_NAME" --network "$HOOKS_NET" --ip 11.200.0.10 --network-alias hooks.test \
    --sysctl net.ipv4.ip_unprivileged_port_start=0 -v "$here:/cf7wh:ro" -v "$cf7:/cf7:ro" -v "$cf7cf:/cf7cf:ro" \
    -v "$work/hooks:/hooks" "$IMAGE" python3 -I /cf7wh/browser.py receiver 80 /hooks/requests.jsonl >/dev/null
}
# The checks on one side, after its activation saved the first form.
checks() {
  local first
  first=$(echo "SELECT ID FROM wp_posts WHERE post_type = 'wpcf7_contact_form' ORDER BY ID LIMIT 1;" | sql)
  [ -n "$first" ] || { echo "$1: no contact form" >&2; exit 1; }
  browser forms "$first" | sql
  browser submit "$URL" "/out/$1-submit.json"
  echo "  submit"
  browser editor "$1" "$URL" "/out/$1-editor.json"
  echo "  editor"
  echo "SELECT meta_value FROM wp_postmeta WHERE post_id = 9102 AND meta_key = '_ctz_zapier';" | sql > "$OUT/$1-meta.txt"
  echo "SELECT meta_value FROM wp_postmeta WHERE meta_key = '_ctz_zapier' AND post_id =
    (SELECT MAX(ID) FROM wp_posts WHERE post_type = 'wpcf7_contact_form');" | sql > "$OUT/$1-copy-meta.txt"
  cp "$work/hooks/requests.jsonl" "$OUT/$1-requests.jsonl"
  "$DOCKER" rm -fv "$HOOKS_NAME" >/dev/null
}

"$DOCKER" network create --internal --subnet 11.200.0.0/24 "$HOOKS_NET" >/dev/null

echo "PHP WordPress"
fresh
receiver
HYSCRIBE_PHP_CONTAINER="$PHP_NAME" HYSCRIBE_PHP_PORT="$((PORT + 1))" HYSCRIBE_PHP_HOME="$URL" HYSCRIBE_PHP_ALIAS="$SITE" \
  HYSCRIBE_PHP_EXTRA="define( 'DISABLE_WP_CRON', true ); define( 'AUTOMATIC_UPDATER_DISABLED', true ); define( 'WP_HTTP_BLOCK_EXTERNAL', true ); define( 'WP_ACCESSIBLE_HOSTS', 'hooks.test' );" \
  "$HYSCRIBE/reference/default-install/php.sh" up >/dev/null
"$DOCKER" network connect "$HOOKS_NET" "$PHP_NAME"
WP=/var/www/html
"$DOCKER" cp "$work/contact-form-7" "$PHP_NAME:$WP/wp-content/plugins/"
"$DOCKER" cp "$work/cf7-to-zapier" "$PHP_NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$PHP_NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$PHP_NAME" sh -c "cat > $WP/wp-content/mu-plugins/cf7cf-browser-mail.php" < "$cf7cf/browser-mail.php"
"$DOCKER" exec -i -w "$WP" "$PHP_NAME" php -r \
  "require 'wp-load.php'; wp_set_current_user( 1 ); var_dump( activate_plugin( 'contact-form-7/wp-contact-form-7.php' ), activate_plugin( 'cf7-to-zapier/cf7-to-zapier.php' ) );" > "$OUT/php-activate.log"
wait_for PHP
checks php
"$DOCKER" exec "$PHP_NAME" sh -c 'cat /tmp/cf7cf-mail.jsonl 2>/dev/null' > "$OUT/php-mail.jsonl" || true
"$DOCKER" rm -fv "$PHP_NAME" >/dev/null

echo "HyScribe"
fresh
receiver
home="$work/hyscribe"
mkdir -p "$home"
tar xzf "$ARCHIVE" -C "$home" --strip-components=1
[ -z "${HYSCRIBE_BIN:-}" ] || cp "$HYSCRIBE_BIN" "$home/hyscribe"
cp "$CF7_PACKAGE" "$home/contact-forms.hyx"
cp "$PACKAGE" "$home/package.hyx"
cp "$cf7cf/browser.py" "$home/browser.py"
{
  printf 'DB_HOST=db\nDB_PORT=3306\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n'
  printf 'BIND_HOST=0.0.0.0\nPORT=80\nMODE=primary\nWP_HOME=%s\nWP_SITEURL=%s\n' "$URL" "$URL"
  printf 'PAGE_CACHE=off\nOBJECT_CACHE=off\nHTTP_OUTBOUND=on\n'
  printf 'SMTP_HOST=127.0.0.1\nSMTP_PORT=2525\nSMTP_TLS=none\n'
  for key in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=browser-%s\n' "$key" "$key"
  done
} > "$home/.env"
chmod 600 "$home/.env"
# HyScribe refuses root: the container copies the folder, gives it to user
# 1000 and drops to it, starts the relay, installs the packages, approves
# the receiver's host for the webhooks and serves.
"$DOCKER" create --name "$HS_NAME" --network "$NETWORK" --network-alias "$SITE" \
  --sysctl net.ipv4.ip_unprivileged_port_start=0 -v "$home:/seed:ro" "$IMAGE" sh -c \
  'cp -r /seed /run/hyscribe && chown -R 1000:1000 /run/hyscribe && cd /run/hyscribe &&
   exec setpriv --reuid=1000 --regid=1000 --clear-groups sh -c "
     python3 -I browser.py sink 2525 /run/hyscribe/mail.jsonl &
     ./hyscribe plugin install --unsigned contact-forms.hyx &&
     ./hyscribe plugin install --unsigned package.hyx &&
     ./hyscribe plugin grants hyscribe-contact-forms --approve-all &&
     ./hyscribe plugin grants hyscribe-cf7-webhook --approve http.hosts:hooks.test --approve-all && exec ./hyscribe start"' >/dev/null
"$DOCKER" network connect "$HOOKS_NET" "$HS_NAME"
"$DOCKER" start "$HS_NAME" >/dev/null
wait_for HyScribe
browser activate "$URL" /out/hyscribe-activate.json
checks hyscribe
"$DOCKER" exec "$HS_NAME" sh -c 'cat /run/hyscribe/mail.jsonl 2>/dev/null' > "$OUT/hyscribe-mail.jsonl" || true
"$DOCKER" logs "$HS_NAME" > "$OUT/hyscribe.log" 2>&1 || true
"$DOCKER" exec "$HS_NAME" sh -c 'cat /run/hyscribe/logs/*.log 2>/dev/null' >> "$OUT/hyscribe.log" || true
"$DOCKER" rm -fv "$HS_NAME" >/dev/null

browser golden /out /out/requests.jsonl
cp "$OUT/requests.jsonl" "$here/../tests/golden/requests.jsonl"
browser compare /out
