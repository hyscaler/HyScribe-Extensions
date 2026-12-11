#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Contact Form 7's PHP goldens into tests/golden/: each
# reference/*-golden.php run in HyScribe's PHP oracle with the pinned
# plugin active through the must-use plugin oracle.php, which also keeps
# its mail instead of sending it. Each script rolls back what it writes.
# Needs HyScribe's reference/default-install/php.sh up over a fresh db.sh
# up, unzip and sha256sum; CF7_ZIP=<file> reads the pinned archive from
# there instead of target/original/contact-form-7.6.2.6.zip. Names given
# (`admin` for admin-golden.php) record only those.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=888061ac9498860ea6576ef1f82548e2ecbf55bb8dfaa0631f16149605d1247a
zip="${CF7_ZIP:-$root/target/original/contact-form-7.6.2.6.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
DIR=/tmp/cf7-golden
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf "$DIR" "$WP/wp-content/plugins/contact-form-7" \
    "$WP/wp-content/mu-plugins/cf7-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/contact-form-7" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$DIR" "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/cf7-golden-oracle.php" < "$here/oracle.php"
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
  "$DOCKER" exec -w "$WP" "$NAME" php "$DIR/$(basename "$script")" > "$out"
  echo "$(basename "$out"): $(wc -l < "$out") lines"
done
