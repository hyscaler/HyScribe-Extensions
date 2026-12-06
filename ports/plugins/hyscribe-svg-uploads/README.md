# HyScribe SVG Uploads

Drop-in port for Safe SVG 2.5.2 by 10up, GPL-2.0-or-later.

HyScribe SVG Uploads is a HyScribe plugin that ports the WordPress plugin Safe SVG. NetTantra Technologies is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Safe SVG 2.5.2, https://wordpress.org/plugins/safe-svg/
- Pinned archive: https://downloads.wordpress.org/plugin/safe-svg.2.5.2.zip (SHA-256 1a8611c7861ad9ee357432876b7caee7a12fc6c3176fb130085a114844f5df40)
- Original authors and copyright holders: Plugin header author: 10up (https://10up.com); readme contributors: 10up, enshrined, jeffpaul. The plugin states no copyright line of its own in safe-svg.php.
- Original licence: GPL-2.0-or-later. The plugin header says "License: GPL-2.0-or-later" and its readme.txt says "License: GPL-2.0-or-later".
- This port is AGPL-3.0-or-later. The original's copyright notices stay in the code, and a package carries the original's licence notices.

## Independence

HyScribe SVG Uploads is an independent port. It is not made, endorsed, sponsored or supported by the authors of Safe SVG, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, tables, post types, meta keys, shortcodes, hooks and REST namespaces) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

Safe SVG 2.5.2's upload sanitizer as pure code (`hyscribe-plugin-svg-uploads`): `Svg_Sanitizer::sanitize_markup()` with the plugin's default settings (svg-sanitize 1.1.0's allow lists, `href` checks, `<use>` reference limits, PHP tag and DOCTYPE stripping and its checks before parsing), over a parser and serializer that read and write XML as libxml2 does for PHP, and the width, height and orientation `svg_dimensions()` reads back for the attachment metadata, matched against PHP over a corpus of benign, editor, WordPress core, malformed and hostile SVGs and generated deep and huge ones; fuzz targets `sanitize` and `dimensions`. Where PHP keeps a file this port does not model (encodings other than UTF-8, XML 1.1, names that are not qualified names, svgz, files over 10,000,000 bytes) it refuses rather than guesses. It also refuses two holes PHP leaves open: CSS in style sheets or `style` attributes with a script URL, `expression()`, a binding, a data URL other than an image or a backslash escape (comments, white space and case set aside), and a namespace URI holding `<`, which libxml2 writes back unescaped, so that where the block inlines the SVG in HTML `<title><style><g xmlns:a="</style><img onerror=...>">` breaks out of the style element. Its hooks (`wp_handle_upload_prefilter`, `wp_generate_attachment_metadata`, `upload_mimes`, the media library's dimensions) wait for media hooks the SDK does not have

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- its own PHP (safe-svg.php, includes/): GPL-2.0-or-later; ported in part
- vendor/enshrined/svg-sanitize 1.1.0: GPL-2.0-or-later by its composer.json ("license": ["GPL-2.0-or-later"], in vendor/composer/installed.json); its LICENSE file is the GNU GPL version 2 text and its sources carry no notices; ported (the sanitizer, its allow lists and its reference checks)
- vendor/composer (the autoloader): MIT; not ported
- its block editor scripts and styles (dist/, includes/blocks/) and assets/safe-svg.css: GPL-2.0-or-later with the plugin; not ported

Tested natively; the goldens come from PHP Safe SVG (reference/).

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
