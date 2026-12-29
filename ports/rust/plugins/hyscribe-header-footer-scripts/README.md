# HyScribe Header Footer Scripts

A drop-in port of Header and Footer Scripts to HyScribe's extension runtime. HyScribe Header Footer Scripts is an independent work by HyScaler. It is not made, endorsed or supported by the authors of the original plugin, and HyScaler is its author.

## Credits and licence

- **Original:** Header and Footer Scripts 2.4.2, https://wordpress.org/plugins/header-and-footer-scripts/ (archive https://downloads.wordpress.org/plugin/header-and-footer-scripts.2.4.2.zip, SHA-256 `c4f37294e57cfe3053a8513d37206fc39108b89afb8d7ef3f61328e1c551fe40`)
- **Authors as the original states them:** its plugin header says "Author: Anand Kumar" (http://www.anandkumar.net), and its `readme.txt` lists the contributors anand_kumar and jamify
- **Copyright holders as the original states them:** `shfs.php` says "Copyright (C) 2013 - 2026, Anand Kumar"
- **Licence statements found:** the plugin header and `readme.txt` say "License: GPLv2 or later". The notice in `shfs.php` grants "the GNU General Public License, version 2, as published by the Free Software Foundation", and the `@license` tags of its `inc/` files and `uninstall.php` give the URI of the GPL version 2. `readme.txt` gives "License URI: http://www.gnu.org/licenses/gpl-2.0.html". Under HyScribe's ADR 0004 amendment of 2026-12-04 a declared "GPLv2 or later" counts, so the original is taken as GPL-2.0-or-later, and this port is AGPL-3.0-or-later. Both statements are recorded in `Cargo.toml`
- **Bundled third-party parts:** none
- **Packaged with the port:** the original's `readme.txt`, unchanged, in `public/`

The port keeps the original's identifiers so a site moves between this port and the PHP plugin: the plugin file `header-and-footer-scripts/shfs.php` it replaces, the options `jamify_hfs_insert_header`, `jamify_hfs_insert_body`, `jamify_hfs_insert_footer`, their three `_priority` options and `jamify_hfs_clean_on_uninstall`, the post meta `_inpost_head_script` (an array with the key `synth_header_script`), and the settings page `header-and-footer-scripts` under Settings with its option group of the same name.

## What it does

- Prints the head box on `wp_head`, then, on a post shown on its own, the post's `_inpost_head_script` script; the body box on `wp_body_open` and the footer box on `wp_footer`, both except in the admin and in feeds. Each prints as saved, with the line break PHP adds, and an empty box prints nothing
- Hooks each box at the priority its option holds, read as PHP's `intval()` reads it (10 when none is saved)
- Settings > Header and Footer Scripts, for `manage_options`: the three boxes, their priorities and the uninstall cleanup checkbox, saved through `options.php` with the original's sanitizers (`trim` for the boxes, `intval` for the priorities, `sanitize_text_field` for the checkbox). The boxes are escaped with `esc_html` in their textareas
- On `admin_init`, copies each legacy `shfs_*` option to its new name where only the legacy one is stored, as the original's migration does
- When the plugin is deleted with the cleanup option at `yes`, deletes the options the original's `uninstall.php` deletes
- The printing, the priorities, the settings page, its sanitizers, the migration and the uninstall match PHP WordPress with the original active (`reference/golden.sh`, `tests/golden/oracle.tsv`)

## What it leaves out

- The post's meta box, where an editor writes a post's own head script: HyScribe's block editor has no meta box for an extension yet. A script already saved on a post is printed
- `do_shortcode()` and `convert_smilies()` over the footer box: an extension cannot run them yet, so the footer prints as saved. A footer with a shortcode or a smiley such as `:)` prints differently from PHP (the golden's `smiley` state shows it)
- The Permissions section and its Author and Contributor checkboxes (`jamify_hfs_allow_author`, `jamify_hfs_allow_contributor`), which grant those roles `unfiltered_html`: HyScribe never lets an extension grant core roles that capability, so the checkboxes would have no effect. The migration still copies their legacy values and the uninstall deletes them, as PHP does
- The notice about the migrated permissions, whose dismissal link is an unprotected GET request and which points to the Permissions section
- CodeMirror on the settings page, the admin stylesheet and the translations
- PHP's fatal error where a post's `_inpost_head_script` is a string: the head callback fails and prints nothing, where PHP stops the page

Built for SDK 0.9 (`hyscribe:sdk@0.9.0`), so it needs HyScribe 0.2.9 or later. HyScribe fires `wp_body_open` and `wp_footer` for extensions on block themes from v0.2.10 on. On v0.2.9 it fires them on classic themes only, so there the body and footer boxes print on classic themes only.

Build the package with `build.sh [out folder]` (`HFS_ZIP=<file>` reads the pinned archive from a file).
