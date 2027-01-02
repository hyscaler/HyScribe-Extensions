#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# reCAPTCHA v3 and Turnstile end to end on a HyScribe release with this
# port's package: the administrator sets both up through the Integration
# page in the headless Chromium of HyScribe's pinned screenshot image
# (browser.py integration), then the form is sent with a passing pair of
# tokens and with a failing one of each service, and an editor is refused
# the page. HyScribe's requests go to verify-server.py, which answers as
# www.google.com and challenges.cloudflare.com on an internal network over
# HTTPS with a test CA made for the run, so nothing reaches the real
# services; the keys are test values. The requests it logged, the `wpcf7`
# option the saves stored and HyScribe's logs (which must not hold a secret
# key) are checked after.
#   reference/integration-browser.sh <HyScribe checkout> <release archive> <package> [report folder]
# The checkout gives db.sh and the users of reference/rest/users.sql (this
# script runs a fresh db.sh up and removes its containers after), the
# archive is a release's hyscribe_<version>_linux_amd64.tar.gz, the package
# this port's .hyx from build.sh. The report folder (target/integration by
# default) gets integration.json, verify.log, option.txt and hyscribe.log.
# Exit 0 when all is as Contact Form 7 does it, 1 otherwise. Takes
# HyScribe's HYSCRIBE_DB_CONTAINER, HYSCRIBE_REF_NETWORK and
# HYSCRIBE_DB_PORT; CF7_BROWSER_NAME starts its own containers' names
# (hs-cf7-integration by default) and HYSCRIBE_SHOTS_IMAGE names the
# browser's image. Needs docker, and network to pull the image once.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
HYSCRIBE=$(cd "${1:?HyScribe checkout}" && pwd)
ARCHIVE=$(cd "$(dirname "${2:?release archive}")" && pwd)/$(basename "$2")
PACKAGE=$(cd "$(dirname "${3:?package}")" && pwd)/$(basename "$3")
OUT=${4:-$root/target/integration}
DOCKER="${DOCKER:-docker}"
IMAGE="${HYSCRIBE_SHOTS_IMAGE:-mcr.microsoft.com/playwright/python:v1.49.1-noble@sha256:42e251ec3238672c931be6c3565ff279690ae072c3e22058128d0412494f6866}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
NETWORK="${HYSCRIBE_REF_NETWORK:-hyscribe-ref}"
PORT="${HYSCRIBE_DB_PORT:-33061}"
NAME="${CF7_BROWSER_NAME:-hs-cf7-integration}"
HS_NAME="$NAME-hyscribe-$PORT"
VERIFY_NAME="$NAME-verify-$PORT"
PUB="$NAME-pub-$PORT"
SITE=wp.test
URL="http://$SITE"
# An internal network has no route out; 11.201.0.0/24 counts as public to
# HyScribe's outbound check, as Google's and Cloudflare's addresses do.
verify_ip=11.201.0.10
export HYSCRIBE_DB_CONTAINER="$DB" HYSCRIBE_REF_NETWORK="$NETWORK" HYSCRIBE_DB_PORT="$PORT"

