<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->

# HyScribe Reading Time changelog

## 2.0.18 (initial port)

Port of Reading Time WP 2.0.18 for HyScribe SDK 0.8. The `[rt_reading_time]`
shortcode, the `the_content` and `get_the_excerpt` filters, the settings page
under Settings > Reading Time WP with its save and nonce verification, and the
Plugins screen's Settings link. Reading time calculation with Medium's image
time methodology. The port's own `strip_shortcodes` and `wp_strip_all_tags` are
used instead of the host's.
