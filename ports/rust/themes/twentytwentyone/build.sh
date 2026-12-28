#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds Twenty Twenty-One's port into its HyScribe package,
# twentytwentyone-<package version>.hyx: the manifest, the component built for
# wasm32-wasip2, the licence and, as public/, the theme's own files from
# its verified wordpress.org archive (not its PHP, its Sass sources or its
# npm build files, which are not served). Prints the
# package's path. Needs the wasm32-wasip2 target, curl, unzip, zip and
# sha256sum:
#   rustup target add wasm32-wasip2
#   ports/rust/themes/twentytwentyone/build.sh [out folder]   (target/packages by default)
# TT1_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=twentytwentyone
version=2.9
release=$(sed -n 's/^version = "\(.*\)"$/\1/p' "$here/hyscribe.ext.toml")
sha=51d4ac1dcaef18b0e35a1a313bce8115d3aa4ff315bb1143f95c223c38817d8b
out=${1:-$root/target/packages}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# A clean environment: the caller's flags, wrappers and coverage
# instrumentation are not the component's.
env -i PATH="$PATH" HOME="$HOME" TMPDIR="${TMPDIR:-/tmp}" \
  ${RUSTUP_HOME:+RUSTUP_HOME="$RUSTUP_HOME"} ${CARGO_HOME:+CARGO_HOME="$CARGO_HOME"} \
  ${RUSTUP_TOOLCHAIN:+RUSTUP_TOOLCHAIN="$RUSTUP_TOOLCHAIN"} \
  ${SOURCE_DATE_EPOCH:+SOURCE_DATE_EPOCH="$SOURCE_DATE_EPOCH"} \
  RUSTFLAGS="--remap-path-prefix=$(dirname "$root")/HyScribe=/hyscribe --remap-path-prefix=$root=/hyscribe-extensions --remap-path-prefix=${CARGO_HOME:-$HOME/.cargo}=/cargo" \
  cargo build --quiet --release --locked --target wasm32-wasip2 \
  --manifest-path "$root/Cargo.toml" --target-dir "$root/target" \
  -p hyscribe-theme-twentytwentyone >&2

zip="${TT1_ZIP:-$work/$slug.$version.zip}"
if [ -z "${TT1_ZIP:-}" ]; then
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
cp "$root/target/wasm32-wasip2/release/hyscribe_theme_twentytwentyone.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
(
  cd "$work/archive/$slug"
  find . -type f ! -name '*.php' ! -path './assets/sass/*' \
    ! -name package.json ! -name package-lock.json ! -name postcss.config.js \
    | sort | while read -r file; do
      mkdir -p "$package/public/$(dirname "$file")"
      cp "$file" "$package/public/$file"
    done
)

mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$slug-$release.hyx"
rm -f "$hyx"
# Every file dated SOURCE_DATE_EPOCH, 1980 by default, so two builds match.
find "$package" -exec touch -d "@${SOURCE_DATE_EPOCH:-315532800}" {} +
# No folder entries and no extra attributes: only the files.
(cd "$package" && TZ=UTC zip -q -X -D -r "$hyx" hyscribe.ext.toml extension.wasm LICENSE public)
echo "$hyx"
