#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Yoast SEO 28.9's six tables as PHP WordPress makes them over
# HyScribe's default install fixture, on the engine of HYSCRIBE_DB_ENGINE
# (mariadb by default, or mysql), into that engine's lines of
# tests/golden/tables.tsv: what PHP's dbDelta() makes of the port's
# statements (src/tables.sql), then what Yoast's migrations make when it is
# activated, with the migrations' rows and status. Fails when the two
# differ. Needs HyScribe's php.sh up over a fresh db.sh up of that engine
# (the database is left changed: reset it after) and the pinned archive at
# target/original/ or WPSEO_ZIP. Cron is off for the run, through a
# must-use plugin it removes.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
engine=${HYSCRIBE_DB_ENGINE:-mariadb}
zip=${WPSEO_ZIP:-$root/target/original/wordpress-seo.28.9.zip}
sha=1f1af9d3dff70288b37e6edc04e27cff4979b258f62960c0b91c092614bf2301
golden=$here/../tests/golden/tables.tsv
work=$(mktemp -d)
dir=/tmp/hyscribe-wpseo-tables
content=/var/www/html/wp-content
cleanup() {
  docker exec "$name" rm -rf "$dir" "$content/mu-plugins/hyscribe-oracle.php" "$content/plugins/wordpress-seo"
  rm -rf "$work"
}
trap cleanup EXIT

echo "$sha  $zip" | sha256sum --check --status
unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir" "$content/mu-plugins"
for file in tables.php activate.php; do
  docker cp "$here/$file" "$name:$dir/$file"
done
docker cp "$here/../src/tables.sql" "$name:$dir/tables.sql"
docker cp "$work/wordpress-seo" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/wordpress-seo"
printf '<?php\ndefine( "DISABLE_WP_CRON", true );\n' |
  docker exec -i "$name" sh -c "cat > $content/mu-plugins/hyscribe-oracle.php"

docker exec "$name" php "$dir/tables.php" delta "$dir/tables.sql" > "$work/delta.tsv"
docker exec -u www-data "$name" php "$dir/activate.php"
docker exec "$name" php "$dir/tables.php" yoast > "$work/yoast.tsv"

grep "^delta" "$work/delta.tsv" | cut -f 2- > "$work/made"
grep "^yoast" "$work/yoast.tsv" | cut -f 2- > "$work/migrated"
if ! cmp -s "$work/made" "$work/migrated"; then
  diff "$work/migrated" "$work/made" >&2 || true
  echo "dbDelta() of src/tables.sql does not make Yoast's tables on $engine" >&2
  exit 1
fi
touch "$golden"
grep -v "^$engine	" "$golden" > "$work/kept" || true
cat "$work/delta.tsv" "$work/yoast.tsv" | sed "s/^/$engine\t/" >> "$work/kept"
sort -s -t "$(printf '\t')" -k1,1 "$work/kept" > "$golden"
echo "$engine: Yoast's tables and dbDelta()'s match"
