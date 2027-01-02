# Changelog

Every release note of this port carries the credit line below.

## 4.3.0-1 (unreleased)

Drop-in port for OceanWP 4.3.0 by OceanWP LLC, GNU General Public License v2.0 or later.

- Asks for less: `theme_mods_oceanwp`, `thread_comments`, `page_comments`, `require_name_email` and `oe_disable_edit_post_active_status` are read only, and `page_for_posts`, `page_on_front`, `show_on_front` and `permalink_structure`, which every theme may read, are no longer asked for.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 4.3.0 (Unreleased)

Drop-in port for OceanWP 4.3.0 by OceanWP LLC, GNU General Public License v2.0 or later.

- Ports OceanWP 4.3.0's front end to HyScribe's extension runtime as a classic theme package (`oceanwp`), written in Go, with HyScaler as author: its templates and partials, the header styles, top bar, page header and breadcrumbs, blog and single layouts, sidebars, footer, its theme mods with their defaults and the dynamic CSS. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the theme folder, the theme mods, the `ocean_*` and `oceanwp_*` hooks, the menu locations, the sidebars, the style and script handles and `oceanwpLocalize`.
- Answers template tags a host does not serve through the SDK's meta, query, attachments and dates interfaces where they give the same answer.
