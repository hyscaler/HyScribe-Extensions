#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Disable Comments' PHP goldens into tests/golden/: the answers of
# its filters in each state of reference/states.tsv (filters.tsv), its
# first load's options (activate.tsv) and its uninstall's (uninstall.tsv),
# in HyScribe's PHP oracle with the pinned plugin active through the
# must-use plugin oracle.php. The run adds a post of each type and writes
# options, so start from a fresh db.sh up and reset it after. Needs
# php.sh up, unzip and sha256sum; DC_ZIP=<file> reads the pinned archive
# from there instead of target/original/disable-comments.2.9.2.zip.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=5b5c3697d9f217388f762fede0acf7053e72bec294801656bd6dcf67b7359b9e
zip="${DC_ZIP:-$root/target/original/disable-comments.2.9.2.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/dc-golden.php "$WP/wp-content/plugins/disable-comments" \
    "$WP/wp-content/mu-plugins/dc-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/disable-comments" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/dc-golden-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/dc-golden.php" < "$here/golden.php"
out="$here/../tests/golden"
mkdir -p "$out"
: > "$out/filters.tsv"
while IFS=$'\t' read -r state json; do
  "$DOCKER" exec -w "$WP" -e "DC_STATE=$json" "$NAME" php /tmp/dc-golden.php filters "$state" >> "$out/filters.tsv"
done < "$here/states.tsv"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/dc-golden.php activate > "$out/activate.tsv"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/dc-golden.php uninstall > "$out/uninstall.tsv"
wc -l "$out"/*.tsv
