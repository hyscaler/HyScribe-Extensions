# Inspiro

Drop-in port for Inspiro 2.3.8 by WPZOOM, GNU General Public License v2 or later.

This is a HyScribe classic theme package (ADR 0023), written in Go and built with TinyGo, that ports the WordPress theme Inspiro. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Inspiro 2.3.8, https://wordpress.org/themes/inspiro/
- Pinned archive: https://downloads.wordpress.org/theme/inspiro.2.3.8.zip (SHA-256 aa8ee1558852f00bf4a0a292d0325423469612db4007ca2f3f62331a38441d48)
- Original author: WPZOOM (style.css header "Author: WPZOOM"; readme.txt "Inspiro WordPress Theme, Copyright 2025 WPZOOM BV"). Inspiro is based on Twenty Seventeen, (C) 2012-2020 Automattic, Inc., GPL-2.0-or-later.
- Original licence: GPL-2.0-or-later. style.css and readme.txt say "License: GNU General Public License v2 or later".
- This port is AGPL-3.0-or-later. A package carries the original's style.css, theme.json, readme.txt, its front end stylesheets and scripts and its default header image unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

This port is independent. It is not made, endorsed, sponsored or supported by WPZOOM, and their names and marks belong to them. Compatibility identifiers (the theme folder `inspiro`, the option `theme_mods_inspiro` and its setting names, the `inspiro_*` and `inspiro/*` hooks, the menu locations, the sidebars, the image sizes, the style and script handles and the CSS classes) keep the original's names so that sites, child themes and plugins keep working. The files are served at the original's URLs, under `/wp-content/themes/inspiro/`.

## What is ported

Inspiro 2.3.8's front end as a theme component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `insp` and checked against PHP Inspiro 2.3.8 on WordPress 7.2.

