# HyScribe XML Sitemaps

Drop-in port for XML Sitemap Generator for Google 4.1.26 by Auctollo, GPL-2.0-or-later.

HyScribe XML Sitemaps is a HyScribe plugin that ports the WordPress plugin XML Sitemap Generator for Google. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: XML Sitemap Generator for Google 4.1.26, https://wordpress.org/plugins/google-sitemap-generator/
- Pinned archive: https://downloads.wordpress.org/plugin/google-sitemap-generator.4.1.26.zip (SHA-256 e2b86f4a9471b9c4970a885bda5bee94740fab0866de766b1f35c0f4896a3d3a)
- Original authors and copyright holders: "Copyright 2019 - 2026 AUCTOLLO" and "Copyright 2005 - 2018 ARNE BRACHHOLD", as sitemap.php states it. Plugin header author: Auctollo; readme contributor: auctollo.
- Original licence: GPL-2.0-or-later. The plugin header says "License: GPLv2 or later" (License URI https://www.gnu.org/licenses/gpl-2.0.html) and its notice grants "either version 2 of the License, or (at your option) any later version"; the readme.txt says "License: GPLv2 or later".
- This port is AGPL-3.0-or-later. The original's copyright notices stay in the code, and a package carries the original's licence notices.

## Independence

HyScribe XML Sitemaps is an independent port. It is not made, endorsed, sponsored or supported by the authors of XML Sitemap Generator for Google, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, tables, post types, meta keys, shortcodes, hooks and REST namespaces) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

XML Sitemap Generator for Google 4.1.26's sitemaps (`hyscribe-plugin-xml-sitemaps`, SDK 0.9): the sitemap index and the sitemaps of posts, pages, categories, tags, authors, the archives and the misc page as pure functions of the rows the host reads (paging, priorities by comment count, average or fixed, change frequencies, the last modified dates, the URL escaping and `sitemap.xsl`), its robots.txt lines (the sitemap line under its options, left out where the site discourages search engines) and its IndexNow ping body and URLs. On a site, its rewrite rules and query var, the sitemaps answered on `template_redirect` with core's sitemaps turned off, the robots lines on `robots_txt` and the IndexNow ping when a post is published, to the host its owner approves. Matched against PHP's answers to the requests of `reference/requests.list` over the default install and the Theme Test Data, the rows they are built from, the robots.txt answers, the ping requests and PHP's own conversions; fuzz targets `json` and `route`. Refused, not guessed: the product tag, product category and external pages sitemaps, a post modified in the future, more than 1,000 posts of a type with a password, the posts of a type another plugin registers, month and post type archive links and the `esc_url_raw()` of an address the host does not serve, and a setting the port does not follow. Not ported: the settings page, the upgrade routine, the dashboard and consent notices, the settings it does not follow and the multisite file. Its manifest says `compatibility = "partial"`

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- the plugin's own PHP (sitemap.php, sitemap-core.php, the loader and the standard builder classes) and sitemap.xsl, GPL-2.0-or-later: the sitemap index and sitemaps, the rewrite rules and query var, the robots.txt lines and the IndexNow ping are ported; sitemap.xsl is copied into assets/
- the settings page (class-googlesitemapgeneratorui.php), upgrade-plugin.php, the dashboard and consent notices, img/ and lang/: not ported, not packaged

No part is GPL-2.0-only, unlicensed or non-free.

## Release notes

Version 4.1.26-1, 2026-12-27.

- **Repaired:** The sitemap index and the sitemaps of posts, pages and authors answer on a site, where they answered 501. Posts with a password are left out, as the original leaves them out.
- **New permissions:** None. It asks for less, so the update asks to approve its options `sm_options`, `sm_cpages` and `gsg_indexnow-admin_api_key` again, as read only.

See [CHANGELOG.md](CHANGELOG.md).
