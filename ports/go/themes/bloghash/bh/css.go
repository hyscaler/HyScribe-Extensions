// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import "strings"

// The CSS of Bloghash_Dynamic_Styles, as the host serves the theme: the
// uploads folder is not the theme's to write, so PHP's inline mode is the
// one ported, its CSS added to bloghash-styles. The Customizer preview's
// branches are left out: the host has no Customizer.

func init() {
	action("bloghash_enqueue_scripts", 99, 0, func([]V) { printDynamicStyle() })
	filter("bloghash_dynamic_styles", 6, 1, func(a []V) V { return S(dsButtonStyles(a[0].String())) })
}

// printDynamicStyle is Bloghash_Dynamic_Styles::print_dynamic_style().
func printDynamicStyle() {
	site.fail("wp_add_inline_style", site.h.AddInline(false, "bloghash-styles", dynamicCSS(), false))
}

// dynamicCSS is Bloghash_Dynamic_Styles::get_css(), once per request.
func dynamicCSS() string {
	return once("dynamic css", func() V { return S(dsGetCSS()) }).String()
}

// mediaQuery opens and closes the media query of a device's value.
func mediaQuery(device string) (string, string) {
	switch device {
	case "tablet":
		return "@media only screen and (max-width: 768px) {", "}"
	case "mobile":
		return "@media only screen and (max-width: 480px) {", "}"
	}
	return "", ""
}

// intS is intval() as a string.
func intS(v V) string { return itoa(v.Int()) }

// floatS is floatval() as a string.
func floatS(v V) string { return F(v.Float()).String() }

