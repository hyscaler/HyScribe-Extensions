<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# HyScribe Advanced Excerpt

Drop-in port for Advanced Excerpt 4.5 by WPKube, GPL-2.0-or-later.

HyScribe Advanced Excerpt is a HyScribe plugin, written in Go and built with TinyGo, that ports the WordPress plugin Advanced Excerpt: an excerpt control plugin with HTML tag preservation, word or character count trimming, and customizable read-more links. HyScaler is the author of this port.

## Credit

- Original: Advanced Excerpt 4.5, https://wordpress.org/plugins/advanced-excerpt/
- Pinned archive: https://downloads.wordpress.org/plugin/advanced-excerpt.4.5.zip (SHA-256 124e3736dd8ba06bac36c723834ab521393e0738bdbd8ef65e18fe245d172c49)
- Original author: WPKube
- Original licence: GPL-2.0-or-later. The readme.txt says "License: GPLv2 or later"; the plugin header says "License: GPL-2.0+"
- This port is AGPL-3.0-or-later

## Independence

HyScribe Advanced Excerpt is an independent port. It is not made, endorsed, sponsored or supported by WPKube, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the option name `advanced_excerpt`, the page slug `advanced-excerpt`, the shortcode `advanced_excerpt_text`) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

All logic is implemented as pure Go in the `ae` package, testable natively with `go test`:

- The `the_content` filter for advanced excerpt generation (the `get_the_excerpt`
  filter is registered but waits on the host, which does not run it in v0.2.11)
- HTML tag preservation with per-tag control (allow list)
- Word or character count trimming with exact, word and sentence boundary finishing
- Customizable ellipsis and read-more link (new tab, screen reader, title replacement)
- Tag stripping with per-tag control
- Page/post exclusion via "Disable On" list
- The `[advanced_excerpt_text]` shortcode for multilanguage read-more text
- The settings page under Settings > Excerpt with all options
- Nonce verification on save with `check_admin_referer`
- The "Settings" plugin action link on the Plugins screen
- Activation stores default options when none exist
- Fuzz targets `FuzzTextExcerpt`, `FuzzEscHTML`, `FuzzBalanceTags` and `FuzzParseSettings`

## Wired today

SDK 0.8 wires:

- Activation stores the default options
- The settings page under Settings > Excerpt with save and nonce verification
- The `the_content` filter (the `get_the_excerpt` filter is registered but
  waits on the host, which does not run it for plugins in v0.2.11)
- The `[advanced_excerpt_text]` shortcode
- The plugin action link
- Singular page detection via conditional call
- Post content and title via `get_post_field`

## Not yet ported

- The Customizer integration
- Legacy option migration (pre-4.0 options)
- The `tribe_events` post type archive exclusion
- Translations (strings go through the host's translation call when wired)

## Host limitations

- `post_password_required` is not served to plugins in HyScribe v0.2.13.
  The "use the custom excerpt" option (`NoCustomFromCustom`) has no effect
  until the host serves it: the port treats a host error as "password
  required" and leaves the filter content alone, which is the safe side.

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `go test -cover ./ae/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
