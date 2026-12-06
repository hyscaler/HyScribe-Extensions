# HyScribe Quick Clone

Drop-in port for Duplicate Page, as a HyScribe plugin component (id `hyscribe-quick-clone`, replaces `duplicate-page/duplicatepage.php`). Author: NetTantra Technologies.

## Credit

- Original: Duplicate Page 4.5.9, https://wordpress.org/plugins/duplicate-page/ (plugin URI https://duplicatepro.com/)
- Authors as the original states them: its plugin header names `mndpsingh287` (author URI https://profiles.wordpress.org/mndpsingh287/) and its `readme.txt` lists `mndpsingh287` as its contributor. The archive carries no other copyright notice
- Licence, with the exact statements found: `duplicatepage.php` says `License: GPLv2`; `readme.txt` says `License: GPLv2 or later` (License URI http://www.gnu.org/licenses/gpl-2.0.html). The readme declares "or later", so the plugin is taken as GPL-2.0-or-later (HyScribe's ADR 0004 amendment of 2026-12-04) and this port is AGPL-3.0-or-later
- Pinned archive: https://downloads.wordpress.org/plugin/duplicate-page.zip (wordpress.org keeps no archive of 4.5.9 under its version number), SHA-256 `021efd37f011dbee266de4007fa12b4747f0aaa340049179cbad13518ac3e2d1`
- This port is independent. It is not made, reviewed or endorsed by the original's authors, and its name and description are our own

## What is ported

- `dt_duplicate_post_as_draft()` and `duplicate_edit_post()` (`copy.rs`): the nonce check, the three rights checks, the new post's twelve fields (the status, suffix, block editor slashing and redirect its settings say), its terms, its meta (with the serialized object filter and the `duplicate_page_safe_meta_prefixes` filter) and where the click goes
- The links (`links.rs`): the row action of posts and pages, the classic editor's publish box button, the block editor's script data and the admin bar item
- The settings page (`page.rs`): its form, what a submitted form stores (`htmlentities()` then `sanitize_text_field()`) and the script that sends the browser back
- The option `duplicate_page_options` and the defaults activation stores (the component's `activate`)

Every part is checked against what PHP WordPress 7.1.5 with Duplicate Page 4.5.9 does (`reference/golden.sh` writes `tests/golden/`): 62 copy cases with every WordPress call PHP makes and its answer, 272 link rows, the settings page in 16 states and 26 form values, activation in 6 states, `intval()`, and `htmlentities()` for every code point below U+3000.

## What is left out

- The review request the settings page prints, its AJAX close handler, the link to the paid edition, the Donate link and the plugin's settings link on the Plugins screen
- Compatibility code for other plugins: Elementor's CSS regeneration, Breakdance's timestamps and The Events Calendar's update
- Translations (`languages/`); strings go through the host's translation call
- The editor script and style are packaged in `public/`; the settings page's own script and style are not

## Wired today

SDK 0.7 reaches only the activation defaults, so the component stores them and nothing else: the action, its links and the settings page are pure code over `copy::Wp`, whose methods are the WordPress calls the host must offer. Not faked: until the host has them, the plugin does not add the link or serve the action.

Host features HyScribe needs, each by its WordPress name:

- `admin_action_{$action}` for `admin.php?action=dt_duplicate_post_as_draft`, with `$_GET`, `$_POST` and `$_REQUEST` read in an action
- `wp_insert_post()` of any post type, `get_post()`, `get_post_type_object()`, `get_object_taxonomies()`, `wp_get_object_terms()`, `wp_set_object_terms()`, `get_post_custom_keys()`, `get_post_meta()` of every key and `update_post_meta()` under a meta grant that names no keys (it copies every key of a post)
- `wp_verify_nonce()`, `wp_create_nonce()`, `current_user_can()` with a post, in actions and on pages
- `wp_redirect()` with `exit` and `wp_die()` from an action, `admin_url()` and `esc_url_raw()`
- the filters `post_row_actions` and `page_row_actions`, the actions `post_submitbox_misc_actions`, `admin_head` and `wp_before_admin_bar_render` with the admin bar's nodes, and `apply_filters( 'duplicate_page_safe_meta_prefixes' )`
- for the settings page: `wp_nonce_field()`, `$_POST` and `$_GET` on a page, `update_option()`'s changed answer, the page's inline script, and `get_queried_object()`'s post type in the admin bar

## Security

Duplicate Page's changelog records security fixes in 4.4.3, 4.4.4, 4.4.6, 4.4.7, 4.5.8 and 4.5.9 (a role check replaced by a capability check), and 4.5.9 added the serialized object filter. The port checks the nonce first, then PHP's three rights checks, and refuses more than PHP does, where 4.5.9 still copies too much:

- a user with `edit_others_posts` copies any post of any type, so an editor copied a private post of a type they have no rights over (`editor-secret` in the goldens) and a type with no screen (`editor-hidden`): the port needs the right to read the source (`read_post`), the type's right to create posts and a type with `show_ui` (or an attachment, as the admin bar item allows)
- the copy takes the status of the settings whoever asks, so a role with `edit_others_posts` and no `publish_posts` published (`pre-rich-publish`): the port makes it `pending` there
- a `wp_insert_post()` that fails with the id 0 goes on in PHP to write terms to object 0: the port stops

Each of these is a test in `src/tests/harden.rs` that shows PHP allowing the case and the port refusing it.

Settings text containing `<` after the form's `htmlentities()` cannot occur, and a nonce containing `<` is refused where PHP strips its tags and might accept it.

## Building

`build.sh [out folder]` builds `hyscribe-quick-clone-4.5.9.hyx` (needs `rustup target add wasm32-wasip2`, curl, unzip, zip and sha256sum; `DUPLICATE_PAGE_ZIP=<file>` reads the pinned archive from a file). Goldens: `reference/golden.sh` over HyScribe's PHP oracle. Fuzz: `cd fuzz && cargo +nightly fuzz run text`.
