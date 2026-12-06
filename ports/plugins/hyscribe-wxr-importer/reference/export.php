<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints WordPress's own export of the whole site (Tools, Export, All
// content), as export_wp() writes it, inside the oracle's container.

require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/export.php';
wp_set_current_user( 1 );
export_wp( array( 'content' => 'all' ) );
