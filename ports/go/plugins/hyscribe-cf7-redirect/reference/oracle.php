<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Contact Form 7 and Redirection for
// Contact Form 7 active for the run without writing `active_plugins`,
// wp_mail() answering as sent without sending, and over HTTP a log in
// /tmp/cf7r-golden/log.jsonl of what the port is given and answers: the
// form and submission of wpcf7_before_send_mail as the Contact Form 7
// port passes them, and the feedback response before and after
// Redirection's filter. `?cf7r_golden=<text>` prints do_shortcode() of
// the text and the time it ran at.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'contact-form-7/wp-contact-form-7.php';
		$plugins[] = 'wpcf7-redirect/wpcf7-redirect.php';
		return array_values( array_unique( $plugins ) );
	}
);

add_filter( 'pre_wp_mail', '__return_true' );

if ( is_dir( '/tmp/cf7r-golden' ) && 'cli' !== PHP_SAPI ) {
	$cf7r_log = static function ( $key, $value ) {
		file_put_contents( '/tmp/cf7r-golden/log.jsonl', wp_json_encode( array( $key => $value ), JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) . "\n", FILE_APPEND );
	};
	add_action(
		'wpcf7_before_send_mail',
		function ( $form ) use ( $cf7r_log ) {
			$tags = array_map(
				static fn ( $tag ) => array( 'type' => $tag->type, 'basetype' => $tag->basetype, 'name' => $tag->name ),
				array_values( $form->scan_form_tags() )
			);
			$cf7r_log( 'form', array( 'id' => $form->id(), 'title' => $form->title(), 'locale' => $form->locale(), 'form_tags' => $tags ) );
			$submission = WPCF7_Submission::get_instance();
			$cf7r_log( 'submission', array( 'posted_data' => $submission->get_posted_data(), 'uploaded_files' => (object) array(), 'posted_data_hash' => $submission->get_posted_data_hash() ) );
		},
		1
	);
	// The first read of the form's properties in a submission, before and
	// after Redirection's filter, and the validation's invalid fields
	// before and after its wpcf7_validate filter.
	$cf7r_logged = array();
	$cf7r_once   = static function ( $key, $value ) use ( $cf7r_log, &$cf7r_logged ) {
		if ( ! isset( $cf7r_logged[ $key ] ) ) {
			$cf7r_logged[ $key ] = true;
			$cf7r_log( $key, $value );
		}
	};
	add_filter(
		'wpcf7_contact_form_properties',
		function ( $properties ) use ( $cf7r_once ) {
			$cf7r_once( 'properties_before', $properties['form'] ?? null );
			return $properties;
		},
		1
	);
	add_filter(
		'wpcf7_contact_form_properties',
		function ( $properties ) use ( $cf7r_once ) {
			$cf7r_once( 'properties_after', $properties['form'] ?? null );
			return $properties;
		},
		PHP_INT_MAX
	);
	add_filter(
		'wpcf7_validate',
		function ( $result ) use ( $cf7r_log ) {
			$cf7r_log( 'invalid_before', (object) $result->get_invalid_fields() );
			return $result;
		},
		1
	);
	add_filter(
		'wpcf7_validate',
		function ( $result ) use ( $cf7r_log ) {
			$cf7r_log( 'invalid_after', (object) $result->get_invalid_fields() );
			return $result;
		},
		PHP_INT_MAX
	);
	add_filter(
		'wpcf7_feedback_response',
		function ( $response ) use ( $cf7r_log ) {
			$cf7r_log( 'before', $response );
			return $response;
		},
		1
	);
	add_filter(
		'wpcf7_feedback_response',
		function ( $response ) use ( $cf7r_log ) {
			$cf7r_log( 'after', $response );
			return $response;
		},
		PHP_INT_MAX
	);
}

add_action(
	'wp_loaded',
	function () {
		if ( isset( $_GET['cf7r_golden'] ) && 'cli' !== PHP_SAPI ) {
			echo do_shortcode( wp_unslash( $_GET['cf7r_golden'] ) ), "\n", time();
			exit;
		}
	}
);
