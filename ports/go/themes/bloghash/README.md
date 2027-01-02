# BlogHash

Drop-in port for BlogHash 1.0.32 by Peregrine Themes, GNU General Public License v2 or later.

This is a HyScribe classic theme package (ADR 0023), written in Go and built with TinyGo, that ports the WordPress theme BlogHash. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: BlogHash 1.0.32, https://wordpress.org/themes/bloghash/
- Pinned archive: https://downloads.wordpress.org/theme/bloghash.1.0.32.zip (SHA-256 bab72dd5972df77e3db8062e50a92f9d84e5fd92fd20708db85c3512f655e355)
- Original author: Peregrine Themes (style.css header "Author: Peregrine themes"). Its breadcrumbs are based on Breadcrumb Trail, (C) 2008-2017 Justin Tadlock, GPL-2.0-or-later.
- Original licence: GPL-2.0-or-later. The headers of style.css and readme.txt say "License: GPLv2 or later"; the body text of style.css says "released under the GNU General Public License version 2.0" (see Owner's decisions).
- This port is AGPL-3.0-or-later. A package carries the original's style.css, readme.txt, screenshot, its front end stylesheets and scripts, Swiper and Font Awesome's stylesheet without its fonts, unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

This port is independent. It is not made, endorsed, sponsored or supported by Peregrine Themes, and their names and marks belong to them. Compatibility identifiers (the theme folder `bloghash`, the option `theme_mods_bloghash` and its setting names, the `bloghash_*` hooks, the menu location, the sidebars, the style and script handles and the CSS classes) keep the original's names so that sites, child themes and plugins keep working. The files are served at the original's URLs, under `/wp-content/themes/bloghash/`.

## What is ported

BlogHash 1.0.32's front end as PHP prints it without Hester Core, as a theme component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `bh` and checked against PHP BlogHash 1.0.32 on WordPress 7.2.

- The 58 template files but WooCommerce's, byte for byte as PHP prints them: `index.php`, `archive.php`, `search.php`, `singular.php`, `page.php`, `404.php`, `header.php`, `footer.php`, `sidebar.php`, `comments.php`, `searchform.php`, the page template `page-templates/template-bloghash-fullwidth.php` and the template parts of `template-parts/` (content, entry and post format parts, header, logo, navigation, top bar, page titles, hero slider, ticker, featured links, "you may have missed", related posts, footer, copyright, preloader, cursor dot and back to top).
- Theme setup on `after_setup_theme`: the supports, the menu location, the sidebars on `widgets_init`, the image sizes, the editor style and `$content_width`, as BlogHash adds them.
- The Customizer settings with their defaults (`Bloghash_Options::get_defaults()`), read from `theme_mods_bloghash`, and the `theme_mod_*` filters of `inc/compatibility/back-compat.php` that turn the old category and post slugs into IDs.
- The header layouts, top bar, header and copyright widgets (text, navigation, socials, dark mode, search, button and advertisements), the sticky and transparent header, the main navigation with its sub menu indicators and menu descriptions, and the social icons of a menu.
- The hero slider, the ticker, featured links, the ad banner (with its places in archives), "you may have missed", related posts, the about author box and the previous and next posts, each on and off where the settings say.
- Breadcrumbs (BlogHash's Breadcrumb Trail) in each position, with the plain and pretty permalinks.
- The dynamic CSS of the colour, typography, background, border, spacing, button, header and footer settings (`Bloghash_Dynamic_Styles`), minified as BlogHash does, the dark mode, the Google Fonts link of the typography settings as PHP prints it, and the scripts and styles of `wp_enqueue_scripts` with their handles, dependencies, versions and inline data.
- The blog layouts (horizontal, the column count, image position and size, zig zag, masonry, cards), excerpts and their length and more text, the entry meta elements and their icons, the post formats' media, the single post's elements, the comment list and form with BlogHash's markup, and paged pages.
- The body and post classes, the `wp_head` and `wp_footer` callbacks, and the filters BlogHash hooks into core: `body_class`, `comment_form_submit_button`, `excerpt_length`, `excerpt_more`, `get_archives_link`, `nav_menu_item_args`, `the_content_more_link`, `walker_nav_menu_start_el`, `wp_headers` and `wp_list_categories`.
- BlogHash's own actions and filters (`bloghash_header`, `bloghash_content`, `bloghash_allowed_html_tags` and the rest of the manifest) under their names.
- Fuzz targets `FuzzMinify`, `FuzzSprintf`, `FuzzColors`, `FuzzGallery`, `FuzzImageID`, `FuzzDecodeJSON`, `FuzzEscHTML` and `FuzzConversions`.

## Not ported

- Hester Core, which BlogHash recommends: its widgets, blocks and demo library. The port prints what BlogHash prints without it.
- The Customizer's screens, controls and live preview (hyscaler/HyScribe#79), the admin and dashboard pages, the meta boxes (the post meta they write is read), the notices, the plugin install and activation helpers (`inc/utilities/`) and the recommended plugins.
- The WooCommerce templates of `woocommerce/` (`cart/cart.php`, `cart/cross-sells.php`, `cart/header-widget.php` and its six parts, `cart/proceed-to-checkout-button.php`, `checkout/form-checkout.php`, `content-single-product.php`, `single-product/meta.php`, `single-product/rating.php`, `single-product/tabs/tabs.php`) and the rest of the WooCommerce compatibility.
- The compatibility code for Beaver Themer, BuddyPress, Elementor and Elementor Pro, Header Footer Elementor, Jetpack, WPForms and Social Snap, which runs only when those plugins are active.
- The ticker's marquee (vanilla-marquee, which carries no licence): the ticker's items stand still.
- Texts are English only.
- Not packaged: see THIRD-PARTY-NOTICES.

### Outbound calls in the original

Every file of `inc/` was read for calls to other hosts. The front end makes none; the admin's are not ported:

- `inc/customizer/ui/plugin-install-helper/`, `inc/admin/class-bloghash-admin.php` and `inc/utilities/class-bloghash-plugin-utilities.php`: installing and activating the recommended plugins from wordpress.org through `wp.updates` and `plugin-install.php`.
- `inc/customizer/controls/`: the Customizer's own requests, over admin Ajax on the site.

The packaged pages link Google Fonts (`https://fonts.googleapis.com/css`) for the typography settings, and Font Awesome's stylesheet loads its fonts from `pro.fontawesome.com`, in the visitor's browser, as the original does.

## Owner's decisions

- Licence: the original is taken as GPL-2.0-or-later, as the "License: GPLv2 or later" headers of its style.css and readme.txt state, though the body text of style.css says "GNU General Public License version 2.0" (owner, 2026-12-24).
- vanilla-marquee is left out because its files state no licence, so the ticker's items stand still (owner, 2026-12-24).
- Swiper 11 (MIT) and the stylesheet of Font Awesome Free 5.15.4 (code under MIT) are shipped, though BlogHash's readme.txt does not list them, and visitors' browsers load Font Awesome's fonts from `pro.fontawesome.com`, as with the original (owner, 2026-12-24).
- The `[users] profiles = true` grant is approved, for the about author box (owner, 2026-12-24).

## Goldens

`reference/golden.sh base default|ttd` records PHP's pages with the theme active into `tests/golden/pages-base.tsv.bz2`, with what the theme asked of WordPress on each page (`reference/facts.php`, the calls of `reference/calls/base.list` and of `reference/calls/keys.tsv.gz`): 205 pages over the default install and Theme Test Data fixtures (84 and 121) in the 48 states of `reference/variants/base.php` (settings, menus, widgets, permalinks, post meta, post type and taxonomy arguments, filters and a logged in administrator), every template among them. `reference/compact.py` keeps them small: what repeats from page to page (the long keys and values of the facts and the long lines of the pages) is stored once in `pages-base.values.tsv.bz2`, and the Theme Test Data pages as SHA-256 hashes. `keys.tsv.gz` lists each page's calls by number and each call once; `go test` writes the calls it finds not recorded to the file `BH_MISSING` names, and `python3 -I reference/compact.py keys reference/calls/keys.tsv.gz <file>` adds them before the pages are recorded again. `reference/helpers-golden.php` records 395 rows of BlogHash's helpers and the PHP functions the port has its own copy of; `reference/esc-golden.php` 30 escaping rows; `reference/php-golden.php` 1517 rows of PHP's conversions and of its loose, strict and `<=>` comparisons. `reference/entities.php` writes `bh/entities.go` and `reference/data.php` `bh/data_gen.go`. `go test ./bh/` renders every page against a fake host answering from those facts and matches PHP's page, its inline CSS, body classes, assets and own head and footer output, and checks the setup and the core filters BlogHash hooks against PHP's.

Two states are not recorded, as PHP BlogHash does not finish their pages: a paged day archive with breadcrumbs (BlogHash calls `get_day_link()` with the year alone, which PHP 8 stops on with an ArgumentCountError), and a post type whose rewrite slug leads its breadcrumbs back to a page of the same type, which recurses until PHP runs out of memory.

## Hosts

Tested end to end on HyScribe 0.2.8 with `reference/e2e.sh` (the package unpacked into `hyscribe/themes/bloghash/` and approved by hand, as 0.2.8 installs no theme package, where HyScribe 0.2.9 and later install it with `hyscribe theme install`; each state that mods and options make stored in the fixture database), over the default install and Theme Test Data fixtures in primary mode. All 58 default and 93 Theme Test Data pages compared render (the states made by filters, post meta or post type and taxonomy arguments are left out; the author archives answer 404 by design, `AUTHOR_ARCHIVES`), and 4 and 1 of them match PHP's theme parts (body classes, the dynamic CSS and the page from the header to the footer) exactly. The others differ only where 0.2.8 does not serve a tag, a filter or a query key, so the port prints WordPress's markup without it, or nothing:

- Tags of a given post, which the hero, ticker, "you may have missed", related posts and the sidebar's loops ask for, and others: `get_the_category()`, `get_post_format()`, `get_the_time()`, `get_the_date()`, `get_the_modified_date()` and `get_the_modified_time()`, `has_post_thumbnail()`, `has_excerpt()`, `get_the_title()`, `get_post_class()`, `get_the_post_thumbnail()`, `is_single( $id )`, `post_password_required()`, `get_avatar()`, `wp_trim_words()` and `is_multisite()`: no category links, dates, avatars or post classes in the cards, and no excerpts, which the port builds from the post's content with `wp_trim_words()`.
- `wp_page_menu()`, the main menu's fallback when no menu is assigned; `get_header_image()` and the `custom-background` body class; `get_query_var()`, `single_post_title()`, `get_post_type_object()` and the archive titles and descriptions, which the page header and breadcrumbs print; `wp_list_comments()`, `comment_form()`, `the_comments_pagination()` and `number_format_i18n()`, so a post's comments print empty; `wp_link_pages()`.
- `found_posts` of the main query, which the search results' count prints.
- The static front page states (`front-crumbs`, `front-paged`): in this end to end run, 0.2.8 answered `/` with the latest posts and the posts page as a plain page. A separate check did not reproduce it: with the three options autoloaded, 0.2.8 serves the static front page and the posts list, and a change made by SQL shows within `OBJECT_CACHE_TTL` or after `hyscribe cache flush`. Only options stored with autoload off are not read, which `wp_options` rows written by WordPress's Reading settings never are.
- The author archive links where the site does not show author archives (`AUTHOR_ARCHIVES`).

Where 0.2.8 serves a tag only as a read of the site (`get_permalink()`, `get_post_field()`, `get_term_link()`, `get_author_posts_url()`, `get_the_author_meta()`, `get_the_terms()` and `get_term()` of a given post, term or user), the port asks it there. Where it does not serve `wp_kses_allowed_html( 'post' )`, the port uses WordPress 7.2's list, which `reference/data.php` records. `do_shortcode()` and `strip_shortcodes()` of text with no bracket answer the text, as in WordPress, without asking the host.

## Building and testing

From this folder: `go test -cover ./bh/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]` (`BLOGHASH_ZIP=<file>` reads the pinned archive from a file). End to end: `HYSCRIBE_BIN=<hyscribe> [BH_PAGES=<folder>] reference/e2e.sh <package.hyx> default|ttd` with the fixture database and the PHP oracle of `golden.sh` up (`BH_KEEP=1` keeps its variants there).

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
