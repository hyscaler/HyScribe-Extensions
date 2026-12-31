#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Table of Contents Plus 202609.1's PHP goldens, gzipped JSON lines.
# tests/golden/cases.jsonl.gz has a line for each case of cases.php, run by
# case.php in HyScribe's PHP oracle with the pinned plugin active and the
# must-use plugin oracle.php recording; tests/golden/helpers.jsonl.gz what
# the PHP functions the port reimplements answer, from helpers.php, and
# tests/golden/settings.jsonl.gz the settings saves of settings.php. Each case's writes are rolled back. Needs
# db.sh up (fresh) and php.sh up from HyScribe's reference/default-install
# (HYSCRIBE_PHP_CONTAINER as given to them), unzip, sha256sum, curl and
# gzip; TOC_ZIP=<file> reads the pinned archive from there.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
DOCKER="${DOCKER:-docker}"
PHP="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
slug=table-of-contents-plus
sha=e4c25acfe833803eae633bd668250791ec325b987cf937e0b1acea668041ad48
WP=/var/www/html
work=$(mktemp -d)
plugin() {
  "$DOCKER" exec -w "$WP" "$PHP" php -r 'require "wp-load.php"; require_once ABSPATH . "wp-admin/includes/plugin.php"; $r = $argv[1]("table-of-contents-plus/toc.php"); if (is_wp_error($r)) { fwrite(STDERR, $r->get_error_message()); exit(1); }' "$1"
}
cleanup() {
  plugin deactivate_plugins >/dev/null 2>&1 || true
  "$DOCKER" exec "$PHP" rm -rf /tmp/toc "$WP/wp-content/plugins/$slug" "$WP/wp-content/mu-plugins/toc-oracle.php" || true
  rm -rf "$work"
}
trap cleanup EXIT

zip="${TOC_ZIP:-$work/$slug.zip}"
[ -n "${TOC_ZIP:-}" ] || curl -fsSL --proto =https --tlsv1.2 -o "$zip" "https://downloads.wordpress.org/plugin/$slug.202609.1.zip"
echo "$sha  $zip" | sha256sum --check --status || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
  echo "$zip: an entry outside $slug/" >&2
  exit 1
fi
mkdir "$work/archive"
unzip -q -d "$work/archive" "$zip"

"$DOCKER" exec "$PHP" mkdir -p /tmp/toc "$WP/wp-content/mu-plugins"
"$DOCKER" cp "$work/archive/$slug" "$PHP:$WP/wp-content/plugins/"
for f in cases.php case.php settings.php helpers.php; do "$DOCKER" cp "$here/$f" "$PHP:/tmp/toc/$f"; done
"$DOCKER" cp "$here/oracle.php" "$PHP:$WP/wp-content/mu-plugins/toc-oracle.php"
plugin activate_plugin
# A first page view runs the plugin's own upgrade steps.
"$DOCKER" exec -w "$WP" "$PHP" php -r 'require "wp-load.php";'

gold="$here/../tests/golden"
mkdir -p "$gold"
"$DOCKER" exec -w "$WP" "$PHP" php /tmp/toc/helpers.php | gzip -9n > "$gold/helpers.jsonl.gz"
"$DOCKER" exec -w "$WP" "$PHP" php /tmp/toc/settings.php | gzip -9n > "$gold/settings.jsonl.gz"
: > "$work/cases.jsonl"
for name in $("$DOCKER" exec "$PHP" php -r 'echo implode("\n", array_keys(require "/tmp/toc/cases.php"));'); do
  "$DOCKER" exec -w "$WP" "$PHP" php /tmp/toc/case.php "$name" >> "$work/cases.jsonl"
done
gzip -9n < "$work/cases.jsonl" > "$gold/cases.jsonl.gz"
wc -l "$work/cases.jsonl"
ls -l "$gold"
