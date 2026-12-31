# HyScribe GenerateBlocks

Drop-in port for GenerateBlocks 2.5.2 by Tom Usborne, GPLv2 or later.

HyScribe GenerateBlocks is a HyScribe plugin, written in Go and built with TinyGo, that ports the WordPress plugin GenerateBlocks, its front end and its blocks in the block editor: a small set of layout blocks (elements, text, media, shapes and queries) that print their own CSS. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: GenerateBlocks 2.5.2, https://wordpress.org/plugins/generateblocks/
- Pinned archive: https://downloads.wordpress.org/plugin/generateblocks.2.5.2.zip (SHA-256 6bca458aad4289f80342a9369686e646050b30b0a18086cac16575cf31737e29)
- Original author: Tom Usborne (plugin header and readme), copyright EDGE22 Studios LTD.
- Original licence: GPL-2.0-or-later. readme.txt says "License: GPLv2 or later" and the plugin header "License: GPL2+"; the archive holds no other licence file.
- This port is AGPL-3.0-or-later. A package carries 30 files of the original unchanged, listed with their SHA-256 in [public.sha256](public.sha256) and copied by `build.sh` from the verified archive, never kept in this repository: `dist/looper.js` (the Query block's instant pagination script), the block editor's compiled scripts and stylesheets in `dist/` and four placeholder images of `assets/images`. They are the plugin's, under its GPL-2.0-or-later, and the editor's bundles hold MIT and Apache-2.0 or MPL-2.0 libraries named in [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).
- Left out of the package: the icon fonts in `assets/fonts` (IcoMoon builds), GeneratePress's marks and the other images in `assets/images`, `assets/css/dashboard-global.css`, the dashboard's, settings screen's, editor sidebar's and pattern library's files in `dist/`, and every `-rtl.css`. The shape dividers' SVG markup is the plugin's own, from `generateblocks_get_svg_shapes()`.

## Independence

HyScribe GenerateBlocks is an independent port. It is not made, endorsed, sponsored or supported by EDGE22 Studios or Tom Usborne, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the option `generateblocks`, the block names, the CSS classes, the `generateblocks` style handle, the `generateblocks-looper` script and the `generateblocks_*` hooks) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

GenerateBlocks 2.5.2's front end and block editor support as a plugin component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `gb` and checked against PHP GenerateBlocks 2.5.2 on WordPress 7.2.

