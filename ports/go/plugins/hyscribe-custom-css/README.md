<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# HyScribe Custom CSS

Drop-in port for Simple Custom CSS 4.0.7 by John Regan, GPL-2.0-or-later.

HyScribe Custom CSS is a HyScribe plugin, written in Go and built with TinyGo, that ports the WordPress plugin Simple Custom CSS: a custom CSS editor under Appearance > Custom CSS whose styles persist across theme changes. HyScaler is the author of this port.

## Credit

- Original: Simple Custom CSS 4.0.7, https://wordpress.org/plugins/simple-custom-css/
- Pinned archive: https://downloads.wordpress.org/plugin/simple-custom-css.zip (SHA-256 aba46994cc4454e613979af26cfe558cc75a8edf34c40b6e21185e140f47b058)
- Original author: John Regan
- Original licence: GPL-2.0-or-later. The readme.txt says "License: GPLv2 or later"; the plugin header says "License: GPL-2.0+"
- This port is AGPL-3.0-or-later

## Independence

HyScribe Custom CSS is an independent port. It is not made, endorsed, sponsored or supported by John Regan, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, the option name `sccss_settings`, the page slug `simple-custom-css`) keep the original's names so that sites, themes and other plugins keep working.

## What is ported

All logic is implemented as pure Go in the `cc` package, testable natively with `go test`:

- The admin page under Appearance > Custom CSS with a textarea editor
- The `wp_head` action at priority 101 to inject custom CSS in a `<style id="sccss">` tag
- The "Add CSS" plugin action link on the Plugins screen
- CSS persists across theme changes via the `sccss_settings` option
- HTML tag stripping while preserving CSS `>` child selectors
- XSS prevention: tag stripping, entity restoration with second-pass stripping, and `</style` removal
- Nonce verification on save with `check_admin_referer`
- Activation stores the default option when none exists
- Fuzz targets `FuzzParseCSS`, `FuzzCleanCSS` and `FuzzEscHTML`

## Wired today

SDK 0.8 wires:

- Activation stores the default option
- The admin page under Appearance > Custom CSS with save and nonce verification
- The `wp_head` action to output the CSS
- The plugin action link

## Differences from PHP

- The golden `link.tsv` records `page=simple-custom-css.php` (PHP's
  `basename(SCCSS_FILE)`), while the port uses `page=simple-custom-css`
  (without the `.php` extension). Both resolve to the same admin page.
  Old bookmarks or links with the `.php` suffix may not resolve to the
  port's page.

## Not yet ported

- The Customizer integration (live preview of CSS changes)
- Translations (strings go through the host's translation call when wired)
- The CodeMirror syntax-highlighted editor (the port uses a plain textarea)

## Building and testing

See [../../AGENTS.md](../../AGENTS.md). In short, from this folder: `go test -cover ./cc/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
