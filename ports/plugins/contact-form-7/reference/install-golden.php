<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// wpcf7_install(), the plugin's activation, as the administrator, in a
// transaction rolled back after: the `wpcf7` option, then the first
// form's post fields and each meta value as JSON, in the order written,
// into tests/golden/install.tsv. The time and the hash are masked.

require '/var/www/html/wp-load.php';

wp_set_current_user( 1 );
$wpdb->query( 'START TRANSACTION' );
delete_option( 'wpcf7' );
$before = (int) $wpdb->get_var( "SELECT MAX(meta_id) FROM $wpdb->postmeta" );
wpcf7_install();
$mask = static function ( $text ) {
	$text = preg_replace( '/"timestamp":[0-9]+/', '"timestamp":"%now%"', $text );
	return preg_replace( '/^"[0-9a-f]{64}"$/', '"%hash%"', $text );
};
echo "option\twpcf7\t", $mask( wp_json_encode( get_option( 'wpcf7' ), JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) ), "\n";
$post = get_posts( array( 'post_type' => 'wpcf7_contact_form', 'post_status' => 'any' ) )[0];
foreach ( array( 'post_title', 'post_content', 'post_status', 'post_type', 'post_author', 'comment_status', 'ping_status', 'post_name' ) as $field ) {
	echo "post\t", $field, "\t", bin2hex( (string) $post->$field ), "\n";
}
$rows = $wpdb->get_results( $wpdb->prepare( "SELECT meta_key, meta_value FROM $wpdb->postmeta WHERE post_id = %d AND meta_id > %d ORDER BY meta_id", $post->ID, $before ) );
foreach ( $rows as $row ) {
	$value = maybe_unserialize( $row->meta_value );
	echo "meta\t", $row->meta_key, "\t", bin2hex( $mask( wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) ) ), "\n";
}
$wpdb->query( 'ROLLBACK' );