// dsGetCSS is get_css(): PHP deletes the Google fonts transient first, so
// the fonts are those this CSS asks for.
func dsGetCSS() string {
	site.values["google fonts"] = NewArray()
	css := ""

	// Dark Mode.
	if widgets := opt("header_widgets"); widgets.K == Arr {
		for _, value := range widgets.Values() {
			if Loose(value.Get("type"), S("darkmode")) || optB("dark_mode") {
				head := sanitizeColor(opt("headings_color"))
				css = `
							[data-darkmode=dark]:root {
								--bloghash-white: ` + head + `;
								--bloghash-secondary: #fff;
							}
							[data-darkmode=dark] select option {
								background: rgba(0, 0, 0, 0.3);
  								color: #fff;
							}
							[data-darkmode=dark] .entry-media > a .entry-media-icon .bloghash-icon,
							[data-darkmode=dark] .entry-media > a .entry-media-icon svg,
							[data-darkmode=dark] #bloghash-scroll-top svg,
							[data-darkmode=dark] .navigation .nav-links .page-numbers svg,
							[data-darkmode=dark] .navigation .nav-links .page-numbers:hover svg,
							[data-darkmode=dark] .using-keyboard .navigation .nav-links .page-numbers:focus svg {
								fill: #fff;
							}
							[data-darkmode=dark] .bloghash-post-item .bloghash-post-content .bloghash-btn,
							[data-darkmode=dark] .wp-block-search .wp-block-search__button {
								--bloghash-white: #fff;
								--bloghash-secondary: #000;
							}
							[data-darkmode=dark] .bloghash-btn.btn-white.btn-outline:hover,
							[data-darkmode=dark] .using-keyboard .bloghash-btn.btn-white.btn-outline:focus {
								--bloghash-secondary: #fff;
							}
							[data-darkmode=dark] #comments a,
							[data-darkmode=dark] #colophon .search-form .search-submit,
							[data-darkmode=dark] #main .search-form .search-submit,
							[data-darkmode=dark] .content-area a:not(.bloghash-btn,.showcoupon,.wp-block-button__link):hover,
							[data-darkmode=dark] #secondary .hester-core-custom-list-widget .bloghash-entry a:not(.bloghash-btn):hover,
							[data-darkmode=dark] .bloghash-breadcrumbs a:hover,
							[data-darkmode=dark] #add_payment_method table.cart td.actions .coupon .input-text:focus,
							[data-darkmode=dark] .woocommerce-cart table.cart td.actions .coupon .input-text:focus,
							[data-darkmode=dark] .woocommerce-checkout table.cart td.actions .coupon .input-text:focus,
							[data-darkmode=dark] .woocommerce div.product #reviews #comments ol.commentlist li .comment-text p.meta strong,
							[data-darkmode=dark] input[type="date"]:focus,
							[data-darkmode=dark] input[type="email"]:focus,
							[data-darkmode=dark] input[type="password"]:focus,
							[data-darkmode=dark] input[type="search"]:focus,
							[data-darkmode=dark] input[type="tel"]:focus,
							[data-darkmode=dark] input[type="text"]:focus,
							[data-darkmode=dark] input[type="url"]:focus,
							[data-darkmode=dark] textarea:focus,
							[data-darkmode=dark] .entry-media > a .entry-media-icon .bloghash-icon,
							[data-darkmode=dark] .entry-media > a .entry-media-icon svg,
							[data-darkmode=dark] .navigation .nav-links .page-numbers:hover button,
							[data-darkmode=dark] .using-keyboard .navigation .nav-links .page-numbers:focus button,
							[data-darkmode=dark] .navigation .nav-links .page-numbers:not(.prev, .next).current,
							[data-darkmode=dark] .navigation .nav-links .page-numbers:not(.prev, .next):hover,
							[data-darkmode=dark] .using-keyboard .navigation .nav-links .page-numbers:not(.prev, .next):focus,
							[data-darkmode=dark] .page-links a:hover span,
							[data-darkmode=dark] .using-keyboard .page-links a:focus span,
							[data-darkmode=dark] .page-links > span,
							[data-darkmode=dark] .bloghash-btn.btn-text-1:hover,
							[data-darkmode=dark] .bloghash-btn.btn-text-1:focus,
							[data-darkmode=dark] .btn-text-1:hover,
							[data-darkmode=dark] .btn-text-1:focus,
							[data-darkmode=dark] .bloghash-header-widgets .bloghash-search-simple .bloghash-search-form button:not(.bloghash-search-close),
							[data-darkmode=dark] #bloghash-header,
							[data-darkmode=dark] .bloghash-header-widgets a:not(.bloghash-btn),
							[data-darkmode=dark] .bloghash-logo a,
							[data-darkmode=dark] .bloghash-hamburger,
							[data-darkmode=dark] h1,
							[data-darkmode=dark] h2,
							[data-darkmode=dark] h3,
							[data-darkmode=dark] h4,
							[data-darkmode=dark] h5,
							[data-darkmode=dark] h6,
							[data-darkmode=dark] .h1,
							[data-darkmode=dark] .h2,
							[data-darkmode=dark] .h3,
							[data-darkmode=dark] .h4,
							[data-darkmode=dark] .bloghash-logo .site-title,
							[data-darkmode=dark] .error-404 .page-header h1,
							[data-darkmode=dark] body,
							[data-darkmode=dark] #bloghash-header .bloghash-nav li > a {
								color: #fff;
							}
							[data-darkmode=dark] .woocommerce table.my_account_orders thead th,
							[data-darkmode=dark] .woocommerce table.woocommerce-table--order-downloads thead th,
							[data-darkmode=dark] .woocommerce table.woocommerce-table--order-details thead th,
							[data-darkmode=dark] .bloghash-cart-item .bloghash-x,
							[data-darkmode=dark] .woocommerce form.login .lost_password a,
							[data-darkmode=dark] .woocommerce form.register .lost_password a,
							[data-darkmode=dark] .woocommerce a.remove,
							[data-darkmode=dark] #add_payment_method .cart-collaterals .cart_totals .woocommerce-shipping-destination,
							[data-darkmode=dark] .woocommerce-cart .cart-collaterals .cart_totals .woocommerce-shipping-destination,
							[data-darkmode=dark] .woocommerce-checkout .cart-collaterals .cart_totals .woocommerce-shipping-destination,
							[data-darkmode=dark] .woocommerce ul.products li.product .bloghash-loop-product__category-wrap a,
							[data-darkmode=dark] .woocommerce ul.products li.product .bloghash-loop-product__category-wrap,
							[data-darkmode=dark] .woocommerce .woocommerce-checkout-review-order table.shop_table thead th,
							[data-darkmode=dark] #add_payment_method #payment div.payment_box,
							[data-darkmode=dark] .woocommerce-cart #payment div.payment_box,
							[data-darkmode=dark] .woocommerce-checkout #payment div.payment_box,
							[data-darkmode=dark] #add_payment_method #payment ul.payment_methods .about_paypal,
							[data-darkmode=dark] .woocommerce-cart #payment ul.payment_methods .about_paypal,
							[data-darkmode=dark] .woocommerce-checkout #payment ul.payment_methods .about_paypal,
							[data-darkmode=dark] .woocommerce table dl,
							[data-darkmode=dark] .woocommerce table .wc-item-meta,
							[data-darkmode=dark] .widget.woocommerce .reviewer,
							[data-darkmode=dark] .woocommerce.widget_shopping_cart .cart_list li a.remove::before,
							[data-darkmode=dark] .woocommerce .widget_shopping_cart .cart_list li a.remove::before,
							[data-darkmode=dark] .woocommerce .widget_shopping_cart .cart_list li .quantity,
							[data-darkmode=dark] .woocommerce.widget_shopping_cart .cart_list li .quantity,
							[data-darkmode=dark] .woocommerce div.product .woocommerce-product-rating .woocommerce-review-link,
							[data-darkmode=dark] .woocommerce div.product .woocommerce-tabs table.shop_attributes td,
							[data-darkmode=dark] .woocommerce div.product .product_meta > span span:not(.bloghash-woo-meta-title),
							[data-darkmode=dark] .woocommerce div.product .product_meta > span a,
							[data-darkmode=dark] .woocommerce .star-rating::before,
							[data-darkmode=dark] .woocommerce div.product #reviews #comments ol.commentlist li .comment-text p.meta,
							[data-darkmode=dark] .ywar_review_count,
							[data-darkmode=dark] .woocommerce .add_to_cart_inline del,
							[data-darkmode=dark] .woocommerce div.product p.price del,
							[data-darkmode=dark] .woocommerce div.product span.price del,
							[data-darkmode=dark] .woocommerce #yith-wcwl-form table.shop_table thead,
							[data-darkmode=dark] .woocommerce .woocommerce-cart-form table.shop_table thead,
							[data-darkmode=dark] .woocommerce .woocommerce-checkout-review-order table.shop_table thead,
							[data-darkmode=dark] .woocommerce div.product .woocommerce-tabs ul.tabs li a,
							[data-darkmode=dark] .woocommerce-message,
							[data-darkmode=dark] .woocommerce-error,
							[data-darkmode=dark] .woocommerce-info,
							[data-darkmode=dark] .woocommerce-message,
							[data-darkmode=dark] .woocommerce div.product .woocommerce-tabs ul.tabs li:not(.active) a:hover,
							[data-darkmode=dark] .woocommerce div.product .woocommerce-tabs ul.tabs li:not(.active) a:focus,
							[data-darkmode=dark] .woocommerce #yith-wcwl-form table.shop_table,
							[data-darkmode=dark] .woocommerce .woocommerce-cart-form table.shop_table,
							[data-darkmode=dark] .woocommerce .woocommerce-checkout-review-order table.shop_table,
							[data-darkmode=dark] .bloghash-btn.btn-text-1,
							[data-darkmode=dark] .btn-text-1,
							[data-darkmode=dark] .comment-form .comment-notes,
							[data-darkmode=dark] #comments .no-comments,
							[data-darkmode=dark] #page .wp-caption .wp-caption-text,
							[data-darkmode=dark] #comments .comment-meta,
							[data-darkmode=dark] .comments-closed,
							[data-darkmode=dark] .entry-meta,
							[data-darkmode=dark] .bloghash-entry cite,
							[data-darkmode=dark] legend,
							[data-darkmode=dark] .bloghash-page-header-description,
							[data-darkmode=dark] .page-links em,
							[data-darkmode=dark] .site-content .page-links em,
							[data-darkmode=dark] .single .entry-footer .last-updated,
							[data-darkmode=dark] .single .post-nav .post-nav-title,
							[data-darkmode=dark] #main .widget_recent_comments span,
							[data-darkmode=dark] #main .widget_recent_entries span,
							[data-darkmode=dark] #main .widget_calendar table > caption,
							[data-darkmode=dark] .post-thumb-caption,
							[data-darkmode=dark] .wp-block-image figcaption,
							[data-darkmode=dark] .wp-block-embed figcaption {
								color: rgba(255,255,255,0.7);
							}
							[data-darkmode=dark] #bloghash-header .bloghash-nav .children li.current_page_ancestor > a,
							[data-darkmode=dark] #bloghash-header .bloghash-nav .children li.current_page_item > a,
							[data-darkmode=dark] #bloghash-header .bloghash-nav .children li:hover > a,
							[data-darkmode=dark] #bloghash-header .bloghash-nav .sub-menu li.current-menu-ancestor > a,
							[data-darkmode=dark] #bloghash-header .bloghash-nav .sub-menu li.current-menu-item > a,
							[data-darkmode=dark] #bloghash-header .bloghash-nav .sub-menu li:hover > a {
								color: rgba(255,255,255,0.7) !important;
							}
							[data-darkmode=dark] .entry-meta .entry-meta-elements > span::before {
								background-color: rgba(255, 255, 255, 0.25);
							}

							[data-darkmode=dark] .bloghash-post-gallery .swiper-button-prev,
							[data-darkmode=dark] .bloghash-post-gallery .swiper-button-next,
							[data-darkmode=dark] .bloghash-vertical-slider .swiper-button-prev,
							[data-darkmode=dark] .bloghash-vertical-slider .swiper-button-next,
							[data-darkmode=dark] .bloghash-horizontal-slider .swiper-button-prev,
							[data-darkmode=dark] .bloghash-horizontal-slider .swiper-button-next,
							[data-darkmode=dark] .woocommerce #yith-wcwl-form table.shop_table th:first-child,
							[data-darkmode=dark] .woocommerce #yith-wcwl-form table.shop_table td:first-child,
							[data-darkmode=dark] .woocommerce .woocommerce-cart-form table.shop_table th:first-child,
							[data-darkmode=dark] .woocommerce .woocommerce-cart-form table.shop_table td:first-child,
							[data-darkmode=dark] .woocommerce .woocommerce-checkout-review-order table.shop_table th:first-child,
							[data-darkmode=dark] .woocommerce .woocommerce-checkout-review-order table.shop_table td:first-child,
							[data-darkmode=dark] .woocommerce #yith-wcwl-form table.shop_table td,
							[data-darkmode=dark] .woocommerce .woocommerce-cart-form table.shop_table td,
							[data-darkmode=dark] .woocommerce .woocommerce-checkout-review-order table.shop_table td,
							[data-darkmode=dark] .woocommerce #yith-wcwl-form table.shop_table tr:nth-last-child(2) td,
							[data-darkmode=dark] .woocommerce .woocommerce-cart-form table.shop_table tr:nth-last-child(2) td,
							[data-darkmode=dark] .woocommerce .cart_totals table.shop_table,
							[data-darkmode=dark] .woocommerce .cart_totals table.shop_table th,
							[data-darkmode=dark] .woocommerce .cart_totals table.shop_table td,
							[data-darkmode=dark] .bloghash-header-layout-5 #masthead+#main .bloghash-breadcrumbs,
							[data-darkmode=dark] #bloghash-header-inner,
							[data-darkmode=dark] .page-header {
								border-color: rgba(255,255,255,0.08);
							}
							html[data-darkmode=dark] body,
							[data-darkmode=dark] .select2-dropdown,
							[data-darkmode=dark] .bloghash-header-layout-5 #masthead+#main .bloghash-breadcrumbs,
							[data-darkmode=dark] #add_payment_method #payment ul.payment_methods li:not(.woocommerce-notice),
							[data-darkmode=dark] .woocommerce-cart #payment ul.payment_methods li:not(.woocommerce-notice),
							[data-darkmode=dark] .woocommerce-checkout #payment ul.payment_methods li:not(.woocommerce-notice),
							html[data-darkmode=dark] .woocommerce div.product .woocommerce-tabs table.shop_attributes,
							[data-darkmode=dark] .bloghash-header-layout-6 .bloghash-nav-container,
							[data-darkmode=dark] .bloghash-header-layout-4 .bloghash-nav-container,
							[data-darkmode=dark] .bloghash-header-layout-3 .bloghash-nav-container,
							[data-darkmode=dark] #bloghash-header-inner {
								background: ` + head + `;
							}
							[data-darkmode=dark] .page-header,
							[data-darkmode=dark] .select2-container--default .select2-selection--single,
							[data-darkmode=dark] .woocommerce .woocommerce-checkout-review-order table.shop_table,
							[data-darkmode=dark] .woocommerce #yith-wcwl-form table.shop_table thead th,
							[data-darkmode=dark] .woocommerce .woocommerce-cart-form table.shop_table thead th,
							[data-darkmode=dark] .woocommerce .woocommerce-checkout-review-order table.shop_table thead th,
							[data-darkmode=dark] .woocommerce .cart_totals table.shop_table .order-total th,
							[data-darkmode=dark] .woocommerce .cart_totals table.shop_table .order-total td,
							[data-darkmode=dark] .woocommerce div.product .woocommerce-tabs .wc-tab,
							[data-darkmode=dark] .woocommerce div.product #reviews #comments .comment_container,
							[data-darkmode=dark] #page .woocommerce-error,
							[data-darkmode=dark] #page .woocommerce-info,
							[data-darkmode=dark] #page .woocommerce-message,
							[data-darkmode=dark] .woocommerce div.product .woocommerce-tabs ul.tabs::before,
							[data-darkmode=dark] .woocommerce div.product .woocommerce-tabs ul.tabs::after,
							[data-darkmode=dark] .bloghash-layout__boxed-separated .ticker-slider-items,
							[data-darkmode=dark] .bloghash-card__boxed .bloghash-card-items,
							[data-darkmode=dark] .bloghash-layout__framed #page,
							[data-darkmode=dark] .bloghash-layout__boxed #page,
							[data-darkmode=dark] .bloghash-layout__boxed-separated:not(.blog, .archive, .category, .search-results) #comments,
							[data-darkmode=dark] .bloghash-layout__boxed-separated:not(.blog, .archive, .category, .search-results) #content > article,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.author .author-box,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.single #content > article,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.bloghash-sidebar-style-2 #secondary .bloghash-widget,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.bloghash-sidebar-style-2 .elementor-widget-sidebar .bloghash-widget,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.page .bloghash-article,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.archive .bloghash-article,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.blog .bloghash-article,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.search-results .bloghash-article,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.category .bloghash-article {
								background-color: rgba(0,0,0,0.3);
							}
							[data-darkmode=dark] .woocommerce ul.products li.product:hover,
							[data-darkmode=dark] .woocommerce ul.products li.product:focus-within,
							[data-darkmode=dark] .bloghash-layout__framed #page,
							[data-darkmode=dark] .bloghash-layout__boxed #page {
								-webkit-box-shadow: 0 0 3.5rem rgba(0, 0, 0, 0.4);
								box-shadow: 0 0 3.5rem rgba(0, 0, 0, 0.4);
							}
							[data-darkmode=dark] .bloghash-btn.btn-text-1 > span::before {
								background-color: #fff;
							}
							[data-darkmode=dark] .woocommerce .quantity .bloghash-woo-minus:not(:hover, :focus),
							[data-darkmode=dark] .woocommerce .quantity .bloghash-woo-plus:not(:hover, :focus) {
								color: ` + head + ` !important;
							}
							[data-darkmode=dark] .bloghash-card__boxed .bloghash-card-items,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.bloghash-sidebar-style-2 #secondary .bloghash-widget,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.archive article.bloghash-article,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.blog article.bloghash-article,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.category article.bloghash-article,
							[data-darkmode=dark] .bloghash-layout__boxed-separated.search-results article.bloghash-article {
								border-color: rgba(190,190,190,0.30);
							}
							[data-darkmode=dark] .bloghash-social-nav.rounded > ul > li > a > span:not(.screen-reader-text) {
								background-color: rgba(190,190,190,0.30);
							}
							[data-darkmode=dark] .bloghash-blog-layout-1 .bloghash-article .entry-thumb-image .entry-media {
								background-color: rgba(39,39,39,.75);
							}
							@media screen and (max-width: ` + intS(opt("main_nav_mobile_breakpoint")) + `px) {
								[data-darkmode=dark] .bloghash-layout__boxed-separated #page {
									background-color: rgba(0,0,0,0.3);
								}
								[data-darkmode=dark] #bloghash-header-inner .site-navigation > ul li {
									border-bottom-color: rgba(255,255,255,0.08);
								}
								[data-darkmode=dark] #bloghash-header-inner .site-navigation {
									background: ` + head + `;
								}
								[data-darkmode=dark] .bloghash-mobile-toggen,
								[data-darkmode=dark] #bloghash-header-inner .bloghash-nav {
									color: rgba(255,255,255,0.7);
								}
								[data-darkmode=dark] #bloghash-header-inner .bloghash-nav .menu-item-has-children > a > span,
								[data-darkmode=dark] #bloghash-header-inner .bloghash-nav .page_item_has_children > a > span {
									border-right-color: rgba(255,255,255,0.08);
								}
								[data-darkmode=dark] #bloghash-header-inner .site-navigation > ul .sub-menu {
									background: rgba(0,0,0,0.3);
								}
							}
							`
			}
		}
	}

	for _, category := range categories().Values() {
		termID := category.Get("term_id")
		catColor := opt("category_color_" + strings.ToLower(termID.String()))
		css += `
				.post-category .cat-links a.cat-` + itoa(absint(termID)) + ` {
					--bloghash-primary: ` + sanitizeColor(catColor) + `;
					--bloghash-primary_80: ` + sanitizeColor(luminance(catColor, .80)) + `;
				}`
	}

	accent := opt("accent_color")
	css += `
				:root {
					--bloghash-primary: ` + sanitizeColor(accent) + `;
					--bloghash-primary_80: ` + sanitizeColor(luminance(accent, .80)) + `;
					--bloghash-primary_15: ` + sanitizeColor(luminance(accent, .15)) + `;
					--bloghash-primary_27: ` + sanitizeColor(S(hex2rgba(accent, .27))) + `;
					--bloghash-primary_10: ` + sanitizeColor(S(hex2rgba(accent, .10))) + `;
				}
			`

	if optB("blog_zig_zag") {
		css += `.bloghash-blog-horizontal .col-xs-12:nth-child(even) .bloghash-article:not(.format-quote) .bloghash-blog-entry-wrapper {
					flex-direction: row-reverse;
				}
				@media only screen and (min-width: 869px) {
					.bloghash-blog-horizontal .col-xs-12:nth-child(even) .bloghash-article:not(.format-quote) .bloghash-blog-entry-wrapper.bloghash-thumb-left .entry-media {
						margin-left: 3rem;
						margin-right: 0;
					}
				}`
	}

	layout := opt("header_layout")
	layout3, layout4, layout6 := "", "", ""
	if layout.Is("layout-3") {
		layout3 = `

					.bloghash-header-layout-3 .bloghash-logo-container > .bloghash-container {
						flex-wrap: wrap;
					}

					.bloghash-header-layout-3 .bloghash-logo-container .bloghash-logo > .logo-inner {
						align-items: flex-start;
					}
					
					.bloghash-header-layout-3 .bloghash-logo-container .bloghash-logo {
						order: 0;
						align-items: flex-start;
						flex-basis: auto;
						margin-left: 0;
					}

					.bloghash-header-layout-3 .bloghash-logo-container .bloghash-header-element {
						flex-basis: auto;
					}

					.bloghash-header-layout-3 .bloghash-logo-container .bloghash-mobile-nav {
						order: 5;
					}

					.bloghash-header-layout-3 .bloghash-widget-location-left .dropdown-item {
						left: auto;
						right: -7px;
					}

					.bloghash-header-layout-3 .bloghash-widget-location-left .dropdown-item::after {
						left: auto;
						right: 8px;
					}

				`
	}
	if layout.Is("layout-4") {
		layout4 = `

					.bloghash-header-layout-4 .bloghash-logo-container > .bloghash-container {
						flex-wrap: wrap;
					}

					.bloghash-header-layout-4 .bloghash-logo-container .bloghash-logo > .logo-inner {
						align-items: flex-start;
					}
					
					.bloghash-header-layout-4 .bloghash-logo-container .bloghash-logo {
						order: 0;
						align-items: flex-start;
						flex-basis: auto;
						margin-left: 0;
					}

					.bloghash-header-layout-4 .bloghash-logo-container .bloghash-header-element {
						flex-basis: auto;
					}

					.bloghash-header-layout-4 .bloghash-logo-container .bloghash-mobile-nav {
						order: 5;
					}

					.bloghash-header-layout-4 .bloghash-widget-location-left .dropdown-item {
						left: auto;
						right: -7px;
					}

					.bloghash-header-layout-4 .bloghash-widget-location-left .dropdown-item::after {
						left: auto;
						right: 8px;
					}

					.bloghash-header-layout-4 .bloghash-logo-container .bloghash-widget-location-right {
						-js-display: flex;
						display: -webkit-box;
						display: -ms-flexbox;
						display: flex;
					}

					.bloghash-header-layout-4 .bloghash-nav-container .bloghash-header-element {
						display: none;
					}

				`
	}
	if layout.Is("layout-6") {
		layout6 = `

					.bloghash-header-layout-6 .bloghash-logo-container > .bloghash-container {
						flex-wrap: wrap;
					}

					.bloghash-header-layout-6 .bloghash-logo-container .bloghash-logo > .logo-inner {
						align-items: flex-start;
					}
					
					.bloghash-header-layout-6 .bloghash-logo-container .bloghash-logo {
						order: 0;
						align-items: flex-start;
						flex-basis: auto;
						margin-left: 0;
					}

					.bloghash-header-layout-6 .bloghash-logo-container .bloghash-header-element {
						flex-basis: auto;
					}

					.bloghash-header-layout-6 .bloghash-logo-container .bloghash-mobile-nav {
						order: 5;
					}

					.bloghash-header-layout-6 .bloghash-widget-location-left .dropdown-item {
						left: auto;
						right: -7px;
					}

					.bloghash-header-layout-6 .bloghash-widget-location-left .dropdown-item::after {
						left: auto;
						right: 8px;
					}

					.bloghash-header-layout-6 .bloghash-logo-container .bloghash-widget-location-right {
						-js-display: flex;
						display: -webkit-box;
						display: -ms-flexbox;
						display: flex;
					}

					.bloghash-header-layout-6 .bloghash-nav-container .bloghash-header-element {
						display: none;
					}

				`
	}

	css += dsDesignOptions("#bloghash-topbar", "top_bar_background", "background")
	css += dsDesignOptions("#bloghash-topbar", "top_bar_border", "border")
	css += dsDesignOptions(".bloghash-topbar-widget", "top_bar_border", "separator_color")
	topbar := opt("top_bar_text_color")
	if c := topbar.Get("text-color"); Truthy(c) {
		css += "#bloghash-topbar { color: " + sanitizeColor(c) + "; }"
	}
	if c := topbar.Get("link-color"); Truthy(c) {
		css += `
					.bloghash-topbar-widget__text a,
					.bloghash-topbar-widget .bloghash-nav > ul > li > a,
					.bloghash-topbar-widget__socials .bloghash-social-nav > ul > li > a,
					#bloghash-topbar .bloghash-topbar-widget__text .bloghash-icon { 
						color: ` + sanitizeColor(c) + `; }
				`
	}
	if c := topbar.Get("link-hover-color"); Truthy(c) {
		css += `
					#bloghash-topbar .bloghash-nav > ul > li > a:hover,
					.using-keyboard #bloghash-topbar .bloghash-nav > ul > li > a:focus,
					#bloghash-topbar .bloghash-nav > ul > li.menu-item-has-children:hover > a,
					#bloghash-topbar .bloghash-nav > ul > li.current-menu-item > a,
					#bloghash-topbar .bloghash-nav > ul > li.current-menu-ancestor > a,
					#bloghash-topbar .bloghash-topbar-widget__text a:hover,
					#bloghash-topbar .bloghash-social-nav > ul > li > a .bloghash-icon.bottom-icon { 
						color: ` + sanitizeColor(c) + `; }
				`
	}

	css += dsDesignOptions("#bloghash-header-inner", "header_background", "background")
	header := opt("header_text_color")
	if c := header.Get("text-color"); Truthy(c) {
		css += ".bloghash-logo .site-description { color: " + sanitizeColor(c) + "; }"
	}
	if c := header.Get("link-color"); Truthy(c) {
		css += `
					#bloghash-header,
					.bloghash-header-widgets a:not(.bloghash-btn),
					.bloghash-logo a,
					.bloghash-hamburger { 
						color: ` + sanitizeColor(c) + `; }
				`
	}
	if c := header.Get("link-hover-color"); Truthy(c) {
		css += `
					.bloghash-header-widgets a:not(.bloghash-btn):hover, 
					#bloghash-header-inner .bloghash-header-widgets .bloghash-active,
					.bloghash-logo .site-title a:hover, 
					.bloghash-hamburger:hover, 
					.is-mobile-menu-active .bloghash-hamburger,
					#bloghash-header-inner .bloghash-nav > ul > li > a:hover,
					#bloghash-header-inner .bloghash-nav > ul > li.menu-item-has-children:hover > a,
					#bloghash-header-inner .bloghash-nav > ul > li.current-menu-item > a,
					#bloghash-header-inner .bloghash-nav > ul > li.current-menu-ancestor > a,
					#bloghash-header-inner .bloghash-nav > ul > li.page_item_has_children:hover > a,
					#bloghash-header-inner .bloghash-nav > ul > li.current_page_item > a,
					#bloghash-header-inner .bloghash-nav > ul > li.current_page_ancestor > a {
						color: ` + sanitizeColor(c) + `;
					}
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li > a:hover,
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.menu-item-has-children:hover > a,
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.current-menu-item > a,
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.current-menu-ancestor > a,
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.page_item_has_children:hover > a,
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.current_page_item > a,
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.current_page_ancestor > a {
						color: ` + sanitizeColor(c) + `;
						border-color: ` + sanitizeColor(c) + `;
					}
				`
	}
	css += dsDesignOptions("#bloghash-header-inner", "header_border", "border")
	css += dsDesignOptions(".bloghash-header-widget", "header_border", "separator_color")

	css += `
				@media screen and (max-width: ` + intS(opt("main_nav_mobile_breakpoint")) + `px) {

					#bloghash-header-inner .bloghash-nav {
						display: none;
						color: #000;
					}
					.bloghash-mobile-toggen,
					.bloghash-mobile-nav {
						display: inline-flex;
					}

					#bloghash-header-inner {
						position: relative;
					}

					#bloghash-header-inner .bloghash-nav > ul > li > a {
						color: inherit;
					}

					#bloghash-header-inner .bloghash-nav-container {
						position: static;
						border: none;
					}

					#bloghash-header-inner .site-navigation {
						display: none;
						position: absolute;
						top: 100%;
						width: 100%;
						height: 100%;
						min-height: 100vh;
						left: 0;
						right: 0;
						margin: -1px 0 0;
						background: #FFF;
						border-top: 1px solid #eaeaea;
						box-shadow: 0 15px 25px -10px  rgba(50, 52, 54, 0.125);
						z-index: 999;
						font-size: 1.7rem;
						padding: 0;
					}

					.bloghash-header-layout-5 #bloghash-header-inner .site-navigation {
						min-height: unset;
						border-radius: 15px;
						height: unset;
					}

					#bloghash-header-inner .site-navigation > ul {
						overflow-y: auto;
						max-height: 68vh;
						display: block;
					}

					#bloghash-header-inner .site-navigation > ul > li > a {
						padding: 0 !important;
					}

					#bloghash-header-inner .site-navigation > ul li {
						display: block;
						width: 100%;
						padding: 0;
						margin: 0;
						margin-left: 0 !important;
					}

					#bloghash-header-inner .site-navigation > ul .sub-menu {
						position: static;
						display: none;
						border: none;
						box-shadow: none;
						border: 0;
						opacity: 1;
						visibility: visible;
						font-size: 1.7rem;
						transform: none;
						background: #f8f8f8;
						pointer-events: all;
						min-width: initial;
						left: 0;
						padding: 0;
						margin: 0;
						border-radius: 0;
						line-height: inherit;
					}

					#bloghash-header-inner .site-navigation > ul .sub-menu > li > a > span {
						padding-left: 50px !important;
					}

					#bloghash-header-inner .site-navigation > ul .sub-menu .sub-menu > li > a > span {
						padding-left: 70px !important;
					}

					#bloghash-header-inner .site-navigation > ul .sub-menu a > span {
						padding: 10px 30px 10px 50px;
					}

					#bloghash-header-inner .site-navigation > ul a {
						padding: 0;
						position: relative;
						background: none;
					}

					#bloghash-header-inner .site-navigation > ul li {
						border-bottom: 1px solid #eaeaea;
					}

					#bloghash-header-inner .site-navigation > ul > li:last-child {
						border-bottom: 0;
					}

					#bloghash-header-inner .site-navigation > ul a > span {
						padding: 10px 30px !important;
						width: 100%;
						display: block;
					}

					#bloghash-header-inner .site-navigation > ul a > span::after,
					#bloghash-header-inner .site-navigation > ul a > span::before {
						display: none !important;
					}

					#bloghash-header-inner .site-navigation > ul a > span.description {
						display: none;
					}

					#bloghash-header-inner .site-navigation > ul .menu-item-has-children > a {
						display: inline-flex;
    					width: 100%;
						max-width: calc(100% - 50px);
					}

					#bloghash-header-inner .bloghash-nav .menu-item-has-children>a > span, 
					#bloghash-header-inner .bloghash-nav .page_item_has_children>a > span {
					    border-right: 1px solid rgba(185, 185, 185, 0.4);
					}

					#bloghash-header-inner .bloghash-nav .menu-item-has-children>a > .bloghash-icon, 
					#bloghash-header-inner .bloghash-nav .page_item_has_children>a > .bloghash-icon {
						transform: none;
						width: 50px;
					    margin: 0;
					    position: absolute;
					    right: 0;
					    pointer-events: none;
					    height: 1em;
						display: none;
					}

					.bloghash-nav .sub-menu li.current-menu-item > a {
						font-weight: 500;
					}

					.bloghash-mobile-toggen {
						width: 50px;
						height: 1em;
						background: none;
						border: none;
						cursor: pointer;
					}

					.bloghash-mobile-toggen .bloghash-icon {
						transform: none;
						width: 50px;
						margin: 0;
						position: absolute;
						right: 0;
						pointer-events: none;
						height: 1em;
					}

					#bloghash-header-inner .site-navigation > ul .menu-item-has-children.bloghash-open > .bloghash-mobile-toggen > .bloghash-icon {
						transform: rotate(180deg);
					}

					` + layout3 + `
					` + layout4 + `
					` + layout6 + `
				}
			`

	nav := opt("main_nav_font_color")
	if c := nav.Get("link-color"); Truthy(c) {
		css += "#bloghash-header-inner .bloghash-nav > ul > li > a { color: " + sanitizeColor(c) + "; }"
	}
	if c := nav.Get("link-hover-color"); Truthy(c) {
		css += `
					#bloghash-header-inner .bloghash-nav > ul > li > a:hover,
					#bloghash-header-inner .bloghash-nav > ul > li.menu-item-has-children:hover > a,
					#bloghash-header-inner .bloghash-nav > ul > li.current-menu-item > a,
					#bloghash-header-inner .bloghash-nav > ul > li.current-menu-ancestor > a,
					#bloghash-header-inner .bloghash-nav > ul > li.page_item_has_children:hover > a,
					#bloghash-header-inner .bloghash-nav > ul > li.current_page_item > a,
					#bloghash-header-inner .bloghash-nav > ul > li.current_page_ancestor > a {
						color: ` + sanitizeColor(c) + `;
					}
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li > a:hover,
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.menu-item-has-children:hover > a,
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.current-menu-item > a,
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.current-menu-ancestor > a,
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.page_item_has_children:hover > a,
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.current_page_item > a,
					.bloghash-menu-animation-squareborder:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.current_page_ancestor > a {
						color: ` + sanitizeColor(c) + `;
						border-color: ` + sanitizeColor(c) + `;
					}
				`
	}

	for _, n := range []string{"3", "4", "6"} {
		if layout.Is("layout-" + n) {
			selector := ".bloghash-header-layout-" + n + " .bloghash-nav-container"
			css += dsDesignOptions(selector, "main_nav_background", "background")
			css += dsDesignOptions(selector, "main_nav_border", "border")
			break
		}
	}

	css += dsTypography(".bloghash-nav.bloghash-header-element, .bloghash-header-layout-1 .bloghash-header-widgets, .bloghash-header-layout-2 .bloghash-header-widgets", "main_nav_font")

	if optB("enable_hero") {
		css += dsRange("#hero .bloghash-hero-slider .bloghash-post-item", "height", "hero_slider_height", "px")
	}

	if optB("enable_footer") || optB("enable_copyright") {
		css += dsDesignOptions("#colophon", "footer_background", "background")
		footer := opt("footer_text_color")
		if c := footer.Get("text-color"); Truthy(c) {
			css += `
						#colophon { 
							color: ` + sanitizeColor(c) + `;
						}
					`
		}
		if c := footer.Get("link-color"); Truthy(c) {
			css += `
						#colophon a { 
							color: ` + sanitizeColor(c) + `; 
						}
					`
		}
		if c := footer.Get("link-hover-color"); Truthy(c) {
			css += `
						#colophon a:not(.bloghash-btn):hover,
						.using-keyboard #colophon a:not(.bloghash-btn):focus,
						#colophon li.current_page_item > a,
						#colophon .bloghash-social-nav > ul > li > a .bloghash-icon.bottom-icon { 
							color: ` + sanitizeColor(c) + `;
						}
					`
		}
		if c := footer.Get("widget-title-color"); Truthy(c) {
			css += `
						#colophon .widget-title, #colophon .wp-block-heading, #colophon .wp-block-search__label { 
							color: ` + sanitizeColor(c) + `;
						}
					`
		}
	}

	if optB("enable_footer") {
		border := opt("footer_border")
		if Truthy(border.Get("border-top-width")) {
			css += `
						#colophon {
							border-top-width: ` + intS(border.Get("border-top-width")) + `px;
							border-top-style: ` + sanitizeTextField(border.Get("border-style").String()) + `;
							border-top-color: ` + sanitizeColor(border.Get("border-color")) + `;
						}
					`
		}
		if Truthy(border.Get("border-bottom-width")) {
			css += `
						#colophon {
							border-bottom-width: ` + intS(border.Get("border-bottom-width")) + `px;
							border-bottom-style: ` + sanitizeTextField(border.Get("border-style").String()) + `;
							border-bottom-color: ` + sanitizeColor(border.Get("border-color")) + `;
						}
					`
		}
	}

	sidebarWidth := opt("sidebar_width").Int()
	css += `
				#secondary {
					width: ` + itoa(sidebarWidth) + `%;
				}

				body:not(.bloghash-no-sidebar) #primary {
					max-width: ` + itoa(100-sidebarWidth) + `%;
				}
			`

	boxed := opt("boxed_content_background_color")
	css += `
				.bloghash-layout__boxed .bloghash-card-items .bloghash-swiper-buttons,
				.bloghash-card__boxed .bloghash-card-items,
				.bloghash-layout__boxed-separated.author .author-box,
				.bloghash-layout__boxed-separated #comments, 
				.bloghash-layout__boxed-separated #content > article, 
				.bloghash-layout__boxed-separated.bloghash-sidebar-style-2 #secondary .bloghash-widget, 
				.bloghash-layout__boxed-separated.bloghash-sidebar-style-2 .elementor-widget-sidebar .bloghash-widget, 
				.bloghash-layout__boxed-separated.page .bloghash-article,
				.bloghash-layout__boxed-separated.archive .bloghash-article,
				.bloghash-layout__boxed-separated.blog .bloghash-article, 
				.bloghash-layout__boxed-separated.search-results .bloghash-article, 
				.bloghash-layout__boxed-separated.category .bloghash-article {
					background-color: ` + sanitizeColor(boxed) + `;
				}
			`
	css += `
				.bloghash-layout__boxed #page {
					background-color: ` + sanitizeColor(boxed) + `;
				}
			`

	text := opt("content_text_color")
	css += `
				body {
					color: ` + sanitizeColor(text) + `;
				}

				.comment-form .comment-notes,
				#comments .no-comments,
				#page .wp-caption .wp-caption-text,
				#comments .comment-meta,
				.comments-closed,
				.bloghash-entry cite,
				legend,
				.bloghash-page-header-description,
				.page-links em,
				.site-content .page-links em,
				.single .entry-footer .last-updated,
				.single .post-nav .post-nav-title,
				#main .widget_recent_comments span,
				#main .widget_recent_entries span,
				#main .widget_calendar table > caption,
				.post-thumb-caption,
				.wp-block-image figcaption,
				.wp-block-embed figcaption {
					color: ` + sanitizeColor(text) + `;
				}
			`

	background := getBackgroundColor()
	offset := lightOrDark(background, luminance(background, -0.045), luminance(background, 0.2))
	if !isLightColor(background) {
		css += `
					#content textarea,
					#content input[type="text"],
					#content input[type="number"],
					#content input[type="email"],
					#content input[type=password],
					#content input[type=tel],
					#content input[type=url],
					#content input[type=search],
					#content input[type=date] {
						background-color: ` + sanitizeColor(background) + `;
					}
				`
		css += `
					.bloghash-sidebar-style-2 #secondary .bloghash-widget {
						border-color: ` + sanitizeColor(offset) + `;
					}
				`
		css += `
					.entry-meta .entry-meta-elements > span:before {
						background-color: ` + sanitizeColor(offset) + `;
					}
				`
	}

	css += `
				.content-area a:not(.bloghash-btn, .wp-block-button__link, [class^="cat-"], [rel="tag"]):hover,
				#secondary .hester-core-custom-list-widget .bloghash-entry a:not(.bloghash-btn):hover,
				.bloghash-breadcrumbs a:hover {
					color: ` + sanitizeColor(opt("content_link_hover_color")) + `;
				}
			`
	css += `
				h1, h2, h3, h4, h5, h6,
				.h1, .h2, .h3, .h4, a,
				.entry-meta,
				.bloghash-logo .site-title,
				.wp-block-heading,
				.wp-block-search__label,
				.error-404 .page-header h1 {
					color: ` + sanitizeColor(opt("headings_color")) + `;
				}
				:root {
					--bloghash-secondary: ` + sanitizeColor(opt("headings_color")) + `;
				}
			`

	width := opt("container_width").Int()
	css += `
				.bloghash-header-layout-5:not(.bloghash-sticky-header) #bloghash-header #bloghash-header-inner,
				.bloghash-header-layout-5 #masthead+#main .bloghash-breadcrumbs {
					max-width: calc(` + itoa(width) + `px - 8rem);
				}
				.bloghash-container,
				.alignfull.bloghash-wrap-content > div {
					max-width: ` + itoa(width) + `px;
				}

				.bloghash-layout__boxed #page,
				.bloghash-layout__boxed.bloghash-sticky-header.bloghash-is-mobile #bloghash-header-inner,
				.bloghash-layout__boxed.bloghash-sticky-header:not(.bloghash-header-layout-3, .bloghash-header-layout-4, .bloghash-header-layout-6) #bloghash-header-inner,
				.bloghash-layout__boxed.bloghash-sticky-header:not(.bloghash-is-mobile).bloghash-header-layout-6 #bloghash-header-inner .bloghash-nav-container > .bloghash-container,
				.bloghash-layout__boxed.bloghash-sticky-header:not(.bloghash-is-mobile).bloghash-header-layout-4 #bloghash-header-inner .bloghash-nav-container > .bloghash-container,
				.bloghash-layout__boxed.bloghash-sticky-header:not(.bloghash-is-mobile).bloghash-header-layout-3 #bloghash-header-inner .bloghash-nav-container > .bloghash-container {
					max-width: ` + itoa(width+100) + `px;
				}
			`
	if opt("site_layout").Is("boxed") {
		css += `
					@media screen and (max-width: ` + itoa(width) + `px) {
						body.bloghash-layout__boxed.bloghash-no-sidebar .elementor-section.elementor-section-stretched,
						body.bloghash-layout__boxed.bloghash-no-sidebar .bloghash-fw-section,
						body.bloghash-layout__boxed.bloghash-no-sidebar .entry-content .alignfull {
							margin-left: -5rem !important;
							margin-right: -5rem !important;
						}
					}
				`
	}

	css += dsRange(".bloghash-logo img", "max-height", "logo_max_height", "px")
	css += dsRange(".bloghash-logo img.bloghash-svg-logo", "height", "logo_max_height", "px")
	css += dsSpacing(".bloghash-logo .logo-inner", "margin", "logo_margin")
	css += dsRange(".bloghash-tsp-header .bloghash-logo img", "max-height", "tsp_logo_max_height", "px")
	css += dsRange(".bloghash-tsp-header .bloghash-logo img.bloghash-svg-logo", "height", "tsp_logo_max_height", "px")
	css += dsSpacing(".bloghash-tsp-header .bloghash-logo .logo-inner", "margin", "tsp_logo_margin")
	css += dsDesignOptions(".bloghash-tsp-header #bloghash-header-inner", "tsp_header_background", "background")
	tsp := opt("tsp_header_font_color")
	if c := tsp.Get("text-color"); Truthy(c) {
		css += `
					.bloghash-tsp-header .bloghash-logo .site-description {
						color: ` + sanitizeColor(c) + `;
					}
				`
	}
	if c := tsp.Get("link-color"); Truthy(c) {
		css += `
					.bloghash-tsp-header #bloghash-header,
					.bloghash-tsp-header .bloghash-header-widgets a:not(.bloghash-btn),
					.bloghash-tsp-header .bloghash-logo a,
					.bloghash-tsp-header .bloghash-hamburger,
					.bloghash-tsp-header #bloghash-header-inner .bloghash-nav > ul > li > a { 
						color: ` + sanitizeColor(c) + `;
					}
				`
	}
	if c := tsp.Get("link-hover-color"); Truthy(c) {
		css += `
					.bloghash-tsp-header .bloghash-header-widgets a:not(.bloghash-btn):hover, 
					.bloghash-tsp-header #bloghash-header-inner .bloghash-header-widgets .bloghash-active,
					.bloghash-tsp-header .bloghash-logo .site-title a:hover, 
					.bloghash-tsp-header .bloghash-hamburger:hover, 
					.is-mobile-menu-active .bloghash-tsp-header .bloghash-hamburger,
					.bloghash-tsp-header.using-keyboard .site-title a:focus,
					.bloghash-tsp-header.using-keyboard .bloghash-header-widgets a:not(.bloghash-btn):focus,
					.bloghash-tsp-header #bloghash-header-inner .bloghash-nav > ul > li.hovered > a,
					.bloghash-tsp-header #bloghash-header-inner .bloghash-nav > ul > li > a:hover,
					.bloghash-tsp-header #bloghash-header-inner .bloghash-nav > ul > li.menu-item-has-children:hover > a,
					.bloghash-tsp-header #bloghash-header-inner .bloghash-nav > ul > li.current-menu-item > a,
					.bloghash-tsp-header #bloghash-header-inner .bloghash-nav > ul > li.current-menu-ancestor > a,
					.bloghash-tsp-header #bloghash-header-inner .bloghash-nav > ul > li.page_item_has_children:hover > a,
					.bloghash-tsp-header #bloghash-header-inner .bloghash-nav > ul > li.current_page_item > a,
					.bloghash-tsp-header #bloghash-header-inner .bloghash-nav > ul > li.current_page_ancestor > a {
						color: ` + sanitizeColor(c) + `;
					}
					.bloghash-menu-animation-squareborder.bloghash-tsp-header:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li > a:hover,
					.bloghash-menu-animation-squareborder.bloghash-tsp-header:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.menu-item-has-children:hover > a,
					.bloghash-menu-animation-squareborder.bloghash-tsp-header:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.current-menu-item > a,
					.bloghash-menu-animation-squareborder.bloghash-tsp-header:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.current-menu-ancestor > a,
					.bloghash-menu-animation-squareborder.bloghash-tsp-header:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.page_item_has_children:hover > a,
					.bloghash-menu-animation-squareborder.bloghash-tsp-header:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.current_page_item > a,
					.bloghash-menu-animation-squareborder.bloghash-tsp-header:not(.bloghash-is-mobile) #bloghash-header-inner .bloghash-nav > ul > li.current_page_ancestor > a {
						color: ` + sanitizeColor(c) + `;
						border-color: ` + sanitizeColor(c) + `;
					}
				`
	}
	css += dsDesignOptions(".bloghash-tsp-header #bloghash-header-inner", "tsp_header_border", "border")
	css += dsDesignOptions(".bloghash-tsp-header .bloghash-header-widget", "tsp_header_border", "separator_color")

	if optB("page_header_enable") {
		css += dsRange("#page .page-header .page-title", "font-size", "page_header_font_size", "px")
		css += dsSpacing(".bloghash-page-title-align-left .page-header.bloghash-has-page-title, .bloghash-page-title-align-right .page-header.bloghash-has-page-title, .bloghash-page-title-align-center .page-header .bloghash-page-header-wrapper", "padding", "page_header_spacing")
		css += dsDesignOptions(".bloghash-tsp-header:not(.bloghash-tsp-absolute) #masthead", "page_header_background", "background")
		css += dsDesignOptions(".page-header", "page_header_background", "background")
		ph := opt("page_header_text_color")
		if c := ph.Get("text-color"); Truthy(c) {
			css += `
						.page-header .page-title { 
							color: ` + sanitizeColor(c) + `; }

						.page-header .bloghash-page-header-description {
							color: ` + sanitizeColor(S(hex2rgba(c, 0.75))) + `; 
						}
					`
		}
		if c := ph.Get("link-color"); Truthy(c) {
			css += `
						.page-header .bloghash-breadcrumbs a { 
							color: ` + sanitizeColor(c) + `; }

						.page-header .bloghash-breadcrumbs span,
						.page-header .breadcrumb-trail .trail-items li::after, .page-header .bloghash-breadcrumbs .separator {
							color: ` + sanitizeColor(S(hex2rgba(c, 0.75))) + `; 
						}
					`
		}
		if c := ph.Get("link-hover-color"); Truthy(c) {
			css += `
						.page-header .bloghash-breadcrumbs a:hover { 
							color: ` + sanitizeColor(c) + `; }
					`
		}
		css += dsDesignOptions(".page-header", "page_header_border", "border")
	}

	if optB("breadcrumbs_enable") {
		css += dsSpacing(".bloghash-breadcrumbs", "padding", "breadcrumbs_spacing")
		if opt("breadcrumbs_position").Is("below-header") {
			css += dsDesignOptions(".bloghash-breadcrumbs", "breadcrumbs_background", "background")
			css += dsDesignOptions(".bloghash-breadcrumbs", "breadcrumbs_border", "border")
			css += dsDesignOptions(".bloghash-breadcrumbs", "breadcrumbs_text_color", "color")
		}
	}

	if optB("enable_copyright") {
		css += dsDesignOptions("#bloghash-copyright", "copyright_background", "background")
		cr := opt("copyright_text_color")
		if c := cr.Get("text-color"); Truthy(c) {
			css += `
						#bloghash-copyright { 
							color: ` + sanitizeColor(c) + `; }
					`
		}
		if c := cr.Get("link-color"); Truthy(c) {
			css += `
						#bloghash-copyright a { 
							color: ` + sanitizeColor(c) + `; }
					`
		}
		if c := cr.Get("link-hover-color"); Truthy(c) {
			css += `
						#bloghash-copyright a:hover,
						.using-keyboard #bloghash-copyright a:focus,
						#bloghash-copyright .bloghash-social-nav > ul > li > a .bloghash-icon.bottom-icon,
						#bloghash-copyright .bloghash-nav > ul > li.current-menu-item > a,
						#bloghash-copyright .bloghash-nav > ul > li.current-menu-ancestor > a,
						#bloghash-copyright .bloghash-nav > ul > li:hover > a { 
							color: ` + sanitizeColor(c) + `; }
					`
		}
		footerText := opt("footer_text_color").Get("text-color")
		separator := lightOrDark(footerText, S("rgba(255,255,255,0.1)"), S("rgba(0,0,0,0.1)"))
		css += `
					#bloghash-copyright.contained-separator > .bloghash-container::before {
						background-color: ` + sanitizeColor(separator) + `;
					}

					#bloghash-copyright.fw-separator {
						border-top-color: ` + sanitizeColor(separator) + `;
					}
				`
	}

	css += dsRange("html", "font-size", "html_base_font_size", "%")
	if optB("font_smoothing") {
		css += `
					* {
						-moz-osx-font-smoothing: grayscale;
						-webkit-font-smoothing: antialiased;
					}
				`
	}

	css += dsTypography("body", "body_font")
	css += dsTypography("h1, .h1, .bloghash-logo .site-title, .page-header .page-title, h2, .h2, h3, .h3, h4, .h4, h5, .h5, h6, .h6", "headings_font")
	css += dsTypography("h1, .h1, .bloghash-logo .site-title, .page-header .page-title", "h1_font")
	css += dsTypography("h2, .h2", "h2_font")
	css += dsTypography("h3, .h3", "h3_font")
	css += dsTypography("h4, .h4", "h4_font")
	css += dsTypography("h5, .h5", "h5_font")
	css += dsTypography("h6, .h6", "h6_font")
	css += dsTypography("h1 em, h2 em, h3 em, h4 em, h5 em, h6 em, .h1 em, .h2 em, .h3 em, .h4 em, .h5 em, .h6 em, .bloghash-logo .site-title em, .error-404 .page-header h1 em", "heading_em_font")
	css += dsTypography("h1 em, h2 em, h3 em, h4 em, h5 em, h6 em, .h1 em, .h2 em, .h3 em, .h4 em, .h5 em, .h6 em, .bloghash-logo .site-title em, .error-404 .page-header h1 em", "heading_em_font")
	css += dsRange("#bloghash-header .bloghash-logo .site-title", "font-size", "logo_text_font_size", "px")
	css += dsRange("#hero .entry-header .entry-title", "font-size", "hero_slider_title_font_size", "px")
	css += dsRange("#pyml .entry-header .entry-title", "font-size", "pyml_post_title_font_size", "px")
	css += dsRange("#main .widget-title, #secondary .bloghash-widget .wp-block-heading, #secondary .bloghash-widget .wp-block-search__label", "font-size", "sidebar_widget_title_font_size", "px")
	css += dsRange("#colophon .widget-title, #colophon .wp-block-heading", "font-size", "footer_widget_title_font_size", "px")
	css += dsSpacing(".bloghash-single-title-in-page-header #page .page-header .bloghash-page-header-wrapper", "padding", "single_title_spacing")
	css += dsRange(".single-post .entry-content", "font-size", "single_content_font_size", "px")

	if opt("single_content_width").Is("narrow") {
		narrow := opt("single_narrow_container_width").Int()
		css += `
					.single-post.narrow-content .entry-content > :not([class*="align"]):not([class*="gallery"]):not(.wp-block-image):not(.quote-inner):not(.quote-post-bg), 
					.single-post.narrow-content .mce-content-body:not([class*="page-template-full-width"]) > :not([class*="align"]):not([data-wpview-type*="gallery"]):not(blockquote):not(.mceTemp), 
					.single-post.narrow-content .entry-footer, 
					.single-post.narrow-content .entry-content > .alignwide,
					.single-post.narrow-content p.has-background:not(.alignfull):not(.alignwide),
					.single-post.narrow-content .post-nav, 
					.single-post.narrow-content #bloghash-comments-toggle, 
					.single-post.narrow-content #comments, 
					.single-post.narrow-content .entry-content .aligncenter, .single-post.narrow-content .bloghash-narrow-element, 
					.single-post.narrow-content.bloghash-single-title-in-content .entry-header, 
					.single-post.narrow-content.bloghash-single-title-in-content .entry-meta, 
					.single-post.narrow-content.bloghash-single-title-in-content .post-category,
					.single-post.narrow-content.bloghash-no-sidebar .bloghash-page-header-wrapper,
					.single-post.narrow-content.bloghash-no-sidebar .bloghash-breadcrumbs nav {
						max-width: ` + itoa(narrow) + `px;
						margin-left: auto;
						margin-right: auto;
					}

					.single-post.narrow-content .author-box,
					.single-post.narrow-content .entry-content > .alignwide,
					.single.bloghash-single-title-in-page-header .page-header.bloghash-align-center .bloghash-page-header-wrapper {
						max-width: ` + itoa(narrow+70) + `px;
					}
				`
	}

	css = applyFilters("bloghash_dynamic_styles", S(css)).String()
	css += get("wp_get_custom_css").String()
	return minify(css)
}

