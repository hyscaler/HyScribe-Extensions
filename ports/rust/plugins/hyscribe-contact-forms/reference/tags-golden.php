<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The quiz, count, reflection, output and file form-tags, into
// tests/golden/tags.tsv, texts in hex: first the forms, saved for the run
// and deleted after, and the site's options as submit-golden.php writes
// them; then
// - `html`: each form's markup for a visitor, its unit tag's count set to
//   1, the quiz's random question (array_rand()) its first;
// - `quiz`: each quiz of the forms with each of its questions alone;
// - `hash`: wp_hash( $answer, 'wpcf7_quiz' ) of each canonical answer the
//   forms and the submissions use;
// - `canon`: wpcf7_canonicalize( $text, 'strip_separators=1' );
// - `accept`: wpcf7_acceptable_filetypes( $filetypes, 'attr' );
// - `mime`: wp_get_mime_types();
// - `filerule`: SWV's `file` and `maxfilesize` rules over files;
// - `feedback/schema` and `refill` as schema-golden.php requests them;
// - `case`: submissions to the feedback route over HTTP, multipart from
//   127.0.0.1 with files, as submit-golden.php sends them: the form, the
//   fields as JSON, $_FILES as PHP read it (as oracle.php logs it, each
//   temporary path `%tmp%`), the status, the answer, the mail and what
//   wp_hash() signed under `wpcf7_submission`.

$_SERVER['REQUEST_URI'] = '/sample-page/?a=1&b=2';
require '/var/www/html/wp-load.php';

use RockLobsterInc\FormDataTree\File;
use RockLobsterInc\FormDataTree\FormDataTree;

const MAIL_LOG = '/tmp/cf7-golden/mail.log';
const HASH_LOG = '/tmp/cf7-golden/hash.log';
const FILES_LOG = '/tmp/cf7-golden/files.log';
$json = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );

$mail = static fn ( $body ) => array(
	'subject' => 'Tags',
	'sender' => '[_site_title] <[_site_admin_email]>',
	'body' => $body,
	'recipient' => '[_site_admin_email]',
	'additional_headers' => '',
	'attachments' => '',
	'use_html' => 0,
	'exclude_blank' => 0,
);
$forms = array(
	'quizzes' => array( 'form' => "[quiz q \"What is 1+1?|2\" \"Capital of Japan?|Tokyo\" \"５＋５？|１０\"]\n[quiz r size:10 maxlength:5 minlength:2 id:qz class:c tabindex:3]\n[quiz s maxlength:2 minlength:5 \"Q &amp; <b>|A\"]\n[quiz]\n[submit]" ),
	'counts' => array( 'form' => "[textarea m maxlength:100 minlength:10]\n[count m]\n[count m down]\n[text t maxlength:5 minlength:9]\n[count t down id:ct class:big]\n[text u 10/40]\n[count u down]\n[count nothing down]\n[count]\n[textarea v]\n[count v down]" ),
	'reflections' => array( 'form' => "[text name]\n[reflection name]\n[reflection name \"Default <b>\" \"0\" \"\"]\n[reflection name class:r id:rf]\n[output name]\n[output name \"Out &amp;\" class:o id:op]\n[output]\n[reflection]" ),
	'uploads' => array( 'form' => "[file f]\n[file* g filetypes:jpg|png|.pdf limit:10kb size:20 id:fl class:c capture:user tabindex:2]\n[file h filetypes:audio/*|image/svg+xml|application/x-unknown|text/*|IMAGE/PNG capture:bogus]\n[file i filetypes:..doc. filetypes:txt limit:2mb capture:ENVIRONMENT]\n[file j limit:0 limit:5b]\n[file]" ),
	'quiz' => array(
		'form' => "[quiz q \"What is 2+3?|5\"]\n[quiz r \"Ｃａｐｉｔａｌ of France?|  Pa ris \"]\n[text t]\n[submit]",
		'mail' => $mail( 'T: [t] Q: [q]' ),
	),
	'quizdefault' => array( 'form' => "[quiz q]\n[submit]", 'mail' => $mail( 'Q: [q]' ) ),
	'files' => array(
		'form' => "[file f filetypes:jpg|png limit:10kb]\n[file* g filetypes:.pdf|image/*]\n[text t]\n[submit]",
		'mail' => $mail( 'F: [f] G: [g] T: [t]' ),
	),
	'fileopt' => array( 'form' => "[file f]\n[text t]\n[submit]", 'mail' => $mail( 'F: [f] T: [t]' ) ),
	'counted' => array(
		'form' => "[textarea m maxlength:20]\n[count m down]\n[text name]\n[reflection name]\n[output name]\n[submit]",
		'mail' => $mail( 'M: [m] N: [name]' ),
	),
);
$ids = array();
foreach ( $forms as $key => $properties ) {
	$contact_form = WPCF7_ContactForm::get_template( array( 'title' => "Golden $key", 'locale' => 'en_US' ) );
	$contact_form->set_properties( $properties );
	$ids[ $key ] = $contact_form->save();
	$form = wpcf7_contact_form( $ids[ $key ] );
	echo "form\t$key\t", $ids[ $key ], "\t", bin2hex( $json( array(
		'title' => $form->title(),
		'form' => $form->prop( 'form' ),
		'mail' => $form->prop( 'mail' ),
		'mail_2' => $form->prop( 'mail_2' ),
		'messages' => $form->prop( 'messages' ),
		'additional_settings' => $form->prop( 'additional_settings' ),
	) ) ), "\n";
}
foreach ( array( 'blogname', 'blogdescription', 'home', 'admin_email' ) as $option ) {
	echo "option\t$option\t", bin2hex( get_option( $option ) ), "\n";
}

