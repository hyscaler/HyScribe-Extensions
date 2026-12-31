<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records what Contact Form CFDB7 1.4.5 does, as TSV rows on standard
// output, in the oracle with oracle.php active. golden.sh runs it once per
// mode, each in a PHP process of its own, as the plugin keeps singletons:
//   setup         activates the plugin and adds the run's forms and entries
//   save <n>      submits save case n through Contact Form 7 and prints the row
//   page <n>      runs admin case n as admin.php runs the plugin's page
//   csv <n>       prints the CSV of export case n as the plugin sends it
//   batches       adds the batch forms and their generated entries
//   bcsv <n>      prints the CSV of batch export case n
//   bpage <n>     prints the page of batch admin case n
// Rows (text fields hex): `delta`, the SQL its activation gives dbDelta();
// `option`, `cap`; `form`, a form: ID, title, its form-tag names as JSON;
// `entry`, a stored row: form_id, form_post_id, form_value, form_date;
// `links`, the plugin's action links; `field`, what a settings field
// prints with the option at a value; `sanitize`, the delimiter kept;
// `save`, `page` and `csv`, see each function. Nonces print as
// %nonce:<action>%.

ini_set( 'display_errors', '0' );
define( 'WP_ADMIN', true );
$_SERVER['HTTP_HOST'] = 'example.test';

const FE_FORMS = 7001;

function fe_hex( $text ) {
	return bin2hex( (string) $text );
}

function fe_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

function fe_row( ...$columns ) {
	echo implode( "\t", $columns ), "\n";
}

function fe_mask( $text ) {
	foreach ( array( 'bulk-contact_forms', 'bulk-toplevel_page_cfdb7-list', 'dnonce', 'cfdb7_settings-options' ) as $action ) {
		$text = str_replace( wp_create_nonce( $action ), '%nonce:' . $action . '%', $text );
	}
	return $text;
}

// The request of a case, set before WordPress loads, as a request's are.
$mode  = $argv[1] ?? 'setup';
$index = (int) ( $argv[2] ?? 0 );

function fe_page_cases() {
	$f = FE_FORMS;
	return array(
		array( 'forms', 'page=cfdb7-list.php' ),
		array( 'forms-paged', 'page=cfdb7-list.php&paged=2' ),
		array( 'entries', "page=cfdb7-list.php&fid=$f" ),
		array( 'entries-paged', "page=cfdb7-list.php&fid=$f&paged=2" ),
		array( 'entries-date-asc', "page=cfdb7-list.php&fid=$f&orderby=form-date&order=asc" ),
		array( 'entries-date-desc', "page=cfdb7-list.php&fid=$f&orderby=form-date&order=desc" ),
		array( 'entries-search', "page=cfdb7-list.php&fid=$f&s=NAME+7" ),
		array( 'entries-search-none', "page=cfdb7-list.php&fid=$f&s=nothing+here" ),
		array( 'entries-crafted', 'page=cfdb7-list.php&fid=' . ( $f + 1 ) ),
		array( 'entries-crafted-underscore', 'page=cfdb7-list.php&fid=' . ( $f + 1 ), null, 'underscore' ),
		array( 'entries-crafted-columns', 'page=cfdb7-list.php&fid=' . ( $f + 1 ), null, 'columns' ),
		array( 'entries-crafted-bulk-filter', 'page=cfdb7-list.php&fid=' . ( $f + 1 ), null, 'bulk' ),
		array( 'entries-empty', 'page=cfdb7-list.php&fid=' . ( $f + 3 ) ),
		array( 'entries-missing-form', 'page=cfdb7-list.php&fid=999999' ),
		array( 'details', 'page=cfdb7-list.php&fid=' . ( $f + 1 ) . '&ufid=106' ),
		array( 'details-read', 'page=cfdb7-list.php&fid=' . ( $f + 1 ) . '&ufid=107' ),
		array( 'details-underscore', 'page=cfdb7-list.php&fid=' . ( $f + 1 ) . '&ufid=106', null, 'underscore' ),
		array( 'details-other-form', "page=cfdb7-list.php&fid=$f&ufid=106" ),
		array( 'details-generated', "page=cfdb7-list.php&fid=$f&ufid=5" ),
		array( 'bulk-read', 'page=cfdb7-list.php&fid=' . ( $f + 1 ), array( 'action' => 'read', 'contact_form' => array( '106', '108' ), '_wpnonce' => '%nonce:bulk-contact_forms%' ) ),
		array( 'bulk-unread', 'page=cfdb7-list.php&fid=' . ( $f + 1 ), array( 'action' => '-1', 'action2' => 'unread', 'contact_form' => array( '107' ), '_wpnonce' => '%nonce:bulk-contact_forms%' ) ),
		array( 'bulk-delete', 'page=cfdb7-list.php&fid=' . ( $f + 1 ), array( 'action' => 'delete', 'contact_form' => array( '106', '109' ), '_wpnonce' => '%nonce:bulk-contact_forms%' ) ),
		array( 'bulk-bad-nonce', 'page=cfdb7-list.php&fid=' . ( $f + 1 ), array( 'action' => 'delete', 'contact_form' => array( '106' ), '_wpnonce' => 'bad' ) ),
		array( 'bulk-none', 'page=cfdb7-list.php&fid=' . ( $f + 1 ), array( 'action' => '-1', 'contact_form' => array( '106' ), '_wpnonce' => '%nonce:bulk-contact_forms%' ) ),
	);
}

