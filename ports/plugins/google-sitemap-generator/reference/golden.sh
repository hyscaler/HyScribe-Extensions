#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records XML Sitemap Generator for Google 4.1.26 as PHP WordPress serves it
# over HyScribe's default install fixture: the answers to the requests of
# requests.list (tests/golden/sitemaps.tsv) and what the host reads for them
# (tests/golden/rows.tsv). With HYSCRIBE_PHP_DB=wordpress_ttd it records the
# `ttd` state into sitemaps-ttd.tsv and rows-ttd.tsv instead. Then the
# robots.txt answers of robots.sh. Needs HyScribe's php.sh up over a fresh
# db.sh up (the database is left changed: reset it after) and the pinned
# archive at target/orig/sm.zip or SM_ZIP. Cron is off for the run through a
# must-use plugin it removes.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
zip=${SM_ZIP:-$root/target/orig/sm.zip}
sha=e2b86f4a9471b9c4970a885bda5bee94740fab0866de766b1f35c0f4896a3d3a
golden=$here/../tests/golden
work=$(mktemp -d)
dir=/tmp/hyscribe-sm-golden
content=/var/www/html/wp-content
cleanup() {
  docker exec "$name" rm -rf "$dir" "$content/mu-plugins/hyscribe-oracle.php" "$content/plugins/google-sitemap-generator"
  rm -rf "$work"
}
trap cleanup EXIT

echo "$sha  $zip" | sha256sum --check --status
unzip -q "$zip" -d "$work"
cmp "$work/google-sitemap-generator/sitemap.xsl" "$here/../assets/sitemap.xsl"
docker exec "$name" mkdir -p "$dir" "$content/mu-plugins"
for file in fetch.php rows.php options.php content.php activate.php requests.list; do
  docker cp "$here/$file" "$name:$dir/$file"
done
docker cp "$work/google-sitemap-generator" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/google-sitemap-generator"
mu() {
  printf '<?php\ndefine( "DISABLE_WP_CRON", true );\n%s\n' "${1:-}" |
    docker exec -i "$name" sh -c "cat > $content/mu-plugins/hyscribe-oracle.php"
  # Apache's opcache looks for a changed file every two seconds.
  sleep 3
}
mu
docker exec -u www-data "$name" php "$dir/activate.php"

case ${HYSCRIBE_PHP_DB:-wordpress} in
  wordpress_ttd) suffix=-ttd ;;
  *) suffix= ;;
esac
: > "$golden/rows$suffix.tsv"
: > "$golden/sitemaps$suffix.tsv"
opts() { docker exec -u www-data "$name" php "$dir/options.php" "$1"; }
state() {
  # The first request stores the plugin's options when none are set.
  docker exec -i "$name" php "$dir/fetch.php" <<EOT > /dev/null
/?xml_sitemap=params=
EOT
  docker exec -i "$name" php "$dir/rows.php" "$1" ${2:-} >> "$golden/rows$suffix.tsv" < /dev/null
  grep -v '^#' "$here/requests.list" | awk -F '\t' -v s="$1" '$1 == s { sub(/^[^\t]*\t/, ""); print }' |
    docker exec -i "$name" php "$dir/fetch.php" | sed "s/^/$1\t/" >> "$golden/sitemaps$suffix.tsv"
}
ALL='{"sm_in_cats":true,"sm_in_tags":true,"sm_in_auth":true,"sm_in_arch":true,"sm_in_customtypes":["book"]}'

if [ -n "$suffix" ]; then
  opts "$ALL"
  state ttd
  wc -l "$golden"/*-ttd.tsv
  exit
fi
opts ''
state plain
docker exec -u www-data "$name" php "$dir/content.php"
book='add_action( "init", fn() => register_post_type( "book", array( "public" => true, "has_archive" => true ) ) );'
mu "$book"
opts ''
state pretty
opts "$ALL"
state all
first=$(docker exec -i "$name" php -r 'require "/var/www/html/wp-load.php"; echo get_posts( array( "post_type" => "post", "fields" => "ids", "orderby" => "ID", "order" => "ASC" ) )[0];')
opts '{"sm_b_sitemap_name":"mymap","sm_b_prio_provider":"GoogleSitemapGeneratorPrioByAverageProvider","sm_in_lastmod":false,"sm_cf_posts":"daily","sm_pr_pages":0.9,"sm_pr_posts_min":0.5,"sm_b_exclude":['"$first"'],"sm_b_robots":true,"sm_b_html":false,"sm_in_cats":true}'
state custom
mu "$book"' add_filter( "sm_sitemap_entries_per_page", fn() => 2 );'
opts "$ALL"
state paged 2
mu "$book"
sh "$here/robots.sh" "$name" "$dir" "$golden"
wc -l "$golden"/*.tsv
