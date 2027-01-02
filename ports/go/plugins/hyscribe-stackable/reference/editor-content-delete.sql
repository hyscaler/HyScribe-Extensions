-- SPDX-License-Identifier: GPL-3.0-only
-- Takes editor-content.sql's pages out again, with their revisions and meta.
DELETE FROM wp_postmeta WHERE post_id BETWEEN 200 AND 205 OR post_id IN (SELECT ID FROM wp_posts WHERE post_type = 'revision' AND post_parent BETWEEN 200 AND 205);
DELETE FROM wp_posts WHERE ID BETWEEN 200 AND 205 OR (post_type = 'revision' AND post_parent BETWEEN 200 AND 205);
