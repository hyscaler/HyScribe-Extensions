<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Ascent 3.9.0's and WordPress 7.2's answers for asc/helpers_test.go, as
// JSON into tests/golden/helpers.json: the colour, video and file name
// helpers, set_url_scheme(), strip_tags(), wp_json_encode(), and the
// callbacks only the host runs (ascent_hooks support, the legacy image
// sizes, the image navigation links, the page menu and body class
// filters), with what WordPress answered them. Run in the PHP oracle's
// container with the theme copied in (golden.sh with ASC_KEEP=1), over the
// Theme Test Data (HYSCRIBE_PHP_DB=wordpress_ttd php.sh up); only reads:
//   docker exec -i <php container> php /dev/stdin < reference/helpers-golden.php > tests/golden/helpers.json

// Ascent active for this run only, by filters set before WordPress loads.
$asc_theme = array( 10 => array( array( 'function' => fn() => 'ascent', 'accepted_args' => 1 ) ) );
$wp_filter = array( 'pre_option_template' => $asc_theme, 'pre_option_stylesheet' => $asc_theme );
require '/var/www/html/wp-load.php';

$out = array();
foreach ( array( array( '#1e73be', -60 ), array( '#1e73be', 190 ), array( '#c3f', -60 ), array( '#c3f', 190 ), array( '#000000', -300 ), array( '#FFFFFF', 300 ), array( '#ABCDEF', 0 ), array( '#0a0a0a', 5 ) ) as $c ) {
	$out['brightness'][] = array( $c[0], $c[1], ascent_adjust_color_brightness( $c[0], $c[1] ) );
}
$videos = array(
	'https://www.youtube.com/watch?v=dQw4w9WgXcQ', 'https://youtu.be/abc_D-1?t=3', 'http://YOUTUBE.com/embed/X-y_z', 'https://www.youtube.com/watch?feature=x&v=nope',
	'https://youtube.com/v/abc', 'youtube.com/watch?v=lead', 'https://vimeo.com/76979871', 'https://www.vimeo.com/123/', 'https://vimeo.com/123abc',
	'https://vimeo.com/123' . "\n", 'vimeo.com/55', 'https://player.vimeo.com/video/42', 'https://example.org/not-a-video', '', 'https://youtu.be/', 'https://youtu.be/a/b',
	'https://example.org/?u=youtube.com/watch?v=one&w=youtu.be/two',
);
foreach ( $videos as $u ) {
	$out['video'][] = array( $u, ascent_generate_youtube_embed_url( $u ), ascent_generate_vimeo_embed_url( $u ), ascent_check_video_type( $u ) );
}
foreach ( array( 'dodgerblue', 'green', 'Turquoise4', 'my scheme', 'a+b%20c', '..x..', '-_lead_-', "a\tb\nc", 'q?u[o]t/e"s', "nb\u{a0}sp", 'a--b', 'x.y.z', 'semi;colon&amp', '' ) as $s ) {
	$out['file_name'][] = array( $s, sanitize_file_name( $s ) );
}
foreach ( array( 'http://fonts.googleapis.com/css?family=Raleway', '//fonts.googleapis.com/css', 'https://a.test/x', ' http://a.test ', 'ftp://a.test', 'fonts.googleapis.com/css', '' ) as $u ) {
	$out['scheme'][] = array( $u, set_url_scheme( $u, 'https' ) );
}
foreach ( array( 'Hello <b>world</b>', 'a < b', 'x<!-- c -->y', 'p<?php echo 1 ?>q', '<a href=">">t</a>', 'e>f', 'tail<', "<a\nb>c", "<a href='>'>q</a>r", '<p a="<b>">t</p>', 'a<!x>b<?php x ?>c', '<a<b>>c</a>d', '<!a<b>c>d', '<?x>y?>z', '<a>>b', 'a<!-- x > y -->b', '<a "x>y">z' ) as $s ) {
	$out['strip_tags'][] = array( $s, strip_tags( $s ) );
}
foreach ( array( array( 'a' => 'x/y' ), array( 'menu' => "Men\u{fc}", 'emoji' => "\u{1f600}" ), array( 'b' => true, 'n' => 0 ), array( "\u{20ac}5", 'a"b' ) ) as $v ) {
	$out['json'][] = array( $v, wp_json_encode( $v ) );
}

// ascent_hooks: what current_theme_supports() answers for the theme's own
// list, and ascent_current_theme_supports() over other lists.
foreach ( array( 'all', 'html', 'body', 'head', 'header', 'content', 'entry', 'comments', 'sidebars', 'sidebar', 'footer', 'nav', 0, '' ) as $area ) {
	$out['supports'][] = array( $area, get_theme_support( 'ascent_hooks' ), current_theme_supports( 'ascent_hooks', $area ) );
}
foreach ( array( array( array( 'header' ), array( 'header', 'footer' ) ), array( array( 'nav' ), array( 'all' ) ), array( array( 'x' ), array( 'header' ) ), array( array( 0 ), array( 'a' ) ), array( array( '1' ), array( 1 ) ) ) as $c ) {
	$out['supports'][] = array( $c[0][0], array( $c[1] ), ascent_current_theme_supports( true, $c[0], array( $c[1] ) ) );
}

$sizes = array( 'file' => 'a.jpg', 'width' => 10, 'height' => 10 );
foreach ( array(
	false,
	array(),
	array( 'sizes' => array() ),
	array( 'width' => 5, 'sizes' => array( 'blog-page' => $sizes, 'thumbnail' => $sizes ) ),
	array( 'sizes' => array( 'blog-page' => $sizes, 'ascent-blog-page' => array( 'file' => 'new.jpg' ), 'default-page' => $sizes, 'blog-post-thumb' => $sizes ) ),
	'text',
) as $m ) {
	$out['legacy'][] = array( $m, ascent_legacy_image_sizes( $m ) );
}

// The image navigation filter outside an attachment page (WP-CLI's query):
// each attachment's answers of wp_attachment_is_image() and its parent.
foreach ( array( 611, 1025, 1045, 821, 1, 0, 999999 ) as $id ) {
	$url    = 'http://example.org/?attachment_id=' . $id;
	$parent = wp_get_post_parent_id( $id );
	$out['navigation'][] = array( $url, $id, is_attachment(), wp_attachment_is_image( $id ), $parent, ascent_enhanced_image_navigation( $url, $id ) );
}

$out['page_menu_args'] = array( array( 'menu_class' => 'menu' ), ascent_page_menu_args( array( 'menu_class' => 'menu' ) ) );
$out['body_class']     = array( array( 'home' ), is_multi_author(), ascent_body_classes( array( 'home' ) ) );
echo wp_json_encode( $out, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), "\n";
