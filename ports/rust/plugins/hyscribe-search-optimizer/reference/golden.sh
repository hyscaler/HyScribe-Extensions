#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records All in One SEO 5.0.6.1 as PHP WordPress 7.1.5 runs it over
# HyScribe's default install fixture: the head of each page of pages.list
# as a visitor gets it, in each state `state.php` makes (tests/golden/head.tsv),
# and what WordPress answers for what the head reads (context.tsv). Needs
# HyScribe's php.sh up over a fresh db.sh up (the options and the first post's
# excerpt are put back; the plugin's own options and table stay: reset the
# database after) and the pinned archive at target/original/ or AIOSEO_ZIP.
# Set HYSCRIBE_PHP_CONTAINER and HYSCRIBE_PHP_PORT for a private oracle.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
port=${HYSCRIBE_PHP_PORT:-8081}
zip=${AIOSEO_ZIP:-$root/target/original/all-in-one-seo-pack.5.0.6.1.zip}
sha=a13217ceca4f0b1485d6659d6a931ae4bea2bea17666374cf807ca62b3a4778f
golden=$here/../tests/golden
work=$(mktemp -d)
dir=/tmp/hyscribe-aioseo
content=/var/www/html/wp-content
cleanup() {
  docker exec "$name" rm -rf "$dir" "$content/mu-plugins/hyscribe-oracle.php" "$content/plugins/all-in-one-seo-pack"
  rm -rf "$work"
}
trap cleanup EXIT

echo "$sha  $zip" | sha256sum --check --status
unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir/heads" "$content/mu-plugins"
for file in head.php state.php context.php; do
  docker cp "$here/$file" "$name:$dir/$file"
done
docker cp "$work/all-in-one-seo-pack" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/all-in-one-seo-pack"
printf '<?php\ndefine( "DISABLE_WP_CRON", true );\n' |
  docker exec -i "$name" sh -c "cat > $content/mu-plugins/hyscribe-oracle.php"

docker exec -u www-data "$name" php -r 'require "/var/www/html/wp-load.php"; require_once ABSPATH . "wp-admin/includes/plugin.php"; activate_plugin( "all-in-one-seo-pack/all_in_one_seo_pack.php" ); wp_insert_term( "News", "post_tag" );'

: > "$golden/head.tsv"
: > "$golden/context.tsv"
for state in default tagline excerpt entities pretty; do
  docker exec -u www-data "$name" php "$dir/state.php" "$state"
  grep -v '^#' "$here/pages.list" | grep "^$state	" |
    docker exec -i "$name" php "$dir/head.php" "$dir/heads" "127.0.0.1:$port" >> "$golden/head.tsv"
  docker exec "$name" php "$dir/context.php" "$state" >> "$golden/context.tsv"
done
docker exec -u www-data "$name" php "$dir/state.php" default
wc -l "$golden"/*.tsv
