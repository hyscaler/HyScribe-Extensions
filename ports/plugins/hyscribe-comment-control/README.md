# HyScribe Comment Control

Drop-in port for Disable Comments 2.9.2 by WPDeveloper, GPL-3.0-or-later.

HyScribe Comment Control is a HyScribe plugin that ports the WordPress plugin Disable Comments. NetTantra Technologies is the author of this port. The original is credited below and is not shown as the author.

## Credit

- Original: Disable Comments 2.9.2, https://wordpress.org/plugins/disable-comments/
- Pinned archive: https://downloads.wordpress.org/plugin/disable-comments.2.9.2.zip (SHA-256 5b5c3697d9f217388f762fede0acf7053e72bec294801656bd6dcf67b7359b9e)
- Original authors and copyright holders: Plugin header author: WPDeveloper; readme contributors: Asif2BD, priyomukul, wpdevteam, re_enter_rupok, alimuzzamanalim, solarissmoke, garrett-eclipse. The plugin states no copyright line of its own.
- Original licence: GPL-3.0-or-later. The plugin header says "License: GPL-3.0+" and its readme.txt says "License: GPL-3.0-or-later"; LICENSE.txt is the GPL version 3 text.
- This port is AGPL-3.0-or-later. The original's copyright notices stay in the code, and a package carries the original's licence notices.

## Independence

HyScribe Comment Control is an independent port. It is not made, endorsed, sponsored or supported by the authors of Disable Comments, and their names and marks belong to them. Compatibility identifiers (the plugin file in `replaces`, option names, tables, post types, meta keys, shortcodes, hooks and REST namespaces) keep the original's names so that sites and themes keep working.

## What is ported and what is left out

Disable Comments 2.9.2's filters (`hyscribe-plugin-comment-control`, SDK 0.7): `comments_open`, `pings_open` and `get_comments_number` at priority 20 closing comments and pings and zeroing the count of a post, everywhere or for the post types its settings list, with `show_existing_comments` keeping the count, over the option `disable_comments_options` read as PHP reads it (truthiness of `remove_everywhere`, `in_array()`'s loose comparison of post types). Activation stores the options its first load stores and uninstall removes `disable_comments_options` and leaves `disable_comment_version`, as `uninstall.php` does. Matched against 1,134 PHP answers over 27 states and 7 posts, and its activation and uninstall rows; fuzz target `options`. A setting the SDK cannot follow is left to core, not guessed: a role exclusion (the user's roles), conditional rules and auto close (the post's terms and date), and allowed comment types (comments' types). Posts of a type that is not public cannot be read by an extension, so a list naming one closes nothing for it unless comments are off everywhere. Not ported, as the SDK has no hook or call for them: the settings page and its AJAX saves (`wp_ajax_*`, `wp_localize_script`, `admin_enqueue_scripts`), the delete tool (the same AJAX, and multiple table `DELETE`, `TRUNCATE` and `OPTIMIZE` of core tables the checker refuses), `comments_array`, the block theme's comments block (the host does not run `comments_open` and `get_comments_number` there, only in classic themes' template tags), the REST routes' 403 (`rest_pre_dispatch` does not yet cross with a result), `rest_comment_query`, `rest_pre_insert_comment`, `xmlrpc_methods`, the comment feeds' 403 and `feed_links_show_comments_feed`, `wp_headers` (the `X-Pingback` header), `remove_post_type_support()` on `init`, the admin menu, dashboard, admin bar and Discussion screen, `pre_option_default_pingback_flag`, blocked attempt counts, and the abilities, CLI and usage tracker parts

## Bundled third-party parts

What the original's archive bundles, each with its licence and whether this port takes it:

- disable-comments.php (the filters that close comments, pings and counts, the activation defaults of check_db_upgrades(), uninstall.php's option): GPL-3.0-or-later, ported in part
- views/, includes/abilities.php, includes/cli.php, the settings page's scripts and styles: GPL-3.0-or-later, not taken (they need AJAX and admin hooks the SDK does not have)
- includes/class-plugin-usage-tracker.php and class-xspeed-tips.php: a usage tracker and promotional tips, not taken
- Select2 4.1.0-rc.0, pagination.js 2.1.5 and SweetAlert2 10.10.1 (MIT) and the DM Sans fonts (SIL OFL 1.1): not taken, not packaged

No part is GPL-2.0-only, unlicensed or non-free.

## Release notes

See [CHANGELOG.md](CHANGELOG.md).
