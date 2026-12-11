#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Copies the data files of CookieYes 3.5.10 into src/data, byte for byte, from
# the pinned archive at target/original/cookie-law-info.3.5.10.zip or
# COOKIEYES_ZIP. With CHECK=1 it only compares and fails on a difference.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../../.." && pwd)
zip=${COOKIEYES_ZIP:-$root/target/original/cookie-law-info.3.5.10.zip}
sha=54b677736a65fd813246f1c71a398b6799746ee034cbee337223556fd156c604
data=$here/../src/data
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
echo "$sha  $zip" | sha256sum --check --status
unzip -q "$zip" -d "$work"
src=$work/cookie-law-info/lite
banners=$src/admin/modules/banners/includes
copy() {
  if [ "${CHECK:-0}" = 1 ]; then
    cmp "$1" "$data/$2"
  else
    mkdir -p "$(dirname "$data/$2")"
    cp "$1" "$data/$2"
  fi
}
for lang in en de es fi fr hu it pl pt-br pt; do
  copy "$banners/contents/$lang.json" "contents/$lang.json"
  copy "$src/admin/modules/cookies/includes/contents/categories/$lang.json" "categories/$lang.json"
done
copy "$banners/contents/default.json" contents/default.json
for version in 6.0.0 6.2.0; do
  for law in gdpr ccpa; do
    copy "$banners/configs/$version/$law.json" "configs/$version/$law.json"
  done
  copy "$src/frontend/modules/shortcodes/versions/$version/shortcodes.json" "shortcodes/$version/shortcodes.json"
done
