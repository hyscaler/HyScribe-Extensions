#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds BlogHash's port into its HyScribe package, bloghash-<package version>.hyx:
# the manifest, the component built with TinyGo, the licence, the third
# party notices and, as public/, the files of public.sha256 from the
# verified wordpress.org archive, each checked against its SHA-256 there
# (style.css, readme.txt, the screenshot, the front end styles and scripts,
# Swiper and Font Awesome's CSS without its fonts).
# Prints the package's path.
# Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, curl, unzip, zip and
# sha256sum, and HYSCRIBE_SRC set to a HyScribe checkout with the tag of the
# SDK's WIT (v0.2.13, hyscribe:sdk@0.9.0):
#   HYSCRIBE_SRC=../HyScribe ports/go/themes/bloghash/build.sh [out folder]
# BLOGHASH_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=bloghash
version=1.0.32
package_version=1.0.32-1
sha=bab72dd5972df77e3db8062e50a92f9d84e5fd92fd20708db85c3512f655e355
wit_tag=v0.2.13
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
go tool wit-bindgen-go generate -o internal -p bloghash/internal ./wit \
  --world hyscribe:sdk/theme >&2

# 3. A core module with no WASI imports: the wasm-unknown target, a leaking GC
#    (a fresh instance serves each request) and no scheduler.
tinygo build -o "$work/core.wasm" -target=wasm-unknown -gc=leaking -scheduler=none \
  -buildmode=c-shared -no-debug .

# 4. The core module becomes a component of the theme world.
wasm-tools component embed wit "$work/core.wasm" --world hyscribe:sdk/theme -o "$work/embedded.wasm"
wasm-tools component new "$work/embedded.wasm" -o "$work/extension.wasm"

# 5. The upstream archive, pinned, for the files the package ships unchanged.
zip="${BLOGHASH_ZIP:-$work/$slug.$version.zip}"
if [ -z "${BLOGHASH_ZIP:-}" ]; then
  curl -fsSL --proto =https --tlsv1.2 -o "$zip" \
    "https://downloads.wordpress.org/theme/$slug.$version.zip"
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

# 6. A reproducible zip: every file dated SOURCE_DATE_EPOCH with mode 0644,
#    in a fixed order, no folder entries and no extra attributes.
find "$package" -type d -exec chmod 0755 {} +
find "$package" -type f -exec chmod 0644 {} +
find "$package" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$slug-$package_version.hyx"
rm -f "$hyx"
(cd "$package" && find . -type f | sed 's|^\./||' | LC_ALL=C sort | zip -q -X -D "$hyx" -@)
echo "$hyx"
