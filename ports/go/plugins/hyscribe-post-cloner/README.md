# HyScribe Post Cloner

Drop-in port for Post Duplicator 3.0.20 by Metaphor Creations (metaphorcreations), GPL-2.0-or-later.

HyScribe Post Cloner is a HyScribe plugin, written in Go and built with TinyGo, that ports the WordPress plugin Post Duplicator: a utility that duplicates any post type with its taxonomies, custom fields and featured image. HyScaler is the author of this port.

## Credit

- Original: Post Duplicator 3.0.20, https://wordpress.org/plugins/post-duplicator/
- Pinned archive: https://downloads.wordpress.org/plugin/post-duplicator.3.0.20.zip (SHA-256 43a7e91b887454346831936bddf2817709c8d77182367b1da785d3cca546e6f2)
- Original author: Metaphor Creations (metaphorcreations), copyright Meta4Creations
- Original licence: GPL-2.0-or-later. The plugin header says "License: GPL-2.0+" and the readme.txt says "License: GPL2"
- This port is AGPL-3.0-or-later

## Independence

HyScribe Post Cloner is an independent port. It is not made, endorsed, sponsored or supported by Metaphor Creations, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the option `mtphr_post_duplicator_settings`, the capabilities `duplicate_posts` and `duplicate_others_posts`, the REST namespace `post-duplicator/v1`) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

All logic is implemented as pure Go in the `pc` package, testable natively with `go test`, behind the `pc.Wp` interface that declares every WordPress call the plugin makes:

- `pc.Duplicate()`: the core duplication function matching PHP's `perform_duplication()`, copying post fields (title, slug, content, excerpt, status, author, date, parent, menu order, comment status, ping status, password, MIME type), with configurable title/slug suffixes, status, post type conversion, author assignment and date handling
- `pc.UserCanDuplicate()`: the permission check matching PHP's `user_can_duplicate()`, with the `duplicate_posts` and `duplicate_others_posts` capabilities and the per-status settings for other users' posts
- `pc.ParseSettings()` and `pc.DefaultSettings()`: the `mtphr_post_duplicator_settings` option, every field the PHP plugin reads from it
- `pc.RowAction()` and `pc.SettingsLink()`: the row action link and the Plugins screen's Settings link
- Taxonomy copying with the disabled taxonomies (`post_translations`, `post_format`)
- Meta copying with the excluded keys (`_elementor_css`, `_elementor_element_cache`, `_edit_lock` plus user-configured keys), and the serialized object filter (CWE-502)
- Publish capability enforcement: a user without the destination type's publish capability gets `pending` instead of `publish`/`future`/`private`
- KSES filtering for users without `unfiltered_html`
- Activation stores the default settings and grants `duplicate_posts` to administrator, editor, author and contributor, and `duplicate_others_posts` to administrator
- Fuzz targets `FuzzParseSettings`, `FuzzEscHTML` and `FuzzIsSerializedObject`

## Wired today

SDK 0.8 wires:

- Activation stores the default settings and grants the `duplicate_posts` and `duplicate_others_posts` capabilities to the standard roles
- The settings page under Settings > Post Duplicator with 5 tabs (General, Defaults, Post Types, Permissions, Advanced), saved through the form's POST with nonce verification, merging into the stored option so keys the form does not set (like `post_types_config`) are preserved
- The Settings link on the Plugins screen, appended to the host's action links object
- The `plugin_action_links_post-duplicator/m4c-postduplicator.php` filter

The REST routes, the row actions, the bulk actions and the Gutenberg button are pure code over `pc.Wp`, whose methods are the WordPress calls the host must offer. Not wired: until the host has them, the plugin does not add the link or serve the route.

Host features HyScribe needs for the duplication, each by its WordPress name:

- `register_rest_route()` with POST callbacks that write posts (the SDK's REST interface today only serves GET routes whose callbacks read)
- `wp_insert_post()` of any post type (the SDK's `posts.insert` on the development branch only serves an extension's own registered types, not core's `post`, `page` or other plugins' types)
- `get_post()` with all fields, `get_post_meta()`, `get_post_custom_keys()`, `add_post_meta()`, `delete_post_meta()` under a meta grant that names no keys (it copies every key of a post)
- `get_object_taxonomies()`, `wp_get_object_terms()`, `wp_set_object_terms()`
- `set_post_thumbnail()`, `get_post_thumbnail_id()`
- `get_post_type_object()` with capabilities
- `current_user_can()` with a post type's capability, `get_current_user_id()`
- `wp_kses_post()`, `sanitize_title()`, `current_time()`
- The filters `post_row_actions` and `page_row_actions`

## Not yet ported

- The React-based modal interface for single, bulk and multiple clone duplication (the port uses a server-rendered settings page)
- The Gutenberg editor toolbar button (`enqueue_block_editor_assets`)
- The `admin_post_mtphr_quick_duplicate` PHP fallback handler
- The settings page's React app (MtphrSettings framework) and its REST route at `MtphrPostDuplicator/v1/settings`
- The upgrade notices and version tracking
- Integrations: Divi, WPML, WooCommerce review count exclusion, The Events Calendar, Simple Custom Post Order
- The date offset feature
- The search-terms, parent-posts and users REST endpoints
- Translations (strings go through the host's translation call when wired)

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `go test -cover ./pc/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
