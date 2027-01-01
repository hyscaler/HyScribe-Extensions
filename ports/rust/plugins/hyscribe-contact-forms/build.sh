#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds Contact Form 7's port into its HyScribe package,
# hyscribe-contact-forms-<version>.hyx: the manifest, the component built for
# wasm32-wasip2, the licence and, as public/, the plugin's front end files
# from its verified wordpress.org archive (its CSS, its front end scripts
# and the jQuery UI theme its date fallback uses, MIT with its notice), its
# compiled admin script and stylesheets and reCAPTCHA's front end script,
# each checked by its own SHA-256 too, and its readme.txt and license.txt. Prints the package's path. Needs the
# wasm32-wasip2 target, curl, unzip, zip and sha256sum:
#   rustup target add wasm32-wasip2
#   ports/rust/plugins/hyscribe-contact-forms/build.sh [out folder]   (target/packages by default)
# CF7_ZIP=<file> reads the archive from there instead of downloading it.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=contact-form-7
id=hyscribe-contact-forms
version=6.2.6
package_version=6.2.6-10
sha=888061ac9498860ea6576ef1f82548e2ecbf55bb8dfaa0631f16149605d1247a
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
  --manifest-path "$root/Cargo.toml" -p hyscribe-plugin-contact-forms >&2
target=${CARGO_TARGET_DIR:-$root/target}

zip="${CF7_ZIP:-$work/$slug.$version.zip}"
if [ -z "${CF7_ZIP:-}" ]; then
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
# The admin screens' compiled files, as 6.2.6 ships them.
(
  cd "$work/archive/$slug"
  sha256sum --check --status <<'SUMS'
764492a007864c285332ae11c68e258f6f38ab65755881ca7946fbda069fd808  admin/includes/js/index.js
581457c90694772df65dcc4d872f7cf6c48d12cf2757377e6964e242b65c3f40  admin/includes/css/styles.css
ecf69c547c8681674bb3ad8fbfcd373dae88ff39242bc217a79165cc7fee6e10  admin/includes/css/styles-rtl.css
bfa14457f20a557c708634290d33a1ddc72ed9f457ed015090e26c66630a5765  modules/recaptcha/index.js
SUMS
) || { echo "$zip: an admin or module file's SHA-256 differs from the pinned one" >&2; exit 1; }

package="$work/package"
mkdir -p "$package/public"
cp "$here/hyscribe.ext.toml" "$package/"
cp "$target/wasm32-wasip2/release/hyscribe_plugin_contact_forms.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
(
  cd "$work/archive/$slug"
  for file in readme.txt license.txt includes/css/styles.css includes/css/styles-rtl.css \
    includes/js/index.js includes/js/html5-fallback.js includes/swv/js/index.js \
    admin/includes/js/index.js admin/includes/css/styles.css admin/includes/css/styles-rtl.css \
    modules/recaptcha/index.js \
    $(find includes/js/jquery-ui -type f | sort); do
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
