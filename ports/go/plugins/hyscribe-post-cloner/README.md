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

SDK 0.9 wires:

- Activation stores the default settings and grants the `duplicate_posts` and `duplicate_others_posts` capabilities to the standard roles
- The settings page under Settings > Post Duplicator with 3 tabs (General, Defaults, Advanced), saved through the form's POST with nonce verification, merging into the stored option so keys the form does not set (like `post_types_config`) are preserved
- The Settings link on the Plugins screen, appended to the host's action links object
- The `plugin_action_links_post-duplicator/m4c-postduplicator.php` filter
- The "Duplicate" link in `post_row_actions` and `page_row_actions`, with a nonce-protected URL to `admin-post.php`; shown only when the current user has the `duplicate_posts` capability and the per-status settings allow it
- The `admin_post_mtphr_quick_duplicate` handler: verifies the nonce, reads the post, duplicates it with the default settings via `pc.Duplicate()`, and redirects to the post list with `?duplicated=1` or `?duplicated=0`
- The full `hostWp` adapter that implements `pc.Wp` over the SDK: `query.GetPost` for reading posts, `posts.Insert` for creating them, `meta.Get`/`meta.Add`/`meta.Delete` for custom fields, `attachments.ThumbnailID` and `meta.Update` for featured images, `terms.SetObjectTerms` for taxonomies, `auth.CurrentUser` and `auth.UserCan` for permissions, `clock.CurrentTime` for dates, and `context.Get` for `get_post_field`, `get_object_taxonomies`, `wp_get_object_terms`, `get_post_type_object`, `sanitize_title`, `wp_kses_post`, `get_post_custom_keys`, `admin_url` and `wp_safe_redirect`

Manifest grants: `[capabilities] core_posts = ["page"]` and `post_writes = ["admin"]` for inserting posts on admin screens, `[meta] keys = ["_thumbnail_id"]` for featured image handling.

Note: duplication is wired but not yet validated on a real HyScribe runtime. `posts.Insert` may not work for core types until a future runtime release.

## Not yet ported

- The React-based modal interface for single, bulk and multiple clone duplication (the port uses a server-rendered settings page)
- The Gutenberg editor toolbar button (`enqueue_block_editor_assets`)
- The settings page's React app (MtphrSettings framework) and its REST route at `MtphrPostDuplicator/v1/settings`
- Post Types and Permissions tabs (need SDK support for per-post-type configuration and role capability management)
- The upgrade notices and version tracking
- Integrations: Divi, WPML, WooCommerce review count exclusion, The Events Calendar, Simple Custom Post Order
- The date offset feature
- The search-terms, parent-posts and users REST endpoints
- The bulk action handler
- Translations (strings go through the host's translation call when wired)

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `go test -cover ./pc/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
