<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# HyScribe Post Cloner changelog

## 3.0.20 (SDK 0.9 upgrade)

Upgraded from SDK 0.8 to SDK 0.9. Duplication is wired through the host but
not yet validated on a real HyScribe runtime (posts.Insert may not work for
core types until a future runtime release):

- The "Duplicate" link in `post_row_actions` and `page_row_actions`, with nonce-protected URLs; shown when the user has `duplicate_posts` and the per-status settings allow it
- The `admin_post_mtphr_quick_duplicate` handler: nonce verification, duplication via `pc.Duplicate()`, redirect to the post list
- The full `hostWp` adapter that implements `pc.Wp` over the SDK, connecting every WordPress call the plugin makes to the host's interfaces
- Manifest grants: `core_posts`, `post_writes`, `_thumbnail_id` meta key
- New permissions: `core_posts = ["page"]` for reading core types, `post_writes = ["admin"]` for creating posts on admin screens
- Additional tests for row actions, taxonomy copying, thumbnail copying, author settings and permission checks (42 tests, 79% coverage)

## 3.0.20 (initial port)

Port of Post Duplicator 3.0.20 for HyScribe SDK 0.8. All duplication logic
implemented as pure Go in the `pc` package, tested natively. Activation stores
the default settings and grants capabilities. The settings page under
Settings > Post Duplicator is wired with its save and the Plugins screen's
Settings link. The REST routes, row actions and Gutenberg button wait for SDK
features the README lists.
