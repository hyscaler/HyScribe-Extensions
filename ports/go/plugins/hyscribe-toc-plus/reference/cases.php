<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The golden cases case.php runs: each some posts, the plugin's option as
// stored (null for none), the post viewed and the request.

$classic = "<p>Intro paragraph one.</p>\n<p>Intro paragraph two.</p>\n<h2>First Heading</h2>\n<p>Text under the first.</p>\n"
	. "<h3>A Sub &amp; Heading</h3>\n<p>More text.</p>\n<h2 class=\"x\" id=\"kept\">Second “Quoted” Heading</h2>\n<p>Body.</p>\n"
	. "<h4>Deep \u{2014} dash</h4>\n<p>Deep text.</p>\n<h2>Third: Heading?</h2>\n<p>End.</p>";
$blocks = "<!-- wp:paragraph -->\n<p class=\"lead\">Lead.</p>\n<!-- /wp:paragraph -->\n\n<!-- wp:heading -->\n<h2 class=\"wp-block-heading\">Block One</h2>\n<!-- /wp:heading -->\n\n"
	. "<!-- wp:heading {\"level\":3} -->\n<h3 class=\"wp-block-heading\">Block Two</h3>\n<!-- /wp:heading -->\n\n"
	. "<!-- wp:heading -->\n<h2 class=\"wp-block-heading\">Block Three</h2>\n<!-- /wp:heading -->\n\n<!-- wp:paragraph -->\n<p>Tail.</p>\n<!-- /wp:paragraph -->";
$odd = "<h2>Café Crème Brûlée</h2>\n<h2>Ünïcödé &amp; Ŝtuff</h2>\n<h2>日本語の見出し</h2>\n<h2>もう一つ</h2>\n<h2>0</h2>\n<h2>Same</h2>\n<h2>Same</h2>\n<h2>Same-2</h2>\n<h2>  </h2>\n"
	. "<h2><strong>Bold</strong> <em>tag</em><br/>break</h2>\n<h2>Two\nlines  and   spaces - _ -</h2>\n<H2>Upper tag</H2>\n<h2 data-x=\"a\">Mismatch</h3>\n<h2>Closed</h2>\n<h2>It's \"here\" <code>x<y</code></h2>\n<hr>\n<h2>Last</h2>";
$levels = "<h4>Starts Deep</h4>\n<h6>Deeper Still</h6>\n<h2>Top</h2>\n<h5>Skipped Down</h5>\n<h3>Middle</h3>\n<h1>Very Top</h1>\n<h3>After Top</h3>\n<h3>Again</h3>\n<h2>Back</h2>";
$many = '';
foreach ( range( 1, 30 ) as $n ) {
	$many .= "<h2>Part $n</h2>\n<p>x</p>\n";
}
$many .= "<h3>Sub</h3>";
$few  = "<h2>Only One</h2>\n<p>x</p>\n<h2>And Two</h2>";
$nop  = "<h2>Alpha</h2>\n<h2>Beta</h2>\n<h2>Gamma</h2>";

$one = function ( $content, $more = [] ) {
	return [ $more + [ 'post_content' => $content ] ];
};
$page = function ( $content, $more = [] ) use ( $one ) {
	return $one( $content, $more + [ 'post_type' => 'page' ] );
};

