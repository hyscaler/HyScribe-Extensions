# Changelog

Every release note of this port carries the credit line below.

## 202609.1 (unreleased)

Drop-in port for Table of Contents Plus 202609.1 by AIOSEO, GPL-2.0-or-later.

- Ports the automatic table of contents, the shortcodes `toc`, `no_toc`, `sitemap`, `sitemap_pages`, `sitemap_categories` and `sitemap_posts`, the widget and the settings to HyScribe's extension runtime under the name HyScribe TOC Plus (`hyscribe-toc-plus`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, the option `toc-options`, the shortcodes, the widget `toc-widget`, the settings page slug `toc` and the script and style handles.
