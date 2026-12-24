#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Records Simple Website Redirect 1.3.2's PHP golden into
# tests/golden/oracle.jsonl: golden.php run with the PHP CLI in a WordPress
# container, which writes nothing (options come from filters, the redirect is
# caught before its headers). By default the container is HyScribe's PHP
# oracle (php.sh up over a fresh db.sh up); the plugin is copied in from the
# pinned archive and removed afterwards. A WordPress that already has the
# plugin's 1.3.2 is used as it is.
#   HYSCRIBE_PHP_CONTAINER  the container (hyscribe-default-install-php)
#   WP_ROOT                 its WordPress root (/var/www/html)
#   SWR_ZIP                 the archive (target/original/simple-website-redirect.1.3.2.zip)
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
DOCKER="${DOCKER:-docker}"
NAME="${HYSCRIBE_PHP_CONTAINER:-hyscribe-default-install-php}"
WP="${WP_ROOT:-/var/www/html}"
slug=simple-website-redirect
sha=98c09f6bab745d79ef824b41a33e3f5385084ec351c4fae008490517f8eaad3e
zip="${SWR_ZIP:-$root/target/original/$slug.1.3.2.zip}"
work=$(mktemp -d)
copied=
cleanup() {
  "$DOCKER" exec "$NAME" rm -f /tmp/swr-golden.php
  if [ -n "$copied" ]; then "$DOCKER" exec "$NAME" rm -rf "$WP/wp-content/plugins/$slug"; fi
  rm -rf "$work"
}
trap cleanup EXIT

if "$DOCKER" exec "$NAME" test -f "$WP/wp-content/plugins/$slug/SimpleWebsiteRedirect.php"; then
  "$DOCKER" exec "$NAME" grep -q "const VERSION = '1.3.2'" "$WP/wp-content/plugins/$slug/SimpleWebsiteRedirect.php" \
    || { echo "$NAME has $slug, but not 1.3.2" >&2; exit 1; }
else
  if [ ! -f "$zip" ]; then
    mkdir -p "$(dirname "$zip")"
    curl -fsSL --proto =https --tlsv1.2 -o "$zip" "https://downloads.wordpress.org/plugin/$slug.1.3.2.zip"
  fi
  echo "$sha  $zip" | sha256sum --check --status \
    || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
  if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
    echo "$zip: an entry outside $slug/" >&2
    exit 1
  fi
  unzip -q -d "$work" "$zip"
  "$DOCKER" cp "$work/$slug" "$NAME:$WP/wp-content/plugins/"
  copied=1
fi

"$DOCKER" exec -i "$NAME" sh -c "cat > /tmp/swr-golden.php" < "$here/golden.php"
out="$here/../tests/golden"
mkdir -p "$out"
"$DOCKER" exec -w "$WP" "$NAME" php /tmp/swr-golden.php > "$out/oracle.jsonl"
wc -l "$out/oracle.jsonl"