$pages = function ( $content ) {
	return [
		'here'  => [ 'post_type' => 'page', 'post_title' => 'Here', 'post_content' => $content ],
		'top'   => [ 'post_type' => 'page', 'post_title' => 'Zed Top', 'menu_order' => 1 ],
		'mid'   => [ 'post_type' => 'page', 'post_title' => 'Middle "Page" & more', 'parent' => 'top' ],
		'leaf'  => [ 'post_type' => 'page', 'post_title' => 'Leaf', 'parent' => 'mid' ],
		'other' => [ 'post_type' => 'page', 'post_title' => 'Another', 'parent' => 'top', 'menu_order' => 2 ],
		'draft' => [ 'post_type' => 'page', 'post_title' => 'Draft parent', 'post_status' => 'draft' ],
		'orphan' => [ 'post_type' => 'page', 'post_title' => 'Orphan', 'parent' => 'draft' ],
		'untitled' => [ 'post_type' => 'page', 'post_title' => '' ],
		'locked' => [ 'post_type' => 'page', 'post_title' => 'Locked', 'post_password' => 'x' ],
	];
};
$posts = function ( $content ) {
	return [
		'here'   => [ 'post_type' => 'page', 'post_title' => 'Listing', 'post_content' => $content ],
		'apple'  => [ 'post_title' => 'apple pie', 'category' => 'fruit' ],
		'avocado' => [ 'post_title' => 'Avocado', 'category' => 'fruit' ],
		'banana' => [ 'post_title' => 'Banana "split"', 'category' => 'tropical' ],
		'zero'   => [ 'post_title' => '0 is first' ],
		'nine'   => [ 'post_title' => '9 lives' ],
		'locked' => [ 'post_title' => 'Cherry secret', 'post_password' => 'x', 'category' => 'fruit' ],
		'eclair' => [ 'post_title' => 'Éclair' ],
		'hidden' => [ 'post_title' => 'Hidden', 'post_status' => 'private' ],
	];
};
$terms = [
	'fruit'    => [ 'name' => 'Fruit & Veg' ],
	'tropical' => [ 'name' => 'Tropical "fruit"', 'parent' => 'fruit' ],
	'deeper'   => [ 'name' => 'Deeper', 'parent' => 'tropical' ],
	'empty'    => [ 'name' => 'Empty' ],
];