// dsSpacing is get_spacing_field_css() as the theme calls it: responsive,
// for margins and paddings, so its border and non-responsive forms are left out.
func dsSpacing(selector, property, id string) string {
	setting := opt(id)
	if setting.K != Arr {
		return ""
	}
	setting = setting.Copy()
	unit := "px"
	if setting.Isset("unit") {
		if u := setting.Get("unit"); Truthy(u) {
			unit = u.String()
		}
		setting.Unset("unit")
	}
	buf := ""
	for i, key := range keysOf(setting) {
		value := setting.A.Vals[i]
		if value.K == Arr {
			open, shut := mediaQuery(key)
			buf += open + selector + "{"
			for j, pos := range keysOf(value) {
				val := value.A.Vals[j]
				if !Truthy(val) {
					continue
				}
				buf += property + "-" + pos + ": " + intS(val) + unit + ";"
			}
			buf += "}" + shut
		} else {
			buf += property + "-" + key + ": " + intS(value) + unit + ";"
		}
	}
	return buf
}

// dsRange is get_range_field_css().
func dsRange(selector, property, id, unit string) string {
	setting := opt(id)
	if setting.K != Arr {
		return selector + " { " + property + ": " + setting.String() + unit + "; }"
	}
	setting = setting.Copy()
	if setting.Isset("unit") {
		if u := setting.Get("unit"); Truthy(u) {
			unit = u.String()
		}
		setting.Unset("unit")
	}
	buf := ""
	for i, key := range keysOf(setting) {
		value := setting.A.Vals[i]
		if !Truthy(value) {
			continue
		}
		open, shut := mediaQuery(key)
		buf += open + selector + "{"
		buf += property + ": " + floatS(value) + unit + ";"
		buf += "}" + shut
	}
	return buf
}

