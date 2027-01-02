# Changelog

Every release note of this port carries the credit line below.

## 0.3-1 (unreleased)

Drop-in port for Classic Widgets 0.3 by the WordPress Contributors, GPL-2.0-or-later (as its header, readme and licence file declare "GPLv2 or later").

- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 0.3 (2026-12-18)

Drop-in port for Classic Widgets 0.3 by the WordPress Contributors, GPL-2.0-or-later (as its header, readme and licence file declare "GPLv2 or later").

- First release, porting Classic Widgets 0.3
- `use_widgets_block_editor` and `gutenberg_use_widgets_block_editor` answer false at priority 10, so a classic theme's Appearance > Widgets is the classic widgets screen
- Matches PHP WordPress with the original active on both filters' answers, their priorities and `wp_use_widgets_block_editor()`
