# HyScribe Search Optimizer

Drop-in port for All in One SEO 5.0.6.1 by All in One SEO Team, GPL-3.0-or-later.

HyScribe Search Optimizer is a HyScribe plugin that ports the WordPress plugin All in One SEO. NetTantra Technologies is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: All in One SEO 5.0.6.1, https://wordpress.org/plugins/all-in-one-seo-pack/
- Pinned archive: https://downloads.wordpress.org/plugin/all-in-one-seo-pack.5.0.6.1.zip (SHA-256 a13217ceca4f0b1485d6659d6a931ae4bea2bea17666374cf807ca62b3a4778f)
- Original authors and copyright holders: the All in One SEO Team, as the plugin header states it.
- Original licence: GPL-3.0-or-later. The header of `all_in_one_seo_pack.php` says "License: GPL-3.0+" and its `@license` tag says "GPL-3.0+"; its file notice grants "either version 2 of the License, or any later version", and `readme.txt` says "License: GPLv3 or later". Every statement grants version 3 or a later one.
- This port is AGPL-3.0-or-later. The original's copyright notices stay in the code, and a package carries the original's licence notices.

## Independence

HyScribe Search Optimizer is an independent port. It is not made, endorsed, sponsored or supported by the authors of All in One SEO, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, tables, meta keys, hooks and CSS classes) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

Ported (`hyscribe-plugin-search-optimizer`): the front end head with the plugin's default settings, as a visitor gets it. That is the document title (`pre_get_document_title` at 99999), the empty `wp_robots` answer (the plugin removes core's directives and prints its own robots tag), core's canonical link taken off, and the block printed on `wp_head` at priority 1: description, robots, author, canonical, the generator tag, Open Graph, Twitter and the JSON-LD schema graph (breadcrumbs, organization, website, article, person and web page types, sorted by type and encoded as `wp_json_encode` does). Pages: the home page of the latest posts, a published post or page, a category or tag archive, an author archive, a search and the 404 page, with plain and `/%postname%/` permalinks. The head matches PHP on 27 recorded pages in 5 states (default, a tagline, a hand-written excerpt, entities in the site name and pretty permalinks), and the plugin on the SDK's test host reproduces all 27.

Left to core, with the original's output untouched: any setting of `aioseo_options` or `aioseo_options_dynamic` that is not its default, a site that is private, uses a static front page, has sticky posts, a site icon or logo, a time zone other than UTC, avatars off or a language other than `en_US`, paged requests, date and post type archives, the posts page, posts of other types, posts with a parent, a password, a featured image, images, figures, divs, shortcodes or page breaks in their content, a title, name or search phrase `wptexturize()` or the smart tags would change, a category without posts, a term with a parent or a description, and a post with a row in the plugin's `aioseo_posts` table (its own title, description, robots or schema). Themes without title tag support, whose title the plugin prints through output buffering, are not ported.

Not ported: the XML sitemaps (and the HTML and RSS ones), the Vue admin screens, the REST API, the importers, AI, search statistics, link assistant, redirects and the other features of the Pro and Lite admin. The head does not write anything.

## Versions

The original's version has four parts (5.0.6.1), which is not a semantic version, so this port's crate and manifest say 5.0.6. The block it prints says 5.0.6.1, as the original does.
