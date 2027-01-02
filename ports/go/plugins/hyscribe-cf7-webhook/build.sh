#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds CF7 to Webhook's port into its HyScribe package,
# hyscribe-cf7-webhook-<package version>.hyx: the manifest, the component
# built with TinyGo, the licence, the third party notices
# (public/THIRD-PARTY-NOTICES), an empty templates list (public/templates.json)
# and, as public/, the admin style and script of public.sha256 from the
# verified wordpress.org archive and the select2 4.0.9 files of
# select2.sha256 from its verified npm archive, which the plugin loads from a
# CDN, each checked against its SHA-256 there.
# Prints the package's path.
# Needs Go 1.26, TinyGo 0.45, wasm-tools 1.264, git, curl, tar, unzip, zip and
# sha256sum, and HYSCRIBE_SRC set to a HyScribe checkout with the tag of the
# SDK's WIT (v0.2.13, hyscribe:sdk@0.9.0):
#   HYSCRIBE_SRC=../HyScribe ports/go/plugins/hyscribe-cf7-webhook/build.sh [out folder]
# WH_ZIP=<file> and SELECT2_TGZ=<file> read the archives from there instead
# of downloading them.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=cf7-to-zapier
id=hyscribe-cf7-webhook
version=5.3.1
package_version=5.3.1-1
sha=2148e19012646372378a677f0d99a157971e6dcdb8655cefeb3e47782344928d
select2_sha=0e5b3d2ae99499409fe9cd25216a7b35f32405c6ce724a1baae5177b08262bd6
wit_tag=v0.2.13
wit_sha=2c85fc17609b7e6ff410a64d40e6c9c0e1420c7f836212d47047fab001e5679f
out=${1:-$root/target/packages}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export TZ=UTC SOURCE_DATE_EPOCH="${SOURCE_DATE_EPOCH:-1767225600}"
cd "$here"

# 1. The SDK's WIT at its tag.
: "${HYSCRIBE_SRC:?set HYSCRIBE_SRC to a HyScribe checkout}"
mkdir -p wit
git -C "$HYSCRIBE_SRC" show "$wit_tag:crates/hyscribe-ext/wit/sdk.wit" > "$work/sdk.wit"
echo "$wit_sha  $work/sdk.wit" | sha256sum --check --status \
  || { echo "sdk.wit of $wit_tag: SHA-256 differs from the pinned one" >&2; exit 1; }
cp "$work/sdk.wit" wit/sdk.wit

# 2. Go bindings from the WIT.
rm -rf internal
go tool wit-bindgen-go generate -o internal -p hyscribe-cf7-webhook/internal ./wit \
  --world hyscribe:sdk/theme >&2

# 3. A core module with no WASI imports: the wasm-unknown target, a leaking GC
#    (a fresh instance serves each request) and no scheduler.
tinygo build -o "$work/core.wasm" -target=wasm-unknown -gc=leaking -scheduler=none \
  -buildmode=c-shared -no-debug .

# 4. The core module becomes a component of the plugin world.
wasm-tools component embed wit "$work/core.wasm" --world hyscribe:sdk/plugin -o "$work/embedded.wasm"
wasm-tools component new "$work/embedded.wasm" -o "$work/extension.wasm"

# 5. The upstream archive, pinned, for the files the package ships unchanged.
zip="${WH_ZIP:-$work/$slug.$version.zip}"
if [ -z "${WH_ZIP:-}" ]; then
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

tgz="${SELECT2_TGZ:-$work/select2-4.0.9.tgz}"
if [ -z "${SELECT2_TGZ:-}" ]; then
  curl -fsSL --proto =https --tlsv1.2 -o "$tgz" "https://registry.npmjs.org/select2/-/select2-4.0.9.tgz"
fi
echo "$select2_sha  $tgz" | sha256sum --check --status \
  || { echo "$tgz: SHA-256 differs from the pinned one" >&2; exit 1; }
mkdir "$work/select2"
tar -xzf "$tgz" -C "$work/select2" package/dist/css/select2.min.css package/dist/js/select2.min.js package/LICENSE.md

package="$work/package"
mkdir -p "$package/public"
cp hyscribe.ext.toml "$package/"
cp THIRD-PARTY-NOTICES templates.json "$package/public/"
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
(
  cd "$work/select2/package"
  sha256sum --check --quiet --strict "$here/select2.sha256"
  mkdir -p "$package/public/select2"
  while read -r _ file; do
    cp "$file" "$package/public/select2/$(basename "$file")"
  done < "$here/select2.sha256"
)

# 6. A reproducible zip: every file dated SOURCE_DATE_EPOCH, in a fixed order,
#    no folder entries and no extra attributes.
find "$package" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$id-$package_version.hyx"
rm -f "$hyx"
(cd "$package" && find . -type f | sed 's|^\./||' | LC_ALL=C sort | zip -q -X -D "$hyx" -@)
echo "$hyx"
