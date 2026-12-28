<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# HyScribe Reading Time

Drop-in port for Reading Time WP 2.0.18 by Jason Yingling, GPL-2.0-or-later.

HyScribe Reading Time is a HyScribe plugin, written in Go and built with TinyGo, that ports the WordPress plugin Reading Time WP: an estimated reading time added to posts, with a settings page, content and excerpt filters, and a shortcode. HyScaler is the author of this port.

## Credit

- Original: Reading Time WP 2.0.18, https://wordpress.org/plugins/reading-time-wp/
- Pinned archive: https://downloads.wordpress.org/plugin/reading-time-wp.2.0.18.zip (SHA-256 602a67ce095e241940927c19e3fd1dea96ffb385819be93b3d94a98d0911ec0c)
- Original author: Jason Yingling (yingling017)
- Original licence: GPL-2.0-or-later. The readme.txt says "License: GPLv2 or later"; the plugin header says "License: GPL2" and the notice names version 2
- This port is AGPL-3.0-or-later

## Independence

HyScribe Reading Time is an independent port. It is not made, endorsed, sponsored or supported by Jason Yingling, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the option `rt_reading_time_options`, the shortcode `rt_reading_time`) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

All logic is implemented as pure Go in the `rt` package, testable natively with `go test`:

- `rt.CalculateReadingTime()`: word counting with HTML stripping, shortcode stripping, image time using Medium's methodology (12s first image, decreasing by 1s to 3s minimum)
- The `[rt_reading_time]` shortcode with `label`, `postfix`, `postfix_singular` and `post_id` attributes
- The `the_content` filter prepending reading time before post content
- The `get_the_excerpt` filter prepending reading time before excerpts (priority 1000)
- Settings page under Settings > Reading Time WP with label, postfix, singular postfix, words per minute, post type selection (post, page), before content/excerpt toggles, exclude images and include shortcodes options
- Settings saved through the form's POST with nonce verification
- The Settings link on the Plugins screen
- Activation stores the default settings
- Fuzz targets `FuzzCalculateReadingTime`, `FuzzEscHTML`, `FuzzParseSettings`, `FuzzStripShortcodes` and `FuzzStripTags`

## Wired today

SDK 0.8 wires:

- Activation stores the default settings in `rt_reading_time_options`
- The `[rt_reading_time]` shortcode
- The `the_content` and `get_the_excerpt` filters
- The settings page with its save and nonce verification
- The Settings link on the Plugins screen

## Not yet ported

- The Gutenberg editor sidebar panel
- The `rt_reading_time_enabled` filter
- Translations (strings go through the host's translation call when wired)

Host features the port works around:

- `get_post_type()` and `get_post_status()` are not served; the port uses `get_post_field("post_type")` and `get_post_field("post_status")` instead
- `strip_shortcodes()` and `wp_strip_all_tags()` are not served; the port uses its own implementations, which also remove ordinary text in square brackets
- `wp_kses()` is called through the host for sanitizing label and postfix text

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `go test -cover ./rt/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
