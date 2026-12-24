#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds Astra's port into its HyScribe package, astra-<version>.hyx:
# the manifest, the component built with TinyGo, the licence, the third
# party notices and, as public/, the files of public.sha256 from the
# verified wordpress.org archive, each checked against its SHA-256 there
# (the theme's headers, readme, front end styles, scripts and fonts).
# Prints the package's path.
# Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, curl, unzip, zip and
# sha256sum, and HYSCRIBE_SRC set to a HyScribe checkout with the tag of the
# SDK's WIT (v0.2.8, hyscribe:sdk@0.8.0):
#   HYSCRIBE_SRC=../HyScribe ports/go/themes/astra/build.sh [out folder]
# ASTRA_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=astra
version=4.12.6
sha=121620dc532228aeb09e1565cf39018efbecb6174b708f7f0c41801a3952f9d1
wit_tag=v0.2.8
wit_sha=fde7d0871e324d5dc0464d3420913c3d90ae0f35735e109033f5721dac6946d0
out=${1:-$root/target/packages}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export TZ=UTC SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-1767225600}"
export PATH="${HOME}/.local/tinygo/bin:${HOME}/.local/bin:${PATH}"
cd "$here"

# sha256_check <expected> <file>: verify a file's SHA-256.
sha256_check() {
  _got=$(shasum -a 256 "$2" | cut -d' ' -f1)
  [ "$_got" = "$1" ]
}

# sha256_check_file <checksum-file>: verify every file listed.
sha256_check_file() {
  while read -r _hash _file; do
    sha256_check "$_hash" "$_file" || { echo "$_file: SHA-256 mismatch" >&2; return 1; }
  done < "$1"
}

# touch_epoch <path>: set the mtime to SOURCE_DATE_EPOCH.
touch_epoch() {
  _ts=$(date -r "$SOURCE_DATE_EPOCH" '+%Y%m%d%H%M.%S' 2>/dev/null || date -d "@$SOURCE_DATE_EPOCH" '+%Y%m%d%H%M.%S' 2>/dev/null)
  find "$1" -exec touch -h -t "$_ts" {} +
}

# 1. The SDK's WIT at its tag, with one name changed: wasm-tools refuse
#    `set-404` in `rewrite`, which this component does not import.
: "${HYSCRIBE_SRC:?set HYSCRIBE_SRC to a HyScribe checkout}"
mkdir -p wit
git -C "$HYSCRIBE_SRC" show "$wit_tag:crates/hyscribe-ext/wit/sdk.wit" > "$work/sdk.wit"
sha256_check "$wit_sha" "$work/sdk.wit" \
  || { echo "sdk.wit of $wit_tag: SHA-256 differs from the pinned one" >&2; exit 1; }
sed 's/set-404/set-not-found/' "$work/sdk.wit" > wit/sdk.wit

# 2. Go bindings from the WIT.
rm -rf internal
go tool wit-bindgen-go generate -o internal -p astra/internal ./wit \
  --world hyscribe:sdk/theme >&2

# 3. A core module with no WASI imports: the wasm-unknown target, a leaking GC
#    (a fresh instance serves each request) and no scheduler.
tinygo build -o "$work/core.wasm" -target=wasm-unknown -gc=leaking -scheduler=none \
  -buildmode=c-shared -no-debug .

# 4. The core module becomes a component of the theme world.
wasm-tools component embed wit "$work/core.wasm" --world hyscribe:sdk/theme -o "$work/embedded.wasm"
wasm-tools component new "$work/embedded.wasm" -o "$work/extension.wasm"

# 5. The upstream archive, pinned, for the files the package ships unchanged.
zip="${ASTRA_ZIP:-$work/$slug.$version.zip}"
if [ -z "${ASTRA_ZIP:-}" ]; then
  curl -fsSL --proto =https --tlsv1.2 -o "$zip" \
    "https://downloads.wordpress.org/theme/$slug.$version.zip"
fi
sha256_check "$sha" "$zip" \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
  echo "$zip: an entry outside $slug/" >&2
  exit 1
fi
unzip -q -d "$work/archive" "$zip"

package="$work/package"
mkdir -p "$package/public"
cp hyscribe.ext.toml "$package/"
cp THIRD-PARTY-NOTICES "$package/public/"
cp "$work/extension.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
(
  cd "$work/archive/$slug"
  sha256_check_file "$here/public.sha256"
  while read -r _ file; do
    mkdir -p "$package/public/$(dirname "$file")"
    cp "$file" "$package/public/$file"
  done < "$here/public.sha256"
)

# 6. A reproducible zip: every file mode 0644 and dated SOURCE_DATE_EPOCH, in
#    a fixed order, no folder entries and no extra attributes.
find "$package" -type f -exec chmod 0644 {} +
touch_epoch "$package"
mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$slug-$version.hyx"
rm -f "$hyx"
(cd "$package" && find . -type f | sed 's|^\./||' | LC_ALL=C sort | zip -q -X -D "$hyx" -@)
echo "$hyx"