$options = shortcode_atts( array( 'id' => '', 'title' => '', 'html_id' => '', 'html_name' => '', 'html_title' => '', 'html_class' => '', 'output' => 'form' ), array(), 'wpcf7' );
$answers = array( '2' );
foreach ( $ids as $key => $id ) {
	$contact_form = wpcf7_contact_form( $id );
	// The first quiz with questions draws its first one, as the port does
	// on the test host: a seed of the engine array_rand() uses that draws
	// 0 of their count.
	$first = $contact_form->scan_form_tags( array( 'type' => 'quiz' ) )[0] ?? null;
	$count = $first ? max( 1, count( $first->raw_values ) ) : 1;
	for ( $seed = 0; ; $seed++ ) {
		mt_srand( $seed );
		if ( 0 === array_rand( array_fill( 0, $count, 0 ) ) ) {
			break;
		}
	}
	mt_srand( $seed );
	$html = preg_replace( '/(wpcf7-f[0-9]+)-o[0-9]+/', '$1-o1', $contact_form->form_html( $options ) );
	echo "html\t$key\t$id\t", bin2hex( $contact_form->prop( 'form' ) ), "\t", bin2hex( $html ), "\n";
	foreach ( $contact_form->scan_form_tags( array( 'type' => 'quiz' ) ) as $tag ) {
		foreach ( $tag->raw_values as $n => $raw ) {
			$alone = clone $tag;
			$alone->pipes = new WPCF7_Pipes( array( $raw ) );
			echo "quiz\t", bin2hex( $contact_form->prop( 'form' ) ), "\t", bin2hex( $tag->name ), "\t$n\t", bin2hex( wpcf7_quiz_form_tag_handler( $alone ) ), "\n";
			$answers[] = $alone->pipes->collect_afters()[0];
		}
	}
}
$posted_answers = array( '5', '4', 'PARIS', 'Paris', '５', 'pa ris', ' 2 ', '' );
foreach ( array_unique( array_merge( $answers, $posted_answers ) ) as $answer ) {
	$canonical = wpcf7_canonicalize( $answer, array( 'strip_separators' => true ) );
	echo "hash\t", bin2hex( $canonical ), "\t", wp_hash( $canonical, 'wpcf7_quiz' ), "\n";
}
foreach ( array( '  Pa ris ', "ＡＢＣ\u{3000}ｄ", "Tokyo\t\n", '１０', 'ÉCOLE Ünï', 'a  b', 'Q &amp; <b>', '' ) as $text ) {
	echo "canon\t", bin2hex( $text ), "\t", bin2hex( wpcf7_canonicalize( $text, array( 'strip_separators' => true ) ) ), "\n";
}

$filetypes = array(
	array(),
	array( 'jpg|png' ),
	array( 'JPG,Png', 'gif', 'jpg' ),
	array( 'audio/*|image/svg+xml|application/x-unknown|text/*|IMAGE/PNG' ),
	array( '..doc.' ),
	array( 'x-foo/*|font/*|application/*' ),
	array( '0' ),
	array( 'image/*|video/mp4|application/pdf|application/vnd.ms-excel' ),
	array( '.' ),
	array( 'image/jpeg|text/plain|application/json|application/x-gzip' ),
);
foreach ( $filetypes as $types ) {
	echo "accept\t", bin2hex( $json( $types ) ), "\t", bin2hex( wpcf7_acceptable_filetypes( $types ?: false, 'attr' ) ), "\n";
}
echo "mime\t", bin2hex( $json( wp_get_mime_types() ) ), "\n";

