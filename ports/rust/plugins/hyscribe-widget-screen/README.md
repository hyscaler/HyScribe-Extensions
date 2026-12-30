# HyScribe Widget Screen

A drop-in port of Classic Widgets to HyScribe's extension runtime. HyScribe Widget Screen is an independent work by HyScaler. It is not made, endorsed or supported by the authors of the original plugin, and HyScaler is its author.

## Credits and licence

- **Original:** Classic Widgets 0.3, https://wordpress.org/plugins/classic-widgets/ (archive https://downloads.wordpress.org/plugin/classic-widgets.0.3.zip, SHA-256 `1729916d7794fbe9db38a43490e151cbf80d7c4b9dc7b0ccdee674b02b33aafb`)
- **Authors as the original states them:** its plugin header says "Author: WordPress Contributors" (https://github.com/WordPress/classic-widgets/), and its `readme.txt` lists the contributors wordpressdotorg, hellofromtonya and azaozz
- **Copyright holders as the original states them:** its `LICENSE.md` says "Copyright 2011-2019 by the contributors" (WordPress, web publishing software), released under the GPL
- **Licence statements found:** the plugin header says "License: GPLv2 or later" with the URI http://www.gnu.org/licenses/old-licenses/gpl-2.0.html, `readme.txt` says "License: GPLv2 or later" and `LICENSE.md` grants version 2 "or (at your option) any later version". The notice in `classic-widgets.php` says "General Public License version 2, as published by the Free Software Foundation. You may NOT assume that you can use any other version of the GPL". Under HyScribe's ADR 0004 amendment of 2026-12-04 a declared "GPLv2 or later" counts, so the original is taken as GPL-2.0-or-later, and this port is AGPL-3.0-or-later. Both statements are recorded in `Cargo.toml`
- **Bundled third-party parts:** none
- **Packaged with the port:** the original's `readme.txt` and `LICENSE.md`, unchanged, in `public/`. The original's copyright notices stay with them

The port keeps the original's identifiers so a site moves between this port and the PHP plugin: the plugin file `classic-widgets/classic-widgets.php` it replaces and the filters `use_widgets_block_editor` and `gutenberg_use_widgets_block_editor`.

## What it does

- `use_widgets_block_editor` answers false at priority 10, as `__return_false` does in PHP, whatever value it is given, so a classic theme's Appearance > Widgets is the classic widgets screen
- `gutenberg_use_widgets_block_editor`, the Gutenberg plugin's filter, answers false the same way
- The answers, the priorities and `wp_use_widgets_block_editor()` match PHP WordPress with the plugin active (`reference/golden.sh`, `tests/golden/filters.tsv`)

## What it leaves out

Nothing of the plugin itself. The original also restores the classic widgets panel of the Customizer, which HyScribe does not have. Under a block theme the plugin has no effect, in PHP as here.

HyScribe's admin has the classic Widgets screen from v0.2.9 on, but core does not apply `use_widgets_block_editor` there yet, so the answers change nothing on a HyScribe site until it does. Installed and activated, the plugin is stored as active under `classic-widgets/classic-widgets.php`, so a site switched back to PHP WordPress keeps Classic Widgets on.

Built for SDK 0.9 (`hyscribe:sdk@0.9.0`), so it needs HyScribe 0.2.9 or later. Build the package with `build.sh [out folder]` (`CW_ZIP=<file>` reads the pinned archive from a file).
