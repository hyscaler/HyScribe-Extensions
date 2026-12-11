#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Spectra Legacy 2.20.7 as PHP WordPress 7.1.5 runs it over HyScribe's
# default install fixture: for each page of pages/<name>.html (the post
# content), the lines of the page's head that name Spectra's assets
# (tests/golden/<name>.head, the same on a second view, which the stored page
# assets serve), with the page ids in tests/golden/ids.tsv. Also the defaults
# of each block's attributes.php (src/defaults/<slug>.json, from defaults.php).
#
# A page named *-rtl is viewed as a right to left site and one named
# *-inherit-opt* with the buttons' inherit from theme setting on (site.php).
#
# Spectra's stylesheet files are off (pages.php sets `_uagb_allow_file_generation`
# to `disabled`), so the page's styles print inline. The database is dumped
# first and loaded back after, and the plugin and Spectra's uploads are
# removed, so the site is left as found.
#
# Needs HyScribe's php.sh up over a fresh db.sh up and the pinned archive
# at target/uag.zip or UAG_ZIP.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
db=${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}
port=${HYSCRIBE_PHP_PORT:-8081}
zip=${UAG_ZIP:-$root/target/uag.zip}
sha=9b4d17e74c45d654171c9c485c0fadf0c8d3488819ac4ac951f9959dce098820
golden=$here/../tests/golden
defaults=$here/../src/defaults
blocks="advanced-heading buttons buttons-child icon-list icon-list-child image info-box"
work=$(mktemp -d)
dir=/tmp/hyscribe-spectra
content=/var/www/html/wp-content
sql="mariadb -uroot -preference-only wordpress"
cleanup() {
  docker exec "$db" sh -c "$sql < /tmp/hyscribe-spectra.sql && rm -f /tmp/hyscribe-spectra.sql" || true
  docker exec "$name" rm -rf "$dir" "$content/plugins/ultimate-addons-for-gutenberg" "$content/uploads/uag-plugin" "$content/mu-plugins/hyscribe-site.php"
  rm -rf "$work"
}

echo "$sha  $zip" | sha256sum --check --status
docker exec "$db" sh -c "mariadb-dump -uroot -preference-only wordpress > /tmp/hyscribe-spectra.sql"
trap cleanup EXIT
unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir/pages"
for file in activate.php pages.php defaults.php; do
  docker cp "$here/$file" "$name:$dir/$file"
done
docker cp "$here/pages/." "$name:$dir/pages/"
docker cp "$work/ultimate-addons-for-gutenberg" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/ultimate-addons-for-gutenberg"
docker exec "$name" mkdir -p "$content/mu-plugins"
docker cp "$here/site.php" "$name:$content/mu-plugins/hyscribe-site.php"
docker exec -u www-data "$name" php "$dir/activate.php"
docker exec -u www-data "$name" php "$dir/pages.php" "$dir/pages" > "$golden/ids.tsv"

mkdir -p "$defaults"
docker exec -u www-data "$name" php "$dir/defaults.php" $blocks > "$work/defaults.tsv"
tab=$(printf '\t')
while IFS="$tab" read -r slug json; do
  printf '%s\n' "$json" > "$defaults/$slug.json"
done < "$work/defaults.tsv"

rm -f "$golden"/*.head
while IFS="$tab" read -r page id; do
  query="page_id=$id"
  case "$page" in *-rtl) query="$query&hs_rtl=1" ;; esac
  case "$page" in *-inherit-opt*) query="$query&hs_inherit=1" ;; esac
  for view in 1 2; do
    curl -fsS "http://127.0.0.1:$port/?$query" |
      sed -n '/<head>/,/<\/head>/p' | grep -E 'uag' |
      sed "s#http://127.0.0.1:$port/wp-content/plugins/ultimate-addons-for-gutenberg/#%plugin%/#g" > "$work/$page.$view" || true
  done
  if ! cmp -s "$work/$page.1" "$work/$page.2"; then
    echo "$page: the second view differs" >&2
    exit 1
  fi
  mv "$work/$page.1" "$golden/$page.head"
done < "$golden/ids.tsv"
wc -c "$golden"/*.head | tail -1
