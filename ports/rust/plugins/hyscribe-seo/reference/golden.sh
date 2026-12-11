#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Yoast SEO 28.9 as PHP WordPress 7.1.3 runs it over HyScribe's
# default install fixture: the rows its activation writes
# (tests/golden/activation.tsv), those its first page view writes
# (first-load.tsv), the head of each page of pages.list as a visitor
# gets it, with a tag added after that view (head.tsv) and what WordPress answers for what it reads
# (context.tsv), then its activation hook run again over settings it
# resets (reactivation.tsv). With its indexables not saved, the heads are
# checked to be the same. Needs HyScribe's php.sh up over a fresh db.sh up (the
# database is left changed: reset it after) and the pinned archive at
# target/original/wordpress-seo.28.9.zip or WPSEO_ZIP. Cron is off for the
# run, through a must-use plugin it removes.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
zip=${WPSEO_ZIP:-$root/target/original/wordpress-seo.28.9.zip}
sha=1f1af9d3dff70288b37e6edc04e27cff4979b258f62960c0b91c092614bf2301
golden=$here/../tests/golden
work=$(mktemp -d)
dir=/tmp/hyscribe-wpseo
content=/var/www/html/wp-content
cleanup() {
  docker exec "$name" rm -rf "$dir" "$content/mu-plugins/hyscribe-oracle.php" "$content/plugins/wordpress-seo"
  rm -rf "$work"
}
trap cleanup EXIT

echo "$sha  $zip" | sha256sum --check --status
unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir" "$content/mu-plugins"
for file in snapshot.php activate.php head.php context.php reactivate.php; do
  docker cp "$here/$file" "$name:$dir/$file"
done
docker cp "$work/wordpress-seo" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/wordpress-seo"
mu() {
  printf '<?php\ndefine( "DISABLE_WP_CRON", true );\n%s\n' "${1:-}" |
    docker exec -i "$name" sh -c "cat > $content/mu-plugins/hyscribe-oracle.php"
}
mu

snap() { docker exec "$name" php "$dir/snapshot.php" > "$work/$1"; }
# The lines of $2 not in $1 as `+`, those of $1 not in $2 as `-`.
changes() {
  sort "$work/$1" > "$work/$1.sorted"
  sort "$work/$2" > "$work/$2.sorted"
  {
    comm -23 "$work/$1.sorted" "$work/$2.sorted" | sed 's/^/-\t/'
    comm -13 "$work/$1.sorted" "$work/$2.sorted" | sed 's/^/+\t/'
  } | sort -t "$(printf '\t')" -k2,3 -s
}

snap before
docker exec -u www-data "$name" php "$dir/activate.php"
snap activated
changes before activated > "$golden/activation.tsv"

pages=$(grep -v '^#' "$here/pages.list")
docker exec "$name" mkdir -p "$dir/heads" "$dir/unsaved"
echo "$pages" | head -n 1 | docker exec -i "$name" php "$dir/head.php" "$dir/heads" > /dev/null
snap loaded
changes activated loaded > "$golden/first-load.tsv"
# A tag without posts, for its archive's head.
docker exec -u www-data "$name" php -r 'require "/var/www/html/wp-load.php"; wp_insert_term( "News", "post_tag" );'

echo "$pages" | docker exec -i "$name" php "$dir/head.php" "$dir/heads" > "$golden/head.tsv"
docker exec "$name" php "$dir/context.php" > "$golden/context.tsv"
rm -rf "$root/target/wpseo-heads"
docker cp "$name:$dir/heads" "$root/target/wpseo-heads"
docker exec -u www-data "$name" php "$dir/reactivate.php" > "$golden/reactivation.tsv"

docker exec "$name" php -r 'require "/var/www/html/wp-load.php"; global $wpdb; foreach ( array( "yoast_indexable", "yoast_indexable_hierarchy", "yoast_primary_term" ) as $t ) { $wpdb->query( "TRUNCATE TABLE {$wpdb->prefix}$t" ); }'
mu 'add_filter( "Yoast\\WP\\SEO\\should_index_indexables", "__return_false" );'
echo "$pages" | docker exec -i "$name" php "$dir/head.php" "$dir/unsaved" > "$work/unsaved.tsv"
if cmp -s "$golden/head.tsv" "$work/unsaved.tsv"; then
  echo "heads without saved indexables: the same"
else
  diff "$golden/head.tsv" "$work/unsaved.tsv" >&2 || true
  echo "heads without saved indexables differ" >&2
  exit 1
fi
wc -l "$golden"/*.tsv
