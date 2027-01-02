# GeneratePress for HyScribe

A port of the GeneratePress theme to HyScribe's extension runtime, as a classic theme component (`hyscribe-theme-generatepress`, SDK 0.9). It is an independent work by HyScaler, not made, endorsed or supported by the authors of the original theme.

## Credits and licence

- **Original:** GeneratePress 3.6.1, https://wordpress.org/themes/generatepress/ (archive https://downloads.wordpress.org/theme/generatepress.3.6.1.zip, SHA-256 `5c3b4ab2e7c37a665fec001a049edf9977b073cb77f1bfd25c0fc7373b7deec7`)
- **Authors and copyright as the original states them:** "GeneratePress, Copyright 2014-2025 EDGE22 Studios LTD." (`style.css`), author Tom Usborne
- **Licence statements found:** `style.css` says "License: GNU General Public License v2 or later" and `readme.txt` "License: GPLv2 or later", so the original is GPL-2.0-or-later and this port is AGPL-3.0-or-later
- **Bundled third-party parts:** the Unsemantic grid (MIT or GPL) and Font Awesome's icon font (SIL OFL 1.1, its CSS MIT) are packaged unchanged; the Customizer's selectWoo, TinyColor and react-select (MIT) are not packaged
- **Packaged with the port:** the theme's `style.css`, `readme.txt`, screenshot, stylesheets, fonts and front end scripts, unchanged, in `public/`; its editor stylesheets `block-editor.css` and `editor-typography.css` too; its PHP, `inc/`, the Customizer's and the dashboard's scripts and styles and the block editor's script are not packaged

The port keeps the original's identifiers, so a site moves between it and the PHP theme: the theme folder `generatepress`, the options `generate_settings`, `generate_spacing_settings`, `generate_dynamic_css_output` and `generate_dynamic_css_cached_version`, the post meta `_generate-*`, the menu location `primary`, the widget areas `sidebar-1`, `sidebar-2`, `header`, `footer-1` to `footer-5`, `footer-bar` and `top-bar`, and every `generate_*` action and filter name.

## What it ports

