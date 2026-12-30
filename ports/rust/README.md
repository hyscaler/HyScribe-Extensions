# Rust ports

Ports of WordPress plugins and themes to HyScribe's extension runtime, each written in Rust, compiled to a WebAssembly component and packaged as a `.hyx` file. Each is a drop-in port: the original's options, tables, hooks and output stay as they were, so a site keeps working when it switches.

Step-by-step guides: [writing a plugin](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/rust/plugins.md) and [writing a theme](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/rust/themes.md).

Agents should read [AGENTS.md](AGENTS.md). The repository overview is [../../README.md](../../README.md).

## Layout

- `plugins/<id>`: plugin ports. The id is `hyscribe-<function>`, named for what the plugin does, and the crate is `hyscribe-plugin-<function>`.
- `themes/<slug>`: theme ports, crate `hyscribe-theme-<slug>`.
- Each crate holds its manifest `hyscribe.ext.toml`, a `build.sh`, `src/`, `tests/` with golden files, `reference/` with the scripts that record those goldens from PHP WordPress, a `fuzz/` crate and its own README and changelog.

## Getting started

1. Install the target: `rustup target add wasm32-wasip2`. Packaging also needs curl, unzip, zip and sha256sum.
2. Put a HyScribe checkout beside this repository, as `../HyScribe`. The SDK is a path dependency until it is published, reached through the link `deps/HyScribe` the repository carries.
3. Run the tests: `cargo test --workspace --locked`.
4. Lint: `cargo clippy --workspace --all-targets --locked -- -D warnings`.
5. Build a package: `ports/rust/plugins/hyscribe-redirects/build.sh`. It downloads the pinned upstream archive, builds the component and prints the path of the `.hyx` file.

## Rules in short

- Name: id `hyscribe-<function>`, display name "HyScribe <function>", author HyScaler.
- Licence: only code that is GPL-2.0-or-later, a later GPL or compatible is ported. Every source file carries `SPDX-License-Identifier: AGPL-3.0-or-later`.
- The upstream archive is pinned by version and SHA-256 in `build.sh`.
- No `unsafe` code. Every parser of untrusted input has a fuzz target. Every change ships with tests, checked against PHP where behaviour is claimed.

## Adding a port

Copy the closest port, rename it, pin the upstream archive, add the crate to `members` and its `fuzz` folder to `exclude` in the root `Cargo.toml`, and write the code with its goldens and tests. [AGENTS.md](AGENTS.md) has the full list of steps.
