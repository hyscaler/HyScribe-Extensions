#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Maintenance 4.33 as PHP WordPress runs it over HyScribe's default
# install fixture: for each state of states.php, its option as the host hands
# it over (tests/golden/options/<state>.<theme>.json) and, for each request of
# requests.list, the status, headers and (flagged) body of the answer
# (tests/golden/pages/<name>.http), with the decisions in
# tests/golden/decisions.tsv. The site's address is written as
# http://hs.test and the login nonce as %nonce%.
#
# Needs HyScribe's db.sh and php.sh up over a fresh fixture (a private oracle,
# see HYSCRIBE_PHP_PORT) and the pinned archive at
# target/original/maintenance.4.33.zip or MAINTENANCE_ZIP.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
port=${HYSCRIBE_PHP_PORT:-8081}
zip=${MAINTENANCE_ZIP:-$root/target/original/maintenance.4.33.zip}
sha=142fd34e723dadd349c3442ebc16b6cae39b7e61a104f7785ca50f6ba9a5ea74
golden=${GOLDEN_OUT:-$here/../tests/golden}
work=$(mktemp -d)
dir=/tmp/hyscribe-maintenance
content=/var/www/html/wp-content
site=http://127.0.0.1:$port
cleanup() {
  docker exec "$name" rm -rf "$dir" "$content/mu-plugins/hyscribe-capture.php" "$content/plugins/maintenance" "$content/ip.php" || true
  rm -rf "$work"
}
echo "$sha  $zip" | sha256sum --check --status
trap cleanup EXIT
TZ=UTC unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir" "$content/mu-plugins"
docker exec "$name" chown www-data "$dir"
docker cp "$work/maintenance" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/maintenance"
docker cp "$here/capture.php" "$name:$content/mu-plugins/hyscribe-capture.php"
docker cp "$here/states.php" "$name:$dir/states.php"
docker cp "$here/ip.php" "$name:/var/www/html/ip.php"
docker exec -u www-data "$name" php -r '
require "/var/www/html/wp-load.php";
update_option( "active_plugins", array( "maintenance/maintenance.php" ) );'
curl -fsS -o /dev/null "$site/"
docker exec -u www-data "$name" php "$dir/states.php" base
ip=$(curl -fsS "$site/ip.php")

rm -rf "$golden/options" "$golden/pages"
mkdir -p "$golden/options" "$golden/pages"
: > "$golden/decisions.tsv"
tab=$(printf '\t')
norm() { sed -e "s#http://127.0.0.1:$port#http://hs.test#g" -e "s#127\\.0\\.0\\.1:$port#hs.test#g" -e 's#\(name="mtnc_login_check" value="\)[0-9a-f][0-9a-f]*#\1%nonce%#g'; }
grep -v '^#' "$here/requests.list" | while IFS="$tab" read -r req state theme path ua page; do
  docker exec -u www-data "$name" php "$dir/states.php" "$state" "$theme" "$ip" > "$work/option.json"
  [ -f "$golden/options/$state.$theme.json" ] || norm < "$work/option.json" > "$golden/options/$state.$theme.json"
  id=$(sed -n 's/.*"theme_global":"\([0-9a-f]*\)".*/\1/p' "$work/option.json")
  path=$(printf '%s' "$path" | sed "s/%themeid%/$id/")
  [ "$ua" = - ] && ua="Mozilla/5.0 (X11; Linux x86_64) Firefox/120.0"
  curl -sS -D "$work/head" -o "$work/body" -A "$ua" "$site$path" || true
  tr -d '\r' < "$work/head" | grep -vi -e '^date:' -e '^server:' -e '^x-powered-by:' -e '^connection:' -e '^keep-alive:' -e '^content-length:' -e '^transfer-encoding:' -e '^vary:' -e '^$' | norm > "$work/head.n"
  status=$(sed -n '1s/^HTTP[^ ]* \([0-9]*\).*/\1/p' "$work/head.n")
  retry=$(sed -n 's/^[Rr]etry-[Aa]fter: //p' "$work/head.n")
  shown=other
  grep -q '<body class="maintenance' "$work/body" && shown=maintenance
  printf '%s\t%s\t%s\t%s\n' "$req" "$status" "${retry:--}" "$shown" >> "$golden/decisions.tsv"
  if [ "$page" = 1 ]; then
    { cat "$work/head.n"; echo; norm < "$work/body"; } > "$golden/pages/$req.http"
  fi
done
docker cp "$here/kses.php" "$name:$dir/kses.php"
docker exec -u www-data "$name" php "$dir/kses.php" > "$golden/kses.tsv"
printf "%s" "$ip" > "$golden/ip.txt"
wc -c "$golden"/decisions.tsv
ls "$golden/pages" | wc -l
