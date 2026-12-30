# Changelog

Every release note of this port carries the credit line below.

## 3.3.11-1 (unreleased)

Drop-in port for Hestia 3.3.11 by Themeisle, GNU General Public License v2 or later.

- Asks for less: `show_on_front`, `page_on_front`, `page_for_posts`, `date_format` and `show_avatars`, which every theme may read, are no longer asked for.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 3.3.11 (Unreleased)

Drop-in port for Hestia 3.3.11 by Themeisle, GNU General Public License v2 or later.

- Ports Hestia 3.3.11's front end to HyScribe's extension runtime as a classic theme package (`hestia`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the theme folder, the option `theme_mods_hestia` and its settings, the `hestia_*` hooks, the menu locations and the sidebars.
- Links Roboto and the fonts of the typography settings from Google Fonts as the original does, and makes no other outbound call.
- Ships Font Awesome's stylesheets without its font files, so the icons drawn in its font print empty.
- On a host that does not serve a template tag or some of its arguments, prints WordPress's form without them, or nothing.
