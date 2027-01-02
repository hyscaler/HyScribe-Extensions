# Changelog

Every release note of this port carries the credit line below.

## 2.0.91-1 (unreleased)

Drop-in port for Easy Table of Contents 2.0.91 by Magazine3, GPL-2.0-or-later.

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later, where the sticky toggle prints on a block theme's pages too, as `wp_footer` reaches extensions there, and the settings page gets its POST data.

## 2.0.91 (Unreleased)

Drop-in port for Easy Table of Contents 2.0.91 by Magazine3, GPL-2.0-or-later.

- Ports Easy Table of Contents 2.0.91's table of contents, its shortcodes, the sticky toggle and sticky widget shortcode, the navigation schema, term descriptions and the settings page to HyScribe's extension runtime under the name HyScribe Table of Contents (`hyscribe-table-of-contents`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, the options `ez-toc-settings` and `ez-toc-post-meta-content`, the post meta `_ez-toc-*`, the shortcodes `ez-toc`, `toc`, `ez-toc-widget-sticky`, `no-ez-toc` and `no-toc`, the settings page slug `table-of-contents` and the script and style handles.
