# HyScribe Classic Editing

A drop-in port for Classic Editor 1.7.0 (`classic-editor`), by the WordPress Contributors, licensed GPL-2.0-or-later (its plugin header and `readme.txt` say "GPLv2 or later"; the notice in its code names version 2, see the licence header in `Cargo.toml`). This port is by NetTantra Technologies under AGPL-3.0-or-later. The original's copyright notices and `readme.txt` are packaged with it, and nothing here suggests the original's authors endorse the port.

It keeps the original's identifiers: the plugin file `classic-editor/classic-editor.php` it replaces, the options `classic-editor-replace` and `classic-editor-allow-users`, and the filter `use_block_editor_for_post_type`, so a site switches between this port and the PHP plugin with its settings.

## What it does

- Activation stores the two options as `Classic_Editor::activate()` does, keeping values already there, and uninstall deletes them
- While the default editor is the classic one and users may not choose their own, `use_block_editor_for_post_type` answers false at priority 100, as `__return_false` does in PHP, whatever other values it is given
- The answers, the activation's options and the uninstall's match PHP WordPress 7.1.5 with the plugin active on 150 filter rows over 15 option states, the activation on a site with none and with options, and the uninstall (`reference/golden.sh`, `tests/golden/`)

## What it leaves out

HyScribe's admin has only the block editor, so the rest of the plugin has nothing to switch and waits for host features:

- The Writing settings (two fields), the profile's default editor and the network settings page: no way to add fields to core's Settings screens or the profile
- The per-user editor (`get_user_option( 'classic-editor-settings' )`) and the choice per post (the `classic-editor-remember` meta, `choose_editor()` on `use_block_editor_for_post`, the editor switch box, the row actions and the post states): needs `post_type_supports()`, `use_block_editor_for_post_type()` and the user option from the SDK, the request's `$_GET` on an admin screen and a classic Edit Post screen. With users allowed to switch, PHP adds `choose_editor()` and the port adds nothing that changes a value
- The `classic_editor_plugin_settings`, `classic_editor_network_default_settings` and `classic_editor_enabled_editors_for_post(_type)` filters other plugins use: filters of arrays by a plugin's own name do not cross to an extension yet
- The Plugins screen's Settings link, the edit link's `classic-editor` argument and the redirect after saving, the Safari and 7.0 style fixes, the 6.7.1 script fix and the Privacy Policy notice's move
- Multisite settings and the Gutenberg plugin's hook removals

Build the package with `build.sh [out folder]` (`CE_ZIP=<file>` reads the pinned archive from a file).
