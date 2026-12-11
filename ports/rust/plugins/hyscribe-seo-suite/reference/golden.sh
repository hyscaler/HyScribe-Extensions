#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Rank Math SEO 1.0.283 as PHP WordPress 7.1.5 runs it over
# HyScribe's default install fixture: the head of each path of the pages-*.list
# files (heads.tsv, with a `state` column: plain, content, pretty) and what
# WordPress answered while rendering each (facts.tsv). Needs php.sh up over a
# fresh db.sh up (the database is left changed: reset it after) and the pinned
# archive at target/original/seo-by-rank-math.1.0.283.zip or RANKMATH_ZIP.
# Cron is off for the run, through a must-use plugin it removes. The
# container's name is HYSCRIBE_PHP_CONTAINER and its port HYSCRIBE_PHP_PORT.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
port=${HYSCRIBE_PHP_PORT:-8081}
zip=${RANKMATH_ZIP:-$root/target/original/seo-by-rank-math.1.0.283.zip}
sha=873f3df9496b1ade5f684b866f9bb8c1eddc900838e4aed983b38d298b116088
golden=${GOLDEN:-$here/../tests/golden}
work=$(mktemp -d)
dir=/tmp/hyscribe-rank-math
content=/var/www/html/wp-content
cleanup() {
  docker exec "$name" rm -rf "$dir" /tmp/hyscribe-facts "$content/mu-plugins/hyscribe-oracle.php" "$content/mu-plugins/hyscribe-facts.php" "$content/plugins/seo-by-rank-math"
  rm -rf "$work"
}
trap cleanup EXIT

echo "$sha  $zip" | sha256sum --check --status
unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir" "$content/mu-plugins"
for file in head.php content.php sitemap-rows.php sitemap-fetch.php sitemaps.list; do
  docker cp "$here/$file" "$name:$dir/$file"
done
docker cp "$here/facts.php" "$name:$content/mu-plugins/hyscribe-facts.php"
docker cp "$work/seo-by-rank-math" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/seo-by-rank-math"
printf '<?php\ndefine( "DISABLE_WP_CRON", true );\n' |
  docker exec -i "$name" sh -c "cat > $content/mu-plugins/hyscribe-oracle.php"
docker exec -u www-data "$name" php -r '
  require "/var/www/html/wp-load.php";
  require_once ABSPATH . "wp-admin/includes/plugin.php";
  activate_plugin( "seo-by-rank-math/rank-math.php" );
  update_option( "rank_math_registration_skip", 1 );'
docker exec "$name" php -r 'require "/var/www/html/wp-load.php"; foreach ( array( "rank-math-options-general", "rank-math-options-titles", "rank-math-options-sitemap" ) as $o ) { echo $o, "\t", json_encode( get_option( $o ) ), "\n"; }' > "$golden/options.tsv"

: > "$golden/heads.tsv"
: > "$golden/facts.tsv"
state() {
  docker exec "$name" rm -f /tmp/hyscribe-facts
  grep -v '^#' "$here/$2" | docker exec -i "$name" php "$dir/head.php" "127.0.0.1:$port" | sed "s/^/$1\t/" >> "$golden/heads.tsv"
  docker exec "$name" cat /tmp/hyscribe-facts | sed "s/^/$1\t/" >> "$golden/facts.tsv"
}
state plain pages-plain.list
docker exec -u www-data -e HYSCRIBE_PHP_PORT="$port" "$name" php "$dir/content.php"
state content pages-content.list
docker exec -u www-data "$name" php -r '
  require "/var/www/html/wp-load.php";
  $wp_rewrite->set_permalink_structure( "/%postname%/" );
  flush_rewrite_rules( false );'
# The first flush leaves out the rules of the taxonomies, which a second makes.
docker exec -u www-data "$name" php -r 'require "/var/www/html/wp-load.php"; flush_rewrite_rules( false );'
state pretty pages-pretty.list

# Sitemaps, over pretty permalinks: the default install's, then the content's.
: > "$golden/sitemaps.tsv"
: > "$golden/sitemap-rows.tsv"
sitemaps() {
  docker exec "$name" php "$dir/sitemap-rows.php" | sed "s/^/$1\t/" >> "$golden/sitemap-rows.tsv"
  grep -v '^#' "$here/sitemaps.list" | docker exec -i "$name" php "$dir/sitemap-fetch.php" "127.0.0.1:$port" | sed "s/^/$1\t/" >> "$golden/sitemaps.tsv"
}
sitemaps content
wc -l "$golden"/heads.tsv "$golden"/facts.tsv
