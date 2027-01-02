# HyScribe Custom Code

A drop-in port of Simple Custom CSS and JS to HyScribe's extension runtime. HyScribe Custom Code is an independent work by HyScaler. It is not made, endorsed or supported by the authors of the original plugin, and HyScaler is its author.

## Credits and licence

- **Original:** Simple Custom CSS and JS 3.56, https://wordpress.org/plugins/custom-css-js/ (archive https://downloads.wordpress.org/plugin/custom-css-js.3.56.zip, SHA-256 `ff35c85a6ee9929324c4d1a922aee4f2184d650e82fd28d878b9cc8f25787285`)
- **Authors as the original states them:** its plugin header says "Author: SilkyPress.com" (https://www.silkypress.com), and its `readme.txt` lists the contributor diana_burduja
- **Licence statements found:** the plugin header says "License: GPLv3" and `readme.txt` says "License: GPLv3" with the URI of the GPL version 3. No file grants a later version, so the original is GPL-3.0-only, and this port is GPL-3.0-only too, unlike the rest of this repository. Both statements are recorded in `Cargo.toml`
- **Bundled third-party parts:** CodeMirror 5, jQuery Tipsy, js-cookie and a jQuery UI stylesheet (all MIT), used by its editor. None is ported or packaged, so the package carries no third-party notices
- **Packaged with the port:** the original's `readme.txt`, unchanged, in `public/`, and the GPL version 3 as `LICENSE`

The port keeps the original's identifiers so a site moves between this port and the PHP plugin: the plugin file `custom-css-js/custom-css-js.php` it replaces, the post type `custom-css-js`, the options `custom-css-js-tree`, `ccj_settings` and `ccj-custom_codes_for_block_editor`, the meta keys `options` and `_active`, the role `css_js_designer` with its `custom_css` capabilities, the filter `ccj_default_url_protocol` and the uploads folder `custom-css-js/`.

## What it does

- Prints each snippet of the tree `custom-css-js-tree` where PHP prints it: CSS, JavaScript and HTML, in the header or footer (and after `<body>` for `wp_body_open`), on the front end, in the admin and on the login screen, internal or as an external file, in the tree's order (`wp_footer` at priority 40, the rest at 10)
- An internal snippet prints the file the original's save writes: the code wrapped in `<style>` or `<script>` with the start and end markers, the default comment replaced, comments removed for a locale other than English or a code with its own script tag, ` type="text/css"` and ` type="text/javascript"` dropped when the theme supports HTML5 scripts and styles, and the markers dropped when the settings say so
- An external snippet prints its `<link>` or `<script>` tag to the uploads folder, protocol relative unless `ccj_default_url_protocol` answers true; an HTML snippet prints its post's content
- Enqueues jQuery on the front end when the tree says a snippet uses it
- Rebuilds the tree as the original does when a snippet is trashed or restored in the admin, and once on `admin_init` after an upgrade (`ccj-custom_codes_for_block_editor`)
- Activation adds the role `css_js_designer` ("Web Designer") when it is missing and the user can update plugins, and gives it and the administrator the ten `custom_css` capabilities; the original has no uninstall, and neither has the port
- Registers the post type `custom-css-js` with the original's arguments and puts the Settings link first among the plugin's action links
- Everything above matches PHP with the plugin active (`reference/golden.sh`, `tests/golden/oracle.tsv`: 17 snippets, every tree key in twelve theme and settings states, the post type, the role, the links and the tree rebuild)

## What it leaves out

- The editor screens: the code editor with CodeMirror, its meta boxes, the Add Custom CSS, JS and HTML pages, the list columns, filters and sorting, the active toggle and the permalink. SDK 0.9 gives a plugin's post types their list screens with its own columns, which the port does not use yet, and serves no meta boxes
- The settings page; `ccj_settings` is read, never written
- Writing snippet files: the SDK writes no files where the PHP plugin keeps them (SDK 0.9's own files of an extension are kept from the web), so an internal snippet is printed from its post, and an external one is linked to the file the PHP plugin wrote. A snippet saved on HyScribe after a switch has no external file until it is saved again under PHP
- The block editor's snippets (`block_css.css`, `block_js.js` and `enqueue_block_assets`): they need file writes and the block editor's asset hook
- `flush_rewrite_rules()` on activation and the translations
- Snippets on the login screen print once the site's owner approves `login_head` and `login_footer`, which HyScribe fires to extensions from v0.2.9 on as sensitive hooks. Front end footer and after `<body>` snippets print on block and classic themes' pages alike from v0.2.9 on. Admin and login snippets after `<body>` (`admin_body_open`, `login_body_open`) are not hooked, as in PHP
- The role on a new HyScribe site: the original adds it only when the activating user can `update_plugins`, which HyScribe never grants (as PHP with `DISALLOW_FILE_MODS`), so activation adds nothing there; a site moved from PHP keeps the role it had

Built for SDK 0.9 (`hyscribe:sdk@0.9.0`), so it needs HyScribe 0.2.9 or later. Build the package with `build.sh [out folder]` (`CCJ_ZIP=<file>` reads the pinned archive from a file). Fuzz targets `code` and `json` (`cd fuzz && cargo +nightly fuzz run code`).
