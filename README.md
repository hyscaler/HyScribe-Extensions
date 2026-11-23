# HyScribe ports

Ports of WordPress themes and plugins to HyScribe's extension runtime. Each port is a Rust crate built into a WebAssembly component and packaged as a `.hyx` file, built and shipped separately from HyScribe: HyScribe's release binary carries no third-party theme or plugin.

ADR numbers in comments (ADR 0022, ADR 0023 and so on) are HyScribe's architecture decisions, in its `docs/adr/` folder.

## What it holds

- `hello-elementor/`: Hello Elementor 3.5.2 as a classic theme component (`hyscribe-theme-hello-elementor`): `functions.php`'s callbacks and its eleven templates as askama templates, its `version_compare()` port with 3,481 PHP cases, a fuzz target, the build script for its package and its write oracle

## Licence

AGPL-3.0-or-later (`LICENSE`), as every file's SPDX header states. Hello Elementor's own code is GPL-3.0-or-later, which allows the port's licence. HyScribe's extension SDK, which the ports build on, is Apache-2.0 OR MIT.

## Building

The ports depend on `hyscribe-sdk` by a path to a HyScribe checkout beside this repository (`../HyScribe/crates/hyscribe-sdk`) until the SDK is published; then the path becomes a version.

- Check and test natively, against the SDK's test host: `cargo test --workspace`
- Build Hello's package: `hello-elementor/build.sh [out folder]` (needs `rustup target add wasm32-wasip2`, curl, unzip, zip and sha256sum; prints the path of `hello-elementor-3.5.2.hyx`, under `target/packages/` by default; `HELLO_ZIP=<file>` reads the pinned archive from a file instead of downloading it)
- Install it into a HyScribe site with HyScribe's command line once it installs themes; its package is unpacked into `hyscribe/themes/hello-elementor/`
- Fuzz `version_compare()`: `cd hello-elementor/fuzz && cargo +nightly fuzz run version_compare`

## PHP oracles

The goldens come from PHP WordPress 7.1.3 with HyScribe's reference tooling:

- `version_compare()`: from `hello-elementor/`, `php reference/version-golden.php > tests/golden/version-compare.tsv`
- The version write: copy `hello-elementor/reference/writes/actions-hello.php` beside HyScribe's `reference/writes/actions.php`, run `reference/themes/pin.sh hello-elementor` there, start its PHP oracle over a fresh fixture database and run `reference/writes/golden.sh hello-version-missing hello-version-older`; the rows it records go to `hello-elementor/reference/writes/golden/`. A host test that checks the component's write against them waits for a harness here that runs a package against HyScribe

The head, footer and template tag goldens recorded with Hello active (`classic-head-hello-elementor.tsv`, `theme-tags-hello-elementor.tsv`) stay in HyScribe, which tests its host against them with a stand-in playing Hello's callbacks.