function fe_csv_cases() {
	$f = FE_FORMS;
	return array(
		array( 'generated', $f ),
		array( 'crafted', $f + 1 ),
		array( 'crafted-semicolon', $f + 1, 'semicolon' ),
		array( 'crafted-filtered', $f + 1, 'filter' ),
		array( 'crafted-underscore', $f + 1, 'underscore' ),
		array( 'thousand', $f + 2 ),
		array( 'empty', $f + 3 ),
	);
}

// The batch forms, after every other case: kind, title and entries, made
// by fe_batch_value() and fe_batch_date(), which the Rust tests mirror.
const FE_BATCH_FORMS   = 7101;
const FE_BATCH_ENTRIES = 100001;

function fe_batch_forms() {
	return array(
		array( 'mixed', 'Mixed fields', 40 ),
		array( 'boundary', 'Batch boundary', 2345 ),
		array( 'large', 'Large form', 20000 ),
	);
}

function fe_w( $n ) {
	$words = array( 'alpha', 'beta', 'Zoë', '日本', '✓ ok', 'a,b', 'x;y', 'p|q', "tab\tin", '"quoted"', "line\nbreak", "cr\rhere", ' lead', '=1+1', '+plus', '-minus', '@at', ';semi', '&quot;ent&quot;', '&#039;s&#039;', 'a&#047;b', 'c&#092;d', '' );
	return $words[ $n % count( $words ) ];
}

