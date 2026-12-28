-- SPDX-License-Identifier: AGPL-3.0-or-later
-- The test content of golden.sh and e2e.sh: pages with every free block of GenerateBlocks 2.5.2 in its main variants, and posts for its queries. Written by hand from the block markup the editor saves; post-delete.sql takes it out.
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (100, 1, '2026-01-02 10:00:00', '2026-01-02 10:00:00', '<!-- wp:generateblocks/element {"uniqueId":"el100a","tagName":"section","styles":{"display":"flex","flexDirection":"column","rowGap":"1em"},"css":".gb-element-el100a{display:flex;flex-direction:column;row-gap:1em;max-width:var(--gb-container-width);margin-left:auto;margin-right:auto}","htmlAttributes":{"id":"intro","data-x":"1 > 0"}} -->
<section class="gb-element-el100a" id="intro" data-x="1 > 0"><!-- wp:generateblocks/text {"uniqueId":"tx100a","tagName":"h2","styles":{"color":"#123456","fontSize":"32px"},"css":".gb-text-tx100a{color:#123456;font-size:32px}"} -->
<h2 class="gb-text gb-text-tx100a">Element heading</h2>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/text {"uniqueId":"tx100b","tagName":"p","styles":{},"css":".gb-text-tx100b{margin-bottom:1em}@media (max-width:767px){.gb-text-tx100b{margin-bottom:0}}"} -->
<p class="gb-text gb-text-tx100b">A paragraph with <strong>bold</strong> &amp; an entity.</p>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/text {"uniqueId":"tx100c","tagName":"a","styles":{},"css":".gb-text-tx100c{display:inline-flex;padding:10px 20px;background-color:#000;color:#fff}","htmlAttributes":{"href":"https://example.com/?a=1&b=2","target":"_blank","rel":"noopener"}} -->
<a class="gb-text gb-text-tx100c" href="https://example.com/?a=1&b=2" target="_blank" rel="noopener">A link</a>
<!-- /wp:generateblocks/text --></section>
<!-- /wp:generateblocks/element -->

<!-- wp:generateblocks/media {"uniqueId":"md100a","tagName":"img","styles":{"width":"200px"},"css":".gb-media-md100a{height:auto;max-width:100%;object-fit:cover;width:200px}","htmlAttributes":{"src":"https://example.com/pic.jpg","alt":"A picture","width":"200","height":"100"}} -->
<img class="gb-media-md100a" src="https://example.com/pic.jpg" alt="A picture" width="200" height="100"/>
<!-- /wp:generateblocks/media -->

<!-- wp:generateblocks/shape {"uniqueId":"sh100a","styles":{"color":"red"},"css":".gb-shape-sh100a svg{fill:currentColor;width:30px}"} -->
<span class="gb-shape gb-shape-sh100a"><svg viewBox="0 0 10 10"><circle cx="5" cy="5" r="5"></circle></svg></span>
<!-- /wp:generateblocks/shape -->

<!-- wp:generateblocks/text {"uniqueId":"tx100d","tagName":"p","styles":{},"css":".gb-text-tx100d{color:green}"} -->
<p class="gb-text gb-text-tx100d">Same block twice</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"tx100d","tagName":"p","styles":{},"css":".gb-text-tx100d{color:green}"} -->
<p class="gb-text gb-text-tx100d">Same block twice</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"tx100e","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-tx100e">No css</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"tx100f","tagName":"p","styles":{},"css":".gb-text-tx100f{color:blue}</style><script>x</script>"} -->
<p class="gb-text gb-text-tx100f">Strip &lt;/style&gt; css</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/element {"uniqueId":"el100b","tagName":"div","styles":{},"css":".gb-element-el100b{border:1px solid #ddd;border-radius:4px}","htmlAttributes":{"onclick":"alert(1)","title":"Title \\"quoted\\""}} -->
<div class="gb-element-el100b" onclick="alert(1)" title="Title "quoted""><p>Inner core-free text</p></div>
<!-- /wp:generateblocks/element -->', 'GB v2 blocks', '', 'publish', 'closed', 'closed', '', 'gb-v2-blocks', '', '', '2026-01-02 10:00:00', '2026-01-02 10:00:00', '', 0, 'http://default-install.test/?p=100', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (101, 1, '2026-01-03 10:00:00', '2026-01-03 10:00:00', '<!-- wp:generateblocks/text {"uniqueId":"dt101a","tagName":"h2","styles":{},"css":""} -->
<h2 class="gb-text gb-text-dt101a">{{post_title}}</h2>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101b","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101b">Title of the first post: {{post_title id:1}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101c","tagName":"a","styles":{},"css":"","htmlAttributes":{"href":"{{post_permalink id:1}}"}} -->
<a class="gb-text gb-text-dt101c" href="{{post_permalink id:1}}">Read</a>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101d","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101d">Date: {{post_date id:1}} / {{post_date id:1|dateFormat:Y}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101e","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101e">Comments: {{comments_count id:1}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101f","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101f">{{comments_url id:1}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101g","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101g">Terms: {{term_list id:1|tax:category|sep:, }}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101h","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101h">Linked terms: {{term_list id:1|tax:category|link}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101i","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101i">Not required: {{term_list tax:category|required:false}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101j","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101j">Required, empty: {{term_list tax:category}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101k","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101k">{{post_title id:1|case:upper|link:post}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101l","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101l">Author: {{author_archives_url id:1}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101m","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101m">{{post_excerpt id:1}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101n","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101n">{{post_excerpt id:1|length:3|readMore:More|pre: ...}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101o","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101o">{{post_title id:1|trunc:5}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101p","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101p">{{post_title id:1|replace:world,there}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"dt101q","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-dt101q">Unknown {{not_a_tag}} stays</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/element {"uniqueId":"dt101r","tagName":"div","styles":{},"css":"","htmlAttributes":{"data-title":"{{post_title id:1}}","onclick":"go(\'{{post_title id:1}}\')"}} -->
<div class="gb-element-dt101r" data-title="{{post_title id:1}}" onclick="go(\'{{post_title id:1}}\')"><!-- wp:generateblocks/text {"uniqueId":"dt101s","tagName":"span","styles":{},"css":""} -->
<span class="gb-text gb-text-dt101s">{{post_title id:1}}</span>
<!-- /wp:generateblocks/text --></div>
<!-- /wp:generateblocks/element -->

<!-- wp:generateblocks/text {"uniqueId":"dt101t","tagName":"p","styles":{},"css":"","htmlAttributes":{}} -->
<p class="gb-text gb-text-dt101t">{{previous_posts_page_url}}x</p>
<!-- /wp:generateblocks/text -->', 'GB dynamic tags', '', 'publish', 'closed', 'closed', '', 'gb-dynamic-tags', '', '', '2026-01-03 10:00:00', '2026-01-03 10:00:00', '', 0, 'http://default-install.test/?p=101', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (102, 1, '2026-01-04 10:00:00', '2026-01-04 10:00:00', '<!-- wp:generateblocks/query {"uniqueId":"qy102a","tagName":"div","styles":{},"css":".gb-query-qy102a{margin-bottom:2em}","query":{"post_type":["post"],"posts_per_page":2},"paginationType":"standard"} -->
<div class="gb-query gb-query-qy102a"><!-- wp:generateblocks/looper {"uniqueId":"q102l","tagName":"div","styles":{"display":"grid"},"css":".gb-looper-q102l{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));column-gap:20px}"} -->
<div class="gb-looper-q102l"><!-- wp:generateblocks/loop-item {"uniqueId":"q102i","tagName":"article","styles":{},"css":".gb-loop-item-q102i{padding:10px}"} -->
<article class="gb-loop-item gb-loop-item-q102i"><!-- wp:generateblocks/text {"uniqueId":"lt102a","tagName":"h3","styles":{},"css":".gb-text-lt102a{font-size:20px}"} -->
<h3 class="gb-text gb-text-lt102a"><a href="{{post_permalink}}">{{post_title}}</a></h3>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/text {"uniqueId":"lt102b","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-lt102b">Item {{post_date|dateFormat:Y}}</p>
<!-- /wp:generateblocks/text --></article>
<!-- /wp:generateblocks/loop-item --></div>
<!-- /wp:generateblocks/looper --><!-- wp:generateblocks/query-no-results -->
<!-- wp:generateblocks/text {"uniqueId":"q102n","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-q102n">Nothing found.</p>
<!-- /wp:generateblocks/text -->
<!-- /wp:generateblocks/query-no-results --><!-- wp:generateblocks/query-page-numbers {"uniqueId":"q102p","tagName":"div","styles":{},"css":".gb-query-page-numbers-q102p{display:flex;column-gap:5px}","midSize":1} -->
<div class="gb-query-page-numbers-q102p"></div>
<!-- /wp:generateblocks/query-page-numbers --></div>
<!-- /wp:generateblocks/query -->', 'GB query', '', 'publish', 'closed', 'closed', '', 'gb-query', '', '', '2026-01-04 10:00:00', '2026-01-04 10:00:00', '', 0, 'http://default-install.test/?p=102', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (103, 1, '2026-01-05 10:00:00', '2026-01-05 10:00:00', '<!-- wp:generateblocks/query {"uniqueId":"qy103a","tagName":"div","styles":{},"css":".gb-query-qy103a{margin-bottom:2em}","query":{"post_type":["post"],"posts_per_page":3,"orderby":"title","order":"ASC"},"paginationType":"instant"} -->
<div class="gb-query gb-query-qy103a"><!-- wp:generateblocks/looper {"uniqueId":"q103l","tagName":"div","styles":{"display":"grid"},"css":".gb-looper-q103l{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));column-gap:20px}"} -->
<div class="gb-looper-q103l"><!-- wp:generateblocks/loop-item {"uniqueId":"q103i","tagName":"article","styles":{},"css":".gb-loop-item-q103i{padding:10px}"} -->
<article class="gb-loop-item gb-loop-item-q103i"><!-- wp:generateblocks/text {"uniqueId":"lt102a","tagName":"h3","styles":{},"css":".gb-text-lt102a{font-size:20px}"} -->
<h3 class="gb-text gb-text-lt102a"><a href="{{post_permalink}}">{{post_title}}</a></h3>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/text {"uniqueId":"lt102b","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-lt102b">Item {{post_date|dateFormat:Y}}</p>
<!-- /wp:generateblocks/text --></article>
<!-- /wp:generateblocks/loop-item --></div>
<!-- /wp:generateblocks/looper --><!-- wp:generateblocks/query-no-results -->
<!-- wp:generateblocks/text {"uniqueId":"q103n","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-q103n">Nothing found.</p>
<!-- /wp:generateblocks/text -->
<!-- /wp:generateblocks/query-no-results --><!-- wp:generateblocks/query-page-numbers {"uniqueId":"q103p","tagName":"div","styles":{},"css":".gb-query-page-numbers-q103p{display:flex;column-gap:5px}","midSize":1} -->
<div class="gb-query-page-numbers-q103p"></div>
<!-- /wp:generateblocks/query-page-numbers --></div>
<!-- /wp:generateblocks/query -->', 'GB query instant', '', 'publish', 'closed', 'closed', '', 'gb-query-instant', '', '', '2026-01-05 10:00:00', '2026-01-05 10:00:00', '', 0, 'http://default-install.test/?p=103', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (104, 1, '2026-01-06 10:00:00', '2026-01-06 10:00:00', '<!-- wp:generateblocks/query {"uniqueId":"qy104a","tagName":"div","styles":{},"css":".gb-query-qy104a{margin-bottom:2em}","query":{"post_type":["post"],"posts_per_page":2,"title":"No such title"},"paginationType":"standard"} -->
<div class="gb-query gb-query-qy104a"><!-- wp:generateblocks/looper {"uniqueId":"q104l","tagName":"div","styles":{"display":"grid"},"css":".gb-looper-q104l{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));column-gap:20px}"} -->
<div class="gb-looper-q104l"><!-- wp:generateblocks/loop-item {"uniqueId":"q104i","tagName":"article","styles":{},"css":".gb-loop-item-q104i{padding:10px}"} -->
<article class="gb-loop-item gb-loop-item-q104i"><!-- wp:generateblocks/text {"uniqueId":"lt102a","tagName":"h3","styles":{},"css":".gb-text-lt102a{font-size:20px}"} -->
<h3 class="gb-text gb-text-lt102a"><a href="{{post_permalink}}">{{post_title}}</a></h3>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/text {"uniqueId":"lt102b","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-lt102b">Item {{post_date|dateFormat:Y}}</p>
<!-- /wp:generateblocks/text --></article>
<!-- /wp:generateblocks/loop-item --></div>
<!-- /wp:generateblocks/looper --><!-- wp:generateblocks/query-no-results -->
<!-- wp:generateblocks/text {"uniqueId":"q104n","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-q104n">Nothing found.</p>
<!-- /wp:generateblocks/text -->
<!-- /wp:generateblocks/query-no-results --><!-- wp:generateblocks/query-page-numbers {"uniqueId":"q104p","tagName":"div","styles":{},"css":".gb-query-page-numbers-q104p{display:flex;column-gap:5px}","midSize":1} -->
<div class="gb-query-page-numbers-q104p"></div>
<!-- /wp:generateblocks/query-page-numbers --></div>
<!-- /wp:generateblocks/query -->', 'GB query empty', '', 'publish', 'closed', 'closed', '', 'gb-query-empty', '', '', '2026-01-06 10:00:00', '2026-01-06 10:00:00', '', 0, 'http://default-install.test/?p=104', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (105, 1, '2026-01-07 10:00:00', '2026-01-07 10:00:00', '<!-- wp:generateblocks/container {"uniqueId":"c105a","backgroundColor":"#eeeeee","paddingTop":"40","paddingRight":"20","paddingBottom":"40","paddingLeft":"20","paddingTopMobile":"10","borderRadiusTopLeft":"5","blockVersion":3,"outerContainer":"full","innerContainer":"contained"} -->
<div class="gb-container gb-container-c105a"><div class="gb-inside-container"><!-- wp:generateblocks/headline {"uniqueId":"h105a","element":"h2","textColor":"#222222","fontSize":30,"fontSizeTablet":24,"blockVersion":2} -->
<h2 class="gb-headline gb-headline-h105a gb-headline-text">Legacy headline</h2>
<!-- /wp:generateblocks/headline --><!-- wp:generateblocks/button-container {"uniqueId":"bc105a","alignment":"center","blockVersion":2} -->
<div class="gb-button-wrapper gb-button-wrapper-bc105a"><!-- wp:generateblocks/button {"uniqueId":"b105a","hasUrl":true,"backgroundColor":"#0366d6","textColor":"#ffffff","paddingTop":"15","paddingRight":"20","paddingBottom":"15","paddingLeft":"20","backgroundColorHover":"#222222","blockVersion":2} -->
<a class="gb-button gb-button-b105a gb-button-text" href="https://example.com/">Button</a>
<!-- /wp:generateblocks/button --></div>
<!-- /wp:generateblocks/button-container --></div></div>
<!-- /wp:generateblocks/container -->

<!-- wp:generateblocks/grid {"uniqueId":"g105a","columns":2,"horizontalGap":30,"verticalGap":20,"blockVersion":2} -->
<div class="gb-grid-wrapper gb-grid-wrapper-g105a"><!-- wp:generateblocks/container {"uniqueId":"c105b","isGrid":true,"gridId":"g105a","width":50,"widthMobile":100,"blockVersion":2} -->
<div class="gb-grid-column gb-grid-column-c105b"><div class="gb-container gb-container-c105b"><div class="gb-inside-container"><p>Column one</p></div></div></div>
<!-- /wp:generateblocks/container --><!-- wp:generateblocks/container {"uniqueId":"c105c","isGrid":true,"gridId":"g105a","width":50,"widthMobile":100,"blockVersion":2} -->
<div class="gb-grid-column gb-grid-column-c105c"><div class="gb-container gb-container-c105c"><div class="gb-inside-container"><p>Column two</p></div></div></div>
<!-- /wp:generateblocks/container --></div>
<!-- /wp:generateblocks/grid -->

<!-- wp:generateblocks/image {"uniqueId":"i105a","width":"300px","borderRadiusTopLeft":"8","blockVersion":1} -->
<figure class="gb-block-image gb-block-image-i105a"><img class="gb-image gb-image-i105a" src="https://example.com/image.png" alt="" title=""/></figure>
<!-- /wp:generateblocks/image -->

<!-- wp:generateblocks/headline {"uniqueId":"h105b","element":"p","hasIcon":false,"blockVersion":3,"display":"flex","alignItems":"center"} -->
<p class="gb-headline gb-headline-h105b gb-headline-text">Flex headline</p>
<!-- /wp:generateblocks/headline -->', 'GB legacy static', '', 'publish', 'closed', 'closed', '', 'gb-legacy-static', '', '', '2026-01-07 10:00:00', '2026-01-07 10:00:00', '', 0, 'http://default-install.test/?p=105', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (106, 1, '2026-01-08 10:00:00', '2026-01-08 10:00:00', '<!-- wp:generateblocks/container {"uniqueId":"c106a","isDynamic":true,"blockVersion":4,"useInnerContainer":true,"tagName":"section","anchor":"dyn","className":"extra","backgroundColor":"#f0f0f0","bgImage":{"image":{"url":"https://example.com/bg one.jpg"}},"bgImageInline":true,"bgOptions":{"selector":"element","opacity":1,"overlay":false,"position":"center center","size":"cover","repeat":"no-repeat","attachment":""},"shapeDividers":[{"shape":"gb-waves-1","location":"bottom","height":50,"heightTablet":"","heightMobile":"","width":100,"widthTablet":"","widthMobile":"","flipHorizontally":false,"zindex":"","color":"#ffffff"}]} -->
<!-- wp:generateblocks/headline {"uniqueId":"h106a","element":"h3","blockVersion":3} -->
<h3 class="gb-headline gb-headline-h106a gb-headline-text">Inside dynamic</h3>
<!-- /wp:generateblocks/headline -->
<!-- /wp:generateblocks/container -->

<!-- wp:generateblocks/grid {"uniqueId":"g106a","isDynamic":true,"columns":3,"horizontalGap":10,"blockVersion":3} -->
<!-- wp:generateblocks/container {"uniqueId":"c106b","isGrid":true,"gridId":"g106a","isDynamic":true,"width":33.33,"blockVersion":3} -->
<p>A</p>
<!-- /wp:generateblocks/container --><!-- wp:generateblocks/container {"uniqueId":"c106c","isGrid":true,"gridId":"g106a","isDynamic":true,"width":66.66,"blockVersion":3,"tagName":"aside"} -->
<p>B</p>
<!-- /wp:generateblocks/container -->
<!-- /wp:generateblocks/grid -->

<!-- wp:generateblocks/button-container {"uniqueId":"bc106a","isDynamic":true,"blockVersion":3,"stack":true} -->
<!-- wp:generateblocks/button {"uniqueId":"b106a","hasUrl":true,"blockVersion":3,"buttonType":"link"} -->
<a class="gb-button gb-button-b106a gb-button-text" href="#x">One</a>
<!-- /wp:generateblocks/button -->
<!-- /wp:generateblocks/button-container -->

<!-- wp:generateblocks/container {"uniqueId":"c106d","isDynamic":true,"blockVersion":2,"tagName":"script"} -->
<p>Tag not allowed</p>
<!-- /wp:generateblocks/container -->', 'GB legacy dynamic', '', 'publish', 'closed', 'closed', '', 'gb-legacy-dynamic', '', '', '2026-01-08 10:00:00', '2026-01-08 10:00:00', '', 0, 'http://default-install.test/?p=106', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (107, 1, '2026-01-09 10:00:00', '2026-01-09 10:00:00', '<!-- wp:generateblocks/text {"uniqueId":"mt107a","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-mt107a">Name {{author_meta id:1|key:display_name}} / {{author_meta id:1|key:nickname|case:upper}} / {{author_meta id:1|key:user_email}} / {{author_meta id:1}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"mt107b","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-mt107b">{{author_avatar_url id:1|size:48}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"mt107c","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-mt107c">{{featured_image id:110}} | {{featured_image id:110|key:alt}} | {{featured_image id:110|key:id}} | {{featured_image id:110|key:title}} | {{featured_image id:110|size:thumbnail}} | {{featured_image id:1}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"mt107d","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-mt107d">{{media id:150}} | {{media id:150|key:alt}} | {{media id:150|key:caption}} | {{media id:150|key:description}} | {{media id:150|key:title}} | {{media id:150|key:id}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"mt107e","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-mt107e">{{comments_count id:1|none:None|single:One|multiple:% comments}} / {{comments_count id:110}} / {{comments_count id:110|link}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"mt107f","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-mt107f">{{post_date id:1|type:modified}} {{post_date id:1|type:modifiedOnly}} {{post_date id:1|link}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"mt107g","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-mt107g">{{post_meta id:1|key:_edit_lock}}|{{post_meta id:1|key:x|required:false}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"mt107h","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-mt107h">{{post_title id:1|trim:3}} {{post_title id:1|trim:-3,start}} {{post_title id:1|case:title}} {{post_title id:1|case:sentence}} {{post_title id:1|case:lower}} {{post_title id:1|trunc:1,words}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"mt107i","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-mt107i">{{term_list id:1|tax:post_tag|required:false}}x{{term_list id:1|tax:category|link|sep: / }}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"mt107j","tagName":"a","styles":{},"css":"","htmlAttributes":{"href":"{{previous_posts_page_url}}"}} -->
<a class="gb-text gb-text-mt107j" href="{{previous_posts_page_url}}">Prev</a>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"mt107k","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-mt107k">{{post_excerpt id:111}}|{{post_excerpt id:110|length:2}}|{{post_title id:9999}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/media {"uniqueId":"mt107l","tagName":"img","styles":{},"css":"","htmlAttributes":{"src":"{{featured_image id:110}}","alt":"{{featured_image id:110|key:alt}}"}} -->
<img class="gb-media-mt107l" src="{{featured_image id:110}}" alt="{{featured_image id:110|key:alt}}"/>
<!-- /wp:generateblocks/media -->

<!-- wp:generateblocks/media {"uniqueId":"mt107m","tagName":"img","styles":{},"css":"","htmlAttributes":{"src":"{{featured_image id:1}}"}} -->
<img class="gb-media-mt107m" src="{{featured_image id:1}}"/>
<!-- /wp:generateblocks/media -->', 'GB more tags', '', 'publish', 'closed', 'closed', '', 'gb-more-tags', '', '', '2026-01-09 10:00:00', '2026-01-09 10:00:00', '', 0, 'http://default-install.test/?p=107', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (108, 1, '2026-01-10 10:00:00', '2026-01-10 10:00:00', '<!-- wp:generateblocks/query {"uniqueId":"qy108a","tagName":"div","styles":{},"css":"","query":{"post_type":["post"],"posts_per_page":1},"paginationType":"standard"} -->
<div class="gb-query gb-query-qy108a"><!-- wp:generateblocks/looper {"uniqueId":"q108l","tagName":"ul","styles":{},"css":""} -->
<ul class="gb-looper-q108l"><!-- wp:generateblocks/loop-item {"uniqueId":"q108i","tagName":"li","styles":{},"css":""} -->
<li class="gb-loop-item gb-loop-item-q108i"><!-- wp:generateblocks/text {"uniqueId":"q108t","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-q108t">{{post_title}} {{post_date|dateFormat:F j, Y}} {{term_list tax:category}} {{featured_image|key:id}}</p>
<!-- /wp:generateblocks/text --></li>
<!-- /wp:generateblocks/loop-item --></ul>
<!-- /wp:generateblocks/looper --><!-- wp:generateblocks/text {"uniqueId":"q108p","tagName":"a","styles":{},"css":"","htmlAttributes":{"href":"{{previous_posts_page_url}}"}} -->
<a class="gb-text gb-text-q108p" href="{{previous_posts_page_url}}">Previous</a>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/text {"uniqueId":"q108n","tagName":"a","styles":{},"css":"","htmlAttributes":{"href":"{{next_posts_page_url}}"}} -->
<a class="gb-text gb-text-q108n" href="{{next_posts_page_url}}">Next</a>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/query-page-numbers {"uniqueId":"q108x","tagName":"nav","styles":{},"css":"","midSize":0} -->
<nav class="gb-query-page-numbers-q108x"></nav>
<!-- /wp:generateblocks/query-page-numbers --></div>
<!-- /wp:generateblocks/query -->', 'GB query tags', '', 'publish', 'closed', 'closed', '', 'gb-query-tags', '', '', '2026-01-10 10:00:00', '2026-01-10 10:00:00', '', 0, 'http://default-install.test/?p=108', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (109, 1, '2026-01-11 10:00:00', '2026-01-11 10:00:00', '<!-- wp:generateblocks/query {"uniqueId":"qy109a","tagName":"div","styles":{},"css":".gb-query-qy109a{margin-bottom:2em}","query":{"post_type":["post"],"posts_per_page":2,"stickyPosts":"exclude","orderby":"date","order":"DESC"},"paginationType":"standard"} -->
<div class="gb-query gb-query-qy109a"><!-- wp:generateblocks/looper {"uniqueId":"q109l","tagName":"div","styles":{"display":"grid"},"css":".gb-looper-q109l{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));column-gap:20px}"} -->
<div class="gb-looper-q109l"><!-- wp:generateblocks/loop-item {"uniqueId":"q109i","tagName":"article","styles":{},"css":".gb-loop-item-q109i{padding:10px}"} -->
<article class="gb-loop-item gb-loop-item-q109i"><!-- wp:generateblocks/text {"uniqueId":"lt102a","tagName":"h3","styles":{},"css":".gb-text-lt102a{font-size:20px}"} -->
<h3 class="gb-text gb-text-lt102a"><a href="{{post_permalink}}">{{post_title}}</a></h3>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/text {"uniqueId":"lt102b","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-lt102b">Item {{post_date|dateFormat:Y}}</p>
<!-- /wp:generateblocks/text --></article>
<!-- /wp:generateblocks/loop-item --></div>
<!-- /wp:generateblocks/looper --><!-- wp:generateblocks/query-no-results -->
<!-- wp:generateblocks/text {"uniqueId":"q109n","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-q109n">Nothing found.</p>
<!-- /wp:generateblocks/text -->
<!-- /wp:generateblocks/query-no-results --><!-- wp:generateblocks/query-page-numbers {"uniqueId":"q109p","tagName":"div","styles":{},"css":".gb-query-page-numbers-q109p{display:flex;column-gap:5px}","midSize":1} -->
<div class="gb-query-page-numbers-q109p"></div>
<!-- /wp:generateblocks/query-page-numbers --></div>
<!-- /wp:generateblocks/query -->', 'GB query sticky', '', 'publish', 'closed', 'closed', '', 'gb-query-sticky', '', '', '2026-01-11 10:00:00', '2026-01-11 10:00:00', '', 0, 'http://default-install.test/?p=109', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (120, 1, '2026-01-12 10:00:00', '2026-01-12 10:00:00', '<!-- wp:generateblocks/query {"uniqueId":"qy120a","tagName":"div","styles":{},"css":".gb-query-qy120a{margin-bottom:2em}","query":{"post_type":["post"],"posts_per_page":2,"stickyPosts":"only","post_status":["draft"]},"paginationType":"standard"} -->
<div class="gb-query gb-query-qy120a"><!-- wp:generateblocks/looper {"uniqueId":"q120l","tagName":"div","styles":{"display":"grid"},"css":".gb-looper-q120l{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));column-gap:20px}"} -->
<div class="gb-looper-q120l"><!-- wp:generateblocks/loop-item {"uniqueId":"q120i","tagName":"article","styles":{},"css":".gb-loop-item-q120i{padding:10px}"} -->
<article class="gb-loop-item gb-loop-item-q120i"><!-- wp:generateblocks/text {"uniqueId":"lt102a","tagName":"h3","styles":{},"css":".gb-text-lt102a{font-size:20px}"} -->
<h3 class="gb-text gb-text-lt102a"><a href="{{post_permalink}}">{{post_title}}</a></h3>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/text {"uniqueId":"lt102b","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-lt102b">Item {{post_date|dateFormat:Y}}</p>
<!-- /wp:generateblocks/text --></article>
<!-- /wp:generateblocks/loop-item --></div>
<!-- /wp:generateblocks/looper --><!-- wp:generateblocks/query-no-results -->
<!-- wp:generateblocks/text {"uniqueId":"q120n","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-q120n">Nothing found.</p>
<!-- /wp:generateblocks/text -->
<!-- /wp:generateblocks/query-no-results --><!-- wp:generateblocks/query-page-numbers {"uniqueId":"q120p","tagName":"div","styles":{},"css":".gb-query-page-numbers-q120p{display:flex;column-gap:5px}","midSize":1} -->
<div class="gb-query-page-numbers-q120p"></div>
<!-- /wp:generateblocks/query-page-numbers --></div>
<!-- /wp:generateblocks/query -->

<!-- wp:generateblocks/query {"uniqueId":"qy120b","tagName":"div","styles":{},"css":".gb-query-qy120b{margin-bottom:2em}","query":{"post_type":["post"],"posts_per_page":"2","offset":"1","stickyPosts":"ignore","tax_query":[{"taxonomy":"category","field":"term_id","terms":[1],"operator":"IN"},{"taxonomy":"post_tag","field":"term_id","terms":[99],"operator":"NOT IN"}],"date_query":[{"after":"2026-01-01","before":"","inclusive":true},{"relation":"or"}]},"paginationType":"standard"} -->
<div class="gb-query gb-query-qy120b"><!-- wp:generateblocks/looper {"uniqueId":"q121l","tagName":"div","styles":{"display":"grid"},"css":".gb-looper-q121l{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));column-gap:20px}"} -->
<div class="gb-looper-q121l"><!-- wp:generateblocks/loop-item {"uniqueId":"q121i","tagName":"article","styles":{},"css":".gb-loop-item-q121i{padding:10px}"} -->
<article class="gb-loop-item gb-loop-item-q121i"><!-- wp:generateblocks/text {"uniqueId":"lt102a","tagName":"h3","styles":{},"css":".gb-text-lt102a{font-size:20px}"} -->
<h3 class="gb-text gb-text-lt102a"><a href="{{post_permalink}}">{{post_title}}</a></h3>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/text {"uniqueId":"lt102b","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-lt102b">Item {{post_date|dateFormat:Y}}</p>
<!-- /wp:generateblocks/text --></article>
<!-- /wp:generateblocks/loop-item --></div>
<!-- /wp:generateblocks/looper --><!-- wp:generateblocks/query-no-results -->
<!-- wp:generateblocks/text {"uniqueId":"q121n","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-q121n">Nothing found.</p>
<!-- /wp:generateblocks/text -->
<!-- /wp:generateblocks/query-no-results --><!-- wp:generateblocks/query-page-numbers {"uniqueId":"q121p","tagName":"div","styles":{},"css":".gb-query-page-numbers-q121p{display:flex;column-gap:5px}","midSize":1} -->
<div class="gb-query-page-numbers-q121p"></div>
<!-- /wp:generateblocks/query-page-numbers --></div>
<!-- /wp:generateblocks/query -->

<!-- wp:generateblocks/query {"uniqueId":"qy120c","tagName":"div","styles":{},"css":".gb-query-qy120c{margin-bottom:2em}","query":{"post_type":["post"],"posts_per_page":"","order":"ASC","orderby":"title"},"paginationType":"standard"} -->
<div class="gb-query gb-query-qy120c"><!-- wp:generateblocks/looper {"uniqueId":"q122l","tagName":"div","styles":{"display":"grid"},"css":".gb-looper-q122l{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));column-gap:20px}"} -->
<div class="gb-looper-q122l"><!-- wp:generateblocks/loop-item {"uniqueId":"q122i","tagName":"article","styles":{},"css":".gb-loop-item-q122i{padding:10px}"} -->
<article class="gb-loop-item gb-loop-item-q122i"><!-- wp:generateblocks/text {"uniqueId":"lt102a","tagName":"h3","styles":{},"css":".gb-text-lt102a{font-size:20px}"} -->
<h3 class="gb-text gb-text-lt102a"><a href="{{post_permalink}}">{{post_title}}</a></h3>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/text {"uniqueId":"lt102b","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-lt102b">Item {{post_date|dateFormat:Y}}</p>
<!-- /wp:generateblocks/text --></article>
<!-- /wp:generateblocks/loop-item --></div>
<!-- /wp:generateblocks/looper --><!-- wp:generateblocks/query-no-results -->
<!-- wp:generateblocks/text {"uniqueId":"q122n","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-q122n">Nothing found.</p>
<!-- /wp:generateblocks/text -->
<!-- /wp:generateblocks/query-no-results --><!-- wp:generateblocks/query-page-numbers {"uniqueId":"q122p","tagName":"div","styles":{},"css":".gb-query-page-numbers-q122p{display:flex;column-gap:5px}","midSize":1} -->
<div class="gb-query-page-numbers-q122p"></div>
<!-- /wp:generateblocks/query-page-numbers --></div>
<!-- /wp:generateblocks/query -->

<!-- wp:generateblocks/query {"uniqueId":"qy120d","tagName":"div","styles":{},"css":".gb-query-qy120d{margin-bottom:2em}","query":{"post_type":["page"],"posts_per_page":1,"post_parent__in":[0],"orderby":"menu_order","order":"ASC"},"paginationType":"instant"} -->
<div class="gb-query gb-query-qy120d"><!-- wp:generateblocks/looper {"uniqueId":"q123l","tagName":"div","styles":{"display":"grid"},"css":".gb-looper-q123l{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));column-gap:20px}"} -->
<div class="gb-looper-q123l"><!-- wp:generateblocks/loop-item {"uniqueId":"q123i","tagName":"article","styles":{},"css":".gb-loop-item-q123i{padding:10px}"} -->
<article class="gb-loop-item gb-loop-item-q123i"><!-- wp:generateblocks/text {"uniqueId":"lt102a","tagName":"h3","styles":{},"css":".gb-text-lt102a{font-size:20px}"} -->
<h3 class="gb-text gb-text-lt102a"><a href="{{post_permalink}}">{{post_title}}</a></h3>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/text {"uniqueId":"lt102b","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-lt102b">Item {{post_date|dateFormat:Y}}</p>
<!-- /wp:generateblocks/text --></article>
<!-- /wp:generateblocks/loop-item --></div>
<!-- /wp:generateblocks/looper --><!-- wp:generateblocks/query-no-results -->
<!-- wp:generateblocks/text {"uniqueId":"q123n","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-q123n">Nothing found.</p>
<!-- /wp:generateblocks/text -->
<!-- /wp:generateblocks/query-no-results --><!-- wp:generateblocks/query-page-numbers {"uniqueId":"q123p","tagName":"div","styles":{},"css":".gb-query-page-numbers-q123p{display:flex;column-gap:5px}","midSize":1} -->
<div class="gb-query-page-numbers-q123p"></div>
<!-- /wp:generateblocks/query-page-numbers --></div>
<!-- /wp:generateblocks/query -->', 'GB query args', '', 'publish', 'closed', 'closed', '', 'gb-query-args', '', '', '2026-01-12 10:00:00', '2026-01-12 10:00:00', '', 0, 'http://default-install.test/?p=120', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (121, 1, '2026-01-13 10:00:00', '2026-01-13 10:00:00', '<!-- wp:generateblocks/media {"uniqueId":"ml121a","tagName":"img","styles":{},"css":".gb-media-ml121a{width:100px}","htmlAttributes":{"src":"https://example.com/a.png","alt":""},"linkHtmlAttributes":{"href":"https://example.com/?a=1&b=2","target":"_blank","data-x":"y\\"z"}} -->
<a href="https://example.com/?a=1&amp;b=2" target="_blank" data-x="y&quot;z"><img class="gb-media-ml121a" src="https://example.com/a.png" alt=""/></a>
<!-- /wp:generateblocks/media -->

<!-- wp:generateblocks/media {"uniqueId":"ml121b","tagName":"img","mediaId":150,"styles":{},"css":"","htmlAttributes":{"src":"http://default-install.test/wp-content/uploads/2026/01/a.jpg","alt":"Fixed"}} -->
<img class="gb-media-ml121b" src="http://default-install.test/wp-content/uploads/2026/01/a.jpg" alt="Fixed"/>
<!-- /wp:generateblocks/media -->

<!-- wp:generateblocks/text {"uniqueId":"ml121c","tagName":"a","styles":{},"css":"","htmlAttributes":{"href":"javascript:alert(1)","class":"x"}} -->
<a class="gb-text gb-text-ml121c" href="javascript:alert(1)" class="x">Link text</a>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/element {"uniqueId":"ml121d","tagName":"div","styles":{},"css":"","htmlAttributes":{"style":"color:red;background:url(\\"x\\")","data-json":"{\\"a\\":1}"}} -->
<div class="gb-element-ml121d" style="color:red;background:url("x")" data-json="{"a":1}"><!-- wp:generateblocks/text {"uniqueId":"ml121e","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-ml121e">In element</p>
<!-- /wp:generateblocks/text --></div>
<!-- /wp:generateblocks/element -->

<!-- wp:generateblocks/element {"uniqueId":"ml121f","tagName":"a","styles":{},"css":"","htmlAttributes":{"href":"/relative?x=1&y=2"}} -->
<a class="gb-element-ml121f" href="/relative?x=1&y=2"><!-- wp:generateblocks/text {"uniqueId":"ml121g","tagName":"span","styles":{},"css":""} -->
<span class="gb-text gb-text-ml121g">Element link</span>
<!-- /wp:generateblocks/text --></a>
<!-- /wp:generateblocks/element -->', 'GB media links', '', 'publish', 'closed', 'closed', '', 'gb-media-links', '', '', '2026-01-13 10:00:00', '2026-01-13 10:00:00', '', 0, 'http://default-install.test/?p=121', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (122, 1, '2026-01-14 10:00:00', '2026-01-14 10:00:00', '<!-- wp:generateblocks/query {"uniqueId":"qy122a","tagName":"div","query":{"post_type":["post"],"posts_per_page":1}} -->
<div><!-- wp:generateblocks/looper {"uniqueId":"q122l","tagName":"section","className":"extra-class","globalClasses":["g1","g2"],"styles":{"display":"flex"},"css":".gb-looper-q122l{display:flex}","anchor":"loop"} -->
<section><!-- wp:generateblocks/loop-item {"uniqueId":"q122i","tagName":"div"} -->
<div><!-- wp:generateblocks/text {"uniqueId":"q122t","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-q122t">{{post_title}}</p>
<!-- /wp:generateblocks/text --></div>
<!-- /wp:generateblocks/loop-item --></section>
<!-- /wp:generateblocks/looper --><!-- wp:generateblocks/query-page-numbers {"uniqueId":"q122p","tagName":"div","className":"pn","styles":{"gap":"4px"},"css":""} -->
<div></div>
<!-- /wp:generateblocks/query-page-numbers --><!-- wp:generateblocks/query-no-results -->
<!-- wp:generateblocks/text {"uniqueId":"q122n","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-q122n">none</p>
<!-- /wp:generateblocks/text -->
<!-- /wp:generateblocks/query-no-results --></div>
<!-- /wp:generateblocks/query -->

<!-- wp:generateblocks/grid {"uniqueId":"g122a","isDynamic":true,"blockVersion":3} -->
<!-- wp:generateblocks/container {"uniqueId":"c122b","isGrid":true,"gridId":"g122a","isDynamic":true,"isQueryLoopItem":true,"blockVersion":3} -->
<p>Item</p>
<!-- /wp:generateblocks/container -->
<!-- /wp:generateblocks/grid -->

<!-- wp:generateblocks/button-container {"uniqueId":"bc122a","isDynamic":true,"blockVersion":3} -->
<!-- wp:generateblocks/button {"uniqueId":"b122a","hasUrl":true,"blockVersion":3} -->
<a class="gb-button gb-button-b122a gb-button-text" href="https://example.com/[nothing]">Short</a>
<!-- /wp:generateblocks/button -->
<!-- /wp:generateblocks/button-container -->

<!-- wp:generateblocks/text {"uniqueId":"pp122a","tagName":"a","styles":{},"css":"","htmlAttributes":{"href":"http://{{post_permalink id:1}}"}} -->
<a class="gb-text gb-text-pp122a" href="http://{{post_permalink id:1}}">Proto</a>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"pp122b","tagName":"a","styles":{},"css":"","htmlAttributes":{"href":"https://{{post_permalink id:9999}}"}} -->
<a class="gb-text gb-text-pp122b" href="https://{{post_permalink id:9999}}">Empty</a>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/image {"uniqueId":"i122a","alignment":"floatLeft","alignmentTablet":"floatNone","alignmentMobile":"floatRight","blockVersion":2} -->
<figure class="gb-block-image gb-block-image-i122a"><img class="gb-image gb-image-i122a" src="https://example.com/i.png" alt=""/></figure>
<!-- /wp:generateblocks/image -->', 'GB edge cases', '', 'publish', 'closed', 'closed', '', 'gb-edge-cases', '', '', '2026-01-14 10:00:00', '2026-01-14 10:00:00', '', 0, 'http://default-install.test/?p=122', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (123, 1, '2026-01-15 10:00:00', '2026-01-15 10:00:00', '<!-- wp:generateblocks/query {"uniqueId":"qy123a","tagName":"div","styles":{},"css":"","query":{"post_type":["post"],"posts_per_page":2},"paginationType":"instant"} -->
<div class="gb-query gb-query-qy123a"><!-- wp:generateblocks/looper {"uniqueId":"q123l","tagName":"div","styles":{},"css":""} -->
<div class="gb-looper-q123l"><!-- wp:generateblocks/loop-item {"uniqueId":"q123i","tagName":"div","styles":{},"css":""} -->
<div class="gb-loop-item gb-loop-item-q123i"><!-- wp:generateblocks/text {"uniqueId":"q123t","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-q123t">{{post_title}}</p>
<!-- /wp:generateblocks/text --></div>
<!-- /wp:generateblocks/loop-item --></div>
<!-- /wp:generateblocks/looper --><!-- wp:generateblocks/text {"uniqueId":"q123p","tagName":"a","styles":{},"css":"","htmlAttributes":{"href":"{{previous_posts_page_url}}"}} -->
<a class="gb-text gb-text-q123p" href="{{previous_posts_page_url}}">Previous</a>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/text {"uniqueId":"q123n","tagName":"a","styles":{},"css":"","htmlAttributes":{"href":"{{next_posts_page_url}}","class":"next"}} -->
<a class="gb-text gb-text-q123n" href="{{next_posts_page_url}}" class="next">Next</a>
<!-- /wp:generateblocks/text --><!-- wp:generateblocks/query-page-numbers {"uniqueId":"q123x","tagName":"div","styles":{},"css":"","midSize":2} -->
<div class="gb-query-page-numbers-q123x"></div>
<!-- /wp:generateblocks/query-page-numbers --></div>
<!-- /wp:generateblocks/query -->', 'GB instant links', '', 'publish', 'closed', 'closed', '', 'gb-instant-links', '', '', '2026-01-15 10:00:00', '2026-01-15 10:00:00', '', 0, 'http://default-install.test/?p=123', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (124, 1, '2026-01-16 10:00:00', '2026-01-16 10:00:00', '<!-- wp:generateblocks/text {"uniqueId":"at124a","tagName":"a","styles":{},"css":"","htmlAttributes":{"href":"/file.pdf","download":""}} -->
<a class="gb-text gb-text-at124a" href="/file.pdf" download="">Download</a>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/media {"uniqueId":"at124b","tagName":"img","styles":{},"css":"","htmlAttributes":{"src":"/a.png","alt":""},"linkHtmlAttributes":{"href":"/a.png","download":"a.png"}} -->
<a href="/a.png" download="a.png"><img class="gb-media-at124b" src="/a.png" alt=""/></a>
<!-- /wp:generateblocks/media -->

<!-- wp:generateblocks/element {"uniqueId":"at124c","tagName":"div","styles":{},"css":"","htmlAttributes":{"data-a":"1"}} -->
<div class="gb-element-at124c" data-a="1"><style>.x{}</style><p>after style</p></div>
<!-- /wp:generateblocks/element -->

<!-- wp:generateblocks/element {"uniqueId":"at124d","tagName":"div","styles":{},"css":"","htmlAttributes":{}} -->
<div class="gb-element-at124d"><iframe srcdoc="<p>{{post_title id:1}}</p>" title="{{post_title id:1}}"></iframe></div>
<!-- /wp:generateblocks/element -->

<!-- wp:generateblocks/text {"uniqueId":"at124e","tagName":"p","styles":{},"css":"","htmlAttributes":{"data-{{post_title}}":"x","data-ok":"{{post_title id:1|case:lower}}"}} -->
<p class="gb-text gb-text-at124e" data-{{post_title}}="x" data-ok="{{post_title id:1|case:lower}}">Attr name</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"at124f","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-at124f"><span onmouseover="say(\'{{post_title id:1}}\')" data-t="{{post_title id:1}}">{{post_title id:1}}</span></p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/container {"uniqueId":"c124a","isDynamic":true,"blockVersion":4,"useInnerContainer":false,"tagName":"div","align":"full","htmlAttributes":[{"attribute":"data-x","value":"1"}]} -->
<p>Plain v4</p>
<!-- /wp:generateblocks/container -->

<!-- wp:generateblocks/container {"uniqueId":"c124b","isDynamic":true,"blockVersion":1,"isGrid":false,"outerContainer":"contained","innerContainer":"full","containerWidth":900} -->
<p>Old container</p>
<!-- /wp:generateblocks/container -->', 'GB attributes', '', 'publish', 'closed', 'closed', '', 'gb-attributes', '', '', '2026-01-16 10:00:00', '2026-01-16 10:00:00', '', 0, 'http://default-install.test/?p=124', 0, 'page', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (110, 1, '2026-01-20 10:00:00', '2026-01-20 10:00:00', '<!-- wp:generateblocks/text {"uniqueId":"ps110a","tagName":"p","styles":{},"css":".gb-text-ps110a{color:purple}"} -->
<p class="gb-text gb-text-ps110a">Post body {{post_title}}</p>
<!-- /wp:generateblocks/text -->', 'Second post', '', 'publish', 'open', 'closed', '', 'second-post', '', '', '2026-01-20 10:00:00', '2026-01-20 10:00:00', '', 0, 'http://default-install.test/?p=110', 0, 'post', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (111, 1, '2026-01-21 10:00:00', '2026-01-21 10:00:00', '<!-- wp:generateblocks/element {"uniqueId":"ps111a","tagName":"div","styles":{},"css":".gb-element-ps111a{padding:5px}"} -->
<div class="gb-element-ps111a"><!-- wp:generateblocks/text {"uniqueId":"ps111b","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-ps111b">Third</p>
<!-- /wp:generateblocks/text --></div>
<!-- /wp:generateblocks/element -->', 'Third post', 'A manual excerpt.', 'publish', 'open', 'closed', '', 'third-post', '', '', '2026-01-21 10:00:00', '2026-01-21 10:00:00', '', 0, 'http://default-install.test/?p=111', 0, 'post', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (112, 1, '2026-01-22 10:00:00', '2026-01-22 10:00:00', '<!-- wp:paragraph -->
<p>Plain fourth post.</p>
<!-- /wp:paragraph -->', 'Fourth post', '', 'publish', 'open', 'closed', '', 'fourth-post', '', '', '2026-01-22 10:00:00', '2026-01-22 10:00:00', '', 0, 'http://default-install.test/?p=112', 0, 'post', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (113, 1, '2026-01-23 10:00:00', '2026-01-23 10:00:00', '<!-- wp:generateblocks/text {"uniqueId":"ut113a","tagName":"p","styles":{},"css":""} -->
<p class="gb-text gb-text-ut113a">Title: {{post_title}} and {{post_date}}</p>
<!-- /wp:generateblocks/text -->

<!-- wp:generateblocks/text {"uniqueId":"ut113b","tagName":"a","styles":{},"css":"","htmlAttributes":{"href":"{{post_permalink}}"}} -->
<a class="gb-text gb-text-ut113b" href="{{post_permalink}}">Link</a>
<!-- /wp:generateblocks/text -->', 'Untrusted post', '', 'publish', 'open', 'closed', '', 'untrusted-post', '', '', '2026-01-23 10:00:00', '2026-01-23 10:00:00', '', 0, 'http://default-install.test/?p=113', 0, 'post', '', 0);
INSERT INTO wp_posts (ID, post_author, post_date, post_date_gmt, post_content, post_title, post_excerpt, post_status, comment_status, ping_status, post_password, post_name, to_ping, pinged, post_modified, post_modified_gmt, post_content_filtered, post_parent, guid, menu_order, post_type, post_mime_type, comment_count) VALUES (150, 1, '2026-01-15 10:00:00', '2026-01-15 10:00:00', 'Image description', 'Image title', 'Image caption', 'inherit', 'open', 'closed', '', 'image-title', '', '', '2026-01-15 10:00:00', '2026-01-15 10:00:00', '', 110, 'http://default-install.test/wp-content/uploads/2026/01/a.jpg', 0, 'attachment', 'image/jpeg', 0);
INSERT INTO wp_postmeta (post_id, meta_key, meta_value) VALUES (150, '_wp_attached_file', '2026/01/a.jpg'), (150, '_wp_attachment_image_alt', 'Alt \"text\"'), (150, '_wp_attachment_metadata', 'a:4:{s:5:"width";i:800;s:6:"height";i:600;s:4:"file";s:13:"2026/01/a.jpg";s:5:"sizes";a:1:{s:9:"thumbnail";a:4:{s:4:"file";s:13:"a-150x150.jpg";s:5:"width";i:150;s:6:"height";i:150;s:9:"mime-type";s:10:"image/jpeg";}}}'), (110, '_thumbnail_id', '150'), (113, '_generateblocks_untrusted_dynamic_content', '1');
INSERT INTO wp_comments (comment_ID, comment_post_ID, comment_author, comment_author_email, comment_author_url, comment_author_IP, comment_date, comment_date_gmt, comment_content, comment_karma, comment_approved, comment_agent, comment_type, comment_parent, user_id) VALUES (100, 110, 'A', 'a@example.com', '', '127.0.0.1', '2026-01-21 10:00:00', '2026-01-21 10:00:00', 'One', 0, '1', '', 'comment', 0, 0), (101, 110, 'B', 'b@example.com', '', '127.0.0.1', '2026-01-21 11:00:00', '2026-01-21 11:00:00', 'Two', 0, '1', '', 'comment', 0, 0);
UPDATE wp_posts SET comment_count = 2 WHERE ID = 110;
UPDATE wp_options SET option_value = 'a:1:{i:0;i:111;}' WHERE option_name = 'sticky_posts';
INSERT INTO wp_term_relationships (object_id, term_taxonomy_id, term_order) VALUES (110, 1, 0);
INSERT INTO wp_term_relationships (object_id, term_taxonomy_id, term_order) VALUES (111, 1, 0);
INSERT INTO wp_term_relationships (object_id, term_taxonomy_id, term_order) VALUES (112, 1, 0);
INSERT INTO wp_term_relationships (object_id, term_taxonomy_id, term_order) VALUES (113, 1, 0);
UPDATE wp_term_taxonomy SET count = count + 4 WHERE term_taxonomy_id = 1;
