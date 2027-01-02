# Ascent

Drop-in port for Ascent 3.9.0 by Pitabas Behera, GNU General Public License v2 or later.

This is a HyScribe classic theme package (ADR 0023), written in Go and built with TinyGo, that ports the WordPress theme Ascent. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Ascent 3.9.0, https://wordpress.org/themes/ascent/
- Pinned archive: https://downloads.wordpress.org/theme/ascent.3.9.0.zip (SHA-256 25181351c1fcbe6683fda47b23c3abfb48cb521f5fd8f46a7d10e57e72b546ca)
- Original author: Pitabas Behera (style.css header, "Copyright 2015-2026 Pitabas Behera"), based on _tk and Underscores (Automattic, Inc.), GPL-2.0-or-later.
- Original licence: GPL-2.0-or-later. style.css says "License: GNU General Public License v2 or later", and readme.txt gives the images as GPLv2 or later.
- This port is AGPL-3.0-or-later. A package carries the original's style.css, readme.txt, screenshot and images, and the stylesheets, colour schemes, scripts and fonts its pages load, unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

This port is independent. It is not made, endorsed, sponsored or supported by the original's author, and the original's names belong to their owners. Compatibility identifiers (the theme folder `ascent`, the option `theme_mods_ascent` and its `ascent_theme_options` setting names, the `ascent_*` hooks, the `main-menu` location, the `sidebar-1` and `sidebar-footer` areas, the image sizes, the style and script handles, `ascentSettings` and the CSS classes) keep the original's names so that sites, child themes and plugins keep working. The files are served at the original's URLs, under `/wp-content/themes/ascent/`.

## What is ported

Ascent 3.9.0's front end as a theme component (SDK 0.9, `hyscribe:sdk@0.9.0`, so it needs HyScribe 0.2.9 or later), its logic in the package `asc` and checked against PHP Ascent 3.9.0 on WordPress 7.2.

