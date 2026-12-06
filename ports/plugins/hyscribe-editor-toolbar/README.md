# HyScribe Editor Toolbar

A drop-in port of Advanced Editor Tools to HyScribe's extension runtime. HyScribe Editor Toolbar is an independent work by NetTantra Technologies. It is not made, endorsed or supported by the authors of the original plugin, and NetTantra Technologies is its author.

## Credits and licence

- **Original:** Advanced Editor Tools 5.10.1 (formerly TinyMCE Advanced), https://wordpress.org/plugins/tinymce-advanced/ (archive https://downloads.wordpress.org/plugin/tinymce-advanced.5.10.1.zip, SHA-256 `3f3447ed2d29e63e4cfbdd70fb4be9cac032d2103365a499e23726b72ec56a5b`)
- **Authors as the original states them:** its plugin header says "Author: Automattic" (https://automattic.com)
- **Copyright holders as the original states them:** the notice in `tinymce-advanced.php` says "Copyright (c) 2007-2026 Automattic, Inc. All rights reserved."
- **Licence statements found:** the plugin header says "License: GPL2" with the URI https://www.gnu.org/licenses/gpl-2.0.html, and `readme.txt` says "License: GPLv2". The notice in `tinymce-advanced.php` says the plugin is free software that may be redistributed "under the terms of the GNU General Public License as published by the Free Software Foundation, either version 2 of the License, or any later version". Under HyScribe's ADR 0004 amendment of 2026-12-04 that declaration of "version 2 or any later version" makes the original GPL-2.0-or-later, so this port is AGPL-3.0-or-later. All statements are recorded in `Cargo.toml`
- **Bundled files, `mce/` (51 files, packaged unchanged in `public/mce/`, as data the editor loads, never linked into the component), checked against the npm package `tinymce` 4.9.11 (the version the original's changelog names):**
  - 27 files (the `plugin.js` and `plugin.min.js` of advlist, anchor, code, contextmenu, importcss, insertdatetime, link, nonbreaking, print, searchreplace, table, visualblocks and visualchars, and `visualblocks/css/visualblocks.css`): upstream TinyMCE 4.9.11, byte identical, LGPL-2.1 (upstream's `license.txt`, shipped in the package as `LICENSE-TinyMCE.txt`; separate unmodified files of an LGPL-2.1 work may accompany an AGPL-3.0-or-later work)
  - 2 files, `wptadv/plugin.js` and `wptadv/plugin.min.js`: the original author's own, GPL-2.0-or-later under the plugin's declaration (header "@package advanced-editor-tools")
  - 2 files, `emoticons/plugin.js` and `emoticons/plugin.min.js`: a WordPress-edited TinyMCE 4 file (header "plugin.js (edited for WP) ... Copyright, Moxiecode Systems AB, Released under LGPL License"), not the 4.9.11 file; the header states no LGPL version
  - 20 files, `emoticons/img/icon_*.gif`: origin unconfirmed, shipped unchanged
- **Packaged with the port:** the original's `readme.txt` and `mce/` folder, unchanged, in `public/`, and TinyMCE 4.9.11's `license.txt` as `LICENSE-TinyMCE.txt`

The port keeps the original's identifiers so a site moves between this port and the PHP plugin with its settings: the plugin file `tinymce-advanced/tinymce-advanced.php` it replaces, the options `tadv_settings`, `tadv_admin_settings` and `tadv_version`, the filter `tadv_allowed_buttons`, and the block name `tadv/classic-paragraph`.

## What it does

- Activation runs the original's `update_settings()`: on a site with no settings it stores the default toolbars and options and the version, and on one with settings from an older release it migrates them (the 4.0, 5.0 and 5.2 steps), deleting the old options. Uninstall deletes every option the original deletes
- `mce_buttons`, `mce_buttons_2` to `mce_buttons_4` (999) give the classic editor and the Classic Paragraph block the toolbars of the settings, keeping the buttons other plugins add that the plugin does not know, as `array_diff()` and `array_merge()` do, with the buttons list filtered through `tadv_allowed_buttons`
- `tiny_mce_before_init` adds the original's editor options (the menu bar, merged toolbars, no automatic paragraphs, font sizes, the table options, the import of the theme's stylesheet), `mce_external_plugins` names the plugin files its buttons and menus need under this package's `mce/` URL, and `tiny_mce_plugins` adds `image` and `directionality` where a button needs them
- `excerpt_allowed_blocks` lets excerpts come from `tadv/classic-paragraph` blocks, and `use_block_editor_for_post_type` answers false at 1000 when the settings replace the block editor
- The answers, the activation's rows and the uninstall match PHP WordPress 7.1.5 with the original active on 1,265 filter rows over 23 settings states and the three editors `content`, `classic-block` and one other, and on 187 option rows over 17 migration states (`reference/golden.sh`, `tests/golden/`), byte for byte including the order of the arrays' keys

## What it leaves out

HyScribe has no classic editor and no TinyMCE yet, so the filters above answer correctly but nothing fires them until the host does:

- The settings screen (Settings, Advanced Editor Tools), its drag and drop toolbar editor, the import and export of the settings file, the settings link on the Plugins screen and the saves: need admin request data with nonces, file uploads, downloads and redirects from an admin action
- The block editor's scripts and styles (the Classic Paragraph block, the rich text buttons) on `enqueue_block_editor_assets`, and the `wp_insert_post_data` clean-up of the Classic Paragraph's paragraph marker: the host does not fire the first, and the second needs the sensitive grant on every post save
- Where the original is disabled for an editor (`disabled_editors`), the port reads the editors as PHP does inside the admin, taking `content` as the edit post screen and any other editor as the rest of the admin: the front end editors and the screen's own id are not read. The theme's editor stylesheet (`add_editor_style()` for the stylesheet import), the `tinymce_version` change that refreshes the editor's cache, the text domain and the WordPress version warning are not ported
- `mce_external_plugins` takes the files' URL from the `siteurl` option and this package's folder, which is `plugins_url()` for a default `wp-content`, and always the `.min` files, as `SCRIPT_DEBUG` is off
- `tadv_used_plugins` runs only while saving the settings, which is not ported

Build the package with `build.sh [out folder]` (`TADV_ZIP=<file>` reads the pinned archive from a file). The pinned archive's SHA-256 differs from a fresh download of the same version from wordpress.org, although the extracted files are identical, so the hash check needs the pinned copy: pass it with `TADV_ZIP`.
