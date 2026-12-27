# HyScribe Search Optimizer

Drop-in port for All in One SEO 5.0.7 by All in One SEO Team, GPL-3.0-or-later.

HyScribe Search Optimizer is a HyScribe plugin that ports the WordPress plugin All in One SEO. HyScaler is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: All in One SEO 5.0.7, https://wordpress.org/plugins/all-in-one-seo-pack/
- Pinned archive: `all-in-one-seo-pack.5.0.7.zip` (SHA-256 04e5c4077df466524036bfff2a652674e79375477dcb2b39826d4a5d6316e6be), as https://downloads.wordpress.org/plugin/all-in-one-seo-pack.zip served it on 2026-12-23. The plugin directory had no 5.0.7 tag then, so https://downloads.wordpress.org/plugin/all-in-one-seo-pack.5.0.7.zip did not answer.
- Original authors and copyright holders: the All in One SEO Team, as the plugin header states it.
- Original licence: GPL-3.0-or-later. The header of `all_in_one_seo_pack.php` says "License: GPL-3.0+" and its `@license` tag says "GPL-3.0+"; its file notice grants "either version 2 of the License, or any later version", and `readme.txt` says "License: GPLv3 or later". Every statement grants version 3 or a later one.
- This port is AGPL-3.0-or-later. The original's copyright notices stay in the code, and a package carries the original's licence notices.

## Independence

HyScribe Search Optimizer is an independent port. It is not made, endorsed, sponsored or supported by the authors of All in One SEO, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, tables, meta keys, hooks and CSS classes) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

Ported (`hyscribe-plugin-search-optimizer`): the front end head with the plugin's default settings, as a visitor gets it. That is the document title (`pre_get_document_title` at 99999), the empty `wp_robots` answer (the plugin removes core's directives and prints its own robots tag), core's canonical link taken off, and the block printed on `wp_head` at priority 1: description, robots, author, canonical, the generator tag, Open Graph, Twitter and the JSON-LD schema graph (breadcrumbs, organization, website, article, person and web page types, sorted by type and encoded as `wp_json_encode` does). Pages: the home page of the latest posts, a published post or page, a category or tag archive, an author archive, a search and the 404 page, with plain and `/%postname%/` permalinks. The head matches PHP on 27 recorded pages in 5 states (default, a tagline, a hand-written excerpt, entities in the site name and pretty permalinks), and the plugin on the SDK's test host reproduces all 27. With an image attached to the first post, it also reproduces the home page, and the post's page when the image source of posts is `default`.

Left to core, with the original's output untouched: any setting of `aioseo_options` or `aioseo_options_dynamic` that is not its default, a site that is private, uses a static front page, has sticky posts, a site icon or logo, a theme with custom logo support while the `site_logo` option is not stored (a plugin cannot read the `custom_logo` theme mod, which core answers from that option once it is stored), a time zone other than UTC, avatars off or a language other than `en_US`, paged requests, date and post type archives, the posts page, posts of other types, posts with a parent, a password, a featured image, images, figures, divs, shortcodes or page breaks in their content, a post's own page when it has an image attachment and the image source of posts is `auto` (the default since 5.0.7, which shows the first available image, the attached one among them), a title, name or search phrase `wptexturize()` or the smart tags would change, a category without posts, a term with a parent or a description, and a post with a row in the plugin's `aioseo_posts` table (its own title, description, robots or schema). Themes without title tag support, whose title the plugin prints through output buffering, are not ported.

Not ported: the XML sitemaps (and the HTML and RSS ones), the Vue admin screens, the REST API, the importers, AI, search statistics, link assistant, redirects and the other features of the Pro and Lite admin. The head does not write anything.

## Versions

The crate and the block the port prints say 5.0.7, as the original does. The package is 5.0.7-1, the port's first change since it followed 5.0.7. The port's 5.0.6 followed the original's 5.0.6.1, whose four part version is not a semantic one.

## Release notes

Version 5.0.7-1, 2026-12-27.

- **New permissions:** The names users sign in with and their registration dates (`[users] logins`). All in One SEO prints an author's registration date in the schema graph of the author's page (`dateCreated`), which HyScribe gives only with this permission. The port never reads or prints a sign in name. Until it is approved, posts, pages, author pages and a home page with posts keep core's head, as they do on HyScribe 0.2.11 and earlier, which do not answer the registration date.

See [CHANGELOG.md](CHANGELOG.md).
