# Changelog

Every release note of this port carries the credit line below.

## 2.5.2-6 (unreleased)

Drop-in port for GenerateBlocks 2.5.2 by Tom Usborne, GPLv2 or later.

- Block editor support: hs-admin's block editor knows GenerateBlocks's blocks, with no "Your site doesn't include support for" warning. The package now ships GenerateBlocks 2.5.2's compiled editor scripts and stylesheets and four placeholder images, copied unchanged from the verified wordpress.org archive by `build.sh` (`public.sha256`), and enqueues them on `enqueue_block_editor_assets` with PHP's handles, dependencies, versions, inline and localized data and translations.
- The editor's REST routes of `generateblocks/v1`: `settings`, `onboarding`, `get-attachment-by-url`, `dynamic-tag-replacements` and `get-wp-query`, with PHP's permission checks. The pattern library's routes (remote), the dashboard's `setting`, the post and user pickers and the `meta/*` routes are left out (see the README).
- Where HyScribe 0.2.15 fires no `block_categories_all` or `block_editor_settings_all` and shows no `generateblocks_onboarding` user meta in the REST API, small inline scripts and a style handle give the editor the same category, styles and meta.
- The plugin now asks to read `gb_use_v1_blocks`, to read and write the users' `generateblocks_onboarding` meta and to serve the REST namespace `generateblocks/v1`, which the Permissions screen or `hyscribe plugin grants` has to approve.
- The goldens record the editor's assets in seven states (`reference/editor-golden.sh`), and `reference/editor-e2e.sh` compares the editor page's tags, the blocks' validity and the content saved with no change and after a Container padding change in a headless browser, and the routes' answers for the administrator, an editor and a visitor, with PHP's.

## 2.5.2-5 (unreleased)

Drop-in port for GenerateBlocks 2.5.2 by Tom Usborne, GPLv2 or later.

- The Settings screen (`admin.php?page=generateblocks-settings`, under a GenerateBlocks menu, for `manage_options`): the Global max-width, Sync responsive previews and Disable Google Fonts settings of the `generateblocks` option, saved through `options.php` and sanitized as GenerateBlocks's settings route sanitizes them. Keys it does not know, such as Pro's, are kept.
- On HyScribe 0.2.14 the page a save is sent back to answers 501; the settings are stored (see the README).
- The plugin now asks to write the `generateblocks` option, which the Permissions screen or `hyscribe plugin grants` has to approve before a save works.
- The goldens record what PHP's settings route stores for what it is sent, and that it refuses an editor (`reference/settings.php`), and `reference/e2e.sh` saves the screen on a HyScribe release.

## 2.5.2-4 (unreleased)

Drop-in port for GenerateBlocks 2.5.2 by Tom Usborne, GPLv2 or later.

- A REST collection of a site's pages (`/wp-json/wp/v2/pages?per_page=100`, which renders every page's content and excerpt in one request) no longer runs the plugin out of memory, which left the rest of the answer without GenerateBlocks's wrappers. The component's collector never frees, and the request kept every `render_block` callback's arguments (each block with all its inner blocks), both filters' decoding of each Container with the whole part of the page inside it, a copy of the block defaults grown again for each block, and three copies of each Container's content. TinyGo also grows the memory by doubling it, which stopped at 10 MiB of the 16 MiB HyScribe allows.
- A callback's arguments now take one buffer that the next callback's use again, as in the Stackable port; what the plugin keeps of them (the block ids and their CSS) is copied. The `render_block` filters decode a block without its inner blocks, except a Query's, a Looper's, a Buttons block's and those of a block with a dynamic tag. The defaults are copied at their final size, a Container's content is copied once where no callback reads the markup between, and the list of block ids for `generateblocks_do_inline_styles` is made only for a callback. The component starts with 512 KiB of memory, from which doubling reaches the 16 MiB.
- The page goldens hold a site's pages (`reference/site-pages.py`: a home page of v1 Containers around sliders, cards and accordions, seven deep, a page of twenty Headlines and four pages of text), and the 46 other rows are unchanged. The tests replay each page's blocks with their arguments overwritten once a callback returns, and bound what a REST collection of the long page and the site's pages keeps. `reference/e2e.sh` also checks the site's pages in a REST collection of every page, and fails on a fault of the plugin in the server's log.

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
