# Changelog

Every release note of this port carries the credit line below.

## 4.49-1 (unreleased)

Drop-in port for Click to Chat 4.49 by HoliThemes, GPLv2 or later.

- Asks for less: `permalink_structure` and `gmt_offset`, which every plugin may read, are no longer asked for.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.
- On a block theme the chat, group and share buttons print on `wp_footer` as on a classic theme, as HyScribe fires it for extensions there from v0.2.10 on.

## 4.49 (Unreleased)

Drop-in port for Click to Chat 4.49 by HoliThemes, GPLv2 or later.

- Ports Click to Chat 4.49's free features to HyScribe's extension runtime under the name HyScribe Click to Chat (`hyscribe-click-to-chat`), written in Go, with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`, its options and page level post meta, its shortcodes, its REST namespace and its settings page slug.
- Leaves out the Pro upgrade offers, the feedback survey, the admin notices and the two bundled images that carry no licence of their own.
