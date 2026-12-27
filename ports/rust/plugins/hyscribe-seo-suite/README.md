# HyScribe SEO Suite

Drop-in port for Rank Math SEO 1.0.283 by Rank Math SEO, GPL-3.0-or-later.

HyScribe SEO Suite is a HyScribe plugin that ports the WordPress plugin Rank Math SEO. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Rank Math SEO 1.0.283, https://wordpress.org/plugins/seo-by-rank-math/
- Pinned archive: https://downloads.wordpress.org/plugin/seo-by-rank-math.1.0.283.zip (SHA-256 873f3df9496b1ade5f684b866f9bb8c1eddc900838e4aed983b38d298b116088)
- Original authors and copyright holders: "Copyright (C) 2019-2023, Rank Math - support@rankmath.com", as rank-math.php states it. Plugin header author: Rank Math SEO; readme contributor: rankmath. Parts derived from Yoast SEO keep the notice "Copyright (C) 2008-2019, Yoast BV" in the original's files.
- Original licence: GPL-3.0-or-later. The plugin header says "License: GPL-3.0+" with the licence URI https://www.gnu.org/licenses/gpl-3.0.txt, and its readme.txt says "License: GPLv3 or later".
- This port is AGPL-3.0-or-later. The original's copyright notices stay in the code, and a package carries the original's readme.txt.

## Independence

HyScribe SEO Suite is an independent port. It is not made, endorsed, sponsored or supported by the authors of Rank Math SEO, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, meta keys, hooks and tables) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

Rank Math SEO 1.0.283's front end head with default settings and its XML sitemaps (`hyscribe-plugin-seo-suite`).

- The head: the document title, the robots tag, the description, the canonical link, Open Graph, Twitter cards, the Slack labels and the JSON-LD graph (`rank-math-schema`), as pure functions of the page, the site and Rank Math's stored options and `rank_math_*` post meta. Over the default install in three states (plain permalinks, a site with content, `/%postname%/`), 32 of 38 recorded pages match PHP byte for byte, title and block; the other 6 are refused (below).
- The sitemaps: the index and the post, page and category sitemaps, as pure functions of the rows the host reads (the home page entry, the credit line, the date format), matching PHP's four answers over a site with content.
- Refused, not guessed: a company as the publisher, a locale other than `en_US`, paged archives and archives of several pages, posts with page breaks or images, content other than plain paragraphs, custom robots, snippet settings, term meta, an author with a biography or social profile, a static front page, and sitemaps of several pages or with images and URLs to encode.
- On a site (SDK 0.7), when Rank Math's registration is skipped or connected: the head through `wp_head`, `pre_get_document_title` and `wp_robots`, with core's canonical link taken off. A page the port does not follow is left to core, with the reason in the log: search results, date archives, embeds and feeds, where Rank Math prints its own title or tags, and the pages refused above.
- Not ported: the sitemaps' routes and stylesheet (the host does not yet serve a request with rewrite rules for an extension's XML with the headers Rank Math sends), the redirects and 404 log modules (their tables and the write on a 404 need a request hook with a grant for the database), the admin's React screens, the analytics, content AI, local SEO, WooCommerce and other modules, and the HTML sitemap.

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- Rank Math's own PHP (rank-math.php, includes/), GPL-3.0-or-later, parts derived from Yoast SEO (GPL-3.0-or-later): the head's logic (includes/frontend, includes/opengraph, includes/replace-variables, includes/modules/schema) and the sitemaps' (includes/modules/sitemap) are ported; the rest is not
- assets/ (the admin's compiled scripts and styles, images): not taken, not packaged
- vendor/cmb2 (GPL-2.0+ in its file headers), vendor/woocommerce/action-scheduler ("License: GPLv3" in its header), vendor/a5hleyrich/wp-background-processing and vendor/groupone/wap-client (GPL-2.0-or-later), vendor/donatj/phpuseragentparser (MIT), vendor/wp-media/* (GPL-2.0+ and GPL-3.0-or-later) and vendor/composer (Composer's autoloader, MIT): not taken, not packaged

No part taken is GPL-2.0-only, unlicensed or non-free.

## Release notes

Version 1.0.283-2, 2026-12-27.

- **Repaired:** A site updated from 1.0.283 gets the default options it lacked, so its pages have the plugin's head without activating it again.
- **New permissions:** None since 1.0.283-1. An update from 1.0.283 asks to read the post meta `_thumbnail_id`, for a post's image in the head, and the author's user meta `rank_math_*` and `additional_profile_urls`, for the author's titles and profiles, and to approve `rank_math_registration_skip` and `rank_math_connect_data` again, as read only.

See [CHANGELOG.md](CHANGELOG.md).
