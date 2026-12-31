<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# HyScribe Sitemap Page

Drop-in port for WP Sitemap Page 1.9.6 by Tony Archambeau, GPL-2.0-or-later.

HyScribe Sitemap Page is a HyScribe plugin, written in Go and built with TinyGo, that ports the WordPress plugin WP Sitemap Page: an HTML sitemap generator using the `[wp_sitemap_page]` shortcode. HyScaler is the author of this port.

## Credit

- Original: WP Sitemap Page 1.9.6, https://wordpress.org/plugins/wp-sitemap-page/
- Pinned archive: https://downloads.wordpress.org/plugin/wp-sitemap-page.zip (SHA-256 3646ec638aeffbbfa1f1d6f804f4a66dda3fb35f6dcfd226f1aa53f6091d4888)
- Original author: Tony Archambeau
- Original licence: GPL-2.0-or-later. The readme.txt says "License: GPLv2 or later"; the plugin header holds no licence statement
- This port is AGPL-3.0-or-later

## Independence

HyScribe Sitemap Page is an independent port. It is not made, endorsed, sponsored or supported by Tony Archambeau, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the option names `wsp_*`, the shortcode `wp_sitemap_page`) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

All logic is implemented as pure Go in the `sp` package behind the `sp.Wp` interface, testable natively with `go test`:

- The `[wp_sitemap_page]` shortcode with `only`, `display_title`, `display_category_title_wording`, `only_private`, `sort` and `order` attributes
- Pages, posts by category (hierarchical tree), categories, tags, archives, authors, custom post types and custom taxonomies
- Post display template with `{title}`, `{permalink}`, `{year}`, `{monthnum}`, `{day}`, `{hour}`, `{minute}`, `{second}`, `{post_id}`, `{category}` variables
- Password-protected post exclusion when the setting is enabled
- Display-post-once logic to prevent a post in multiple categories from appearing twice
- Nofollow toggle on all links
- Exclude by page ID and content type (page, post, archive, author, custom post types, taxonomies)
- Copyright link toggle
- Settings page with two tabs (Settings and How to use), saved with nonce verification
- Activation stores default options (`wsp_posts_by_category` template, `wsp_exclude_cpt_archive` and `wsp_exclude_cpt_author` as "1")
- Fuzz targets `FuzzEscHTML`, `FuzzParseSettings`, `FuzzStripShortcodes` and `FuzzTemplate`

## Wired today

SDK 0.8 wires:

- Activation stores the default options
- The settings page under Settings > WP Sitemap Page with its save and nonce verification
- The `[wp_sitemap_page]` shortcode (registered, but see below)
- The plugin row meta links

## Not yet wired

The shortcode's data calls are not served by the host to plugins, so the sitemap renders empty. The logic is correct (tested via `fakeWp`), but the following WordPress functions return nothing through `context::get`:

- `wp_list_pages()` for the pages list
- `get_categories()` and `get_posts()` for posts by category
- `get_tags()` for the tags list
- `wp_get_archives()` for the archives list
- `wp_list_authors()` for the authors list
- `get_post_types()` and `get_taxonomies()` for custom post types and taxonomies
- `get_terms()` for taxonomy terms

The settings page's tabs use `&tab=`, which HyScribe serves from v0.2.9.

## Not yet ported

- The Gutenberg block
- Translations (strings go through the host's translation call when wired)

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `go test -cover ./sp/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