$walk = new ReflectionMethod( File::class, 'walkToFindSelf' );
$file = static fn ( $name, $size = 10 ) => array( 'name' => $name, 'size' => $size, 'tmp_name' => '/tmp/x', 'error' => 0 );
$accepts = array(
	array( 'audio/*', 'video/*', 'image/*' ),
	array( '.jpg', '.png' ),
	array( 'application/pdf', 'text/*' ),
	array( 'image/svg+xml' ),
	array( '' ),
	array( 'application/x-unknown', '.tar.gz', '.TXT' ),
	array( 'application/*', 'font/*' ),
);
$names = array( 'a.jpg', 'A.JPEG', 'noext', 'a.tar.gz', 'x.svg', 's.mp4', 'doc.PDF', ' spaced.png ', 'a.', '.png', 'notes.txt', 'a.csv', 'f.woff2', 'app.zip' );
foreach ( $accepts as $accept ) {
	foreach ( $names as $name ) {
		$files = array( $file( $name ) );
		$tree = new FormDataTree( array( 'post' => array(), 'files' => array( 'f' => array_map( static fn ( $f ) => $walk->invoke( null, $f ), $files ) ) ) );
		$rule = wpcf7_swv_create_rule( 'file', array( 'field' => 'f', 'accept' => $accept, 'error' => 'x' ) );
		try {
			$valid = $rule->validate( $tree ) ? 1 : 0;
		} catch ( Exception $e ) {
			$valid = 0;
		}
		echo "filerule\tfile\t", bin2hex( $json( $accept ) ), "\t", bin2hex( $json( $files ) ), "\t$valid\n";
	}
}
$sizes = array(
	array( array( $file( 'a.jpg', 100 ) ), '100' ),
	array( array( $file( 'a.jpg', 101 ) ), '100' ),
	array( array( $file( 'a.jpg', 60 ), $file( 'b.jpg', 50 ) ), '100' ),
	array( array( $file( 'a.jpg', 0 ) ), '1' ),
	array( array( $file( 'a.jpg', 2 ) ), '1048576' ),
	array( array(), '0' ),
);
foreach ( $sizes as list( $files, $threshold ) ) {
	$tree = new FormDataTree( array( 'post' => array(), 'files' => array( 'f' => array_map( static fn ( $f ) => $walk->invoke( null, $f ), $files ) ) ) );
	$rule = wpcf7_swv_create_rule( 'maxfilesize', array( 'field' => 'f', 'threshold' => $threshold, 'error' => 'x' ) );
	try {
		$valid = $rule->validate( $tree ) ? 1 : 0;
	} catch ( Exception $e ) {
		$valid = 0;
	}
	echo "filerule\tmaxfilesize\t", bin2hex( $threshold ), "\t", bin2hex( $json( $files ) ), "\t$valid\n";
}

foreach ( array( 'feedback/schema', 'refill' ) as $route ) {
	foreach ( array( 'uploads', 'files', 'quiz', 'quizdefault', 'counted' ) as $key ) {
		$request = new WP_REST_Request( 'GET', "/contact-form-7/v1/contact-forms/{$ids[ $key ]}/$route" );
		$response = rest_do_request( $request );
		$data = rest_get_server()->response_to_data( $response, false );
		echo "$route\t$key\t", $response->get_status(), "\t", $json( $data ), "\n";
	}
}

