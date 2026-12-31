# HyScribe Lightbox

Drop-in port for Firelight Lightbox 2.3.27 (formerly Easy FancyBox) by FirelightWP, GPLv3.

HyScribe Lightbox is a HyScribe plugin, written in Go and built with TinyGo, that ports the WordPress plugin Firelight Lightbox: the FancyBox lightboxes for images, galleries, videos, PDFs, SVGs, iframes and inline content, their settings screen and the lightbox panel of the block editor. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Firelight Lightbox 2.3.27, https://wordpress.org/plugins/easy-fancybox/
- Pinned archive: https://downloads.wordpress.org/plugin/easy-fancybox.2.3.27.zip (SHA-256 e7090c0180974aa5c9bd4dbcfa79cd2971b569daf0308f4a28508e8762bd657b)
- Original author: FirelightWP (plugin header and readme), earlier RavanH, whose copyright FancyBox Classic Reloaded carries.
- Original licence: GPL-3.0-only. readme.txt says "License: GPLv3" (https://www.gnu.org/licenses/gpl-3.0.html) and the plugin header grants "the GNU General Public License version 3"; no file of the archive grants a later version.
- This port is GPL-3.0-only, as GPL-3.0-only code cannot become AGPL-3.0-or-later: its manifest and every file's SPDX header say so, and its package carries the GPL version 3 as `LICENSE`. A package carries 62 files of the original unchanged, listed with their SHA-256 in [public.sha256](public.sha256) and copied by `build.sh` from the verified archive, never kept in this repository: FancyBox 1.3.28 and 1.5.4 (MIT or GPL), fancyBox 2.2.0 (GPLv3), jQuery Easing (BSD), jQuery Metadata and Mousewheel (MIT), DOMPurify 3.5.1 (Apache-2.0 or MPL-2.0), the settings screen's script and stylesheet, the block editor's panel and two images, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).
- Shared helpers: the `hs` layer and the PHP, JSON, escaping and tag stripping helpers (`php.go`, `json.go`, `esc.go`, `strip.go`) come from this repository's own AGPL-3.0-or-later ports (Cookie Notice, TOC Plus). Their copyright holder also licenses them under GPL-3.0-only for this port, so they can ship with GPL-3.0-only code; they stay AGPL-3.0-or-later in the other ports. `reference/e2e.py` drives Chromium with the Browser class of the Contact Forms port's `reference/browser.py`, which it loads at run time and does not copy.

## Independence

HyScribe Lightbox is an independent port. It is not made, endorsed, sponsored or supported by FirelightWP, and the names Firelight, Easy FancyBox and FancyBox belong to their owners. Compatibility identifiers (the plugin file in `replaces`, the `fancybox_*` options and `easy_fancybox_version`, the settings group `firelight-settings-group`, the page slug `firelight-settings`, the hook `easy_fancybox_inline_script`, the style and script handles, the CSS classes and the `efb_i18n`, `settings` and `firelight` variables) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

Firelight Lightbox 2.3.27 as a plugin component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.15 or later), its logic in the package `lbx` and checked against PHP Firelight Lightbox 2.3.27 on WordPress 7.2:

- The front end for each script version, FancyBox Legacy (1.3.28), Classic Reloaded (1.5.4) and V2 (2.2.0): the styles and scripts with PHP's handles, dependencies, versions (time() under `WP_DEBUG`) and footer placement, the easing, mousewheel and metadata scripts and fancyBox 2's helpers when their options ask for them, the inline styles, the `efb_i18n` translations and the inline script byte for byte, which other extensions may change through the `easy_fancybox_inline_script` filter.
- The detection the inline script does in the browser: the media types with their auto detection, the selectors and exclusions, galleries, auto click and the delay.
- The Lightbox menu (position 85, `dashicons-format-image`) and its settings screen with every section and field of each version, as PHP prints it, for users who may `manage_options`; others are refused.
- Every setting registered in `firelight-settings-group` with PHP's sanitizers (`wp_validate_boolean`, `intval`, `sanitize_text_field`, `sanitize_hex_color`, the plugin's number and colour sanitizers), so a save through `options.php` stores what PHP stores, invalid input included.
- The screen's script and stylesheet, on that screen only, and the Plugins screen's Settings link.
- The block editor's lightbox panel for the image and gallery blocks (`build/index.js` with its dependencies and the `firelight` object) on `enqueue_block_editor_assets`, when the panel is on.
- Uninstall deletes the options the original's uninstall deletes.

## Differences

- `fancybox_scriptPriority` is not followed: the port's hooks are added at priority 10, the default, as an extension's priorities are fixed when it loads.
- The core image block's own lightbox is not turned off (`fancybox_disableCoreLightbox`): an image block whose lightbox is enabled gets both. See Hosts.
- The conditional stylesheet for Internet Explorer 8 and older (`fancybox-ie`, with `fancybox_compatIE8`) is not printed: the SDK takes no `conditional` data for a style, and browsers since Internet Explorer 10 skip it anyway.
- The settings screen is a top level menu without its submenu: the `Settings` entry has the menu's own slug, which the SDK refuses, and `Go Pro` is left out. Its sale banner shows always, as the review notice that hides it is left out, and the `settings` object's `openModal` is empty.
- An array posted to a colour field stores an empty text, where PHP stops with a TypeError and stores nothing.
- A save writes a row for every posted field, where PHP writes none for a value equal to the setting's default: the SDK's `register_setting` takes no default (see Hosts). The values read back are the same.
- The package's files are served from `/wp-content/plugins/hyscribe-lightbox/`, as HyScribe serves every renamed port's files, not from `/wp-content/plugins/easy-fancybox/`.

