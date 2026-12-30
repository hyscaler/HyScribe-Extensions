# Changelog

Every release note of this port carries the credit line below.

## 2.5.2-1 (unreleased)

Drop-in port for GenerateBlocks 2.5.2 by Tom Usborne, GPLv2 or later.

- Asks for less: `date_format` and `posts_per_page`, which every plugin may read, are no longer asked for.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later, which serves the package's `public/` files, so instant pagination's script loads.

## 2.5.2 (Unreleased)

Drop-in port for GenerateBlocks 2.5.2 by Tom Usborne, GPLv2 or later.

- Ports GenerateBlocks 2.5.2's front end to HyScribe's extension runtime under the name HyScribe GenerateBlocks (`hyscribe-generateblocks`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers: the plugin file in `replaces`, its options, its block names and classes, its `generateblocks` style handle and its `generateblocks_*` hooks.
- Leaves out the editor, the pattern library, the settings and dashboard screens and every outbound call.
