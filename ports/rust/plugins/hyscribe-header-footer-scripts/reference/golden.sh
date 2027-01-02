#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Header and Footer Scripts 2.4.2's PHP golden into
# tests/golden/oracle.tsv, in HyScribe's PHP oracle with the pinned plugin
# active through the must-use plugin oracle.php: golden.php runs once for
# each option state of states.php, then uninstall.php once for each value
# of the clean up option. Every database write is rolled back. Needs php.sh
# up, unzip and sha256sum; HFS_ZIP=<file> reads the pinned archive from
# there instead of target/original/header-and-footer-scripts.2.4.2.zip.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=c4f37294e57cfe3053a8513d37206fc39108b89afb8d7ef3f61328e1c551fe40
zip="${HFS_ZIP:-$root/target/original/header-and-footer-scripts.2.4.2.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/hfs-golden.php /tmp/hfs-states.php /tmp/hfs-uninstall.php \
    "$WP/wp-content/plugins/header-and-footer-scripts" "$WP/wp-content/mu-plugins/hfs-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/header-and-footer-scripts" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/hfs-golden-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/hfs-golden.php" < "$here/golden.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/hfs-states.php" < "$here/states.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/hfs-uninstall.php" < "$here/uninstall.php"
out="$here/../tests/golden"
mkdir -p "$out"
: > "$out/oracle.tsv"
for state in empty boxes priorities odd escape array smiley; do
  "$DOCKER" exec -e HFS_STATE="$state" -w "$WP" "$NAME" php /tmp/hfs-golden.php >> "$out/oracle.tsv"
done
for clean in yes Yes spaced no; do
  "$DOCKER" exec -e HFS_UNINSTALL="$clean" -w "$WP" "$NAME" php /tmp/hfs-uninstall.php >> "$out/oracle.tsv"
done
wc -l "$out/oracle.tsv"
