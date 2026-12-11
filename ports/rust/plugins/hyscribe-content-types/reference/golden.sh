#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records the PHP goldens of Custom Post Type UI 1.19.3 into tests/golden/
# and the inputs they read into tests/cases/, in HyScribe's PHP oracle with
# the pinned plugin active through the must-use plugin oracle.php: the
# arguments of its registrations (register.tsv), the answers of the helper
# functions its saves call (strings.tsv), its saves and deletes
# (save.tsv), its import (import.tsv) and the Tools screen (tools.tsv).
# Saves and imports write options, which the scripts delete after each
# case; start from a fresh db.sh up. Needs php.sh up, unzip, python3 and
# sha256sum; CPTUI_ZIP=<file> reads the pinned archive from there instead
# of target/original/custom-post-type-ui.1.19.3.zip. DOCKER_HOST and the
# oracle's container name (HYSCRIBE_PHP_CONTAINER) are the caller's.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=14eec933dbf076367b758efec60fa3bf1aedf44956066bd6ea2defa6a248bd63
zip="${CPTUI_ZIP:-$root/target/original/custom-post-type-ui.1.19.3.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$NAME" rm -rf /tmp/ct-golden "$WP/wp-content/plugins/custom-post-type-ui" \
    "$WP/wp-content/mu-plugins/ct-oracle.php"
  rm -rf "$work"
}
trap cleanup EXIT
unzip -q -d "$work" "$zip"
"$DOCKER" cp "$work/custom-post-type-ui" "$NAME:$WP/wp-content/plugins/"
"$DOCKER" exec "$NAME" mkdir -p "$WP/wp-content/mu-plugins" /tmp/ct-golden
"$DOCKER" cp "$here/oracle.php" "$NAME:$WP/wp-content/mu-plugins/ct-oracle.php"
cases="$here/../tests/cases"
out="$here/../tests/golden"
mkdir -p "$cases" "$out"
python3 -I "$here/cases.py" "$cases"
"$DOCKER" cp "$here/." "$NAME:/tmp/ct-golden/"
"$DOCKER" cp "$cases/." "$NAME:/tmp/ct-golden/cases/"
run() { "$DOCKER" exec -w "$WP" "$NAME" php "/tmp/ct-golden/$1" "${@:2}"; }
run register-golden.php /tmp/ct-golden/cases/register-cases.tsv /tmp/ct-golden/cases/base.json > "$out/register.tsv"
run strings-golden.php /tmp/ct-golden/cases/strings.tsv > "$out/strings.tsv"
run save-golden.php /tmp/ct-golden/cases/save-cases.tsv > "$out/save.tsv"
run import-golden.php /tmp/ct-golden/cases/import-cases.tsv > "$out/import.tsv"
run tools-golden.php /tmp/ct-golden/cases/tools-cases.tsv > "$out/tools.tsv"
run entities.php > "$here/../src/entities.rs"
wc -l "$out"/*.tsv
