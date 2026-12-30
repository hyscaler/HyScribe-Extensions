# OceanWP

Drop-in port for OceanWP 4.3.0 by OceanWP LLC, GNU General Public License v2.0 or later.

This is a HyScribe classic theme package (ADR 0023), written in Go and built with TinyGo, that ports the WordPress theme OceanWP. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: OceanWP 4.3.0, https://wordpress.org/themes/oceanwp/
- Pinned archive: https://downloads.wordpress.org/theme/oceanwp.4.3.0.zip (SHA-256 fc501b4c6f8023a665f10c8f8530e10c94439f4736efd1ef0e4ca72b02b7f06d)
- Original author: OceanWP LLC (style.css header "Author: OceanWP"). Its breadcrumb trail is based on Breadcrumb Trail by Justin Tadlock, GPL-2.0-or-later.
- Original licence: GPL-2.0-or-later. style.css says "License: GNU General Public License v2.0 or later" and readme.txt "License: GPLv2 or later".
- This port is AGPL-3.0-or-later. A package carries the original's style.css, rtl.css, readme.txt and the front end stylesheets, scripts and icon fonts its pages load, unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

This port is independent. It is not made, endorsed, sponsored or supported by OceanWP LLC, and its names and marks belong to it. Compatibility identifiers (the theme folder `oceanwp`, the option `theme_mods_oceanwp` and its setting names, the `ocean_*` and `oceanwp_*` hooks and post meta, the menu locations, the sidebars, the image sizes, the style and script handles, `oceanwpLocalize` and the CSS classes) keep the original's names so that sites, child themes and plugins keep working. The files are served at the original's URLs, under `/wp-content/themes/oceanwp/`.

## What is ported

OceanWP 4.3.0's front end as a theme component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `owp` and checked against PHP OceanWP 4.3.0 on WordPress 7.2.

- The templates and partials, byte for byte as PHP prints them: `index.php`, `singular.php`, `page.php`, `search.php`, `image.php`, `404.php`, `header.php`, `footer.php`, `sidebar.php`, `sidebar-left.php`, `comments.php`, `searchform.php`, the landing template and the parts of `partials/` (header, top bar, mobile menus, page header and subheading, entries, single posts, search, footer, scroll to top).
- Theme setup on `after_setup_theme`: the supports, the menu locations, the sidebars on `widgets_init`, the image sizes, the custom header and logo, the editor style, the emoji and lightbox settings with their migrations, and the installed version option.
- The theme mods with OceanWP's Customizer defaults, read from `theme_mods_oceanwp` as `get_theme_mod()` reads them, and the post meta of its settings (`ocean_*`).
- The header styles (minimal, transparent, top, full screen, centre, medium, vertical and custom), the logos (retina, responsive, full screen), the header social menu and media, the top bar with its content and social links, the search forms in the menu, overlay, drop down and header replace, and the mobile menus (drop down, sidebar and full screen) with their icons and hamburgers.
- The page header and its title styles, the subheading and the breadcrumb trail (Breadcrumb Trail as OceanWP ships it, with its schema), and the SEOPress and Rank Math breadcrumb hooks.
- The blog entries (large, grid, masonry and thumbnail), their meta and excerpts, pagination styles, the single post layouts and headers, post navigation, author box, related posts and comments, the sidebars and their positions, footer widgets, footer bottom and scroll to top.
- The dynamic CSS of the theme mods with their defaults (colours, typography and fonts, layout, sidebars, header, top bar, blog, footer and the CSS variables), inlined as OceanWP prints it, and the Google fonts of the typography settings.
- The stylesheets and scripts in PHP's order with their handles, dependencies, versions and `oceanwpLocalize`, the body and post classes, and OceanWP's own actions and filters under their names.
- Fuzz targets `FuzzDecodeJSON`, `FuzzEscHTML`, `FuzzConversions`, `FuzzIntKey`, `FuzzSprintf` and `FuzzMinifyCSS`.

### Icons without Font Awesome

Font Awesome's font files are left out (SIL Open Font License 1.1; see THIRD-PARTY-NOTICES). The port prints the icon markup PHP prints, and the packaged Simple Line Icons font (OceanWP's default `sili` set) draws most icons. The icons whose default class is a Font Awesome one show nothing:
- the arrows (`angle_*`, `caret_*`, `double_arrows_*`, `long_arrow_alt_*`, `arrow_*`, `chevron_*` but `chevron_up`), so the scroll to top button (`fa fa-angle-up`) and the menus' drop down arrows print empty;
- the social and brand icons the top bar and header social menus offer beyond Simple Line Icons (Facebook, Pinterest, LinkedIn, YouTube, TikTok and the rest of the `fab` set);
- a few others: `heart`, `hashtag`, `clock`, `copyright`, `spinner`, `quote_left`, `quote_right`, `envelope_open`, the shopping icons.

A site that sets `ocean_theme_default_icons` to `svg` gets OceanWP's own SVG icons for all of them.

## Not ported