function fe_batch_value( $kind, $i, $n ) {
	if ( 'mixed' === $kind ) {
		if ( $i === $n ) {
			return array( 'cfdb7_status' => 'unread', 'your-name' => fe_w( $i ), 'your-email' => "p$i@example.test", 'notes' => fe_w( $i + 1 ), 'choices' => array( fe_w( $i + 2 ), fe_w( $i + 3 ) ), '_hidden' => 'underscore', 'your-file-1cfdb7_file' => "f$i.pdf", 7 => $i );
		}
		$v = array();
		if ( 3 !== $i % 7 ) {
			$v['cfdb7_status'] = $i % 2 ? 'unread' : 'read';
		}
		switch ( $i % 4 ) {
			case 0:
				$v['your-name']  = fe_w( $i );
				$v['your-email'] = "p$i@example.test";
				break;
			case 1:
				$v['your-email'] = "p$i@example.test";
				$v['your-name']  = fe_w( $i + 3 );
				break;
			case 2:
				$v['notes'] = fe_w( $i ) . ' ' . fe_w( $i + 5 );
				break;
			default:
				$v['extra']     = 'not in newest';
				$v['your-name'] = fe_w( $i + 1 );
		}
		if ( 0 === $i % 3 ) {
			$v['choices'] = array( fe_w( $i ), fe_w( $i + 2 ) );
		}
		if ( 0 === $i % 5 ) {
			$v['_hidden'] = "underscore $i";
		}
		if ( 1 === $i % 6 ) {
			$v['your-file-1cfdb7_file'] = 1 === $i % 12 ? "f$i.pdf" : '';
		}
		if ( 0 === $i % 8 ) {
			$v[7] = $i;
		}
		if ( 0 === $i % 9 ) {
			$v['notes'] = fe_w( $i + 7 );
		}
		return $v;
	}
	if ( 'boundary' === $kind ) {
		if ( $i === $n ) {
			return array( 'cfdb7_status' => 'unread', 'a' => "a$i", 'b' => "b$i", 'c' => "c$i", 'd' => "d$i" );
		}
		$v = array( 'cfdb7_status' => 'unread' );
		if ( $i % 500 < 250 ) {
			$v['c'] = "c$i";
		}
		$v['a'] = "a$i";
		if ( 0 === $i % 3 ) {
			$v['b'] = "b, $i";
		}
		if ( 400 === $i % 1000 ) {
			$v['d'] = "d \"$i\"";
		}
		return $v;
	}
	return array(
		'cfdb7_status' => $i % 4 ? 'unread' : 'read',
		'your-name'    => "Person $i",
		'your-email'   => "person$i@example.test",
		'your-subject' => fe_w( $i ) . " subject $i",
		'your-message' => str_repeat( 'Message text ' . fe_w( $i * 3 ) . ', more words. ', 20 ),
	);
}

function fe_batch_date( $kind, $i ) {
	if ( 'mixed' === $kind ) {
		return sprintf( '2026-12-%02d %02d:00:00', 1 + $i % 28, $i % 24 );
	}
	if ( 'boundary' === $kind ) {
		return sprintf( '2026-11-%02d 12:00:00', 1 + intdiv( $i, 700 ) );
	}
	return sprintf( '2026-%02d-%02d %02d:00:00', 1 + intdiv( $i, 2000 ) % 12, 1 + intdiv( $i, 100 ) % 28, intdiv( $i, 10 ) % 24 );
}

function fe_bcsv_cases() {
	$f = FE_BATCH_FORMS;
	return array(
		array( 'mixed', $f ),
		array( 'mixed-semicolon', $f, 'semicolon' ),
		array( 'mixed-pipe', $f, 'pipe' ),
		array( 'mixed-tab', $f, 'tab' ),
		array( 'mixed-filtered', $f, 'filter' ),
		array( 'mixed-underscore', $f, 'underscore' ),
		array( 'boundary', $f + 1 ),
		array( 'boundary-tab', $f + 1, 'tab' ),
		array( 'large', $f + 2 ),
	);
}

function fe_bpage_cases() {
	$f = FE_BATCH_FORMS + 2;
	$b = FE_BATCH_FORMS + 1;
	return array(
		array( 'forms', 'page=cfdb7-list.php' ),
		array( 'forms-paged', 'page=cfdb7-list.php&paged=2' ),
		array( 'large-first', "page=cfdb7-list.php&fid=$f" ),
		array( 'large-middle', "page=cfdb7-list.php&fid=$f&paged=100" ),
		array( 'large-last', "page=cfdb7-list.php&fid=$f&paged=200" ),
		array( 'large-search', "page=cfdb7-list.php&fid=$f&s=Person+1999" ),
		array( 'large-search-paged', "page=cfdb7-list.php&fid=$f&s=beta&paged=3" ),
		array( 'large-date-asc', "page=cfdb7-list.php&fid=$f&orderby=form-date&order=asc" ),
		array( 'large-date-desc', "page=cfdb7-list.php&fid=$f&orderby=form-date&order=desc&paged=57" ),
		array( 'boundary-date-asc', "page=cfdb7-list.php&fid=$b&orderby=form-date&order=asc&paged=7" ),
		array( 'boundary-date-desc', "page=cfdb7-list.php&fid=$b&orderby=form-date&order=desc&paged=10" ),
	);
}

