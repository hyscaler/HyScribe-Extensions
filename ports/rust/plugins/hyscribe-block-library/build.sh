#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds Spectra Legacy's port into its HyScribe package, hyscribe-block-library-<version>.hyx:
# the manifest, the component built for wasm32-wasip2, the licence, the
# third party notices (public/THIRD-PARTY-NOTICES) and, as public/, the files of public.sha256 from the
# verified wordpress.org archive, each checked against its SHA-256 there
# (the blocks' stylesheet). Prints the package's path.
# Needs the wasm32-wasip2 target, curl, unzip, zip and sha256sum:
#   rustup target add wasm32-wasip2
#   ports/rust/plugins/hyscribe-block-library/build.sh [out folder]   (target/packages by default)
# SPECTRA_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=ultimate-addons-for-gutenberg
id=hyscribe-block-library
version=2.20.7
package_version=2.20.7-1
sha=9b4d17e74c45d654171c9c485c0fadf0c8d3488819ac4ac951f9959dce098820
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
  --manifest-path "$root/Cargo.toml" -p hyscribe-plugin-block-library >&2
target=${CARGO_TARGET_DIR:-$root/target}

zip="${SPECTRA_ZIP:-$work/$slug.$version.zip}"
if [ -z "${SPECTRA_ZIP:-}" ]; then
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
cp "$here/THIRD-PARTY-NOTICES" "$package/public/"
cp "$target/wasm32-wasip2/release/hyscribe_plugin_block_library.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
(
  cd "$work/archive/$slug"
  sha256sum --check --quiet --strict "$here/public.sha256"
  while read -r _ file; do
    mkdir -p "$package/public/$(dirname "$file")"
    cp "$file" "$package/public/$file"
  done < "$here/public.sha256"
)

mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$id-$package_version.hyx"
rm -f "$hyx"
# Every file dated SOURCE_DATE_EPOCH, 1980 by default, so two builds match.
find "$package" -exec touch -d "@${SOURCE_DATE_EPOCH:-315532800}" {} +
# No folder entries and no extra attributes: only the files.
(cd "$package" && TZ=UTC zip -q -X -D -r "$hyx" hyscribe.ext.toml extension.wasm LICENSE public)
echo "$hyx"
