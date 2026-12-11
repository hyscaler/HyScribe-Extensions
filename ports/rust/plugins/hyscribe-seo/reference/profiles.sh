#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Yoast SEO 28.9's head on single posts and author archives as PHP
# WordPress 7.1.3 prints them over HyScribe's default install fixture with
# the content of profiles.php: an administrator with a public profile, an
# author without one and posts with categories and tags. Writes the heads
# of profiles.list (tests/golden/profile-head.tsv, as head.php records)
# and what WordPress answers for that content (profile-context.tsv). Needs
# HyScribe's php.sh up over a fresh db.sh up (the database is left changed:
# reset it after) and the pinned archive at target/original/ or WPSEO_ZIP.
# Cron is off for the run, through a must-use plugin it removes.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
zip=${WPSEO_ZIP:-$root/target/original/wordpress-seo.28.9.zip}
sha=1f1af9d3dff70288b37e6edc04e27cff4979b258f62960c0b91c092614bf2301
golden=$here/../tests/golden
work=$(mktemp -d)
dir=/tmp/hyscribe-wpseo-profiles
content=/var/www/html/wp-content
cleanup() {
  docker exec "$name" rm -rf "$dir" "$content/mu-plugins/hyscribe-oracle.php" "$content/plugins/wordpress-seo"
  rm -rf "$work"
}
trap cleanup EXIT

echo "$sha  $zip" | sha256sum --check --status
unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir/heads" "$content/mu-plugins"
for file in activate.php head.php profiles.php; do
  docker cp "$here/$file" "$name:$dir/$file"
done
docker cp "$work/wordpress-seo" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/wordpress-seo"
printf '<?php\ndefine( "DISABLE_WP_CRON", true );\n' |
  docker exec -i "$name" sh -c "cat > $content/mu-plugins/hyscribe-oracle.php"
docker exec -u www-data "$name" php "$dir/activate.php"
docker exec -u www-data "$name" php "$dir/profiles.php" setup

grep -v '^#' "$here/profiles.list" | docker exec -i "$name" php "$dir/head.php" "$dir/heads" > "$golden/profile-head.tsv"
docker exec "$name" php "$dir/profiles.php" context > "$golden/profile-context.tsv"
wc -l "$golden/profile-head.tsv" "$golden/profile-context.tsv"
