# HyScribe Maintenance Mode

Drop-in port for Maintenance 4.33 by WebFactory Ltd, GPL-2.0-or-later.

HyScribe Maintenance Mode is a HyScribe plugin that ports the WordPress plugin Maintenance. NetTantra Technologies is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Maintenance 4.33, https://wordpress.org/plugins/maintenance/
- Pinned archive: https://downloads.wordpress.org/plugin/maintenance.4.33.zip (SHA-256 142fd34e723dadd349c3442ebc16b6cae39b7e61a104f7785ca50f6ba9a5ea74)
- Original authors and copyright holders: "Copyright 2013-2026 WebFactory Ltd", as maintenance.php states it. Plugin header author: WebFactory Ltd; readme contributor: WebFactory.
- Original licence: GPL-2.0-or-later. The readme.txt says "License: GPLv2 or later"; maintenance.php says "License: GPL2" and its notice names "the GNU General Public License, version 2" without "or later". The port relies on the declared "GPLv2 or later" and records both statements.
- This port is AGPL-3.0-or-later. The original's copyright notices stay in the code, and a package carries the original's licence notices as public/NOTICE.txt, beside the readme.txt.

## Independence

HyScribe Maintenance Mode is an independent port. It is not made, endorsed, sponsored or supported by the authors of Maintenance, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, tables, post types, meta keys, shortcodes, hooks and REST namespaces) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

Maintenance 4.33's maintenance page (`hyscribe-plugin-maintenance-mode`, SDK 0.7): the page visitors get while the option `mtnc-options` has the site under maintenance, printed from `template_redirect` as PHP prints it (head, styles, background image or video, the header, content, footer and logo modules, the login form's markup), matching PHP byte for byte on 24 recorded pages, with its status (200, or 503 with `Retry-After: 3600` where "503" is on) and its `Expires` and `Cache-Control` headers, and the decision of which requests get it (the admin, login and `xmlrpc` entrances, a custom login URL, search engine crawlers, the IP list, the page whitelist and blacklist, logged in users, `mtnc_force_display`, `?maintenance-preview` and `?mainwpsignature`) matching PHP on 42 recorded requests; fuzz targets `json`, `markup` and `decide`. Its module texts go through the plugin's own `wp_kses_wf()`, which the SDK has no call for: the port filters text and the common tags (`p`, `span`, `div`, `a`, `strong`, `em`, `ul`, `li`, headings, `br`, `img` and the rest of its list, with `style`, `class`, `id`, `title`, `href`, `target`, `src`, `alt`, `width` and `height`) as KSES does, matching PHP on 37 recorded cases, and prints the text of any other markup. Not ported, and listed rather than faked: the settings page and the `maintenance_options` upgrade (SDK 0.7 serves an options page and `register_setting()`, but the settings save answers 501, an extension's admin page takes no scripts or nonces, and there is no media library picker, colour picker or admin AJAX, which the page's editor, background and logo picks need), the admin bar's status switch and the status AJAX actions, the page's login (no sign in or nonce check for a plugin, so the form is printed and a post to it is refused), the direct access link, the site password and the cookies they set and read (no cookies), the site icon's links, the `mtnc_*` actions printed inside the page, and the upgrade from the free `maintenance_options`

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- its own PHP (maintenance.php, frontend/index.php), CSS (frontend/css), front end script (frontend/js/frontend.js), the sample background image (img/mt-sample-background.jpg, no notice of its own, so under the plugin's) and css/font/bunnyfonts.json (the font names and variants the page asks fonts.bunny.net for): GPLv2 or later; ported, and the front end files packaged, the font list taken as src/fonts.rs
- the admin's CSS, scripts and images (css/, js/, img/): the plugin's own under GPLv2 or later, with Super simple WYSIWYG editor 0.9.0 (MIT), SweetAlert 2 (MIT), jscolor (GNU GPL v3), Ace (BSD) and Web Font Loader (Apache-2.0) as the readme lists them, plus select2 and jquery.fonticonpicker, whose notices the port has not checked: none is taken or packaged, as the admin is not ported

No part is GPL-2.0-only by every statement, unlicensed or non-free.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