// gradientStop is a colour and its location, as the gradients print them.
func gradientStop(setting V, n string) string {
	return sanitizeColor(setting.Get("gradient-color-"+n)) + " " + intS(setting.Get("gradient-color-"+n+"-location")) + "%"
}

// dsDesignOptions is get_design_options_field_css() of a setting's id.
func dsDesignOptions(selector, id, kind string) string {
	setting := opt(id)
	if setting.K != Arr || setting.Len() == 0 {
		return ""
	}
	buf := ""
	switch kind {
	case "background":
		bgType := setting.Get("background-type")
		switch {
		case bgType.Is("color"):
			if c := setting.Get("background-color"); Truthy(c) {
				buf += "background: " + sanitizeColor(c) + ";"
			}
		case bgType.Is("gradient"):
			buf += "background: " + sanitizeColor(setting.Get("gradient-color-1")) + ";"
			stops := gradientStop(setting, "1") + ", " + gradientStop(setting, "2")
			if setting.Get("gradient-type").Is("linear") {
				angle := intS(setting.Get("gradient-linear-angle"))
				buf += "\n\t\t\t\t\t\t\tbackground: -webkit-linear-gradient(" + angle + "deg, " + stops + ");\n" +
					"\t\t\t\t\t\t\tbackground: -o-linear-gradient(" + angle + "deg, " + stops + ");\n" +
					"\t\t\t\t\t\t\tbackground: linear-gradient(" + angle + "deg, " + stops + ");\n\t\t\t\t\t\t"
			} else if setting.Get("gradient-type").Is("radial") {
				position := sanitizeTextField(setting.Get("gradient-position").String())
				buf += "\n\t\t\t\t\t\t\tbackground: -webkit-radial-gradient(" + position + ", circle, " + stops + ");\n" +
					"\t\t\t\t\t\t\tbackground: -o-radial-gradient(" + position + ", circle, " + stops + ");\n" +
					"\t\t\t\t\t\t\tbackground: radial-gradient(circle at " + position + ", " + stops + ");\n\t\t\t\t\t\t"
			}
		case bgType.Is("image"):
			buf += "\n\t\t\t\t\t\tbackground-image: url(" + escURLValue(setting.Get("background-image").String()) + ");\n" +
				"\t\t\t\t\t\tbackground-size: " + sanitizeTextField(setting.Get("background-size").String()) + ";\n" +
				"\t\t\t\t\t\tbackground-attachment: " + sanitizeTextField(setting.Get("background-attachment").String()) + ";\n" +
				"\t\t\t\t\t\tbackground-position: " + intS(setting.Get("background-position-x")) + "% " + intS(setting.Get("background-position-y")) + "%;\n" +
				"\t\t\t\t\t\tbackground-repeat: " + sanitizeTextField(setting.Get("background-repeat").String()) + ";\n\t\t\t\t\t"
		}
		if Truthy(S(buf)) {
			buf = selector + "{" + buf + "}"
		} else {
			buf = ""
		}
		if bgType.Is("image") && Truthy(setting.Get("background-color-overlay")) && Truthy(setting.Get("background-image")) {
			buf += selector + "::after { background-color: " + sanitizeColor(setting.Get("background-color-overlay")) + "; }"
		}
	case "color":
		if c := setting.Get("text-color"); Truthy(c) {
			buf += selector + " { color: " + sanitizeColor(c) + "; }"
		}
		if c := setting.Get("link-color"); Truthy(c) {
			buf += selector + " a { color: " + sanitizeColor(c) + "; }"
		}
		if c := setting.Get("link-hover-color"); Truthy(c) {
			buf += selector + " a:hover { color: " + sanitizeColor(c) + " !important; }"
		}
	case "border":
		if c := setting.Get("border-color"); Truthy(c) {
			buf += "border-color:" + sanitizeColor(c) + ";"
		}
		if s := setting.Get("border-style"); Truthy(s) {
			buf += "border-style: " + sanitizeTextField(s.String()) + ";"
		}
		for _, position := range []string{"top", "right", "bottom", "left"} {
			if v := setting.Get("border-" + position + "-width"); Truthy(v) {
				buf += "border-" + position + "-width: " + v.String() + "px;"
			}
		}
		if Truthy(S(buf)) {
			buf = selector + "{" + buf + "}"
		} else {
			buf = ""
		}
	case "separator_color":
		if c := setting.Get("separator-color"); Truthy(c) {
			buf += selector + "::after { background-color:" + sanitizeColor(c) + "; }"
		}
	}
	return buf
}

