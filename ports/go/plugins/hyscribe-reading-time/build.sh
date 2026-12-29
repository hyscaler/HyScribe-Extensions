#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds Reading Time's port into its HyScribe package, hyscribe-reading-time-<version>.hyx:
# the manifest, the component built with TinyGo, and the licence. Prints the
# package's path.
# Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, curl, unzip, zip and
# shasum, and HYSCRIBE_SRC set to a HyScribe checkout with the tag of the
# SDK's WIT (v0.2.8, hyscribe:sdk@0.8.0):
#   HYSCRIBE_SRC=../HyScribe ports/go/plugins/hyscribe-reading-time/build.sh [out folder]
# READING_TIME_WP_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=reading-time-wp
id=hyscribe-reading-time
version=2.0.18
sha=602a67ce095e241940927c19e3fd1dea96ffb385819be93b3d94a98d0911ec0c
wit_tag=v0.2.8
wit_sha=fde7d0871e324d5dc0464d3420913c3d90ae0f35735e109033f5721dac6946d0
out=${1:-$root/target/packages}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export TZ=UTC SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-1767225600}"
export PATH="$HOME/.local/tinygo/bin:$HOME/.local/bin:$PATH"
cd "$here"

# 1. The SDK's WIT at its tag, with one name changed: wasm-tools refuse
#    `set-404` in `rewrite`, which this component does not import.
: "${HYSCRIBE_SRC:?set HYSCRIBE_SRC to a HyScribe checkout}"
mkdir -p wit
git -C "$HYSCRIBE_SRC" show "$wit_tag:crates/hyscribe-ext/wit/sdk.wit" > "$work/sdk.wit"
actual_wit=$(shasum -a 256 "$work/sdk.wit" | cut -d' ' -f1)
[ "$actual_wit" = "$wit_sha" ] \
  || { echo "sdk.wit of $wit_tag: SHA-256 differs from the pinned one" >&2; exit 1; }
sed 's/set-404/set-not-found/' "$work/sdk.wit" > wit/sdk.wit

# 2. Go bindings from the WIT.
rm -rf internal
go tool wit-bindgen-go generate -o internal -p hyscribe-reading-time/internal ./wit \
  --world hyscribe:sdk/theme >&2

# 3. A core module with no WASI imports: the wasm-unknown target, a leaking GC
#    (a fresh instance serves each request) and no scheduler.
tinygo build -o "$work/core.wasm" -target=wasm-unknown -gc=leaking -scheduler=none \
  -buildmode=c-shared -no-debug .

# 4. The core module becomes a component of the plugin world.
wasm-tools component embed wit "$work/core.wasm" --world hyscribe:sdk/plugin -o "$work/embedded.wasm"
wasm-tools component new "$work/embedded.wasm" -o "$work/extension.wasm"

# 5. The upstream archive, pinned, for verification.
zip="${READING_TIME_WP_ZIP:-$work/$slug.$version.zip}"
if [ -z "${READING_TIME_WP_ZIP:-}" ]; then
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

# 6. A reproducible zip: every file dated SOURCE_DATE_EPOCH, in a fixed order,
#    no folder entries and no extra attributes.
find "$package" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$id-$version.hyx"
rm -f "$hyx"
(cd "$package" && find . -type f | sed 's|^\./||' | LC_ALL=C sort | zip -q -X -D "$hyx" -@)
echo "$hyx"
