#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Ascent 3.9.0's pages as PHP prints them, with the facts the
# port asks of WordPress on each, into tests/golden/pages-<list>.tsv.gz:
# fixture, variant, URL, facts as JSON, the page (tabs, newlines and
# backslashes escaped), for each line of reference/lists/<list>.list. The theme
# is copied into the oracle and active through HyScribe's
# reference/pages/options.php and facts.php are added as must-use plugins
# with variants/*.php and calls/*.list beside them; the theme keeps its
# category count in a transient and core's page views keep
# custom_css_post_id in its mods, so reset the database after. Needs
# HyScribe beside this repository, its PHP oracle up over a fresh fixture
# database (php.sh up; HYSCRIBE_PHP_DB=wordpress_ttd php.sh up
# for the ttd lines), unzip, sha256sum, curl, python3 and gzip:
#   reference/golden.sh <list> [default|ttd]
# Theme Test Data pages are kept as their SHA-256 hash; ASC_PAGES=<folder>
# also writes them whole there, for go test's ASC_PAGES. ASCENT_ZIP=<file>
# reads the pinned archive from there instead of downloading it; ASC_KEEP=1
# leaves the theme and plugins in the oracle.
set -euo pipefail
list=${1:?usage: golden.sh <list> [default|ttd]}
fixture=${2:-default}
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
hyscribe=${HYSCRIBE:-$root/../HyScribe}
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
PORT="${HYSCRIBE_PHP_PORT:-8081}"
sha=25181351c1fcbe6683fda47b23c3abfb48cb521f5fd8f46a7d10e57e72b546ca
WP=/var/www/html/wp-content
work=$(mktemp -d)
cleanup() {
  [ -n "${ASC_KEEP:-}" ] || "$DOCKER" exec "$NAME" rm -rf "$WP/themes/ascent" "$WP/mu-plugins/hyscribe-options.php" \
    "$WP/mu-plugins/ascent-facts.php" "$WP/mu-plugins/ascent"
  rm -rf "$work"
}
trap cleanup EXIT
if ! "$DOCKER" exec "$NAME" test -f "$WP/themes/ascent/style.css"; then
  zip="${ASCENT_ZIP:-$work/ascent.3.9.0.zip}"
  [ -n "${ASCENT_ZIP:-}" ] || curl -fsSL --proto =https --tlsv1.2 -o "$zip" https://downloads.wordpress.org/theme/ascent.3.9.0.zip
  echo "$sha  $zip" | sha256sum --check --status || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
  if unzip -Z1 "$zip" | grep -qv '^ascent/'; then
    echo "$zip: an entry outside ascent/" >&2
    exit 1
  fi
  unzip -q -d "$work" "$zip"
  "$DOCKER" cp "$work/ascent" "$NAME:$WP/themes/ascent"
fi
"$DOCKER" exec "$NAME" mkdir -p "$WP/mu-plugins"
put() { "$DOCKER" exec -i "$NAME" sh -c "cat > $WP/mu-plugins/$2" < "$1"; }
put "$hyscribe/reference/pages/options.php" hyscribe-options.php
put "$here/facts.php" ascent-facts.php
"$DOCKER" exec "$NAME" sh -c "rm -rf $WP/mu-plugins/ascent && mkdir -p $WP/mu-plugins/ascent"
for f in "$here"/variants/*.php; do put "$f" "ascent/variants-$(basename "$f")"; done
for f in "$here"/calls/*.list; do put "$f" "ascent/calls-$(basename "$f")"; done

out="$here/../tests/golden/pages-$list.tsv.gz"
rows="$work/rows.tsv"
if [ -f "$out" ]; then gzip -dc "$out" | awk -F'\t' -v f="$fixture" '$1 != f' > "$rows"; else : > "$rows"; fi
for try in 1 2 3 4 5; do curl -sS -o /dev/null "http://127.0.0.1:$PORT/" && break; sleep "$try"; done
count=0
while IFS=$'\t' read -r fx variants url <&3; do
  [ "$fx" = "$fixture" ] || continue
  for variant in ${variants//,/ }; do
    curl -g -sS -o "$work/page" -H "X-ASC-Variant: $variant" \
      -H "X-HyScribe-Options: template=ascent&stylesheet=ascent" "http://127.0.0.1:$PORT$url"
    python3 -I - "$work/page" "$fx" "$variant" "$url" "$work/full.tsv" >> "$rows" <<'PY'
import sys
page = open(sys.argv[1], 'rb').read().decode('utf-8', 'surrogateescape')
mark = '<!--ascent-facts '
at = page.rfind(mark)
if at < 0:
    sys.exit('no facts on ' + sys.argv[4] + ' (' + sys.argv[3] + ')')
facts = page[at + len(mark):-3]
esc = lambda s: s.replace('\\', '\\\\').replace('\t', '\\t').replace('\n', '\\n').replace('\r', '\\r')
import re, hashlib
def elide(m):
    if m.group(1):
        return m.group(1) + 'sha256:' + hashlib.sha256(m.group(2).encode('utf-8', 'surrogateescape')).hexdigest() + m.group(3)
    return m.group(4) + 'sha256:' + hashlib.sha256(m.group(5).encode('utf-8', 'surrogateescape')).hexdigest() + m.group(6)
body = re.sub(r'(<style id="(?:global-styles|wp-block-library|wp-emoji-styles|classic-theme-styles|wp-img-auto-sizes-contain)-inline-css">)(.*?)(</style>)|(<script type="module">)(.*?)(</script>)', elide, page[:at], flags=re.S)
line = lambda page: ('\t'.join(esc(c) for c in sys.argv[2:5] + [facts, page]) + '\n').encode('utf-8', 'surrogateescape')
if sys.argv[2] == 'ttd':
    # The Theme Test Data pages are kept as their hash; the full page beside.
    open(sys.argv[5], 'ab').write(line(body))
    body = 'sha256:' + hashlib.sha256(body.encode('utf-8', 'surrogateescape')).hexdigest()
sys.stdout.buffer.write(line(body))
PY
    count=$((count + 1))
  done
done 3< <(grep -v "^#" "$here/lists/$list.list")
gzip -9n < "$rows" > "$out"
if [ -n "${ASC_PAGES:-}" ] && [ -f "$work/full.tsv" ]; then
  mkdir -p "$ASC_PAGES"
  gzip -9n < "$work/full.tsv" > "$ASC_PAGES/pages-$list.tsv.gz"
fi
echo "$count pages of $fixture into tests/golden/pages-$list.tsv.gz ($(wc -l < "$rows") in all)"
