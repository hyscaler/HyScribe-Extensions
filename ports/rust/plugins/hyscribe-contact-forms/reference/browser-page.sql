-- SPDX-License-Identifier: AGPL-3.0-or-later
--
-- The page browser.sh opens: the first form by its title, in a shortcode
-- block, as the block editor saves it.
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count)
VALUES (100, 1, '2026-12-01 10:00:00', '2026-12-01 10:00:00', '<!-- wp:shortcode -->\n[contact-form-7 title="Contact form 1"]\n<!-- /wp:shortcode -->', 'Contact', '', 'publish', 'closed', 'closed', '', 'contact', '', '', '2026-12-01 10:00:00', '2026-12-01 10:00:00', '', 0, 'http://default-install.test/?page_id=100', 0, 'page', '', 0);
