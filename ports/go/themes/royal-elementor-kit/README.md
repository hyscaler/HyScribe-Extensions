# Royal Elementor Kit

Drop-in port for Royal Elementor Kit 1.0.152 by WP Royal, GNU General Public License v3 or later.

This is a HyScribe classic theme package (ADR 0023), written in Go and built with TinyGo, that ports the WordPress theme Royal Elementor Kit. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Royal Elementor Kit 1.0.152, https://wordpress.org/themes/royal-elementor-kit/
- Pinned archive: https://downloads.wordpress.org/theme/royal-elementor-kit.1.0.152.zip (SHA-256 efa09863db7df1eab4a6c65d9e0bd1125596c01ae90f7d762e3a4b99334d5d9b)
- Original author: WP Royal (style.css header "Author: WP Royal"; readme.txt "Royal Elementor Kit, Copyright 2026 wp-royal-themes.com").
- Original licence: GPL-3.0-or-later. style.css says "License: GNU General Public License v3 or later."; readme.txt says "License: GPLv3 or later" and carries the GPL version 3 or later notice. No PHP, CSS or JavaScript file of the archive carries a notice of its own. style.css credits its base styles to Normalize.css v8.0.0, HTML5 Boilerplate v6.1.0 and Bootstrap Reboot v4.1.0 under the MIT License.
- This port is AGPL-3.0-or-later. A package carries the original's style.css and readme.txt unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES), which credits the three MIT projects and gives the MIT permission notice.

## Independence

This port is independent. It is not made, endorsed, sponsored or supported by WP Royal, and their names and marks belong to them. Compatibility identifiers (the theme folder `royal-elementor-kit`, the menu location `main`, the option `rek_activation_time`, the style handle `royal-elementor-kit-style` and the CSS classes) keep the original's names so that sites, child themes and plugins keep working. The files are served at the original's URLs, under `/wp-content/themes/royal-elementor-kit/`.

## What is ported

Royal Elementor Kit 1.0.152's front end as a theme component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `rek` and checked against PHP Royal Elementor Kit 1.0.152 on WordPress 7.2.

- The eight template files: `index.php` (also the home, archives, search and the empty results with the search form), `single.php`, `page.php`, `404.php`, `header.php`, `footer.php`, `comments.php` and `sidebar.php`, byte for byte as PHP prints them, with the files' CRLF line endings.
- Theme setup on `after_setup_theme`: the supports `automatic-feed-links`, `title-tag`, `post-thumbnails`, `custom-logo` (100 by 350, flexible), `custom-header`, `custom-background` (no default colour), `html5` (comment form, comment list, gallery, caption), `responsive-embeds`, `align-wide` and the four WooCommerce supports, `$content_width` 960 and the menu location `main` ("Main Menu").
- The stylesheet `royal-elementor-kit-style` (`style.css`, version 1.0) and `comment-reply` on a singular page with comments open and threading on, on `wp_enqueue_scripts`.
- `rek_activation_time()` on `after_setup_theme` and `after_switch_theme`: when the option is missing, it is added with the request's `time()` and the default autoload, as PHP adds it. The end to end test found the row HyScribe writes the same as PHP's (the Unix time as text, autoload `auto`).
- The front end reads no theme mod of its own: the custom logo, header image, background and the `main` menu are core's, printed by the host's `the_custom_logo()`, `wp_head()`, `body_class()` and `wp_nav_menu()`.
- Where a host does not serve `wp_link_pages()` with the theme's arguments, the page asks without them and prints nothing for a post of one page, as PHP does; a paginated post still stops. Where it does not serve `wp_get_theme()`, the footer's credit reads the `stylesheet` option and prints the parent theme's name and author.
- Fuzz targets `FuzzEscHTML`, `FuzzJSON` and `FuzzSprintf`.

## Not ported

- The admin, all in `inc/admin/`: the welcome notice (`class-welcome-notice.php`, with its script `welcome-notice.js` and stylesheet), the rating notice (`class-rating-notice.php`, with its inline script and styles on `admin_head`), the Royal Elementor menu page `rek-options` and its scripts (`rek-admin-menu.php`), and the Customizer section `rek_general_section` with its hidden setting `rek_templates_buttons` and stylesheet (`customizer.php`; HyScribe has no Customizer actions yet, hyscaler/HyScribe#79). The options they write (`rek_rating_dismiss_notice`, `rek_rating_already_rated`, `rek_maybe_later_time`, the transient `royal-elementor-kit_activation_notice` and its reset on `switch_theme` and `after_switch_theme`) are left out with them.
- The plugin install prompts and remote calls, all in the welcome notice: the Ajax actions `rek_install_activate_elementor`, `rek_install_activate_royal_addons` and `rek_install_activate_backup` (also registered for visitors as `wp_ajax_nopriv_*`), which call `plugins_api()` on api.wordpress.org and install, update or activate Elementor, Royal Elementor Addons and Royal Backup Reset through `Plugin_Upgrader`, `rek_cancel_elementor_redirect` and `rek_dismissed_handler`; and the links to royal-elementor-addons.com, demosites.royal-elementor-addons.com and the wordpress.org reviews page in the notices and the Customizer. The port makes no outbound call. The footer's credit link to royal-elementor-addons.com is the theme's front end markup and is kept.
- The screenshot, the screenshots in `archive/` and the admin images are not packaged.
- A child theme's footer: the host gives the active theme's name but not its Author header, so a child theme of this one stops at the footer.
- With a child theme, `get_stylesheet_uri()` names the child's `style.css`; the port enqueues its own.
- Texts are English only.

## Goldens

`reference/golden.sh default|ttd` records PHP's pages with the theme active into `tests/golden/pages-*.tsv.gz`, with what the theme asked of WordPress on each page (`reference/oracle.php`): 117 pages over the default install and Theme Test Data fixtures (57 and 60), in 15 states of options and theme mods (`reference/variants.php`): the site name and tagline with markup, empty, the `main` menu assigned (the Theme Test Data menus, and an empty one), a custom logo with and without a menu and name, a header image, a background image and colour, a colour alone, all of them, threading off, paged comments and another date format. `reference/esc-golden.php` records `esc_html()` and `esc_attr()` (29 strings) and `reference/entities.php` writes `rek/entities.go`. `go test ./rek/` renders every page against a fake host answering from those facts and matches PHP's page, and checks the stylesheet and its URL, `comment-reply`, the content width, the supports with their arguments and the menu location against PHP's.

## Hosts

Tested end to end on HyScribe 0.2.8 (unpacked into `hyscribe/themes/royal-elementor-kit/` and approved by hand, as 0.2.8 installs no theme package, where HyScribe 0.2.9 and later install it with `hyscribe theme install`), beside PHP over the same default install and Theme Test Data databases, in 8 stored states on each (160 pages). On the 48 pages that rendered (the 404 page, the empty search, and pages without comments, with and without a logo, a menu, a header image and a background) the theme's markup matched PHP's line for line; what differs is the host's: core's block styles, the custom background's style and body class, the EditURI link and generator tag, and the uploads and theme URLs, which follow the `siteurl` option where the PHP oracle sets `WP_SITEURL`. On 0.2.8 the post listings and posts stop at `the_time()`, and pages with comments at `post_password_required()`; `comments_popup_link()`, `comments_number()`, `get_comment_pages_count()`, the comment page links, `the_author_posts_link()` and `comment_form()` with the theme's fields are not served there either. These are the host's.

## Building and testing

From this folder: `go test -cover ./rek/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]`.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
