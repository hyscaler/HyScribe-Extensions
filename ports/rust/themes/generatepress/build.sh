#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds GeneratePress's port into its HyScribe package,
# generatepress-<package version>.hyx: the manifest, the component built for
# wasm32-wasip2, the licence and, as public/, the theme's own files from
# its verified wordpress.org archive (not its PHP, nor the Customizer's,
# the dashboard's and the block editor's scripts and styles, which are not
# served). Prints the package's path. Needs the wasm32-wasip2 target, curl, unzip, zip and
# sha256sum:
#   rustup target add wasm32-wasip2
#   ports/rust/themes/generatepress/build.sh [out folder]   (target/packages by default)
# GP_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=generatepress
version=3.6.1
release=$(sed -n 's/^version = "\(.*\)"$/\1/p' "$here/hyscribe.ext.toml")
sha=5c3b4ab2e7c37a665fec001a049edf9977b073cb77f1bfd25c0fc7373b7deec7
out=${1:-$root/target/packages}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# A clean environment: the caller's flags, wrappers and coverage
# instrumentation are not the component's.
env -i PATH="$PATH" HOME="$HOME" TMPDIR="${TMPDIR:-/tmp}" \
  ${RUSTUP_HOME:+RUSTUP_HOME="$RUSTUP_HOME"} ${CARGO_HOME:+CARGO_HOME="$CARGO_HOME"} \
  ${RUSTUP_TOOLCHAIN:+RUSTUP_TOOLCHAIN="$RUSTUP_TOOLCHAIN"} \
  ${SOURCE_DATE_EPOCH:+SOURCE_DATE_EPOCH="$SOURCE_DATE_EPOCH"} \
  RUSTFLAGS="--remap-path-prefix=$root=/hyscribe-extensions --remap-path-prefix=${CARGO_HOME:-$HOME/.cargo}=/cargo" \
  cargo build --quiet --release --locked --target wasm32-wasip2 \
  --manifest-path "$root/Cargo.toml" --target-dir "$root/target" \
  -p hyscribe-theme-generatepress >&2

zip="${GP_ZIP:-$work/$slug.$version.zip}"
if [ -z "${GP_ZIP:-}" ]; then
  curl -fsSL --proto =https --tlsv1.2 -o "$zip" \
    "https://downloads.wordpress.org/theme/$slug.$version.zip"
fi
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
# Only entries of the theme's own folder.
if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
  echo "$zip: an entry outside $slug/" >&2
  exit 1
fi
TZ=UTC unzip -q -d "$work/archive" "$zip"

package="$work/package"
mkdir -p "$package/public"
cp "$here/hyscribe.ext.toml" "$package/"
cp "$root/target/wasm32-wasip2/release/hyscribe_theme_generatepress.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
(
  cd "$work/archive/$slug"
  find . -type f ! -name '*.php' ! -path './inc/*' \
    ! -path './assets/dist/customizer.js' ! -path './assets/dist/dashboard.js' \
    ! -path './assets/dist/style-customizer.css' ! -path './assets/dist/style-dashboard.css' \
    ! -path './assets/dist/block-editor.js' \
    ! \( -path './assets/css/admin/*' ! -name block-editor.css ! -name editor-typography.css \) \
    | sort | while read -r file; do
      mkdir -p "$package/public/$(dirname "$file")"
      cp "$file" "$package/public/$file"
    done
)

mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$slug-$release.hyx"
rm -f "$hyx"
# SOURCE_DATE_EPOCH dates every entry, so two builds give the same bytes.
if [ -n "${SOURCE_DATE_EPOCH:-}" ]; then
  stamp=$(TZ=UTC date -d "@$SOURCE_DATE_EPOCH" +%Y%m%d%H%M.%S)
  find "$package" -type f -exec env TZ=UTC touch -t "$stamp" {} +
fi
# No folder entries and no extra attributes: only the files.
(cd "$package" && TZ=UTC zip -q -X -D -r "$hyx" hyscribe.ext.toml extension.wasm LICENSE public)
echo "$hyx"
