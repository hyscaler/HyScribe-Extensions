# Changelog

Every release note of this port carries the credit line below.

## 1.2.2-1 (unreleased)

Drop-in port for Hello Biz 1.2.2 by the Elementor Team, GNU General Public License v3 or later.

- Asks for less: `ehp_theme_settings` and `thread_comments` are read only.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 1.2.2 (Unreleased)

Drop-in port for Hello Biz 1.2.2 by the Elementor Team, GNU General Public License v3 or later.

- Ports Hello Biz 1.2.2's front end to HyScribe's extension runtime as a classic theme package (`hello-biz`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the theme folder, the option `ehp_theme_settings`, the `hello-plus-theme/*` hooks and the menu locations.
- On a host that does not serve `found_posts`, a search of one page counts its results from the loop.
