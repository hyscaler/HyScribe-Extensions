#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds Hello Elementor's port into its HyScribe package,
# hello-elementor-<package version>.hyx: the manifest, the component built for
# wasm32-wasip2, the licence and, as public/, the theme's own files from
# its verified wordpress.org archive (not its PHP, its bundled libraries or
# its admin page's images and bundles, which are not served). Prints the
# package's path. Needs the wasm32-wasip2 target, curl, unzip, zip and
# sha256sum:
#   rustup target add wasm32-wasip2
#   ports/rust/themes/hello-elementor/build.sh [out folder]   (target/packages by default)
# HELLO_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=hello-elementor
version=3.5.2
release=$(sed -n 's/^version = "\(.*\)"$/\1/p' "$here/hyscribe.ext.toml")
sha=f3f8b0f8503c46af264bfe5a1079836ee9d8eb18c34ddef47ed7b053e2b1d4c8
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
  -p hyscribe-theme-hello-elementor >&2

zip="${HELLO_ZIP:-$work/$slug.$version.zip}"
if [ -z "${HELLO_ZIP:-}" ]; then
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
cp "$root/target/wasm32-wasip2/release/hyscribe_theme_hello_elementor.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
(
  cd "$work/archive/$slug"
  find . -type f ! -name '*.php' \
    ! -path './vendor/*' ! -path './assets/images/*' \
    ! -path './assets/js/271.js' ! -path './assets/js/hello-conversion-banner.js' \
    ! -path './assets/js/hello-elementor-settings.js' ! -path './assets/js/hello-elementor-topbar.js' \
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