- The v2 blocks: Element, Text, Media, Shape, Query, Looper, Loop Item, No Results and Page Numbers, with their render callbacks, the tag processor work they do on the saved markup, `generateblocks_with_escaped_attributes()` and the Media block's width and height from its attachment.
- The v1 blocks: Container (with its grid item, inner container, shape dividers, background image and dynamic tag names), Grid, Buttons, Headline, Button and Image, with every CSS rule `class-*-block.php` builds from their attributes, the global styles of `useGlobalStyle` and the `generateblocks_defaults` the plugin's own filters add.
- The generated CSS as PHP prints it: each block's CSS gathered from the post's blocks (and the block widgets) before `wp_head`, in the media queries of `generateblocks_media_query`, with the container width variable, and a block's CSS printed beside it when it renders after `wp_head`.
- The Query block's `WP_Query` with its parameters (sticky posts, date and taxonomy queries, the current post and author, offsets and paging), standard and instant pagination with `paginate_links()`'s output, and the Looper's items rendered for each post with its post classes.
- The free dynamic tags: `post_title`, `post_excerpt`, `post_permalink`, `post_date`, `featured_image`, `post_meta`, `author_meta`, `comments_count`, `comments_url`, `author_archives_url`, `author_avatar_url`, `term_list`, `previous_posts_page_url`, `next_posts_page_url` and `media`, with their options, in attributes and text, and the untrusted content guard.
- The excerpts: `excerpt_allowed_blocks` gets the Headline, Container, Text and Element blocks and `excerpt_allowed_wrapper_blocks` the Container and Element, as in PHP, so an excerpt keeps their text.
- GeneratePress compatibility, where GeneratePress is the active template (a child theme's too): the Container's default width and `--gb-container-width` follow `container_width` of `generate_settings` (1200 by default), `generateblocks_use_customizer_container_width` returning false gives `--gb-container-width` GenerateBlocks's own width again, and a v1 Headline with a wrapper takes the theme's margins and, with an icon, its font sizes. The theme's defaults are GeneratePress 3.6.1's and pass `generate_option_defaults` and `generate_font_option_defaults`, each with only the keys read here.
- The options `generateblocks` with their defaults, and the plugin's `generateblocks_*` filters and actions where PHP applies them (37 hook names).
- Fuzz targets `FuzzParseBlocks`, `FuzzLegacyCSS`, `FuzzDynamicTags` and `FuzzTagProc`.

### The Settings screen

A GenerateBlocks menu leads to `admin.php?page=generateblocks-settings`, a server drawn form with the 2.5.2 React screen's fields and wording, saved through `options.php` into the `generateblocks` option:

| Field | Key | Saved as | What it changes here |
| --- | --- | --- | --- |
| Global max-width | `container_width` (1100) | `absint()` | `--gb-container-width` and the v1 Container's default width |
| Sync responsive previews | `sync_responsive_previews` (on) | `rest_sanitize_boolean()` | The block editor's device previews |
| Disable Google Fonts | `disable_google_fonts` (on) | `rest_sanitize_boolean()` | Whether the editor's v1 font controls list Google Fonts; the port loads no Google Fonts stylesheet |

A save keeps every other key of the option, such as Pro's, as GenerateBlocks's settings route does. With GeneratePress active the width is the theme's, shown and not saved. Only users with `manage_options` see the screen or save it.

On HyScribe 0.2.14 and 0.2.15 a save is stored, but the address `options.php` then sends the browser to (`admin.php?page=generateblocks-settings&settings-updated=true`) answers 501, "Not handled by HyScribe": it serves a plugin's page with `settings-updated` only under the Settings menu. Open the screen again from the menu to see the saved values. A host that serves it shows the screen with "Settings saved.". (hyscaler/HyScribe#139)

Where it differs from PHP:

- The screen is a plain WordPress form, so it cannot be compared with the React screen byte for byte. The goldens compare what is stored for what is sent, and the tests that the form shows what PHP hands its screen.
- PHP's top level page is a dashboard of links with Get Pro buttons, which is not ported. The menu lists Settings first, so it leads there, and a second entry, GenerateBlocks (`page=generateblocks`), shows the same form: SDK 0.9 has no `remove_submenu_page()`. The menu has the default icon, not GeneratePress's mark, whose font is not shipped.
- PHP shows Sync responsive previews and Disable Google Fonts only where version 1 blocks are enabled. They show here always, so a save on any site stores all three keys.
- The Use version 1 blocks switch is not ported: it is another option (`gb_use_v1_blocks`), which the editor reads (and the plugin asks to read) but the screen does not save.
- There is no Edit in Customizer link with GeneratePress, as hs-admin has no Customizer.

### The block editor

In hs-admin's block editor the GenerateBlocks blocks are known, so a post holding them shows no "Your site doesn't include support for" warning, and they edit and save as in WordPress:

- On `enqueue_block_editor_assets` the port registers and enqueues what GenerateBlocks 2.5.2 does, with the same handles, dependencies, versions (`filemtime()` values and the build hashes of the `.asset.php` files), inline scripts (`gbPermissions`, the default at-rules), localized data (`generateBlocksInfo`, `generateBlocksEditor`, `generateblocksBlockText`, `generateblocksBlockMedia` and the others, with the dynamic tags, image sizes, shape dividers and settings) and script translations, in the same order. The data comes from the plugin's PHP through `reference/editor-data.php`.
- The editor-only REST routes of `generateblocks/v1`, with PHP's permission checks and answers: `settings` (`manage_options`), `onboarding`, `get-attachment-by-url`, `dynamic-tag-replacements` and `get-wp-query` (`edit_posts`). The query route builds its `WP_Query` as GenerateBlocks does, including the fixed preview for a user who may not use Query blocks and the cap of 50 posts, and hides a post's content and excerpt from users who may not read it.

What HyScribe 0.2.15 lacks, and what the port does instead (each listed for HyScribe):

- `block_categories_all` and `block_editor_settings_all` are not fired for extensions. An inline script before `generateblocks-text-editor-script` adds the GenerateBlocks category first, as the filter does, and a style handle `generateblocks-editor-settings` carries the editor styles GenerateBlocks adds to the settings (the container width variable and the global styles).
- A user meta registration is refused in `init`, so `generateblocks_onboarding` is missing from `/wp/v2/users/me`, and GenerateBlocks's onboarding tip throws on it. An inline script before `generateblocks` adds the stored value to that answer, as PHP shows it. The `onboarding` route stores it as PHP does.
- hs-admin refuses a stylesheet registered with dependencies, so the port registers its stylesheets without them and enqueues each one's dependencies first, which prints the same tags in the same order.
- The extension query serves no `post__in` or `post__not_in`, so a query preview that excludes posts lists none, and `get_post_field()` gives no `post_password` or ping fields: the query route's posts leave out `ping_status`, `to_ping` and `pinged`, and a password protected post is found with one more query.
- A dynamic tag preview of an excerpt made from the post's content, or of an author's nickname, is empty in the REST API, where PHP gives the text.

Left out of the editor: the pattern library and its routes (remote), the editor sidebar and the dashboard's global stylesheet, the routes `get-user-query`, `get-user-record` and `post-record` (the editor's post and user pickers for dynamic tags) and `meta/get-option`, `meta/get-post-meta`, `meta/get-term-meta` and `meta/get-user-meta` (they read any option or meta key, which a manifest cannot declare), `setting` (the React settings screen's v1 blocks switch, see above), Pro's routes and hooks, Google Fonts in the editor, the dynamic tag cache, and the iframe additions to `wp_kses_post()`. The server side block types are not registered, as SDK 0.9 has no block registration with editor handles; the editor registers them from the scripts, as GenerateBlocks's own `block.json` files do.

### Permissions

The manifest asks to write the `generateblocks` option, for the Settings screen's save and the settings route, and to read `widget_block`, `sticky_posts`, `generate_settings` and `gb_use_v1_blocks` (and `generateblocks`, so the front end works before the write is approved), the users' `generateblocks_onboarding` meta for the onboarding route, and the REST namespace `generateblocks/v1`. The admin pages need no permission. The rest of `hyscribe.ext.toml` is what the front end reads: two meta keys, three taxonomies and authors' public profiles.

### How the CSS is printed

PHP adds its CSS to the `generateblocks` style handle on `wp_enqueue_scripts` at priority 25 (`generateblocks_dynamic_css_priority`). The port does the same: it registers `generateblocks` with no file, enqueues it and adds the CSS inline. On HyScribe 0.2.8 that prints the same `<style id="generateblocks-inline-css">`, followed by core's `sourceURL` comment, and also a `<link>` to the package's folder for the handle with no file (a host difference, listed for HyScribe).

### The v1 blocks option

`gb_use_v1_blocks` only decides which blocks the editor and the pattern library offer. Saved v1 blocks always render on the front end, as in PHP, so the port reads no such option.

## Not yet ported

- The pattern library and its REST routes, the only outbound calls of the original: `wp_remote_get()` to `https://patterns.generateblocks.com` and `https://patterns.generatepress.com` for the pattern collections and their previews. The port makes no outbound call.
- The dashboard screen, the Pro hooks and upsells, and the admin notices. (2.5 prints its CSS inline only, so there is no CSS file mode to port.)
- The legacy Query Loop block's loop and the v1 dynamic content system (`useDynamicData` and `class-dynamic-content.php`): their blocks print their static markup and CSS only.
- A Query block that inherits the main query (`inheritQuery`): the main query is not served to extensions, so it prints as an empty query.
- The Google Fonts stylesheet of v1 blocks: off by default since 1.x (`disable_google_fonts` is true unless a site upgraded from an older version).
- `post_meta` and private author meta: an extension reads only the meta its manifest declares, so `post_meta` prints its fallback and `author_meta` only the safe user fields.
- Texts are English only.

## Hosts

The block editor, on HyScribe 0.2.15 with the package installed unsigned over the default install fixture: `reference/editor-e2e.sh` opens four pages of GenerateBlocks blocks (v2 blocks, v1 Containers with Grids, Headlines, Buttons and Images, and a Query) in a headless Chromium on PHP and on HyScribe. Every block is known on both, with no warning and no script error, the blocks PHP's editor finds invalid in the fixture's hand-written markup are the same, and the post content stored after saving with no change, and after changing a Container's padding, is PHP's in all 54 compared values. The editor page's 31 GenerateBlocks tags are PHP's, and the routes answer as PHP's in all 39 recorded cases for the administrator, an editor and a visitor, two of them with the differences listed above.


Tested end to end on HyScribe 0.2.13 (installed unsigned, activated from the Plugins screen, the options stored in each recorded state over the default install fixture, GeneratePress's port installed for the states with that theme): 36 of 48 recorded pages print every GenerateBlocks block as PHP's (after core's content filters on both sides), the same inline CSS and the same scripts, and a REST collection of every page, with their content and excerpts, prints the blocks of the site's pages as PHP printed them on their own, within the plugin's memory. The other twelve:

- 2 pages need the breakpoints of a `generateblocks_media_query` filter of another plugin, which cannot be set from outside.
- 4 pages (a search, `page_id=109` and both views of `page_id=120`) differ in Query blocks and their CSS, and `page_id=107` in its inline CSS. 2.5.2-2 and 2.5.2-3 differ on the same five.
- 5 pages with GeneratePress active print the same CSS rules as PHP, with the same widths, in another order.

On HyScribe 0.2.15, `reference/e2e.sh` gives the same results without GeneratePress's port, and also saves the Settings screen as the administrator, reads the stored option and the front end's new container width on a site without GeneratePress, and finds an editor refused the screen and `options.php`.

An RSS feed's excerpt of a post made of GenerateBlocks blocks reads as PHP's.

Query and Grid items get their post classes without the `post_class` filter, so what a theme changes there is missed: GeneratePress takes `hentry` off a page.

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `go test -cover ./gb/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]`. The goldens (`tests/golden/`): `settings.tsv.gz` (what GenerateBlocks's settings route stores and its screen is given, `reference/settings.php`), `css.tsv.gz` (3,840 rows of random v1 attribute sets: 480 in each of four option states and in two with GeneratePress 3.6.1 active), `functions.tsv.gz` (6,132 rows of the PHP and WordPress helpers the port reimplements) and `editor.tsv.gz` (the editor's handles, dependencies, versions, inline and localized data in seven option and theme states, `reference/editor-golden.sh`), `editor-page.tsv`, `editor-save.tsv` and `editor-rest.tsv` (the editor page's tags, the saved content and the routes' answers, `reference/editor-e2e.sh record`), `pages.tsv.gz` (48 pages in six states, two with GeneratePress active, each with its blocks, queries, CSS and scripts, the last three a long page of v1 Containers from `reference/long-page.py` and a site's home and Headlines pages from `reference/site-pages.py`), recorded by `reference/golden.sh`; `reference/e2e.sh` compares a HyScribe release with the package installed against them.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
