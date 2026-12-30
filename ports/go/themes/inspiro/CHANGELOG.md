# Changelog

Every release note of this port carries the credit line below.

## 2.3.8-1 (unreleased)

Drop-in port for Inspiro 2.3.8 by WPZOOM, GNU General Public License v2 or later.

- Asks for less: `show_on_front`, which every theme may read, is no longer asked for.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 2.3.8 (Unreleased)

Drop-in port for Inspiro 2.3.8 by WPZOOM, GNU General Public License v2 or later.

- Ports Inspiro 2.3.8's front end to HyScribe's extension runtime as a classic theme package (`inspiro`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the theme folder, the option `theme_mods_inspiro` and its settings, the `inspiro_*` and `inspiro/*` hooks, the menu locations and the sidebars.
- Links the fonts of the typography settings from Google Fonts as the original does, and makes no other outbound call.
- On a host that does not serve a template tag or some of its arguments, prints WordPress's form without them, or nothing.
