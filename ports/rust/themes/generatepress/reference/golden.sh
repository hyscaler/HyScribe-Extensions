#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records the pages PHP WordPress 7.2 prints with GeneratePress 3.6.1
# active, and what the template tags the port asks answered on each, into
# tests/golden/pages.tsv:
#   page<TAB>options<TAB>path<TAB>status<TAB>body   as reference/cut.py cuts it
#   fact<TAB>kind<TAB>name<TAB>args<TAB>value     reference/facts.php's lines
# for each request of HyScribe's reference/pages/default.list whose
# template is the theme's over the default install, then for those of
# reference/variants.list over reference/content.sql (a logo, a primary
# menu, a featured image and a tag), which it deletes after; a variant's
# options carry `_gp=<JSON>`, the `generate_settings` reference/facts.php
# sets by filter. Then the dynamic CSS of reference/css.php's drawn
# settings into tests/golden/css.tsv, the menu and pagination filters of
# reference/callbacks.php into tests/golden/callbacks.tsv, and the PHP
# functions of reference/units.php into tests/golden/units.tsv.
#   reference/golden.sh
# Needs HyScribe beside this repository, its PHP oracle up over a fresh
# fixture database (php.sh up), curl, unzip and sha256sum; the theme is
# copied into the oracle and active through HyScribe's
# reference/pages/options.php, both removed after with the facts plugin.
set -euo pipefail

HERE="$(cd "$(dirname "$0")/.." && pwd)"
ROOT="$(cd "$HERE/../../../.." && pwd)"
HYSCRIBE="${HYSCRIBE:-$ROOT/../HyScribe}"
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
DB="${HYSCRIBE_DB_CONTAINER:-hyscribe-default-install-db}"
BASE="${HYSCRIBE_PHP_BASE:-http://127.0.0.1:${HYSCRIBE_PHP_PORT:-8081}}"
OUT="$HERE/tests/golden/pages.tsv"
SLUG=generatepress
VERSION=3.6.1
SHA=5c3b4ab2e7c37a665fec001a049edf9977b073cb77f1bfd25c0fc7373b7deec7
WP=/var/www/html/wp-content
WORK=$(mktemp -d)
sql() { "$DOCKER" exec -i "$DB" mariadb -uroot -preference-only wordpress; }
remove() {
  echo "DELETE FROM wp_posts WHERE ID BETWEEN 931 AND 943; DELETE FROM wp_postmeta WHERE meta_id BETWEEN 931 AND 961;
    DELETE FROM wp_terms WHERE term_id BETWEEN 931 AND 932; DELETE FROM wp_term_taxonomy WHERE term_taxonomy_id BETWEEN 931 AND 932;
    DELETE FROM wp_term_relationships WHERE term_taxonomy_id BETWEEN 931 AND 932 OR object_id BETWEEN 931 AND 941;
    DELETE FROM wp_comments WHERE comment_ID BETWEEN 931 AND 933; UPDATE wp_usermeta SET meta_value = '' WHERE user_id = 1 AND meta_key = 'description';
    DELETE FROM wp_options WHERE option_id = 931;" | sql
}
cleanup() {
  rm -rf "$WORK"
  remove
  "$DOCKER" exec "$NAME" rm -rf "$WP/mu-plugins/hyscribe-options.php" "$WP/mu-plugins/gp-facts.php" "$WP/themes/$SLUG" /tmp/gp-facts
}
trap cleanup EXIT

zip="${GP_ZIP:-$WORK/$SLUG.$VERSION.zip}"
[ -n "${GP_ZIP:-}" ] || curl -fsSL --proto =https --tlsv1.2 -o "$zip" "https://downloads.wordpress.org/theme/$SLUG.$VERSION.zip"
echo "$SHA  $zip" | sha256sum --check --status || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv "^$SLUG/"; then
  echo "$zip: an entry outside $SLUG/" >&2
  exit 1
fi
TZ=UTC unzip -q -d "$WORK/archive" "$zip"
"$DOCKER" cp "$WORK/archive/$SLUG" "$NAME:$WP/themes/$SLUG"
"$DOCKER" exec "$NAME" mkdir -p "$WP/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/mu-plugins/hyscribe-options.php" < "$HYSCRIBE/reference/pages/options.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/mu-plugins/gp-facts.php" < "$HERE/reference/facts.php"

# A first request after the oracle starts can find it not answering yet.
for try in 1 2 3 4 5; do
  curl -sS -o /dev/null "$BASE/" && break
  sleep "$try"
done
: > "$OUT"
declare -A seen=()
record() {
  local line options path status key
  while IFS= read -r line; do
    # Not by `read`, which drops a leading tab, and so empty options.
    options=${line%%$'\t'*}
    path=${line#*$'\t'}
    options="template=$SLUG&stylesheet=$SLUG${options:+&$options}"
    key="$options $path"
    [ -z "${seen[$key]:-}" ] || continue
    seen[$key]=1
    "$DOCKER" exec "$NAME" rm -f /tmp/gp-facts
    # Again where the server dropped the connection, as a fresh one can.
    for try in 1 2 3; do
      curl -g -sS -D "$WORK/headers" -o "$WORK/body" -H "X-HyScribe-Options: $options" "$BASE$path" && break
      sleep "$try"
    done
    status=$(head -n 1 "$WORK/headers" | cut -d ' ' -f 2)
    # GeneratePress's update routine and CSS cache write options on a page
    # view; each variant starts from the options as the content left them.
    [ ! -e "$WORK/options.sql" ] || sql < "$WORK/options.sql"
    # Only a page the theme's template printed.
    "$DOCKER" exec "$NAME" test -e /tmp/gp-facts || continue
    "$DOCKER" exec "$NAME" cat /tmp/gp-facts > "$WORK/facts"
    body=$(python3 -I "$HERE/reference/cut.py" < "$WORK/body")
    # A page printed and answered as one before is kept once, whatever
    # second the clock read.
    key=$(printf '%s\n' "$status" "$body" | cat - "$WORK/facts" | grep -v $'^fact\tcheck\ttime\t' | sha256sum)
    [ -z "${seen[$key]:-}" ] || continue
    seen[$key]=1
    printf 'page\t%s\t%s\t%s\t%s\n' "$options" "$path" "$status" "$body" >> "$OUT"
    cat "$WORK/facts" >> "$OUT"
  done < "$1"
}
record "$HYSCRIBE/reference/pages/default.list"
sql < "$HERE/reference/content.sql"
"$DOCKER" exec "$DB" mariadb-dump -uroot -preference-only wordpress wp_options > "$WORK/options.sql"
record "$HERE/reference/variants.list"
"$DOCKER" exec -i "$NAME" php /dev/stdin < "$HERE/reference/css.php" > "$HERE/tests/golden/css.tsv"
"$DOCKER" exec -i "$NAME" php /dev/stdin < "$HERE/reference/callbacks.php" > "$HERE/tests/golden/callbacks.tsv"
"$DOCKER" exec -i "$NAME" php /dev/stdin < "$HERE/reference/units.php" > "$HERE/tests/golden/units.tsv"
wc -l "$OUT" "$HERE/tests/golden/css.tsv" "$HERE/tests/golden/callbacks.tsv" "$HERE/tests/golden/units.tsv"
