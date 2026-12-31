# Changelog

Every release note of this port carries the credit line below.

## 2.3.8-2 (unreleased)

Drop-in port for Inspiro 2.3.8 by WPZOOM, GNU General Public License v2 or later.

- Fixes a 500 on every single post and page showing comments: the theme read `wp_get_current_commenter`, which the host does not let an extension make (HyScribe 0.2.9 and later).
- The comment form now has Inspiro's fields, labels, comment field, cancel link and greeting on HyScribe: it is the host's `comment_form`, with a returning commenter's fields filled in, rewritten to Inspiro's markup. Before, the port could print no more than core's fields under Inspiro's title.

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
