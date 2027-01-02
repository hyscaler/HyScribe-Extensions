# HyScribe Breadcrumb NavXT

Drop-in port for Breadcrumb NavXT 7.5.2 by John Havlik, GPL-2.0-or-later.

HyScribe Breadcrumb NavXT is a HyScribe plugin, written in Go and built with TinyGo, that ports the WordPress plugin Breadcrumb NavXT: breadcrumb trails showing a visitor where a page sits in the site. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Breadcrumb NavXT 7.5.2, https://wordpress.org/plugins/breadcrumb-navxt/
- Pinned archive: https://downloads.wordpress.org/plugin/breadcrumb-navxt.7.5.2.zip (SHA-256 a15c7e096eccad90cad075e5551a4ce4423f097df763fc075c51d0f331b17c01)
- Original author: John Havlik (plugin header and readme), copyright 2007-2026 John Havlik.
- Original licence: GPL-2.0-or-later. readme.txt says "License: GPLv2 or later", the plugin header says "License: GPL2", and the notice of breadcrumb-navxt.php and of every other PHP file, the adminKit's included, grants version 2 or any later version.
- This port is AGPL-3.0-or-later. A package carries the original's settings page scripts and style and its block.json unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

HyScribe Breadcrumb NavXT is an independent port. It is not made, endorsed, sponsored or supported by John Havlik, and the name Breadcrumb NavXT belongs to him. Compatibility identifiers (the plugin file in `replaces`, the options `bcn_options`, `bcn_options_bk` and `bcn_version`, the capability `bcn_manage_options`, the block name `bcn/breadcrumb-trail`, the REST namespace `bcn/v1`, the settings page slug `breadcrumb-navxt`, the hook names, the CSS classes and the script handles) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

Breadcrumb NavXT 7.5.2 as a plugin component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `bcn` and checked against PHP Breadcrumb NavXT 7.5.2 on WordPress 7.2:

