#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Redirection's activation and database install into
# tests/golden/activate.tsv: reference/activate-golden.php run in HyScribe's
# PHP oracle (reference/default-install/php.sh up over a fresh db.sh up,
# HYSCRIBE_PHP_CONTAINER naming it) with the pinned plugin copied in, and
# removed after. RED_ZIP=<file> reads the archive from there.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
sha=f68a4be447ecba00c64e8a39d7517807ed49cc18e77b7a364c20cb31848235b7
zip="${RED_ZIP:-$root/target/original/redirection.5.10.1.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
work=$(mktemp -d)
plugins=/var/www/html/wp-content/plugins
trap 'docker exec "$name" rm -rf "$plugins/redirection" /tmp/activate-golden.php; rm -rf "$work"' EXIT
unzip -q -d "$work" "$zip"
docker cp "$work/redirection" "$name:$plugins/"
docker exec "$name" chown -R www-data: "$plugins/redirection"
docker exec -i "$name" sh -c 'cat > /tmp/activate-golden.php' < "$here/activate-golden.php"
docker exec -u www-data "$name" php /tmp/activate-golden.php > "$here/../tests/golden/activate.tsv"
echo "activate.tsv: $(wc -l < "$here/../tests/golden/activate.tsv") lines"
