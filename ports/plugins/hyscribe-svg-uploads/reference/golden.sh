#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records PHP Safe SVG 2.5.2's sanitizer, as PHP WordPress runs it, over
# every file of tests/corpus and every recipe of tests/corpus/generated.tsv,
# with the dimensions the plugin reads back from each sanitized file, into
# tests/golden/sanitize.tsv. Needs HyScribe's php.sh up (the plugin is
# loaded by the script, not activated: the database is not written) and
# the pinned archive at target/original/safe-svg.2.5.2.zip or SAFE_SVG_ZIP.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
crate=$(cd "$here/.." && pwd)
root=$(cd "$crate/../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
zip=${SAFE_SVG_ZIP:-$root/target/original/safe-svg.2.5.2.zip}
sha=1a8611c7861ad9ee357432876b7caee7a12fc6c3176fb130085a114844f5df40
work=$(mktemp -d)
dir=/tmp/hyscribe-safe-svg
plugins=/var/www/html/wp-content/plugins
cleanup() {
  docker exec "$name" rm -rf "$dir" "$plugins/safe-svg"
  rm -rf "$work"
}
trap cleanup EXIT

echo "$sha  $zip" | sha256sum --check --status
unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir"
docker cp "$work/safe-svg" "$name:$plugins/"
docker cp "$crate/tests/corpus" "$name:$dir/corpus"
docker cp "$here/sanitize-golden.php" "$name:$dir/sanitize-golden.php"
docker exec "$name" php -d memory_limit=4G "$dir/sanitize-golden.php" "$dir/corpus" > "$work/sanitize.tsv"
mv "$work/sanitize.tsv" "$crate/tests/golden/sanitize.tsv"
