#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records WP Sitemap Page 1.9.6 as PHP WordPress runs it: golden.php's modes
# into tests/golden/ (activate.tsv, defaults.tsv, shortcode.tsv, link.tsv).
#
# Needs a WordPress install with WP Sitemap Page 1.9.6 installed.
#   WP_PATH=/path/to/wordpress ./golden.sh
# or:
#   ./golden.sh [/path/to/wordpress]
set -eu
here=$(cd "$(dirname "$0")" && pwd)
port=$(cd "$here/.." && pwd)
golden=$port/tests/golden
wp_path=${1:-${WP_PATH:?set WP_PATH or pass the WordPress path as an argument}}
plugin_dir=$wp_path/wp-content/plugins/wp-sitemap-page

if [ ! -f "$plugin_dir/wp-sitemap-page.php" ]; then
  echo "WP Sitemap Page not found at $plugin_dir" >&2
  exit 1
fi

mkdir -p "$golden"

# Dump database so we can restore after.
db_dump=$(mktemp)
cleanup() { wp --path="$wp_path" db import "$db_dump" > /dev/null 2>&1 || true; rm -f "$db_dump"; }
wp --path="$wp_path" db export - --set-gtid-purged=OFF 2>/dev/null > "$db_dump"
trap cleanup EXIT

record() {
  name=$1
  mode=$2
  wp --path="$wp_path" db import "$db_dump" > /dev/null 2>&1 || true
  php "$here/golden.php" "$wp_path" "$plugin_dir" "$mode" > "$golden/$name.tsv" 2>/dev/null
  echo "  recorded $name.tsv ($(wc -l < "$golden/$name.tsv" | tr -d ' ') rows)"
}

echo "Recording WP Sitemap Page 1.9.6 goldens..."
record activate activate
record defaults defaults
record shortcode shortcode
record link link
echo "Done. Golden files in $golden/"
