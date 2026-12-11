#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Yoast SEO 28.9's XML sitemaps as PHP WordPress 7.1.3 serves them
# over HyScribe's default install fixture: the answers to the requests of
# sitemaps.list (tests/golden/sitemaps.tsv), what the host answers the
# queries they are built from (sitemap-rows.tsv, four states: the default
# install, then with content from sitemaps-content.php, then with two
# entries to a page) and the renderer's URL escaping of sitemaps-urls.list
# (sitemap-urls.tsv), then Yoast's image parser over the contents of
# sitemaps-images.list (sitemap-images.tsv, alone with `images` as the
# argument). With HYSCRIBE_PHP_DB=wordpress_ttd it records the
# `ttd` requests and rows over the Theme Test Data into sitemaps-ttd.tsv and
# sitemap-rows-ttd.tsv instead. The users' times are fixed by
# sitemaps-pin.php. Needs HyScribe's php.sh up over a fresh db.sh up (the
# database is left changed: reset it after) and the pinned archive at
# target/original/ or WPSEO_ZIP; checks the stylesheet the plugin serves is
# assets/main-sitemap.css.
# Cron is off for the run, through a must-use plugin it removes.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
zip=${WPSEO_ZIP:-$root/target/original/wordpress-seo.28.9.zip}
sha=1f1af9d3dff70288b37e6edc04e27cff4979b258f62960c0b91c092614bf2301
golden=$here/../tests/golden
work=$(mktemp -d)
dir=/tmp/hyscribe-wpseo-sitemaps
content=/var/www/html/wp-content
cleanup() {
  docker exec "$name" rm -rf "$dir" "$content/mu-plugins/hyscribe-oracle.php" "$content/plugins/wordpress-seo"
  rm -rf "$work"
}
trap cleanup EXIT

echo "$sha  $zip" | sha256sum --check --status
unzip -q "$zip" -d "$work"
cmp "$work/wordpress-seo/css/main-sitemap.css" "$here/../assets/main-sitemap.css"
docker exec "$name" mkdir -p "$dir" "$content/mu-plugins"
for file in sitemaps-fetch.php sitemaps-pin.php sitemaps-urls.php sitemaps-content.php sitemaps-rows.php sitemaps-archives.php activate.php sitemaps.list sitemaps-urls.list sitemaps-images.php sitemaps-images.list; do
  docker cp "$here/$file" "$name:$dir/$file"
done
docker cp "$work/wordpress-seo" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/wordpress-seo"
mu() {
  printf '<?php\ndefine( "DISABLE_WP_CRON", true );\n%s\n' "${1:-}" |
    docker exec -i "$name" sh -c "cat > $content/mu-plugins/hyscribe-oracle.php"
  # Apache's opcache looks for a changed file every two seconds.
  sleep 3
}
mu
docker exec -u www-data "$name" php "$dir/activate.php"

images() {
  docker exec -i "$name" php "$dir/sitemaps-images.php" < "$here/sitemaps-images.list" > "$golden/sitemap-images.tsv"
}
if [ "${1:-}" = images ]; then
  images
  exit
fi

case ${HYSCRIBE_PHP_DB:-wordpress} in
  wordpress_ttd) suffix=-ttd ;;
  *) suffix= ;;
esac
: > "$golden/sitemap-rows$suffix.tsv"
: > "$golden/sitemaps$suffix.tsv"
state() {
  docker exec -u www-data "$name" php "$dir/sitemaps-pin.php"
  docker exec -i "$name" php "$dir/sitemaps-rows.php" "$1" >> "$golden/sitemap-rows$suffix.tsv" < /dev/null
  grep -v '^#' "$here/sitemaps.list" | awk -F '\t' -v s="$1" '$1 == s { print $2 }' |
    docker exec -i "$name" php "$dir/sitemaps-fetch.php" | sed "s/^/$1\t/" >> "$golden/sitemaps$suffix.tsv"
}

if [ -n "$suffix" ]; then
  state ttd
  wc -l "$golden"/sitemap*-ttd.tsv
  exit
fi
state plain
docker exec -u www-data "$name" php "$dir/sitemaps-content.php"
book='add_action( "init", fn() => register_post_type( "book", array( "public" => true, "has_archive" => true ) ) );'
mu "$book"
state content
mu "$book"' add_filter( "wpseo_sitemap_entries_per_page", fn() => 2 );'
state paged
mu "$book"
docker exec -u www-data "$name" php "$dir/sitemaps-archives.php"
state archives

docker exec -i "$name" php "$dir/sitemaps-urls.php" < "$here/sitemaps-urls.list" > "$golden/sitemap-urls.tsv"
images
wc -l "$golden"/sitemap*.tsv
