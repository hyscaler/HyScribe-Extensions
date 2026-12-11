#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records WPForms Lite's PHP goldens into tests/golden/: each
# reference/*-golden.php run in HyScribe's PHP oracle with the pinned
# plugin active through the must-use plugin oracle.php. Each script rolls
# back what it writes. Needs HyScribe's reference/default-install/php.sh up
# over a fresh db.sh up, unzip and sha256sum; WPFORMS_ZIP=<file> reads the
# pinned archive from there instead of target/original/wpforms-lite.zip.
# Each script answers `count` with its number of cases and runs one case
# given its number. Names given (`form` for form-golden.php) record only those.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=29714a05177d22023be82e4c15a440278c5995305742f0820722f34c6b019e61
zip="${WPFORMS_ZIP:-$root/target/original/wpforms-lite.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
DIR=/tmp/wpforms-golden-scripts
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf "$DIR" /tmp/wpforms-golden "$WP/wp-content/plugins/wpforms-lite" \
    "$WP/wp-content/mu-plugins/wpforms-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/wpforms-lite" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$DIR" "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/wpforms-golden-oracle.php" < "$here/oracle.php"
for script in "$here"/*-golden.php; do
  "$DOCKER" exec -i "$NAME" sh -c "cat > $DIR/$(basename "$script")" < "$script"
done
mkdir -p "$here/../tests/golden"
scripts=("$here"/*-golden.php)
if [ $# -gt 0 ]; then
  scripts=()
  for name in "$@"; do scripts+=("$here/$name-golden.php"); done
fi
for script in "${scripts[@]}"; do
  out="$here/../tests/golden/$(basename "$script" -golden.php).tsv"
  count=$("$DOCKER" exec -w "$WP" "$NAME" php "$DIR/$(basename "$script")" count)
  : > "$out"
  for ((i = 0; i < count; i++)); do
    "$DOCKER" exec -w "$WP" "$NAME" php "$DIR/$(basename "$script")" "$i" >> "$out"
  done
  echo "$(basename "$out"): $(wc -l < "$out") lines"
done
