#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records the pure goldens: each reference/*-golden.php run by PHP 8.4 in
# WordPress 7.1.5's oracle image, over the pinned Redirection, with no
# database (reference/pure.php), into tests/golden/<name>.tsv. Needs docker,
# unzip and sha256sum; RED_ZIP=<file> reads the archive from there instead
# of target/original/redirection.5.10.1.zip. Names on the command line
# record only those goldens.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
sha=f68a4be447ecba00c64e8a39d7517807ed49cc18e77b7a364c20cb31848235b7
zip="${RED_ZIP:-$root/target/original/redirection.5.10.1.zip}"
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
unzip -q -d "$work" "$zip"
names=${*:-$(cd "$here" && ls *-golden.php | sed 's/-golden.php$//')}
for name in $names; do
  docker run --rm --network none -v "$here:/g:ro" -v "$work/redirection:/red:ro" \
    wordpress:7.1.5-php8.4-apache php "/g/$name-golden.php" > "$here/../tests/golden/$name.tsv"
  echo "$name.tsv: $(wc -l < "$here/../tests/golden/$name.tsv") lines"
done