- The templates and parts, byte for byte as PHP prints them: `header.php`, `footer.php`, `index.php`, `archive.php`, `search.php`, `single.php`, `page.php`, the Full Width and Left Sidebar page templates, `image.php`, `404.php`, `no-results.php`, `sidebar.php` and `sidebar-footer.php` with their default widgets, `comments.php`, `searchform.php`, `header-banner.php`, `header-searchform.php` and the parts of `template-parts/` (entries, single posts, pages, the header's contact details, logo, menu and social links).
- Theme setup on `after_setup_theme`: the content width, the supports (the `ascent_hooks` areas and their `current_theme_supports-ascent_hooks` filter, feeds, thumbnails, title tag, HTML5, block styles, wide alignment, embeds, editor styles, the custom logo, post formats, the custom background through `ascent_custom_background_args` and the custom header with its default banner), the editor style, the `main-menu` location, the image sizes, the two widget areas on `widgets_init`, and the legacy image size names on `wp_get_attachment_metadata`.
- Ascent's settings with their defaults, read from `theme_mods_ascent` (`ascent_theme_options`) as `ascent_get_options()` reads them.
- The home page slider (up to five slides, images or YouTube and Vimeo videos, with its overlay, pagination and navigation settings), the static header banner, the contact details, the social links (with WhatsApp), the logo and the custom logo, the menu with its page menu fallback (`wp_page_menu_args`), the header search, the copyright and scroll to top.
- The colour schemes as their stylesheets, the custom theme colour's dynamic CSS (`ascent-dynamic-css`), the custom colours of text, links and footer, the Google font of the body font setting (Open Sans by default) and its font style.
- The stylesheets and scripts in PHP's order with their handles, dependencies, versions and `ascentSettings`, the sticky header and Swipebox options, the body classes (`group-blog`), the image navigation links (`attachment_link`) and Ascent's own actions and filters under their names.
- Fuzz targets `FuzzDecodeJSON`, `FuzzEscHTML`, `FuzzConversions`, `FuzzIntKey`, `FuzzSprintf`, `FuzzVideoURLs`, `FuzzStripTags`, `FuzzSanitizeFileName`, `FuzzAdjustBrightness` and `FuzzSetURLScheme`.

### Deviations

- `wp_list_comments()` is called with Ascent's arguments but without its `ascent_comment` callback, which the host cannot call; the host prints core's comment markup.
- The Google font and the colour scheme are printed as their own `<link>` tags on `wp_head` (at 7 and 8), where PHP prints them among the queued styles: the host takes no stylesheet of another site and none without a version.
- `ascent_categorized_blog()` counts the categories on each page without its `ascent_category_count` transient, which PHP writes.
- Whether there are more pages is read from the next and previous posts links, as the port cannot read `max_num_pages`.
- `sanitize_file_name()` of a colour scheme's name covers ASCII names, as the customizer's choices are.

## Not ported

- The Customizer's screens, controls, sanitizers and live preview (hyscaler/HyScribe#79), and the theme's info page, review notice and pro upsell in the admin.
- `ascent_import_old_theme_options_to_customizer()`, which copies Ascent 1's `ascent` option into the theme mods on `after_setup_theme`: it writes, and a site still on Ascent 1's options keeps them where they are.
- The Jetpack compatibility (`includes/compatibility/class-ascent-jetpack.php`), which prints nothing without Jetpack.
- Texts are English only.
- Not packaged: Font Awesome's font files (so its icons show nothing), the customizer's script, `owl.theme.green.min.css` (never loaded), the unminified copies and the PHP. See THIRD-PARTY-NOTICES.

### Outbound calls in the original

Every PHP file was read for calls to other hosts; there are none (`wp_remote_*` is never called). The admin info page links to the author's site and to wordpress.org, and is not ported. Fonts load from Google: the body font is linked as `https://fonts.googleapis.com/css?family=...`, Open Sans by default, as Ascent links it, and `assets/css/editor-style.css` imports Google fonts for the editor. The links go to the visitor's browser; the server makes no call.

## Goldens

`reference/golden.sh base default|ttd` records PHP's pages with the theme active into `tests/golden/pages-base.tsv.gz`, with what the theme asked of WordPress on each page (`reference/facts.php`, the calls of `reference/calls/base.list`): 106 pages, 43 over the default install (kept compressed) and 63 over the Theme Test Data (kept as their SHA-256), in 35 states of `reference/variants/base.php` (the slider with images and videos, each colour scheme, the custom colours, social links, logos, banners, fonts, the options, a menu, widgets in both areas, page templates, attachment pages, comment pages); 1.4 MB in all. `reference/helpers-golden.php` records PHP's answers of the colour, video, file name, URL scheme, strip_tags and JSON helpers and of the callbacks only the host runs into `tests/golden/helpers.json`, `reference/esc-golden.php` 30 escaping rows and `reference/php-golden.php` 376 rows of PHP's conversions; `reference/entities.php` writes `asc/entities.go`. `go test ./asc/` renders every page against a fake host answering from those facts and matches PHP's page (with `ASC_PAGES=<folder>`, the folder `golden.sh` filled with the Theme Test Data pages, it shows where a hashed page differs), its dynamic CSS, body classes and own head output, and checks the setup, the assets, the helpers, the callbacks and the manifest's hooks against PHP's. Coverage of `asc`: 96.4% of statements.

## Hosts

Tested end to end on HyScribe 0.2.8 with `reference/e2e.sh` (the package unpacked into `hyscribe/themes/ascent/` and approved by hand, as 0.2.8 installs no theme package, where HyScribe 0.2.9 and later install it with `hyscribe theme install`; each state's mods and options stored in the fixture database), over the default install and Theme Test Data fixtures in primary mode: 41 default and 58 Theme Test Data pages compared, and 7 more left out, whose states need filters or post meta.
- The dynamic CSS and the custom style block matched PHP's on every page but `/?author=2` of the Theme Test Data, which answers 404 by design (`AUTHOR_ARCHIVES`), as `/?author=1` does.
- The body classes matched on 40 of 41 default pages; on the Theme Test Data `group-blog` is missing on every page, as `is_multi_author()` is not served.
- The theme's parts (from the skip link to the footer) differed on every page where 0.2.8 does not serve a tag or a filter, so the port prints WordPress's form without it or nothing: the page menu fallback (`wp_page_menu()`), the sidebar's default Pages, Archives and Meta widgets (`wp_list_pages()`, `wp_get_archives()`, `wp_register()`, `wp_loginout()`), the entry date (`get_the_time()`), the comments link and the author link (`comments_popup_link()`, `the_author_posts_link()`), the categorized check (`get_categories()`), post and comment navigation (`get_adjacent_post()`, `get_comment_pages_count()`), `wp_list_comments()` without the theme's callback and with pingbacks, `comment_form()` with arguments, `wp_link_pages()` with arguments, the attachment page's parent link, title, image links and trackback URL, the term description, the filters 0.2.8 never applies (`attachment_link`, so no `#main` on image links, `wp_page_menu_args`, `wp_get_attachment_metadata` and `current_theme_supports-ascent_hooks`), and the password form, which 0.2.8 prints with a block theme's button. A few content images and the custom logo get other loading attributes than PHP's, and two categories of the same name come in the other order.
- The theme failed no page.
- Tags 0.2.8 does not serve as template tags but answers through other SDK interfaces, which the port uses: `get_posts()` of IDs (`query`), a post's parent and `has_excerpt()` (`query::get_post`), the global post's permalink, title and thumbnail check (the tags without arguments), `get_custom_logo()` (`has_custom_logo`), the custom header and its image (`theme_mods_ascent`), attachments (`attachments`, with `_wp_attached_file` for `wp_attachment_is_image()`) and dates (`dates`). On `after_setup_theme` the host serves no template tag, so the custom header's default image is given as `%s/assets/images/banner.jpg`, which WordPress fills in with the theme's URI where it reads it.

## Building and testing

From this folder: `go test -cover ./asc/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]` (`ASCENT_ZIP=<file>` reads the pinned archive from a file). End to end: `HYSCRIBE_BIN=<hyscribe> reference/e2e.sh <package.hyx> default|ttd` with the fixture database and the PHP oracle of `golden.sh` up. The goldens were recorded with the oracle on `127.0.0.1:8461` (`HYSCRIBE_PHP_PORT=8461`), which `e2e.sh` needs too, as it maps that address to the fixture's host.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
