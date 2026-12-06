<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Takes the post type archives out of the sitemaps as an administrator
// does: the posts page noindex, and the books' archive noindex in Yoast's
// settings.

require '/var/www/html/wp-load.php';

update_post_meta( (int) get_option( 'page_for_posts' ), '_yoast_wpseo_meta-robots-noindex', '1' );
$titles                          = get_option( 'wpseo_titles' );
$titles['noindex-ptarchive-book'] = true;
update_option( 'wpseo_titles', $titles );
