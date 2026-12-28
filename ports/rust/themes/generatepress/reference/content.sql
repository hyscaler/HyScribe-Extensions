-- SPDX-License-Identifier: AGPL-3.0-or-later
--
-- What reference/golden.sh adds to the default install and deletes after,
-- as the Customizer and Appearance > Menus would store it for
-- GeneratePress: a custom logo of 500 by 150 pixels, which is also the
-- first post's featured image, a primary menu of a page and a custom link
-- with a child, and a tag on the first post; pages under the sample page
-- and another, posts with a later change, a more tag and comments, with a
-- password, and with the theme's post meta and comments closed, the
-- first user's description and the tag's, an image with no metadata, a
-- second post under the tag and a page under one that is not published.
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status,
  comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt,
  post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES
  (931, 1, '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 'logo', 'A caption', 'inherit', 'open', 'closed', '', 'logo', '', '',
    '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 0, 'http://127.0.0.1:8081/wp-content/uploads/2026/11/logo.png',
    0, 'attachment', 'image/png', 0),
  (932, 1, '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', '', '', 'publish', 'closed', 'closed', '', '932', '', '',
    '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 0, 'http://127.0.0.1:8081/?p=932', 1, 'nav_menu_item', '', 0),
  (933, 1, '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 'Elsewhere', '', 'publish', 'closed', 'closed', '', '933', '', '',
    '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 0, 'http://127.0.0.1:8081/?p=933', 2, 'nav_menu_item', '', 0),
  (934, 1, '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 'Deeper', '', 'publish', 'closed', 'closed', '', '934', '', '',
    '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 0, 'http://127.0.0.1:8081/?p=934', 3, 'nav_menu_item', '', 0);
INSERT INTO wp_postmeta (meta_id, post_id, meta_key, meta_value) VALUES
  (931, 931, '_wp_attached_file', '2026/11/logo.png'),
  (932, 931, '_wp_attachment_metadata', 'a:6:{s:5:"width";i:500;s:6:"height";i:150;s:4:"file";s:16:"2026/11/logo.png";s:8:"filesize";i:9000;s:5:"sizes";a:0:{}s:10:"image_meta";a:0:{}}'),
  (933, 932, '_menu_item_type', 'post_type'), (934, 932, '_menu_item_menu_item_parent', '0'),
  (935, 932, '_menu_item_object_id', '2'), (936, 932, '_menu_item_object', 'page'),
  (937, 932, '_menu_item_target', ''), (938, 932, '_menu_item_classes', 'a:1:{i:0;s:0:"";}'),
  (939, 932, '_menu_item_xfn', ''), (940, 932, '_menu_item_url', ''),
  (941, 933, '_menu_item_type', 'custom'), (942, 933, '_menu_item_menu_item_parent', '0'),
  (943, 933, '_menu_item_object_id', '933'), (944, 933, '_menu_item_object', 'custom'),
  (945, 933, '_menu_item_target', ''), (946, 933, '_menu_item_classes', 'a:1:{i:0;s:0:"";}'),
  (947, 933, '_menu_item_xfn', ''), (948, 933, '_menu_item_url', 'https://example.test/'),
  (949, 934, '_menu_item_type', 'custom'), (950, 934, '_menu_item_menu_item_parent', '933'),
  (951, 934, '_menu_item_object_id', '934'), (952, 934, '_menu_item_object', 'custom'),
  (953, 934, '_menu_item_url', 'https://example.test/deeper/'),
  (954, 1, '_thumbnail_id', '931');
INSERT INTO wp_terms (term_id, name, slug, term_group) VALUES (931, 'Primary', 'primary', 0), (932, 'Kept & "quoted"', 'kept', 0);
INSERT INTO wp_term_taxonomy (term_taxonomy_id, term_id, taxonomy, description, parent, count) VALUES
  (931, 931, 'nav_menu', '', 0, 3), (932, 932, 'post_tag', 'About the tag.', 0, 2);
INSERT INTO wp_term_relationships (object_id, term_taxonomy_id, term_order) VALUES (932, 931, 0), (933, 931, 0),
  (934, 931, 0), (1, 932, 0);
-- Page views with the theme active have stored its mods already.
DELETE FROM wp_options WHERE option_name = 'theme_mods_generatepress';
INSERT INTO wp_options (option_id, option_name, option_value, autoload) VALUES
  (931, 'theme_mods_generatepress', 'a:2:{s:11:"custom_logo";i:931;s:18:"nav_menu_locations";a:1:{s:7:"primary";i:931;}}', 'auto');
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status,
  comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt,
  post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES
  (935, 1, '2026-11-01 10:00:00', '2026-11-01 10:00:00', 'Under the sample page.', 'Child', '', 'publish', 'closed', 'closed', '', 'child', '', '',
    '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 2, 'http://127.0.0.1:8081/?page_id=935', 0, 'page', '', 0),
  (936, 1, '2026-11-01 10:00:00', '2026-11-01 10:00:00', 'Two levels down.', 'Grandchild', '', 'publish', 'closed', 'closed', '', 'grandchild', '', '',
    '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 935, 'http://127.0.0.1:8081/?page_id=936', 0, 'page', '', 0),
  (937, 1, '2026-11-01 10:00:00', '2026-11-01 10:00:00', 'Another page.', 'About', '', 'publish', 'closed', 'closed', '', 'about', '', '',
    '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 0, 'http://127.0.0.1:8081/?page_id=937', 1, 'page', '', 0),
  (938, 1, '2026-11-02 10:00:00', '2026-11-02 10:00:00', 'Before the tag.<!--more-->After the tag.', 'Later', '', 'publish', 'open', 'open', '', 'later', '', '',
    '2026-11-05 12:00:00', '2026-11-05 12:00:00', '', 0, 'http://127.0.0.1:8081/?p=938', 0, 'post', '', 2),
  (939, 1, '2026-10-30 10:00:00', '2026-10-30 10:00:00', 'Behind a password.', 'Locked', '', 'publish', 'open', 'open', 'secret', 'locked', '', '',
    '2026-10-30 10:00:00', '2026-10-30 10:00:00', '', 0, 'http://127.0.0.1:8081/?p=939', 0, 'post', '', 0),
  (940, 1, '2026-10-29 10:00:00', '2026-10-29 10:00:00', 'With the theme&#039;s meta.', 'Plain', '', 'publish', 'closed', 'closed', '', 'plain', '', '',
    '2026-10-29 10:20:00', '2026-10-29 10:20:00', '', 0, 'http://127.0.0.1:8081/?p=940', 0, 'post', '', 1),
  (941, 1, '2026-10-28 10:00:00', '2026-10-28 10:00:00', 'Contained.', 'Contained', '', 'publish', 'open', 'closed', '', 'contained', '', '',
    '2026-10-28 10:30:00', '2026-10-28 10:30:00', '', 0, 'http://127.0.0.1:8081/?p=941', 0, 'post', '', 0);
INSERT INTO wp_postmeta (meta_id, post_id, meta_key, meta_value) VALUES
  (955, 938, '_generate-footer-widget-meta', '0'), (956, 940, '_generate-disable-headline', 'true'),
  (957, 940, '_generate-sidebar-layout-meta', 'no-sidebar'), (958, 940, '_generate-full-width-content', 'true'),
  (959, 941, '_generate-full-width-content', 'contained'), (960, 941, '_generate-footer-widget-meta', '2');
INSERT INTO wp_comments (comment_ID, comment_post_ID, comment_author, comment_author_email, comment_author_url, comment_author_IP,
  comment_date, comment_date_gmt, comment_content, comment_karma, comment_approved, comment_agent, comment_type, comment_parent, user_id) VALUES
  (931, 938, 'First Reader', 'first@example.test', '', '127.0.0.1', '2026-11-03 10:00:00', '2026-11-03 10:00:00', 'A first reply.', 0, '1', '', 'comment', 0, 0),
  (932, 938, 'Second Reader', 'second@example.test', '', '127.0.0.1', '2026-11-04 10:00:00', '2026-11-04 10:00:00', 'A second reply.', 0, '1', '', 'comment', 0, 0),
  (933, 940, 'Third Reader', 'third@example.test', '', '127.0.0.1', '2026-10-29 11:00:00', '2026-10-29 11:00:00', 'Before closing.', 0, '1', '', 'comment', 0, 0);
INSERT INTO wp_term_relationships (object_id, term_taxonomy_id, term_order) VALUES (938, 1, 0), (939, 1, 0), (940, 1, 0), (941, 1, 0), (940, 932, 0);
UPDATE wp_usermeta SET meta_value = 'Writes the sample posts.' WHERE user_id = 1 AND meta_key = 'description';
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status,
  comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt,
  post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES
  (942, 1, '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 'bare', '', 'inherit', 'open', 'closed', '', 'bare', '', '',
    '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 0, 'http://127.0.0.1:8081/wp-content/uploads/2026/11/bare.png',
    0, 'attachment', 'image/png', 0);
INSERT INTO wp_postmeta (meta_id, post_id, meta_key, meta_value) VALUES (961, 942, '_wp_attached_file', '2026/11/bare.png');
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status,
  comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt,
  post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES
  (943, 1, '2026-11-01 10:00:00', '2026-11-01 10:00:00', 'Its parent is a draft.', 'Orphan', '', 'publish', 'closed', 'closed', '', 'orphan', '', '',
    '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 3, 'http://127.0.0.1:8081/?page_id=943', 0, 'page', '', 0);
