-- SPDX-License-Identifier: AGPL-3.0-or-later
-- Takes content.sql's rows out again.
DELETE FROM wp_posts WHERE ID BETWEEN 100 AND 199;
DELETE FROM wp_postmeta WHERE post_id BETWEEN 100 AND 199;
DELETE FROM wp_comments WHERE comment_ID BETWEEN 100 AND 199;
DELETE FROM wp_term_relationships WHERE object_id BETWEEN 100 AND 199;
UPDATE wp_term_taxonomy SET count = 1 WHERE term_taxonomy_id = 1;
UPDATE wp_options SET option_value = 'a:0:{}' WHERE option_name = 'sticky_posts';
