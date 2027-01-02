#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds Simple Custom CSS's port into its HyScribe package,
# hyscribe-custom-css-<version>.hyx: the manifest, the component built with
# TinyGo, the licence and the third party notices
# (public/THIRD-PARTY-NOTICES). Nothing from the original archive is
# packaged. Prints the package's path.
# Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, curl, unzip, zip and
# sha256sum, and HYSCRIBE_SRC set to a HyScribe checkout with the tag of the
# SDK's WIT (v0.2.8, hyscribe:sdk@0.8.0):
#   HYSCRIBE_SRC=../HyScribe ports/go/plugins/hyscribe-custom-css/build.sh [out folder]
# SIMPLE_CUSTOM_CSS_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=simple-custom-css
id=hyscribe-custom-css
version=4.0.7
sha=aba46994cc4454e613979af26cfe558cc75a8edf34c40b6e21185e140f47b058
wit_tag=v0.2.8
wit_sha=fde7d0871e324d5dc0464d3420913c3d90ae0f35735e109033f5721dac6946d0
out=${1:-$root/target/packages}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export TZ=UTC SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-1767225600}"
cd "$here"

: "${HYSCRIBE_SRC:?set HYSCRIBE_SRC to a HyScribe checkout}"
mkdir -p wit
git -C "$HYSCRIBE_SRC" show "$wit_tag:crates/hyscribe-ext/wit/sdk.wit" > "$work/sdk.wit"
echo "$wit_sha  $work/sdk.wit" | sha256sum --check --status \
  || { echo "sdk.wit of $wit_tag: SHA-256 differs from the pinned one" >&2; exit 1; }
sed 's/set-404/set-not-found/' "$work/sdk.wit" > wit/sdk.wit

rm -rf internal
go tool wit-bindgen-go generate -o internal -p hyscribe-custom-css/internal ./wit \
  --world hyscribe:sdk/theme >&2

tinygo build -o "$work/core.wasm" -target=wasm-unknown -gc=leaking -scheduler=none \
  -buildmode=c-shared -no-debug .

wasm-tools component embed wit "$work/core.wasm" --world hyscribe:sdk/plugin -o "$work/embedded.wasm"
wasm-tools component new "$work/embedded.wasm" -o "$work/extension.wasm"

zip="${SIMPLE_CUSTOM_CSS_ZIP:-$work/$slug.$version.zip}"
if [ -z "${SIMPLE_CUSTOM_CSS_ZIP:-}" ]; then
  curl -fsSL --proto =https --tlsv1.2 -o "$zip" \
    "https://downloads.wordpress.org/plugin/$slug.$version.zip"
fi
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
  echo "$zip: an entry outside $slug/" >&2
  exit 1
fi

package="$work/package"
mkdir -p "$package/public"
cp hyscribe.ext.toml "$package/"
cp "$work/extension.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
cp THIRD-PARTY-NOTICES "$package/public/"

find "$package" -type d -exec chmod 0755 {} +
find "$package" -type f -exec chmod 0644 {} +
find "$package" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$id-$version.hyx"
rm -f "$hyx"
(cd "$package" && find . -type f | sed 's|^\./||' | LC_ALL=C sort | zip -q -X -D "$hyx" -@)
echo "$hyx"
