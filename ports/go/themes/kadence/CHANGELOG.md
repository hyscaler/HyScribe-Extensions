# Changelog

Every release note of this port carries the credit line below.

## 1.6.0.2-1 (unreleased)

Drop-in port for Kadence 1.6.0.2 by Kadence WP, GNU General Public License v3.0 (or later).

- Asks for less: `kadence_global_palette`, `thread_comments` and `require_name_email` are read only, and `page_on_front`, `page_for_posts`, `show_avatars`, `date_format` and `time_format`, which every theme may read, are no longer asked for.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 1.6.0.2 (Unreleased)

Drop-in port for Kadence 1.6.0.2 by Kadence WP, GNU General Public License v3.0 (or later).

- Ports Kadence 1.6.0.2's front end to HyScribe's extension runtime as a classic theme package (`kadence`), written in Go, with HyScaler as author: the header and footer builders, the content templates, the layout settings, the theme mods with their defaults and the dynamic CSS. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the theme folder, the theme mods, the option `kadence_global_palette`, the `kadence_*` hooks, the menu locations and the sidebars.
- Answers template tags a host does not serve through the SDK's meta, query, attachments and dates interfaces where they give the same answer.