- Trail goldens (`reference/golden.sh`): 460 pages of the default install fixture over 20 states (no options, empty options, custom templates, hostile templates for kses, strings for booleans, each post hierarchy, attachments by category, no hierarchy, no home crumb, roots, author name formats, a static front page and a deep one, numeric, dated and pretty permalinks) and 4,296 pages of the Theme Test Data over 12 states, each with 22 outputs (the trail linked, unlinked, reversed and as a list, its JSON-LD, the `tha_breadcrumb_navigation` answer and 13 block variants): 10,120 rows in text and 94,512 as hashes, all matching. 103 rows of the WordPress helpers the trail asks the host.
- Settings page goldens (`reference/admin.sh`): 22 cases (views as administrator and editor, legacy, invalid, older and newer settings, saves, undo, reset, fix, a bad nonce), 62 outputs and every stored option after each step, on both fixtures (the Theme Test Data's kept out of the repository), and 307 rows of helper answers.

What it does:

- The trail for every context WordPress has: the front page, the posts page, posts, pages and attachments with their hierarchies (parents, a taxonomy, dates, post formats), category, tag and post format archives, date archives, author archives, search results, 404 and paged pages, with the settings' templates, roots and home and current item rules, and Breadcrumb NavXT's own escaping (`wp_kses()` with its allowed HTML).
- The block `bcn/breadcrumb-trail` with all its attributes (format, pretext, link, reverse order, hide on home, ignore cache) and its block supports (colours, gradients, typography, alignment, class name), in schema.org RDFa, microdata, list and plain markup.
- JSON-LD of the trail, and the REST route `bcn/v1/post/<id>` for users who can edit posts; `bcn/v1/term/...` and `bcn/v1/author/...` when another extension's `bcn_register_rest_endpoint` filter turns them on, as in PHP.
- `tha_breadcrumb_navigation` at 99, for themes of the Theme Hook Alliance.
- The plugin's filters, applied for other extensions with their values: `bcn_breadcrumb_title`, `bcn_breadcrumb_url`, `bcn_breadcrumb_template`, `bcn_breadcrumb_template_no_anchor`, `bcn_breadcrumb_linked`, `bcn_breadcrumb_types`, `bcn_template_tags`, `bcn_breadcrumb_assembled_json_ld_array`, `bcn_display_attribute_array`, `bcn_display_attributes`, `bcn_display_separator`, `bcn_pick_post_term`, `bcn_post_terms`, `bcn_show_post_private`, `bcn_add_post_type_arg`, `bcn_show_type_term_archive`, `bcn_type_archive_post_type` and `bcn_register_rest_endpoint`.
- The settings page under Settings (`breadcrumb-navxt`, capability `bcn_manage_options`, which the administrator role gains on `admin_init` and on activation), every tab and field as PHP prints them, its version and validity checks and messages, its saves (only the settings that differ from the defaults, the backup, `wp_kses()` of the templates), undo, reset and fix, with the adminKit scripts and style.
- Activation stores the empty options and the version as `install()` does; uninstalling deletes the three options.
- The Settings link on the Plugins screen.
- Fuzz targets `FuzzTemplate`, `FuzzDecodeJSON`, `FuzzBlockAttrs`, `FuzzEscAttr`, `FuzzAddQueryArg`, `FuzzSlashes` and `FuzzVersionCompare`.

## Not yet ported

- The legacy widget `bcn_widget` and its filters. SDK 0.9 registers a plugin's widgets, but HyScribe 0.2.13 does not save a plugin widget's own form yet.
- `bcn_display()` and the other template functions: a HyScribe theme cannot call a plugin's functions; themes use the block or `tha_breadcrumb_navigation`.
- The settings page's help tabs, with the import, export and reset form they hold (hyscaler/HyScribe#84); the reset itself is ported.
- The migration of settings from versions before 7.0 (`opts_upgrade()`), the network admin of multisite, and the dismissal of the one dismissible message (`wp_ajax_mtekk_admin_message_dismiss`), which shows again until the unknown legacy settings are saved away.
- Post types and taxonomies other than `post`, `page`, `attachment`, `category`, `post_tag` and `post_format`: the host serves no registry of post types (and the port does not use SDK 0.9's taxonomy reads yet), so their settings, crumbs and type archives are left out, with `bcn_show_cpt_private`, `bcn_show_tax_private` and `post_type_archive_title`.
- Hooks with objects or for PHP code: `bcn_before_fill`, `bcn_after_fill`, `bcn_before_loop`, `bcn_breadcrumb_trail_object`, `bcn_allowed_html` and `mtekk_adminkit_allowed_html` (the allowed HTML is PHP's, `data/allowed-html.json`), `bcn_default_hierarchy_parent_first`, `bcn_settings_init`, `bcn_opts_update_prebk`, `bcn_opts_update_to_save`, the settings page's `bcn_after_settings_tab_*` and `bcn_settings_*` hooks and `bcn_settings_to_export`.
- Titles come from `the_title_attribute()`, which the host answers for published posts only; a private or draft post shown to its editor has its raw title, without "Private: ".
- A post's date crumbs come from its GMT date in the site's zone now, as the host serves no `post_date`: a post written before the site's zone changed shows the date in the new zone.
- Inside a block template the trail is the page's: the host does not serve the global post of a Query Loop there (`in_the_loop()`, `get_the_ID()`).
- The post route is registered for every user and answers PHP's `rest_no_route` to users who cannot edit posts, as the host registers routes in `init`; the REST index lists it for them.
- Texts are English only.

## Hosts

Tested end to end on HyScribe 0.2.8 (installed unsigned, activated from the Plugins screen) beside PHP WordPress 7.2 with the original plugin over the same Theme Test Data database, with five blocks in the header template part: activation stored the options, the version and the capability as PHP does; the blocks of 27 pages with plain permalinks, 23 pages with `/%postname%/` and 23 with dated permalinks, and 24 pages in each of 11 stored option states (author name formats, custom and hostile templates, each hierarchy, roots) matched PHP's markup with only the URLs mapped, but for one post of the date hierarchy written before the fixture's zone changed (see above); the REST route matched for a visitor and the administrator; the settings page matched PHP's and loads its scripts.

On 0.2.8 an extension block's render callback was not called, so the port then rendered the block through `render_block_bcn/breadcrumb-trail`; HyScribe calls it from v0.2.9 on, and the port no longer adds that filter. The settings form's save, undo, fix and reset answered 501 there, as an extension's page got no query arguments but `page` and no POST; SDK 0.9 serves both. The REST route answered `null` where PHP sends an empty body for a post that does not exist.

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `go test -cover ./bcn/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]`. The goldens are recorded with `reference/golden.sh default|ttd` and `reference/admin.sh default|ttd` against the PHP oracle of HyScribe's `reference/default-install/php.sh`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
