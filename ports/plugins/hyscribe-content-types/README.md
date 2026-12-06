# HyScribe Content Types

Drop-in port for Custom Post Type UI. It registers the post types and taxonomies a site stored with that plugin, so a site moving to HyScribe keeps its content types. HyScribe Content Types is built and maintained by NetTantra Technologies for HyScribe's extension runtime.

## Attribution and credits

- Original: Custom Post Type UI 1.19.3, https://wordpress.org/plugins/custom-post-type-ui/
- Authors and copyright holders as the original states them: its plugin header says `Author: WebDevStudios` (https://webdevstudios.com/), and its `readme.txt` lists the contributors webdevstudios, pluginize, tw2113 and williamsba1
- Licence, with the exact statements found: the plugin header says `License: GPL-2.0+` and `@license GPL-2.0+`, `readme.txt` says `License: GPL-2.0+`, and the bundled `LICENSE` file is the GNU GPL version 2 text. Read together they grant version 2 or any later version, so the port is AGPL-3.0-or-later (HyScribe's ADR 0004 amendment of 2026-12-04). The archive's SHA-256 is in `Cargo.toml`
- This port is independent. It is not endorsed by, affiliated with or supported by the original's authors. NetTantra Technologies is the port's author

## What is ported

- The registration of the post types and taxonomies stored in the options `cptui_post_types` and `cptui_taxonomies`: the arguments of `register_post_type()` and `register_taxonomy()` built field by field as the original builds them, checked against PHP WordPress 7.1.5 on 2,800 stored options (`tests/golden/register.tsv`)
- The saves and deletes of post types and taxonomies, and the import and export of the options, as pure functions over the stored options
- The Tools screen's import and export tabs
- The helper functions those use (`htmlspecialchars()`, `html_entity_decode()`, `sanitize_text_field()`, `(int)` casts and the rest), each compared with PHP over a corpus
- Every stored value is untrusted. It is read by a fuzzed parser, an entry PHP would stop on is skipped, and an import is validated before it replaces an option (the original stores whatever JSON it is given)

## What is left out

- The add and edit forms, the listings, the Get Code and Debug info tabs, the Help and About pages, the WPGraphQL and WPML glue, the wp-cli commands, the upsell and newsletter code, and the plugin's scripts and styles
- The `cptui_*` filters and actions third parties attach to (the host does not fire them for an extension's own hooks yet)
- Floats: an option value held as a float is refused (the entry is not registered) rather than printed by guesswork
- Registering the stored types on a site: SDK 0.7 serves no option read while an extension loads, so the port reports that and registers nothing until the host does
- Wiring the saves and the import to a request: an admin page cannot yet read its `$_POST`, nonce or `wp_kses_post()` through the SDK. The host features this needs are in the port's report to the maintainers

## Bundled third-party parts

The original bundles vanilla-icon-picker (MIT, by its authors, in `build/`). It is not taken and not packaged.

## Building

`cargo test -p hyscribe-plugin-content-types`. The PHP goldens are recorded with `reference/golden.sh` (see its header).
