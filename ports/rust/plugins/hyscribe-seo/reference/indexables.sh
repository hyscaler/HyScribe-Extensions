#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records the indexables Yoast SEO 28.9 builds, as `wp yoast index` builds
# them after activation, with their hierarchy, links and primary terms
# (indexables.php), over HyScribe's default install fixture into
# tests/golden/indexables-default.tsv, or with HYSCRIBE_PHP_DB=wordpress_ttd
# over the Theme Test Data into indexables-ttd.tsv. Needs HyScribe's php.sh
# up over a fresh db.sh up (the database is left changed: reset it after)
# and the pinned archive at target/original/ or WPSEO_ZIP. Cron is off for
# the run, through a must-use plugin it removes.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
case ${HYSCRIBE_PHP_DB:-wordpress} in
  wordpress_ttd) fixture=ttd ;;
  *) fixture=default ;;
esac
zip=${WPSEO_ZIP:-$root/target/original/wordpress-seo.28.9.zip}
sha=1f1af9d3dff70288b37e6edc04e27cff4979b258f62960c0b91c092614bf2301
golden=$here/../tests/golden/indexables-$fixture.tsv
work=$(mktemp -d)
dir=/tmp/hyscribe-wpseo-indexables
content=/var/www/html/wp-content
cleanup() {
  docker exec "$name" rm -rf "$dir" "$content/mu-plugins/hyscribe-oracle.php" "$content/plugins/wordpress-seo"
  rm -rf "$work"
}
trap cleanup EXIT

echo "$sha  $zip" | sha256sum --check --status
unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir" "$content/mu-plugins"
for file in indexables.php activate.php; do
  docker cp "$here/$file" "$name:$dir/$file"
done
docker cp "$work/wordpress-seo" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/wordpress-seo"
printf '<?php\ndefine( "DISABLE_WP_CRON", true );\n' |
  docker exec -i "$name" sh -c "cat > $content/mu-plugins/hyscribe-oracle.php"
docker exec -u www-data "$name" php "$dir/activate.php"
docker exec -u www-data "$name" php "$dir/indexables.php" > "$work/rows"
{
  grep '^indexable' "$work/rows" || true
  grep -v '^indexable' "$work/rows" | sort || true
} > "$golden"
wc -l "$golden"
