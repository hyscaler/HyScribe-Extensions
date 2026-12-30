# Kadence

Drop-in port for Kadence 1.6.0.2 by Kadence WP, GNU General Public License v3.0 (or later).

This is a HyScribe classic theme package (ADR 0023), written in Go and built with TinyGo, that ports the WordPress theme Kadence. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Kadence 1.6.0.2, https://wordpress.org/themes/kadence/
- Pinned archive: https://downloads.wordpress.org/theme/kadence.1.6.0.2.zip (SHA-256 b7dc3b596168f2c2d1df2fde435d5c5af1eb4991e038626a8c2c61f9ae10250f)
- Original author: Kadence WP (style.css header). Its readme credits the Rig starter theme.
- Original licence: GPL-3.0-or-later. style.css and readme.txt say "License: GNU General Public License v3.0 (or later)", and LICENSE is the GPL version 3.
- This port is AGPL-3.0-or-later. A package carries the original's style.css, theme.json, readme.txt and the front end stylesheets and scripts its pages load, unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES) for normalize.css, Splide and css-vars-ponyfill (MIT) and the icons.

## Independence

This port is independent. It is not made, endorsed, sponsored or supported by Kadence WP or Liquid Web, and their names and marks belong to them. Compatibility identifiers (the theme folder `kadence`, the theme mods and the option `kadence_global_palette`, the `kadence_*` hooks and filters, the menu locations, the sidebars, the style and script handles, `kadenceConfig` and the CSS classes) keep the original's names so that sites, child themes and plugins keep working. The files are served at the original's URLs, under `/wp-content/themes/kadence/`.

## What is ported

Kadence 1.6.0.2's front end as a theme component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `kd` and checked against PHP Kadence 1.6.0.2 on WordPress 7.2.

- Templates, byte for byte as PHP prints them: `index.php`, `single.php`, `page.php`, `404.php`, `header.php`, `footer.php`, `sidebar.php`, `comments.php` and the parts of `template-parts/` for the header and footer builders, content, titles and archive titles.
- The header builder: the top, main and bottom rows and their columns, the logo with the site title and tagline in every layout, the primary and secondary navigation, HTML, button, social and search items with the search modal, the mobile header, its items and trigger, the drawer, and the transparent and sticky headers.
- The footer builder: its rows and columns, widget areas, HTML with its placeholders, navigation and social items, and scroll to top.
- The layout component (`check_conditionals()` with the per post `_kad_post_*` meta), body classes, archive and single layouts, entry meta, titles and breadcrumbs (the theme's own trail), comments, the fallback page menu, microdata and the skip link.
- Theme setup: supports and their filters, content width, menu locations, sidebars with `kadence_widget_area_args`, custom logo, the editor palette, and the `initial_version` theme mod written in the admin as PHP writes it.
- Theme mods read through Kadence's defaults (`kadence()->option()` and `sub_option()`), the global palette, and the dynamic CSS (`generate_base_css`, header, footer and page CSS with every `Kadence_CSS` helper) added to `kadence-global` through `kadence_dynamic_css`.
- Styles and scripts as PHP enqueues them, with their preload callbacks, `print_styles`, `kadenceConfig` and `kadenceSlideConfig`, the async script tag filter, resource hints, and Google Fonts from Google's own URL as the original builds it (no other host).
- Kadence's own actions and filters under their names, with the original's priorities and arguments, declared in the manifest.
- Fuzz targets `FuzzDecodeJSON`, `FuzzEscHTML`, `FuzzVersionCompare`, `FuzzConversions`, `FuzzHex2rgb` and `FuzzAsyncTag`.

## Not ported

- The Customizer and its screens, the admin dashboard pages, starter templates and their notices, plugin installs and every outbound call.
- Integrations for plugins HyScribe does not run: WooCommerce (the cart items, product search, shop styles), LearnDash, LifterLMS, Tutor LMS, bbPress, The Events Calendar, Heroic Knowledge Base, Elementor, Divi, Kadence Blocks' header, weDocs and Kadence Galleries, AMP, the WPML configuration, and the breadcrumbs of Yoast SEO, Rank Math, SEOPress and Breadcrumb NavXT. Where one is selected the port prints what PHP prints without the plugin.
- Related posts: the host has no secondary query loop. With `post_related` on, the stylesheet is enqueued as in PHP and the posts are not printed.
- `fse/`, `offline.php` and `500.php` (PWA), the editor styles and Google fonts in the editor, locally hosted fonts (`load_fonts_local`), the `precache` style data and the `kadence_public_post_type_objects` filter.
- Icons under the SIL Open Font License (Font Awesome) and brand and payment marks of no stated source: they print the empty `<span class="kadence-svg-iconset"></span>` PHP prints for an unknown icon. This includes the search icon, the read more arrow and most social icons.
- Simple Lightbox, whose licence the original does not state: with the `lightbox` setting on, its files are left out of the package.
- Texts are English only.

## Goldens

`reference/golden.sh <list> default|ttd` records PHP's pages with Kadence active (through HyScribe's `reference/pages/options.php`, so nothing is written) into `tests/golden/pages-<list>.tsv.gz`, with the answers of the calls of `reference/calls/*.list` on each page (`reference/facts.php`). The lists, with the theme mod states of `reference/variants/<list>.php`:

- `base`: 9 pages of the default install.
- `header`: 104 pages in 17 header and footer states over both fixtures.
- `content`: 160 pages in 30 states of archive, single, page, search and 404 layouts.
- `css`: 216 pages in 18 states of colours, palettes, typography, Google fonts, widths, buttons, header and footer rows, titles and featured images.
- `css-random.tsv.gz`: 400 random settings cases (`reference/css-cases.py`, `reference/css-random.sh`) compared on the dynamic CSS, the fonts link and the preload links.
- `css-helpers.tsv`: 92 answers of `Kadence_CSS`'s helpers (`reference/css-helpers.php`).
- `php.tsv` (`reference/php-golden.php`): PHP's string, number, `empty()`, `==` and `json_encode()` conversions the value type mirrors; `version-compare.tsv` and `esc.tsv`: 3,364 `version_compare()` pairs and 30 escaping rows.

`go test ./kd/` renders every page against a fake host answering from those facts and matches PHP's page, and compares the dynamic CSS, body classes, assets, fonts, preloads, supports, menus, sidebars, image sizes, the footer's hooks and the comment form with PHP's; it also checks that the manifest lists every hook the theme adds to.

## Hosts

Installed by hand on HyScribe 0.2.8 (unpacked into `hyscribe/themes/kadence/` and approved, as 0.2.8 installs no theme package, where HyScribe 0.2.9 and later install it with `hyscribe theme install`) over the default install and Theme Test Data fixtures in primary mode: setup, menus, sidebars and assets register, and every page answers the critical error page, because 0.2.8 does not serve template tags the theme needs on every page, among them `wp_page_menu()` (the header's menu when none is assigned), `wp_nav_menu()` with Kadence's arguments, `get_post_mime_type()` of an attachment, `post_password_required()`, `the_ID()`, `is_post_type_archive()`, `is_email()`, `wp_print_styles()`, `get_post_types()` and `wpautop()`. Tags 0.2.8 serves through other interfaces are answered from them: post and term meta, `get_posts()` of IDs, the thumbnail ID, `wp_get_attachment_image()`, `date_i18n()` and the post times.

## Building and testing

From this folder: `go test -cover ./kd/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]` (`KADENCE_ZIP=<file>` reads the pinned archive from a file).

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
