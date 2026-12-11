# Writing extensions

An extension is a HyScribe plugin or theme: a WebAssembly component that runs sandboxed in HyScribe, packaged as a `.hyx` file. Every extension talks to HyScribe through one interface, the [SDK's WIT package](https://github.com/hyscaler/HyScribe/blob/development/crates/hyscribe-ext/wit/sdk.wit), so any language that builds a WebAssembly component can write one.

The full guides live in the HyScribe repository, beside the SDK they describe, so they change together with it. This page points to them and says where an extension goes in this repository.

## Guides by language

| Language | Plugins | Themes | In this repository |
| --- | --- | --- | --- |
| Rust | [Writing a plugin in Rust](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/rust/plugins.md) | [Writing a theme in Rust](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/rust/themes.md) | [ports/rust](../ports/rust/README.md), [native/rust](../native/rust/README.md) |
| Ruby | [Writing a plugin in Ruby](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/ruby/plugins.md) | [Themes in Ruby](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/ruby/plugins.md#17-themes-in-ruby) | no extensions yet |
| C and C++ | [Writing a plugin in C](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/c/plugins.md) | [Themes in C](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/c/plugins.md#17-themes-in-c) | no extensions yet |
| JavaScript and TypeScript | [Writing a plugin in JavaScript](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/javascript/plugins.md) | [Themes in JavaScript](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/javascript/plugins.md#20-themes-in-javascript) | no extensions yet |
| Go | [Writing a plugin in Go](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/go/plugins.md) | [Themes in Go](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/go/plugins.md#themes-in-go) | no extensions yet |
| PHP | [Writing a plugin in PHP](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/php/plugins.md) | [Themes in PHP](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/php/plugins.md#themes-in-php) | no extensions yet |
| C# (experimental) | [Writing a plugin in C#](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/csharp/plugins.md) | [Themes in C#](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/csharp/plugins.md#themes-in-c) | no extensions yet |
| Python (experimental) | [Writing a plugin in Python](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/python/plugins.md) | [Themes in Python](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/python/plugins.md#themes-in-python) | no extensions yet |

The [index in HyScribe](https://github.com/hyscaler/HyScribe/blob/development/docs/extensions/README.md) lists every language with a guide. A language gets a row here when its guide is published.

## Where an extension goes

- `ports/<language>/plugins/<id>` and `ports/<language>/themes/<id>`: ports of WordPress plugins and themes
- `native/<language>/plugins/<id>` and `native/<language>/themes/<id>`: extensions written for HyScribe, with no WordPress original

Each language folder has a `README.md` with the commands to build, test and package its extensions, and an `AGENTS.md` (also `CLAUDE.md` and `GEMINI.md`) with the same rules for coding agents.

## Reference in HyScribe

- [docs/EXTENSIONS.md](https://github.com/hyscaler/HyScribe/blob/development/docs/EXTENSIONS.md): the manifest, the SDK surface with its WordPress equivalents, the lifecycle and the grants
- [docs/PORTING.md](https://github.com/hyscaler/HyScribe/blob/development/docs/PORTING.md): how WordPress plugins and themes are ported
- [ADR 0022](https://github.com/hyscaler/HyScribe/blob/development/docs/adr/0022-extension-host.md) (the host, limits and package format), [ADR 0023](https://github.com/hyscaler/HyScribe/blob/development/docs/adr/0023-classic-themes.md) (classic themes), [ADR 0024](https://github.com/hyscaler/HyScribe/blob/development/docs/adr/0024-registry-and-package-signing.md) (the registry and signing) and [ADR 0025](https://github.com/hyscaler/HyScribe/blob/development/docs/adr/0025-database-access-for-extensions.md) (database access)