function fe_save_cases() {
	$f      = FE_FORMS;
	$person = array(
		'your-name'    => 'Ann "Q" O\'Neil',
		'your-email'   => 'ann@example.test',
		'your-subject' => 'Path a/b\\c',
		'your-message' => "Line one\nLine <b>two</b> &amp; 3",
		'more'         => 'not a field',
	);
	return array(
		array( 'default', $f, $person ),
		array( 'loose', $f, $person + array( '5' => 'five', 'g-recaptcha-response' => 'token', ' <i>odd</i> key ' => 'kept' ), array( 'strict' => false ) ),
		array( 'lists', $f + 1, array( 'your-name' => 'Bo', 'options' => array( 'A', 'C "c"' ), 'menu-1' => array( 'Two' ), 'terms' => '1', 'g-recaptcha-response' => 'token' ) ),
		array( 'not-allowed', $f, $person, array( 'not_allowed' => array( 'your-email' ) ) ),
		array( 'allowed', $f, $person, array( 'allowed' => array( 'your-name', 'more' ) ) ),
		array( 'before-save', $f, $person, array( 'before_save' => true ) ),
		array( 'file-key', $f, $person, array( 'files' => array( 'your-subject' ) ) ),
		array( 'empty', $f + 1, array( 'your-name' => '', 'terms' => '1' ) ),
	);
}

if ( 'page' === $mode || 'bpage' === $mode ) {
	$case = 'page' === $mode ? fe_page_cases()[ $index ] : fe_bpage_cases()[ $index ];
	parse_str( $case[1], $get );
	$_GET     = $get;
	$_POST    = $case[2] ?? array();
	$_REQUEST = array_merge( $_GET, $_POST );
	$_SERVER['REQUEST_METHOD'] = isset( $case[2] ) ? 'POST' : 'GET';
	$_SERVER['REQUEST_URI']    = '/wp-admin/admin.php?' . $case[1];
}

require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/admin.php';

function fe_variant( $variant ) {
	switch ( $variant ) {
		case 'underscore':
			add_filter( 'cfdb7_remove_underscore_data', '__return_false' );
			break;
		case 'columns':
			add_filter(
				'cfdb7_admin_subpage_columns',
				static function ( $columns, $fid ) {
					unset( $columns['menu-1'] );
					$columns['extra'] = 'Extra ' . $fid;
					return $columns;
				},
				10,
				2
			);
			break;
		case 'bulk':
			add_filter(
				'cfdb7_bulk_actions-toplevel_page_cfdb7-list',
				static function ( $actions ) {
					unset( $actions['read'] );
					$actions['archive'] = 'Archive <em>all</em>';
					return $actions;
				}
			);
			break;
		case 'semicolon':
			update_option( 'cfdb7_csv_delimiter', ';' );
			break;
		case 'pipe':
			update_option( 'cfdb7_csv_delimiter', '|' );
			break;
		case 'tab':
			update_option( 'cfdb7_csv_delimiter', "\t" );
			break;
		case 'filter':
			add_filter( 'cfdb7_csv_delimiter', static fn () => '|', 20 );
			break;
	}
}

function fe_entries() {
	global $wpdb;
	$rows = $wpdb->get_results( "SELECT * FROM {$wpdb->prefix}db7_forms ORDER BY form_id" );
	$out  = array();
	foreach ( $rows as $row ) {
		$out[] = array( $row->form_id, $row->form_post_id, fe_hex( $row->form_value ), $row->form_date );
	}
	return $out;
}

