# HyScribe GTranslate

Drop-in port for GTranslate 5.0.2 by Translate AI Multilingual Solutions (GTranslate Inc.), GPLv2 or later.

HyScribe GTranslate is a HyScribe plugin, written in Go and built with TinyGo, that ports the WordPress plugin GTranslate: a language switcher that translates a site through Google Translate. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: GTranslate 5.0.2, https://wordpress.org/plugins/gtranslate/
- Pinned archive: https://downloads.wordpress.org/plugin/gtranslate.5.0.2.zip (SHA-256 69412a9b355f83810b59fc08dd93d44782128ea015b58c6a4b2d05b9111959ad)
- Original author: Translate AI Multilingual Solutions (plugin header and readme), copyright GTranslate Inc.
- Original licence: GPL-2.0-or-later. The plugin header and readme.txt say "License: GPLv2 or later", and gtranslate.php's notice grants version 2 or any later version.
- This port is AGPL-3.0-or-later. A package carries the original's scripts and PNG flags unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).
- Left out of the package: the SVG flags (`flags/svg`, whose own `license.txt` says they are not under the GPL and may not be copied) and the logo `gt_logo.svg`. Where GTranslate would show its SVG flags (the 2d flag style, which is its default, and the globe), the port reads them from GTranslate's CDN at `https://cdn.gtranslate.net/flags/`, the path its own "Enable CDN" option uses, and adds no other outbound host. The stored options are the same as PHP's.

## Independence

HyScribe GTranslate is an independent port. It is not made, endorsed, sponsored or supported by GTranslate Inc., and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the option `GTranslate`, the shortcodes, the block name `gtranslate/language-switcher`, the settings page slug `gtranslate_options`, the CSS classes and the script ids) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

GTranslate 5.0.2 as a plugin component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `gt` and checked against PHP GTranslate 5.0.2 on WordPress 7.2, with its SVG flag URLs read from the CDN as the one intended difference (`cdnFlags` in `gt/golden_test.go`), over 37 option states (none stored, the defaults, every widget look, the CDN, native names, custom CSS, wrapper selectors, the enterprise and pro versions with custom domains, menus, legacy and partial options, a scalar, wrong types): 1,015 recorded rows, and 1,251 rows of the PHP and WordPress helpers it reimplements.

- `[gtranslate]` and `[GTranslate]` with their attributes, and `[gt-link]` (one language's link), as `shortcode_parse_atts()` parses them.
- The block `gtranslate/language-switcher` with its `widget_look` attribute (`blocks/language-switcher/block.json`).
- Each widget's markup, its inline `gtranslateSettings` (with no `flags_location` where the flags are SVG, so the script reads them from the CDN) and its script tag (`js/<look>.js`, or the CDN's with "Enable CDN"), with `data-gt-orig-url`, `data-gt-orig-domain` and `data-gt-widget-id` as PHP prints them, and WordPress 7's escaping of `<script` inside an inline script.
- The floating selector on `wp_footer` (through `wp_kses_post()`) and the language switcher in a menu location on `wp_nav_menu_items`.
- Shortcodes in a menu item's title or description on `walker_nav_menu_start_el`.
- The `uri-translation` meta and the hreflang links on `wp_head` for the paid versions, with custom domains.
- Activation's defaults for the site's locale, stored as `add_option()` stores them.
- The settings page under Settings (`gtranslate_options`, for administrators), from the stored option, with its scripts and styles (jQuery UI Sortable, jQuery effects, the colour picker and its inline script, Thickbox), and its save (`control_options()`) behind the `gtranslate-save` nonce.
- The Settings link on the Plugins screen.
- Fuzz targets `FuzzDecodeJSON`, `FuzzShortcodes` and `FuzzEscHTML`.

## Not yet ported

- The legacy widget `GTranslateWidget` and the `Link: dns-prefetch` header on `send_headers`: SDK 0.9 serves a plugin's widgets and `send_headers` with `[headers] send`, which the port does not use yet.
- The block editor script for the block's settings, `enqueue_block_editor_assets` (hyscaler/HyScribe#71).
- `script_loader_tag` is not applied to extensions and their scripts may come only from the package, so each widget's script tag (the CDN's with "Enable CDN") is printed where the widget is, not queued in the footer. This is the intended behaviour until HyScribe decides whether extensions may queue scripts from other sites. The REST `rest_prepare_*` filters of the URL translation add-on are not ported.
- The menu location list on the settings page is empty: `get_registered_nav_menus()` is not served to extensions.
- The paid versions' proxy add-on (`url_addon`), its `.htaccess` and `config.php` writes, its redirects and the browser language redirect; email, PDF and WooCommerce translation; the admin notices.
- The settings page's logo is not packaged and GTranslate's CDN has no copy of it, so the page shows its alt text. Its language list is sorted in English for every locale, where PHP sorts by the site's locale.
- Shortcodes in a menu item run through the port's own `do_shortcode()` over GTranslate's three tags only; core's and other plugins' shortcodes are left as written, and shortcodes inside HTML attributes are not run.
- The hreflang links read the home URL's host where PHP reads `HTTP_HOST`; they differ only behind a proxy that rewrites the host.
- Texts are English only.

## Hosts

Tested end to end on HyScribe 0.2.8 (installed unsigned, activated from the Plugins screen, the option stored in each recorded state over the default install fixture): the activation's option, the 7 settings pages, 219 shortcodes, 82 `[gt-link]` sets and 35 of 37 head rows match PHP's output with only the URLs mapped (the other two record an `HTTP_HOST` with a port the home URL lacks). On 0.2.8 the block does not render (an extension's block render callback is not called there), the package's `public/` files answer 404, the settings save answers 501, and a block theme's pages do not fire `wp_footer`. HyScribe 0.2.9 and later fix all four.

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `go test -cover ./gt/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
