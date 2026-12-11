#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records CookieYes 3.5.10 as PHP WordPress runs it over HyScribe's default
# install fixture, with the plugin active and its own default data: the
# functions of functions.php over their corpus (tests/golden/functions.tsv),
# and for each request of requests.list, in the state scenes.php makes, the
# tables and options as the host hands them over, and the banner's script
# data, head rule and template as the front page prints them
# (tests/golden/scenes/<name>/). The site's address is written as
# http://hs.test and the plugin's folder as hyscribe-cookie-consent in what
# the page prints.
#
# Needs HyScribe's db.sh and php.sh up over a fresh fixture (a private
# oracle, see HYSCRIBE_PHP_PORT) and the pinned archive at
# target/original/cookie-law-info.3.5.10.zip or COOKIEYES_ZIP.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
port=${HYSCRIBE_PHP_PORT:-8081}
zip=${COOKIEYES_ZIP:-$root/target/original/cookie-law-info.3.5.10.zip}
sha=54b677736a65fd813246f1c71a398b6799746ee034cbee337223556fd156c604
golden=${GOLDEN_OUT:-$here/../tests/golden}
work=$(mktemp -d)
dir=/tmp/hyscribe-cookie-consent
content=/var/www/html/wp-content
site=http://127.0.0.1:$port
cleanup() {
  docker exec -u www-data "$name" php "$dir/scenes.php" reset || true
  docker exec "$name" rm -rf "$dir" "$content/plugins/cookie-law-info" || true
  rm -rf "$work"
}
echo "$sha  $zip" | sha256sum --check --status
trap cleanup EXIT
TZ=UTC unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir"
docker exec "$name" chown www-data "$dir"
docker cp "$work/cookie-law-info" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/cookie-law-info"
docker cp "$here/scenes.php" "$name:$dir/scenes.php"
docker cp "$here/functions.php" "$name:$dir/functions.php"
docker exec -u www-data "$name" php -r '
require "/var/www/html/wp-load.php";
update_option( "active_plugins", array( "cookie-law-info/cookie-law-info.php" ) );'
curl -fsS -o /dev/null "$site/"
docker exec -u www-data "$name" php "$dir/scenes.php" snapshot

host() { sed -e "s#http://127.0.0.1:$port#http://hs.test#g" -e "s#127\\.0\\.0\\.1:$port#hs.test#g"; }
norm() { host | sed -e 's#/plugins/cookie-law-info/#/plugins/hyscribe-cookie-consent/#g'; }

docker exec -u www-data "$name" php "$dir/functions.php" > "$work/functions.tsv"
mkdir -p "$golden"
cp "$work/functions.tsv" "$golden/functions.tsv"

rm -rf "$golden/scenes"
mkdir -p "$golden/scenes"
tab=$(printf '\t')
grep -v '^#' "$here/requests.list" | while IFS="$tab" read -r req scene path data; do
  docker exec -u www-data "$name" php "$dir/scenes.php" reset
  docker exec -u www-data "$name" php "$dir/scenes.php" apply "$scene"
  out=$golden/scenes/$req
  mkdir -p "$out"
  docker exec -u www-data "$name" php "$dir/scenes.php" dump | host > "$out/state.json"
  if [ "$data" = - ]; then
    curl -fsS -o "$work/page.html" "$site$path"
  else
    curl -fsS -o "$work/page.html" -d "$data" "$site$path"
  fi
  python3 -I "$here/extract.py" "$work/page.html" "$out" "$port"
  for f in config.js head.html template.html; do
    norm < "$out/$f" > "$work/n" && mv "$work/n" "$out/$f"
  done
done
ls "$golden/scenes" | wc -l
