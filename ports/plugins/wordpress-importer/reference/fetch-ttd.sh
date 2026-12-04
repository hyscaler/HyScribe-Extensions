#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Downloads the Theme Test Data's WXR file (github.com/WordPress/theme-test-data
# at a pinned commit, checked by SHA-256) into tests/ttd/, which git ignores:
# the data has no licence, so it is never committed. The tests read it when
# it is there.
set -eu
port=$(cd "$(dirname "$0")/.." && pwd)
commit=b47acf980696897936265182cb684dca648476c7
sha=457aace6ec93cf77369bbcc6158996e52da8798bd5e39c83d58dfab9b50d64fa
file=$port/tests/ttd/themeunittestdata.wordpress.xml
mkdir -p "$port/tests/ttd"
curl -fsSL --proto '=https' --tlsv1.2 -o "$file" \
  "https://raw.githubusercontent.com/WordPress/theme-test-data/$commit/themeunittestdata.wordpress.xml"
echo "$sha  $file" | sha256sum --check --quiet
