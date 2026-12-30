# Rust ports

Rules for coding agents working on ports of WordPress plugins and themes written in Rust. People should read [README.md](README.md). The repository-wide overview is [../../README.md](../../README.md).

Step-by-step guides: [writing a plugin](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/rust/plugins.md) and [writing a theme](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/rust/themes.md).

## Layout

- One crate per extension: `ports/rust/plugins/<id>` or `ports/rust/themes/<id>`, a member of the root workspace.
- Plugin id and folder: `hyscribe-<function>`, crate `hyscribe-plugin-<function>`. Theme folder: the theme's slug, crate `hyscribe-theme-<slug>`.
- Inside a crate: `Cargo.toml` (header comment names the original, its version, the archive's SHA-256 and its licence statements), `hyscribe.ext.toml` (manifest), `build.sh`, `src/`, `tests/` (with `tests/golden/`), `reference/` (scripts that record the PHP oracle's goldens), `fuzz/`, `README.md`, `CHANGELOG.md`.
- `fuzz/` is its own crate (`<crate>-fuzz`), listed in the root `exclude`, never in `members`.
- The SDK is the workspace's dependency, a HyScribe checkout beside this repository reached through the committed link `deps/HyScribe` (to `../../HyScribe`): `hyscribe-sdk = { workspace = true }` in a crate, `hyscribe-sdk = { path = "../../../../../deps/HyScribe/crates/hyscribe-sdk" }` from `fuzz/`, which is its own workspace. A theme adds `features = ["theme"]`. Never point a path at `../HyScribe` itself: a path outside the workspace's folder is hashed whole into the crate's metadata, and the package then changes with the folder it is built in.

## Prerequisites

- `rustup target add wasm32-wasip2`
- curl, unzip, zip and sha256sum for `build.sh`
- Nightly and `cargo-fuzz` only to run fuzz targets

## Commands

- Test natively against the SDK's test host: `cargo test --workspace --locked`
- Lint: `cargo clippy --workspace --all-targets --locked -- -D warnings`
- Component: `cargo build --release --locked --target wasm32-wasip2 -p <crate>`
- Package: `ports/rust/plugins/<id>/build.sh [out folder]` prints the path of `<id>-<version>.hyx` (default folder `target/packages`). It downloads the pinned upstream archive; an `*_ZIP` variable named in the script's header reads a local file instead.
- Fuzz: `cargo +nightly fuzz run <target>` inside the crate's folder

`build.sh` builds in a clean environment with `--remap-path-prefix` for the repository root and the cargo home, and the SDK sits inside the workspace's folder through `deps/HyScribe`, so a package is the same bytes wherever it is built. Keep both when copying a script.

## Rules

- Id `hyscribe-<function>`, display name `HyScribe <function>`, author HyScaler. Description starts with `Drop-in port for <original>.`
- Keep what sites depend on under the original's names: `replaces`, option names, table names, hook names, shortcodes.
- Port only code that is GPL-2.0-or-later (a readme or header that says "GPLv2 or later" counts), a later GPL, or compatible with AGPL-3.0-or-later. Never GPL-2.0-only by every statement, unlicensed or non-free code. Record each licence statement and what is packaged or left out in the crate's `Cargo.toml` header.
- Every source file starts with `// SPDX-License-Identifier: AGPL-3.0-or-later` (`#` in scripts and TOML).
- Pin the upstream archive by version and SHA-256 in `build.sh`; check it, and refuse an entry outside the plugin's own folder.
- No `unsafe` (the SDK's export macros are the only exception), no string-built SQL.
- Every parser of untrusted input gets a fuzz target.
- Behaviour claims are checked against PHP: record goldens with a `reference/` script and test against them.
- Every change ships with tests in the same commit.
- Prose has no em or en dashes and no double hyphens.

## Adding a port

1. Copy the closest existing port as the pattern (`plugins/hyscribe-redirects` for a plugin, `themes/hello-elementor` for a theme).
2. Rename the crate, the manifest `id`, `name`, `replaces` and `version`, and set the upstream version, SHA-256 and licence notes.
3. Add the crate to `members` and its `fuzz` folder to `exclude` in the root `Cargo.toml`, keeping both lists sorted.
4. Write the code, goldens, tests and fuzz targets; update `Cargo.lock` with `cargo build --locked` failing first, then `cargo update -p <crate>` only for the new crate.
5. Add `build.sh` and run it twice to check the package is identical.
6. Add the crate's `README.md` and `CHANGELOG.md`, and its entry in the root `README.md`.
7. Run the test, clippy and wasm build commands above.