// dsTypography is get_typography_field_css() of a setting's id; it also
// asks for the setting's Google font.
func dsTypography(selector, id string) string {
	setting := opt(id)
	if setting.K != Arr || setting.Len() == 0 {
		return ""
	}
	buf := ""
	for _, property := range []string{"font-weight", "font-style", "text-transform", "text-decoration"} {
		if v := setting.Get(property); !v.Is("inherit") {
			buf += property + ":" + v.String() + ";"
		}
	}
	family := setting.Get("font-family")
	if !family.Is("inherit") {
		buf += "font-family: " + sanitizeTextField(fontFamily(family.String())) + ";"
	}
	unit := sanitizeTextField(setting.Get("font-size-unit").String())
	if v := setting.Get("letter-spacing"); Truthy(v) {
		buf += "letter-spacing:" + floatS(v) + sanitizeTextField(setting.Get("letter-spacing-unit").String()) + ";"
	}
	if v := setting.Get("font-size-desktop"); Truthy(v) {
		buf += "font-size:" + floatS(v) + unit + ";"
	}
	if v := setting.Get("line-height-desktop"); Truthy(v) {
		buf += "line-height:" + floatS(v) + ";"
	}
	if Truthy(S(buf)) {
		buf = selector + "{" + buf + "}"
	} else {
		buf = ""
	}
	for _, device := range [][2]string{{"tablet", "768"}, {"mobile", "480"}} {
		rules := ""
		if v := setting.Get("font-size-" + device[0]); Truthy(v) {
			rules += "font-size:" + floatS(v) + unit + ";"
		}
		if v := setting.Get("line-height-" + device[0]); Truthy(v) {
			rules += "line-height:" + floatS(v) + ";"
		}
		if Truthy(S(rules)) {
			buf += "@media only screen and (max-width: " + device[1] + "px) {" + selector + "{" + rules + "} }"
		}
	}
	if isGoogleFont(family.String()) {
		params := NewArray()
		if v := setting.Get("font-weight"); !v.Is("inherit") {
			params.Set("weight", v)
		}
		if v := setting.Get("font-style"); !v.Is("inherit") {
			params.Set("style", v)
		}
		if v := setting.Get("font-subsets"); Truthy(v) {
			params.Set("subsets", v)
		}
		enqueueGoogleFont(family.String(), params)
	}
	return buf
}

