<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Contact Form 7 active for the run
// without writing `active_plugins`, and wp_mail() keeping its arguments,
// after its `wp_mail` filter, instead of sending; over HTTP it appends
// them to /tmp/cf7-golden/mail.log, which submit-golden.php reads. It
// also defines wp_hash() as pluggable.php does, logging what it signs
// under `wpcf7_submission` to /tmp/cf7-golden/hash.log the same way. Last,
// a test add-on on the hooks Contact Form 7 fires for other plugins, over
// HTTP or where a script defines CF7_GOLDEN_ADDON. And a test server for
// the verify requests of reCAPTCHA and Turnstile, which never reach the
// real services: `pre_http_request` answers each by its token and logs it
// to /tmp/cf7-golden/verify.log, for services-golden.php. Over HTTP,
// $_FILES as PHP read the request goes to /tmp/cf7-golden/files.log, for
// tags-golden.php.

if ( ! empty( $_FILES ) && is_dir( '/tmp/cf7-golden' ) && 'cli' !== PHP_SAPI ) {
	file_put_contents( '/tmp/cf7-golden/files.log', wp_json_encode( $_FILES, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) );
}

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins = (array) $plugins;
		$plugins[] = 'contact-form-7/wp-contact-form-7.php';
		return array_values( array_unique( $plugins ) );
	}
);

add_filter(
	'pre_wp_mail',
	function ( $sent, $atts ) {
		$GLOBALS['cf7_golden_mail'][] = $atts;
		if ( is_dir( '/tmp/cf7-golden' ) && 'cli' !== PHP_SAPI ) {
			file_put_contents( '/tmp/cf7-golden/mail.log', wp_json_encode( $atts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) . "\n", FILE_APPEND );
		}
		return true;
	},
	10,
	2
);

function wp_hash( $data, $scheme = 'auth', $algo = 'md5' ) {
	if ( 'wpcf7_submission' === $scheme && is_dir( '/tmp/cf7-golden' ) && 'cli' !== PHP_SAPI ) {
		file_put_contents( '/tmp/cf7-golden/hash.log', wp_json_encode( $data, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) . "\n", FILE_APPEND );
	}
	if ( ! in_array( $algo, hash_hmac_algos(), true ) ) {
		throw new InvalidArgumentException( $algo );
	}
	return hash_hmac( $algo, $data, wp_salt( $scheme ) );
}

