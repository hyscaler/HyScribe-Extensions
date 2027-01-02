# Rust native extensions

Rules for coding agents working on extensions written for HyScribe itself, in Rust, with no WordPress original. None exist yet. Everything not stated here is the same as for ports: see [../../ports/rust/AGENTS.md](../../ports/rust/AGENTS.md) for the layout, prerequisites, commands, SDK path, fuzzing and test rules.

Step-by-step guides: [writing a plugin](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/rust/plugins.md) and [writing a theme](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/rust/themes.md).

## Differences from a port

- Folders are `native/rust/plugins/<id>` and `native/rust/themes/<id>`; the SDK is the workspace's, `hyscribe-sdk = { workspace = true }`, as in a port.
- No upstream archive: `build.sh` pins nothing to download, and the package holds only the manifest, the component, the licence and the extension's own assets.
- No `replaces`, no PHP oracle goldens unless the extension mimics WordPress behaviour; its tests are its own specification.
- The extension has its own version (semantic versioning) and its own licence in its manifest and `Cargo.toml`. The default is AGPL-3.0-or-later with the SPDX header on every source file.
- Naming is free of the `Drop-in port for` description, but keep `hyscribe-` ids and HyScaler as author for extensions this project ships.
- Add the crate to `members` and its `fuzz` folder to `exclude` in the root `Cargo.toml`.
