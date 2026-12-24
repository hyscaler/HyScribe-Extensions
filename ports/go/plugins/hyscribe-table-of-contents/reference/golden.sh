#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Easy Table of Contents 2.0.91's PHP goldens, gzipped JSON lines.
# tests/golden/helpers.jsonl.gz is what the PHP functions the port
# reimplements answer, from helpers.php. tests/golden/cases.jsonl.gz has a
# line for each case of cases.php, run by case.php in HyScribe's PHP oracle
# with the pinned plugin active and the must-use plugin oracle.php
# recording; each case's writes are rolled back. With
# HYSCRIBE_PHP_DB=wordpress_ttd given to php.sh, TTD=1 records instead
# tests/golden/ttd.jsonl.gz: a page view of every published post and page of
# the Theme Test Data with a heading. Needs php.sh up (HYSCRIBE_PHP_CONTAINER
# as given to it), unzip, sha256sum, curl and gzip; TOC_ZIP=<file> reads the
# pinned archive from there.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
DOCKER="${DOCKER:-docker}"
PHP="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
slug=easy-table-of-contents
sha=2b2ad035b1069fe20f55d0a9f09642479e449368bd79a3caca60f9d3ec863634
WP=/var/www/html
work=$(mktemp -d)
cleanup() {
  "$DOCKER" exec "$PHP" rm -rf /tmp/toc "$WP/wp-content/plugins/$slug" "$WP/wp-content/mu-plugins/toc-oracle.php" || true
  "$DOCKER" exec -w "$WP" "$PHP" php -r 'require "wp-load.php"; $p = get_option("active_plugins"); update_option("active_plugins", array_values(array_diff($p, ["easy-table-of-contents/easy-table-of-contents.php"])));' >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT

zip="${TOC_ZIP:-$work/$slug.zip}"
[ -n "${TOC_ZIP:-}" ] || curl -fsSL --proto =https --tlsv1.2 -o "$zip" "https://downloads.wordpress.org/plugin/$slug.2.0.91.zip"
echo "$sha  $zip" | sha256sum --check --status || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
  echo "$zip: an entry outside $slug/" >&2
  exit 1
fi
mkdir "$work/archive"
# The file times the scripts' versions are made of, read as UTC.
TZ=UTC unzip -q -d "$work/archive" "$zip"

"$DOCKER" exec "$PHP" mkdir -p /tmp/toc "$WP/wp-content/mu-plugins"
"$DOCKER" cp "$work/archive/$slug" "$PHP:$WP/wp-content/plugins/"
for f in cases.php case.php helpers.php; do "$DOCKER" cp "$here/$f" "$PHP:/tmp/toc/$f"; done
"$DOCKER" cp "$here/oracle.php" "$PHP:$WP/wp-content/mu-plugins/toc-oracle.php"
"$DOCKER" exec -w "$WP" "$PHP" php -r 'require "wp-load.php"; $p = get_option("active_plugins"); $p[] = "easy-table-of-contents/easy-table-of-contents.php"; update_option("active_plugins", array_values(array_unique($p)));'

gold="$here/../tests/golden"
mkdir -p "$gold"
if [ -n "${TTD:-}" ]; then
  out="$work/ttd.jsonl"
  names=$("$DOCKER" exec -w "$WP" "$PHP" php -r 'require "wp-load.php"; global $wpdb; echo implode("\n", $wpdb->get_col("SELECT ID FROM $wpdb->posts WHERE post_status = \"publish\" AND post_type IN (\"post\", \"page\") AND post_content REGEXP \"<h[1-6]\" ORDER BY ID"));' | sed 's/^/ttd:/')
  file=ttd.jsonl.gz
else
  "$DOCKER" exec -w "$WP" "$PHP" php /tmp/toc/helpers.php | gzip -9n > "$gold/helpers.jsonl.gz"
  out="$work/cases.jsonl"
  names=$("$DOCKER" exec "$PHP" php -r 'echo implode("\n", array_keys(require "/tmp/toc/cases.php"));')
  file=cases.jsonl.gz
fi
: > "$out"
for name in $names; do
  "$DOCKER" exec -w "$WP" "$PHP" php /tmp/toc/case.php "$name" >> "$out"
done
gzip -9n < "$out" > "$gold/$file"
wc -l "$out"
ls -l "$gold"
