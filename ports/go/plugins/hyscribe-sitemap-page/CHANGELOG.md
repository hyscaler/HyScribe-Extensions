<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# HyScribe Sitemap Page changelog

## 1.9.6 (initial port)

Port of WP Sitemap Page 1.9.6 for HyScribe SDK 0.8. All sitemap generation
logic implemented as pure Go in the `sp` package behind the `sp.Wp` interface,
tested natively. The settings page under Settings > WP Sitemap Page is wired
with its save and nonce verification. The `[wp_sitemap_page]` shortcode is
registered but its data calls (`wp_list_pages`, `get_categories`, `get_posts`,
`get_tags`, `wp_get_archives`, `wp_list_authors`, `get_post_types`,
`get_taxonomies`, `get_terms`) are not served by the host, so the sitemap
renders empty until the SDK adds them.
