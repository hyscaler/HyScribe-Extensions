#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Getwid 3.0.4's settings screen as PHP WordPress 7.2 prints it for
# the administrator, over HyScribe's default install fixture, into
# tests/golden/admin.tsv: for each state of admin-states.php, stored first
# by admin-state.php in a process of its own, what admin-golden.php prints
# (the stored options, each tab's page, settings_fields() and
# do_settings_sections() of each group, and the notices), and in the first
# state also rest_sanitize_boolean() of each value of sanitize.list.
#
# Outbound requests are blocked, as Getwid asks Instagram for the account
# of a stored token and the port does not. The database is dumped first and
# loaded back after, and the plugin is removed, so the site is left as found.
#
# Needs HyScribe's php.sh up over a fresh db.sh up and the pinned archive
# at target/getwid.zip or GETWID_ZIP.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
db=${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}
zip=${GETWID_ZIP:-$root/target/getwid.zip}
sha=7198fa4653d50503fdc49cd4c5a923be7a6d7ba7f3ffd9c7bd5d052283b72864
golden=$here/../tests/golden/admin.tsv
work=$(mktemp -d)
dir=/tmp/hyscribe-getwid-admin
content=/var/www/html/wp-content
sql="mariadb -uroot -preference-only wordpress"
cleanup() {
  docker exec "$db" sh -c "$sql < /tmp/hyscribe-getwid-admin.sql && rm -f /tmp/hyscribe-getwid-admin.sql" || true
  docker exec "$name" rm -rf "$dir" "$content/plugins/getwid" "$content/mu-plugins/hyscribe-no-http.php"
  rm -rf "$work"
}

echo "$sha  $zip" | sha256sum --check --status
docker exec "$db" sh -c "mariadb-dump -uroot -preference-only wordpress > /tmp/hyscribe-getwid-admin.sql"
trap cleanup EXIT
unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir" "$content/mu-plugins"
for file in activate.php admin-state.php admin-states.php admin-golden.php sanitize.list; do
  docker cp "$here/$file" "$name:$dir/$file"
done
printf '<?php\nadd_filter( "pre_http_request", function () { return new WP_Error( "http_request_blocked", "blocked" ); } );\n' > "$work/no-http.php"
docker cp "$work/no-http.php" "$name:$content/mu-plugins/hyscribe-no-http.php"
docker cp "$work/getwid" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/getwid"
docker exec -u www-data "$name" php "$dir/activate.php"
: > "$golden"
extra=sanitize
for state in default changed odd zero; do
  docker exec -u www-data "$name" php "$dir/admin-state.php" "$state"
  docker exec -u www-data "$name" php "$dir/admin-golden.php" "$state" $extra >> "$golden"
  extra=
done
wc -l "$golden"
