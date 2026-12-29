#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Conditional Fields for Contact Form 7's PHP goldens into
# tests/golden/cases.jsonl and editor.jsonl: cases.php and editor.php run
# in HyScribe's PHP oracle with the pinned plugin and Contact Form 7 6.2.6
# active through the must-use plugin oracle.php. Both roll back what they
# save. Needs HyScribe's
# reference/default-install/php.sh up over a fresh db.sh up, unzip and
# sha256sum. CF_ZIP=<file> and CF7_ZIP=<file> read the pinned archives
# from there instead of target/original/.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
cf_sha=fae2b93cfdc77acaa611ad5f8b92817ecffd3b94502e9eb7ca6455f6f19f70c9
cf7_sha=888061ac9498860ea6576ef1f82548e2ecbf55bb8dfaa0631f16149605d1247a
cf="${CF_ZIP:-$root/target/original/cf7-conditional-fields.2.8.10.zip}"
cf7="${CF7_ZIP:-$root/target/original/contact-form-7.6.2.6.zip}"
for pair in "$cf_sha $cf" "$cf7_sha $cf7"; do
  echo "${pair%% *}  ${pair#* }" | sha256sum --check --status \
    || { echo "${pair#* }: SHA-256 differs from the pinned one" >&2; exit 1; }
done
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/cf7cf-golden "$WP/wp-content/plugins/contact-form-7" \
    "$WP/wp-content/plugins/cf7-conditional-fields" "$WP/wp-content/mu-plugins/cf7cf-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$cf7"
unzip -q -d "$work" "$cf"
"$DOCKER" cp "$work/contact-form-7" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" cp "$work/cf7-conditional-fields" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p /tmp/cf7cf-golden "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/cf7cf-golden-oracle.php" < "$here/oracle.php"
mkdir -p "$here/../tests/golden"
for name in cases editor; do
  "$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/cf7cf-golden/$name.php" < "$here/$name.php"
  "$DOCKER" exec -w "$WP" "$NAME" php "/tmp/cf7cf-golden/$name.php" > "$here/../tests/golden/$name.jsonl"
  echo "$name.jsonl: $(wc -l < "$here/../tests/golden/$name.jsonl") lines"
done
