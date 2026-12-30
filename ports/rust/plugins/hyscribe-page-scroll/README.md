# HyScribe Page Scroll

Drop-in port for Page scroll to id 1.7.9 by malihu, MIT.

HyScribe Page Scroll is a HyScribe plugin that ports the WordPress plugin Page scroll to id: animated page scrolling to an id on the same or another page. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Page scroll to id 1.7.9, https://wordpress.org/plugins/page-scroll-to-id/
- Pinned archive: https://downloads.wordpress.org/plugin/page-scroll-to-id.1.7.9.zip (SHA-256 418f0c963937b390f0e2dd007dff30d198637291abd07b740a2fa51046139c0b)
- Original author: malihu (plugin header and readme).
- Original licence: MIT. The plugin header says "License: MIT License (MIT)", its readme.txt "License: The MIT License (MIT)", and its license.txt holds the notice: Copyright (c) 2013 malihu (manos@malihu.gr).
- This port is AGPL-3.0-or-later. A package carries the original's license.txt and [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

HyScribe Page Scroll is an independent port. It is not made, endorsed, sponsored or supported by malihu, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the options `page_scroll_to_id_instances` and `page_scroll_to_id_version`, the script handles, the settings page slug, the shortcodes and the menu class `ps2id`) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

Page scroll to id 1.7.9 as a plugin component (`hyscribe-plugin-page-scroll`, SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), matched against PHP Page scroll to id 1.7.9 on WordPress 7.2 over five option states (none stored, the defaults, custom settings, values stored as strings, two instances), 795 recorded rows:

- The front end: jQuery and `page-scroll-to-id-plugin-script` (`js/page-scroll-to-id.min.js`, in the footer) with its settings object `mPS2id_params` from the option, and with "Prevent other scripts from handling plugin's links" on, `page-scroll-to-id-plugin-unbind-defer` and `mPS2id_unbindScriptParams`.
- The dummy offset element printed on `wp_footer` through `wp_kses()`, with the admin bar's offset when the bar shows.
- The `nav_menu_link_attributes` filter while "Enable on WordPress Menu links" is on: `data-ps2id-api` on menu links and `data-ps2id-offset` from a `ps2id-offset-<n>` class.
- The shortcodes `[ps2id]` and `[ps2id_wrap]` with their attributes, `shortcode_parse_atts()` and `esc_url_raw()` as WordPress runs them (43 contents, 43 attribute texts, 133 URLs and 64 `parse_url()` cases).
- The option's upgrade on `admin_init` as `upgrade_plugin()` writes it: the instances from the defaults or from the options of versions before 1.5 (which are deleted), and the version, each with PHP's autoload.
- The settings page under Settings with its sections and fields registered through the settings API, its markup, the plugin's admin script and stylesheets on that screen (`admin-gen.css` on every admin screen, as PHP), and the save, `validate_plugin_settings()`'s rules as the option's sanitize filter, the reset to defaults included.
- The Settings and Documentation links on the Plugins screen.
- Uninstall deletes both options, as the plugin's `uninstall.php`.
- Fuzz targets `shortcode`, `url` and `option`.

## Not yet ported

- The widget `malihuPageScroll2idWidget`, the classic editor (TinyMCE) buttons, the block editor's files and the "Display widgets id attribute" option's widget form id.
- The settings page's help tabs: the SDK has no `add_help_tab()`.
- The settings page's banners and donation form, and the admin notices, are left out by choice. Texts are English only.
- The constant `PS2ID_MINIFIED_JS` is not read: the minified script is always used.
- The shortcodes' content runs through the port's own `do_shortcode()` over `[ps2id]` and `[ps2id_wrap]` only: other shortcodes inside them are left as written, and a shortcode inside an HTML attribute is not run.
- The dummy offset's admin bar check needs the host to answer `is_admin_bar_showing`; until then it is taken as hidden.
- Where the option is not stored yet, the settings object is printed as `[[null]]`, PHP's `{"0":{"0":null}}`, since the host prints JSON lists as lists.
- An instance count posted as an array is capped at 100 instances, where PHP loops without end.
- On the request whose `admin_init` upgrades an option of a version before 1.5, the settings page's labels are those of the option as it was stored.

Tested natively against the SDK's test host.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
