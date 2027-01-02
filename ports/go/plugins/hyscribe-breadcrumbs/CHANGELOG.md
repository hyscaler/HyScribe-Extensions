# Changelog

Every release note of this port carries the credit line below.

## 7.5.2-1 (unreleased)

Drop-in port for Breadcrumb NavXT 7.5.2 by John Havlik, GPL-2.0-or-later.

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.
- The block renders through its render callback alone, which HyScribe calls from v0.2.9 on, so the manifest no longer asks for the `render_block_bcn/breadcrumb-trail` filter.
- The settings form's save, undo, fix and reset reach the port, which answered 501 on 0.2.8, as SDK 0.9 hands an extension's admin page its POST and query arguments.

## 7.5.2 (Unreleased)

Drop-in port for Breadcrumb NavXT 7.5.2 by John Havlik, GPL-2.0-or-later.

- Ports Breadcrumb NavXT 7.5.2 to HyScribe's extension runtime under the name HyScribe Breadcrumb NavXT (`hyscribe-breadcrumbs`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, the options `bcn_options`, `bcn_options_bk` and `bcn_version`, the capability `bcn_manage_options`, the block name `bcn/breadcrumb-trail`, the REST namespace `bcn/v1` and the settings page slug `breadcrumb-navxt`.
