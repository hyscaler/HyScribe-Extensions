#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Reading Time WP 2.0.18 as PHP WordPress runs it: golden.php's modes
# into tests/golden/ (defaults.tsv, link.tsv, reading_time.tsv, shortcode.tsv,
# settings_page.tsv).
#
# Needs a WordPress install with Reading Time WP 2.0.18 installed.
#   WP_PATH=/path/to/wordpress ./golden.sh
# or:
#   ./golden.sh [/path/to/wordpress]
set -eu
here=$(cd "$(dirname "$0")" && pwd)
port=$(cd "$here/.." && pwd)
golden=$port/tests/golden
wp_path=${1:-${WP_PATH:?set WP_PATH or pass the WordPress path as an argument}}
plugin_dir=$wp_path/wp-content/plugins/reading-time-wp

if [ ! -f "$plugin_dir/rt-reading-time.php" ]; then
  echo "Reading Time WP not found at $plugin_dir" >&2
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

echo "Recording Reading Time WP 2.0.18 goldens..."
record defaults defaults
record link link
record reading_time reading_time
record shortcode shortcode
record settings_page settings_page
echo "Done. Golden files in $golden/"
