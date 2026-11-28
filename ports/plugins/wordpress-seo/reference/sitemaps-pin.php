<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Gives every user the time Yoast's author sitemap would store as the
// time of its first request, as a fixed one, one day apart by id, so the
// sitemaps do not follow the clock.

require '/var/www/html/wp-load.php';

foreach ( get_users( array( 'fields' => 'ID' ) ) as $id ) {
	update_user_meta( $id, '_yoast_wpseo_profile_updated', 1700000000 + 86400 * $id );
}
