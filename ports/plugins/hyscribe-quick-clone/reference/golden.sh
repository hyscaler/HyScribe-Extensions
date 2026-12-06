#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Duplicate Page 4.5.9 as PHP WordPress runs it over HyScribe's default
# install fixture: golden.php's modes into tests/golden/ (activate.tsv,
# copy.tsv, links.tsv, settings.tsv, intval.tsv, entities.tsv). The users,
# posts and roles it makes are rolled back by loading a dump of the database
# before and after.
#
# Needs HyScribe's php.sh up over a fresh db.sh up (MariaDB), and the pinned
# archive at target/original/duplicate-page.4.5.9.zip or DUPLICATE_PAGE_ZIP.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
port=$(cd "$here/.." && pwd)
root=$(cd "$port/../../.." && pwd)
php=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
db=${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}
zip=${DUPLICATE_PAGE_ZIP:-$root/target/original/duplicate-page.4.5.9.zip}
sha=021efd37f011dbee266de4007fa12b4747f0aaa340049179cbad13518ac3e2d1
golden=$port/tests/golden
dir=/tmp/hs-quick-clone
plugin_dir=/var/www/html/wp-content/plugins/duplicate-page
sql="mariadb -uroot -preference-only wordpress"
work=$(mktemp -d)
cleanup() {
  docker exec "$db" sh -c "$sql < $dir.sql && rm -f $dir.sql" || true
  docker exec "$php" rm -rf "$dir" /var/www/html/wp-content/plugins/duplicate-page || true
  rm -rf "$work"
}

echo "$sha  $zip" | sha256sum --check --status
docker exec "$db" sh -c "mariadb-dump -uroot -preference-only wordpress > $dir.sql"
trap cleanup EXIT
unzip -q "$zip" -d "$work"
docker exec "$php" mkdir -p "$dir"
docker cp "$work/duplicate-page" "$php:/var/www/html/wp-content/plugins/duplicate-page"
docker cp "$here/golden.php" "$php:$dir/golden.php"
docker cp "$here/copy.list" "$php:$dir/copy.list"
docker cp "$here/corpus-intval.list" "$php:$dir/corpus-intval.list"
docker cp "$here/corpus-text.list" "$php:$dir/corpus-text.list"

record() {
  name=$1
  shift
  docker exec "$db" sh -c "$sql < $dir.sql"
  docker exec "$php" php "$dir/golden.php" "$@" > "$golden/$name.tsv" 2> /dev/null
}
record activate activate "$plugin_dir"
record copy copy "$plugin_dir" "$dir/copy.list"
record links links "$plugin_dir"
record settings settings "$plugin_dir" "$dir/corpus-text.list"
record intval intval "$plugin_dir" "$dir/corpus-intval.list"
record entities entities "$plugin_dir"
