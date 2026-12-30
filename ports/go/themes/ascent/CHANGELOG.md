# Changelog

Every release note of this port carries the credit line below.

## 3.9.0-1 (unreleased)

Drop-in port for Ascent 3.9.0 by Pitabas Behera, GNU General Public License v2 or later.

- Asks for less: `theme_mods_ascent`, `thread_comments` and `page_comments` are read only.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 3.9.0 (Unreleased)

Drop-in port for Ascent 3.9.0 by Pitabas Behera, GNU General Public License v2 or later.

- Ports Ascent 3.9.0's front end to HyScribe's extension runtime as a classic theme package (`ascent`), written in Go, with HyScaler as author: its templates and parts, the slider, banner, contact details and social links, the menu, the two widget areas, its settings with their defaults, the colour schemes and the dynamic CSS. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the theme folder, the theme mods and `ascent_theme_options`, the `ascent_*` hooks, the menu location, the widget areas, the style and script handles and `ascentSettings`.
- Answers template tags a host does not serve through the SDK's query, attachments and dates interfaces where they give the same answer.
