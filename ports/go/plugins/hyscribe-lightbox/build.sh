#!/bin/sh
# SPDX-License-Identifier: GPL-3.0-only
#
# Builds Firelight Lightbox's port into its HyScribe package,
# hyscribe-lightbox-<package version>.hyx: the manifest, the component built
# with TinyGo, the GPL version 3 as LICENSE, the third party notices
# (public/THIRD-PARTY-NOTICES) and, as public/, the files of public.sha256
# from the verified wordpress.org archive, each checked against its SHA-256
# there (the three FancyBox versions with their images, the vendor scripts,
# two images, the settings screen's script and style and the block editor
# panel). Prints the package's path.
# Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, curl, unzip, zip and
# sha256sum, and HYSCRIBE_SRC set to a HyScribe checkout with the tag of the
# SDK's WIT (v0.2.15, hyscribe:sdk@0.9.0):
#   HYSCRIBE_SRC=../HyScribe ports/go/plugins/hyscribe-lightbox/build.sh [out folder]
# LIGHTBOX_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=easy-fancybox
id=hyscribe-lightbox
version=2.3.27
package_version=2.3.27-1
sha=e7090c0180974aa5c9bd4dbcfa79cd2971b569daf0308f4a28508e8762bd657b
wit_tag=v0.2.15
wit_sha=2c85fc17609b7e6ff410a64d40e6c9c0e1420c7f836212d47047fab001e5679f
out=${1:-$root/target/packages}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export TZ=UTC SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-1767225600}"
cd "$here"

# 1. The SDK's WIT at its tag, with one name changed: wasm-tools refuse
#    `set-404` in `rewrite`, which this component does not import.
: "${HYSCRIBE_SRC:?set HYSCRIBE_SRC to a HyScribe checkout}"
mkdir -p wit
git -C "$HYSCRIBE_SRC" show "$wit_tag:crates/hyscribe-ext/wit/sdk.wit" > "$work/sdk.wit"
echo "$wit_sha  $work/sdk.wit" | sha256sum --check --status \
  || { echo "sdk.wit of $wit_tag: SHA-256 differs from the pinned one" >&2; exit 1; }
sed 's/set-404/set-not-found/' "$work/sdk.wit" > wit/sdk.wit

# 2. Go bindings from the WIT.
rm -rf internal
go tool wit-bindgen-go generate -o internal -p hyscribe-lightbox/internal ./wit \
  --world hyscribe:sdk/theme >&2

# 3. A core module with no WASI imports: the wasm-unknown target, a leaking GC
#    (a fresh instance serves each request) and no scheduler.
tinygo build -o "$work/core.wasm" -target=wasm-unknown -gc=leaking -scheduler=none \
  -buildmode=c-shared -no-debug .

# 4. The core module becomes a component of the plugin world.
wasm-tools component embed wit "$work/core.wasm" --world hyscribe:sdk/plugin -o "$work/embedded.wasm"
wasm-tools component new "$work/embedded.wasm" -o "$work/extension.wasm"

# 5. The upstream archive, pinned, for the files the package ships unchanged.
zip="${LIGHTBOX_ZIP:-$work/$slug.$version.zip}"
if [ -z "${LIGHTBOX_ZIP:-}" ]; then
  curl -fsSL --proto =https --tlsv1.2 -o "$zip" \
    "https://downloads.wordpress.org/plugin/$slug.$version.zip"
fi
echo "$sha  $zip" | sha256sum --check --status \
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
cp LICENSE "$package/LICENSE"
(
  cd "$work/archive/$slug"
  sha256sum --check --quiet --strict "$here/public.sha256"
  while read -r _ file; do
    mkdir -p "$package/public/$(dirname "$file")"
    cp "$file" "$package/public/$file"
  done < "$here/public.sha256"
)

# 6. A reproducible zip: every file dated SOURCE_DATE_EPOCH and with the same
#    mode whatever the umask, in a fixed order, no folder entries and no extra
#    attributes.
find "$package" -type f -exec chmod 644 {} +
find "$package" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$id-$package_version.hyx"
rm -f "$hyx"
(cd "$package" && find . -type f | sed 's|^\./||' | LC_ALL=C sort | zip -q -X -D "$hyx" -@)
echo "$hyx"