## Not ported

- The email opt-in notice and its Ajax action (`efb-optin-action`), which send the administrator's name and email address to Mailchimp, with its script `inc/admin-notice.js`.
- The review request notice and its Ajax action (`efb-review-action`), and the date it saves on `wp_loaded`.
- The Pro landing page (`firelight-pro`), the Pro lightbox's settings and the purchase script.
- `upgrade.php`, the upgrade routines of versions before 2.3.27; the port reads the options as 2.3.27 leaves them.
- Multisite.

## Hosts

Checked against HyScribe 0.2.15 (SDK 0.9). What the original does that the host does not serve yet:

- `remove_filter( 'render_block_core/image', 'block_core_image_render_lightbox', 15 )` and `wp_dequeue_script_module( '@wordpress/block-library/image' )` on `wp_enqueue_scripts` at 99: PHP takes the core image lightbox off. HyScribe renders it itself (`crates/hyscribe-render/src/lightbox.rs`, from `crates/hyscribe-render/src/template.rs` line 634), the core filters an extension may remove are `CORE_FILTERS` of `crates/hyscribe-ext/src/calls.rs` (line 495), which does not list it, and no SDK call dequeues a script module.
- The filter `wp_theme_json_data_user`: PHP hides the core lightbox's control in the block editor through it. HyScribe does not apply it to extensions (no use outside a test in `crates/`).
- `register_setting()`'s `default` (and `show_in_rest`): PHP compares a save with the default and writes nothing when it is the same. The SDK's arguments are only the type, label and description (`register_setting` in `crates/hyscribe-ext/src/calls.rs`, line 5168), so HyScribe's `options.php` stores the value.
- The screen a save sends back to: PHP's `options.php` sends the browser to `admin.php?page=firelight-settings&settings-updated=true`, which shows the screen with "Settings saved.". HyScribe stores the settings and answers 501 there, as an extension's page asked with `settings-updated` is served only under Settings (`page_argument` in `crates/hyscribe-http/src/admin.rs`, line 614).
- `add_settings_section()`'s arguments `before_section`, `after_section` and `section_class`, which the original's sections use: not in the SDK, so the port prints the whole form itself, with its own count for `wp_unique_id()`.
- `add_submenu_page()` with the parent's own slug, which WordPress shows as the menu's first entry: the SDK refuses a slug the extension already added.
- `enqueue_block_assets`: not fired to extensions; PHP hooks it only in the admin, so the port uses `enqueue_block_editor_assets`, which reaches the same page.
- A style's `conditional` data (`wp_style_add_data( 'fancybox-ie', 'conditional', 'lt IE 9' )`): `add_data` serves only `rtl` and `suffix` for styles (`crates/hyscribe-http/src/extensions/theme.rs`, line 1448).
- Hook priorities read from an option (`fancybox_scriptPriority`): an extension's hooks are added once, when it loads.

Tested end to end on HyScribe 0.2.15 (installed unsigned with its grants approved, activated from the Plugins screen) beside PHP WordPress 7.2 with the original plugin, each over a fresh default install database, in the headless Chromium of HyScribe's pinned Playwright image (`reference/e2e.sh`): on a page with an image, a core gallery of three, a YouTube link and a PDF link, for each of the three versions, the plugin's script and style tags, the links' classes and groups, and the lightbox each click opens (the image, the gallery with next and previous, the video's frame, the PDF) matched PHP's, with no console errors on either side. The settings screen's form matched PHP's byte for byte for the administrator, an editor was refused (403) on both, the block editor's `firelight` object and tags matched, and a save with changed and invalid fields stored the same values as PHP (with the rows of defaults above), HyScribe then answering 501 as above.

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]` (`LIGHTBOX_ZIP=<file>` reads the pinned archive from a file), then `go test -cover ./lbx/`. The goldens are recorded with `reference/golden.sh` against the PHP oracle of HyScribe's `reference/default-install/php.sh`. `reference/e2e.sh <HyScribe checkout> <release archive> <package.hyx>` runs the comparison above.

Goldens, compressed: `tests/golden/front.jsonl.gz` (136 front end cases over the three versions, each with its options and the styles, scripts, inline data, head and footer PHP printed), `tests/golden/admin.jsonl.gz` (the settings screen, its assets, the editor's assets, the menu and the action link in 4 states) and `tests/golden/sanitize.jsonl.gz` (4,002 rows: each setting's sanitizer over valid and invalid input and what `update_option()` stored). Fuzz targets: `FuzzJSON`, `FuzzNumeric`, `FuzzStripTags`, `FuzzSanitize` and `FuzzFront`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