- The 43 template files, byte for byte as PHP prints them: `index.php`, `archive.php`, `search.php`, `single.php`, `page.php`, `404.php`, `header.php`, `footer.php`, `sidebar.php`, `comments.php`, `searchform.php`, the six page templates of `page-templates/` and the template parts of `template-parts/` (post formats, the hero, branding, navigation, footer widgets and site info, top bar, pre-footer, preloader and back to top).
- Theme setup on `after_setup_theme`: the supports, the menu locations, the eight sidebars on `widgets_init`, the image sizes, the editor style, the custom header with its default image and video, and `$content_width` on `template_redirect`, each as Inspiro adds it.
- The theme mods with Inspiro's Customizer defaults, read as `get_theme_mod()` reads them, and its `theme_mod_display_content` filter.
- The header and footer builders (`inspiro_header_builder_*`, `inspiro_footer_builder_*`), with their layouts read and repaired as `get_layout_data()` does.
- The colour schemes and palettes, and the dynamic CSS (`inspiro/dynamic_theme_css` and its selectors) inlined after `inspiro-style`, with the container widths.
- The fonts of the typography settings as `Inspiro_Fonts_Manager` loads them, from Google Fonts with the stored settings: the same URL, `https://fonts.googleapis.com/css`, and no other host.
- The stylesheets and scripts of `wp_enqueue_scripts` with their handles, dependencies and versions, the Vimeo header video handler, the body and post classes, the `wp_head` and `wp_footer` callbacks, and the filters on excerpts, the header image tag, attachment image sizes, the tag cloud, the header video settings, menu item titles and both `theme.json` data filters.
- Inspiro's own actions (`inspiro_masthead_start`, `inspiro_after_body_open`, `inspiro_before_footer`) and filters under their names.
- The comment form with Inspiro's fields, labels, comment field, cancel link and greeting. The host's `comment_form` takes only `title_reply` of a theme's arguments, and a theme may not read `wp_get_current_commenter`, so the port asks the host for core's form (which fills a returning commenter's fields and runs the `comment_form_*` hooks) and rewrites it. Where this differs from PHP: the `comment_form_*` filters of other extensions see core's fields and arguments rather than Inspiro's, a core field one of them changed stays as it made it, and the cookies consent field is shown also where another extension removed core's.
- Fuzz targets `FuzzDecodeJSON`, `FuzzEscHTML`, `FuzzConversions`, `FuzzMediaIn`, `FuzzBuilderLayout`, `FuzzSprintf` and `FuzzSanitizers`.

## Not ported

- The Customizer's screens and controls, its guided tour and live preview (hyscaler/HyScribe#79), the admin pages, the admin notices, the review prompts, the deactivation survey and every marketing part.
- The TGM plugin installer, the WPZOOM AI Connect installer, the starter content and starter sites, the design library button and the theme upgrader.
- WooCommerce and Elementor parts, and `wpml-config.xml`.
- The local copy of Google's fonts (the WPTT Webfont Loader): the port always links Google's URL, as Inspiro does when that setting is off.
- Texts are English only.
- Not packaged: the screenshot (generated with AI, no licence stated), the other images (several state no licence), the patterns, the admin, Customizer and WooCommerce files and scripts. See THIRD-PARTY-NOTICES.

### Outbound calls in the original

Every file of `inc/` was read for calls to other hosts. The port makes none of them:

- `inc/marketing-functions.php`: `wp_remote_get()` of `https://www.wpzoom.com/frame/inspiro-lite-starter-sites.json` and `inspiro-starter-sites.json` (the starter sites lists of the admin page).
- `inc/classes/class-inspiro-wptt-webfont-loader.php`: `wp_remote_get()` of Google's CSS and `download_url()` of each font file, to keep the fonts locally.
- `inc/admin/pluginInstaller/class-inspiro-plugin-installer.php` and `inc/classes/class-tgm-plugin-activation.php`: `plugins_api()` and `download_url()` of recommended plugins.
- `inc/classes/class-wpzoom-ai-connect-installer.php` and `inc/admin/design-library-button.php`: admin `fetch()` calls that install plugins.
- `inc/admin/pages/support.php`: a subscription form posted to `https://www.wpzoom.com/wp-json/wpzoom/v1/subscribe/product`.
- `inc/classes/class-inspiro-after-setup-theme.php`: the demo import files on `www.wpzoom.com`, for the starter sites importer.
- `inc/common-functions.php`: a `preconnect` hint to `https://fonts.gstatic.com`, only for a handle `inspiro-fonts` that Inspiro never enqueues, so PHP never prints it either.

The packaged `custom-header-vimeo.min.js` loads Vimeo's player API in the visitor's browser when the header video is a Vimeo link, as in the original.

## Goldens

`reference/golden.sh base|random default|ttd` records PHP's pages with the theme active into `tests/golden/pages-*.tsv.gz`, with what the theme asked of WordPress on each page (`reference/facts.php`, the calls of `reference/calls/base.list`): 556 pages over the default install and Theme Test Data fixtures (364 in the 52 states of `reference/variants/base.php`, 192 in the 24 random states of `reference/variants/random.php`), every template and page template among them. `reference/filters-golden.php` records 151 rows of the filters, the builders' layouts and the helpers; `reference/esc-golden.php` 30 escaping rows; `reference/php-golden.php` 376 rows of PHP's conversions. `reference/data.php` writes `insp/data_gen.go` (defaults, palettes, system fonts, icons) and `reference/entities.php` `insp/entities.go`. `go test ./insp/` renders every page against a fake host answering from those facts and matches PHP's page, its inline CSS, body classes and own head output, and checks the setup, assets, content width and filters against PHP's.

## Hosts

Tested end to end on HyScribe 0.2.15 with `reference/e2e.sh` (the package installed with `hyscribe theme install --unsigned`, each state that mods and options make stored in the fixture database), over the default install and Theme Test Data fixtures in primary mode. Every published post answers 200 with PHP's comment form, as a visitor and as a returning commenter, and the server logs no denied read. Logged in, the form differs only in HyScribe's admin and login addresses and in the unfiltered HTML nonce, which HyScribe does not print.

The rest of the theme's parts still differ from PHP's on most pages, where the host does not serve a tag or its arguments, so the port prints WordPress's form without them or nothing: the menu without an assigned menu (`wp_list_pages()`), the custom header markup, the comment list with Inspiro's callback, avatars, and the body classes of `is_multi_author()` and the header video. `/?author=1` answers 404 by design (`AUTHOR_ARCHIVES`). A Post Comments Form block inside a post's content takes the block theme's button classes on HyScribe.

## Building and testing

From this folder: `go test -cover ./insp/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]` (`INSPIRO_ZIP=<file>` reads the pinned archive from a file). End to end: `HYSCRIBE_BIN=<hyscribe> reference/e2e.sh <package.hyx> default|ttd` with the fixture database and the PHP oracle of `golden.sh` (run with `INSP_KEEP=1`) up.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
