# Changelog

Every release note of this port carries the credit line below.

## 2.5.2 (Unreleased)

Drop-in port for GenerateBlocks 2.5.2 by Tom Usborne, GPLv2 or later.

- Ports GenerateBlocks 2.5.2's front end to HyScribe's extension runtime under the name HyScribe GenerateBlocks (`hyscribe-generateblocks`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers: the plugin file in `replaces`, its options, its block names and classes, its `generateblocks` style handle and its `generateblocks_*` hooks.
- Leaves out the editor, the pattern library, the settings and dashboard screens and every outbound call.
