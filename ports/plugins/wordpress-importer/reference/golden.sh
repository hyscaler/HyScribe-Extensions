#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records WordPress Importer 0.9.7 as PHP WordPress runs it over HyScribe's
# default install fixture: PHP's conversions of php.list (php-golden.php,
# into tests/golden/php.tsv), then for each case of cases.list (name, file, fetch
# attachments, the author form's rows as JSON, or - to only read the file):
# what its readers make of the file (tests/golden/<name>.parse.tsv) and
# every WordPress call the import makes with its answer
# (tests/golden/<name>.trace.tsv), from trace.php. The database is loaded
# back from a dump before each import and after the run. corpus/default.xml
# is WordPress's own export of the fixture, written once by export.php.
# Files under tests/ttd/ (the Theme Test Data, which has no licence; see
# fetch-ttd.sh) are not committed: their outputs stay there, and only their
# SHA-256 sums and the calls' answers go into tests/golden/. A run PHP ends
# with a fatal error is recorded as the single line "fatal".
#
# Needs HyScribe's php.sh up over a fresh db.sh up (MariaDB) and the pinned
# archive at target/original/wordpress-importer.0.9.7.zip or IMPORTER_ZIP.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
port=$(cd "$here/.." && pwd)
root=$(cd "$port/../../.." && pwd)
php=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
db=${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}
zip=${IMPORTER_ZIP:-$root/target/original/wordpress-importer.0.9.7.zip}
sha=d1b4d5c516351a5433fd98a58e1ff965c7822048d63de38840b6c7c506f422a6
golden=$port/tests/golden
dir=/tmp/hs-importer
sql="mariadb -uroot -preference-only wordpress"
work=$(mktemp -d)
cleanup() {
  docker exec "$db" sh -c "$sql < $dir.sql && rm -f $dir.sql" || true
  docker exec "$php" rm -rf "$dir" || true
  rm -rf "$work"
}

echo "$sha  $zip" | sha256sum --check --status
docker exec "$db" sh -c "mariadb-dump -uroot -preference-only wordpress > $dir.sql"
trap cleanup EXIT
unzip -q "$zip" -d "$work"
docker exec "$php" mkdir -p "$dir/corpus"
docker cp "$work/wordpress-importer" "$php:$dir/plugin"
docker cp "$here/trace.php" "$php:$dir/trace.php"
docker cp "$here/php-golden.php" "$php:$dir/php-golden.php"
docker exec -i "$php" php "$dir/php-golden.php" "$dir/plugin" < "$here/php.list" > "$golden/php.tsv" 2> /dev/null
if [ ! -f "$here/corpus/default.xml" ]; then
  docker cp "$here/export.php" "$php:$dir/export.php"
  docker exec "$php" php "$dir/export.php" > "$here/corpus/default.xml"
fi
docker cp "$here/corpus/." "$php:$dir/corpus/"
if [ -d "$port/tests/ttd" ]; then
  docker cp "$port/tests/ttd/." "$php:$dir/corpus/"
fi

tab=$(printf '\t')
grep -v '^#' "$here/cases.list" | while IFS="$tab" read -r name file fetch authors; do
  case "$file" in
    ttd/*) out=$port/tests/ttd ;;
    *) out=$golden ;;
  esac
  [ "$out" = "$golden" ] || [ -d "$out" ] || continue
  base=$(basename "$file")
  # A PHP fatal error prints WordPress's error page; only the fact is kept.
  if ! docker exec "$php" php "$dir/trace.php" "$dir/plugin" parse "$dir/corpus/$base" > "$out/$name.parse.tsv" 2> /dev/null; then
    echo "fatal" > "$out/$name.parse.tsv"
  fi
  if [ "$authors" != - ]; then
    docker exec "$db" sh -c "$sql < $dir.sql"
    docker exec "$php" php "$dir/trace.php" "$dir/plugin" import "$dir/corpus/$base" "$fetch" "$authors" > "$out/$name.trace.tsv" 2> /dev/null
    docker exec "$db" sh -c "$sql < $dir.sql"
  fi
  if [ "$out" != "$golden" ]; then
    (cd "$out" && sha256sum "$name".*.tsv) > "$golden/$name.sha256"
    [ ! -f "$out/$name.trace.tsv" ] || sed 's/.*\t=>\t//; t; s/.*//' "$out/$name.trace.tsv" > "$golden/$name.answers.tsv"
  fi
done
