#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Elementor 4.4.2 as PHP WordPress 7.1.5 runs it over HyScribe's
# default install fixture, for each page of pages/<name>.json (its
# `_elementor_data`): the content Elementor puts in place of the post
# content (tests/golden/<name>.html, the same on a second view, which its
# element cache serves) and the post CSS file it writes
# (tests/golden/<name>.css, absent when it writes none), with the page ids
# in tests/golden/ids.tsv and the script tags of each page in order
# (tests/golden/scripts.tsv), what the host calls the port stubs answered
# (tests/golden/calls.jsonl, logged by capture.php, and attachments.jsonl,
# from attachments.php). Also the controls the port renders with
# (src/registry/render.jsonl and css.jsonl, from controls.php) and the
# default kit's globals (tests/golden/kit.jsonl), and Elementor's
# Stylesheet over media queries added in many orders (stylesheet.tsv,
# from stylesheet.php), and is_control_visible() over the cases of
# visible.json (visible.txt, from visible.php).
#
# The pages are inserted before Elementor is active; Elementor is then
# activated as the Plugins screen does it (activate.php), which creates its
# default kit and marks its onboarding as pending. No admin page is loaded,
# so the onboarding redirect never runs and nothing recorded depends on it.
# Cron is off for the run. The database is dumped first and loaded back
# after, and the plugin, the must-use plugin and Elementor's uploads are
# removed, so the site is left as found.
#
# Needs HyScribe's php.sh up over a fresh db.sh up and the pinned archive
# at target/original/elementor.4.4.2.zip or ELEMENTOR_ZIP.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
name=${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}
db=${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}
zip=${ELEMENTOR_ZIP:-$root/target/original/elementor.4.4.2.zip}
sha=e767e637b89254293a219d4a3e3f2db0140e392de18b027df1585cf90c4a3ed5
golden=$here/../tests/golden
registry=$here/../src/registry
widgets="heading text-editor image button spacer divider icon icon-list icon-box image-box html shortcode menu-anchor alert counter progress star-rating rating testimonial social-icons tabs accordion toggle video google_maps text-path read-more image-gallery image-carousel sidebar"
work=$(mktemp -d)
dir=/tmp/hyscribe-elementor
content=/var/www/html/wp-content
sql="mariadb -uroot -preference-only wordpress"
cleanup() {
  docker exec "$db" sh -c "$sql < /tmp/hyscribe-elementor.sql && rm -f /tmp/hyscribe-elementor.sql" || true
  docker exec "$name" rm -rf "$dir" "$content/mu-plugins/hyscribe-capture.php" "$content/plugins/elementor" "$content/uploads/elementor"
  rm -rf "$work"
}

echo "$sha  $zip" | sha256sum --check --status
docker exec "$db" sh -c "mariadb-dump -uroot -preference-only wordpress > /tmp/hyscribe-elementor.sql"
trap cleanup EXIT
unzip -q "$zip" -d "$work"
docker exec "$name" mkdir -p "$dir/content" "$dir/pages" "$content/mu-plugins"
docker exec "$name" chown www-data "$dir/content"
for file in activate.php pages.php controls.php stylesheet.php visible.php visible.json attachments.php; do
  docker cp "$here/$file" "$name:$dir/$file"
done
docker cp "$here/pages/." "$name:$dir/pages/"
docker exec "$name" php "$dir/pages.php" "$dir/pages" > "$golden/ids.tsv"

docker cp "$work/elementor" "$name:$content/plugins/"
docker exec "$name" chown -R www-data:www-data "$content/plugins/elementor"
docker cp "$here/capture.php" "$name:$content/mu-plugins/hyscribe-capture.php"
docker exec -u www-data "$name" php "$dir/activate.php"

rm -f "$golden"/*.html "$golden"/*.css
tab=$(printf '\t')
while IFS="$tab" read -r page id; do
  for view in 1 2; do
    curl -fsS -o "$work/page.html" "http://127.0.0.1:8081/?page_id=$id"
    if [ "$view" = 1 ]; then
      grep -o '<script[^>]*>' "$work/page.html" | sed "s/^/$page$tab/" >> "$work/scripts.tsv"
    fi
    docker cp "$name:$dir/content/$id.html" "$work/$page.$view.html"
  done
  if ! cmp -s "$work/$page.1.html" "$work/$page.2.html"; then
    echo "$page: the second view differs" >&2
    exit 1
  fi
  mv "$work/$page.1.html" "$golden/$page.html"
  docker cp "$name:$content/uploads/elementor/css/post-$id.css" "$golden/$page.css" 2> /dev/null || true
done < "$golden/ids.tsv"
mv "$work/scripts.tsv" "$golden/scripts.tsv"
# Each stubbed call once, as the first view made it.
docker exec "$name" cat "$dir/content/calls.jsonl" | awk '!seen[$0]++' > "$golden/calls.jsonl"
docker exec -u www-data "$name" php "$dir/attachments.php" > "$golden/attachments.jsonl"

mkdir -p "$registry"
docker exec -u www-data "$name" php "$dir/controls.php" render $widgets > "$registry/render.jsonl"
docker exec -u www-data "$name" php "$dir/controls.php" css $widgets > "$registry/css.jsonl"
docker exec -u www-data "$name" php -r '
require "/var/www/html/wp-load.php";
foreach ( array( "colors", "typography" ) as $type ) {
	foreach ( array( "primary", "secondary", "text", "accent", "missing" ) as $id ) {
		echo wp_json_encode( \Elementor\Plugin::$instance->data_manager_v2->run( "globals/$type?id=$id" ) ), "\n";
	}
}' > "$golden/kit.jsonl"
docker exec -u www-data "$name" php "$dir/stylesheet.php" > "$golden/stylesheet.tsv"
docker exec -u www-data "$name" sh -c "php $dir/visible.php < $dir/visible.json" > "$golden/visible.txt"
wc -c "$golden"/* "$registry"/*
