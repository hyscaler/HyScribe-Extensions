#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds Contact Form CFDB7's port into its HyScribe package,
# hyscribe-form-entries-<package version>.hyx: the manifest, the component built for
# wasm32-wasip2, the licence and, as public/, the plugin's admin stylesheet
# and readme.txt from its verified wordpress.org archive. Prints the
# package's path. Needs the wasm32-wasip2 target, curl, unzip, zip and
# sha256sum:
#   rustup target add wasm32-wasip2
#   ports/rust/plugins/hyscribe-form-entries/build.sh [out folder]   (target/packages by default)
# CFDB7_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=contact-form-cfdb7
id=hyscribe-form-entries
version=1.4.5
package_version=1.4.5-3
sha=8813b83b2045b6e7570f89c83ed086097c89d016f275a82e17a4817900892060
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
  --manifest-path "$root/Cargo.toml" -p hyscribe-plugin-form-entries >&2
target=${CARGO_TARGET_DIR:-$root/target}

zip="${CFDB7_ZIP:-$work/$slug.$version.zip}"
if [ -z "${CFDB7_ZIP:-}" ]; then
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
mkdir -p "$package/public/css"
cp "$here/hyscribe.ext.toml" "$package/"
cp "$target/wasm32-wasip2/release/hyscribe_plugin_form_entries.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
cp "$work/archive/$slug/readme.txt" "$package/public/readme.txt"
cp "$work/archive/$slug/css/admin-style.css" "$package/public/css/admin-style.css"

mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$id-$package_version.hyx"
rm -f "$hyx"
# Every file dated SOURCE_DATE_EPOCH, 1980 by default, so two builds match.
find "$package" -exec touch -d "@${SOURCE_DATE_EPOCH:-315532800}" {} +
# No folder entries and no extra attributes: only the files.
(cd "$package" && TZ=UTC zip -q -X -D -r "$hyx" hyscribe.ext.toml extension.wasm LICENSE public)
echo "$hyx"
