# HyScribe Clone and Republish

Drop-in port for Yoast Duplicate Post 4.7, for HyScribe's extension runtime. Package id `hyscribe-clone-republish`, crate `hyscribe-plugin-clone-republish`, SDK 0.7, `compatibility = "partial"`. Author: NetTantra Technologies. It replaces `duplicate-post/duplicate-post.php`, so a site's `active_plugins` entry and its `duplicate_post_*` options carry over.

## Credit and licence

- Original: Yoast Duplicate Post 4.7, https://wordpress.org/plugins/duplicate-post/ (archive https://downloads.wordpress.org/plugin/duplicate-post.4.7.zip, SHA-256 `8353825ecf9a6b6c40d0d386b05b16c7772c6a9b2c1c2fe9129d0ddc39a3a2bc`)
- Authors, as the original states them: "Enrico Battocchi & Team Yoast" (plugin header, `composer.json`); contributors `yoast` and `lopo` (`readme.txt`)
- Copyright, as its header states it: "Copyright 2020-2024 Yoast BV (email : info@yoast.com)"
- Licence, with the exact statements found: `readme.txt` says "License: GPLv2 or later" and "License URI: http://www.gnu.org/licenses/gpl-2.0.html"; `composer.json` says "GPL-2.0-or-later"; the notice in `duplicate-post.php` grants "version 2 of the License, or (at your option) any later version". The port is distributed under AGPL-3.0-or-later, which GPLv3 section 13 lets be combined with this code (HyScribe's ADR 0004).
- Bundled third-party part: Composer's autoloader under `vendor/composer` (Copyright (c) Nils Adermann, Jordi Boggiano; MIT). Not ported and not packaged.
- This port is an independent work of NetTantra Technologies. It is not made, endorsed or supported by the original's authors or by Yoast.

The original's copyright notices stay with the code taken from it. The package carries the original's `readme.txt` and `gpl-2.0.txt` under `public/`.

## What is ported

Pure code, each part matched against what PHP WordPress 7.1.5 answers with the original active (`reference/golden.php`, recorded by `reference/golden.sh` into `tests/golden/`):

- `copy`: the post array of a Clone and a New Draft (`duplicate_post_create_duplicate()`: title prefix and suffix through `sanitize_text_field()`, status and author by the user's capabilities, menu order increase, slug, password, content, excerpt and date options, parent), 62 cases (58 the post PHP inserts, one where PHP fails to insert, 2 PHP refuses and one the port does not follow); the meta keys it copies (the exclusion list with `*` read as the plugin's regular expression, full match), the taxonomies it copies the terms of; the post array, meta keys and terms of a Rewrite and Republish copy and the meta rows it writes, over 8 cases
- `handler`: the checks of the three link handlers in PHP's order (capability, the post asked for, the nonce of that post, the post's existence and state) and the redirect each sends, over 93 requests as each role, with good, wrong and missing nonces
- `permissions`: `Permissions_Helper`'s decisions (links displayed, Rewrite and Republish allowed, republish allowed) and the status the original gets on republish, over 504 states
- `upgrade`: `duplicate_post_plugin_upgrade()`: the options added on a first load, `copy_posts` for the roles that edit others' posts, and the migrations of older versions' options, run on activation and on a package upgrade, over 27 stored states; `version_compare()` over 5,329 pairs
- `php`: `(int)`, `is_numeric()`, `empty()` and `sanitize_text_field()` as PHP does them
- Fuzz targets `meta_keys` and `text`, and `build.sh` for the package

## What is left out

- The row actions, admin bar items, bulk actions, classic and block editor interfaces, the settings page, the notice and the columns: HyScribe does not fire `post_row_actions`, `page_row_actions`, `admin_bar_menu`, `admin_action_*`, `admin_notices`, `bulk_actions-*`, `manage_*_columns` or `add_meta_boxes` for extensions
- Creating the copy: the SDK writes new posts of an extension's own types only, with no `tax_input`, no updates of core posts, no `wp_set_object_terms()`, comments or attachment copies, so the plan is computed and not executed
- The `duplicate_post_*` actions and filters of the original, the `rest_after_insert_*` and `future_to_publish` republish hooks, the `dp-rewrite-republish` post status, the compatibility files for WPML, Jetpack and Elementor
- Copying children, attachments and comments (options `duplicate_post_copychildren`, `duplicate_post_copyattachments`, `duplicate_post_copycomments`)
- Text fields holding `<` (PHP's `strip_tags()`), meta lists that are regular expressions beyond `*`, and a Clone sent back to a referer other than an editor screen: refused, never guessed
