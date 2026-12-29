# Twenty Twenty-One for HyScribe

Drop-in port for Twenty Twenty-One 2.9 by the WordPress team, GPL-2.0-or-later. Its templates, `functions.php`'s callbacks and its template tags are Rust, built into one component; its styles, scripts and images are the theme's own files.

The recorded pages of `tests/golden/pages.tsv` (67, as a visitor on WordPress 7.2) are served byte for byte by HyScribe 0.2.10, but for what WordPress itself prints in `wp_head()` and `wp_footer()`, which HyScribe's own tests cover.

## On HyScribe 0.2.10

That version does not serve some template tags the theme calls. `src/older.rs` answers them from other reads, with these differences:

- The numbered links between pages of comments are the older and newer links.
- A search with more than one page of results shows no count of them.
- An archive's description and the first block of an excerpt get their paragraphs, but not every rule of `wpautop()` and no curly quotes.
- A layout inside the content may carry the class `has-global-padding`, which is the host's.

## Not ported

- The block patterns and their category, and the starter content of the Customizer's preview
- `admin_body_class`, the suggested text of the privacy policy guide, and the notices for old versions of WordPress
- The filters other code may add to the theme's icons (`twenty_twenty_one_svg_icons_*`, `twenty_twenty_one_social_icons_map`)

## Release notes

Version 2.9-1, 2026-12-27.

- **Repaired:** Every page is served on HyScribe 0.2.10, where the port answered 500, and the theme's parts that were left out are added.
- **New permissions:** Reads of the options `wp_page_for_privacy_policy` and `sticky_posts`, for the footer's link and the sticky posts; of the terms of `category`, `post_tag` and `post_format`, for a term's description; and of public user profiles, for an author's avatar.

See [CHANGELOG.md](CHANGELOG.md).
