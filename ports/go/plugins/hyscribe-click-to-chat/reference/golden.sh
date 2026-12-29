#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Click to Chat 4.49's PHP goldens in HyScribe's PHP oracle, with
# the pinned plugin active through the must-use plugin oracle.php:
# tests/golden/cases.jsonl.gz has one line for each case of cases.php, run
# by case.php; tests/golden/helpers.jsonl.gz what the PHP functions the port
# redoes answer, by helpers.php; admin-data.php writes the settings page,
# its fields and the phone field's strings the port embeds (ctc/data/) and
# tests/golden/admin.jsonl.gz. Every case runs in a transaction rolled back
# after it. Needs php.sh up over a fresh db.sh up (HYSCRIBE_PHP_CONTAINER as
# given to them), unzip, sha256sum, gzip and curl; CTC_ZIP=<file> reads the
# pinned archive from there.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
DOCKER="${DOCKER:-docker}"
PHP="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
slug=click-to-chat-for-whatsapp
sha=3d32d94406ced30e8f273ca7a9795807f7cc4a67a86366d9c2029ef90d495ca1
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$PHP" rm -rf /tmp/ctc "$WP/wp-content/plugins/$slug" "$WP/wp-content/mu-plugins/ctc-oracle.php" || true
  rm -rf "$work"
}
trap cleanup EXIT

zip="${CTC_ZIP:-$work/$slug.zip}"
[ -n "${CTC_ZIP:-}" ] || curl -fsSL --proto =https --tlsv1.2 -o "$zip" "https://downloads.wordpress.org/plugin/$slug.4.49.zip"
echo "$sha  $zip" | sha256sum --check --status || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
  echo "$zip: an entry outside $slug/" >&2
  exit 1
fi
mkdir "$work/archive"
unzip -q -d "$work/archive" "$zip"

"$DOCKER" exec "$PHP" mkdir -p /tmp/ctc/data "$WP/wp-content/mu-plugins"
"$DOCKER" cp "$work/archive/$slug" "$PHP:$WP/wp-content/plugins/"
for f in cases.php case.php helpers.php admin-data.php; do "$DOCKER" cp "$here/$f" "$PHP:/tmp/ctc/$f"; done
"$DOCKER" cp "$here/oracle.php" "$PHP:$WP/wp-content/mu-plugins/ctc-oracle.php"

golden="$here/../tests/golden"
mkdir -p "$golden"
"$DOCKER" exec -w "$WP" "$PHP" php /tmp/ctc/admin-data.php /tmp/ctc/data | gzip -n -9 > "$golden/admin.jsonl.gz"
for f in page.html fields.tsv phone.json; do
  "$DOCKER" exec "$PHP" cat "/tmp/ctc/data/$f" > "$here/../ctc/data/$f"
done

"$DOCKER" exec -w "$WP" "$PHP" php /tmp/ctc/helpers.php | gzip -n -9 > "$golden/helpers.jsonl.gz"

names=$("$DOCKER" exec "$PHP" php -r 'echo implode("\n", array_keys(require "/tmp/ctc/cases.php"));')
for name in $names; do
  "$DOCKER" exec -w "$WP" "$PHP" php /tmp/ctc/case.php "$name"
done | gzip -n -9 > "$golden/cases.jsonl.gz"
wc -c "$golden"/*
