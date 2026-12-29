# Go ports

Rules for coding agents working on ports of WordPress plugins written in Go. People should read [README.md](README.md). The repository-wide overview is [../../README.md](../../README.md).

Step-by-step guide: [writing a plugin in Go](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/go/plugins.md), at the tag of the SDK the port is built for.

## Layout

- One Go module per extension: `ports/go/plugins/<id>` or `ports/go/themes/<slug>`, module path `<id>`.
- Plugin id and folder: `hyscribe-<function>`.
- Theme id and folder: the WordPress theme's slug. A theme's bindings and component use the theme world, `--world hyscribe:sdk/theme`.
- Inside a module: `go.mod` with the `tool go.bytecodealliance.org/cmd/wit-bindgen-go` line, `hyscribe.ext.toml` (manifest), `build.sh`, `main.go` (callbacks and registration), `hs/` (the helper layer over the bindings, with `cabi_realloc`), the plugin's logic in a package of its own that imports nothing generated so that native `go test` runs it, `tests/golden/`, `reference/` (scripts that record the PHP oracle's goldens), `public.sha256` (the original's files the package ships), `THIRD-PARTY-NOTICES`, `README.md`, `CHANGELOG.md`.
- `build.sh` writes `wit/` (the SDK's WIT from the pinned tag, with `set-404` renamed to `set-not-found`, which wasm-tools refuses) and `internal/` (the bindings); both are ignored by git.

## Prerequisites

- Go 1.26, TinyGo 0.45, wasm-tools 1.264
- git, curl, unzip, zip and sha256sum for `build.sh`
- `HYSCRIBE_SRC` set to a HyScribe checkout that has the SDK's tag

## Commands

Inside a port's folder:

- Test the plugin's logic natively, with its goldens: `go test -cover ./gt/` (the package name is the port's)
- Fuzz: `go test -run=^$ -fuzz=^FuzzDecodeJSON$ -fuzztime=3m ./gt/` (and each other `Fuzz*` target)
- Vet and format, after one `build.sh` run so the bindings exist: `go vet ./...` and `gofmt -l . | grep -v ^internal/` (prints nothing)
- Package: `HYSCRIBE_SRC=<checkout> ./build.sh [out folder]` prints the path of `<id>-<version>.hyx` (default folder `target/packages` at the repository root). It downloads the pinned upstream archive; an `*_ZIP` variable named in the script's header reads a local file instead
- Check the component: `wasm-tools component wit extension.wasm` (unpacked from the package) lists only `hyscribe:sdk` imports and no `wasi`

`build.sh` builds with `TZ=UTC` and `SOURCE_DATE_EPOCH` (a fixed default), dates every file with it and zips them in a sorted order, so a package is the same bytes wherever it is built. Run it twice and compare the SHA-256 when changing it.

## Rules

- Id `hyscribe-<function>`, display name `HyScribe <function>`, author HyScaler. Description starts with `Drop-in port for <original>.`
- Keep what sites depend on under the original's names: `replaces`, option names, hook names, shortcodes, block names.
- Port only code that is GPL-2.0-or-later (a readme or header that says "GPLv2 or later" counts), a later GPL, or compatible with AGPL-3.0-or-later. Record each licence statement and what is packaged or left out in the port's README and `THIRD-PARTY-NOTICES`.
- Every source file starts with `// SPDX-License-Identifier: AGPL-3.0-or-later` (`#` in scripts and TOML). The one exception is a port of a GPL-3.0-only original, which is GPL-3.0-only throughout, as GPL-3.0-only code cannot become AGPL. Helpers copied into such a port from the AGPL ports are also licensed GPL-3.0-only there by their copyright holder, and stay AGPL-3.0-or-later in the other ports; the port's README says so.
- Build for `-target=wasm-unknown`: no WASI imports, no `os`, files, clocks or sockets; the host's interfaces give what a plugin needs. `fmt`, `encoding/json` and `reflect` are avoided for size.
- Register every hook in `init` and decide per request inside the callback: `init` runs once at load, and a fresh instance serves each request.
- Every parser of untrusted input gets a fuzz target.
- Behaviour claims are checked against PHP: record goldens with a `reference/` script and test every row in `go test`.
- Prose has no em or en dashes and no double hyphens.

## Adding a port

1. Copy `plugins/hyscribe-gtranslate` as the pattern, keeping `hs/`, `main.go`'s shape and `build.sh`.
2. Rename the module, the manifest `id`, `name`, `replaces` and `version`, and set the upstream version, SHA-256, the SDK's tag and its WIT's SHA-256 in `build.sh`.
3. Write the logic in its own package with goldens, tests and fuzz targets; wire it in `main.go`.
4. Run `build.sh` twice and compare the packages.
5. Add the port's `README.md` and `CHANGELOG.md`, and its entry in the root `README.md`.
