#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds WPForms Lite's port into its HyScribe package,
# hyscribe-form-builder-<version>.hyx: the manifest, the component built for
# wasm32-wasip2, the licence and, as public/, the plugin's front end files
# from its verified wordpress.org archive (its CSS, its front end scripts
# and the jQuery UI theme its date fallback uses, MIT with its notice) and
# its readme.txt. Prints the package's path. Needs the
# wasm32-wasip2 target, curl, unzip, zip and sha256sum:
#   rustup target add wasm32-wasip2
#   ports/rust/plugins/hyscribe-form-builder/build.sh [out folder]   (target/packages by default)
# WPFORMS_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=wpforms-lite
id=hyscribe-form-builder
version=2.0.6
package_version=2.0.6
sha=09b7c7f69cbd46fbcd53614284e7db61e82027120f76ec308af4bfa18b6eed76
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
  --manifest-path "$root/Cargo.toml" -p hyscribe-plugin-form-builder >&2
target=${CARGO_TARGET_DIR:-$root/target}

zip="${WPFORMS_ZIP:-$work/$slug.$version.zip}"
if [ -z "${WPFORMS_ZIP:-}" ]; then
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
cp "$target/wasm32-wasip2/release/hyscribe_plugin_form_builder.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
(
  cd "$work/archive/$slug"
  for file in readme.txt assets/css/frontend/wpforms-no-styles.min.css \
    assets/css/frontend/classic/wpforms-base.min.css assets/css/frontend/classic/wpforms-full.min.css \
    assets/css/frontend/modern/wpforms-base.min.css assets/css/frontend/modern/wpforms-full.min.css \
    assets/images/submit-spin.svg; do
    mkdir -p "$package/public/$(dirname "$file")"
    cp "$file" "$package/public/$file"
  done
)

mkdir -p "$out"
hyx="$(cd "$out" && pwd)/$id-$package_version.hyx"
rm -f "$hyx"
# Every file dated SOURCE_DATE_EPOCH, 1980 by default, so two builds match.
find "$package" -exec touch -d "@${SOURCE_DATE_EPOCH:-315532800}" {} +
# No folder entries and no extra attributes: only the files.
(cd "$package" && TZ=UTC zip -q -X -D -r "$hyx" hyscribe.ext.toml extension.wasm LICENSE public)
echo "$hyx"
