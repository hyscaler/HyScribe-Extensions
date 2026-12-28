#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records MC4WP 4.15.1's PHP goldens. tests/golden/helpers.jsonl is what the
# PHP functions the port reimplements answer, from helpers.php.
# tests/golden/cases.jsonl has one line for
# each case of cases.php, run by case.php in HyScribe's PHP oracle with the
# pinned plugin active through the must-use plugin oracle.php, its requests
# answered by the fake Mailchimp server of fakemc/ in a container of the
# oracle's network under every API host name, so nothing reaches Mailchimp.
# The forms of forms.php are added and deleted after (MC_KEEP_FORMS=1 keeps
# them for e2e.sh). The test key is made for the run and masked in the
# golden. Needs php.sh up over a fresh db.sh up (HYSCRIBE_REF_NETWORK and
# HYSCRIBE_PHP_CONTAINER as given to them), Go, unzip, sha256sum, curl and
# python3; MC4WP_ZIP=<file> reads the pinned archive from there.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
DOCKER="${DOCKER:-docker}"
PHP="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
NETWORK="${HYSCRIBE_REF_NETWORK:-hyscribe-ref}"
FAKE="${MC_FAKE_CONTAINER:-hs-mc-fake}"
IMAGE="${WORDPRESS_IMAGE:-wordpress:7.2-php8.4-apache}"
slug=mailchimp-for-wp
sha=2187a4553dc593a40d7e15bff29a11241f6ee32149e9ec9dc6302585dea355f2
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  [ -n "${MC_KEEP_FORMS:-}" ] || "$DOCKER" exec -w "$WP" "$PHP" php /tmp/mc/forms.php delete || true
  "$DOCKER" exec "$PHP" rm -rf /tmp/mc "$WP/wp-content/plugins/$slug" "$WP/wp-content/mu-plugins/mc-oracle.php" || true
  "$DOCKER" rm -fv "$FAKE" >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT

zip="${MC4WP_ZIP:-$work/$slug.zip}"
[ -n "${MC4WP_ZIP:-}" ] || curl -fsSL --proto =https --tlsv1.2 -o "$zip" "https://downloads.wordpress.org/plugin/$slug.4.15.1.zip"
echo "$sha  $zip" | sha256sum --check --status || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
  echo "$zip: an entry outside $slug/" >&2
  exit 1
fi
mkdir "$work/archive"
unzip -q -d "$work/archive" "$zip"

mkdir "$work/fake"
(cd "$here/.." && CGO_ENABLED=0 go build -o "$work/fake/fakemc" ./reference/fakemc)
key="$(od -An -tx1 -N16 /dev/urandom | tr -d ' \n')-us1"
aliases=(--network-alias api.mailchimp.com)
for n in $(seq 1 25); do aliases+=(--network-alias "us$n.api.mailchimp.com"); done
"$DOCKER" rm -fv "$FAKE" >/dev/null 2>&1 || true
"$DOCKER" run -d --name "$FAKE" --network "$NETWORK" "${aliases[@]}" -v "$work/fake:/fake" \
  --entrypoint /fake/fakemc "$IMAGE" -dir /fake -key "$key" >/dev/null
for _ in $(seq 30); do [ -s "$work/fake/ca.pem" ] && break; sleep 1; done

"$DOCKER" exec "$PHP" mkdir -p /tmp/mc "$WP/wp-content/mu-plugins"
"$DOCKER" cp "$work/archive/$slug" "$PHP:$WP/wp-content/plugins/"
"$DOCKER" cp "$work/fake/ca.pem" "$PHP:/tmp/mc/ca.pem"
for f in cases.php case.php forms.php helpers.php; do "$DOCKER" cp "$here/$f" "$PHP:/tmp/mc/$f"; done
"$DOCKER" cp "$here/oracle.php" "$PHP:$WP/wp-content/mu-plugins/mc-oracle.php"
"$DOCKER" exec -w "$WP" "$PHP" php /tmp/mc/forms.php add

mkdir -p "$here/../tests/golden"
"$DOCKER" exec -w "$WP" "$PHP" php /tmp/mc/helpers.php > "$here/../tests/golden/helpers.jsonl"
out="$here/../tests/golden/cases.jsonl"
: > "$out"
names=$("$DOCKER" exec -e MC_TEST_KEY="$key" "$PHP" php -r 'echo implode("\n", array_keys(require "/tmp/mc/cases.php"));')
for name in $names; do
  # A case whose clock ticked while it ran is run again.
  for try in 1 2 3; do
    line=$("$DOCKER" exec -e MC_TEST_KEY="$key" -w "$WP" "$PHP" php /tmp/mc/case.php "$name")
    python3 -I -c 'import json,sys; r=json.loads(sys.argv[1]); sys.exit(r["now"] != r["end"])' "$line" && break
    [ "$try" != 3 ] || { echo "$name: the clock ticked three times" >&2; exit 1; }
  done
  if grep -qF -- "${key%-us1}" <<<"$line"; then
    echo "$name: the key is in the golden" >&2
    exit 1
  fi
  printf '%s\n' "$line" >> "$out"
done
wc -lc "$out"
