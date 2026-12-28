#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records All in One SEO 5.0.7 as PHP WordPress 7.2 runs it over
# HyScribe's default install fixture: the head of each page of pages.list
# as a visitor gets it, in each state `state.php` makes (tests/golden/head.tsv,
# and attached.tsv for the attached states), what WordPress answers for what
# the head reads (context.tsv) and the plugin's settings as it stores them
# (aioseo_options.json and aioseo_options_dynamic.json). Needs
# HyScribe's php.sh up over a fresh db.sh up (the options and the first post's
# excerpt are put back and the attachment deleted; the plugin's own options
# and table stay: reset the database after) and the pinned archive at
# target/original/ or AIOSEO_ZIP.
# Set HYSCRIBE_PHP_CONTAINER and HYSCRIBE_PHP_PORT for a private oracle.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
port=${HYSCRIBE_PHP_PORT:-8081}
zip=${AIOSEO_ZIP:-$root/target/original/all-in-one-seo-pack.5.0.7.zip}
sha=04e5c4077df466524036bfff2a652674e79375477dcb2b39826d4a5d6316e6be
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
: > "$golden/attached.tsv"
: > "$golden/context.tsv"
for state in default tagline excerpt entities pretty attached attached-default; do
  heads=head.tsv
  case $state in attached*) heads=attached.tsv ;; esac
  docker exec -u www-data "$name" php "$dir/state.php" "$state"
  grep -v '^#' "$here/pages.list" | grep "^$state	" |
    docker exec -i "$name" php "$dir/head.php" "$dir/heads" "127.0.0.1:$port" >> "$golden/$heads"
  docker exec "$name" php "$dir/context.php" "$state" >> "$golden/context.tsv"
done
docker exec -u www-data "$name" php "$dir/state.php" default
for option in aioseo_options aioseo_options_dynamic; do
  docker exec -u www-data "$name" php -r 'require "/var/www/html/wp-load.php"; echo get_option( $argv[1] ), "\n";' "$option" > "$golden/$option.json"
done
wc -l "$golden"/*.tsv
