# HyScribe Click to Chat

Drop-in port for Click to Chat 4.49 by HoliThemes, GPLv2 or later.

HyScribe Click to Chat is a HyScribe plugin, written in Go, that ports the WordPress plugin Click to Chat ("Click to Chat for WhatsApp"): the floating WhatsApp button, its greetings dialog, the group and share buttons, the shortcodes and the settings page. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Click to Chat 4.49, https://wordpress.org/plugins/click-to-chat-for-whatsapp/
- Pinned archive: https://downloads.wordpress.org/plugin/click-to-chat-for-whatsapp.4.49.zip (SHA-256 3d32d94406ced30e8f273ca7a9795807f7cc4a67a86366d9c2029ef90d495ca1)
- Original author: HoliThemes (plugin header and readme).
- Original licence: GPL-2.0-or-later. The readme.txt says "License: GPLv2 or later"; the plugin header says "License: GPL2" and holds no notice of its own. As the readme grants "or later", the port takes it under version 3 or later.
- This port is AGPL-3.0-or-later. A package carries the notices of the files it ships in [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

HyScribe Click to Chat is an independent port. It is not made, endorsed, sponsored or supported by HoliThemes or WhatsApp, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the `ht_ctc_*` options and the `ht_ctc_pagelevel` post meta, the shortcodes, the script and style handles, the settings page slug `click-to-chat`, the REST namespace `click-to-chat-for-whatsapp/v1` and the `ht-ctc` and `ctc_` classes) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

The plugin's free features as a Go plugin component built with TinyGo (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), matched against PHP Click to Chat 4.49 on WordPress 7.2 over 73 recorded cases (65 pages, 46 shortcodes, 10 settings route calls, two activations), the settings screen in 4 states, and its own copies of PHP and WordPress functions (`wpautop()`, `strip_tags()`, `wp_strip_all_tags()`, `sanitize_textarea_field()`, `html_entity_decode()`, `htmlentities()`, `json_decode()`, `json_encode()`, `intval()`, `is_numeric()`, `wp_is_mobile()` and others) against 1417 more:

- The floating button on `wp_footer`, `get_footer` or `wp_head` as `chat_load_hook` sets it, in every free style (1, 2, 3, 3_1, 4, 5, 6, 7, 7_1, 8 and 99), fixed or absolute, with its sides and offsets, separate mobile settings, desktop and mobile display, call to action and its hover, show or hide kinds, z-index, wrapper tag, aria setting, notification badge, entry effects and animations.
- The number, pre-filled message and call to action with the `{url}`, `{title}` and `{site}` placeholders, the URL target and structure (web, `wa_colon` and custom URLs), the webhook and the Google Analytics, Tag Manager, Meta Pixel and Ads settings, printed for `app.js` in `ht_ctc_chat_var` and the button's data attributes.
- The free greetings dialogs (greetings 1 and 2) with their header, main and bottom content, header image and online status, opt-in, call to action styles, position, size, initial state and device.
- The display rules: global show or hide, the post ID and category lists, the post types and page kinds, devices, page builder previews, and the page level settings stored in the post meta `ht_ctc_pagelevel`.
- The group and share buttons with their own styles and settings, and the shortcodes `[ht-ctc-chat]`, `[ht-ctc-group]` and `[ht-ctc-share]` with their attributes, and the earlier version's `[chat]` on a site migrated from it.
- The custom CSS setting, cleaned as the plugin cleans it, with the stylesheet `main.css` and the scripts `app.js`, `group.js` and `share.js`, enqueued as PHP enqueues them.
- Activation: the options and their defaults as `HT_CTC_DB` writes them; uninstall deletes the plugin's options when its delete setting is on.
- The settings page (`admin.php?page=click-to-chat`) for `manage_options`, with the plugin's settings app, its fields and the phone field's country names, and its REST routes `save-settings` and `get-fields` with the plugin's schema, sanitizer, conflict check and revisions.
- Fuzz targets (`go test -fuzz`): `FuzzSanitizePatch`, `FuzzRequestedGroups`, `FuzzText`, `FuzzCSS`, `FuzzNumbers`, `FuzzNames` and `FuzzJSON`.

## Not ported

