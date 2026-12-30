#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Builds WooCommerce's port into its HyScribe package,
# hyscribe-commerce-<version>.hyx: the manifest, the component built for
# wasm32-wasip2, the licence and, as public/, the plugin's readme.txt and
# license.txt from its verified wordpress.org archive. Prints the package's
# path. Needs the wasm32-wasip2 target, curl, unzip, zip and sha256sum:
#   rustup target add wasm32-wasip2
#   ports/rust/plugins/hyscribe-commerce/build.sh [out folder]   (target/packages by default)
# WC_ZIP=<file> reads the archive from there instead of downloading it.
# First it writes hyscribe.ext.toml from extension.toml and the grants.toml
# of this crate and each under crates/, and src/callbacks.rs from their
# callbacks.list files:
#   build.sh manifest | callbacks   prints one of them, writing nothing
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../../.." && pwd)
slug=woocommerce
id=hyscribe-commerce
version=11.3.2
sha=fc14c4f29b37ce23074bddd243784dcffdd4f991cfe87c24c2a5ff3278881455

# The grants.toml files merged: each table's arrays joined in crate order
# without repeats, a value that is not an array taken from the last crate.
manifest() {
  echo '# SPDX-License-Identifier: AGPL-3.0-or-later'
  echo '# Written by build.sh from extension.toml and crates/*/grants.toml: edit those.'
  sed 1,3d "$here/extension.toml"
  awk '
    /^[[:space:]]*(#|$)/ { next }
    /^\[/ { table = $0; if (!(table in seen)) { seen[table] = 1; tables[++t] = table }; next }
    {
      key = $1; id = table SUBSEP key
      if (!(id in keyed)) { keyed[id] = 1; keys[table, ++k[table]] = key }
      rest = $0; sub(/^[^=]*=[[:space:]]*/, "", rest)
      if (rest !~ /^\[/) { value[id] = rest; next }
      while (match(rest, /"[^"]*"/)) {
        item = substr(rest, RSTART, RLENGTH); rest = substr(rest, RSTART + RLENGTH)
        if (!((id, item) in has)) { has[id, item] = 1; items[id] = items[id] (items[id] == "" ? "" : ", ") item }
        array[id] = 1
      }
      if (!(id in array)) { array[id] = 1; items[id] = items[id] }
    }
    END {
      for (i = 1; i <= t; i++) {
        print ""; print tables[i]
        for (j = 1; j <= k[tables[i]]; j++) {
          key = keys[tables[i], j]; id = tables[i] SUBSEP key
          if (id in value) print key " = " value[id]; else print key " = [" items[id] "]"
        }
      }
    }' "$here"/grants.toml "$here"/crates/*/grants.toml
}

# Every crate's callbacks, numbered in crate order, this one's first: a
# callbacks.list line is a callback's name and the function that runs it.
callbacks() {
  echo '// SPDX-License-Identifier: AGPL-3.0-or-later'
  echo '// Written by build.sh from the callbacks.list files: edit those.'
  echo
  echo '//! The plugin'"'"'s callbacks, numbered.'
  echo
  lines=$(cat "$here"/callbacks.list "$here"/crates/*/callbacks.list 2>/dev/null | grep -v '^[[:space:]]*\(#\|$\)' || true)
  echo 'use alloc::string::String;'
  echo 'use alloc::vec::Vec;'
  echo
  echo 'use hyscribe_sdk::Value;'
  echo
  if [ -z "$lines" ]; then
    echo '/// Runs callback `number` with its arguments: there are none yet.'
    echo 'pub fn invoke(_number: u32, _args: Vec<Value>) -> Result<Value, String> {'
    echo '    Err("no such callback".into())'
    echo '}'
    return
  fi
  n=$(printf '%s\n' "$lines" | wc -l | tr -d ' ')
  printf '%s\n' "$lines" | awk '{ print "/// `" $2 "`."; print "pub const " toupper($1) ": u32 = " NR - 1 ";" }'
  echo
  echo '/// The callbacks'"'"' names, by number.'
  echo "pub const NAMES: [&str; $n] = ["
  printf '%s\n' "$lines" | awk '{ print "    \"" $1 "\"," }'
  echo '];'
  echo
  echo "type Callback = fn(Vec<Value>) -> Result<Value, String>;"
  echo
  echo "const TABLE: [Callback; $n] = ["
  printf '%s\n' "$lines" | awk '{ print "    " $2 "," }'
  echo '];'
  echo
  echo '/// Runs callback `number` with its arguments.'
  echo 'pub fn invoke(number: u32, args: Vec<Value>) -> Result<Value, String> {'
  echo '    let call = usize::try_from(number).ok().and_then(|number| TABLE.get(number));'
  echo '    call.map_or_else(|| Err("no such callback".into()), |call| call(args))'
  echo '}'
}

case "${1:-}" in
  manifest) manifest; exit ;;
  callbacks) callbacks; exit ;;
esac
manifest > "$here/hyscribe.ext.toml"
callbacks > "$here/src/callbacks.rs"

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
  --manifest-path "$root/Cargo.toml" -p hyscribe-plugin-commerce >&2
target=${CARGO_TARGET_DIR:-$root/target}

zip="${WC_ZIP:-$work/$slug.$version.zip}"
if [ -z "${WC_ZIP:-}" ]; then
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
cp "$target/wasm32-wasip2/release/hyscribe_plugin_commerce.wasm" "$package/extension.wasm"
cp "$root/LICENSE" "$package/LICENSE"
(
  cd "$work/archive/$slug"
  for file in readme.txt license.txt; do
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
