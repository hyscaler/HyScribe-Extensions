# Changelog

Every release note of this port carries the credit line below.

## 3.20.5-4 (unreleased)

Drop-in port for Stackable 3.20.5 (Stackable: Page Builder Gutenberg Blocks) by Gambit Technologies, Inc., GPLv3.

- Pages can be served from HyScribe's page cache again where no browser polyfill applies: the port no longer reads the request on every page view. Whether a page is an hs-admin screen comes from the host's `is_admin`, not `REQUEST_URI`; the shuffle of a duplicate unique id has a fixed seed instead of one from `REQUEST_URI` (PHP shuffles with `rand()`, so any order is PHP's); and the user agent is read only the first time a polyfill check needs it, after the block's markup shows the polyfill could apply (for the flex column polyfill, where its pattern matches, as PHP's `preg_replace()` changes nothing otherwise). The markup is unchanged for every browser.

## 3.20.5-3 (unreleased)

Drop-in port for Stackable 3.20.5 (Stackable: Page Builder Gutenberg Blocks) by Gambit Technologies, Inc., GPLv3.

- Block editor support: hs-admin's block editor knows Stackable's free blocks, with no "Your site doesn't include support for" warning. The package now ships Stackable 3.20.5's compiled editor scripts, stylesheet, chunks and images, copied unchanged from the verified wordpress.org archive by `build.sh` (`public.sha256`), and enqueues them on `enqueue_block_editor_assets` with PHP's handles, dependencies, versions, inline styles and scripts, translations and the localized `stackable` object.
- The editor's REST routes of `stackable/v3`: `settings` and `get_theme_fonts`, for users who may `edit_posts`, each setting validated and sanitized against its schema as WordPress's settings controller does.
- Left out of the editor: the design library and its remote fetches, Premium's notices, the image optimizer's offer, the global stylesheet and the settings' saves (see the README).
- On hs-admin the front end assets a block would add while the editor's preloads render it are no longer added, as PHP adds them only on the front end.
- The plugin now asks to read the 55 settings the editor is given and to serve the REST namespace `stackable/v3`, which the Permissions screen or `hyscribe plugin grants` has to approve.
- The goldens record the editor's assets in 13 option and theme states (`reference/editor-golden.sh`), and `reference/editor-e2e.sh` compares the editor page's tags, the blocks' validity and the content saved with no change and after a column gap and a text color change in a headless browser, and the routes' answers for the administrator, an editor and a visitor, with PHP's. `reference/e2e.sh` now counts the footer tags apart only where the host leaves them out, as HyScribe 0.2.9 and later print them.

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