function fe_setup() {
	global $wpdb, $wp_roles;
	add_filter(
		'dbdelta_queries',
		static function ( $queries ) {
			fe_row( 'delta', fe_hex( fe_json( $queries ) ) );
			return $queries;
		}
	);
	wp_set_current_user( 1 );
	cfdb7_on_activate( false );
	fe_row( 'option', 'cfdb7_view_install_date', fe_hex( preg_replace( '/[0-9]/', '9', get_option( 'cfdb7_view_install_date' ) ) ) );
	fe_row( 'cap', 'activated', fe_json( get_role( 'administrator' )->has_cap( 'cfdb7_access' ) ) );
	get_role( 'editor' )->add_cap( 'cfdb7_access' );
	cfdb7_on_deactivate();
	$left = array();
	foreach ( wp_roles()->roles as $name => $role ) {
		if ( ! empty( $role['capabilities']['cfdb7_access'] ) ) {
			$left[] = $name;
		}
	}
	fe_row( 'cap', 'deactivated', fe_json( $left ) );
	cfdb7_on_activate( false );
	$wpdb->query( "ALTER TABLE $wpdb->posts AUTO_INCREMENT = " . FE_FORMS );
	$forms = array(
		array( 'Contact form 1', '<label> Your name [text* your-name] </label> <label> Your email [email* your-email] </label> <label> Subject [text* your-subject] </label> <label> Your message (optional) [textarea your-message] </label> [submit "Submit"]' ),
		array( "Partner's enquiry", '[text your-name] [checkbox options "A" "B" "C \"c\""] [select menu-1 multiple "One" "Two"] [acceptance terms] I agree [/acceptance] [text g-recaptcha-response] [submit]' ),
		array( 'Bulk import', '[text text] [submit]' ),
		array( 'No entries', '[text your-name] [submit]' ),
	);
	for ( $n = 5; $n <= 12; $n++ ) {
		$forms[] = array( "Form $n", '[text your-name] [submit]' );
	}
	foreach ( $forms as $at => $spec ) {
		$form = WPCF7_ContactForm::get_template( array( 'title' => $spec[0], 'locale' => 'en_US' ) );
		$form->set_properties( array( 'form' => $spec[1] ) );
		$id = $form->save();
		$wpdb->update( $wpdb->posts, array( 'post_date' => sprintf( '2026-10-%02d 09:00:00', $at + 1 ), 'post_date_gmt' => sprintf( '2026-10-%02d 09:00:00', $at + 1 ) ), array( 'ID' => $id ) );
		$names = array();
		foreach ( $form->scan_form_tags() as $tag ) {
			$names[] = $tag->name;
		}
		fe_row( 'form', $id, fe_hex( get_the_title( $id ) ), fe_json( $names ) );
	}
	$table = $wpdb->prefix . 'db7_forms';
	for ( $i = 1; $i <= 105; $i++ ) {
		$value = array(
			'cfdb7_status' => 0 === $i % 3 ? 'read' : 'unread',
			'your-name'    => "Name $i",
			'your-email'   => "n$i@example.test",
			'your-subject' => 7 === $i ? str_repeat( 'Long subject ', 15 ) : "Subject $i",
			'your-message' => 0 === $i % 5 ? "First\nsecond <b>x</b>" : '',
		);
		$hours = ( $i * 37 ) % 105;
		$wpdb->insert( $table, array( 'form_post_id' => FE_FORMS, 'form_value' => serialize( $value ), 'form_date' => gmdate( 'Y-m-d H:i:s', 1793520000 + $hours * 3600 ) ) );
	}
	$crafted = array(
		array(
			'cfdb7_status'            => 'unread',
			'_wpcf7_extra'            => 'hidden underscore',
			'your-name'               => '<b>Bold</b> & "quoted" \'single\'',
			'your-file-1cfdb7_file'   => '1793520000abc-your-file-1-doc.pdf',
			'options'                 => array( 'A', 'C "c"' ),
			5                         => 'five',
			'multi_line-text'         => "line one\nline two",
			'menu-1'                  => array( 'Two' ),
			'terms'                   => '1',
		),
		array(
			'cfdb7_status' => 'read',
			'your-name'    => '=SUM(1+1)',
			'options'      => array( '+plus', '-minus' ),
			'your-message' => str_repeat( 'é', 80 ),
			'menu-1'       => array( array( 'nested' ) ),
			'terms'        => '@at',
		),
		array(
			'your-name' => ';semi, colon "q" &quot;ent&quot; &#039;s&#039; a&#047;b c&#092;d',
			'number'    => 42,
			'flag'      => true,
			'terms'     => "-dash\nnext",
		),
		array(
			'cfdb7_status' => 'unread',
			'your-name'    => 'Zed',
			'your-file-1cfdb7_file' => '',
		),
	);
	foreach ( $crafted as $at => $value ) {
		$wpdb->insert( $table, array( 'form_post_id' => FE_FORMS + 1, 'form_value' => serialize( $value ), 'form_date' => sprintf( '2026-11-%02d 08:30:00', $at + 1 ) ) );
	}
	for ( $i = 1; $i <= 1001; $i++ ) {
		$wpdb->insert( $table, array( 'form_post_id' => FE_FORMS + 2, 'form_value' => serialize( array( 'cfdb7_status' => 'unread', 'text' => sprintf( 'r%04d', $i ) ) ), 'form_date' => '2026-11-20 00:00:00' ) );
	}
	foreach ( fe_entries() as $entry ) {
		fe_row( 'entry', ...$entry );
	}
	$links = array( 'deactivate' => '<a>Deactivate</a>', 0 => '<a>zero</a>', 'edit' => '<a>Edit</a>' );
	fe_row( 'links', fe_hex( fe_json( $links ) ), fe_hex( fe_json( apply_filters( 'plugin_action_links_contact-form-cfdb7/contact-form-cfdb-7.php', $links ) ) ) );
	$settings = CFDB7_Settings::getInstance();
	foreach ( array( null, ',', ';', '|', "\t", 'x' ) as $value ) {
		null === $value ? delete_option( 'cfdb7_csv_delimiter' ) : update_option( 'cfdb7_csv_delimiter', $value );
		ob_start();
		$settings->delimiter_field();
		fe_row( 'field', 'delimiter', fe_hex( fe_json( $value ) ), fe_hex( ob_get_clean() ) );
	}
	delete_option( 'cfdb7_csv_delimiter' );
	foreach ( array( 'entry_automation_field', 'pdf_export_field', 'csv_import_field' ) as $field ) {
		ob_start();
		$settings->$field();
		fe_row( 'field', $field, fe_hex( 'null' ), fe_hex( ob_get_clean() ) );
	}
	foreach ( array( ',', ';', '|', "\t", ' ', '', ',,', 'x' ) as $value ) {
		fe_row( 'sanitize', fe_hex( $value ), fe_hex( $settings->sanitize_delimiter( $value ) ) );
	}
}

