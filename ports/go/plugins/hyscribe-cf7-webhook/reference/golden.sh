#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records CF7 to Webhook's PHP goldens into tests/golden/cases.jsonl:
# cases.php runs in HyScribe's PHP oracle with the pinned plugin and Contact
# Form 7 6.2.6 active through the must-use plugin oracle.php, and rolls back
# what it saves. Needs HyScribe's reference/default-install/php.sh up over a
# fresh db.sh up, unzip and sha256sum. WH_ZIP=<file> and CF7_ZIP=<file>
# read the pinned archives from there instead of target/original/.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
wh_sha=2148e19012646372378a677f0d99a157971e6dcdb8655cefeb3e47782344928d
cf7_sha=888061ac9498860ea6576ef1f82548e2ecbf55bb8dfaa0631f16149605d1247a
wh="${WH_ZIP:-$root/target/original/cf7-to-zapier.5.3.1.zip}"
cf7="${CF7_ZIP:-$root/target/original/contact-form-7.6.2.6.zip}"
for pair in "$wh_sha $wh" "$cf7_sha $cf7"; do
  echo "${pair%% *}  ${pair#* }" | sha256sum --check --status \
    || { echo "${pair#* }: SHA-256 differs from the pinned one" >&2; exit 1; }
done
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/cf7wh-golden "$WP/wp-content/plugins/contact-form-7" \
    "$WP/wp-content/plugins/cf7-to-zapier" "$WP/wp-content/mu-plugins/cf7wh-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$cf7"
unzip -q -d "$work" "$wh"
"$DOCKER" cp "$work/contact-form-7" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" cp "$work/cf7-to-zapier" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p /tmp/cf7wh-golden "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/cf7wh-golden-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/cf7wh-golden/cases.php" < "$here/cases.php"
mkdir -p "$here/../tests/golden"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/cf7wh-golden/cases.php > "$here/../tests/golden/cases.jsonl"
echo "cases.jsonl: $(wc -l < "$here/../tests/golden/cases.jsonl") lines"
