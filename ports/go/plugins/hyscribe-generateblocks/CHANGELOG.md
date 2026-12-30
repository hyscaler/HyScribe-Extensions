# Changelog

Every release note of this port carries the credit line below.

## 2.5.2-3 (unreleased)

Drop-in port for GenerateBlocks 2.5.2 by Tom Usborne, GPLv2 or later.

- With GeneratePress active, the container width is the theme's `container_width` (1200px by default) instead of 1100px, both in `--gb-container-width` and as the v1 Container's default, and v1 Headlines take the theme's margins and font sizes, as GenerateBlocks's compatibility code does in PHP. The plugin now asks to read `generate_settings`.
- Excerpts keep the text inside GenerateBlocks's blocks: the port adds them on `excerpt_allowed_blocks` and `excerpt_allowed_wrapper_blocks`.
- The goldens record GeneratePress 3.6.1 active, which `reference/golden.sh` pins from wordpress.org; `reference/e2e.sh` installs GeneratePress's port with `GP_HYX`.

## 2.5.2-2 (unreleased)

Drop-in port for GenerateBlocks 2.5.2 by Tom Usborne, GPLv2 or later.

- A long page of v1 Containers around deep blocks of other plugins no longer runs the plugin out of memory, which left the page without GenerateBlocks's styles and wrappers. The CSS made a copy of every block with all its inner blocks for `generateblocks_modify_block_data`, and handed it to the host, even with no callback on that filter; it now does so only when another extension has one. The `render_block` filters read only the name of a block of another plugin and leave it as it is, without decoding the whole block the host hands them.
- The page goldens hold such a page (`reference/long-page.py`: ten v1 Containers with inner containers, headlines and a button around 134 KB of other blocks, seven deep), and the tests bound what its CSS and `render_block` calls allocate.

## 2.5.2-1 (unreleased)

Drop-in port for GenerateBlocks 2.5.2 by Tom Usborne, GPLv2 or later.

- Asks for less: `date_format` and `posts_per_page`, which every plugin may read, are no longer asked for.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later, which serves the package's `public/` files, so instant pagination's script loads.

## 2.5.2 (Unreleased)

Drop-in port for GenerateBlocks 2.5.2 by Tom Usborne, GPLv2 or later.

- Ports GenerateBlocks 2.5.2's front end to HyScribe's extension runtime under the name HyScribe GenerateBlocks (`hyscribe-generateblocks`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers: the plugin file in `replaces`, its options, its block names and classes, its `generateblocks` style handle and its `generateblocks_*` hooks.
- Leaves out the editor, the pattern library, the settings and dashboard screens and every outbound call.