- `generate_setup()`: theme supports, the `primary` menu location, the editor colour palette from the global colours, the content width and the editor style
- `generate_widgets_init()`: the widget areas with GeneratePress's markup
- The scripts and styles of `generate_scripts()` under their settings: the main, widget area, comments, RTL, mobile and font icon styles (or the floats ones), and the menu, dropdown click, navigation search, search modal and back to top scripts with their settings objects
- The `generate_settings` defaults and the dynamic CSS of them: colours, typography (legacy and the font manager's), spacing, container widths and the search modal, cached in `generate_dynamic_css_output` as PHP caches it
- Body and post classes, the viewport meta tag, the pingback link, the skip link and the a11y script
- The flexbox structure: header, site branding and logo, header widget, primary navigation with its mobile toggle, menu bar items and navigation search, sidebars by layout, footer widgets, the site info with its copyright, the back to top button
- The floats structure's markup with its Unsemantic grid classes on the containers, sidebars and footer widgets (by widget count and the `generate_footer_widget_*_width` filters)
- Templates: `header.php`, `footer.php`, `index.php`, `single.php`, `page.php`, `archive.php`, `search.php`, `404.php`, `comments.php`, `searchform.php`, `sidebar.php`, `sidebar-left.php`, `no-results.php` and the `content*.php` parts
- Entry header and footer meta (date, author, categories, tags, comments link), featured images by position, read more links, archive titles, posts pagination
- Each GeneratePress action (`generate_before_header`, `generate_after_entry_title` and the rest) fired after the theme's own callbacks at their priorities, and its class, attribute and scalar filters applied, so a plugin can attach to them (a child theme built on the port cannot yet, see Child themes)
- The menu filters `nav_menu_item_title` (dropdown arrows) and `nav_menu_link_attributes`, `get_the_archive_title`, `navigation_markup_template` and `img_caption_shortcode_width`, `excerpt_more` and `the_content_more_link`; where a host does not run the last two (HyScribe 0.2.10), the port puts their links in the place of core's

## What it leaves out

- The Customizer and the GeneratePress dashboard page: settings are read from `generate_settings` as the PHP theme stores them
- The default sidebar widgets shown when a sidebar has none
- The Google Fonts stylesheets (`generate-fonts` of the legacy typography, `generate-google-fonts` of the font manager) and their preconnect hints: a site using Google fonts gets the font families in its CSS but not the stylesheet that loads them
- `generate_smart_content_width()`, which narrows `$content_width` by layout on `wp`; the port keeps `generate_setup()`'s 1200
- Output of other extensions on the `generate_*` actions, `get_post_format()`, `post_password_required()`, the time of a post, adjacent posts on a single post, comment page counts, `wp_list_comments()` with GeneratePress's own comment callback, comment form fields, `get_avatar()`, the `init` and `wp` actions, the `wp_headers` filter, child theme stylesheet detection and the array filters (`generate_parse_attr`, `generate_logo_attributes`, `generate_media_queries`, the option defaults filters): HyScribe does not serve these to extensions yet, and the port approximates or skips them, so the manifest says `compatibility = "partial"`
- GP Premium, GenerateBlocks and child themes are separate works; a child theme is ported as its own crate on this one (below)

Where the host lacks something the theme needs, the port does it itself:

- Theme mods (the custom logo) are read from the option `theme_mods_generatepress`, where PHP keeps them, as the host does not serve `get_theme_mod()` yet; a child theme's mods are not read
- Archive titles: the host's `the_archive_title()` does not apply `get_the_archive_title` to extensions, so the port applies it and GeneratePress's own callback (the name alone for a category or tag, the avatar and name for an author) to the host's title
- Post classes: the host's `post_class()` does not apply extensions' `post_class` callbacks, so the port applies the filter to the printed classes
- The featured image is printed with `the_post_thumbnail()` and GeneratePress's `itemprop` attribute, as the host's `get_the_post_thumbnail()` takes no attributes
- A site in shadow mode cannot run the port: the host refuses extensions' option reads there

Where the port differs from PHP by choice:

- A number setting that is not a number, such as a `container_width` of `''`: PHP 8 stops the page with a TypeError where the theme adds to it, while the port reads it as 0 and prints the page

## Child themes

The crate is a library a child theme's port builds on, as HyScribe's ADR 0023 ("Child classic themes") has it: the child's crate depends on this one and builds into one component holding both, as PHP loads both themes' `functions.php`. [`examples/child`](examples/child) is the smallest such child, which adds a theme support; GeneratePress enqueues a child's `style.css` as `generate-child`, so a child does not.

- Depend on `hyscribe-theme-generatepress` with `default-features = false`: the default `component` feature holds this theme's own exports, its allocator and panic handler, which the child's `theme!` writes for itself. Build the child's component on its own (`-p <child crate>`), not in one wasm32 run with this crate, which would turn the feature back on.
- `init`: run `GeneratePress::init()` first, then add the child's hooks, each numbered with `GeneratePress::child_callback(own)`, past the parent's (`CHILD_CALLBACKS`); a child's template files of its own are listed with `theme::templates`, which adds them to the parent's (`FILES`).
- `invoke`: `GeneratePress::invoke_with(callback, args, Own::invoke)` runs the parent's callbacks and hands the child's own back to it by the number it gave.
- `render`: render the files the child overrides, and hand the rest to `GeneratePress::render`.
- `activate` and `deactivate`: the parent's.
- The child's manifest names its own id and version and everything both themes use: this manifest's options, meta, user profiles and hooks with the child's own, and `theme_mods_<child>` among the options read, as the child's theme mods are kept there.

What a child cannot change yet, as SDK 0.9 runs a component's own callbacks on a chain the component runs itself through the type it names, here `GeneratePress`, and keeps nothing a library could be told the child's type through without `unsafe`:

- Its callbacks on the hooks this theme runs itself are skipped: every `generate_*` action and filter, and the core filters the port applies in the host's place (`get_the_archive_title`, `post_class`, `comments_popup_link_attributes` and `get_search_form`). The hooks the host runs (`after_setup_theme`, `wp_enqueue_scripts`, `wp_head`, `body_class` and the rest) reach the child's callbacks. Other extensions' callbacks on the `generate_*` hooks run as before.
- The parts this theme renders itself are its own: `get_header()`, `get_footer()`, `get_sidebar()`, `get_template_part()` and `get_search_form()` render GeneratePress's file even where the child has one of that name. A child overrides the main templates the hierarchy picks (`index.php`, `single.php` and the rest), which the host renders through the child's `render`.

Build the package with `build.sh [out folder]` (`GP_ZIP=<file>` reads the pinned archive from a file). Pages are checked against PHP's with `reference/golden.sh`.

## Release notes

Version 3.6.1-5, unreleased.

- **Faster:** the options and post meta the theme reads are asked of the host once in a front end request.

Version 3.6.1-4, unreleased.

- **Fixed:** a child theme's `style.css` is enqueued as `generate-child` after GeneratePress's stylesheet, as GeneratePress does.

See [CHANGELOG.md](CHANGELOG.md).
