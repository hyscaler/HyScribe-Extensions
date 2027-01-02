# Changelog

Every release note of this port carries the credit line below.

## 1.0.152-1 (unreleased)

Drop-in port for Royal Elementor Kit 1.0.152 by WP Royal, GNU General Public License v3 or later.

- Asks for less: `thread_comments` and `page_comments` are read only, and `date_format` and `stylesheet`, which every theme may read, are no longer asked for.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 1.0.152 (Unreleased)

Drop-in port for Royal Elementor Kit 1.0.152 by WP Royal, GNU General Public License v3 or later.

- Ports Royal Elementor Kit 1.0.152's front end to HyScribe's extension runtime as a classic theme package (`royal-elementor-kit`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the theme folder, the menu location `main`, the option `rek_activation_time` and the style handle.
- On a host that does not serve `wp_link_pages()` with arguments, a post of one page prints no page links, as in PHP; on one that does not serve `wp_get_theme()`, the footer's credit reads the `stylesheet` option.