$cases = [
	'defaults'        => [ 'options' => null, 'posts' => $one( $classic ) ],
	'page'            => [ 'posts' => $page( $classic ) ],
	'blocks'          => [ 'posts' => $one( $blocks ) ],
	'odd-headings'    => [ 'posts' => $one( $odd ) ],
	'odd-no-lower'    => [ 'posts' => $one( $odd ), 'options' => [ 'lowercase' => false, 'hyphenate' => false ] ],
	'odd-no-prefix'   => [ 'posts' => $one( $odd ), 'options' => [ 'fragment_prefix' => '' ] ],
	'odd-prefix'      => [ 'posts' => $one( $odd ), 'options' => [ 'fragment_prefix' => 'a_b', 'show_heirarchy' => false ] ],
	'levels'          => [ 'posts' => $one( $levels ) ],
	'levels-decimal'  => [ 'posts' => $one( $levels ), 'options' => [ 'numbering_style' => 'decimal' ] ],
	'levels-flat'     => [ 'posts' => $one( $levels ), 'options' => [ 'show_heirarchy' => false ] ],
	'levels-bare'     => [ 'posts' => $one( $levels ), 'options' => [ 'show_heirarchy' => false, 'ordered_list' => false ] ],
	'levels-unnumbered' => [ 'posts' => $one( $levels ), 'options' => [ 'ordered_list' => false, 'bullet_spacing' => true ] ],
	'levels-some'     => [ 'posts' => $one( $levels ), 'options' => [ 'heading_levels' => [ 2, 3 ] ] ],
	'levels-strings'  => [ 'posts' => $one( $levels ), 'options' => [ 'heading_levels' => [ '2', '3' ] ] ],
	'levels-none'     => [ 'posts' => $one( $levels ), 'options' => [ 'heading_levels' => [] ] ],
	'exclude'         => [ 'posts' => $one( $classic ), 'options' => [ 'exclude' => 'first*| A Sub & Heading |*dash' ] ],
	'exclude-all'     => [ 'posts' => $one( $classic ), 'options' => [ 'exclude' => '*' ] ],
	'exclude-lines'   => [ 'posts' => $one( $odd ), 'options' => [ 'exclude' => 'Two|closed|' ] ],
	'start-2'         => [ 'posts' => $one( $few ), 'options' => [ 'start' => 2 ] ],
	'too-few'         => [ 'posts' => $one( $few ) ],
	'start-string'    => [ 'posts' => $one( $few ), 'options' => [ 'start' => '2' ] ],
	'no-headings'     => [ 'posts' => $one( '<p>Nothing.</p>' ), 'options' => [ 'start' => 0 ] ],
	'pos-top'         => [ 'posts' => $one( $classic ), 'options' => [ 'position' => 2 ] ],
	'pos-bottom'      => [ 'posts' => $one( $classic ), 'options' => [ 'position' => 3 ] ],
	'pos-after-heading' => [ 'posts' => $one( $classic ), 'options' => [ 'position' => 4 ] ],
	'pos-before-para' => [ 'posts' => $one( $classic ), 'options' => [ 'position' => 5 ] ],
	'pos-after-para'  => [ 'posts' => $one( $classic ), 'options' => [ 'position' => 6 ] ],
	'pos-after-para-blocks' => [ 'posts' => $one( $blocks ), 'options' => [ 'position' => 6 ] ],
	'pos-before-para-none' => [ 'posts' => $one( $nop ), 'options' => [ 'position' => 5 ] ],
	'pos-after-para-none' => [ 'posts' => $one( $nop ), 'options' => [ 'position' => 6 ] ],
	'pos-string'      => [ 'posts' => $one( $classic ), 'options' => [ 'position' => '2' ] ],
	'upper-roman'     => [ 'posts' => $one( $many ), 'options' => [ 'numbering_style' => 'upper-roman' ] ],
	'lower-roman'     => [ 'posts' => $one( $many ), 'options' => [ 'numbering_style' => 'lower-roman', 'show_heirarchy' => false ] ],
	'upper-alpha'     => [ 'posts' => $one( $many ), 'options' => [ 'numbering_style' => 'upper-alpha' ] ],
	'lower-alpha'     => [ 'posts' => $one( $many ), 'options' => [ 'numbering_style' => 'lower-alpha' ] ],
	'theme-blue'      => [ 'posts' => $one( $classic ), 'options' => [ 'theme' => 2, 'wrapping' => 1, 'heading_alignment' => 'center' ] ],
	'theme-white'     => [ 'posts' => $one( $classic ), 'options' => [ 'theme' => 3, 'wrapping' => 2, 'heading_alignment' => 'right', 'css_container_class' => 'a "b" <c>' ] ],
	'theme-black'     => [ 'posts' => $one( $classic ), 'options' => [ 'theme' => 4, 'width' => '50%', 'font_size' => '120' ] ],
	'theme-clear'     => [ 'posts' => $one( $classic ), 'options' => [ 'theme' => 99, 'width' => 'User defined', 'width_custom' => 410.0, 'width_custom_units' => 'em', 'font_size' => 14.5, 'font_size_units' => 'px' ] ],
	'theme-custom'    => [ 'posts' => $one( $classic ), 'options' => [ 'theme' => 100, 'custom_background_colour' => '#111111', 'custom_border_colour' => '#222', 'custom_title_colour' => '#333333', 'custom_links_colour' => '#444444', 'custom_links_hover_colour' => '#555555', 'custom_links_visited_colour' => '#666666' ] ],
	'theme-custom-plain' => [ 'posts' => $one( $classic ), 'options' => [ 'theme' => 100 ] ],
	'theme-string'    => [ 'posts' => $one( $classic ), 'options' => [ 'theme' => '100' ] ],
	'title-page'      => [ 'posts' => $one( $classic, [ 'post_title' => 'My "Great" Post -- 2' ] ), 'options' => [ 'heading_text' => 'In %PAGE_TITLE% (%PAGE_NAME%)' ] ],
	'title-html'      => [ 'posts' => $one( $classic ), 'options' => [ 'heading_text' => 'A <em>title</em> <script>x()</script>' ] ],
	'title-hidden'   => [ 'posts' => $one( $classic ), 'options' => [ 'show_heading_text' => false ] ],
	'no-collapse'     => [ 'posts' => $one( $classic ), 'options' => [ 'visibility' => false ] ],
	'collapsed'       => [ 'posts' => $one( $classic ), 'options' => [ 'visibility_hide_by_default' => true, 'toggle_style' => 'brackets', 'visibility_show' => "it's <b>open</b>", 'visibility_hide' => 'a &amp; "b"', 'width' => '200px' ] ],
	'no-smooth'       => [ 'posts' => $one( $classic ), 'options' => [ 'smooth_scroll' => false, 'smooth_scroll_offset' => 50 ] ],
	'offset-string'   => [ 'posts' => $one( $classic ), 'options' => [ 'smooth_scroll_offset' => '30' ] ],
	'no-css'          => [ 'posts' => $one( $classic ), 'options' => [ 'exclude_css' => true, 'theme' => 100 ] ],
	'type-not-listed' => [ 'posts' => $one( $classic ), 'options' => [ 'auto_insert_post_types' => [ 'page' ] ] ],
	'front-page'      => [ 'posts' => $page( $classic ), 'front' => 0 ],
	'front-page-on'   => [ 'posts' => $page( $classic ), 'front' => 0, 'options' => [ 'include_homepage' => true ] ],
	'front-toc'       => [ 'posts' => $page( '[toc]' . $classic ), 'front' => 0 ],
	'front-toc-on'    => [ 'posts' => $page( '[toc]' . $classic ), 'front' => 0, 'options' => [ 'include_homepage' => true ] ],
	'blog-home'       => [ 'posts' => $one( $classic ), 'query' => '' ],
	'category'        => [ 'posts' => $one( "[toc]\n" . $classic, [ 'category' => 'fruit' ] ), 'terms' => $terms, 'query' => 'cat=%termfruit%' ],
	'search'          => [ 'posts' => $one( $classic ), 'query' => 's=Heading' ],
	'restrict-yes'    => [ 'posts' => $one( $classic ), 'options' => [ 'restrict_path' => '/wiki/' ], 'uri' => '/wiki/page' ],
	'restrict-no'     => [ 'posts' => $one( $classic ), 'options' => [ 'restrict_path' => '/wiki/' ], 'uri' => '/blog/wiki/' ],
	'no-toc'          => [ 'posts' => $one( "[no_toc]\n" . $classic ) ],
	'no-toc-with-toc' => [ 'posts' => $one( "[no_toc]\n[toc]\n" . $classic ) ],
	'toc-here'        => [ 'posts' => $one( str_replace( '<h4>', "[toc]\n<h4>", $classic ) ) ],
	'toc-twice'       => [ 'posts' => $one( "[toc]\n" . $classic . "\n[toc]" ) ],
	'toc-other-type'  => [ 'posts' => $one( "[toc]\n" . $classic ), 'options' => [ 'auto_insert_post_types' => [] ] ],
	'toc-label'       => [ 'posts' => $one( '[toc label="Jump &amp; &lt;b&gt;go&lt;/b&gt;" label_show="more" label_hide="less" class="wide" wrapping=" Right "]' . $classic ) ],
	'toc-no-label'    => [ 'posts' => $one( '[toc no_label="true" wrapping="left" no_numbers="1" collapse="yes"]' . $classic ) ],
	'toc-levels'      => [ 'posts' => $one( '[toc heading_levels="3, 2,2,9,x" start="2"]' . $classic ) ],
	'toc-bad-levels'  => [ 'posts' => $one( '[toc heading_levels="9,x" wrapping="up" start="x" label="" class="false"]' . $classic ) ],
	'toc-exclude'     => [ 'posts' => $one( '[toc exclude="First*|Third*"]' . $classic ) ],
	'toc-start-high'  => [ 'posts' => $one( '[toc start="10"]' . $classic ) ],
	'widget'          => [ 'posts' => $one( $classic ), 'widget' => [ 'title' => 'On %PAGE_TITLE% & "more"' ] ],
	'widget-plain'    => [ 'posts' => $one( $levels ), 'widget' => [], 'options' => [ 'bullet_spacing' => true ] ],
	'widget-only'     => [ 'posts' => $page( $classic ), 'widget' => [ 'title' => 'Contents' ], 'options' => [ 'show_toc_in_widget_only' => true ] ],
	'widget-only-post' => [ 'posts' => $one( $classic ), 'widget' => [ 'title' => '' ], 'options' => [ 'show_toc_in_widget_only' => true ] ],
	'widget-too-few'  => [ 'posts' => $one( $few ), 'widget' => [ 'title' => 'x' ] ],

	'sitemap'         => [ 'posts' => $pages( '[sitemap]' ), 'terms' => $terms, 'view' => 'here' ],
	'sitemap-off'     => [ 'posts' => $pages( '[sitemap]' ), 'view' => 'here', 'options' => [ 'sitemap_show_page_listing' => false, 'sitemap_show_category_listing' => false ] ],
	'sitemap-labels'  => [ 'posts' => $posts( '[sitemap]' ), 'terms' => $terms, 'view' => 'here', 'options' => [ 'sitemap_pages' => 'Pâges "&" \'more\' <x>', 'sitemap_heading_type' => 2, 'sitemap_show_page_listing' => false ] ],
	'sitemap-pages'   => [ 'posts' => $pages( '[sitemap_pages]' ), 'view' => 'here' ],
	'sitemap-pages-atts' => [ 'posts' => $pages( '[sitemap_pages heading="5" label="Map © é" exclude="%idother%, %idorphan%"]' ), 'view' => 'here' ],
	'sitemap-pages-tree' => [ 'posts' => $pages( '[sitemap_pages heading="9" no_label="1" exclude_tree="%idmid%"]' ), 'view' => 'here' ],
	'sitemap-pages-child' => [ 'posts' => $pages( '[sitemap_pages child_of="%idtop%"]' ), 'view' => 'here' ],
	'sitemap-pages-current' => [ 'posts' => $pages( '[sitemap_pages child_of="Current"]' ), 'view' => 'mid' ],
	'sitemap-pages-none' => [ 'posts' => $pages( '[sitemap_pages child_of="%idleaf%" post_type="nope"]' ), 'view' => 'here' ],
	'sitemap-pages-posts' => [ 'posts' => $pages( '[sitemap_pages post_type="post"]' ), 'view' => 'here' ],
	'sitemap-pages-on-leaf' => [ 'posts' => $pages( '' ), 'view' => 'leaf' ],
	'sitemap-categories' => [ 'posts' => $posts( '[sitemap_categories]' ), 'terms' => $terms, 'view' => 'here' ],
	'sitemap-categories-atts' => [ 'posts' => $posts( '[sitemap_categories no_label="1" exclude="%termtropical%"]' ), 'terms' => $terms, 'view' => 'here' ],
	'sitemap-categories-none' => [ 'posts' => $pages( '[sitemap_categories label="None" exclude="1"]' ), 'view' => 'here' ],
	'sitemap-posts'   => [ 'posts' => $posts( '[sitemap_posts]' ), 'terms' => $terms, 'view' => 'here' ],
	'sitemap-posts-flat' => [ 'posts' => $posts( '[sitemap_posts separate="no" order="DESC"]' ), 'terms' => $terms, 'view' => 'here', 'orders' => [ [ 'post', 'DESC', 'title' ] ] ],
	'sitemap-posts-date' => [ 'posts' => $posts( '[sitemap_posts orderby="date" separate="FALSE" post_type="nope"]' ), 'terms' => $terms, 'view' => 'here', 'orders' => [ [ 'post', 'ASC', 'date' ] ] ],
	'sitemap-posts-sticky' => [ 'posts' => $posts( '[sitemap_posts]' ), 'terms' => $terms, 'view' => 'here', 'sticky' => [ 'banana' ] ],
	'sitemap-posts-pages' => [ 'posts' => $pages( '[sitemap_posts post_type="page" separate="0"]' ), 'view' => 'here', 'orders' => [ [ 'page', 'ASC', 'title' ] ] ],
];
// The pages' leaf shows the sitemap with its own place marked.
$cases['sitemap-pages-on-leaf']['posts']['leaf']['post_content'] = '[sitemap_pages]';

return $cases;
