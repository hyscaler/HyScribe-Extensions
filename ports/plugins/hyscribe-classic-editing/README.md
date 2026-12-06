# HyScribe Classic Editing

A drop-in port of Classic Editor to HyScribe's extension runtime. HyScribe Classic Editing is an independent work by NetTantra Technologies. It is not made, endorsed or supported by the authors of the original plugin, and NetTantra Technologies is its author.

## Credits and licence

- **Original:** Classic Editor 1.7.0, https://wordpress.org/plugins/classic-editor/ (archive https://downloads.wordpress.org/plugin/classic-editor.1.7.0.zip, SHA-256 `7cc7799b0b7d820fbb7528dbff8027c736e52513992416cb37279f44d3d9dd77`)
- **Authors as the original states them:** its plugin header says "Author: WordPress Contributors" (https://github.com/WordPress/classic-editor/), and its `readme.txt` lists the contributors wordpressdotorg, azaozz, melchoyce, chanthaboune, alexislloyd, pento, youknowriad, desrosj, luciano-croce and ironprogrammer
- **Copyright holders as the original states them:** its `LICENSE.md` says "Copyright 2011-2019 by the contributors" (WordPress, web publishing software) and incorporates work covered by "b2 is (c) 2001, 2002 Michel Valdrighi" and "WordPress - Web publishing software, Copyright 2003-2010 by the contributors", all released under the GPL
- **Licence statements found:** the plugin header says "License: GPLv2 or later" with the URI http://www.gnu.org/licenses/old-licenses/gpl-2.0.html, and `readme.txt` says "License: GPLv2 or later". The notice in `classic-editor.php` says "General Public License version 2, as published by the Free Software Foundation. You may NOT assume that you can use any other version of the GPL". Under HyScribe's ADR 0004 amendment of 2026-12-04 a declared "GPLv2 or later" counts, so the original is taken as GPL-2.0-or-later, and this port is AGPL-3.0-or-later. Both statements are recorded in `Cargo.toml`
- **Bundled third-party parts:** the archive bundles no library. `scripts/post.js` and `scripts/post.min.js` are a patched copy of WordPress's own Edit Post script (the contributors' GPL work above), and `js/block-editor-plugin.js` is the plugin's own. None of the three is ported or packaged
- **Packaged with the port:** the original's `readme.txt` and `LICENSE.md`, unchanged, in `public/`. The original's copyright notices stay with them

The port keeps the original's identifiers so a site moves between this port and the PHP plugin with its settings: the plugin file `classic-editor/classic-editor.php` it replaces, the options `classic-editor-replace` and `classic-editor-allow-users`, and the filter `use_block_editor_for_post_type`.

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
