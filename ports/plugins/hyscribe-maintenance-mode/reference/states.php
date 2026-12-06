<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Sets the option `mtnc-options` of Maintenance 4.33 to one named state and
// prints it as `wp_json_encode( get_option() )` writes it, the way the host
// hands it to the port. Run inside the oracle's container as www-data:
// `php states.php list` or `php states.php <state> [<ip>]`.

require '/var/www/html/wp-load.php';

$states = array(
	'off'        => array( 'status' => '0' ),
	'on'         => array( 'status' => '1' ),
	'on503'      => array( 'status' => '1', 'blockse' => '1' ),
	'nocache'    => array( 'status' => '1', 'no_cache_headers' => '' ),
	'seo'        => array(
		'status'         => '1',
		'title'          => '%sitetitle% - %sitetagline% "down" & <out>',
		'description'    => 'We\'re "back" soon & <b>better</b>',
		'analytics'      => 'UA-1234567-1',
		'favicon'        => 'http://127.0.0.1/icon.png?a=1&b=2',
		'social_preview' => 'http://127.0.0.1/preview.jpg',
	),
	'nologin'    => array( 'status' => '1', 'login_button' => '0', 'wplogin_button_tooltip' => 'Go <in> "now"' ),
	'password'   => array( 'status' => '1', 'password_button' => '1', 'login_button_tooltip' => 'Unlock & enter' ),
	'ips'        => array( 'status' => '1', 'ip_whitelist' => "10.9.9.9\n%ip%\n" ),
	'urls-white' => array( 'status' => '1', 'per_url_settings' => 'whitelist', 'per_url_enable_disable' => "/sample-page/\n/about/" ),
	'urls-black' => array( 'status' => '1', 'per_url_settings' => 'blacklist', 'per_url_enable_disable' => "/sample-page/" ),
	'se'         => array( 'status' => '1', 'excludese' => '1' ),
	'loginurl'   => array( 'status' => '1', 'custom_login_url' => 'secret-door' ),
	'locked'     => array( 'status' => '1', 'maintenance_password' => 'secret' ),
);

$themes = array(
	'default' => array(),
	'texts'   => array(
		'header' => '<span style="color:red">Down <em>for</em> work</span>',
		'content' => '<p class="a" id="b">Back soon &amp; <a href="https://example.test/a?b=1&c=2" target="_blank">link</a> <strong title="t">x</strong></p><ul><li>one</li><li style="margin:0 auto;position:fixed">two</li></ul><br /> a > b &copy; &nbsp; &bogus; & more',
		'custom_css' => "a > b{color:red}\r\n.x &amp; .y{margin:0}\r\n/* c */",
	),
	'hostile' => array(
		'header' => '<span style="color:red;background:url(javascript:alert(1))">Down <em>for</em> <script>alert(1)</script>work</span>',
		'content' => '<p onclick="x()">Back soon <a href="javascript:alert(1)" target="_blank">link</a></p><img src="http://127.0.0.1/a.png" alt="a" onerror="x()"> <unknown>t</unknown>',
	),
	'overlay-left'   => array( 'content_overlay' => '1', 'content_position' => 'left', 'content_width' => 700 ),
	'overlay-right'  => array( 'content_overlay' => '1', 'content_position' => 'right' ),
	'overlay-center' => array( 'content_overlay' => '1', 'content_position' => 'center' ),
	'overlay-middle' => array( 'content_overlay' => '1', 'content_position' => 'middle' ),
	'overlay-bottom' => array( 'content_overlay' => '1', 'content_position' => 'bottom' ),
	'blur'           => array( 'background_blur' => 6, 'background_size_opt' => 'contain', 'background_position' => 'top left', 'background_image_filter' => ' filter-x' ),
	'video'          => array( 'background_type' => 'video', 'background_video' => 'abc123?start=3', 'background_video_fallback' => 'http://127.0.0.1/fb.jpg', 'background_video_filter' => ' vf' ),
	'video-nofallback' => array( 'background_type' => 'video', 'background_video' => 'abc123' ),
	'fonts'          => array( 'body_font' => 'Roboto', 'header_font' => 'Lato', 'body_link_color' => '#112233', 'body_font_color' => '#445566', 'login_background_color' => 'rgba(1,2,3,0.5)' ),
	'safe-fonts'     => array( 'body_font' => 'Georgia', 'header_font' => 'Verdana', 'preloader' => 'http://127.0.0.1/pre.gif' ),
	'logo'           => array( 'logo' => 'Our logo' ),
	'logo-quote'     => array( 'logo' => 'Our "logo"' ),
	'spacing'        => array( 'spacing' => true, 'modules_spacing' => 33 ),
);

if ( ( $argv[1] ?? 'list' ) === 'list' ) {
	echo implode( "\n", array_keys( $states ) ), "\n";
	exit;
}
if ( ( $argv[1] ?? '' ) === 'themes' ) {
	echo implode( "\n", array_keys( $themes ) ), "\n";
	exit;
}

$dir = '/tmp/hyscribe-maintenance';
if ( $argv[1] === 'base' ) {
	file_put_contents( "$dir/base.ser", serialize( get_option( 'mtnc-options' ) ) );
	exit;
}
$name  = $argv[1];
$theme = $argv[2] ?? 'default';
$ip    = $argv[3] ?? '127.0.0.1';
$o     = unserialize( file_get_contents( "$dir/base.ser" ) );
foreach ( $states[ $name ] as $key => $value ) {
	$o['options'][ $key ] = is_string( $value ) ? str_replace( '%ip%', $ip, $value ) : $value;
}
$id = $o['options']['theme_global'];
$t  = $o['options']['themes'][ $id ];
foreach ( $themes[ $theme ] as $key => $value ) {
	switch ( $key ) {
		case 'header':
			$t->modules->{'header-dbd02cd1'}->groups->header->fields->text->value = $value;
			break;
		case 'content':
			$t->modules->{'content-471365b7'}->groups->col1->fields->text->value = $value;
			break;
		case 'header_font':
			$t->modules->{'header-dbd02cd1'}->groups->header->fields->font->value = $value;
			$t->modules->{'content-471365b7'}->groups->col1->fields->font->value = $value;
			break;
		case 'preloader':
			$t->preloader_background_image = $value;
			break;
		case 'logo':
			$t->modules->{'logo-ea1e7873'} = json_decode( '{"name":"Logo","type":"logo","groups":{"logo":{"name":"Logo","active":true,"fields":{"logo":{"type":"image","name":"logo","value":"http://127.0.0.1/logo.png"},"width":{"type":"range","name":"width","value":"120","unit_value":"px"},"height":{"type":"range","name":"height","value":"60","unit_value":"percent"},"title":{"type":"text","name":"title","value":' . json_encode( $value ) . '}}},"layout":{"name":"Layout","fields":{"padding_top":{"value":"5","unit_value":"percent"},"margin_left":{"value":"7","unit_value":"em"},"background_color":{"value":"rgba(1,2,3,0.4)"},"background":{"value":"http://127.0.0.1/bg.png"}}}}}' );
			$t->modules_order = (object) ( array( 'logo-ea1e7873' => 'logo-ea1e7873' ) + (array) $t->modules_order );
			break;
		case 'spacing':
			break;
		default:
			$t->$key = $value;
	}
}
$o['options']['themes'][ $id ] = $t;
update_option( 'mtnc-options', $o, true );
echo wp_json_encode( get_option( 'mtnc-options' ) ), "\n";