// A test add-on: it adds form-tag types and hooks the submissions of the
// form titled "Golden types" (see the end of this file). It logs the arguments of the hooks Contact Form 7 fires for
// other plugins to /tmp/cf7-golden/hooks.log, objects as the port passes
// them, changes the submission when `your-subject` asks it to, and changes
// the properties and hidden fields of the form titled "Golden addon". In the
// admin it adds panels and form-tag generators to the form editor, prints at
// its foot, marks a copy and logs the saves.
if ( is_dir( '/tmp/cf7-golden' ) && ( 'cli' !== PHP_SAPI || defined( 'CF7_GOLDEN_ADDON' ) ) ) {
	$cf7_log = static function ( ...$entry ) {
		file_put_contents( '/tmp/cf7-golden/hooks.log', wp_json_encode( $entry, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) . "\n", FILE_APPEND );
	};
	$cf7_tags = static function ( $tags ) {
		return array_map(
			static fn ( $tag ) => array( 'type' => $tag->type, 'basetype' => $tag->basetype, 'name' => $tag->name ),
			array_values( $tags )
		);
	};
	$cf7_form = static function ( $form ) use ( $cf7_tags ) {
		return array( 'id' => $form->id(), 'title' => $form->title(), 'locale' => $form->locale(), 'form_tags' => $cf7_tags( $form->scan_form_tags() ) );
	};
	// A form as the port hands it to the admin's hooks: as above, its tags
	// scanned from its template as it stands, with its properties.
	$cf7_admin = static function ( $form ) use ( $cf7_tags ) {
		$tags = WPCF7_FormTagsManager::get_instance()->scan( $form->prop( 'form' ) );
		return array( 'id' => $form->id(), 'title' => $form->title(), 'locale' => $form->locale(), 'form_tags' => $cf7_tags( $tags ), 'properties' => $form->get_properties() );
	};
	$cf7_asked = static function () {
		$submission = WPCF7_Submission::get_instance();
		return $submission ? (string) $submission->get_posted_data( 'your-subject' ) : '';
	};
	add_filter(
		'wpcf7_validate',
		function ( $result, $tags ) use ( $cf7_log, $cf7_tags, $cf7_asked ) {
			$cf7_log( 'wpcf7_validate', (object) $result->get_invalid_fields(), $cf7_tags( $tags ) );
			if ( 'addon-invalid' === $cf7_asked() ) {
				$result->invalidate( 'your-message', 'Add-on: tell us more.' );
				$result->invalidate( ' your-message ', 'Add-on: twice.' );
				$result->invalidate( '', 'Add-on: no name, so the first field.' );
				$result->invalidate( 'your-name', 'Add-on: a name.' );
				$result->invalidate( 'nope', 'Add-on: no such field.' );
			} elseif ( 'addon-valid' === $cf7_asked() ) {
				return new WPCF7_Validation();
			}
			return $result;
		},
		10,
		2
	);
	add_filter(
		'wpcf7_skip_mail',
		function ( $skip, $form ) use ( $cf7_log, $cf7_form, $cf7_asked ) {
			$cf7_log( 'wpcf7_skip_mail', $skip, $cf7_form( $form ) );
			$asked = $cf7_asked();
			return 'addon-skip' === $asked ? true : ( 'addon-send' === $asked ? false : $skip );
		},
		10,
		2
	);
	// The submission as the port hands it to wpcf7_mail_sent, wpcf7_mail_failed and wpcf7_submission_result.
	$cf7_submission = static function () {
		$submission = WPCF7_Submission::get_instance();
		$names = array( '_remote_ip', '_user_agent', '_invalid_fields', '_contact_form_title', '_site_title', '_site_description', '_site_url', '_site_domain', '_site_admin_email', '_post_id', '_post_name', '_post_title', '_post_url', '_post_author', '_post_author_email', '_user_login', '_user_email', '_user_url', '_user_first_name', '_user_last_name', '_user_nickname', '_user_display_name' );
		$tags = array();
		foreach ( $names as $name ) {
			$tags[ $name ] = (string) apply_filters( 'wpcf7_special_mail_tags', '', $name, false, new WPCF7_MailTag( "[$name]", $name, '' ) );
		}
		$crossing = array(
			'posted_data' => (object) $submission->get_posted_data(),
			'uploaded_files' => (object) $submission->uploaded_files(),
			'posted_data_hash' => $submission->get_posted_data_hash(),
			'status' => $submission->get_status(),
			'response' => $submission->get_response(),
			'special_mail_tags' => $tags,
		);
		if ( 'mail_sent' === $submission->get_status() ) {
			$crossing['messages'] = array( 'mail_sent_ng' => $submission->get_contact_form()->message( 'mail_sent_ng' ) );
		}
		return $crossing;
	};
	foreach ( array( 'wpcf7_mail_sent', 'wpcf7_mail_failed' ) as $cf7_hook ) {
		add_action(
			$cf7_hook,
			function ( $form ) use ( $cf7_log, $cf7_form, $cf7_submission, $cf7_hook ) {
				$cf7_log( $cf7_hook, $cf7_form( $form ), $cf7_submission() );
			}
		);
	}
	// Its status and response only: a refused submission's hash is not shown.
	add_filter(
		'wpcf7_submission_result',
		function ( $result, $submission ) use ( $cf7_log, $cf7_asked ) {
			$cf7_log( 'wpcf7_submission_result', $result, array( 'status' => $submission->get_status(), 'response' => $submission->get_response() ) );
			if ( 'addon-result' === $cf7_asked() ) {
				$result = array( 'contact_form_id' => 0, 'addon' => 1, 'status' => 'mail_failed', 'demo_mode' => false ) + $result;
				$result['message'] = 'Add-on: the webhook failed.';
			}
			return $result;
		},
		10,
		2
	);
	add_action(
		'wpcf7_submit',
		function ( $form, $result ) use ( $cf7_log, $cf7_form ) {
			$cf7_log( 'wpcf7_submit', $cf7_form( $form ), $result );
		},
		10,
		2
	);
	add_filter(
		'wpcf7_feedback_response',
		function ( $response, $result ) use ( $cf7_log, $cf7_asked ) {
			$cf7_log( 'wpcf7_feedback_response', $response, $result );
			if ( str_starts_with( $cf7_asked(), 'addon-' ) ) {
				$response['addon'] = array( 'seen' => $cf7_asked() );
			}
			return $response;
		},
		10,
		2
	);
	add_filter(
		'wpcf7_contact_form_properties',
		function ( $properties, $form ) use ( $cf7_log, $cf7_tags ) {
			// Scanned here without scan_form_tags(), which would keep the tags of the form before this filter.
			$tags = WPCF7_FormTagsManager::get_instance()->scan( $form->prop( 'form' ) );
			$cf7_log( 'wpcf7_contact_form_properties', $properties, array( 'id' => $form->id(), 'title' => $form->title(), 'locale' => $form->locale(), 'form_tags' => $cf7_tags( $tags ) ) );
			if ( 'Golden addon' === $form->title() ) {
				$properties['form'] .= "\n[text extra]";
				$properties['mail']['body'] .= "\nExtra: [extra]";
				$properties['messages']['mail_sent_ok'] = 'Add-on: sent.';
			}
			return $properties;
		},
		10,
		2
	);
	add_filter(
		'wpcf7_form_hidden_fields',
		function ( $fields ) use ( $cf7_log ) {
			$cf7_log( 'wpcf7_form_hidden_fields', $fields );
			$form = wpcf7_get_current_contact_form();
			if ( $form && 'Golden addon' === $form->title() ) {
				$fields += array(
					'_addon' => ' x ',
					'_wpcf7' => 'kept out',
					'_addon_on' => true,
					'_addon_off' => false,
					'_addon_num' => 7,
					'_addon_list' => array( 'a' ),
					'_addon_null' => null,
				);
			}
			return $fields;
		}
	);
	add_filter(
		'wpcf7_mail_tag_replaced',
		function ( $replaced, $submitted, $html, $mail_tag ) use ( $cf7_log, $cf7_asked ) {
			$cf7_log( 'wpcf7_mail_tag_replaced', $replaced, $submitted, $html, array( 'tag_name' => $mail_tag->tag_name(), 'field_name' => $mail_tag->field_name() ) );
			if ( 'addon-blank' === $cf7_asked() && 'your-name' === $mail_tag->field_name() ) {
				return '';
			}
			if ( 'addon-blank' === $cf7_asked() && '_site_title' === $mail_tag->tag_name() ) {
				return ' Add-on site ';
			}
			return $replaced;
		},
		10,
		4
	);
	$cf7_panel = static function ( $form ) {
		echo '<div class="addon-panel" data-form=\'' . esc_attr( (string) $form->id() ) . "'>\n<h2>Add-on &amp; " . esc_html( $form->title() ) . "</h2>\n<input type=checkbox name=\"addon-field\" value=\"1\" checked>\n<textarea name=\"addon-text\">" . esc_textarea( "a'b \"q\"\r\n<b> & \x00\x01" ) . "</textarea><br>\n<span style=\"color: red;\" onclick=\"x()\">x</span></div>";
	};
	add_filter(
		'wpcf7_editor_panels',
		function ( $panels ) use ( $cf7_log, $cf7_panel ) {
			$cf7_log( 'wpcf7_editor_panels', array_map( static fn ( $panel ) => array( 'title' => $panel['title'], 'callback' => $panel['callback'] ), $panels ) );
			$panels['addon-panel'] = array( 'title' => 'Add-on <b>&</b>', 'callback' => $cf7_panel );
			$panels['9 not a name'] = array( 'title' => 'Dropped', 'callback' => $cf7_panel );
			$panels['addon-missing'] = array( 'title' => 'No callback', 'callback' => 'cf7_golden_no_such_function' );
			return $panels;
		}
	);
	// Form-tag generators, added after Contact Form 7's: one of its own,
	// Contact Form 7's email field's under another title, one whose ID is
	// trimmed and one whose ID is no name.
	$cf7_generator = static function ( $form, $options ) {
		echo "<header class=\"description-box\">\n\t<h3>Add-on &amp; " . esc_html( $form->title() ) . "</h3>\n</header>\n<div class=\"control-box\">\n\t<input type=\"text\" data-tag-part=\"name\" aria-label=\"" . esc_attr( $options['content'] ) . "\" onclick=\"x()\" />\n</div>\n<footer class=\"insert-box\"><input type=\"text\" data-tag-part=\"tag\" readonly /></footer>\n";
	};
	add_action(
		'wpcf7_admin_init',
		function () use ( $cf7_generator ) {
			$generators = WPCF7_TagGenerator::get_instance();
			$generators->add( 'addon-gen', 'Add-on <b>&</b>', $cf7_generator, array( 'version' => '2' ) );
			$generators->add( 'email', 'Email <i>', 'wpcf7_tag_generator_text', array( 'version' => '2' ) );
			$generators->add( ' addon-trimmed ', 'Trimmed', $cf7_generator, array( 'version' => '2' ) );
			$generators->add( '9 not a name', 'Dropped', $cf7_generator, array( 'version' => '2' ) );
		},
		600,
		0
	);
	add_action(
		'wpcf7_admin_footer',
		function ( $post ) use ( $cf7_log, $cf7_admin ) {
			$cf7_log( 'wpcf7_admin_footer', $cf7_admin( $post ) );
			echo '<div id="addon-footer" data-title="' . esc_attr( $post->title() ) . '"></div>';
		}
	);
	add_filter(
		'wpcf7_copy',
		function ( $new, $original ) use ( $cf7_log, $cf7_admin ) {
			$cf7_log( 'wpcf7_copy', $cf7_admin( $new ), $cf7_admin( $original ) );
			$props = $new->get_properties();
			$props['messages']['addon_copied'] = $original->id();
			$props['addon_unknown'] = 'kept out';
			$new->set_properties( $props );
			return $new;
		},
		10,
		2
	);
	foreach ( array( 'wpcf7_after_create', 'wpcf7_after_update', 'wpcf7_after_save' ) as $cf7_hook ) {
		add_action(
			$cf7_hook,
			function ( $form ) use ( $cf7_log, $cf7_admin, $cf7_hook ) {
				$cf7_log( $cf7_hook, $cf7_admin( $form ) );
			}
		);
	}
	add_filter(
		'wpcf7_mail_components',
		function ( $components, $form, $mail ) use ( $cf7_log, $cf7_form, $cf7_asked ) {
			$cf7_log( 'wpcf7_mail_components', $components, $cf7_form( $form ), array( 'name' => $mail->name() ) );
			if ( 'addon-components' === $cf7_asked() ) {
				$components['subject'] = '[Add-on] ' . $components['subject'];
				$components['body'] .= "\n-- add-on";
				$components['additional_headers'] .= "\nX-Addon: yes";
			}
			return $components;
		},
		10,
		3
	);
	// Form-tag types of its own, after Contact Form 7's: a type naming
	// one of Contact Form 7's is left out, a type's name is sanitized, the
	// first of a name wins and `true` stands for `name-attr`. Each prints
	// the form-tag as JSON and its validation error.
	$cf7_tag = static function ( $tag ) {
		return array(
			'type' => $tag->type,
			'basetype' => $tag->basetype,
			'name' => $tag->name,
			'options' => $tag->options,
			'raw_values' => $tag->raw_values,
			'values' => $tag->values,
			'labels' => $tag->labels,
			'attr' => $tag->attr,
			'content' => $tag->content,
		);
	};
	$cf7_handler = static function ( $tag ) use ( $cf7_tag ) {
		$tag_json = wp_json_encode( $cf7_tag( $tag ), JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
		return '<span class="golden" data-tag="' . esc_attr( $tag_json ) . '">' . wpcf7_get_validation_error( $tag->name ) . '</span>';
	};
	add_action(
		'wpcf7_init',
		function () use ( $cf7_handler ) {
			wpcf7_add_form_tag( array( 'golden', 'golden*' ), $cf7_handler, array( 'name-attr' => true ) );
			wpcf7_add_form_tag( 'golden_list', $cf7_handler, array( 'name-attr' => true, 'selectable-values' => true ) );
			wpcf7_add_form_tag( 'golden_note', $cf7_handler, array( 'name-attr' => true, 'not-for-mail' => true ) );
			wpcf7_add_form_tag( 'golden_block', $cf7_handler, array( 'display-block' => true, 'name-attr' => 0 ) );
			wpcf7_add_form_tag( 'golden_one', $cf7_handler, array( 'singular' => 1 ) );
			wpcf7_add_form_tag( 'Golden Odd!', $cf7_handler, true );
			wpcf7_add_form_tag( 'golden_odd', $cf7_handler, array() );
			wpcf7_add_form_tag( 'text', $cf7_handler, array() );
		},
		11,
		0
	);
	$cf7_types = static function () {
		$form = WPCF7_ContactForm::get_current();
		return $form && 'Golden types' === $form->title();
	};
	$cf7_field = static function ( $name ) {
		$submission = WPCF7_Submission::get_instance();
		return $submission ? $submission->get_posted_data( $name ) : null;
	};
	foreach ( array( 'golden', 'golden*' ) as $cf7_type ) {
		add_filter(
			"wpcf7_validate_$cf7_type",
			function ( $result, $tag ) use ( $cf7_log, $cf7_tag, $cf7_field, $cf7_type ) {
				$cf7_log( "wpcf7_validate_$cf7_type", (object) $result->get_invalid_fields(), $cf7_tag( $tag ) );
				$value = (string) $cf7_field( $tag->name );
				if ( 'bad' === $value ) {
					$result->invalidate( $tag, 'Golden: not that.' );
				} elseif ( '' === $value && 'golden*' === $tag->type ) {
					$result->invalidate( $tag, 'Golden: required.' );
				}
				return $result;
			},
			10,
			2
		);
	}
	add_filter(
		'wpcf7_posted_data',
		function ( $data ) use ( $cf7_log, $cf7_types ) {
			if ( ! $cf7_types() ) {
				return $data;
			}
			$cf7_log( 'wpcf7_posted_data', (object) $data );
			if ( isset( $data['g'] ) && 'change' === $data['g'] ) {
				$data['g'] = 'changed';
				$data['added'] = 'by the add-on';
			}
			return $data;
		}
	);
	add_filter(
		'wpcf7_spam',
		function ( $spam, $submission ) use ( $cf7_log, $cf7_types ) {
			if ( ! $cf7_types() ) {
				return $spam;
			}
			$cf7_log( 'wpcf7_spam', $spam, $submission->get_status(), $submission->get_spam_log() );
			$g = $submission->get_posted_data( 'g' );
			return 'spam' === $g ? true : ( 'ham' === $g ? false : $spam );
		},
		10,
		2
	);
}

// The answers of the verify services' test server, by service and token:
// status (0 for a request that fails) and body.
function cf7_golden_verify_answers() {
	$recaptcha = static fn ( $score ) => wp_json_encode( array( 'success' => true, 'challenge_ts' => '2026-12-31T00:00:00Z', 'hostname' => 'wp.test', 'score' => $score, 'action' => 'contactform' ) );
	return array(
		'recaptcha' => array(
			'pass' => array( 200, $recaptcha( 0.9 ) ),
			'low' => array( 200, $recaptcha( 0.1 ) ),
			'equal' => array( 200, $recaptcha( 0.5 ) ),
			'strscore' => array( 200, $recaptcha( '0.7' ) ),
			'noscore' => array( 200, '{"success":true}' ),
			'http-500' => array( 500, '{"success":true,"score":0.9}' ),
			'wp-error' => array( 0, '' ),
			'bad-json' => array( 200, '<html>not json</html>' ),
		),
		'turnstile' => array(
			'pass' => array( 200, '{"success":true,"challenge_ts":"2026-12-31T00:00:00Z","hostname":"wp.test","error-codes":[],"action":"","cdata":""}' ),
			'low' => array( 200, '{"success":false,"error-codes":["invalid-input-response"]}' ),
			'strsuccess' => array( 200, '{"success":"false"}' ),
			'http-500' => array( 500, '{"success":true}' ),
			'wp-error' => array( 0, '' ),
		),
	);
}

add_filter(
	'pre_http_request',
	function ( $pre, $args, $url ) {
		$services = array(
			'https://www.google.com/recaptcha/api/siteverify' => 'recaptcha',
			'https://challenges.cloudflare.com/turnstile/v0/siteverify' => 'turnstile',
		);
		if ( ! isset( $services[ $url ] ) ) {
			return $pre;
		}
		$service = $services[ $url ];
		$body = $args['body'];
		$token = is_array( $body ) && is_string( $body['response'] ?? null ) ? $body['response'] : '';
		list( $status, $answer ) = cf7_golden_verify_answers()[ $service ][ $token ] ?? array( 200, '{"success":false}' );
		if ( is_dir( '/tmp/cf7-golden' ) ) {
			$entry = array(
				'url' => $url,
				'method' => $args['method'],
				'timeout' => $args['timeout'],
				'body' => is_array( $body ) ? http_build_query( $body, '', '&' ) : $body,
				'status' => $status,
				'answer' => $answer,
			);
			file_put_contents( '/tmp/cf7-golden/verify.log', wp_json_encode( $entry, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) . "\n", FILE_APPEND );
		}
		if ( 0 === $status ) {
			return new WP_Error( 'http_request_failed', 'The test server refused the request.' );
		}
		return array(
			'headers' => array( 'content-type' => 'application/json' ),
			'body' => $answer,
			'response' => array( 'code' => $status, 'message' => get_status_header_desc( $status ) ),
			'cookies' => array(),
			'filename' => null,
		);
	},
	10,
	3
);

// The services' add-on, on the forms titled "Golden services ...": it logs
// what reaches `wpcf7_spam` after the services' checks, and the verify
// filters, and changes the threshold or the answer when `your-subject` asks.
if ( is_dir( '/tmp/cf7-golden' ) && 'cli' !== PHP_SAPI ) {
	$cf7_services_log = static function ( ...$entry ) {
		file_put_contents( '/tmp/cf7-golden/hooks.log', wp_json_encode( $entry, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) . "\n", FILE_APPEND );
	};
	$cf7_services_form = static function () {
		$form = WPCF7_ContactForm::get_current();
		return $form && str_starts_with( $form->title(), 'Golden services' );
	};
	$cf7_services_asked = static function () {
		$submission = WPCF7_Submission::get_instance();
		return $submission ? (string) $submission->get_posted_data( 'your-subject' ) : '';
	};
	add_filter(
		'wpcf7_spam',
		function ( $spam, $submission ) use ( $cf7_services_log, $cf7_services_form ) {
			if ( $cf7_services_form() ) {
				$cf7_services_log( 'wpcf7_spam', $spam, $submission->get_spam_log() );
			}
			return $spam;
		},
		10,
		2
	);
	add_filter(
		'wpcf7_recaptcha_threshold',
		function ( $threshold ) use ( $cf7_services_log, $cf7_services_form, $cf7_services_asked ) {
			if ( ! $cf7_services_form() ) {
				return $threshold;
			}
			$cf7_services_log( 'wpcf7_recaptcha_threshold', $threshold );
			return 'addon-threshold' === $cf7_services_asked() ? 0.95 : $threshold;
		}
	);
	add_filter(
		'wpcf7_recaptcha_verify_response',
		function ( $is_human, $response ) use ( $cf7_services_log, $cf7_services_form, $cf7_services_asked ) {
			if ( ! $cf7_services_form() ) {
				return $is_human;
			}
			$cf7_services_log( 'wpcf7_recaptcha_verify_response', $is_human, $response );
			return 'addon-human' === $cf7_services_asked() ? true : $is_human;
		},
		10,
		2
	);
}
