#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Classic Editor's PHP goldens into tests/golden/: the answer of its
# `use_block_editor_for_post_type` filter in each state of reference/states.tsv
# (filters.tsv), the options its activation stores (activate.tsv) and the
# ones left after its uninstall (uninstall.tsv), in HyScribe's PHP oracle with
# the pinned plugin active through the must-use plugin oracle.php. It writes
# and removes the plugin's options and `uninstall_plugins`, so start from a
# fresh db.sh up. Needs php.sh up, unzip and sha256sum; CE_ZIP=<file> reads
# the pinned archive from there instead of target/original/classic-editor.1.7.0.zip.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=7cc7799b0b7d820fbb7528dbff8027c736e52513992416cb37279f44d3d9dd77
zip="${CE_ZIP:-$root/target/original/classic-editor.1.7.0.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/ce-golden.php "$WP/wp-content/plugins/classic-editor" \
    "$WP/wp-content/mu-plugins/ce-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/classic-editor" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/ce-golden-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/ce-golden.php" < "$here/golden.php"
out="$here/../tests/golden"
mkdir -p "$out"
: > "$out/filters.tsv"
# A dash stands for an option the state leaves unset.
while IFS=$'\t' read -r state editor allow; do
  [ "$editor" = - ] && editor=
  [ "$allow" = - ] && allow=
  "$DOCKER" exec -w "$WP" -e "CE_EDITOR=$editor" -e "CE_ALLOW=$allow" "$NAME" \
    php /tmp/ce-golden.php filters "$state" >> "$out/filters.tsv"
done < "$here/states.tsv"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/ce-golden.php activate > "$out/activate.tsv"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/ce-golden.php uninstall > "$out/uninstall.tsv"
wc -l "$out"/*.tsv
