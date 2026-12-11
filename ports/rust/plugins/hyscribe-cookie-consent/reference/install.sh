#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records what CookieYes 3.5.10 stores at its first install, over a default
# WordPress install: the schema of its three tables, their default rows (the
# GDPR and CCPA banners, the five cookie categories, no cookies), `cky_settings`
# and the stored banner template (tests/golden/install.tsv). The plugin
# creates them on the first request after its activation; the run activates it,
# requests the front page and reads the database. Same container variables
# and pinned archive as golden.sh. The tables and options it made are removed
# after.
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
  docker exec -u www-data "$name" php "$dir/install.php" reset || true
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
docker cp "$here/install.php" "$name:$dir/install.php"
docker exec -u www-data "$name" php "$dir/install.php" reset
docker exec -u www-data "$name" php -r '
require "/var/www/html/wp-load.php";
require_once ABSPATH . "wp-admin/includes/plugin.php";
$result = activate_plugin( "cookie-law-info/cookie-law-info.php" );
if ( is_wp_error( $result ) ) { fwrite( STDERR, $result->get_error_message() . "\n" ); exit( 1 ); }'
curl -fsS -o /dev/null "$site/"
mkdir -p "$golden"
docker exec -u www-data "$name" php "$dir/install.php" dump "$site" > "$work/install.tsv"
cp "$work/install.tsv" "$golden/install.tsv"
wc -l "$golden/install.tsv"