- The Pro upgrade offers: the settings page is the one PHP shows with the Pro add-on present, so its upsell cards, the Pro features tab and the upgrade links are left out. Pro's own features are not part of the free plugin.
- The deactivation feedback survey, the admin notices, the review prompt and the first-run redirect.
- The page level settings box on the post editor: settings stored in `ht_ctc_pagelevel` are honoured, but the box to edit them is not shown.
- The WooCommerce buttons and pre-filled messages on product and shop pages: HyScribe serves no WooCommerce. Their settings are kept and saved.
- Shortcodes in text widgets (`widget_text`), and shortcodes inside the greetings' content, which stay as written: an extension cannot run `do_shortcode()`.
- The upgrade of settings stored by a version before 4.49, and the migration from the earlier interface (`ccw_options`): the port replaces 4.49 only.
- Two images the plugin bundles without a licence of their own: style 5's default photo (`new_style8.jpg`) and greetings 1's background pattern (`wa_bg.png`). Where a site uses them, the image does not load.
- The plugin's font files, unminified sources and earlier interface's files, which the free features do not load.

## Differences

- `{title}` on a date or post type archive is "Archives", where PHP gives `get_the_archive_title()`, which the host does not serve; on a custom taxonomy's archive it is empty, as the manifest cannot name every taxonomy. A post's title is `the_title_attribute()`, so markup in a title is stripped where PHP escapes it.
- `[ht-ctc-group]` and `[ht-ctc-share]` print nothing while the group or share feature is off, where PHP leaves the shortcode as written; `[chat]` works under that name only.
- The settings app is loaded as a classic footer script, where the plugin loads it as a script module; the media picker and the rich text editor for the greetings are not available, and the greetings content is edited as plain text. SDK 0.9 serves script modules and `wp_enqueue_media()` on an extension's admin page, which the port does not use yet.
- The settings routes' nonce is the host's: it checks the `wp_rest` nonce of a cookie's request before any route, so the plugin's own `X-WP-Nonce` check is not repeated. The filters `ht_ctc_fh_settings_data_groups` and `ht_ctc_fh_settings_schema_tree` are not applied, and the routes' messages are in English.
- The admin menu's icon is the dashicon `dashicons-whatsapp`, where the plugin gives its own WhatsApp mark as an SVG data URI, which the host does not take.
- The admin locale is the site's (`get_locale()`), as the host does not serve `get_user_locale()`.
- `sanitize_textarea_field()`, `esc_url_raw()` and `sanitize_file_name()` are the port's own: the last leaves out `remove_accents()`, which changes nothing for the plugin's ASCII template and style names. Emoji are not encoded on save, as HyScribe's tables are `utf8mb4`.
- Uninstall deletes the options only, not the `ht_ctc_pagelevel` post meta or the plugin's transients.

## Waits on the host

- `do_shortcode()` for extensions (hyscaler/HyScribe#30): shortcodes in text widgets and in the greetings' content.
- `get_the_archive_title()` and `get_user_locale()` through `context.get`.
- A menu icon given as an SVG data URI, as `add_menu_page()` takes it.
- `sanitize_textarea_field()` through `context.get`, which the port does itself meanwhile.

## Testing

- `go test -cover ./ctc/` runs every golden row against the port's code natively, with the host's answers PHP recorded; `go vet ./...` and `gofmt -l .` are clean.
- `reference/golden.sh` records the goldens in HyScribe's PHP oracle (see its header): `tests/golden/cases.jsonl.gz` from `reference/cases.php` through `reference/case.php`, `tests/golden/helpers.jsonl.gz` from `reference/helpers.php`, and `tests/golden/admin.jsonl.gz` with the settings page's data in `ctc/data/` from `reference/admin-data.php`.
- `reference/e2e.sh` installs the package into a HyScribe release over a fresh fixture database and compares the stored options, the pages of the cases, the settings routes and the settings screen with the goldens. On the v0.2.8 release over the Twenty Twenty-Five fixture, the activation's options, 64 pages, 10 settings route calls and the settings screen in 4 states match PHP. The chat is moved to `wp_head` there, as a block theme's pages do not fire `wp_footer` to extensions (hyscaler/HyScribe#81), so the group and share buttons, which print on `wp_footer` only, are not compared. HyScribe fires `wp_footer` for extensions on block themes from v0.2.10 on.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