- The Customizer's screens and controls and its live preview (hyscaler/HyScribe#79), the setup wizard, the demo import, the theme panel, the admin notices and the activation notice, the extensions store and upsells, and the white label settings.
- Ocean Extra's features (its metabox, mega menus, custom header and footer templates' builder, local Google fonts), the licensing SDK (Freemius, `owp_fs`) and telemetry.
- WooCommerce, Easy Digital Downloads, Elementor, Beaver Builder, LifterLMS, LearnDash, The Events Calendar and the other compatibility parts, and `wpml-config.xml`.
- The PWA templates (`500.php`, `offline.php`, `header-pwa.php`, `footer-pwa.php`), which only the PWA plugin loads.
- OceanWP's menu walker (`OceanWP_Custom_Nav_Walker`): the host prints menus with core's walker, so its `dropdown` and `menu-link` classes, the drop down arrows, mega menus and menu item descriptions are missing.
- Texts are English only.
- Not packaged: the screenshot, the other images, Font Awesome's font files, the SmoothScroll script, the Sass sources, the admin, Customizer and WooCommerce files. See THIRD-PARTY-NOTICES.

### Outbound calls in the original

Every file of `inc/` was read for calls to other hosts. The port makes none of them:

- `inc/themepanel/theme-panel.php`: `wp_remote_get()` of `https://api.wordpress.org/plugins/info/1.2` (the recommended plugins of the theme panel), Google's Poppins font for the panel's own page, and Freemius links.
- `inc/customizer/helpers.php`: `wp_remote_get()` of the theme's own `customizer/assets/svg.json` over HTTP, for the Customizer's icons.
- `inc/activation-notice/class-oceanwp-plugin-manager.php`: `plugins_api()` for the activation notice's plugin installs.
- `inc/customizer/callback.php`: Freemius's pricing check, only with Ocean Extra.

Fonts load from Google: the Google fonts of the typography settings are linked as `//fonts.googleapis.com/css?family=...`, as OceanWP links them (`inc/customizer/css-output/typography.php`); without Ocean Extra the original has no local option, so the port has none either. The link goes to the visitor's browser; the server makes no call.

## Goldens

`reference/golden.sh <list> default|ttd` records PHP's pages with the theme active into `tests/golden/pages-<list>.tsv.gz`, with what the theme asked of WordPress on each page (`reference/facts.php`, the calls of `reference/calls/*.list`): 285 pages over the default install (165, kept compressed) and the Theme Test Data (120, kept as their SHA-256), in 123 states of `reference/variants/*.php` (header styles, top bar, page title styles, blog and single layouts, sidebar positions, footer widget columns, colours, typography and fonts, scroll to top, mobile menus, search styles, logos, header media and random settings), every template among them; 7.1 MB in all. `reference/covB-golden.php` records PHP's answers of the text and CSS helpers into `tests/golden/covB.json`, `reference/esc-golden.php` 30 escaping rows and `reference/php-golden.php` 376 rows of PHP's conversions. `reference/icons.php`, `reference/fonts.php` and `reference/entities.php` write `owp/a_icons_gen.go`, `owp/c_fonts_gen.go` and `owp/entities.go`. `go test ./owp/` renders every page against a fake host answering from those facts and matches PHP's page (with `OWP_PAGES=<folder>`, the folder `golden.sh` filled with the Theme Test Data pages, it shows where a hashed page differs), its inline CSS, body classes and own head output, and checks the setup, the assets and the manifest's hooks against PHP's. Coverage of `owp`: 95.5% of statements.

## Hosts

Tested end to end on HyScribe 0.2.8 with `reference/e2e.sh` (the package unpacked into `hyscribe/themes/oceanwp/` and approved by hand, as 0.2.8 installs no theme package, where HyScribe 0.2.9 and later install it with `hyscribe theme install`; each state's mods and options stored in the fixture database), over the default install and Theme Test Data fixtures in primary mode: 153 default and 84 Theme Test Data pages compared, and 48 more left out, whose states need filters or post meta or whose full page is not kept.
- The inline CSS matched PHP's on every page but one, where `has_header_image()` is not served.
- The body classes differed only by `post-in-category-*` (`get_the_category()` of a post, 85) and `has-header-video` (71).
- The theme's parts matched whole on 9 default and 2 Theme Test Data pages. The rest differed where 0.2.8 does not serve a tag or its arguments, so the port prints WordPress's form without them or nothing: the author's link and the comments link of the entry meta (`the_author_posts_link()`, `comments_popup_link()`), the `entry` post class (core's `post_class()` does not apply the theme's filter), the breadcrumbs of a post and of terms (`get_query_var()`, `single_post_title()`, `wp_get_post_terms()`), `wp_list_comments()` with `format`, `comment_form()` with arguments, numbered pagination (`paginate_links()`), thumbnail captions, the search results count, post formats, and the menus' walker markup (above).
- The theme failed no page. `/?author=1` answers 404 by design (`AUTHOR_ARCHIVES`).
- Tags 0.2.8 does not serve as template tags but answers through other SDK interfaces, which the port uses: post meta (`meta`), `get_posts()` of IDs and the search's `found_posts` (`query`), a post's stored fields, `has_excerpt()` and the global post's permalink and title (`query::get_post`, the tags without arguments), the category list (`get_the_category_list`), the header text colour (`theme_mods_oceanwp`), attachments (`attachments`) and dates (`dates`).

## Building and testing

From this folder: `go test -cover ./owp/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]` (`OCEANWP_ZIP=<file>` reads the pinned archive from a file). End to end: `HYSCRIBE_BIN=<hyscribe> reference/e2e.sh <package.hyx> default|ttd` with the fixture database and the PHP oracle of `golden.sh` up.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
