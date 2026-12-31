#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Redirection for Contact Form 7's PHP goldens into
# tests/golden/cases.jsonl and tests/golden/editor.jsonl: cases.php and
# editor.php run in HyScribe's PHP oracle with the pinned plugin and Contact
# Form 7 6.2.6 active through the must-use plugin oracle.php. Both delete
# what they save. Needs HyScribe's
# reference/default-install/php.sh up over a fresh db.sh up, unzip and
# sha256sum. RED_ZIP=<file> and CF7_ZIP=<file> read the pinned archives
# from there instead of target/original/. With `setup` as its argument it
# runs `cases.php setup` instead, which keeps the pages and form it saves.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
red_sha=d4c405861f4e1ed617b78fb4ccd64dc98745d6c658b1e143f555bffa5d561b65
cf7_sha=888061ac9498860ea6576ef1f82548e2ecbf55bb8dfaa0631f16149605d1247a
red="${RED_ZIP:-$root/target/original/wpcf7-redirect.3.2.21.zip}"
cf7="${CF7_ZIP:-$root/target/original/contact-form-7.6.2.6.zip}"
for pair in "$red_sha $red" "$cf7_sha $cf7"; do
  echo "${pair%% *}  ${pair#* }" | sha256sum --check --status \
    || { echo "${pair#* }: SHA-256 differs from the pinned one" >&2; exit 1; }
done
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/cf7r-golden /tmp/cf7r-editor.php "$WP/wp-content/plugins/contact-form-7" \
    "$WP/wp-content/plugins/wpcf7-redirect" "$WP/wp-content/mu-plugins/cf7r-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$cf7"
unzip -q -d "$work" "$red"
"$DOCKER" cp "$work/contact-form-7" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" cp "$work/wpcf7-redirect" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p /tmp/cf7r-golden "$WP/wp-content/mu-plugins"
"$DOCKER" exec "$NAME" chmod 777 /tmp/cf7r-golden
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/cf7r-golden-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/cf7r-golden/cases.php" < "$here/cases.php"
if [ "${1:-}" = setup ]; then
  "$DOCKER" exec -w "$WP" "$NAME" php /tmp/cf7r-golden/cases.php setup
  exit
fi
mkdir -p "$here/../tests/golden"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/cf7r-golden/cases.php > "$here/../tests/golden/cases.jsonl"
echo "cases.jsonl: $(wc -l < "$here/../tests/golden/cases.jsonl") lines"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/cf7r-editor.php" < "$here/editor.php"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/cf7r-editor.php > "$here/../tests/golden/editor.jsonl"
echo "editor.jsonl: $(wc -l < "$here/../tests/golden/editor.jsonl") lines"
