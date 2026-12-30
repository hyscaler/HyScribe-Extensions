# HyScribe Stackable

Drop-in port for Stackable 3.20.5 (Stackable: Page Builder Gutenberg Blocks) by Gambit Technologies, Inc., GPLv3.

HyScribe Stackable is a HyScribe plugin, written in Go and built with TinyGo, that ports the front end of the WordPress plugin Stackable: a library of blocks for the block editor. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Stackable 3.20.5, https://wordpress.org/plugins/stackable-ultimate-gutenberg-blocks/
- Pinned archive: https://downloads.wordpress.org/plugin/stackable-ultimate-gutenberg-blocks.3.20.5.zip (SHA-256 e71698ff6f1af151981c3db7a5992e2f0a22e53011294edb49dbb95023b2afe9)
- Original author: Gambit Technologies, Inc. (plugin header and readme).
- Original licence: GPL-3.0-only. readme.txt says "License: GPLv3" (https://www.gnu.org/licenses/gpl-3.0.html), and no file of the archive grants a later version.
- This port is GPL-3.0-only, as GPL-3.0-only code cannot become AGPL-3.0-or-later: its manifest and every file's SPDX header say so, and its package carries the GPL version 3 as `LICENSE`. A package carries the original's front end stylesheets and scripts and the Posts block's `block.json` unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).
- Shared helpers: the `hs` layer and the PHP, JSON and escaping helpers (`php.go`, `json.go`, `esc.go`) come from this repository's own AGPL-3.0-or-later ports (GTranslate, Breadcrumbs). Their copyright holder also licenses them under GPL-3.0-only for this port, so they can ship with GPL-3.0-only code; they stay AGPL-3.0-or-later in the other ports.

## Independence

HyScribe Stackable is an independent port. It is not made, endorsed, sponsored or supported by Gambit Technologies, Inc., and the name Stackable belongs to them. Compatibility identifiers (the plugin file in `replaces`, the `stackable_*` options, the post meta `stackable_optimized_css` and `stackable_optimized_css_raw`, the block names `stackable/*`, the hook names, the CSS classes and the style and script handles) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

Stackable 3.20.5's front end as a plugin component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `stk` and checked against PHP Stackable 3.20.5 on WordPress 7.2 with Twenty Twenty-Five:

- Page goldens (`reference/golden.sh`): four pages (every free block with its variants, edge cases, core blocks only, plain text) in 17 states, and a long page of nested blocks in the defaults (the defaults, Twenty Twenty-Four, Twenty Twenty-One, Hello Elementor, no optimized CSS, global colors, spacing, borders, buttons and icons, global typography for all blocks and for Stackable's only, native color compatibility, custom breakpoints, no style inheritance, a Google Maps key, a zone, and the user agents of Firefox, Safari 15, an iPhone and Edge 18): 69 rows holding 2,670 block renders, each block's HTML at every `render_block` priority Stackable uses, the styles and scripts with their inline data, the head, the footer, the Google Fonts link and the body classes. 46 of the 47 blocks appear; the 47th, `stackable/design-library`, exists only in the editor.
- Helper goldens: 449 rows of the PHP the port reimplements (the block parser, `strip_tags()`, `wp_strip_all_tags()`, the optimized CSS of seeded random content, the global styles, typography and layouts, `json_encode()`, `intval()`, `esc_html()`, `esc_attr()`, the excerpt, the Posts query, the user agent tests, the margin polyfill over seeded random markup and the video schema's zone).

What it does:

- The block front end: `stk-block` unique ids made unique per page, the animation, alignment, column, timeline and icon label filters and the polyfills for the user agents Stackable tests (Safari 15.3 or older, Firefox, iOS, Edge 18), the progress bar and circle, the accordion's FAQ schema and the video popup's VideoObject schema.
- Each block's front end script enqueued when the block renders (accordion, carousel, countdown, count up, expand, horizontal scroller, map, notification, progress bar and circle, tabs, video popup, the image lightbox), and the main stylesheets on pages with Stackable blocks, as `load_frontend_scripts_conditionally` does.
- The global settings' CSS: colors (and native color compatibility, the option written once seen as PHP writes it), typography with Google Fonts, spacing and borders, buttons and icons, custom preset controls, block styles, block style inheritance from the theme's `theme.json` presets (Twenty Twenty-One to Twenty Twenty-Five and Hello Elementor are built in), the default and wide block widths and custom breakpoints.
- The optimized CSS: written to the post's meta on `save_post` and printed in the head of a post that has it, with the inline block styles taken out of the content as Stackable takes them.
- The Posts block (`stackable/posts`): its query, template tags, featured images, categories, authors, dates, comments and excerpts.
- The blocks an excerpt keeps: Stackable's wrapper and text blocks added on `excerpt_allowed_wrapper_blocks` and `excerpt_allowed_blocks`.
- Stackable's own filters and actions (`stackable_inline_styles`, `stackable_frontend_css`, `stackable_enqueue_font`, `stackable/posts/post_query`, `stackable.posts.output`, `stackable/enqueue_scripts` and the rest), fired to other extensions where Stackable fires them.
- Fuzz targets `FuzzParseBlocks`, `FuzzOptimizedCSS`, `FuzzStripTags`, `FuzzJSON` and `FuzzMarginPolyfill`.

The package's files are served from `/wp-content/plugins/hyscribe-stackable/`, as HyScribe serves every renamed port's files, not from `/wp-content/plugins/stackable-ultimate-gutenberg-blocks/`.

## Not ported

- The block editor and everything in it: the blocks' edit scripts and styles, the design library and its remote fetches, the editor settings and the editor only REST routes (HyScribe's block editor does not load extension scripts yet, hyscaler/HyScribe#71).
- The admin: the welcome, getting started, news, settings and useful plugins screens, the admin notices and the rating prompt.
- Premium and its upsells, Freemius (loaded only by the premium build) and the Stackable 2 deprecated blocks and their front end (`dist/deprecated/`).
- Outbound calls Stackable makes from PHP, none of which the port makes: the news feed (`https://wpstackable.com/wp-json/wp/v2/posts`, admin only), the design library (`https://stackable-files.pages.dev/library-v4/...` and `library/library-v2.json` and `library/block-*.json` for Stackable 2), all editor only. In the browser, the Google Fonts stylesheet (`https://fonts.googleapis.com/css`) and the map block's Google Maps script load as with PHP.
- The video schema's upload date in a named zone the block names (other than UTC or a `+hh:mm` offset) prints `+00:00`: the component has no zone database or clock to find that zone's offset now.

No icon prints empty: Stackable saves each icon's SVG in the post's markup, and the port prints it as saved.

## Hosts

Tested end to end on HyScribe 0.2.8 (installed unsigned, activated from the Plugins screen) beside PHP WordPress 7.2 with Stackable active over the same default install fixture with the four golden pages (`reference/e2e.sh`): in 15 states (the classic themes left out) the 60 pages' Stackable tags, body classes and main content, and the optimized CSS the port saves through the REST API for each page, 248 comparisons, all match PHP's with the URLs mapped, once the following v0.2.8 gaps are counted apart:

- A block theme's pages do not fire `wp_footer` (hyscaler/HyScribe#81), so the Google Fonts link, the FAQ and video schemas and the `stackable` script variables are missing there (54 tags). HyScribe fires it for extensions on block themes from v0.2.9 on.
- A style registered without a file prints a link to the package's folder beside its inline style (94 links).
- A featured image's loading attributes are not counted from the content around it (28 pages).
- A post's local date is not served, so the Posts block rebuilds it from the GMT one in the zone now (2 pages after the zone changed).
- The package's `public/` files answer 404 on 0.2.8, so the stylesheets and scripts the pages link to do not load there. HyScribe serves them from v0.2.9 on.
- An asset enqueued on `template_redirect` is refused, so the port queues it on `wp_enqueue_scripts`, where it prints in the same place; and an extension block's render callback is not called, so the Posts block renders on `render_block` at priority 1, before Stackable's other filters, as its callback would have.

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `go test -cover ./stk/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]`. The goldens are recorded with `reference/golden.sh` against the PHP oracle of HyScribe's `reference/default-install/php.sh` over a fresh `db.sh up`, the built in theme presets and constants with `reference/generate.sh`, and the end to end test runs with `HYSCRIBE_BIN=<hyscribe> reference/e2e.sh <package>`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
