# Changelog

Every release note of this port carries the credit line below.

## 5.0.7-1 (2026-12-27)

Drop-in port for All in One SEO 5.0.7 by All in One SEO Team, GPL-3.0-or-later.

- New permission: `[users] logins`. All in One SEO prints an author's registration date in the schema graph of the author's page (`dateCreated`), and HyScribe gives registration dates only with this permission. It also opens the names users sign in with, which the port never reads. Until it is approved the port prints nothing on posts, pages, author pages and a home page with posts, and core's head stays.
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later to install. HyScribe 0.2.11 and earlier do not answer the registration date, so the pages above keep core's head there. The manifest still named SDK 0.8, which HyScribe refuses for a component built with the SDK `Cargo.lock` names.

## 5.0.7 (2026-12-23)

Drop-in port for All in One SEO 5.0.7 by All in One SEO Team, GPL-3.0-or-later.

- Follows All in One SEO 5.0.7: the search crumb of the BreadcrumbList schema now names the search phrase (`Search Results for 'hello'`), as the crumb's smart tag is resolved, and the generator tag and comment say 5.0.7.
- 5.0.7 makes `auto` the default image source of posts on Facebook and X, which shows a post's first available image, an attached one among them. A post's own page with an image attachment is left to core while a source is `auto`; `default`, which earlier versions stored, is served as before. The manifest now reads core's `posts` table for the attachments, which an update asks to approve.
- The settings `auto` reads are checked at their defaults too: the custom field images of Facebook and X, X's home page image and the custom fields of each post type's content.
- The component builds for wasm32-wasip2: it read the `custom_logo` theme mod, which the SDK serves only to themes. A theme with custom logo support is now left to core until the `site_logo` option is stored, which core answers for the theme mod; a theme without that support shows no logo, as in the original.
- A page or a call the port cannot serve is returned as an error for the host's log, in place of being dropped.
- `build.sh` dates every file of the package at `SOURCE_DATE_EPOCH` (1980 by default) and makes each readable by all, so two builds give the same `.hyx`.

## 5.0.6 (2026-12-06)

Drop-in port for All in One SEO 5.0.6.1 by All in One SEO Team, GPL-3.0-or-later.

- Ports All in One SEO 5.0.6.1's front end head and schema graph to HyScribe's extension runtime under the name HyScribe Search Optimizer (`hyscribe-search-optimizer`), with HyScaler as author. See the README for what is ported and what is left out.
- Keeps the original's compatibility identifiers, including the plugin file in `replaces`.
