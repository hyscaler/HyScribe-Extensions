# Changelog

Every release note of this port carries the credit line below.

## 2.9-1 (2026-12-27)

Drop-in port for Twenty Twenty-One 2.9 by the WordPress team, GPL-2.0-or-later.

- Every page is served again on HyScribe 0.2.10, where the package before this one answered 500 everywhere: it called template tags that version does not serve, `the_privacy_policy_link()` in the footer of every page first. Where a host does not serve a tag, the port now prints what WordPress prints from the reads the host does serve.
- `searchform.php` goes through the host's `get_search_form()`, so the 404 page and an empty search are served.
- The post thumbnail's height of 9999, which WordPress takes as no bound, falls back to 0 on a host that takes at most 4096 pixels. Until then the rest of the theme's setup was lost with it.
- A host that does not serve `register_block_style()` keeps the rest of the setup.
- Adds the theme's parts that were left out: the first blocks of the post format excerpts, the sub menu buttons, the social icons and descriptions of the menus, the comment form's five rows, the password form, and the sides of attachment images.
- Asks for more, which an administrator approves on update: reads of the options `wp_page_for_privacy_policy` and `sticky_posts`, of the terms of `category`, `post_tag` and `post_format` (a term's description) and of public user profiles (an author's avatar).
- Built for SDK 0.9, so it needs HyScribe 0.2.9 or later.

## 2.9

Drop-in port for Twenty Twenty-One 2.9 by the WordPress team, GPL-2.0-or-later.

- Ports Twenty Twenty-One 2.9 to HyScribe's extension runtime as a classic theme.
