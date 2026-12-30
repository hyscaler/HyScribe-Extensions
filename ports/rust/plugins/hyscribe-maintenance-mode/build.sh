#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds Maintenance's port into its HyScribe package,
# hyscribe-maintenance-mode-<version>.hyx: the manifest, the component built for
# wasm32-wasip2, the licence, the original's licence notices (public/NOTICE.txt, the
# comment at the top of maintenance.php) and, as public/, the files the
# maintenance page loads from its verified wordpress.org archive (its CSS,
# its script and its sample background) with its readme.txt. Prints the
# package's path. Needs the wasm32-wasip2 target, curl, unzip, zip and
# sha256sum:
#   rustup target add wasm32-wasip2
#   ports/rust/plugins/hyscribe-maintenance-mode/build.sh [out folder]   (target/packages by default)
# MAINTENANCE_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=maintenance
id=hyscribe-maintenance-mode
version=4.33
sha=0a348e121d34cb2e1077a43296e024d3f6cc07b6b48b764ab48a7b218c0934e4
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
  --manifest-path "$root/Cargo.toml" -p hyscribe-plugin-maintenance-mode >&2
target=${CARGO_TARGET_DIR:-$root/target}

zip="${MAINTENANCE_ZIP:-$work/$slug.$version.zip}"
if [ -z "${MAINTENANCE_ZIP:-}" ]; then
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
cp "$target/wasm32-wasip2/release/hyscribe_plugin_maintenance_mode.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
# The comment block of maintenance.php: the plugin's name, version and licence notice.
sed -n '/^\/\*/,/^\*\//p' "$work/archive/$slug/maintenance.php" | sed '1d;$d' > "$package/public/NOTICE.txt"
(
  cd "$work/archive/$slug"
  for file in readme.txt frontend/css/style.css frontend/js/frontend.js img/mt-sample-background.jpg; do
    mkdir -p "$package/public/$(dirname "$file")"
    cp "$file" "$package/public/$file"
  done
)

mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$id-$version.hyx"
rm -f "$hyx"
# Every file dated SOURCE_DATE_EPOCH, 1980 by default, so two builds match.
find "$package" -exec touch -d "@${SOURCE_DATE_EPOCH:-315532800}" {} +
# No folder entries and no extra attributes: only the files.
(cd "$package" && TZ=UTC zip -q -X -D -r "$hyx" hyscribe.ext.toml extension.wasm LICENSE public)
echo "$hyx"
