# Hello Biz

Drop-in port for Hello Biz 1.2.2 by the Elementor Team, GNU General Public License v3 or later.

This is a HyScribe classic theme package (ADR 0023), written in Go and built with TinyGo, that ports the WordPress theme Hello Biz. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Hello Biz 1.2.2, https://wordpress.org/themes/hello-biz/
- Pinned archive: https://downloads.wordpress.org/theme/hello-biz.1.2.2.zip (SHA-256 647e15baeb6ed1f85222824f71279201c478e25002328db593011435e066ff9b)
- Original author: the Elementor Team (style.css header, "Copyright: Elementor Team").
- Original licence: GPL-3.0-or-later. style.css and readme.txt say "License: GNU General Public License v3 or later".
- This port is AGPL-3.0-or-later. A package carries the original's style.css, theme.json, readme.txt and its two front end stylesheets unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

This port is independent. It is not made, endorsed, sponsored or supported by Elementor Ltd., and their names and marks belong to them. Compatibility identifiers (the theme folder `hello-biz`, the option `ehp_theme_settings`, the `hello-plus-theme/*` hooks, the menu locations `menu-1` and `menu-2`, the style handles and the CSS classes) keep the original's names so that sites, child themes and plugins keep working. The files are served at the original's URLs, under `/wp-content/themes/hello-biz/`.

## What is ported

Hello Biz 1.2.2's front end as a theme component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `biz` and checked against PHP Hello Biz 1.2.2 on WordPress 7.2.

- The twelve template files: `index.php`, `header.php`, `footer.php`, `sidebar.php`, `comments.php`, `searchform.php` and the template parts `404`, `archive`, `footer`, `header`, `search` and `single`, byte for byte as PHP prints them.
- Theme setup on `after_setup_theme`: `$content_width` (800, filter `hello-plus-theme/content_width`), the menu locations Header and Footer, the theme supports (post thumbnails, feed links, title tag, HTML5, custom logo, editor style, wide alignment, editor styles) and WooCommerce's, each behind its `hello-plus-theme/*` filter, and the version option `hello_biz_theme_version` written in the admin as PHP writes it.
- The settings of `ehp_theme_settings` (skip link, header and footer, page title, theme stylesheet, description meta tag) read through the same default, settings and per setting filters.
- The stylesheets `hello-biz` (`assets/css/theme.css`) and `hello-biz-header-footer` (`assets/css/header-footer.css`) on `wp_enqueue_scripts`, the description meta tag on `wp_head`, the body class `ehbiz-default`, and the `hello-plus-theme/display-default-header` and `-footer` filters.
- `hello-plus-theme/after_switch_theme` fired from `after_switch_theme`, and `hello-plus-theme/redirect_on_first_activation` from `admin_init`.
- Fuzz targets `FuzzJSON`, `FuzzEscHTML` and `FuzzVersionCompare`.

## Not ported

- The admin: the Hello Biz home screen (a React application), its settings screen and its REST route `elementor-hello-biz/v1/theme-settings`, the top bar, the conversion banner, the Customizer section, the Elementor finder entries and the toolbar node.
- Elementor and Elementor Pro modules, the Hello Plus onboarding and the notifications package's fetch from Elementor's servers. The port makes no outbound call.
- The starter content and its images, the screenshot, the admin images and Font Awesome (used only in the screenshot), and the theme's JavaScript, which serves the admin only.
- The right to left, editor and Customizer stylesheets (`*-rtl.css`, `editor*.css`, `customizer.css`) are not packaged.
- `add_post_type_support( 'page', 'excerpt' )`: the SDK has no call for it.
- Texts are English only.

## Goldens

`reference/golden.sh default|ttd` records PHP's pages with the theme active into `tests/golden/pages-*.tsv.gz`, with what the theme asked of WordPress on each page (`reference/oracle.php`): 99 pages over the default install and Theme Test Data fixtures, in 11 states of settings and filters (`reference/variants.php`) and with the Theme Test Data menus in both locations and a custom logo. `reference/version-golden.php` and `reference/esc-golden.php` record `version_compare()` (3,364 pairs) and `esc_html()` and `esc_attr()` (30 strings). `go test ./biz/` renders every page against a fake host answering from those facts and matches PHP's page, and checks the hooks' output, the stylesheets, the content width, the supports and the menus against PHP's.

## Hosts

Tested end to end on HyScribe 0.2.8 (unpacked into `hyscribe/themes/hello-biz/` and approved by hand, as 0.2.8 installs no theme package, where HyScribe 0.2.9 and later install it with `hyscribe theme install`), over the default install and Theme Test Data fixtures in primary mode: the theme's markup matched PHP's on every page that rendered. On 0.2.8 a search of more than one page, a password protected post and the archive of a term with a description answer the critical error page (`found_posts`, `comments_template()` and `the_archive_description()` are not served there), and core's block styles, pingbacks, `large` image sizes and excerpts with embeds differ from PHP's; these are the host's. In shadow mode the theme cannot read its settings, so no page renders.

## Building and testing

From this folder: `go test -cover ./biz/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
