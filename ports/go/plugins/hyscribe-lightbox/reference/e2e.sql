-- SPDX-License-Identifier: GPL-3.0-only
--
-- The page e2e.py opens on both sides: an image, a gallery of three, a
-- YouTube link and a PDF link, and the video and PDF lightboxes turned on.
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status,
  comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt,
  post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES
  (9301, 1, '2026-12-01 10:00:00', '2026-12-01 10:00:00', '<!-- wp:image {"sizeSlug":"large","linkDestination":"media"} -->
<figure class="wp-block-image size-large"><a href="http://wp.test/wp-content/themes/twentytwentyfive/assets/images/botany-flowers.webp"><img src="http://wp.test/wp-content/themes/twentytwentyfive/assets/images/botany-flowers.webp" alt="Flowers"/></a></figure>
<!-- /wp:image -->

<!-- wp:gallery {"linkTo":"media"} -->
<figure class="wp-block-gallery has-nested-images columns-default is-cropped"><!-- wp:image {"sizeSlug":"large","linkDestination":"media"} -->
<figure class="wp-block-image size-large"><a href="http://wp.test/wp-content/themes/twentytwentyfive/assets/images/category-cactus.webp"><img src="http://wp.test/wp-content/themes/twentytwentyfive/assets/images/category-cactus.webp" alt="Cactus"/></a></figure>
<!-- /wp:image -->

<!-- wp:image {"sizeSlug":"large","linkDestination":"media"} -->
<figure class="wp-block-image size-large"><a href="http://wp.test/wp-content/themes/twentytwentyfive/assets/images/category-anthuriums.webp"><img src="http://wp.test/wp-content/themes/twentytwentyfive/assets/images/category-anthuriums.webp" alt="Anthuriums"/></a></figure>
<!-- /wp:image -->

<!-- wp:image {"sizeSlug":"large","linkDestination":"media"} -->
<figure class="wp-block-image size-large"><a href="http://wp.test/wp-content/themes/twentytwentyfive/assets/images/book-image.webp"><img src="http://wp.test/wp-content/themes/twentytwentyfive/assets/images/book-image.webp" alt="Book"/></a></figure>
<!-- /wp:image --></figure>
<!-- /wp:gallery -->

<!-- wp:paragraph -->
<p><a href="https://www.youtube.com/watch?v=dQw4w9WgXcQ">A video</a></p>
<!-- /wp:paragraph -->

<!-- wp:paragraph -->
<p><a href="http://wp.test/wp-content/uploads/2026/12/sample.pdf">A document</a></p>
<!-- /wp:paragraph -->', 'Lightbox', '', 'publish', 'closed', 'closed', '',
  'lightbox', '', '', '2026-12-01 10:00:00', '2026-12-01 10:00:00', '', 0, 'http://wp.test/?page_id=9301', 0, 'page', '', 0);
INSERT INTO wp_options (option_name, option_value, autoload) VALUES
  ('fancybox_enableYoutube', '1', 'auto'), ('fancybox_enablePDF', '1', 'auto')
  ON DUPLICATE KEY UPDATE option_value = VALUES(option_value);
