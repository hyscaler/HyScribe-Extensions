# Changelog

Every release note of this port carries the credit line below.

## 3.9.5-1 (unreleased)

Drop-in port for Kadence Blocks 3.9.5 by Kadence WP, GPL-2.0-or-later.

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later, where a block theme's pages fire `wp_footer` for extensions, so the footer's Google Fonts link prints there too.

## 3.9.5 (Unreleased)

Drop-in port for Kadence Blocks 3.9.5 by Kadence WP, GPL-2.0-or-later.

- Ports the front end of Kadence Blocks 3.9.5 to HyScribe's extension runtime under the name HyScribe Kadence Blocks (`hyscribe-kadence-blocks`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, the option `kadence_blocks_colors`, the block names `kadence/*`, the style and script handles, the CSS classes and the `kadence_blocks_*` hook names.
