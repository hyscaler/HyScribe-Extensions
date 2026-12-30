# Hestia

Drop-in port for Hestia 3.3.11 by Themeisle, GNU General Public License v2 or later.

This is a HyScribe classic theme package (ADR 0023), written in Go and built with TinyGo, that ports the WordPress theme Hestia. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Hestia 3.3.11, https://wordpress.org/themes/hestia/
- Pinned archive: https://downloads.wordpress.org/theme/hestia.3.3.11.zip (SHA-256 b9724741e43e69b680c353efcf99b0c2dd12c2b8274d0965718d801c59fbddde)
- Original author: Themeisle (style.css header "Author: Themeisle"; readme.txt "Hestia WordPress theme, Copyright 2018 Themeisle"). Hestia is based on Underscores, (C) 2012-2015 Automattic, Inc., GPL-2.0-or-later.
- Original licence: GPL-2.0-or-later. style.css says "License: GNU General Public License v2 or later", readme.txt "License: GPLv2 or later".
- This port is AGPL-3.0-or-later. A package carries the original's style.css, readme.txt, screenshot, its front end stylesheets and scripts, Bootstrap 3.3.7, Font Awesome's stylesheets without its fonts and the default images of the front page, unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

This port is independent. It is not made, endorsed, sponsored or supported by Themeisle, and their names and marks belong to them. Compatibility identifiers (the theme folder `hestia`, the option `theme_mods_hestia` and its setting names, the `hestia_*` hooks, the menu locations, the sidebars, the image sizes, the style and script handles and the CSS classes) keep the original's names so that sites, child themes and plugins keep working. The files are served at the original's URLs, under `/wp-content/themes/hestia/`.

## What is ported

Hestia 3.3.11's front end as a theme component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `hes` and checked against PHP Hestia 3.3.11 on WordPress 7.2.

