-- SPDX-License-Identifier: AGPL-3.0-or-later
--
-- What reference/golden.sh adds to the default install and deletes after,
-- as the Customizer and Appearance > Menus would store it for Twenty
-- Twenty-One: a custom logo of 500 by 150 pixels, which is also the first
-- post's featured image, a primary menu of a page and a custom link with a
-- child, a footer menu of one link, and a tag on the first post.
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
    '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 0, 'http://127.0.0.1:8081/?p=934', 3, 'nav_menu_item', '', 0),
  (935, 1, '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 'WordPress', '', 'publish', 'closed', 'closed', '', '935', '', '',
    '2026-11-01 10:00:00', '2026-11-01 10:00:00', '', 0, 'http://127.0.0.1:8081/?p=935', 1, 'nav_menu_item', '', 0);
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
  (954, 935, '_menu_item_type', 'custom'), (955, 935, '_menu_item_menu_item_parent', '0'),
  (956, 935, '_menu_item_object_id', '935'), (957, 935, '_menu_item_object', 'custom'),
  (958, 935, '_menu_item_url', 'https://wordpress.org/'),
  (959, 1, '_thumbnail_id', '931');
INSERT INTO wp_terms (term_id, name, slug, term_group) VALUES (931, 'Primary', 'primary', 0), (932, 'Footer', 'footer', 0),
  (933, 'Kept & "quoted"', 'kept', 0);
INSERT INTO wp_term_taxonomy (term_taxonomy_id, term_id, taxonomy, description, parent, count) VALUES
  (931, 931, 'nav_menu', '', 0, 3), (932, 932, 'nav_menu', '', 0, 1), (933, 933, 'post_tag', '', 0, 1);
INSERT INTO wp_term_relationships (object_id, term_taxonomy_id, term_order) VALUES (932, 931, 0), (933, 931, 0),
  (934, 931, 0), (935, 932, 0), (1, 933, 0);
-- Page views with the theme active have stored its mods already.
DELETE FROM wp_options WHERE option_name = 'theme_mods_twentytwentyone';
INSERT INTO wp_options (option_id, option_name, option_value, autoload) VALUES
  (931, 'theme_mods_twentytwentyone', 'a:2:{s:11:"custom_logo";i:931;s:18:"nav_menu_locations";a:2:{s:7:"primary";i:931;s:6:"footer";i:932;}}', 'auto');
