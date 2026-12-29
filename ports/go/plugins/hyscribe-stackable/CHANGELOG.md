# Changelog

Every release note of this port carries the credit line below.

## 3.20.5-1 (unreleased)

Drop-in port for Stackable 3.20.5 (Stackable: Page Builder Gutenberg Blocks) by Gambit Technologies, Inc., GPLv3.

- Asks for less: every `stackable_*` option but `stackable_global_colors_native_compatibility`, which it writes once a page shows the native colors, is read only.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 3.20.5 (Unreleased)

Drop-in port for Stackable 3.20.5 (Stackable: Page Builder Gutenberg Blocks) by Gambit Technologies, Inc., GPLv3.

- Ports Stackable 3.20.5's front end to HyScribe's extension runtime under the name HyScribe Stackable (`hyscribe-stackable`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, the `stackable_*` options, the optimized CSS post meta, the block names and the style and script handles.
- Licensed GPL-3.0-only, as the original is.