// A save case: name, form, posted fields as JSON, filters as JSON, the
// fields of $_FILES, then the posted data the hook gave, the sanitized keys,
// the stored row's form_post_id, form_value and form_date, and what
// cfdb7_before_save and cfdb7_after_save_data were given.
function fe_save( $index ) {
	global $wpdb;
	list( $name, $form_id, $posted ) = fe_save_cases()[ $index ];
	$filters = fe_save_cases()[ $index ][3] ?? array();
	$table   = $wpdb->prefix . 'db7_forms';
	$seen    = array();
	if ( isset( $filters['strict'] ) ) {
		add_filter( 'cfdb7_strict_keys', '__return_false' );
	}
	if ( isset( $filters['not_allowed'] ) ) {
		add_filter( 'cfdb7_not_allowed_tags', static fn ( $tags ) => array_merge( $tags, $filters['not_allowed'] ) );
	}
	if ( isset( $filters['allowed'] ) ) {
		add_filter( 'cfdb7_allowed_tags', static fn () => $filters['allowed'] );
	}
	if ( isset( $filters['before_save'] ) ) {
		add_filter(
			'cfdb7_before_save_data',
			static function ( $data ) {
				unset( $data['your-email'] );
				$data['extra'] = 'added';
				$data['count'] = 3;
				return $data;
			}
		);
	}
	$_FILES = array();
	foreach ( $filters['files'] ?? array() as $field ) {
		$_FILES[ $field ] = array( 'name' => 'a.txt', 'type' => 'text/plain', 'tmp_name' => '', 'error' => 4, 'size' => 0 );
	}
	add_action(
		'wpcf7_before_send_mail',
		static function ( $form, &$abort, $submission ) use ( &$seen ) {
			$seen['posted'] = $submission->get_posted_data();
			$keys           = array();
			foreach ( array_keys( $seen['posted'] ) as $key ) {
				$keys[ $key ] = sanitize_text_field( $key );
			}
			$seen['keys'] = $keys;
		},
		9,
		3
	);
	add_action( 'cfdb7_before_save', static function ( $data ) use ( &$seen ) { $seen['before'] = $data; } );
	add_action( 'cfdb7_after_save_data', static function ( $id, $data ) use ( &$seen ) { $seen['after'] = array( $id, $data ); }, 10, 2 );
	add_filter( 'wpcf7_skip_spam_check', '__return_true' );
	$_POST = array_merge( array( '_wpcf7' => (string) $form_id, '_wpcf7_unit_tag' => 'wpcf7-f1-o1' ), $posted );
	wp_set_current_user( 0 );
	$wpdb->query( 'START TRANSACTION' );
	$form       = wpcf7_contact_form( $form_id );
	$submission = WPCF7_Submission::get_instance( $form, array( 'skip_mail' => true ) );
	$row        = $wpdb->get_row( "SELECT * FROM $table ORDER BY form_id DESC LIMIT 1" );
	fe_row(
		'save',
		$name,
		$form_id,
		fe_hex( fe_json( $posted ) ),
		fe_hex( fe_json( $filters ) ),
		$submission->get_status(),
		fe_hex( fe_json( $seen['posted'] ?? null ) ),
		fe_hex( fe_json( $seen['keys'] ?? null ) ),
		$row->form_post_id,
		fe_hex( $row->form_value ),
		$row->form_date,
		fe_hex( fe_json( $seen['before'] ?? null ) ),
		fe_hex( fe_json( array( (int) ( $seen['after'][0] ?? 0 ) === (int) $row->form_id, $seen['after'][1] ?? null ) ) )
	);
	$wpdb->query( 'ROLLBACK' );
}

