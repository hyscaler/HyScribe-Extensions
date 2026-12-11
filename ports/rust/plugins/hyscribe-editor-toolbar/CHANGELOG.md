# Changelog

Every release note of this port carries the credit line below.

## 5.10.1 (2026-12-06)

Drop-in port for Advanced Editor Tools 5.10.1 by Automattic, GPL-2.0-or-later (as its notice declares "version 2 of the License, or any later version").

- First release, porting Advanced Editor Tools 5.10.1
- Activation stores or migrates `tadv_settings`, `tadv_admin_settings` and `tadv_version` as the original's `update_settings()` does, and uninstall deletes them and the old options
- The classic editor's `mce_buttons` to `mce_buttons_4`, `tiny_mce_before_init`, `mce_external_plugins` and `tiny_mce_plugins` filters, `excerpt_allowed_blocks`, and `use_block_editor_for_post_type` when the settings replace the block editor
- Matches PHP WordPress 7.1.5 with the original active on 1,265 recorded filter rows and 187 option rows
- Not ported: the settings screen and its import and export, the block editor's scripts and styles, the post save clean-up, and the settings link (see the README)
