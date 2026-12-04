#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records the virtual robots.txt as PHP serves it with the plugin on, in
# the states below, into tests/golden/robots.tsv: the options and whether
# the site discourages search engines (`blog_public` 0), then the answer.
# Called by golden.sh as `robots.sh <container> <dir> <golden> <here>` after
# its states, with the plugin active and the database still changed.
set -eu
name=$1 dir=$2 golden=$3
opts() { docker exec -e HYSCRIBE_PHP_PORT="${HYSCRIBE_PHP_PORT:-8081}" -u www-data "$name" php "$dir/options.php" "$1"; }
public() { docker exec -e HYSCRIBE_PHP_PORT="${HYSCRIBE_PHP_PORT:-8081}" "$name" php -r 'require "/var/www/html/wp-load.php"; update_option( "blog_public", $argv[1] );' "$1"; }
: > "$golden/robots.tsv"
record() {
  opts "$2"
  public "$3"
  # The first request after a change stores the options, so the filters wait for the next.
  printf '/robots.txt\n' | docker exec -e HYSCRIBE_PHP_PORT="${HYSCRIBE_PHP_PORT:-8081}" -i "$name" php "$dir/fetch.php" > /dev/null
  echo "$1	$2	$3" >> "$golden/robots.tsv"
  printf '/robots.txt\n' | docker exec -e HYSCRIBE_PHP_PORT="${HYSCRIBE_PHP_PORT:-8081}" -i "$name" php "$dir/fetch.php" >> "$golden/robots.tsv"
}
record default '' 1
record private '' 0
record without '{"sm_b_robots":false}' 1
record without-private '{"sm_b_robots":false}' 0
record named '{"sm_b_sitemap_name":"mymap","sm_b_html":false}' 1
record named-private '{"sm_b_sitemap_name":"mymap"}' 0
public 1