class FE_Stop extends Exception {}

// An admin case: name, query, posted form as JSON, variant, then what the
// page printed (or the wp_die() it ended with, as JSON) and the entries of
// the form asked for after the case, as JSON. Rolled back.
function fe_page( $index ) {
	global $wpdb, $hook_suffix, $plugin_page, $pagenow;
	$case    = fe_page_cases()[ $index ];
	$variant = $case[3] ?? '';
	$wpdb->query( 'START TRANSACTION' );
	wp_set_current_user( 1 );
	fe_variant( $variant );
	if ( isset( $_POST['_wpnonce'] ) && '%nonce:bulk-contact_forms%' === $_POST['_wpnonce'] ) {
		$_POST['_wpnonce']    = wp_create_nonce( 'bulk-contact_forms' );
		$_REQUEST['_wpnonce'] = $_POST['_wpnonce'];
	}
	$pagenow     = 'admin.php';
	$plugin_page = 'cfdb7-list.php';
	$hook_suffix = 'toplevel_page_cfdb7-list';
	set_current_screen( $hook_suffix );
	add_filter(
		'wp_die_handler',
		static fn () => static function ( $message, $title, $args ) {
			$text = is_wp_error( $message ) ? $message->get_error_message() : $message;
			throw new FE_Stop( fe_json( array( 'die' => $text, 'title' => $title, 'status' => $args['response'] ?? 500 ) ) );
		}
	);
	ob_start();
	try {
		CFDB7_Wp_Main_Page::getInstance()->list_table_page();
		$out = ob_get_clean();
	} catch ( FE_Stop $stop ) {
		ob_end_clean();
		$out = $stop->getMessage();
	}
	$fid  = (int) ( $_GET['fid'] ?? 0 );
	$rows = array();
	foreach ( fe_entries() as $entry ) {
		if ( (int) $entry[1] === $fid && $fid !== FE_FORMS ) {
			$rows[] = $entry;
		}
	}
	$posted = $case[2] ?? null;
	fe_row( 'page', $case[0], fe_hex( $case[1] ), fe_hex( fe_json( $posted ) ), $variant, fe_hex( fe_mask( $out ) ), fe_hex( fe_json( $rows ) ) );
	$wpdb->query( 'ROLLBACK' );
}

