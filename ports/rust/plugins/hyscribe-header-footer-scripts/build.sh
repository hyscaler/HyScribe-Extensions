#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds HyScribe Header Footer Scripts into its HyScribe package,
# hyscribe-header-footer-scripts-<package version>.hyx: the manifest, the component
# built for wasm32-wasip2, the licence and, as public/, the plugin's readme.txt
# from its verified wordpress.org archive. Prints the package's path. Needs
# the wasm32-wasip2 target, curl, unzip, zip and sha256sum:
#   rustup target add wasm32-wasip2
#   ports/rust/plugins/hyscribe-header-footer-scripts/build.sh [out folder]   (target/packages by default)
# HFS_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=header-and-footer-scripts
version=2.4.2
package_version=2.4.2-1
sha=c4f37294e57cfe3053a8513d37206fc39108b89afb8d7ef3f61328e1c551fe40
out=${1:-$root/target/packages}
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# A clean environment: the caller's flags, wrappers and coverage
# instrumentation are not the component's.
env -i PATH="$PATH" HOME="$HOME" TMPDIR="${TMPDIR:-/tmp}" \
  ${RUSTUP_HOME:+RUSTUP_HOME="$RUSTUP_HOME"} ${CARGO_HOME:+CARGO_HOME="$CARGO_HOME"} \
  ${RUSTUP_TOOLCHAIN:+RUSTUP_TOOLCHAIN="$RUSTUP_TOOLCHAIN"} \
  ${SOURCE_DATE_EPOCH:+SOURCE_DATE_EPOCH="$SOURCE_DATE_EPOCH"} \
  ${CARGO_TARGET_DIR:+CARGO_TARGET_DIR="$CARGO_TARGET_DIR"} \
  RUSTFLAGS="--remap-path-prefix=$(dirname "$root")/HyScribe=/hyscribe --remap-path-prefix=$root=/hyscribe-extensions --remap-path-prefix=${CARGO_HOME:-$HOME/.cargo}=/cargo" \
  cargo build --quiet --release --locked --target wasm32-wasip2 \
  --manifest-path "$root/Cargo.toml" -p hyscribe-plugin-header-footer-scripts >&2
target=${CARGO_TARGET_DIR:-$root/target}

zip="${HFS_ZIP:-$work/$slug.$version.zip}"
if [ -z "${HFS_ZIP:-}" ]; then
  curl -fsSL --proto =https --tlsv1.2 -o "$zip" \
    "https://downloads.wordpress.org/plugin/$slug.$version.zip"
fi
echo "$sha  $zip" | sha256sum --check --status \
  || { echo "$zip: SHA-256 differs from the pinned one" >&2; exit 1; }
# Only entries of the plugin's own folder.
if unzip -Z1 "$zip" | grep -qv "^$slug/"; then
  echo "$zip: an entry outside $slug/" >&2
  exit 1
fi
TZ=UTC unzip -q -d "$work/archive" "$zip"

package="$work/package"
mkdir -p "$package/public"
cp "$here/hyscribe.ext.toml" "$package/"
cp "$target/wasm32-wasip2/release/hyscribe_plugin_header_footer_scripts.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
cp "$work/archive/$slug/readme.txt" "$package/public/"

mkdir -p "$out"
hyx="$(cd "$out" && pwd)/hyscribe-header-footer-scripts-$package_version.hyx"
rm -f "$hyx"
# Every file dated SOURCE_DATE_EPOCH, 1980 by default, so two builds match.
find "$package" -exec touch -d "@${SOURCE_DATE_EPOCH:-315532800}" {} +
# No folder entries and no extra attributes: only the files.
(cd "$package" && TZ=UTC zip -q -X -D -r "$hyx" hyscribe.ext.toml extension.wasm LICENSE public)
echo "$hyx"
