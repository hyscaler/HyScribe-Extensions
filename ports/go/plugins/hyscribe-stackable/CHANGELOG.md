# Changelog

Every release note of this port carries the credit line below.

## 3.20.5-2 (unreleased)

Drop-in port for Stackable 3.20.5 (Stackable: Page Builder Gutenberg Blocks) by Gambit Technologies, Inc., GPLv3.

- A long page of nested Stackable blocks no longer runs the plugin out of memory in `render_block`, which left the rest of the page without Stackable's filters, its scripts and the `stk--anim-init` class. The host hands each of the four `render_block` callbacks the whole block with every inner block's markup, and the component kept every copy it was handed for the rest of the request: the arguments of a callback now go into one buffer, which the next callback's arguments use again, and what the port keeps of them past a callback (unique ids, font names) is copied. The callbacks also read only the block's name and attributes (and its inner blocks where Stackable reads them) instead of decoding all of it, the decoder no longer grows each string a byte at a time, and the markup is searched without a lower case copy.
- Excerpts keep Stackable's blocks as the original's: its `excerpt_allowed_wrapper_blocks` and `excerpt_allowed_blocks` filters add the 25 wrapper blocks and 19 text blocks of `src/blocks.php`. They ask for those two filters.
- The page goldens hold a long page (`reference/long-page.py`: 290 blocks seven deep, 181 KB), in the defaults, and the tests bound what decoding its blocks allocates. The page goldens are replayed with each callback's arguments overwritten once it returns, as the next callback's take their place.

## 3.20.5-1 (unreleased)

Drop-in port for Stackable 3.20.5 (Stackable: Page Builder Gutenberg Blocks) by Gambit Technologies, Inc., GPLv3.

- Asks for less: every `stackable_*` option but `stackable_global_colors_native_compatibility`, which it writes once a page shows the native colors, is read only.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 3.20.5 (Unreleased)

Drop-in port for Stackable 3.20.5 (Stackable: Page Builder Gutenberg Blocks) by Gambit Technologies, Inc., GPLv3.

- Ports Stackable 3.20.5's front end to HyScribe's extension runtime under the name HyScribe Stackable (`hyscribe-stackable`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, the `stackable_*` options, the optimized CSS post meta, the block names and the style and script handles.
- Licensed GPL-3.0-only, as the original is.