// The batch forms and their entries, with fixed IDs: a `bform` row each.
function fe_batches() {
	global $wpdb;
	$wpdb->query( "ALTER TABLE $wpdb->posts AUTO_INCREMENT = " . FE_BATCH_FORMS );
	$table = $wpdb->prefix . 'db7_forms';
	$id    = FE_BATCH_ENTRIES;
	foreach ( fe_batch_forms() as $at => list( $kind, $title, $n ) ) {
		$form = WPCF7_ContactForm::get_template( array( 'title' => $title, 'locale' => 'en_US' ) );
		$form->set_properties( array( 'form' => '[text your-name] [submit]' ) );
		$fid = $form->save();
		$wpdb->update( $wpdb->posts, array( 'post_date' => sprintf( '2026-10-%02d 09:00:00', 20 + $at ), 'post_date_gmt' => sprintf( '2026-10-%02d 09:00:00', 20 + $at ) ), array( 'ID' => $fid ) );
		fe_row( 'bform', $fid, $kind, fe_hex( get_the_title( $fid ) ), $n, $id );
		for ( $i = 1; $i <= $n; $i++, $id++ ) {
			$wpdb->insert( $table, array( 'form_id' => $id, 'form_post_id' => $fid, 'form_value' => serialize( fe_batch_value( $kind, $i, $n ) ), 'form_date' => fe_batch_date( $kind, $i ) ) );
		}
	}
}

// A batch admin case: name, query and what the page printed.
function fe_bpage( $index ) {
	global $hook_suffix, $plugin_page, $pagenow;
	$case = fe_bpage_cases()[ $index ];
	wp_set_current_user( 1 );
	$pagenow     = 'admin.php';
	$plugin_page = 'cfdb7-list.php';
	$hook_suffix = 'toplevel_page_cfdb7-list';
	set_current_screen( $hook_suffix );
	ob_start();
	CFDB7_Wp_Main_Page::getInstance()->list_table_page();
	echo fe_mask( ob_get_clean() );
}

// An export case: the CSV as download_csv_file() prints it, or the
// wp_die() or fatal error it ends with.
function fe_csv( $index, $cases = null ) {
	$cases              = $cases ?? fe_csv_cases();
	list( $name, $fid ) = $cases[ $index ];
	$variant            = $cases[ $index ][2] ?? '';
	wp_set_current_user( 1 );
	delete_option( 'cfdb7_csv_delimiter' );
	fe_variant( $variant );
	$_REQUEST = array(
		'page'  => 'cfdb7-list.php',
		'fid'   => (string) $fid,
		'csv'   => 'true',
		'nonce' => wp_create_nonce( 'dnonce' ),
	);
	add_filter(
		'wp_die_handler',
		static fn () => static function ( $message ) {
			echo "\0die:", is_wp_error( $message ) ? $message->get_error_message() : $message;
			exit;
		}
	);
	register_shutdown_function(
		static function () {
			$error = error_get_last();
			if ( $error && in_array( $error['type'], array( E_ERROR, E_CORE_ERROR, E_COMPILE_ERROR ), true ) ) {
				echo "\0fatal";
			}
		}
	);
	$csv = new CFDB7_Export_CSV();
	$csv->download_csv_file();
}

switch ( $mode ) {
	case 'setup':
		fe_setup();
		break;
	case 'save':
		fe_save( $index );
		break;
	case 'page':
		fe_page( $index );
		break;
	case 'csv':
		fe_csv( $index );
		break;
	case 'count':
		fe_row( count( fe_save_cases() ), count( fe_page_cases() ), count( fe_csv_cases() ) );
		break;
	case 'batches':
		fe_batches();
		break;
	case 'bcsv':
		fe_csv( $index, fe_bcsv_cases() );
		break;
	case 'bpage':
		fe_bpage( $index );
		break;
	case 'bcount':
		fe_row( count( fe_bcsv_cases() ), count( fe_bpage_cases() ) );
		break;
}
