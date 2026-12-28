#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Hestia 3.3.11's pages as PHP prints them, with the facts the
# port asks of WordPress on each, into tests/golden/pages-<list>.tsv.gz:
# fixture, variant, URL, facts as JSON, and the page (tabs, newlines and
# backslashes escaped) or, for the Theme Test Data, "sha256:" and the
# SHA-256 of the page with what WordPress numbers per print taken out (the
# menus' ids and the images' loading attributes), for each line of
# reference/lists/<list>.list. The Theme Test Data's pages themselves are
# kept in HES_PAGES (default target/hestia-pages at the repository root).
# The theme is copied into the oracle and active through HyScribe's
# reference/pages/options.php, and facts.php is added as a must-use plugin
# with variants/*.php and calls/*.list beside it. Hestia's Themeisle SDK and
# core's page views write options, so reset the database after. Needs
# HyScribe beside this repository (HYSCRIBE), its PHP oracle up over a
# fresh fixture database (php.sh up; HYSCRIBE_PHP_DB=wordpress_ttd php.sh up
# for the ttd lines), unzip, sha256sum, curl, python3 and gzip:
#   reference/golden.sh <list> [default|ttd]
# HESTIA_ZIP=<file> reads the pinned archive from there instead of
# downloading it; HES_KEEP=1 leaves the theme and plugins in the oracle.
set -euo pipefail
list=${1:?usage: golden.sh <list> [default|ttd]}
fixture=${2:-default}
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
hyscribe=${HYSCRIBE:-$root/../HyScribe}
pages=${HES_PAGES:-$root/target/hestia-pages}
mkdir -p "$pages"
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
PORT="${HYSCRIBE_PHP_PORT:-8081}"
sha=b9724741e43e69b680c353efcf99b0c2dd12c2b8274d0965718d801c59fbddde
WP=/var/www/html/wp-content
work=$(mktemp -d)
cleanup() {
  [ -n "${HES_KEEP:-}" ] || "$DOCKER" exec "$NAME" rm -rf "$WP/themes/hestia" "$WP/mu-plugins/hyscribe-options.php" \
    "$WP/mu-plugins/hestia-facts.php" "$WP/mu-plugins/hestia"
  rm -rf "$work"
}
trap cleanup EXIT
if ! "$DOCKER" exec "$NAME" test -f "$WP/themes/hestia/style.css"; then
  zip="${HESTIA_ZIP:-$work/hestia.3.3.11.zip}"
  [ -n "${HESTIA_ZIP:-}" ] || curl -fsSL --proto =https --tlsv1.2 -o "$zip" https://downloads.wordpress.org/theme/hestia.3.3.11.zip
  echo "$sha  $zip" | sha256sum --check --status || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
  if unzip -Z1 "$zip" | grep -qv '^hestia/'; then
    echo "$zip: an entry outside hestia/" >&2
    exit 1
  fi
  unzip -q -d "$work" "$zip"
  "$DOCKER" cp "$work/hestia" "$NAME:$WP/themes/hestia"
fi
"$DOCKER" exec "$NAME" mkdir -p "$WP/mu-plugins"
put() { "$DOCKER" exec -i "$NAME" sh -c "cat > $WP/mu-plugins/$2" < "$1"; }
put "$hyscribe/reference/pages/options.php" hyscribe-options.php
put "$here/facts.php" hestia-facts.php
"$DOCKER" exec "$NAME" sh -c "rm -rf $WP/mu-plugins/hestia && mkdir -p $WP/mu-plugins/hestia"
for f in "$here"/variants/*.php; do put "$f" "hestia/variants-$(basename "$f")"; done
for f in "$here"/calls/*.list; do put "$f" "hestia/calls-$(basename "$f")"; done
if [ -f "$here/calls/keys.tsv.gz" ]; then put "$here/calls/keys.tsv.gz" hestia/keys.tsv.gz; fi

out="$here/../tests/golden/pages-$list.tsv.gz"
rows="$work/rows.tsv"
python3 -I "$here/compact.py" expand "$out" | awk -F'\t' -v f="$fixture" '$1 != f' > "$rows"
for try in 1 2 3 4 5; do curl -sS -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep "$try"; done
count=0
while IFS=$'\t' read -r fx variants url <&3; do
  [ "$fx" = "$fixture" ] || continue
  for variant in ${variants//,/ }; do
    curl -g -sS -o "$work/page" -H "X-HES-Variant: $variant" -H "X-HES-Fixture: $fx" \
      -H "X-HyScribe-Options: template=hestia&stylesheet=hestia" "http://127.0.0.1:$PORT$url"
    python3 -I - "$work/page" "$fx" "$variant" "$url" "$pages" >> "$rows" <<'PY'
import hashlib, re, sys
page = open(sys.argv[1], 'rb').read().decode('utf-8', 'surrogateescape')
mark = '<!--hestia-facts '
at = page.rfind(mark)
if at < 0:
    sys.exit('no facts on ' + sys.argv[4] + ' (' + sys.argv[3] + ')')
facts = page[at + len(mark):-3]
page = page[:at]
esc = lambda s: s.replace('\\', '\\\\').replace('\t', '\\t').replace('\n', '\\n').replace('\r', '\\r')
if sys.argv[2] == 'ttd':
    # As the port's test takes them out (normalize in hes/fake_test.go).
    norm = re.sub(r' id="menu-item-[0-9]+"', '', page)
    norm = re.sub(r'<ul id="menu-[^"]*"', '<ul id="menu-"', norm)
    norm = norm.replace('sizes="auto, ', 'sizes="')
    norm = re.sub(r""" (?:loading|decoding|fetchpriority)=(["'])(?:lazy|async|high)\1""", '', norm)
    name = re.sub(r'[^A-Za-z0-9]', '_', sys.argv[3] + sys.argv[4])
    open(sys.argv[5] + '/' + name + '.html', 'wb').write(norm.encode('utf-8', 'surrogateescape'))
    page = 'sha256:' + hashlib.sha256(norm.encode('utf-8', 'surrogateescape')).hexdigest()
row = sys.argv[2:5] + [facts, page]
sys.stdout.buffer.write(('\t'.join(esc(c) for c in row) + '\n').encode('utf-8', 'surrogateescape'))
PY
    count=$((count + 1))
  done
done 3< <(grep -v "^#" "$here/lists/$list.list")
python3 -I "$here/compact.py" compact "$rows" "$out"
echo "$count pages of $fixture into tests/golden/pages-$list.tsv.gz ($(wc -l < "$rows") in all, $(du -ch "$out" "${out%.tsv.gz}.values.tsv.gz" | tail -1 | cut -f1))"
