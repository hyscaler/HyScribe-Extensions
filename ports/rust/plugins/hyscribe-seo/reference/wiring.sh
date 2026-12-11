#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records the routes the live plugin answers without building a sitemap,
# as PHP WordPress 7.1.3 with Yoast SEO 28.9 answers them over HyScribe's
# default install fixture (tests/golden/wiring.tsv): the core sitemaps'
# redirects, the page number redirects and the stylesheets, with plain
# permalinks and then pretty ones (off in the port, with core's sitemaps
# on, until the host serves what every sitemap needs). Needs HyScribe's php.sh up over a fresh
# db.sh up (the database is left changed: reset it after) and the pinned
# archive at target/original/ or WPSEO_ZIP. Cron is off for the run,
# through a must-use plugin it removes.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
zip=${WPSEO_ZIP:-$root/target/original/wordpress-seo.28.9.zip}
sha=1f1af9d3dff70288b37e6edc04e27cff4979b258f62960c0b91c092614bf2301
golden=$here/../tests/golden/wiring.tsv
work=$(mktemp -d)
dir=/tmp/hyscribe-wpseo-wiring
content=/var/www/html/wp-content
cleanup() {
  docker exec "$name" rm -rf "$dir" "$content/mu-plugins/hyscribe-oracle.php" "$content/plugins/wordpress-seo"
  rm -rf "$work"
}
trap cleanup EXIT

echo "$sha  $zip" | sha256sum --check --status
unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir" "$content/mu-plugins"
for file in wiring.php activate.php; do
  docker cp "$here/$file" "$name:$dir/$file"
done
docker cp "$work/wordpress-seo" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/wordpress-seo"
printf '<?php\ndefine( "DISABLE_WP_CRON", true );\n' |
  docker exec -i "$name" sh -c "cat > $content/mu-plugins/hyscribe-oracle.php"
docker exec -u www-data "$name" php "$dir/activate.php"

: > "$golden"
state() {
  grep -v '^#' "$here/wiring.list" | awk -F '\t' -v s="$1" '$1 == s { print $2 }' |
    docker exec -i "$name" php "$dir/wiring.php" | sed "s/^/$1\t/" >> "$golden"
}
state plain
docker exec -u www-data "$name" php -r 'require "/var/www/html/wp-load.php"; global $wp_rewrite; $wp_rewrite->set_permalink_structure( "/%postname%/" ); flush_rewrite_rules( false );'
state pretty
wc -l "$golden"
