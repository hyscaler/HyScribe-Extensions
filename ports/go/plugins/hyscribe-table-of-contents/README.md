# HyScribe Table of Contents

Drop-in port for Easy Table of Contents 2.0.91 by Magazine3, GPL-2.0-or-later.

HyScribe Table of Contents is a HyScribe plugin, written in Go and built with TinyGo, that ports the WordPress plugin Easy Table of Contents: a table of contents built from the headings of posts and pages. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Easy Table of Contents 2.0.91, https://wordpress.org/plugins/easy-table-of-contents/
- Pinned archive: https://downloads.wordpress.org/plugin/easy-table-of-contents.2.0.91.zip (SHA-256 2b2ad035b1069fe20f55d0a9f09642479e449368bd79a3caca60f9d3ec863634)
- Original author: Magazine3 (plugin header and readme), copyright 2022 Magazine3.
- Original licence: GPL-2.0-or-later. `README.txt` says "License: GPLv2 or later", the plugin header of `easy-table-of-contents.php` says "License: GPLv2 or later", and the notice in the same file grants "the terms of the GNU General Public License, version 2". Under HyScribe's licence policy a plugin whose readme and header declare "GPLv2 or later" counts as GPL-2.0-or-later.
- This port is AGPL-3.0-or-later. A package carries the original's front end scripts and stylesheets unchanged, with js-cookie (MIT) and Sticky-kit (WTFPL), with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES); each file's SHA-256 is in `public.sha256`.
- Not packaged and not ported: CubicleSoft's TagFilter (`includes/vendor/ultimate-web-scraper`, marked "All Rights Reserved" in the file). In 2.0.91 the nodes it finds are read only by a filter of the Pro plugin, so the free plugin's pages do not depend on it.

## Independence

HyScribe Table of Contents is an independent port. It is not made, endorsed, sponsored or supported by Magazine3, and the name Easy Table of Contents belongs to its owners. Compatibility identifiers (the plugin file in `replaces`, the options `ez-toc-settings` and `ez-toc-post-meta-content`, the post meta `_ez-toc-*`, the shortcodes, the settings page slug `table-of-contents`, the CSS classes, the script handles and their localized variables) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

Easy Table of Contents 2.0.91 as a plugin component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `toc` and checked against PHP Easy Table of Contents 2.0.91 on WordPress 7.2:

- The table of contents on `the_content` (the content captured at 10, the table inserted at 100): heading levels, exclusions, anchors and their prefixes, hierarchy, counters, positions (before or after the first heading, top, bottom, after a paragraph, a custom paragraph or a custom image), paged posts, the title and its toggle, the "view more" limit, alignment, width, wrapping, the themes and custom colours, mobile and desktop visibility, and the per post settings stored in `_ez-toc-*` meta by the original's editor box.
- The shortcodes `[ez-toc]` and `[toc]` with all their attributes, `[no-ez-toc]` and `[no-toc]`, and `[ez-toc-widget-sticky]`, the sticky widget's markup.
- The sticky toggle on `wp_footer`, with its settings and stylesheet.
- The JSON-LD `SiteNavigationElement` schema on `wp_head`.
- The table of contents in category, tag and taxonomy descriptions (`term_description` at 99).
- The scripts, stylesheets, inline CSS and localized variables the original enqueues, in its conditions (Elementor's anchor fix, Foodie Pro and Thrive Theme Builder styles, CSS only loading, scripts in the header or footer).
- The settings page under its own menu (`table-of-contents`, capability `manage_options`) with every section and field the original prints, its defaults (stored on `admin_init` when missing, as the original does) and its sanitizing of a save.
- Uninstalling deletes the plugin's options when "delete data on uninstall" is set.
- Fuzz targets `FuzzFindHeadings`, `FuzzGenerateID`, `FuzzTexturize`, `FuzzDecode`, `FuzzSanitizeTextField`, `FuzzSanitizeCSS`, `FuzzHasShortcode`, `FuzzStripTags`, `FuzzJSON` and `FuzzTheContent`.

## Not ported

- The legacy widgets `ezw_tco` and `ez_toc_widget_sticky`: SDK 0.9 registers a plugin's widgets, which the port does not use yet. The `[ez-toc-widget-sticky]` shortcode, and a block, text or HTML widget holding the shortcodes, are ported.
- The editor's meta box (the per post settings are read, not edited), the settings import from an uploaded file, the activation redirect to the settings page, the admin pointers, the deactivation feedback form, the newsletter form and the links to the Pro plugin.
- The Pro plugin's hooks, AMP, the page builder compatibility code (Elementor's editor, Divi, WPBakery, and the output buffering for SeedProd Pro and Beaver Builder), WooCommerce's product category descriptions under Kadence (`get_the_archive_description`), the merge into Yoast SEO's graph (`wpseo_schema_graph` is not fired for extensions), and the plugin's filters and actions for other code (`ez_toc_*`, `eztoc_*`).
- Texts are English only.

## Differences

- The "inline CSS" setting links the stylesheet the original prints inline: an extension cannot read its own files.
- A word count limit counts the words of the post as stored. PHP Easy Table of Contents runs `do_shortcode()` on the post again while counting, which ends in PHP's memory limit for a post holding its own shortcode.
- On a password protected post the original's schema lists the post's headings, read past its password; the port's schema comes from the content as the host renders it, the password form, and lists none.
- A shortcode's `exclude` and `heading_levels` attributes are used for that table only; the original writes them to the post's meta for the time it builds the table.

## Hosts

Tested end to end on HyScribe 0.2.8 (installed unsigned, activated from the Plugins screen) beside PHP WordPress 7.2 with the original plugin over the same default install database (`reference/e2e.sh`): 11 pages (posts and a page with classic and block headings, a paged post, a shortcode, a short post, `[no-ez-toc]`, the sticky widget shortcode, a password protected post and the posts list) in 6 states of the settings, 66 page views. The table of contents, the sticky widget, the schema and the plugin's script and style tags with their inline data matched PHP's in all 66; 48 whole pages matched but for core's own differences (the generator, the RSD link and the theme's credit line), 11 more but for the order of a stylesheet and a script the block template enqueued, which HyScribe prints after core's. The settings page answers with its 121 settings.

On 0.2.8 the sticky toggle was missing on a block theme's pages, as the host ran no extension's `wp_footer` there, and the settings page's save waited on POST data for extension pages; HyScribe 0.2.9 and SDK 0.9 serve both.

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `go test -cover ./toc/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]` (`TOC_ZIP=<file>` reads the pinned archive from a file). The goldens are recorded with `reference/golden.sh` (and `TTD=1` with `HYSCRIBE_PHP_DB=wordpress_ttd`) against the PHP oracle of HyScribe's `reference/default-install/php.sh`, from the cases of `reference/cases.php` and the function rows of `reference/helpers.php`; `reference/settings.php` writes `toc/settings_gen.go`. `HYSCRIBE_BIN=<hyscribe> reference/e2e.sh <package.hyx>` runs the comparison above.

Goldens, compressed: `tests/golden/cases.jsonl.gz` (129 cases over the default install, each a page view with its settings, meta, conditions, assets and output), `tests/golden/ttd.jsonl.gz` (the 14 published posts and pages of the Theme Test Data with headings) and `tests/golden/helpers.jsonl.gz` (3,981 rows of the WordPress and PHP functions the port reimplements).

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
