#!/usr/bin/env bash
# SPDX-License-Identifier: GPL-3.0-only
#
# Records Firelight Lightbox 2.3.27's PHP goldens in HyScribe's PHP oracle
# with the pinned plugin active and the must-use plugin oracle.php
# answering each case's options (nothing is written but the plugin's
# activation): lbx/options.json (export.php), and, as gzipped JSON lines,
# tests/golden/front.jsonl.gz (a line for each case of cases.php,
# front.php), admin.jsonl.gz (admin.php's states) and sanitize.jsonl.gz
# (sanitize.php). Needs db.sh up (fresh) and php.sh up from HyScribe's
# reference/default-install (HYSCRIBE_PHP_CONTAINER as given to them),
# unzip, sha256sum, curl and gzip; LIGHTBOX_ZIP=<file> reads the pinned
# archive from there.
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
DOCKER="${DOCKER:-docker}"
PHP="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
slug=easy-fancybox
sha=e7090c0180974aa5c9bd4dbcfa79cd2971b569daf0308f4a28508e8762bd657b
WP=/var/www/html
work=$(mktemp -d)
plugin() {
  "$DOCKER" exec -w "$WP" "$PHP" php -r 'require "wp-load.php"; require_once ABSPATH . "wp-admin/includes/plugin.php"; $r = $argv[1]("easy-fancybox/easy-fancybox.php"); if (is_wp_error($r)) { fwrite(STDERR, $r->get_error_message()); exit(1); }' "$1"
}
cleanup() {
  plugin deactivate_plugins >/dev/null 2>&1 || true
  "$DOCKER" exec "$PHP" rm -rf /tmp/lbx "$WP/wp-content/plugins/$slug" "$WP/wp-content/mu-plugins/lbx-oracle.php" || true
  rm -rf "$work"
}
trap cleanup EXIT

zip="${LIGHTBOX_ZIP:-$work/$slug.zip}"
[ -n "${LIGHTBOX_ZIP:-}" ] || curl -fsSL --proto =https --tlsv1.2 -o "$zip" "https://downloads.wordpress.org/plugin/$slug.2.3.27.zip"
echo "$sha  $zip" | sha256sum --check --status || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
  echo "$zip: an entry outside $slug/" >&2
  exit 1
fi
mkdir "$work/archive"
unzip -q -d "$work/archive" "$zip"

"$DOCKER" exec "$PHP" mkdir -p /tmp/lbx "$WP/wp-content/mu-plugins"
"$DOCKER" cp "$work/archive/$slug" "$PHP:$WP/wp-content/plugins/"
for f in export.php cases.php front.php admin.php sanitize.php; do "$DOCKER" cp "$here/$f" "$PHP:/tmp/lbx/$f"; done
"$DOCKER" cp "$here/oracle.php" "$PHP:$WP/wp-content/mu-plugins/lbx-oracle.php"
plugin activate_plugin

gold="$here/../tests/golden"
mkdir -p "$gold"
"$DOCKER" exec -w "$WP" "$PHP" php /tmp/lbx/export.php > "$here/../lbx/options.json"
: > "$work/front.jsonl"
for name in $("$DOCKER" exec "$PHP" php -r 'echo implode("\n", array_keys(require "/tmp/lbx/cases.php"));'); do
  "$DOCKER" exec -w "$WP" "$PHP" php /tmp/lbx/front.php "$name" >> "$work/front.jsonl"
done
gzip -9n < "$work/front.jsonl" > "$gold/front.jsonl.gz"
: > "$work/admin.jsonl"
for state in default stored legacy unknown; do
  "$DOCKER" exec -w "$WP" "$PHP" php /tmp/lbx/admin.php "$state" >> "$work/admin.jsonl"
done
gzip -9n < "$work/admin.jsonl" > "$gold/admin.jsonl.gz"
"$DOCKER" exec -w "$WP" "$PHP" php /tmp/lbx/sanitize.php | gzip -9n > "$gold/sanitize.jsonl.gz"
wc -l "$work/front.jsonl" "$work/admin.jsonl"
ls -l "$gold"
