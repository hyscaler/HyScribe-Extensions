#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds Advanced Excerpt's port into its HyScribe package.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=advanced-excerpt
id=hyscribe-advanced-excerpt
version=4.5
sha=124e3736dd8ba06bac36c723834ab521393e0738bdbd8ef65e18fe245d172c49
wit_tag=v0.2.8
wit_sha=fde7d0871e324d5dc0464d3420913c3d90ae0f35735e109033f5721dac6946d0
out=${1:-$root/target/packages}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export TZ=UTC SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-1767225600}"
export PATH="$HOME/.local/tinygo/bin:$HOME/.local/bin:$PATH"
cd "$here"

: "${HYSCRIBE_SRC:?set HYSCRIBE_SRC to a HyScribe checkout}"
mkdir -p wit
git -C "$HYSCRIBE_SRC" show "$wit_tag:crates/hyscribe-ext/wit/sdk.wit" > "$work/sdk.wit"
actual_wit=$(shasum -a 256 "$work/sdk.wit" | cut -d' ' -f1)
[ "$actual_wit" = "$wit_sha" ] \
  || { echo "sdk.wit of $wit_tag: SHA-256 differs from the pinned one" >&2; exit 1; }
sed 's/set-404/set-not-found/' "$work/sdk.wit" > wit/sdk.wit

rm -rf internal
go tool wit-bindgen-go generate -o internal -p hyscribe-advanced-excerpt/internal ./wit \
  --world hyscribe:sdk/theme >&2

tinygo build -o "$work/core.wasm" -target=wasm-unknown -gc=leaking -scheduler=none \
  -buildmode=c-shared -no-debug .

wasm-tools component embed wit "$work/core.wasm" --world hyscribe:sdk/plugin -o "$work/embedded.wasm"
wasm-tools component new "$work/embedded.wasm" -o "$work/extension.wasm"

zip="${ADVANCED_EXCERPT_ZIP:-$work/$slug.$version.zip}"
if [ -z "${ADVANCED_EXCERPT_ZIP:-}" ]; then
  curl -fsSL --proto =https --tlsv1.2 -o "$zip" \
    "https://downloads.wordpress.org/plugin/$slug.$version.zip"
fi
actual_zip=$(shasum -a 256 "$zip" | cut -d' ' -f1)
[ "$actual_zip" = "$sha" ] \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }

package="$work/package"
mkdir -p "$package/public"
cp hyscribe.ext.toml "$package/"
cp "$work/extension.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
cp THIRD-PARTY-NOTICES "$package/public/"

find "$package" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$id-$version.hyx"
rm -f "$hyx"
(cd "$package" && find . -type f | sed 's|^\./||' | LC_ALL=C sort | zip -q -X -D "$hyx" -@)
echo "$hyx"
