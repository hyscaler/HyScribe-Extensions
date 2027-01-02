# HyScribe TOC Plus

Drop-in port for Table of Contents Plus 202609.1 by AIOSEO, GPL-2.0-or-later.

HyScribe TOC Plus is a HyScribe plugin, written in Go and built with TinyGo, that ports the WordPress plugin Table of Contents Plus: an automatic table of contents built from the headings of posts and pages, its shortcodes, sitemap shortcodes and widget. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Table of Contents Plus 202609.1, https://wordpress.org/plugins/table-of-contents-plus/
- Pinned archive: https://downloads.wordpress.org/plugin/table-of-contents-plus.202609.1.zip (SHA-256 e4c25acfe833803eae633bd668250791ec325b987cf937e0b1acea668041ad48)
- Original author: All in One SEO Team (plugin header), contributors aioseo, smub and benjaminprojas (readme).
- Original licence: GPL-2.0-or-later. `readme.txt` says "License: GPLv2 or later", the plugin header of `toc.php` says "License: GPL-2.0+", and the notice in the same file grants version 2 of the GPL or any later version.
- This port is AGPL-3.0-or-later. A package carries the original's front end scripts and stylesheets unchanged, which bundle jQuery Smooth Scroll (MIT) and jQuery Cookie (MIT or GPL), with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES); each file's SHA-256 is in `public.sha256`.

## Independence

HyScribe TOC Plus is an independent port. It is not made, endorsed, sponsored or supported by AIOSEO, and the names Table of Contents Plus and AIOSEO belong to their owners. Compatibility identifiers (the plugin file in `replaces`, the option `toc-options`, the shortcodes, the widget `toc-widget`, the settings page slug `toc`, the CSS classes, the script and style handles and the `tocplus` variable) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

Table of Contents Plus 202609.1 as a plugin component (SDK 0.9, `hyscribe:sdk@0.9.0`), its logic in the package `toc` and checked against PHP Table of Contents Plus 202609.1 on WordPress 7.2:

- The table of contents on `the_content`: heading extraction, levels and exclusions, anchor ids with their character and duplicate handling and prefix, hierarchy, numbering (decimal, roman, letters, none), the four placements, the minimum number of headings, the post types, the home page and path rules, `[no_toc]`, the title with its placeholders, the show and hide toggle, width, wrapping, font size, the themes and the custom colour CSS.
- The shortcodes `[toc]` with all its attributes, `[no_toc]`, `[sitemap]`, `[sitemap_pages]`, `[sitemap_categories]` and `[sitemap_posts]`. SDK 0.9 has no `wp_list_pages()` or `wp_list_categories()`, so the port builds their markup from its own queries.
- The widget `toc-widget`.
- The front end assets `toc-screen` and `toc-front`, unchanged from the release, with the original's versions, dependencies, inline CSS and `tocplus` variable.
- The option `toc-options` with the original's keys and defaults, so a site can switch back.
- The settings, saved through `options.php` into `toc-options`, sanitized as the original sanitizes them and keeping keys it does not know, for users with `manage_options`.

## Differences

- The settings are a plain WordPress settings form under Settings (`options-general?page=toc`). The original has its own top level menu "ToC+" with a Vue app. HyScribe saves a plugin's `options.php` form back to the page only for a page under Settings ([HyScribe issue 139](https://github.com/hyscaler/HyScribe/issues/139)).
- Post types: the form offers posts, pages and the types already stored in the option. An extension cannot list the site's post types.
- The widget does not list headings that only a shortcode in the post prints: an extension cannot expand shortcodes in a text.
- The widget does not list the headings of a password protected post; the original does, past the password.
- `[sitemap_posts]` gives a section whose title starts with a letter outside ASCII a heading holding U+FFFD, where the original prints the letter's first byte, which is not valid UTF-8.
- The excerpt of a post with classic content can include the table's text: an extension cannot tell that `the_content` runs for an excerpt. Block content is covered.
- A custom post type in a sitemap shortcode counts as hierarchical when one of its posts has a parent, and a type with no published post falls back to posts or pages.
- The original runs shortcodes in text widgets (`widget_text` with `do_shortcode`). HyScribe applies no `widget_text` filter for extensions, so a `[toc]` or sitemap shortcode in a text widget is not expanded.

## Not ported

- The widget's form and saving on the Widgets screen, which also sets the "widget only" options, and the reset of those options when the widget is deleted: SDK 0.9 serves neither. The same options are on the settings page.
- AIOSEO's framework: the notifications fetched from their CDN, the table `aioseo_table_of_contents_notifications`, the Action Scheduler, the review notice and other admin notices, the upgrade helpers, the migrations (the port replaces 202609.1, which has run them), the About Us page, the plugin action link and every call to AIOSEO or its CDN.
- The settings app (Vue) and the translations; texts are English only.
- The plugin's filters for other code (`toc_url_anchor_target`, `toc_extract_headings`, `toc_title_tag`) and the function `toc_get_index()`.

## Hosts

Tested end to end on HyScribe 0.2.15 (installed unsigned, activated from the Plugins screen) beside PHP WordPress 7.2 with the original plugin over the same default install database (`reference/e2e.sh`): a home page, posts and pages with classic and block headings, a short post, `[toc]` with attributes, `[no_toc]`, the sitemap shortcodes and a post's REST answer, in 3 states of the settings. The table of contents, the sitemaps, the heading anchors and the plugin's script and style tags with their inline data matched PHP's. A settings save by an administrator changed the pages, and an editor was refused the page and the save. The widget was compared on the classic theme Inspiro 2.3.8 through its port (`ports/go/themes/inspiro`), on pages only, as that port answers 500 on single posts on 0.2.15; it matched PHP's except where its headings come only from a shortcode (see Differences).

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]` (`TOC_ZIP=<file>` reads the pinned archive from a file), then `go test -cover ./toc/`. The goldens are recorded with `reference/golden.sh` against the PHP oracle of HyScribe's `reference/default-install/php.sh`. `HYSCRIBE_BIN=<hyscribe> reference/e2e.sh <package.hyx>` runs the comparison above.

Goldens, compressed: `tests/golden/cases.jsonl.gz` (95 cases, each with its settings, page view, assets and output), `tests/golden/helpers.jsonl.gz` (2,608 rows of the WordPress and PHP functions the port reimplements) and `tests/golden/settings.jsonl.gz` (the settings saves). Fuzz targets: `FuzzTexturize`, `FuzzStripTags`, `FuzzSanitizeTextField`, `FuzzDecode`, `FuzzHasShortcode`, `FuzzJSON` and `FuzzTheContent`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
