#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records the pages PHP WordPress 7.1.3 prints with Twenty Twenty-One 2.9
# active, and what the template tags the port asks answered on each, into
# tests/golden/pages.tsv:
#   page<TAB>options<TAB>path<TAB>status<TAB>body   as reference/cut.py cuts it
#   fact<TAB>kind<TAB>name<TAB>args<TAB>value     reference/facts.php's lines
# for each request of HyScribe's reference/pages/default.list whose
# template is the theme's over the default install, then for those of
# reference/variants.list over reference/content.sql (a logo, both menus,
# a featured image and a tag), which it deletes after; a variant's options
# carry `_mods=name:value,...`, theme mods reference/facts.php sets by
# filter (a value `b1`, `b0` or `s<text>`).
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
SLUG=twentytwentyone
SHA=51d4ac1dcaef18b0e35a1a313bce8115d3aa4ff315bb1143f95c223c38817d8b
WP=/var/www/html/wp-content
WORK=$(mktemp -d)
sql() { "$DOCKER" exec -i "$DB" mariadb -uroot -preference-only wordpress; }
remove() {
  echo "DELETE FROM wp_posts WHERE ID BETWEEN 931 AND 935; DELETE FROM wp_postmeta WHERE meta_id BETWEEN 931 AND 959;
    DELETE FROM wp_terms WHERE term_id BETWEEN 931 AND 933; DELETE FROM wp_term_taxonomy WHERE term_taxonomy_id BETWEEN 931 AND 933;
    DELETE FROM wp_term_relationships WHERE term_taxonomy_id BETWEEN 931 AND 933; DELETE FROM wp_options WHERE option_id = 931;" | sql
}
cleanup() {
  rm -rf "$WORK"
  remove
  "$DOCKER" exec "$NAME" rm -rf "$WP/mu-plugins/hyscribe-options.php" "$WP/mu-plugins/tt1-facts.php" "$WP/themes/$SLUG" /tmp/tt1-facts
}
trap cleanup EXIT

zip="${TT1_ZIP:-$WORK/$SLUG.2.9.zip}"
[ -n "${TT1_ZIP:-}" ] || curl -fsSL --proto =https --tlsv1.2 -o "$zip" "https://downloads.wordpress.org/theme/$SLUG.2.9.zip"
echo "$SHA  $zip" | sha256sum --check --status || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv "^$SLUG/"; then
  echo "$zip: an entry outside $SLUG/" >&2
  exit 1
fi
TZ=UTC unzip -q -d "$WORK/archive" "$zip"
"$DOCKER" cp "$WORK/archive/$SLUG" "$NAME:$WP/themes/$SLUG"
"$DOCKER" exec "$NAME" mkdir -p "$WP/mu-plugins"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/mu-plugins/hyscribe-options.php" < "$HYSCRIBE/reference/pages/options.php"
"$DOCKER" exec -i "$NAME" sh -c "cat > $WP/mu-plugins/tt1-facts.php" < "$HERE/reference/facts.php"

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
    "$DOCKER" exec "$NAME" rm -f /tmp/tt1-facts
    curl -g -s -D "$WORK/headers" -o "$WORK/body" -H "X-HyScribe-Options: $options" "$BASE$path"
    status=$(head -n 1 "$WORK/headers" | cut -d ' ' -f 2)
    # Only a page the theme's template printed.
    "$DOCKER" exec "$NAME" test -e /tmp/tt1-facts || continue
    "$DOCKER" exec "$NAME" cat /tmp/tt1-facts > "$WORK/facts"
    body=$(python3 -I "$HERE/reference/cut.py" < "$WORK/body")
    # A page printed and answered as one before is kept once.
    key=$(printf '%s\n' "$status" "$body" | cat - "$WORK/facts" | sha256sum)
    [ -z "${seen[$key]:-}" ] || continue
    seen[$key]=1
    printf 'page\t%s\t%s\t%s\t%s\n' "$options" "$path" "$status" "$body" >> "$OUT"
    cat "$WORK/facts" >> "$OUT"
  done < "$1"
}
record "$HYSCRIBE/reference/pages/default.list"
sql < "$HERE/reference/content.sql"
record "$HERE/reference/variants.list"
wc -l "$OUT"