mkdir -p "$OUT"
OUT=$(cd "$OUT" && pwd)
work=$(mktemp -d)
cleanup() {
  "$DOCKER" rm -fv "$HS_NAME" "$VERIFY_NAME" >/dev/null 2>&1 || true
  "$DOCKER" network rm "$PUB" >/dev/null 2>&1 || true
  "$HYSCRIBE/reference/default-install/db.sh" down >/dev/null 2>&1 || true
  # Files the containers' root wrote.
  "$DOCKER" run --rm -v "$work:/work" "$IMAGE" rm -rf /work/hyscribe /work/verify >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT
rm -f "$OUT"/*.json "$OUT"/*.log "$OUT"/*.txt

AS_USER=(--user "$(id -u):$(id -g)")
if "$DOCKER" info --format '{{.SecurityOptions}}' 2>/dev/null | grep -q rootless; then AS_USER=(); fi

"$HYSCRIBE/reference/default-install/db.sh" up >/dev/null
sql() { "$DOCKER" exec -i "$DB" mariadb -uroot -preference-only -N --raw wordpress "$@"; }
sql < "$here/browser-page.sql"
sql < "$HYSCRIBE/reference/rest/users.sql"

# The run's test CA and the verify server's certificate for both names.
mkdir -p "$work/verify"
"$DOCKER" run --rm ${AS_USER[@]+"${AS_USER[@]}"} -v "$work/verify:/verify" -w /verify "$IMAGE" sh -c '
  openssl req -x509 -newkey rsa:2048 -nodes -days 2 -subj "/CN=CF7 integration test CA" \
    -keyout ca.key -out ca.pem 2>/dev/null &&
  openssl req -newkey rsa:2048 -nodes -subj "/CN=www.google.com" -keyout key.pem -out server.csr 2>/dev/null &&
  printf "subjectAltName=DNS:www.google.com,DNS:challenges.cloudflare.com\n" > san.ext &&
  openssl x509 -req -in server.csr -CA ca.pem -CAkey ca.key -CAcreateserial -days 2 \
    -extfile san.ext -out cert.pem 2>/dev/null && rm ca.key server.csr && chmod a+r *.pem'
cp "$here/verify-server.py" "$work/verify/"
"$DOCKER" network create --internal --subnet 11.201.0.0/24 "$PUB" >/dev/null
"$DOCKER" run -d --name "$VERIFY_NAME" --network "$PUB" --ip "$verify_ip" \
  --network-alias www.google.com --network-alias challenges.cloudflare.com \
  -v "$work/verify:/verify" "$IMAGE" python3 -I /verify/verify-server.py \
  /verify/cert.pem /verify/key.pem /verify/verify.log >/dev/null

home="$work/hyscribe"
mkdir -p "$home"
tar xzf "$ARCHIVE" -C "$home" --strip-components=1
cp "$PACKAGE" "$home/package.hyx"
cp "$here/browser.py" "$home/browser.py"
{
  printf 'DB_HOST=db\nDB_PORT=3306\nDB_NAME=wordpress\nDB_USER=wordpress\nDB_PASSWORD=reference-only\n'
  printf 'BIND_HOST=0.0.0.0\nPORT=80\nMODE=primary\nWP_HOME=%s\nWP_SITEURL=%s\nHTTP_OUTBOUND=on\n' "$URL" "$URL"
  printf 'SMTP_HOST=127.0.0.1\nSMTP_PORT=2525\nSMTP_TLS=none\n'
  for key in AUTH_KEY SECURE_AUTH_KEY LOGGED_IN_KEY NONCE_KEY AUTH_SALT SECURE_AUTH_SALT LOGGED_IN_SALT NONCE_SALT; do
    printf '%s=browser-%s\n' "$key" "$key"
  done
} > "$home/.env"
chmod 600 "$home/.env"
# As browser.sh runs it, trusting the run's CA and resolving both services'
# names to the verify server.
"$DOCKER" run -d --name "$HS_NAME" --network "$NETWORK" --network-alias "$SITE" \
  --add-host "www.google.com:$verify_ip" --add-host "challenges.cloudflare.com:$verify_ip" \
  -e SSL_CERT_FILE=/verify/ca.pem -v "$work/verify:/verify:ro" \
  --sysctl net.ipv4.ip_unprivileged_port_start=0 -v "$home:/seed:ro" "$IMAGE" sh -c \
  'cp -r /seed /run/hyscribe && chown -R 1000:1000 /run/hyscribe && cd /run/hyscribe &&
   exec setpriv --reuid=1000 --regid=1000 --clear-groups sh -c "
     python3 -I browser.py sink 2525 /run/hyscribe/mail.log &
     ./hyscribe plugin install --unsigned package.hyx &&
     ./hyscribe plugin grants hyscribe-contact-forms --approve-all && exec ./hyscribe start"' >/dev/null
"$DOCKER" network connect "$PUB" "$HS_NAME"
tries=0
until "$DOCKER" run --rm --network "$NETWORK" "$IMAGE" python3 -I -c \
  "import urllib.request as u; u.urlopen('$URL/', timeout=5)" >/dev/null 2>&1; do
  tries=$((tries + 1))
  [ "$tries" -lt 60 ] || { echo "HyScribe did not answer at $URL" >&2; exit 1; }
  sleep 1
done

browser() {
  "$DOCKER" run --rm --init --ipc=host --network "$NETWORK" ${AS_USER[@]+"${AS_USER[@]}"} -e HOME=/tmp \
    -v "$here:/cf7:ro" -v "$OUT:/out" "$IMAGE" python3 -I /cf7/browser.py "$@"
}
status=0
browser activate "$URL" /out/activate.json
browser integration "$URL" /out/integration.json || status=1

cp "$work/verify/verify.log" "$OUT/verify.log" 2>/dev/null || : > "$OUT/verify.log"
sql -e "SELECT option_value FROM wp_options WHERE option_name = 'wpcf7'" > "$OUT/option.txt"
"$DOCKER" logs "$HS_NAME" > "$OUT/hyscribe.log" 2>&1 || true
"$DOCKER" exec "$HS_NAME" sh -c 'cat /run/hyscribe/logs/*.log 2>/dev/null' >> "$OUT/hyscribe.log" || true

# Each token reached its service with the stored secret, reCAPTCHA's first
# and Turnstile's only after reCAPTCHA's passed, as a form posts them.
form='application/x-www-form-urlencoded; charset=UTF-8'
expected_verify=$(cat <<JSON
{"host": "www.google.com", "path": "/recaptcha/api/siteverify", "type": "$form", "body": "secret=test-recaptcha-secret-key-0123&response=pass"}
{"host": "challenges.cloudflare.com", "path": "/turnstile/v0/siteverify", "type": "$form", "body": "secret=test-turnstile-secret-key-4567&response=pass"}
{"host": "www.google.com", "path": "/recaptcha/api/siteverify", "type": "$form", "body": "secret=test-recaptcha-secret-key-0123&response=low"}
{"host": "www.google.com", "path": "/recaptcha/api/siteverify", "type": "$form", "body": "secret=test-recaptcha-secret-key-0123&response=pass"}
{"host": "challenges.cloudflare.com", "path": "/turnstile/v0/siteverify", "type": "$form", "body": "secret=test-turnstile-secret-key-4567&response=fail"}
JSON
)
echo "verify requests"
diff <(echo "$expected_verify") "$OUT/verify.log" && echo 'as the form posts them' || status=1
# The keys as WPCF7::update_option() serializes them, each after the keys
# the activation stored.
echo "the wpcf7 option"
for entry in 's:9:"recaptcha";a:1:{s:23:"test-recaptcha-site-key";s:30:"test-recaptcha-secret-key-0123";}' \
  's:9:"turnstile";a:1:{s:23:"test-turnstile-site-key";s:30:"test-turnstile-secret-key-4567";}}'; do
  grep -qF "$entry" "$OUT/option.txt" || { echo "missing: $entry"; status=1; }
done
[ "$status" = 1 ] || echo 'stored as PHP stores it'
echo "secrets in HyScribe's log"
if grep -q -e test-recaptcha-secret-key -e test-turnstile-secret-key "$OUT/hyscribe.log"; then
  echo 'a secret key is logged'; status=1
else
  echo 'none'
fi
exit "$status"
