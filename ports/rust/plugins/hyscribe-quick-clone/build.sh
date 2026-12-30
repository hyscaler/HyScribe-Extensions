#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds HyScribe Quick Clone into its package, hyscribe-quick-clone-<version>.hyx:
# the manifest, the component built for wasm32-wasip2, the licence and, as
# public/, the original's readme.txt, its block editor script and its style
# from the verified wordpress.org archive. Prints the package's path.
# Needs the wasm32-wasip2 target, curl, unzip, zip and sha256sum:
#   rustup target add wasm32-wasip2
#   ports/rust/plugins/hyscribe-quick-clone/build.sh [out folder]   (target/packages by default)
# DUPLICATE_PAGE_ZIP=<file> reads the archive from there instead of downloading
# it; wordpress.org serves this version only as its current release.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=duplicate-page
id=hyscribe-quick-clone
version=4.5.9
sha=021efd37f011dbee266de4007fa12b4747f0aaa340049179cbad13518ac3e2d1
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
  RUSTFLAGS="--remap-path-prefix=$root=/hyscribe-extensions --remap-path-prefix=${CARGO_HOME:-$HOME/.cargo}=/cargo" \
  cargo build --quiet --release --locked --target wasm32-wasip2 \
  --manifest-path "$root/Cargo.toml" -p hyscribe-plugin-quick-clone >&2
target=${CARGO_TARGET_DIR:-$root/target}

zip="${DUPLICATE_PAGE_ZIP:-$work/$slug.zip}"
if [ -z "${DUPLICATE_PAGE_ZIP:-}" ]; then
  curl -fsSL --proto =https --tlsv1.2 -o "$zip" \
    "https://downloads.wordpress.org/plugin/$slug.zip"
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
cp "$target/wasm32-wasip2/release/hyscribe_plugin_quick_clone.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
mkdir -p "$package/public/js" "$package/public/css"
cp "$work/archive/$slug/readme.txt" "$package/public/"
cp "$work/archive/$slug/js/editor-script.js" "$package/public/js/"
cp "$work/archive/$slug/css/dp_gutenberg.css" "$package/public/css/"

mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$id-$version.hyx"
rm -f "$hyx"
# Every file dated SOURCE_DATE_EPOCH, 1980 by default, so two builds match.
find "$package" -exec touch -d "@${SOURCE_DATE_EPOCH:-315532800}" {} +
# No folder entries and no extra attributes: only the files.
(cd "$package" && TZ=UTC zip -q -X -D -r "$hyx" hyscribe.ext.toml extension.wasm LICENSE public)
echo "$hyx"