// dsButtonStyles is get_button_styles(), the theme's own callback of bloghash_dynamic_styles.
func dsButtonStyles(css string) string {
	primary := `
				.bloghash-btn,
				body:not(.wp-customizer) input[type=submit], 
				.site-main .woocommerce #respond input#submit, 
				.site-main .woocommerce a.button, 
				.site-main .woocommerce button.button, 
				.site-main .woocommerce input.button, 
				.woocommerce ul.products li.product .added_to_cart, 
				.woocommerce ul.products li.product .button, 
				.woocommerce div.product form.cart .button, 
				.woocommerce #review_form #respond .form-submit input, 
				#infinite-handle span`
	bg := opt("primary_button_bg_color")
	radius := opt("primary_button_border_radius")
	if !bg.Is("") {
		css += primary + ` {
					background-color: ` + sanitizeColor(bg) + `;
				}`
	}
	css += primary + ` {
				color: ` + sanitizeColor(opt("primary_button_text_color")) + `;
				border-color: ` + sanitizeColor(opt("primary_button_border_color")) + `;
				border-width: ` + floatS(opt("primary_button_border_width")) + `rem;
				border-top-left-radius: ` + floatS(radius.Get("top-left")) + `rem;
				border-top-right-radius: ` + floatS(radius.Get("top-right")) + `rem;
				border-bottom-right-radius: ` + floatS(radius.Get("bottom-right")) + `rem;
				border-bottom-left-radius: ` + floatS(radius.Get("bottom-left")) + `rem;
			}`

	hover := `
				.bloghash-btn:hover, 
				.bloghash-btn:focus, 
				body:not(.wp-customizer) input[type=submit]:hover,
				body:not(.wp-customizer) input[type=submit]:focus, 
				.site-main .woocommerce #respond input#submit:hover,
				.site-main .woocommerce #respond input#submit:focus, 
				.site-main .woocommerce a.button:hover,
				.site-main .woocommerce a.button:focus, 
				.site-main .woocommerce button.button:hover,
				.site-main .woocommerce button.button:focus, 
				.site-main .woocommerce input.button:hover, 
				.site-main .woocommerce input.button:focus, 
				.woocommerce ul.products li.product .added_to_cart:hover,
				.woocommerce ul.products li.product .added_to_cart:focus, 
				.woocommerce ul.products li.product .button:hover,
				.woocommerce ul.products li.product .button:focus, 
				.woocommerce div.product form.cart .button:hover,
				.woocommerce div.product form.cart .button:focus, 
				.woocommerce #review_form #respond .form-submit input:hover,
				.woocommerce #review_form #respond .form-submit input:focus, 
				#infinite-handle span:hover`
	if hoverBg := opt("primary_button_hover_bg_color"); !hoverBg.Is("") {
		css += hover + ` {
					background-color: ` + sanitizeColor(hoverBg) + `;
				}`
	}
	css += hover + `{
				color: ` + sanitizeColor(opt("primary_button_hover_text_color")) + `;
				border-color: ` + sanitizeColor(opt("primary_button_hover_border_color")) + `;
			}`
	css += dsTypography(primary, "primary_button_typography")

	secondary := `
				.btn-secondary,
				.bloghash-btn.btn-secondary`
	secondaryBg := opt("secondary_button_bg_color")
	radius = opt("secondary_button_border_radius")
	css += secondary + ` {
				color: ` + sanitizeColor(opt("secondary_button_text_color")) + `;
				border-color: ` + sanitizeColor(opt("secondary_button_border_color")) + `;
				border-width: ` + floatS(opt("secondary_button_border_width")) + `rem;
				background-color: ` + sanitizeColor(secondaryBg) + `;
				border-top-left-radius: ` + floatS(radius.Get("top-left")) + `rem;
				border-top-right-radius: ` + floatS(radius.Get("top-right")) + `rem;
				border-bottom-right-radius: ` + floatS(radius.Get("bottom-right")) + `rem;
				border-bottom-left-radius: ` + floatS(radius.Get("bottom-left")) + `rem;
			}`

	secondaryHover := `
				.btn-secondary:hover, 
				.btn-secondary:focus, 
				.bloghash-btn.btn-secondary:hover, 
				.bloghash-btn.btn-secondary:focus`
	css += secondaryHover + `{
				color: ` + sanitizeColor(opt("secondary_button_hover_text_color")) + `;
				border-color: ` + sanitizeColor(opt("secondary_button_hover_border_color")) + `;
				background-color: ` + sanitizeColor(opt("secondary_button_hover_bg_color")) + `;
			}`
	css += dsTypography(secondary, "secondary_button_typography")

	css += `
				.bloghash-btn.btn-text-1, .btn-text-1 {
					color: ` + sanitizeColor(opt("text_button_text_color")) + `;
				}
			`
	css += `
				.bloghash-btn.btn-text-1:hover, .bloghash-btn.btn-text-1:focus, .btn-text-1:hover, .btn-text-1:focus {
					color: ` + sanitizeColor(opt("accent_color")) + `;
				}
			`
	css += `
				.bloghash-btn.btn-text-1 > span::before {
					background-color: ` + sanitizeColor(opt("accent_color")) + `;
				}
			`
	if c := opt("text_button_hover_text_color"); Truthy(c) {
		css += `
					.bloghash-btn.btn-text-1:hover, .bloghash-btn.btn-text-1:focus, .btn-text-1:hover, .btn-text-1:focus {
						color: ` + sanitizeColor(c) + `;
					}

					.bloghash-btn.btn-text-1 > span::before {
						background-color: ` + sanitizeColor(c) + `;
					}
				`
	}
	css += dsTypography(".bloghash-btn.btn-text-1, .btn-text-1", "text_button_typography")
	return css
}
