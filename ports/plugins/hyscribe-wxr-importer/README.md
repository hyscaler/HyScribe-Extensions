# HyScribe WXR Importer

Drop-in port for WordPress Importer 0.9.7 by wordpressdotorg, GPL-2.0-or-later.

HyScribe WXR Importer is a HyScribe plugin that ports the WordPress plugin WordPress Importer. NetTantra Technologies is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: WordPress Importer 0.9.7, https://wordpress.org/plugins/wordpress-importer/
- Pinned archive: https://downloads.wordpress.org/plugin/wordpress-importer.0.9.7.zip (SHA-256 d1b4d5c516351a5433fd98a58e1ff965c7822048d63de38840b6c7c506f422a6)
- Original authors and copyright holders: Plugin header author: wordpressdotorg (https://wordpress.org/); readme contributor: wordpressdotorg. The plugin states no copyright line of its own.
- Original licence: GPL-2.0-or-later. The plugin header says "License: GPLv2 or later" and its readme.txt says "License: GPLv2 or later" (License URI https://www.gnu.org/licenses/gpl-2.0.html).
- This port is AGPL-3.0-or-later. The original's copyright notices stay in the code, and a package carries the original's licence notices.

## Independence

HyScribe WXR Importer is an independent port. It is not made, endorsed, sponsored or supported by the authors of WordPress Importer, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, tables, post types, meta keys, shortcodes, hooks and REST namespaces) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

WordPress Importer 0.9.7's pure core (`hyscribe-plugin-wxr-importer`), not wired to a site yet: its WXR reader, as PHP's importer reads a file through SimpleXML, and the import's steps after it (the author mapping and new users, categories, tags and terms with their parents and meta, posts with their terms, threaded comments and meta, menu items, then post and menu item parents, attachment URLs and featured images remapped), each WordPress function it calls being a method of a `Site` trait the host is to carry out. Matched against PHP on 31 files: WordPress's own export of the default install, the Theme Test Data, posts, terms, comments, meta and menus edge cases, WXR 1.0 and XML edge cases, by what the reader returns and by every call the import makes, with its arguments, in order; and against PHP's own conversions on 206 cases (casts, array keys, `maybe_unserialize()`, `serialize()`, menu classes, URL stubs). The reader is bounded (128 MiB, 8 million nodes, libxml2's depth and text limits), never fetches anything and refuses a DTD; fuzz target `wxr`. Refused, not guessed: a file libxml2 would not read (PHP then tries its fallback reader) or in an encoding other than UTF-8, URL rewriting, serialized references, custom serialization, enums and nesting past 64 levels, and menu classes PHP turns into an error or a float's text. A menu item's meta is read for its `_menu_item_*` keys only (PHP lets any key overwrite the importer's variables)

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- its own PHP (wordpress-importer.php, class-wp-import.php, compat.php, parsers.php, parsers/): GPL-2.0-or-later; the SimpleXML reader and the import's steps ported, the other readers and the admin screens not
- php-toolkit (WordPress's XML, ByteStream, Encoding and DataLiberation components, used by its fallback reader and URL rewriting): its XML folder carries the GPL version 2 text (LICENSE.md) and states no version of its own, the rest no notice; not ported
- php-toolkit/vendor/composer: MIT; not ported
- php-toolkit/DataLiberation/vendor-patched (brick/math, psr/log, psr/event-dispatcher, rowbot/url, rowbot/idna, rowbot/punycode, symfony polyfills and deprecation-contracts): MIT; not ported

Tested natively against PHP's goldens.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
