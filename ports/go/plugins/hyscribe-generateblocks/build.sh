#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds GenerateBlocks' port into its HyScribe package, hyscribe-generateblocks-<version>.hyx:
# the manifest, the component built with TinyGo, the licence, the third party
# notices (public/THIRD-PARTY-NOTICES) and, as public/, the files of
# public.sha256 from the verified wordpress.org archive, each checked against
# its SHA-256 there (the Query block's instant pagination script, the block
# editor's compiled scripts and stylesheets and four placeholder images; none
# of them is kept in this repository). Prints the package's path.
# Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, curl, unzip, zip and
# sha256sum, and HYSCRIBE_SRC set to a HyScribe checkout with the tag of the
# SDK's WIT (v0.2.14, hyscribe:sdk@0.9.0):
#   HYSCRIBE_SRC=../HyScribe ports/go/plugins/hyscribe-generateblocks/build.sh [out folder]
# GB_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=generateblocks
id=hyscribe-generateblocks
version=2.5.2
package_version=2.5.2-6
sha=6bca458aad4289f80342a9369686e646050b30b0a18086cac16575cf31737e29
wit_tag=v0.2.14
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
go tool wit-bindgen-go generate -o internal -p hyscribe-generateblocks/internal ./wit \
  --world hyscribe:sdk/theme >&2

# 3. A core module with no WASI imports: the wasm-unknown target, a leaking GC
#    (a fresh instance serves each request) and no scheduler. TinyGo grows
#    the memory by doubling it, so tinygo-target.json starts it at 512 KiB,
#    from which it reaches HyScribe's 16 MiB; from the 320 KiB the linker
#    gives it, it stopped at 10 MiB.
tinygo build -o "$work/core.wasm" -target=tinygo-target.json -gc=leaking -scheduler=none \
  -buildmode=c-shared -no-debug .

# 4. The core module becomes a component of the plugin world.
wasm-tools component embed wit "$work/core.wasm" --world hyscribe:sdk/plugin -o "$work/embedded.wasm"
wasm-tools component new "$work/embedded.wasm" -o "$work/extension.wasm"

# 5. The upstream archive, pinned, for the files the package ships unchanged.
zip="${GB_ZIP:-$work/$slug.$version.zip}"
if [ -z "${GB_ZIP:-}" ]; then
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
cp "$root/LICENSE" "$package/LICENSE"
(
  cd "$work/archive/$slug"
  sha256sum --check --quiet --strict "$here/public.sha256"
  while read -r _ file; do
    mkdir -p "$package/public/$(dirname "$file")"
    cp "$file" "$package/public/$file"
  done < "$here/public.sha256"
)

# 6. A reproducible zip: every file dated SOURCE_DATE_EPOCH, in a fixed order,
#    one file mode, no folder entries and no extra attributes.
find "$package" -type f -exec chmod 644 {} +
find "$package" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$id-$package_version.hyx"
rm -f "$hyx"
(cd "$package" && find . -type f | sed 's|^\./||' | LC_ALL=C sort | zip -q -X -D "$hyx" -@)
echo "$hyx"
