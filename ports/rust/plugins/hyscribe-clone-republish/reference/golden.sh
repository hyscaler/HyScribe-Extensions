#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records the PHP goldens of Duplicate Post 4.7 into tests/golden/ (version,
# cast, sanitize, upgrade, clone, handler, permissions and republish .tsv,
# see golden.php),
# in HyScribe's PHP oracle with the pinned plugin active through the
# must-use plugin oracle.php. Every case runs inside a savepoint that is
# rolled back, so the database is left as found. Needs php.sh up over a
# fresh db.sh up, unzip and sha256sum; DP_ZIP=<file> reads the pinned
# archive from there instead of target/original/duplicate-post.4.7.zip.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=8353825ecf9a6b6c40d0d386b05b16c7772c6a9b2c1c2fe9129d0ddc39a3a2bc
zip="${DP_ZIP:-$root/target/original/duplicate-post.4.7.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/dp-golden.php "$WP/wp-content/plugins/duplicate-post" \
    "$WP/wp-content/mu-plugins/dp-golden-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/duplicate-post" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/wp-content/mu-plugins/dp-golden-oracle.php" < "$here/oracle.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/dp-golden.php" < "$here/golden.php"
out="$here/../tests/golden"
mkdir -p "$out"
for suite in version cast sanitize upgrade clone handler permissions republish; do
  "$DOCKER" exec -w "$WP" "$NAME" php /tmp/dp-golden.php "$suite" > "$out/$suite.tsv"
done
wc -l "$out"/*.tsv