// Multipart bodies as a browser sends them, a file part with no file
// chosen as an empty filename.
function cf7_golden_multipart( $fields, $files, $boundary ) {
	$body = '';
	foreach ( $fields as $name => $value ) {
		$body .= "--$boundary\r\nContent-Disposition: form-data; name=\"$name\"\r\n\r\n$value\r\n";
	}
	foreach ( $files as $name => list( $filename, $type, $data ) ) {
		$body .= "--$boundary\r\nContent-Disposition: form-data; name=\"$name\"; filename=\"$filename\"\r\nContent-Type: $type\r\n\r\n$data\r\n";
	}
	return "$body--$boundary--\r\n";
}
$hash = static fn ( $answer ) => wp_hash( wpcf7_canonicalize( $answer, array( 'strip_separators' => true ) ), 'wpcf7_quiz' );
$quiz = array( '_wpcf7_quiz_answer_q' => $hash( '5' ), '_wpcf7_quiz_answer_r' => $hash( 'Paris' ), 't' => 'x' );
$jpg = array( 'a.jpg', 'image/jpeg', "\xff\xd8\xff" . str_repeat( 'a', 97 ) );
$pdf = array( 'b.pdf', 'application/pdf', '%PDF-1.4 golden' );
$none = array( '', 'application/octet-stream', '' );
$cases = array(
	array( 'quiz', array( 'q' => '5', 'r' => 'PARIS' ) + $quiz, array() ),
	array( 'quiz', array( 'q' => '4', 'r' => 'Paris' ) + $quiz, array() ),
	array( 'quiz', array( 'q' => '5', 'r' => 'Paris', 't' => 'x', '_wpcf7_quiz_answer_r' => $quiz['_wpcf7_quiz_answer_r'] ), array() ),
	array( 'quiz', array( 'q' => '５', 'r' => 'pa ris' ) + $quiz, array() ),
	array( 'quizdefault', array( 'q' => ' 2 ', '_wpcf7_quiz_answer_q' => $hash( '2' ) ), array() ),
	array( 'quizdefault', array( 'q' => '', '_wpcf7_quiz_answer_q' => $hash( '2' ) ), array() ),
	array( 'files', array( 't' => 'x' ), array( 'f' => $jpg, 'g' => $pdf ) ),
	array( 'files', array( 't' => 'x' ), array( 'f' => $jpg ) ),
	array( 'files', array( 't' => 'x' ), array( 'f' => array( 'a.gif', 'image/gif', 'GIF89a' ), 'g' => $pdf ) ),
	array( 'files', array( 't' => 'x' ), array( 'f' => array( 'big.png', 'image/png', str_repeat( 'p', 11000 ) ), 'g' => array( 'b.png', 'image/png', 'png' ) ) ),
	array( 'files', array( 't' => 'x' ), array( 'f' => array( 'huge.jpg', 'image/jpeg', str_repeat( 'h', 3 * 1048576 ) ), 'g' => $pdf ) ),
	array( 'files', array( 't' => 'x' ), array( 'f' => $none, 'g' => array( 'B.JPG', 'image/jpeg', 'jpg' ) ) ),
	array( 'files', array( 't' => 'x' ), array( 'f' => $none, 'g' => $none ) ),
	array( 'files', array( 't' => 'x' ), array( 'f' => array( 'noext', 'text/plain', 'n' ), 'g' => $pdf ) ),
	array( 'fileopt', array( 't' => 'y' ), array( 'f' => $none ) ),
	array( 'fileopt', array( 't' => 'y' ), array() ),
	array( 'counted', array( 'm' => 'hello', 'name' => 'Ann' ), array() ),
	array( 'counted', array( 'm' => str_repeat( 'x', 21 ), 'name' => 'Ann' ), array() ),
);
@mkdir( dirname( MAIL_LOG ), 0777, true );
chmod( dirname( MAIL_LOG ), 0777 );
$boundary = '----golden0boundary';
foreach ( $cases as list( $key, $fields, $files ) ) {
	$id = $ids[ $key ];
	$post = array( '_wpcf7' => $id, '_wpcf7_version' => WPCF7_VERSION, '_wpcf7_locale' => 'en_US', '_wpcf7_unit_tag' => "wpcf7-f$id-o1", '_wpcf7_container_post' => '0', '_wpcf7_posted_data_hash' => '' ) + $fields;
	@unlink( MAIL_LOG );
	@unlink( HASH_LOG );
	@unlink( FILES_LOG );
	$curl = curl_init( "http://127.0.0.1/?rest_route=/contact-form-7/v1/contact-forms/$id/feedback" );
	curl_setopt_array(
		$curl,
		array(
			CURLOPT_POST => true,
			CURLOPT_POSTFIELDS => cf7_golden_multipart( $post, $files, $boundary ),
			CURLOPT_HTTPHEADER => array( "Content-Type: multipart/form-data; boundary=$boundary" ),
			CURLOPT_USERAGENT => 'Mozilla/5.0 (golden)',
			CURLOPT_RETURNTRANSFER => true,
		)
	);
	$body = curl_exec( $curl );
	$status = curl_getinfo( $curl, CURLINFO_RESPONSE_CODE );
	$answer = json_decode( $body, true );
	$mails = file_exists( MAIL_LOG ) ? array_map( 'json_decode', file( MAIL_LOG, FILE_IGNORE_NEW_LINES ) ) : array();
	$signed = file_exists( HASH_LOG ) ? array_map( 'json_decode', file( HASH_LOG, FILE_IGNORE_NEW_LINES ) ) : array();
	$seen = file_exists( FILES_LOG ) ? json_decode( file_get_contents( FILES_LOG ), true ) : array();
	foreach ( $seen as &$part ) {
		if ( '' !== $part['tmp_name'] ) {
			$part['tmp_name'] = '%tmp%';
		}
	}
	unset( $part );
	echo "case\t$key\t", bin2hex( $json( $post ) ), "\t", bin2hex( $json( (object) $seen ) ), "\t", $status, "\t",
		bin2hex( $json( $answer ) ), "\t", bin2hex( $json( $mails ) ), "\t", bin2hex( $json( $signed ) ), "\n";
}
@unlink( MAIL_LOG );
@unlink( HASH_LOG );
@unlink( FILES_LOG );
foreach ( $ids as $id ) {
	wp_delete_post( $id, true );
}
