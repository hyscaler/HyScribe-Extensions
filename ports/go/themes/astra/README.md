# Astra

Drop-in port for Astra 4.12.6 by Brainstorm Force, GNU General Public License v2 or later.

This is a HyScribe classic theme package (ADR 0023), written in Go and built with TinyGo, that ports the WordPress theme Astra. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Astra 4.12.6, https://wordpress.org/themes/astra/
- Pinned archive: https://downloads.wordpress.org/theme/astra.4.12.6.zip (SHA-256 121620dc532228aeb09e1565cf39018efbecb6174b708f7f0c41801a3952f9d1)
- Original author: Brainstorm Force (style.css header "Author: Brainstorm Force")
- Original licence: GPL-2.0-or-later. style.css says "GNU General Public License v2 or later" and readme.txt "GPLv2 or later".
- This port is AGPL-3.0-or-later. A package carries the original's style.css, readme.txt, screenshot.jpg and the front end stylesheets, scripts and fonts its pages load, unchanged, with [THIRD-PARTY-NOTICES](THIRD-PARTY-NOTICES).

## Independence

This port is independent. It is not made, endorsed, sponsored or supported by Brainstorm Force, and its names and marks belong to it. Compatibility identifiers (the theme folder `astra`, the option `astra-settings` and its setting names, the `astra_*` hooks, the menu locations, the sidebars, the style and script handles and the CSS classes) keep the original's names so that sites, child themes and plugins keep working. The files are served at the original's URLs, under `/wp-content/themes/astra/`.

## What is ported

Astra 4.12.6's front end as a theme component (SDK 0.8, `hyscribe:sdk@0.8.0`), its logic in the package `ast`.

- The templates: `index.php`, `single.php`, `page.php`, `archive.php`, `search.php`, `404.php`, `header.php`, `footer.php`, `sidebar.php`, `comments.php`, `searchform.php` and the template parts of `template-parts/` (content, content-blog, content-single, content-page, content-404, content-none, scroll-to-top).
- Theme setup on `after_setup_theme` at priority 2: the supports, the `primary` menu location, the sidebars on `widgets_init`, the custom logo, the editor style.
- The settings read from `astra-settings` with the theme's defaults for keys not stored.
- The main header with its masthead, toggle buttons and mobile menu icon.
- The blog loop, the page loop, the single post loop, the search loop and the 404 content.
- The sidebar layout (left, right, none) with per-page meta override.
- The small footer and the advanced footer with its four widget areas.
- The body classes and post classes added by the theme.
- The dynamic CSS of the site content width, the global colour palette variables, the base colour settings (text, links, headings), the body and heading typography (font family, line height, text transform, letter spacing), the footer divider, the pagination, the container layout, post navigation and comments CSS.
- The archive header with title and description, and the pagination on archive and search pages.
- The stylesheets and scripts in PHP's order with their handles, and the comment reply script.
- The theme's own actions and filters under their names.

## Not ported

- The Customizer's screens, controls and live preview (the builder UI, all panel and section files).
- The header/footer builder system (the row and column layout of `inc/builder/`).
- The transparent header, sticky header, breadcrumbs and scroll to top addons beyond the basic template.
- The full dynamic CSS of the Customizer's colour, typography, header, footer, blog, sidebar and content background settings beyond the base ones, the dark mode, the block editor compatibility and the remaining dynamic CSS files.
- The blog layout variants (layout 4, 5, 6), the single post banner and archive banner templates.
- The nav walker (`Astra_Walker_Page`), so the page menu's dropdown classes and structure differ.
- WooCommerce, Easy Digital Downloads, LifterLMS, LearnDash, SureCart and the other compatibility parts.
- Elementor, Beaver Builder, Divi Builder, Visual Composer and the other page builder integrations.
- Jetpack, BuddyPress, Contact Form 7, Gravity Forms, Yoast SEO, AMP and the other plugin compatibilities.
- The admin pages, theme panel, setup wizard, notices, metabox operations and update system.
- The related posts module, posts structures module and command palette.
- Texts are English only.
- Not packaged: the admin assets, the customizer assets, the Sass sources.

## Building and testing

From this folder: `go test -cover ./ast/` and `HYSCRIBE_SRC=<HyScribe checkout> ./build.sh [out folder]` (`ASTRA_ZIP=<file>` reads the pinned archive from a file).

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
