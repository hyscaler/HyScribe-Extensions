#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Advanced Editor Tools' PHP goldens into tests/golden/: what its
# filters answer in each state of reference/states.tsv (filters.tsv) and the
# options its migration leaves in each state of reference/migrate.tsv
# (migrate.tsv), in HyScribe's PHP oracle with the pinned plugin active through
# the must-use plugin oracle.php. It writes and removes the plugin's options,
# so start from a fresh db.sh up. Needs php.sh up, unzip and sha256sum;
# TADV_ZIP=<file> reads the pinned archive from there instead of
# target/original/tinymce-advanced.5.10.1.zip.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=3f3447ed2d29e63e4cfbdd70fb4be9cac032d2103365a499e23726b72ec56a5b
zip="${TADV_ZIP:-$root/target/original/tinymce-advanced.5.10.1.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/tadv-golden.php "$WP/wp-content/plugins/tinymce-advanced" \
    "$WP/wp-content/mu-plugins/tadv-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/tinymce-advanced" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/tadv-golden-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/tadv-golden.php" < "$here/golden.php"
out="$here/../tests/golden"
mkdir -p "$out"
: > "$out/filters.tsv"
: > "$out/migrate.tsv"
# A dash stands for a value the state leaves unset.
unset_dash() { [ "$1" = - ] && echo "" || echo "$1"; }
while IFS=$'\t' read -r state user admin hooks; do
  "$DOCKER" exec -w "$WP" -e "TADV_USER=$(unset_dash "$user")" -e "TADV_ADMIN=$(unset_dash "$admin")" \
    -e "TADV_HOOKS=$hooks" "$NAME" php /tmp/tadv-golden.php filters "$state" >> "$out/filters.tsv"
done < "$here/states.tsv"
while IFS=$'\t' read -r state user admin version old; do
  "$DOCKER" exec -w "$WP" -e "TADV_USER=$(unset_dash "$user")" -e "TADV_ADMIN=$(unset_dash "$admin")" \
    -e "TADV_VERSION=$(unset_dash "$version")" -e "TADV_OLD=$old" "$NAME" \
    php /tmp/tadv-golden.php migrate "$state" >> "$out/migrate.tsv"
done < "$here/migrate.tsv"
wc -l "$out"/*.tsv