- The 25 template files, byte for byte as PHP prints them: `index.php`, `front-page.php`, `archive.php`, `search.php`, `single.php`, `page.php`, `attachment.php`, `404.php`, `header.php`, `footer.php`, `sidebar.php`, `comments.php`, the four page templates of `page-templates/` and the template parts of `template-parts/` (the blog layouts, the single post and page content, the page builder content and the empty result).
- Theme setup on `after_setup_theme`: the supports, the menu locations, the sidebars on `widgets_init`, the image sizes, the editor style, the custom header and background, and `$content_width`, each as Hestia adds them.
- The front page and its sections with their defaults: the big title (image, parallax and the right aligned layout with its widgets), about, the shop section's frame, blog, contact (with its `iframe` allowance) and subscribe, each on and off, on the posts page and on a static front page, with the section order filters.
- The header: the navbar with its alignments, transparency and stickiness, the top bar with its widgets and menu, the full screen menu, the header's widget area, the logo and transparent logo, the header image and gradient, and the classic, default and no content header layouts.
- The navwalker: core's menu markup rewritten as Hestia's Bootstrap walker prints it (dropdowns, carets, dividers, icons, headers and the mega menu's columns and descriptions), with the menu fallback.
- The footer: one to four widget columns, the footer menu and copyright, and the bottom footer's layouts.
- The dynamic CSS of the colour, typography, font size, button, header gradient, container and social menu settings (`hestia_style`), minified as `hestia_minimize_css()` does; the Google Fonts links of the typography settings and of Roboto, from the original's URL; the scripts and styles of `wp_enqueue_scripts` with their handles, dependencies, versions and inline data; the Font Awesome loading triggers.
- The blog: the layouts of the index and archives (default, alternative, alternative 2 in a grid), featured posts, excerpts and their lengths, read more links, sidebars and their layouts, the single post's sharing icons, tags, related posts, author box and navigation, the comment list and form with Hestia's markup, and paged pages.
- The body and post classes, the `wp_head` and `wp_footer` callbacks, the scroll to top button, and the filters Hestia hooks into core: `comment_form_default_fields`, `comment_form_fields`, `excerpt_length`, `excerpt_more`, `frontpage_template`, `get_the_archive_title`, `header_video_settings`, `theme_mod_background_color` and `wp_nav_menu_args`.
- Hestia's own actions and filters (`hestia_do_header`, `hestia_sections`, `hestia_before_index_posts_loop` and the rest of the manifest) under their names.
- Fuzz targets `FuzzDecodeJSON`, `FuzzEscHTML`, `FuzzConversions`, `FuzzMinimizeCSS`, `FuzzSprintf`, `FuzzHTMLEntityDecode` and `FuzzWalkerMarkup`.

## Not ported

- The Customizer's screens, controls and live preview (hyscaler/HyScribe#79), the setup wizard, the content import, the welcome, about and dashboard pages, the admin notices and the abilities registered for the admin.
- The Themeisle SDK and the rest of `vendor/`, the upsells, licence messages, pro hooks and recommended plugin installs, infinite scroll and the authors section.
- The compatibility code of child themes (Orfeo, Fagri, Jinsy) and the `hestia_text` filters.
- WooCommerce, Elementor, Beaver Builder, Gutenberg editor styles, the Jetpack portfolio and the other compatibility code, but for the social menu CSS; `offline.php` and `500.php`.
- The local copy of Google's fonts (the WPTT Webfont Loader): the port always links Google's URL, as Hestia does when that setting is off.
- Texts are English only.
- Not packaged: the Font Awesome font files (SIL OFL 1.1, left out by the owner's decision), the other images of `assets/img`, the patterns, and the admin, Customizer, setup wizard and WooCommerce files. See THIRD-PARTY-NOTICES.

### Icons that print empty

Without Font Awesome's fonts, its stylesheets find no font file, so these icons take their space and print nothing: the camera of an attachment's image details, the map marker and mobile phone of the contact section's default text, the social network icons of a social menu (drawn by the social menu CSS in the Font Awesome font), and any `fa-*` icon a site puts in a section's text or in a menu item's classes. The dropdown carets and the scroll to top arrow are inline SVG and show.

### Outbound calls in the original

Every file of `inc/` was read for calls to other hosts. The port makes none of them:

- `inc/setup-wizard/class-hestia-setup-wizard.php`: `plugins_api()` of the recommended plugins, and `wp_remote_post()` of the wizard's subscription form to `https://api.themeisle.com/tracking/subscribe`.
- `inc/admin/dashboard/class-hestia-dashboard-render.php`: `plugins_api()` of the plugins the dashboard recommends.
- `inc/infinite-scroll/script.js`: the next page of posts over admin Ajax, on the site itself.
- `vendor/wptt/webfont-loader/wptt-webfont-loader.php` (through `inc/core/class-hestia-public.php` and `inc/views/inline/class-hestia-public-typography.php`): Google's CSS and each font file, to keep the fonts locally.
- `vendor/codeinwp/themeisle-sdk/`: the SDK's logger, uninstall feedback, translations, rollback, recommendations, support hub and dashboard widget modules, which call Themeisle's services.

The packaged pages link Google Fonts (`https://fonts.googleapis.com/css`) for Roboto and the typography settings, in the visitor's browser, as the original does.

## Goldens

`reference/golden.sh base|random default|ttd` records PHP's pages with the theme active into `tests/golden/pages-*.tsv.gz` (repeated values stored once by `reference/compact.py` in `pages-*.values.tsv.gz`; Theme Test Data pages as SHA-256 hashes), with what the theme asked of WordPress on each page (`reference/facts.php`, the calls of `reference/calls/base.list` and of `reference/calls/keys.tsv.gz`, which `go test` extends with what it finds missing): 311 pages over the default install and Theme Test Data fixtures (215 in the 66 states of `reference/variants/base.php`, 96 in 22 random states of `reference/variants/random.php`), every template and page template among them. `reference/helpers-golden.php` records 334 rows of Hestia's helpers and the PHP functions the port has its own copy of; `reference/esc-golden.php` 30 escaping rows; `reference/php-golden.php` 376 rows of the PHP conversions. `reference/entities.php` writes `hes/entities.go`. `go test ./hes/` renders every page against a fake host answering from those facts and matches PHP's page, its inline CSS, body classes, assets and own head and footer output, and checks the setup and the core filters Hestia hooks against PHP's.

## Hosts

Tested end to end on HyScribe 0.2.8 with `reference/e2e.sh` (the package unpacked into `hyscribe/themes/hestia/` and approved by hand, as 0.2.8 installs no theme package, where HyScribe 0.2.9 and later install it with `hyscribe theme install`; each state that mods and options make stored in the fixture database), over the default install and Theme Test Data fixtures in primary mode. All 156 default and 132 Theme Test Data pages compared render (the states made by filters or post meta are left out; `/?author=1` and `/?author=2` answer 404 by design, `AUTHOR_ARCHIVES`), and 30 and 19 of them match PHP's theme parts (body classes, the `hestia_style` CSS and the page from the header to the footer) exactly. The others differ only where 0.2.8 does not serve a tag, a filter or a query key, so the port prints WordPress's markup without it, or nothing:

- `frontpage_template` is never applied, so the blog home shows the front page sections where Hestia falls back to `index.php`.
- Tags of a given post and others: `get_page_template_slug()`, `get_the_category()`, `get_the_content()`, `get_post_class()`, `has_post_thumbnail()`, `get_the_excerpt()`, `get_the_post_thumbnail_url()`, `pings_open()`, `get_the_permalink()`, `wp_get_object_terms()`, `wp_login_url()`, `number_format_i18n()`, `is_user_logged_in()`, `get_the_time()`, `get_the_modified_time()`, `is_sticky()`, `has_excerpt()`, `get_the_title()` and the author's `ID`: no post classes or category labels, empty cards in the secondary loops, no updated dates and no comment count.
- `post__not_in` in a query: no related posts.
- The custom header and background (`get_header_image()`, `get_background_image()`, the `custom-background` body class), `get_the_archive_title`, `get_the_archive_description()`, `wp_link_pages()` with arguments, `comment_form()` with Hestia's fields, `paginate_comments_links()`, `do_shortcode()` and `post_password_required()`, and core's own block, gallery and comment markup.
- The content of a post with a password, which a visitor's `the_content` read refuses: the port prints none.

## Building and testing

From this folder: `go test -cover ./hes/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]` (`HESTIA_ZIP=<file>` reads the pinned archive from a file). End to end: `HYSCRIBE_BIN=<hyscribe> [HES_PAGES=<folder>] reference/e2e.sh <package.hyx> default|ttd` with the fixture database and the PHP oracle of `golden.sh` up (`HES_KEEP=1` keeps its variants there).

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
